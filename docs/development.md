# Development Setup

## Prerequisites

- Go 1.25+
- Node.js 22+
- Docker
- `kubectl`, `helm`, `kind`

## Project Structure

```
api/          Go API server
ui/           React SPA (Vite + TypeScript + Tailwind + shadcn)
catalog/      Model catalog source data
chart/        Helm chart
setup/        Setup container for bootstrapping
```

## Running Locally

### API Server

```bash
cd api
ADMIN_TOKEN=dev-token go run ./cmd/server
```

The server starts on `:8080`. Health endpoints (`/healthz`, `/readyz`) work without a K8s connection.

### UI Dev Server

In a separate terminal:

```bash
make dev-ui
```

This starts the Vite dev server with hot reload and proxies `/api` requests to `http://localhost:8080`.

### Full Stack (Docker)

Build the app image:

```bash
make build-app
```

Build the UI separately (if needed):

```bash
make build-ui
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `build-app` | Build the app Docker image |
| `build-setup` | Build the setup container image |
| `build-ui` | Install UI deps and build (`npm ci && npm run build`) |
| `dev-ui` | Start UI dev server with hot reload |
| `helm-lint` | Lint the Helm chart |
| `helm-template` | Render Helm templates to stdout |
| `bootstrap` | Build images and create full local environment |
