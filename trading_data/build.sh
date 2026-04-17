#!/bin/bash

set -euo pipefail

if [ -z "${1:-}" ]; then
  echo "Error: version argument is missing."
  echo "Usage: ./build.sh <version>"
  exit 1
fi

version="$1"
name="trading_data"

region="${DOCKER_REGISTRY_REGION:-"registry.ap-southeast-1.aliyuncs.com"}"
registry_user="${DOCKER_REGISTRY_USER:-""}"
registry_ns="${DOCKER_REGISTRY_NS:-""}"

DOCKER_BUILDKIT=1 docker build \
  --platform linux/amd64 \
  -t "${name}:${version}" .
docker login --username="${registry_user}" "${region}"
docker tag "${name}:${version}" "${region}/${registry_ns}/${name}:${version}"
docker push "${region}/${registry_ns}/${name}:${version}"

echo "Done: ${region}/${registry_ns}/${name}:${version}"
