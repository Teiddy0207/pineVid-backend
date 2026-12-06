#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
export DOCKER_BUILDKIT=1

VERSION=0.0.18
IMAGE=ghcr.io/teiddy0207/pipevid-backend:$VERSION

docker build -f Dockerfile -t "$IMAGE" . --progress=plain \
  --build-arg APP_VERSION="$VERSION" \
  --build-arg GIT_COMMIT="$(git rev-parse --short=12 HEAD)" \
  --build-arg BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

docker push $IMAGE

# Keep the image and BuildKit cache for subsequent builds.
