import assert from 'node:assert/strict';
import { test } from 'node:test';

import { publish, verifyIndex, versionFor } from './image-release.mjs';

const digest = 'sha256:' + 'a'.repeat(64);
const other = 'sha256:' + 'b'.repeat(64);
const arm64 = 'sha256:' + 'c'.repeat(64);
const release = { tag_name: 'v1.2.3', draft: false, prerelease: false };
const ghcr = { image: 'ghcr.io/example/zlib', repo: 'Example/zlib', version: '1.2.3', digest, stable: true, sha: '1'.repeat(40) };
const hub = { ...ghcr, image: 'docker.io/user/zlib' };
const index = {
  digest,
  manifests: [
    { digest: arm64, platform: { os: 'linux', architecture: 'arm64', variant: 'v8' } },
    { platform: { os: 'unknown', architecture: 'unknown' }, annotations: { 'vnd.docker.reference.type': 'attestation-manifest' } },
    { digest: other, platform: { os: 'linux', architecture: 'amd64' } },
  ],
};

test('only published tags with an exact ref and a Docker-compatible version can be built', () => {
  const ref = 'refs/tags/v1.2.3';
  assert.equal(versionFor(ref, release), '1.2.3');
  assert.equal(versionFor(ref + '-rc.1', { ...release, tag_name: 'v1.2.3-rc.1', prerelease: true }), '1.2.3-rc.1');
  for (const tag of ['1.2.3', 'v01.2.3', 'v1.2.3-', 'v1.2.3-rc..1', 'v1.2.3-01', 'v1.2.3+dev',
    'v1.2.3-' + 'x'.repeat(123), 'v1.2.3\nlatest=true']) {
    assert.throws(() => versionFor('refs/tags/' + tag, { ...release, tag_name: tag }), /published/);
  }
  assert.throws(() => versionFor(ref, { ...release, draft: true }), /published/);
  assert.throws(() => versionFor('refs/heads/v1.2.3', release), /published/);
  assert.throws(() => versionFor('refs/tags/v1.2.4', release), /published/);
});

test('the exact Buildx index must include both Linux targets and may include attestations', () => {
  verifyIndex(index, digest);
  for (const manifests of [[], index.manifests.slice(1), [...index.manifests, index.manifests[0]],
    [...index.manifests, { platform: { os: 'windows', architecture: 'amd64' } }]]) {
    assert.throws(() => verifyIndex({ digest, manifests }, digest), /linux\/arm64/);
  }
  assert.throws(() => verifyIndex(index, other), /digest mismatch/);
  assert.throws(() => verifyIndex({ ...index, digest: '' }, ''), /digest/);
});

test('arm64 pulls use the verified child digest while publication keeps the index', () => {
  const state = registry();
  const ref = ghcr.image + '@' + digest;
  const [arm, provenance, amd] = index.manifests;
  state.refs.set(ref, { digest, manifests: [amd, provenance, arm] });
  assert.equal(publish('check', ghcr, state.run), arm64);
  publish('version', ghcr, state.run);
  assert.equal(state.refs.get(ghcr.image + ':1.2.3').digest, digest);
  for (const invalid of [undefined, 'latest', digest]) {
    state.refs.set(ref, { digest, manifests: [amd, { ...arm, digest: invalid }] });
    assert.throws(() => publish('check', ghcr, state.run), /digest/);
  }
});

