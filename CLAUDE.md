# Project Guidelines

## Kubernetes

- Always use `./kubeconfig.yaml` as the kubeconfig file.
- When creating a local cluster (e.g., KinD), configure it to write the kubeconfig to `./kubeconfig.yaml`.
- When running kubectl, helm, or any tool that talks to the cluster, set `KUBECONFIG=./kubeconfig.yaml`.
