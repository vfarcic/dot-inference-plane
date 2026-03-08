# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**dot-inference-plane** (dot-ip) is a self-managed inference-as-a-service platform. Users deploy LLM models on their own infrastructure through a Web UI and REST API. All state lives in Kubernetes custom resources (no database). The Go API server embeds the React SPA into a single binary.

## Build & Development Commands

### Local Development (two terminals)

```bash
# Terminal 1: API server
cd api && ADMIN_TOKEN=dev-token KUBECONFIG=./kubeconfig.yaml go run ./cmd/server

# Terminal 2: UI dev server (Vite, proxies /api to localhost:8080)
make dev-ui
```

### Build

```bash
make build-app          # Docker image (multi-stage: Node → Go → distroless)
make build-ui           # UI only: cd ui && npm ci && npm run build
make build-setup        # Setup container image
```

### Helm

```bash
make helm-lint          # Lint chart
make helm-template      # Render templates
```

### Full Local Environment

```bash
make bootstrap          # Builds images, creates KinD cluster, installs Crossplane + dot-ip
```

Bootstrap writes kubeconfig to `./kubeconfig.yaml`. After bootstrap, the admin token and app URL are printed to stdout.

### Tests

No test suite exists yet (planned for Milestone 10).

## Kubernetes

- Always use `./kubeconfig.yaml` as the kubeconfig file.
- When creating a local cluster (e.g., KinD), configure it to write the kubeconfig to `./kubeconfig.yaml`.
- When running kubectl, helm, or any tool that talks to the cluster, set `KUBECONFIG=./kubeconfig.yaml`.

## Architecture

### Tech Stack

- **API**: Go 1.25 with stdlib `net/http` (no web framework), `client-go` for K8s
- **UI**: React 19 + TypeScript + Vite + Tailwind CSS + shadcn/ui
- **Infra**: Helm chart, KinD for local dev, Crossplane for cloud resource provisioning
- **Runtime image**: `gcr.io/distroless/static-debian12:nonroot`

### Key Architecture Patterns

- **Embedded SPA**: React build output is embedded into the Go binary via `//go:embed` in `api/cmd/server/main.go`
- **Dynamic Forms**: `GET /api/v1/schemas/{group}/{version}/{resource}` returns normalized CRD OpenAPI schemas that the UI renders as forms — no hardcoded form fields
- **SSE for Real-time**: `api/internal/sse/broadcaster.go` fans out K8s watch events to all connected clients via `GET /api/v1/events`
- **Bearer Token Auth**: Middleware reads token from K8s Secret (hot-reloaded) or falls back to `ADMIN_TOKEN` env var for local dev
- **CRs as State**: Clusters, models, and providers are Kubernetes custom resources managed via Crossplane compositions

### Code Layout

```
api/cmd/server/main.go          # Entry point: routes, watchers, embedded UI
api/internal/
  handler/                       # HTTP handlers (catalog, cluster, model, provider, schema, events, health, ui)
  catalog/                       # Hugging Face Hub API client, VRAM estimation
  k8s/                           # Kubernetes client initialization
  sse/                           # SSE broadcaster
  middleware/                    # Auth + logging middleware
  config/                        # Env-based configuration
  types/                         # Domain types

ui/src/
  pages/                         # Route pages (Login, Catalog, Clusters, Providers, Models, etc.)
  components/                    # Reusable components (DynamicForm, ModelCard, Layout)
  hooks/                         # Custom hooks (useAuth, useClusters, useModels, useSSE, etc.)
  api/                           # API client

chart/dot-inference-plane/       # Helm chart (Deployment, Service, RBAC, Ingress)
setup/                           # Bootstrap container (KinD + Crossplane + providers)
```

### API Routes

All `/api/*` routes require Bearer token auth. Health endpoints and UI are public.

- **Catalog**: `GET /api/v1/catalog` (search HF Hub), `GET /api/v1/catalog/{id...}` (model details + VRAM data)
- **Clusters**: CRUD at `/api/v1/clusters[/{namespace}/{name}]`, plus `/api/v1/namespaces` and `/api/v1/compositions/...`
- **Providers**: CRUD at `/api/v1/providers[/{name}]` (AWS, GCP, Azure)
- **Models**: CRUD at `/api/v1/models[/{namespace}/{name}]`
- **Schemas**: `GET /api/v1/schemas/{group}/{version}/{resource}` (dynamic form generation)
- **Events**: `GET /api/v1/events` (SSE stream)

### Environment Variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `PORT` | `8080` | API server listen port |
| `NAMESPACE` | `dot-inference-plane` | K8s namespace for platform resources |
| `ADMIN_TOKEN` | (empty) | Static auth token for local dev |
| `ADMIN_TOKEN_SECRET` | `admin-token` | K8s Secret name holding the auth token |
| `ADMIN_TOKEN_SECRET_KEY` | `token` | Key within the Secret |
| `KUBECONFIG` | (default) | Path to kubeconfig file |

### Watched CRDs

The API server runs watchers (goroutines) that push SSE events for:
- `clusters.devopstoolkit.ai/v2`
- `llminferences.inference.devopstoolkit.ai/v1alpha1`
- `clusterproviderconfigs` from AWS, GCP, Azure Crossplane providers