// Model registry writes and reads independently. A reference missing from
// this registry cannot be copied or inspected, even during a retry.
function registry() {
  const refs = new Map([[ghcr.image + '@' + digest, index]]);
  const state = { refs, latest: release, published: release, sha: ghcr.sha };
  state.run = (command, ...args) => {
    if (command === 'gh') {
      if (args[1].includes('/commits/')) {
        assert.equal(args[1], 'repos/' + ghcr.repo + '/commits/refs/tags/' + state.published.tag_name,
          'resolve the complete refs/tags reference to the commit, including for annotated tags');
        return state.sha;
      }
      if (args[1].includes('/releases/tags/')) return JSON.stringify(state.published);
      assert.equal(args[1], 'repos/' + ghcr.repo + '/releases/latest');
      if (!state.latest) throw new Error('release service unavailable');
      return JSON.stringify(state.latest);
    }
    if (command === 'skopeo') {
      if (state.hubError) throw new Error('mirror unavailable');
      const src = args.at(-2).slice('docker://'.length);
      const dest = args.at(-1).slice('docker://'.length);
      const copy = refs.get(src);
      refs.set(dest, copy);
      refs.set(hub.image + '@' + copy.digest, copy);
      return;
    }
    assert.equal(command, 'docker');
    const ref = args.at(-1);
    const current = refs.get(ref);
    assert.ok(current, 'missing registry entry ' + ref);
    if (args[2] === 'inspect') return JSON.stringify(current);
    assert.equal(args[2], 'create');
    for (let i = 3; i < args.length - 1; i += 2) {
      assert.equal(args[i], '--tag');
      const tag = args[i + 1];
      refs.set(tag, state.corruptWrite || tag === state.corruptTag ? { ...current, digest: other } : current);
    }
  };
  return state;
}

test('test builds publish only short and full commit tags for the same GHCR index', () => {
  const state = registry();
  const sha = '0123456789abcdef'.repeat(2) + '01234567';
  const build = { ...ghcr, sha, version: 'test-0123456789ab' };
  publish('test', build, state.run);
  assert.deepEqual([...state.refs.keys()].sort(), [
    ghcr.image + '@' + digest, ghcr.image + ':' + build.version, ghcr.image + ':test-' + sha,
  ].sort());
  for (const entry of state.refs.values()) assert.equal(entry.digest, digest);
  for (const invalid of [{ sha: sha.slice(0, 12) }, { sha: 'z'.repeat(40) },
    { version: 'latest' }, { version: 'release' }, { version: 'test-000000000000' }, { image: hub.image }]) {
    const clean = registry();
    assert.throws(() => publish('test', { ...build, ...invalid }, clean.run), /test image/);
    assert.equal(clean.refs.size, 1);
  }
});

test('a partial alias update cannot report success and retry repairs it', () => {
  for (const tag of ['release', 'latest', 'test-' + ghcr.sha, 'test-' + ghcr.sha.slice(0, 12)]) {
    const state = registry();
    const testBuild = tag.startsWith('test-');
    const action = testBuild ? 'test' : 'promote';
    const build = testBuild ? { ...ghcr, version: 'test-' + ghcr.sha.slice(0, 12) } : ghcr;
    if (!testBuild) publish('version', ghcr, state.run);
    state.corruptTag = ghcr.image + ':' + tag;
    assert.throws(() => publish(action, build, state.run), /digest mismatch/);
    delete state.corruptTag;
    publish(action, build, state.run);
    assert.equal(state.refs.get(ghcr.image + ':' + tag).digest, digest);
  }
});

test('a failed mirror can retry by digest independently of the GHCR release', () => {
  const state = registry();
  assert.equal(publish('version', ghcr, state.run), true);
  assert.equal(publish('promote', ghcr, state.run), true);
  state.hubError = true;
  assert.throws(() => publish('mirror', hub, state.run), /mirror unavailable/);
  assert.equal(state.refs.get(ghcr.image + ':latest').digest, digest);
  assert.equal(state.refs.has(hub.image + ':latest'), false);
  state.hubError = false;
  publish('mirror', hub, state.run);
  publish('promote', hub, state.run);
  assert.equal(state.refs.get(hub.image + ':latest').digest, digest);
  assert.equal(state.refs.has(hub.image + ':release'), false);
});

test('retrying an old mirror after a same-tag rebuild cannot replace the new Hub version', () => {
  const state = registry();
  publish('version', ghcr, state.run);
  publish('promote', ghcr, state.run);
  state.hubError = true;
  assert.throws(() => publish('mirror', hub, state.run), /mirror unavailable/);
  state.hubError = false;

  state.refs.set(ghcr.image + '@' + other, { ...index, digest: other });
  publish('version', { ...ghcr, digest: other }, state.run);
  publish('promote', { ...ghcr, digest: other }, state.run);
  publish('mirror', { ...hub, digest: other }, state.run);
  publish('promote', { ...hub, digest: other }, state.run);

  assert.throws(() => publish('mirror', hub, state.run), /digest mismatch/);
  assert.equal(state.refs.get(hub.image + ':1.2.3').digest, other);
  assert.equal(state.refs.get(hub.image + ':latest').digest, other);
});

