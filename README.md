# company-service
Company and membership management microservice for the Mi platform.

## Local development with kind

### Prerequisites

- Docker
- kind
- kubectl
- Bash (Git Bash on Windows)
- A running `mi` cluster with Envoy Gateway, initialized using `kind/bootstrap.sh` from the general repository.

### Deploy locally

Run from the repository root:

```bash
./bootstrap.sh
```

The script builds the production Docker image, assigns a timestamp-based tag, loads the image into the local kind cluster, applies the Kubernetes manifests and waits for the deployment rollout to complete.

Run the same script again to deploy an updated version.

### Verify the deployment

```bash
kubectl --context kind-mi get pods
kubectl --context kind-mi get deployment company-membership
curl http://localhost:8080/api/company-membership/v1/ping
```

The deployment runs three replicas and uses startup, readiness and liveness probes. External API traffic is routed through the shared Envoy Gateway to the internal ClusterIP Service.

### Deployment files

- `bootstrap.sh` – local deployment entry point.
- `build-image.sh` – builds and loads the Docker image.
- `deployment/kind/apply.sh` – applies the manifests with the specified image and verifies the rollout.
- `deployment/kind/deployment.yaml` – application deployment and health probes.
- `deployment/kind/service.yaml` – internal Kubernetes Service.
- `deployment/kind/http-route.yaml` – gateway routing and URL rewriting.
## Helm deployment

The Helm chart is located in `charts/company-membership`.

It includes:
- Deployment with configurable replicas and rolling updates.
- ClusterIP Service.
- HTTPRoute with URL rewriting through the shared Envoy Gateway.
- ConfigMap with automatic pod rollout on configuration changes.
- Startup, readiness and liveness probes.
- Configurable resource requests and limits.

### Environment configuration

| File | Purpose |
| --- | --- |
| `values.yaml` | Shared defaults |
| `values-local.yaml` | Local kind deployment |
| `values-staging.yaml` | Staging environment |
| `values-production.yaml` | Production environment |

Staging and production require an explicit image repository and tag.
The container registry and image tag are supplied at deployment time.

### Validate the chart

```bash
helm lint charts/company-membership -f charts/company-membership/values-local.yaml

helm template company-membership charts/company-membership \
  -f charts/company-membership/values-local.yaml
```

### Local Helm deployment

The shared kind cluster and Envoy Gateway must already exist.
The image must be built and loaded into the kind cluster before installation.

```bash
docker build --target production -t company-membership:helm-dev .
kind load docker-image company-membership:helm-dev --name mi

helm upgrade --install company-membership charts/company-membership \
  --kube-context kind-mi \
  --namespace default \
  -f charts/company-membership/values-local.yaml \
  --set-string image.tag=helm-dev \
  --wait \
  --timeout 3m
```

Do not install this release over an existing manually managed Deployment,
Service or HTTPRoute with the same name. Existing resources must first
be migrated or removed in a coordinated manner.

Verify the service:

```bash
kubectl --context kind-mi get deployments,pods
curl http://localhost:8080/api/company-membership/v1/ping
```

### Release management

```bash
helm history company-membership --kube-context kind-mi -n default
helm rollback company-membership 1 --kube-context kind-mi -n default --wait
helm uninstall company-membership --kube-context kind-mi -n default
```

The existing manifest-based local deployment remains supported until
the migration to Helm is completed.
