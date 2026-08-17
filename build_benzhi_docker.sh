#!/usr/bin/env sh
set -eu

IMAGE_NAME="${1:-ygw-go-08-01:benzhi}"
docker buildx build --load --platform "${TARGET_PLATFORM:-linux/amd64}" -f benzhi.Dockerfile -t "$IMAGE_NAME" .
