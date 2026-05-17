# colourwave-operator

A Kubernetes operator learning project. Manages the `ColourWave` CRD, a demo Go web app, and a control panel UI.

## Repository Structure

```
app/                        # Demo web app (standalone Go module)
ui/                         # Operator control panel (shares root module)
api/v1alpha1/               # ColourWave CRD types
internal/controller/        # Reconcile loop
config/samples/             # Example ColourWave CR
dist/chart/                 # Generated Helm chart
```

## Dev Environment

Open in VS Code — the devcontainer provides Go, kubebuilder, kubectl, helm, and git+SSH.

> Note: update the Podman socket path in `.devcontainer/devcontainer.json` if your UID differs from 501.

## ColourWave CRD

```yaml
apiVersion: colourwave.lizardnode.com/v1alpha1
kind: ColourWave
metadata:
  name: my-instance
  namespace: colourwave
spec:
  state: running       # running | stopped
  version: v0.1.1      # image tag in Harbor
  colour: "#3498db"    # background colour for the app
  replicas: 3
```

The operator manages a Deployment, Service, and Ingress per CR.
Each instance is exposed at `https://<name>.lizardnode.com`.

## App

The demo app is a Go HTTP server that displays the version and pod hostname on a coloured background. It logs every request as structured JSON.

Build and push (from repo root, on host):
```bash
podman build --platform linux/amd64 -f app/Containerfile \
  -t harbor.lizardnode.com/colourwave/app:v0.1.1 app/
podman push harbor.lizardnode.com/colourwave/app:v0.1.1
```

## UI

The control panel lists all ColourWave instances and allows start/stop, version changes, and replica scaling. Available at `https://colourwave-ui.lizardnode.com`.

Build and push (from repo root, on host):
```bash
podman build --platform linux/amd64 -f ui/Containerfile \
  -t harbor.lizardnode.com/colourwave/ui:v0.1.1 .
podman push harbor.lizardnode.com/colourwave/ui:v0.1.1
```

## Operator

### Development

```bash
make manifests generate   # Regenerate CRDs and deepcopy after type changes
make build                # Compile
make test                 # Run controller tests
make run                  # Run locally against current kubeconfig
```

### Release

```bash
# Build and push operator image (from host)
make docker-build docker-push \
  IMG=harbor.lizardnode.com/colourwave/operator:v0.1.0

# Package and push Helm chart
helm package dist/chart/
helm registry login harbor.lizardnode.com
helm push colourwave-operator-*.tgz oci://harbor.lizardnode.com/colourwave
```

### Deploy (via k3s-home-lab)

The operator is deployed via the `k3s-home-lab` repo Helm deploy script. See `k3s-home-lab/manifests/colourwave-operator/`.
