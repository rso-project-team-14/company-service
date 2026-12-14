#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

NAME=company-membership
TAG=dev-$(date +%s)
IMAGE="$NAME:$TAG"

docker build --target production -t "$IMAGE" "$DIR"
kind load docker-image "$IMAGE" --name mi

bash "$DIR/deployment/kind/apply.sh" "$IMAGE"

echo "Deployed image: $IMAGE"