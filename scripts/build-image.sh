#!/usr/bin/env bash
# Build an untagged GHCR index. The caller decides when to sign and tag it.
set -euo pipefail

image=${IMAGE:?missing image name}
version=${VERSION:?missing binary version}
revision=$(git rev-parse HEAD)

echo "$GH_TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
unset GH_TOKEN
docker buildx create --use
docker buildx build --platform linux/amd64,linux/arm64 \
  --output "type=registry,name=$image,push-by-digest=true" \
  --metadata-file "$RUNNER_TEMP/image.json" \
  --label "org.opencontainers.image.source=$GITHUB_SERVER_URL/$GITHUB_REPOSITORY" \
  --label "org.opencontainers.image.revision=$revision" \
  --label "org.opencontainers.image.version=$version" \
  --build-arg VERSION="$version" .
digest=$(jq -r '."containerimage.digest" // empty' "$RUNNER_TEMP/image.json")
arm64=$(node "$(dirname "$0")/image-release.mjs" check "$image" "$digest")

docker run --rm "$image@$digest" version | grep -Fx "zlib version $version"
sh scripts/docker-smoke.sh "$image@$digest"

# Pull the arm64 child separately. Classic Docker binds the index to amd64.
id=$(docker create --platform linux/arm64 --pull always "$image@$arm64")
trap 'docker rm "$id" >/dev/null' EXIT
docker cp "$id:/zlib" "$RUNNER_TEMP/zlib-arm64"
if ! LC_ALL=C readelf -h "$RUNNER_TEMP/zlib-arm64" | grep -Eq '^[[:space:]]*Machine:[[:space:]]*AArch64[[:space:]]*$'; then
  echo "::error::Expected an AArch64 ELF binary. Check TARGETARCH in the Docker build."
  exit 1
fi
echo "digest=$digest" >> "$GITHUB_OUTPUT"