test('Hub requires both stable GHCR tags to match the copied version', () => {
  for (const tag of ['release', 'latest']) {
    const state = registry();
    publish('version', ghcr, state.run);
    publish('promote', ghcr, state.run);
    publish('mirror', hub, state.run);
    state.refs.set(ghcr.image + ':' + tag, { ...index, digest: other });
    assert.throws(() => publish('promote', hub, state.run), /digest mismatch/);
    assert.equal(state.refs.has(hub.image + ':latest'), false);
    assert.equal(state.refs.has(hub.image + ':release'), false);
  }
});

test('every registry write rechecks the release and commit even on a retry', () => {
  for (const change of [{ sha: '2'.repeat(40) }, { published: { ...release, draft: true } }]) {
    for (const [action, target] of [['version', ghcr], ['promote', ghcr], ['mirror', hub], ['promote', hub]]) {
      const state = registry();
      if (action !== 'version') publish('version', ghcr, state.run);
      if (target === hub) publish('promote', ghcr, state.run);
      if (target === hub && action === 'promote') publish('mirror', hub, state.run);
      const before = new Map(state.refs);
      Object.assign(state, change);
      assert.throws(() => publish(action, target, state.run), /tag moved|published/);
      assert.deepEqual(state.refs, before);
    }
  }
});

test('promotion pins the signed digest if a registry tag changes during the release lookup', () => {
  const state = registry();
  publish('version', ghcr, state.run);
  publish('promote', ghcr, (command, ...args) => {
    if (command === 'gh') state.refs.set(ghcr.image + ':1.2.3', { ...index, digest: other });
    return state.run(command, ...args);
  });
  assert.equal(state.refs.get(ghcr.image + ':latest').digest, digest);
});

test('publication and promotion both check the current stable release', () => {
  const releases = [release, { ...release, tag_name: 'v1.2.4' },
    { ...release, prerelease: true }, { ...release, draft: true }];
  for (const stable of [true, false]) {
    for (const before of releases) {
      for (const after of releases) {
        const state = registry();
        state.latest = before;
        const eligible = publish('version', { ...ghcr, stable }, state.run);
        assert.equal(eligible, stable && before === release);
        assert.equal(state.refs.get(ghcr.image + ':1.2.3').digest, digest);
        state.latest = after;
        if (eligible) publish('promote', ghcr, state.run);
        for (const name of ['latest', 'release']) {
          assert.equal(state.refs.has(ghcr.image + ':' + name), stable && before === release && after === release);
        }
      }
    }
  }
});

test('a prerelease tag stays versioned even if marked as a full release', () => {
  const state = registry();
  state.latest = { ...release, tag_name: 'v1.2.3-rc.1' };
  state.published = state.latest;
  const candidate = { ...ghcr, version: '1.2.3-rc.1' };
  assert.equal(publish('version', candidate, state.run), false);
  assert.equal(publish('promote', candidate, state.run), false);
  assert.equal(state.refs.has(ghcr.image + ':release'), false);
  assert.equal(state.refs.has(ghcr.image + ':latest'), false);
});

test('a stale version, failed lookup or invalid digest fails closed before promotion', () => {
  const state = registry();
  publish('version', ghcr, state.run);
  state.latest = null;
  assert.throws(() => publish('promote', ghcr, state.run), /unavailable/);
  state.latest = release;
  state.refs.set(ghcr.image + ':1.2.3', { ...index, digest: other });
  assert.throws(() => publish('promote', ghcr, state.run), /digest mismatch/);
  assert.equal(state.refs.has(ghcr.image + ':latest'), false);
  assert.throws(() => publish('check', { ...ghcr, digest: '' }, state.run), /digest/);
});

test('a registry that rewrites a digest cannot report success', () => {
  const state = registry();
  state.corruptWrite = true;
  assert.throws(() => publish('version', ghcr, state.run), /digest mismatch/);
  assert.equal(state.refs.has(ghcr.image + ':latest'), false);
});
