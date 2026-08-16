#!/bin/sh
set -eu
p=${1:-linux/arm64}; image=work-flow:benzhi; c=work-flow-$$
trap 'docker rm -f "$c" >/dev/null 2>&1 || true' EXIT
docker build --platform "$p" -f benzhi.Dockerfile -t "$image" .
docker run -d --platform "$p" --name "$c" "$image" >/dev/null
docker exec "$c" go build ./...
docker exec "$c" go run ./cmd/workflow-view ./examples/release.json
