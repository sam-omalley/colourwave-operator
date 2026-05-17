# colourwave-operator


## Notes

- You must change the path to your docker/podman socket in .devcontainer/devcontainer.json
- API reference: pkg.go.dev


# Helm Chart

Build the installer bundle:

```
make build-installer IMG=<registry>/<project:tag>
```

Generate the Helm chart from kustomize output:

```
kubebuilder edit --plugins=helm/v2-alpha
```

To regenerate preserved files (except Chart.yaml), use `--force`:

```
kubebuilder edit --plugins=helm/v2-alpha
```

## Create a deployment

```
helm package dist/chart/
helm registry login harbor.lizardnode.com
helm push colourwave-operator-*.tgz oci://harbor.lizardnode.com/colourwave
```