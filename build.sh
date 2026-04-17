#!/bin/bash
set -e

if [ -z "$1" ]; then
  echo "Usage: ./build.sh <version>"
  exit 1
fi

version="$1"
name="trading_monitor"

# Load env for registry config
if [ -f .env ]; then
  export $(cat .env | grep -v '^#' | grep -v '^$' | xargs)
fi

region="${DOCKER_REGISTRY_REGION}"
registry_user="${DOCKER_REGISTRY_USER}"
registry_ns="${DOCKER_REGISTRY_NS}"

DOCKER_BUILDKIT=1 docker build --platform linux/amd64 -t "${name}:${version}" .

if [ -n "${registry_user}" ] && [ -n "${region}" ]; then
  docker login --username="${registry_user}" "${region}"
  docker tag "${name}:${version}" "${region}/${registry_ns}/${name}:${version}"
  docker push "${region}/${registry_ns}/${name}:${version}"
  echo "Done: ${region}/${registry_ns}/${name}:${version}"
else
  echo "Built locally: ${name}:${version}"
  echo "Set DOCKER_REGISTRY_* in .env to push to registry"
fi
