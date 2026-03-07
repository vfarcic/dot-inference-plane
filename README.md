# dot-inference-plane

Self-managed inference-as-a-service platform. Deploy LLM models on your own infrastructure through a Web UI and REST API — no Kubernetes expertise required.

## Quickstart

```bash
git clone https://github.com/vfarcic/dot-inference-plane.git
cd dot-inference-plane
make bootstrap
```

Access the UI at `http://dot-ip.127.0.0.1.nip.io` and retrieve your admin token:

```bash
kubectl get secret admin-token -n dot-inference-plane -o jsonpath='{.data.token}' | base64 -d; echo
```

## Documentation

See the [docs/](docs/) directory:

- [Quickstart](docs/quickstart.md) — get up and running
- [Development](docs/development.md) — local dev setup
- [Architecture](docs/architecture.md) — how it works
- [Model Catalog](docs/catalog.md) — browsing and customizing models
