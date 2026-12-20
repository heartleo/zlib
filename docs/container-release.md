# Container releases

For installation and local builds, see [Web UI and Docker](web.md).
The release owner publishes the GitHub draft. The
[Container Images workflow](../.github/workflows/images.yml) handles the registries.

## Choose an image tag

Use `ghcr.io/heartleo/zlib` with one of these references. Version numbers
and commit IDs below are examples.

| Reference | Updated by |
| --- | --- |
| `:latest`, `:release` | The current stable GitHub Release. Both track the same signed index. |
| `:1.2.3` | The published Git tag `v1.2.3`, including when a newer version exists. |
| `:1.2.3-rc.1` | That exact prerelease. Prereleases never move the stable tags. |
| `:test-0123456789ab`, `:test-<full-commit-sha>` | A manual test build of a passing main commit. Both tags select the same test index. |
| `@sha256:<index-digest>` | An exact multi-platform build, even after a tag moves. |

The [Docker metadata conventions](https://github.com/docker/metadata-action#typesha)
allow short and full commit IDs. Use the full ID to distinguish commits
that share the first 12 characters. A Git commit identifies source code.
Rebuilding the same commit can change the image, so [pin the index digest](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry#pulling-container-images)
for a reproducible deployment.

## Prepare the registries

- GHCR uses the repository's workflow token. If the package already exists,
  grant this repository Actions write access to it. After the first push,
  [make the package public](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility)
  and check that an anonymous pull succeeds. Repository visibility and
  package visibility are separate settings.
- For an optional Docker Hub mirror, create the `zlib` repository under the
  Docker Hub account. Set both Actions secrets `DOCKERHUB_USERNAME` and
  `DOCKERHUB_TOKEN` with permission to push there. Leave both unset for
  GHCR alone. A partial configuration fails the mirror job. Docker Hub
  mirrors version tags and `latest`. The `release` alias is specific to GHCR.

## Test the current main build on GHCR

After the push CI run passes, select **Actions → Test Container Image → Run
workflow** on `main` or run the following command with repository write access.

```sh
gh workflow run image-test.yml --ref main
```

The [test workflow](../.github/workflows/image-test.yml) uses the release
build and smoke checks. It publishes `test-` tags for the first 12 and all
40 hexadecimal characters of the commit SHA, then checks both against
the built digest. Two fresh runners pull the short tag and run the Compose
checks on native amd64 and arm64. Copy the references and digest from the
publish job summary.

Test images have no GitHub release attestation. The test workflow only
updates test tags on GHCR. Use a separate Compose project and fresh
volumes when testing an upgrade.

## Publish

1. Follow [Releasing](versioning.md#releasing). For changes affecting the
   image, `ci-ok` requires native container tests on both Linux targets. The
   [Release workflow](../.github/workflows/release.yml) checks the tip of
   `main`, builds the draft and signs `checksums.txt`. Wait for it to finish.
2. Review the draft and publish it in GitHub. The
   [published event](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#release)
   covers stable releases and prereleases. Publishing through another workflow
   with its default [workflow token](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow)
   can suppress this event.
3. Open **Actions → Container Images** for the tag. The run checks the
   release workflow's signed checksums against the exact tag and commit.
   It builds the tagged source, verifies the Linux amd64 and arm64 index
   on GHCR, runs the amd64 binary and Compose smoke test by digest, and
   checks the arm64 executable's ELF header. It signs the index before
   assigning its version tag. Each tag write rechecks the published
   release and its commit.
4. Check the verified digest in the run summary. The version tag omits
   the leading `v`. Only a stable `vX.Y.Z` matching GitHub's
   [latest release](https://docs.github.com/en/rest/releases/releases#get-the-latest-release)
   can advance `latest` and `release`. The workflow repeats the check under
   the promotion lock
   and [copies the index by digest](https://docs.docker.com/reference/cli/docker/buildx/imagetools/create/).
   A prerelease flag or suffix rules out promotion.

## Verify a published image

Use the release tag in place of `vX.Y.Z` and the full index digest from
the summary in place of `sha256:<digest>`. The
[GitHub CLI](https://cli.github.com/manual/gh_attestation_verify) checks
the image attestation stored on GitHub. The three inspection commands should
show the same digest and both Linux targets for the current stable release.

```sh
repo=heartleo/zlib
image=ghcr.io/$repo
tag=vX.Y.Z
digest='sha256:<digest>'
commit=$(gh api "repos/$repo/commits/refs/tags/$tag" --jq .sha)
gh attestation verify "oci://$image@$digest" --repo "$repo" \
  --signer-workflow "$repo/.github/workflows/images.yml" \
  --source-ref "refs/tags/$tag" --source-digest "$commit"
docker buildx imagetools inspect "$image:${tag#v}"
docker buildx imagetools inspect "$image:latest"
docker buildx imagetools inspect "$image:release"
docker run --rm "$image@$digest" version
```

## Recover a failed run

- Registries can accept one tag and reject the next. The workflow reads
  each alias back and fails on a missing or mismatched digest. Rerun the
  failed promotion to repair both tags if the release is still current.
  For a failed test publication, rerun the test workflow on current main.
- For a transient error, rerun the failed jobs. This reuses the verified
  index if the `images` job succeeded. The Docker Hub mirror runs after
  GHCR publication and any eligible promotion. Correct the Docker Hub
  permissions or remove both secrets before retrying. If the same release
  was rebuilt, retry the run for the current GHCR digest. A mirror retry
  checks the GHCR version before copying and both stable GHCR tags before promotion.
- If several releases overlap, GitHub can replace a pending promotion or
  mirror job. Check the latest stable release and rerun the affected job
  for the current GHCR digest if its tag is missing.
- For a missing run, start the workflow on the published tag with
  `gh workflow run images.yml --ref vX.Y.Z`. The same checks apply to manual
  runs. A new build can produce a different digest. Record the verified
  digest when pinning deployments.
- If the tag moved, the checksums lack matching provenance, or the
  registry digest differs, compare the Release and Container Images runs
  with the signed commit. Investigate the mismatch before retrying. If
  the source needs a fix, release a new version through the normal gates.
- To roll back a deployment, set `ZLIB_IMAGE` to the previous verified
  `ghcr.io/heartleo/zlib@sha256:<digest>` and run
  `docker compose up -d --pull always`. Preserve the data volumes.
