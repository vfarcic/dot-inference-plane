# PRD #1: MVP — Self-Managed Inference Platform

**Issue**: [#1](https://github.com/vfarcic/dot-inference-plane/issues/1)
**Priority**: High
**Status**: Not Started

---

## Problem

Teams wanting to run LLM inference on their own infrastructure face a steep learning curve. They must understand Kubernetes, Crossplane, GPU scheduling, vLLM, Gateway API, KEDA, and cloud-specific networking — just to deploy a single model. There is no self-managed platform that provides the simplicity of Baseten or Replicate while keeping everything in the user's own cloud.

## Solution

Build **dot-inference-plane** (dot-ip) — a self-managed inference-as-a-service platform that runs in a Kubernetes control plane cluster. It provides a Web UI and REST API that abstracts away all infrastructure complexity. Under the hood, it creates Crossplane custom resources via two existing projects:

- **crossplane-kubernetes** (`devopstoolkit.ai/v2 Cluster`) — provisions GPU-enabled K8s clusters on AWS/Azure/GCP
- **crossplane-inference** (`inference.devopstoolkit.ai/v1alpha1 LLMInference`) — deploys LLM inference workloads via vLLM Production Stack

**dot-ip is the UX layer only.** It never directly manages what's inside GPU clusters. Features related to GPU cluster internals or inference serving belong to the `crossplane-*` projects.

## Architecture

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
       │ (AWS)    │ │ (GCP)    │ │ (Azure)  │
       │ vLLM     │ │ vLLM     │ │ vLLM     │
       │ models   │ │ models   │ │ models   │
       └──────────┘ └──────────┘ └──────────┘
```

## Tech Stack

| Component | Choice | Justification |
|-----------|--------|---------------|
| Backend API | Go | Native K8s ecosystem, client-go, single binary |
| Web UI | React + Vite + TypeScript | Largest ecosystem, shadcn/ui, static embed in Go binary |
| Real-time | SSE (Server-Sent Events) | Simpler than WebSockets, works through standard LBs |
| Installation | Helm chart | Industry standard |
| Database | None (K8s CRs as state) | Stateless API server, all state in Crossplane CRs |
| Setup | Docker container | All tools baked in, single `docker run` to bootstrap |

## Success Criteria

- A user with zero Kubernetes knowledge can go from nothing to a running LLM inference endpoint in under 30 minutes (excluding cluster provisioning wait time)
- The setup container bootstraps a full control plane with one command
- Cloud providers can be connected entirely through the Web UI
- Models can be deployed from a curated catalog with one click
- All cluster and model status is visible in real-time without using kubectl

## Ownership Boundaries

| Concern | Owner | Examples |
|---------|-------|---------|
| GPU node pools, K8s versions, installed apps | **crossplane-kubernetes** | Node sizes, NVIDIA operator, vLLM stack, KEDA, Prometheus |
| Model serving, autoscaling, routing, inference config | **crossplane-inference** | Tensor parallelism, KEDA scaling, Gateway API, quantization |
| User experience, API, UI, setup, provider onboarding | **dot-inference-plane** | Dashboard, forms, status display, catalog, auth |

---

## Milestones

### Milestone 1: Project Scaffolding & Go API Server Skeleton
- [ ] Initialize Go module with project structure (`api/cmd/server/main.go`, `api/internal/`)
- [ ] Set up HTTP router with health endpoints (`/healthz`, `/readyz`)
- [ ] Implement K8s client initialization (in-cluster and out-of-cluster for dev)
- [ ] Add token-based auth middleware (reads admin token from K8s Secret)
- [ ] Verify: `go run` starts server, health endpoints respond, K8s client connects

### Milestone 2: Provider Management API
- [ ] `POST /api/v1/providers` — accepts cloud type + credentials, creates K8s Secret + ProviderConfig CR
- [ ] `GET /api/v1/providers` — lists connected providers with connection status
- [ ] `DELETE /api/v1/providers/{name}` — removes ProviderConfig + Secret
- [ ] Credential validation on connect (e.g., AWS STS GetCallerIdentity)
- [ ] Verify: can connect AWS/GCP/Azure provider via API and see status

### Milestone 3: Cluster Management API
- [ ] `POST /api/v1/clusters` — translates user input to `devopstoolkit.ai/v2 Cluster` CR with correct compositionSelector and auto-enabled apps (vllm, nvidia, keda, prometheus, envoyGateway)
- [ ] `GET /api/v1/clusters` — lists clusters with live status from CR conditions
- [ ] `GET /api/v1/clusters/{name}` — cluster details (provider, GPU config, node status)
- [ ] `DELETE /api/v1/clusters/{name}` — deletes Cluster CR
- [ ] Verify: create/list/delete clusters via API, status reflects CR state

### Milestone 4: Model Deployment API
- [ ] `POST /api/v1/models` — translates user input to `inference.devopstoolkit.ai/v1alpha1 LLMInference` CR (derives providerConfigName from cluster, auto-generates ingressHost)
- [ ] `GET /api/v1/models` — lists deployed models with status
- [ ] `GET /api/v1/models/{name}` — model details including endpoint URL
- [ ] `DELETE /api/v1/models/{name}` — deletes LLMInference CR
- [ ] Verify: deploy/list/delete models via API, endpoint URL is displayed

### Milestone 5: Model Catalog & SSE Events
- [ ] `GET /api/v1/catalog` — serves curated catalog of ~20 popular models with recommended GPU configs, metadata (params, license, use case)
- [ ] Create `catalog/models.yaml` with model entries (Qwen, Llama, Mistral, DeepSeek, BAAI embeddings, etc.)
- [ ] `GET /api/v1/events` — SSE stream pushing real-time status changes for providers, clusters, and models via K8s informers/watchers
- [ ] Verify: catalog returns model list; SSE stream delivers status updates when CRs change

### Milestone 6: React Web UI
- [ ] Initialize React + Vite + TypeScript project with shadcn/ui
- [ ] Login page (admin token authentication)
- [ ] Dashboard page (overview of providers, clusters, models)
- [ ] Providers page (connect/list/delete cloud providers)
- [ ] Clusters page (create/list/detail/delete GPU clusters with real-time status via SSE)
- [ ] Models page (deploy/list/detail/delete models with real-time status via SSE)
- [ ] Catalog page (browse models, search/filter, one-click deploy)
- [ ] OpenAI API endpoint display on model detail (URL + usage example)
- [ ] Verify: full user flow works — login → connect provider → create cluster → deploy model from catalog → see endpoint

### Milestone 7: Helm Chart & Application Dockerfile
- [ ] Multi-stage Dockerfile: build UI (node:22-alpine) → build Go (golang:1.23, embed UI) → runtime (distroless)
- [ ] Helm chart with: Deployment, Service, ServiceAccount, ClusterRole/Binding (RBAC for Cluster + LLMInference + ProviderConfig CRs), Ingress (optional), ConfigMap (catalog), Secret (admin token)
- [ ] `values.yaml` with sensible defaults
- [ ] Verify: `helm install` on a cluster with Crossplane deploys working platform

### Milestone 8: Setup Container
- [ ] Dockerfile with all tools: kubectl, helm, crossplane CLI, kind, cloud CLIs (aws, gcloud, az)
- [ ] `bootstrap.sh` — main entry point that orchestrates: detect mode (local/existing), create kind cluster if local, install Crossplane, install providers, install compositions (crossplane-kubernetes + crossplane-inference), install dot-ip via Helm, output URL + admin token
- [ ] Local dev mode: creates kind cluster automatically
- [ ] Production mode: connects to existing cluster via mounted kubeconfig
- [ ] Verify: `docker run` from scratch produces a working control plane with accessible Web UI

### Milestone 9: Tests & CI
- [ ] Unit tests for CR translation logic (provider → ProviderConfig, cluster input → Cluster CR, model input → LLMInference CR)
- [ ] Unit tests for auth middleware
- [ ] Integration tests against a kind cluster with CRDs installed (no real cloud resources)
- [ ] React component tests with React Testing Library
- [ ] GitHub Actions CI: lint, test (Go + UI), build Docker images
- [ ] Verify: all tests pass, CI pipeline is green

---

## Future PRDs (Post-MVP)

The following features should each become their own PRD once the MVP is complete. They are organized by priority.

### High Priority (P2) — Create PRDs first after MVP

- **CLI tool (`dot-ip`)** — Go CLI using cobra, shares types with API server. Commands: `dot-ip provider connect`, `dot-ip cluster create/list/delete`, `dot-ip model deploy/list/delete`
- **Monitoring dashboard** — Embedded metrics views (requests/sec, latency, GPU utilization, TTFT, tokens/sec, KV cache). Query Prometheus on GPU clusters. No Grafana dependency
- **API playground** — Test deployed models from the Web UI with streaming response support. Chat-style interface for LLM models
- **Autoscaling controls** — UI to configure min/max replicas and scaling metric (queue-depth vs kv-cache). *Requires cp-inf: expose scaling fields in XRD*
- **Scale-to-zero** — Stop GPU billing when models are idle. *Requires cp-inf: KEDA idle replicas config*
- **Cost estimation** — Show estimated hourly/monthly cost based on cloud provider, GPU type, and node count before deployment
- **OIDC authentication** — Support Dex, Keycloak, Google, GitHub as identity providers for multi-user access
- **RBAC** — Role-based access control (admin vs user roles)
- **Provider credential rotation** — Update cloud credentials via UI without downtime
- **Model update** — Change GPU count, scaling params on existing deployments
- **Embedding model support** — *Requires cp-inf: composition tweaks for embedding-specific config*
- **Log viewing** — View model stdout/stderr from the UI for debugging
- **Model compatibility validation** — Warn users if selected GPU is insufficient for a model
- **Community catalog additions** — Let users add custom models to the catalog
- **Fine-tuned model support** — Deploy custom HuggingFace models not in the catalog
- **Hybrid cloud** — Deploy clusters across multiple providers simultaneously

### Lower Priority (P3) — Create PRDs when P2 is substantially complete

- **Canary deployments** — Gradual traffic shift between model versions. *Requires cp-inf*
- **A/B testing** — Statistical comparison of model variants. *Requires cp-inf*
- **Blue-green deployment** — Zero-downtime model swaps. *Requires cp-inf*
- **Multi-model pipelines/chains** — Chain models together (Baseten Chains pattern). *Requires cp-inf*
- **Multi-LoRA serving** — Multiple LoRA adapters on one base model. *Requires cp-inf*
- **Quantization options** — FP8, GPTQ, AWQ support in UI. *Requires cp-inf*
- **Batch inference API** — Async bulk inference processing. *Requires cp-inf*
- **Cross-cluster model migration** — Move models between clusters
- **Geo-aware routing** — Route requests to nearest cluster
- **Federated model serving** — Same model on multiple clusters for HA
- **Alerting** — Deployment failures, high latency, GPU OOM notifications
- **OpenTelemetry tracing** — Distributed tracing for inference requests
- **Audit log** — Track who deployed what, when
- **Cost optimization recommendations** — Right-size GPU suggestions
- **Budget alerts and spending limits** — Enterprise cost controls
- **Chargeback reporting** — Per team/namespace cost attribution
- **Namespace isolation per team** — Enterprise multi-tenancy
- **Network policies for model endpoints** — Security hardening
- **API key management for model endpoints** — Secure model access tokens
- **SDK/client libraries** — Python and JS libraries for platform management
- **CI/CD integration** — Deploy models from CI/CD pipelines
- **Webhook notifications** — Deployment status callbacks
- **Cluster upgrade** — K8s version upgrades. *Requires cp-k8s*
- **OIDC/IAM role-based provider auth** — No static credentials. *Requires cp-k8s*
- **HA deployment** — Multiple API server replicas for production resilience
- **Backup/restore** — Platform configuration disaster recovery
- **Multi-region cluster support** — Clusters across regions

---

## API Design Reference

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/providers` | List connected cloud providers |
| POST | `/api/v1/providers` | Connect a cloud provider |
| DELETE | `/api/v1/providers/{name}` | Disconnect provider |
| GET | `/api/v1/clusters` | List clusters with status |
| POST | `/api/v1/clusters` | Create GPU cluster |
| GET | `/api/v1/clusters/{name}` | Cluster details |
| DELETE | `/api/v1/clusters/{name}` | Delete cluster |
| GET | `/api/v1/models` | List deployed models |
| POST | `/api/v1/models` | Deploy a model |
| GET | `/api/v1/models/{name}` | Model details |
| DELETE | `/api/v1/models/{name}` | Undeploy model |
| GET | `/api/v1/catalog` | List curated models |
| GET | `/api/v1/events` | SSE stream (status changes) |
| GET | `/healthz` | Liveness |
| GET | `/readyz` | Readiness |

## CR Translation Reference

**Provider connection** (`POST /api/v1/providers`):
```
User: { name: "my-aws", type: "aws", credentials: { accessKeyId: "...", secretAccessKey: "..." } }
  → K8s Secret in crossplane-system + ProviderConfig CR + connectivity verification
```

**Cluster creation** (`POST /api/v1/clusters`):
```
User: { provider: "gcp", nodeSize: "small", gpu: { nodeSize: "medium" } }
  → Cluster CR: compositionSelector { provider: google, cluster: gke }
    parameters.gpu.enabled: true
    Auto-enabled apps: vllm, nvidia (AWS/Azure), keda, prometheus, envoyGateway
```

**Model deployment** (`POST /api/v1/models`):
```
User: { model: "Qwen/Qwen2.5-1.5B-Instruct", cluster: "my-cluster", gpuCount: 1 }
  → LLMInference CR: spec.model, spec.gpu, spec.providerConfigName (from cluster), spec.ingressHost (auto-generated)
```

## Directory Structure

```
dot-inference-plane/
├── setup/                        # Setup container
│   ├── Dockerfile
│   ├── scripts/
│   │   ├── bootstrap.sh
│   │   ├── install-crossplane.sh
│   │   ├── install-providers.sh
│   │   ├── install-compositions.sh
│   │   └── install-dot-ip.sh
│   └── kind-config.yaml
├── api/                          # Go API server
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── handler/              # providers, clusters, models, catalog, events, health
│   │   ├── middleware/           # auth, logging
│   │   ├── k8s/                  # client, CR operations, watcher
│   │   ├── types/                # domain types
│   │   └── config/
│   └── go.mod
├── ui/                           # React SPA
│   ├── src/
│   │   ├── components/           # providers/, clusters/, models/, catalog/, layout/
│   │   ├── hooks/                # useSSE, useAPI
│   │   ├── pages/
│   │   └── api/
│   ├── package.json
│   └── vite.config.ts
├── chart/                        # Helm chart
│   └── dot-inference-plane/
├── catalog/models.yaml
├── Dockerfile                    # Multi-stage: UI → Go → distroless
└── Makefile
```

## Risks and Mitigations

| Risk | Mitigation |
|------|------------|
| CRDs must exist before API server can watch them | Helm chart pre-install hook verifies CRDs; startup probe retries for 60s |
| Cluster provisioning takes 10-20 minutes | SSE provides live status; UI shows progress with expected duration |
| User deploys model before cluster is ready | API validates cluster status before accepting model deployment |
| ProviderConfig must exist for LLMInference | Cluster creation auto-creates ProviderConfig; API links them by name |
| HuggingFace models may need auth token | Platform config supports HF token as Secret reference; passed to vLLM |

## Market Context

Based on analysis of 17+ platforms (Baseten, Replicate, Modal, Together AI, Fireworks AI, Ray Serve, BentoML, Lepton AI, KServe, Seldon Core, Triton, vLLM Production Stack, Ollama, LocalAI, Kaito, GPUStack, llm-d). Key competitive insights:

- Every successful platform has a **model catalog** with recommended GPU configs (biggest UX win for non-experts)
- **Scale-to-zero** is table-stakes for cost management (P2 priority)
- **API playground** is offered by most competitors (P2 priority)
- Self-managed platforms (KServe, Kaito, GPUStack) all struggle with UX — this is our key differentiator
- Emerging competitors (llm-d, NVIDIA Dynamo) are converging on Kubernetes-native inference but lack user-friendly control planes
