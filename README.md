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