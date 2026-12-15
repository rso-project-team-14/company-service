#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
IMAGE="${1:?Docker image must be specified}"

kubectl --context kind-mi apply -f "$DIR/service.yaml"
kubectl --context kind-mi apply -f "$DIR/http-route.yaml"

kubectl --context kind-mi set image \
    -f "$DIR/deployment.yaml" \
    company-membership="$IMAGE" \
    --local -o yaml |
    kubectl --context kind-mi apply -f -

kubectl --context kind-mi rollout status \
    deployment/company-membership --timeout=120s