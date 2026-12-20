import { execFileSync } from 'node:child_process';
import { appendFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const stableTags = ['latest', 'release'];

// Keep the optional Docker Hub mirror on its existing version and latest tags.
function promotionTags(image) {
  return image.startsWith('docker.io/') ? ['latest'] : stableTags;
}

function testTags(sha) {
  if (!/^[0-9a-f]{40}$/.test(sha)) throw new Error('Expected the full commit SHA for the test image.');
  return ['test-' + sha.slice(0, 12), 'test-' + sha];
}

const gitTag = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*))?$/;

export function versionFor(ref, release) {
  const tag = release.tag_name;
  const match = gitTag.exec(tag);
  const invalidSuffix = match?.[4]?.split('.').some((part) => /^0\d+$/.test(part));
  if (!match || invalidSuffix || tag.length > 129 || ref !== 'refs/tags/' + tag ||
      release.draft !== false || typeof release.prerelease !== 'boolean') {
    throw new Error('Select a published vX.Y.Z or vX.Y.Z-rc.1 release tag and rerun Container Images.');
  }
  return tag.slice(1);
}

function requireDigest(digest) {
  if (!/^sha256:[a-f0-9]{64}$/.test(digest)) {
    throw new Error('Missing or invalid Buildx digest. Check containerimage.digest in the build metadata and retry.');
  }
}

export function verifyIndex(index, digest) {
  requireDigest(digest);
  if (index.digest !== digest) {
    throw new Error('Image digest mismatch. Compare the registry with the build summary and retry the run for the current GHCR digest.');
  }
  // BuildKit also stores provenance as non-runnable, unknown/unknown entries.
  const runnable = index.manifests?.filter((entry) =>
    entry.annotations?.['vnd.docker.reference.type'] !== 'attestation-manifest'
  );
  const platforms = runnable?.map(({ platform }) => platform?.os + '/' + platform?.architecture).sort();
  if (platforms?.join(',') !== 'linux/amd64,linux/arm64') {
    throw new Error('Expected linux/amd64 and linux/arm64. Check both Docker build targets before retrying.');
  }
  // Classic Docker cannot store both architectures under the same index digest.
  const arm64 = runnable.find(({ platform }) => platform.architecture === 'arm64').digest;
  requireDigest(arm64);
  if (arm64 === digest) throw new Error('Expected an arm64 child digest distinct from the index.');
  return arm64;
}

function run(command, ...args) {
  return execFileSync(command, args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim();
}

// A retry of failed jobs can reuse the successful verification job long
// after the release was withdrawn or its tag moved.
function publishedRelease(repo, ref, sha, execute) {
  const tag = ref.slice('refs/tags/'.length);
  const release = JSON.parse(execute('gh', 'api', 'repos/' + repo + '/releases/tags/' + tag));
  const version = versionFor(ref, release);
  // Resolve the full ref so annotated tags yield the release commit, even
  // if a branch has the same short name.
  const commit = execute('gh', 'api', 'repos/' + repo + '/commits/' + ref, '--jq', '.sha');
  if (!sha || commit !== sha) {
    throw new Error('The tag moved. Check the signed release commit and publish a new tag.');
  }
  return { version, prerelease: release.prerelease };
}

// Stable aliases share the promotion lock. Always copy the verified index
// by digest, even if a tag changes between inspection and tagging.
export function publish(action, { image, digest, repo, version, stable, sha }, execute = run) {
  requireDigest(digest);
  const index = (ref) => JSON.parse(execute('docker', 'buildx', 'imagetools', 'inspect', '--format', '{{json .Manifest}}', ref));
  const inspect = (ref) => verifyIndex(index(ref), digest);
  const primary = 'ghcr.io/' + repo.toLowerCase();
  const source = image + '@' + digest;
  const tagged = image + ':' + version;
  const tagIndex = (tags) => {
    const refs = tags.map((tag) => image + ':' + tag);
    execute('docker', 'buildx', 'imagetools', 'create', ...refs.flatMap((ref) => ['--tag', ref]), source);
    // Registry updates are not atomic. Fail the run if even one alias is stale.
    for (const ref of refs) inspect(ref);
  };
  const current = () => publishedRelease(repo, 'refs/tags/v' + version, sha, execute);
  const latest = () => {
    if (!stable || version.includes('-')) return false;
    const release = JSON.parse(execute('gh', 'api', 'repos/' + repo + '/releases/latest'));
    return release.draft === false && release.prerelease === false && release.tag_name === 'v' + version;
  };

  switch (action) {
    case 'check':
      return inspect(source);
    case 'test': {
      const tags = testTags(sha);
      if (image !== primary || version !== tags[0]) {
        throw new Error('Expected the GHCR test image and short tag for this commit.');
      }
      inspect(source);
      tagIndex(tags);
      return;
    }
    case 'version': {
      inspect(source);
      const release = current();
      tagIndex([version]);
      return !release.prerelease && latest();
    }
    case 'mirror':
      // Rerunning a failed job reuses its original digest, even if a later
      // dispatch has rebuilt and published the same release tag.
      current();
      inspect(primary + ':' + version);
      execute('skopeo', 'copy', '--all', '--preserve-digests',
        'docker://' + primary + '@' + digest, 'docker://' + tagged);
      inspect(tagged);
      return;
    case 'promote':
      inspect(tagged);
      if (current().prerelease || !latest()) return false;
      if (image !== primary) {
        for (const tag of stableTags) inspect(primary + ':' + tag);
      }
      tagIndex(promotionTags(image));
      return true;
    default:
      throw new Error('Choose check, test, version, mirror or promote.');
  }
}

function main() {
  const { GITHUB_REF: ref, GITHUB_SHA: sha, GITHUB_REPOSITORY: repo, GITHUB_OUTPUT: output, GITHUB_STEP_SUMMARY: summary } = process.env;
  const [action, image, digest] = process.argv.slice(2);
  if (action === 'release') {
    const { version, prerelease } = publishedRelease(repo, ref, sha, run);
    const stable = !prerelease && !version.includes('-') && process.env.EVENT_PRERELEASE !== 'true';
    appendFileSync(output, 'version=' + version + '\nstable=' + stable + '\nimage=ghcr.io/' + repo.toLowerCase() + '\n');
    return;
  }
  const { VERSION: version, STABLE: stable } = process.env;
  const result = publish(action, { image, digest, repo, version, sha, stable: stable === 'true' });
  if (action === 'check') {
    console.log(result);
    return;
  }
  if (action === 'version') appendFileSync(output, 'latest=' + result + '\n');
  if (action === 'promote') appendFileSync(output, 'promoted=' + result + '\n');
  const name = action === 'mirror' || image.startsWith('docker.io/') ? 'Docker Hub' : image;
  const tags = action === 'promote' ? promotionTags(image) : action === 'test' ? testTags(sha) : [version];
  const refs = tags.map((tag) => '`' + name + ':' + tag + '`').join(' and ');
  const message = action === 'promote' && !result
    ? 'Skipped stable tags because the current stable release changed.'
    : 'Verified ' + refs + ' for linux/amd64 and linux/arm64 at `' + digest + '`.';
  appendFileSync(summary, message + '\n\n');
  if (action === 'version' && !result) {
    appendFileSync(summary, 'Kept the version tag only. This is not the current stable release.\n\n');
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    main();
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
