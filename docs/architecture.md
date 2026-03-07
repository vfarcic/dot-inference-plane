# Architecture

## Overview

dot-inference-plane (dot-ip) is a self-managed inference-as-a-service platform that runs in a Kubernetes control plane cluster. It provides a Web UI and REST API that abstracts away infrastructure complexity. Under the hood, it creates Crossplane custom resources to provision GPU clusters and deploy LLM models.

```
┌─ Control Plane Cluster ──────────────────────────────┐
│                                                       │
│  ┌─────────────┐  ┌───────────┐  ┌────────────────┐ │
│  │ dot-ip       │  │ Crossplane │  │ Crossplane     │ │
│  │ (API + UI)   │  │ Core       │  │ Providers &    │ │
│  │              │  │            │  │ Compositions   │ │
│  └──────┬───────┘  └─────┬─────┘  └───────┬────────┘ │
│         │                │                 │          │
│         │  Creates CRs   │  Reconciles     │          │
│         └───────────────►│◄────────────────┘          │
│                          │                            │
└──────────────────────────┼────────────────────────────┘
                           │ Provisions & manages
              ┌────────────┼────────────┐
              ▼            ▼            ▼
       ┌──────────┐ ┌──────────┐ ┌──────────┐
       │ GPU      │ │ GPU      │ │ GPU      │
       │ Cluster  │ │ Cluster  │ │ Cluster  │
       └──────────┘ └──────────┘ └──────────┘
```

## Tech Stack

| Component | Choice |
|-----------|--------|
| Backend API | Go (net/http, client-go) |
| Web UI | React + Vite + TypeScript + Tailwind + shadcn/ui |
| State | Kubernetes CRs (no database) |
| Installation | Helm chart |
| Container | Multi-stage Docker build (Node → Go → distroless) |

## Key Design Decisions

**Stateless API server** — All state lives in Kubernetes custom resources (Crossplane). The API server reads/writes CRs and has no database.

**Embedded UI** — The React SPA is built at Docker image build time and embedded into the Go binary via `//go:embed`. A single binary serves both API and UI.

**Embedded catalog** — The model catalog (`catalog/models.yaml`) is embedded into the Go binary via `//go:embed`. It can be overridden at runtime via a ConfigMap.

**Auth model** — Bearer token authentication. The token is stored in a Kubernetes Secret and read dynamically (supports rotation without restart). Auth wraps only `/api/` routes; health endpoints and the UI are public.

## Request Flow

1. Browser loads the React SPA from `/` (no auth required)
2. User logs in with an admin token (stored in `sessionStorage`)
3. UI makes API calls to `/api/v1/*` with `Authorization: Bearer <token>`
4. Go API validates the token against the K8s Secret
5. API reads/writes Kubernetes custom resources via client-go
6. Crossplane reconciles CRs into cloud infrastructure
