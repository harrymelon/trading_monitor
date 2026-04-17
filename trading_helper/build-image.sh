#!/bin/bash
set -e

if [ -z "$1" ]; then
  echo "Error: version argument is missing."
  echo "Usage: ./deploy.sh <version>"
  exit 1
fi

version=$1
name=trading_helper

region=${DOCKER_REGISTRY_REGION:-"registry.ap-southeast-1.aliyuncs.com"}
registry_user=${DOCKER_REGISTRY_USER:-""}
registry_ns=${DOCKER_REGISTRY_NS:-""}

GOOS=linux GOARCH=amd64 go build -buildvcs=false -o output/${name}_linux

open /Applications/Docker.app

docker build -t $name:$version .

docker login --username=${registry_user} ${region}

docker tag $name:$version ${region}/${registry_ns}/$name:$version

docker push ${region}/${registry_ns}/$name:$version