# PRD #1: MVP — Self-Managed Inference Platform

**Issue**: [#1](https://github.com/vfarcic/dot-inference-plane/issues/1)
**Priority**: High
**Status**: In Progress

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
- Models can be deployed from a searchable catalog (sourced from Hugging Face) with one click
- All cluster and model status is visible in real-time without using kubectl

## Ownership Boundaries

| Concern | Owner | Examples |
|---------|-------|---------|
| GPU node pools, K8s versions, installed apps | **crossplane-kubernetes** | Node sizes, NVIDIA operator, vLLM stack, KEDA, Prometheus |
| Model serving, autoscaling, routing, inference config | **crossplane-inference** | Tensor parallelism, KEDA scaling, Gateway API, quantization |
| User experience, API, UI, setup, provider onboarding | **dot-inference-plane** | Dashboard, forms, status display, catalog, auth |

---

## Milestones

> **Design principle:** Each feature milestone delivers a vertical slice (API + UI + Helm chart update) validated end-to-end in a local kind cluster with Crossplane. XRs create MRs without a ProviderConfig — MRs show failed/pending status, which is sufficient for local validation. Cloud connectivity is deferred to Milestone 8.

### Milestone 1: Project Scaffolding & Go API Server Skeleton
- [x] Initialize Go module with project structure (`api/cmd/server/main.go`, `api/internal/`)
- [x] Set up HTTP router with health endpoints (`/healthz`, `/readyz`)
- [x] Implement K8s client initialization (in-cluster and out-of-cluster for dev)
- [x] Add token-based auth middleware (reads admin token from K8s Secret)
- [x] Docs: architecture overview, project structure (`docs/architecture.md`)
- [x] Verify: `go run` starts server, health endpoints respond, K8s client connects

### Milestone 2: Setup Container (Local/kind) + Helm Chart + App Dockerfile
- [x] Multi-stage app Dockerfile: build Go (golang, embed placeholder) → runtime (distroless) — UI build stage added in M3
- [x] Minimal Helm chart: Deployment, Service, ServiceAccount, ClusterRole/Binding (RBAC for Crossplane CRs), Secret (admin token)
- [x] `values.yaml` with sensible defaults
- [x] Setup container Dockerfile with tools: `kind`, `kubectl`, `helm`, `crossplane` CLI
- [x] `bootstrap.sh`: create kind cluster → install NGINX Ingress → install Crossplane → apply Configurations → wait for CRDs → install dot-ip via Helm with Ingress (nip.io) → output URL + admin token
- [x] Docs: quickstart guide, development setup (`docs/quickstart.md`, `docs/development.md`)
- [x] Verify: `make bootstrap` produces kind cluster with Crossplane, XRDs/CRDs exist, dot-ip running, accessible via `http://dot-ip.127.0.0.1.nip.io`

### Milestone 3: Model Catalog (API + UI Foundation)
- [x] Initialize React + Vite + TypeScript project with shadcn/ui
- [x] Login page (admin token authentication)
- [x] Layout shell (sidebar/nav)
- [x] `GET /api/v1/catalog` — proxy/cache Hugging Face Hub API with search, sort (trendingScore/downloads/likes), pipeline_tag filter, and pagination (limit/offset)
- [x] Catalog UI page (browse, server-side search with debounce, sort buttons, pipeline_tag filter, pagination, model detail with tags) — browse-only, deploy button added in M5
- [x] Update multi-stage Dockerfile to include UI build (node → Go with embedded UI → distroless)
- [x] Update Helm chart with Ingress
- [x] Verify: rebuild image, load into KinD, login, browse catalog, search for models (e.g., Kimi), verify detail page

### Milestone 4: Cluster Management (API + UI + SSE)
- [x] `GET /api/v1/schemas/{group}/{version}/{resource}` — new endpoint that reads the CRD's OpenAPI v3 schema from the cluster and returns a normalized form descriptor (field names, types, enums, descriptions, required fields) for `.spec`
- [x] `POST /api/v1/clusters` — accept a JSON body matching the CRD's `.spec` schema + `.metadata.name`; the API passes fields through to the `Cluster` CR as-is (no provider mapping or field translation)
- [x] `GET /api/v1/clusters` — list clusters with live status from CR conditions
- [x] `GET /api/v1/clusters/{namespace}/{name}` — cluster details (namespaced)
- [x] `DELETE /api/v1/clusters/{namespace}/{name}` — delete Cluster CR (namespaced)
- [x] `GET /api/v1/events` — SSE stream via K8s watchers (cluster events)
- [x] Clusters UI create form — **dynamically generated** from the schema endpoint: text inputs for strings, selects for enums, toggles for booleans, nested sections for objects. Includes namespace dropdown, composition dropdown, and configurable field excludes via Helm `values.yaml`
- [x] Clusters UI list page with real-time status via SSE, detail view, delete
- [x] Update chart RBAC for Cluster CRs
- [x] Docs: cluster management API reference and UI guide (`docs/clusters.md`)
- [x] Verify: create cluster via UI → XR created → MRs created (failed/pending without cloud) → status visible via SSE → delete works
- _Note: the same schema→form pattern will be reused for LLMInference in M6_

### Milestone 5: Provider Management (API + UI)
- [x] `POST /api/v1/providers` — accept cloud type (aws/gcp/azure) + credentials, create K8s Secret + cloud ClusterProviderConfig CR
- [x] `GET /api/v1/providers` — list connected providers with connection status
- [x] `DELETE /api/v1/providers/{name}` — remove ClusterProviderConfig + Secret
- [ ] Credential validation on connect (AWS STS GetCallerIdentity, GCP IAM, Azure identity) _(deferred — no cloud SDK validation by design)_
- [x] Extend SSE for provider events
- [x] Providers UI page (connect, list, delete cloud providers)
- [x] Update chart RBAC for ClusterProviderConfig CRs and Secrets in crossplane-system
- [x] Docs: provider connection guide — AWS, GCP, Azure (`docs/providers.md`)
- [x] Verify: connect provider with real creds → ClusterProviderConfig healthy → previously-created clusters start reconciling
- _Note: default ProviderConfigs for in-cluster Kubernetes and Helm providers are created by the bootstrap script (InjectedIdentity). This milestone covers cloud provider ProviderConfigs that require user-supplied credentials._

### Milestone 6: Model Deployment (API + UI)
- [x] `GET /api/v1/catalog/{id}` — fetch single model details from HF API (`/api/models/{id}`), including `safetensors.parameters` (param count by dtype), `safetensors.total`, `usedStorage`, and `config` (architecture)
- [x] Resource estimation logic: calculate minimum GPU VRAM from param count + dtype (e.g., BF16 = 2 bytes/param + ~20% overhead for KV cache). Use this to determine required GPU count and type
- [x] Deploy form: when user selects a model, fetch its HF details and prepopulate: container image (`vllm/vllm-openai`), resource requests (GPU count, memory), and tensor parallelism based on estimated VRAM requirements
- [x] Cluster filtering: in the deploy form's cluster selector, only show clusters whose GPU nodes have sufficient VRAM to run the selected model (compare estimated VRAM requirement against cluster GPU capacity from M4)
- [x] `POST /api/v1/models` — translate input to `inference.devopstoolkit.ai/v1alpha1 LLMInference` XR (derive providerConfigName from cluster, auto-generate ingressHost)
- [x] `GET /api/v1/models` — list deployed models with status
- [x] `GET /api/v1/models/{namespace}/{name}` — model details including endpoint URL (namespaced, consistent with LLMInference XRD scope)
- [x] `DELETE /api/v1/models/{namespace}/{name}` — delete LLMInference CR
- [x] Extend SSE stream for model events
- [x] Models UI page (deploy from catalog with one-click, list with real-time status via SSE, detail, delete)
- [x] Add deploy button to catalog detail page (wires into model deployment API)
- [x] OpenAI API endpoint display on model detail (URL + usage example)
- [x] Update chart RBAC for LLMInference CRs
- [x] Docs: model deployment API reference and UI guide (`docs/models.md`)
- [x] Verify: deploy model from catalog → resource estimates shown → only capable clusters listed → XR/MRs created → status visible → endpoint URL displayed → delete works
- _Note: the LLMInference create form also uses the schema endpoint (same dynamic form pattern from M4), with the addition of HF-based resource estimation prepopulation_

### Milestone 7: Dashboard & Polish
- [ ] Dashboard page (overview of providers, clusters, models with counts and status summary)
- [ ] Full end-to-end flow validation: login → connect provider → create cluster → deploy model from catalog → see endpoint
- [ ] UI polish: error states, loading states, empty states, responsive layout
- [ ] Docs: dashboard overview, full end-to-end walkthrough (`docs/walkthrough.md`)

### Milestone 8: Competitive Analysis & UX Improvements
- [x] Explore baseten.co end-to-end: model deployment flow, dashboard UX, autoscaling controls, metrics display, pricing model
- [x] Explore Replicate, Modal, Together AI, Fireworks AI — compare onboarding, deploy-to-endpoint time, model catalog UX, monitoring
- [x] Document findings in `docs/competitive-analysis.md`: what they do well, what's missing, ideas to adopt
- [ ] Better API error messages: parse JSON error bodies in `apiFetch` instead of generic status codes
- [ ] Skeleton loaders: replace "Loading..." text with skeleton components on all list and detail pages
- [ ] Rich empty states: icon + description + action button on Clusters, Models, Providers pages
- [ ] Copy-to-clipboard button on model endpoint URL and curl snippet
- [ ] Styled confirmation dialogs: replace `window.confirm()` with AlertDialog component
- [ ] Structured spec display: replace raw JSON on detail pages with key-value SpecTable component
- [ ] DynamicForm tooltip descriptions: show field descriptions as tooltip icons instead of inline text

### Milestone 9: Image Publishing & User-Facing Setup

- [ ] Publish app and setup images to ghcr.io
- [ ] GitHub Actions workflow for image builds on tag/release
- [ ] User-facing `docker run` command pulls published images, creates KinD cluster with everything
- [ ] Guided setup: users select target environment (KinD for dev/demos, existing cluster for production)
- [ ] Add cloud CLIs to setup container image (`aws`, `gcloud`, `az`) for production mode
- [ ] Detect mounted kubeconfig → skip KinD creation, use existing cluster
- [ ] Docs: cloud mode setup, production deployment guide (`docs/production.md`)
- [ ] Verify: `docker run ghcr.io/.../dot-ip-setup` produces working platform without cloning repo

### Milestone 10: Tests & CI
- [ ] Unit tests for CR translation logic (cluster input → Cluster XR, model input → LLMInference XR, provider input → ProviderConfig)
- [ ] Unit tests for auth middleware
- [ ] Integration tests against kind cluster with CRDs installed (no real cloud resources)
- [ ] React component tests with React Testing Library
- [ ] GitHub Actions CI: lint, test (Go + UI), build Docker images
- [ ] Docs: contributing guide, testing instructions (`docs/contributing.md`)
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
- **Multi-provider support per cloud type** — Currently limited to one provider per cloud type because compositions hardcode secret names (`<type>-creds`) and use the implicit `default` ClusterProviderConfig. Full multi-provider support requires two upstream changes to crossplane-kubernetes: (1) compositions accept a custom credential secret name, (2) compositions accept a providerConfigRef parameter from the XR spec. Once upstream changes land: update dot-ip to allow multiple providers per cloud type with unique secret names, and add a ProviderConfig dropdown to the cluster create form
- **Provider credential rotation** — Update cloud credentials via UI without downtime
- **Model update** — Change GPU count, scaling params on existing deployments
- **Embedding model support** — *Requires cp-inf: composition tweaks for embedding-specific config*
- **Log viewing** — View model stdout/stderr from the UI for debugging
- **Model compatibility validation** — Enhance VRAM estimation with runtime profiling data (KV cache size at various context lengths, batch sizes). MVP uses static calculation from HF safetensors param count
- **Hybrid cloud** — Deploy clusters across multiple providers simultaneously
- **Cluster detail enrichment** — Show richer information on the cluster detail page: list all composed managed resources (MRs) with their individual statuses, display events, surface cloud-specific details (region, node pools, K8s version, endpoint URL), and show a resource dependency tree so users can see exactly what was provisioned and where things are stuck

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
| GET | `/api/v1/clusters/{namespace}/{name}` | Cluster details |
| DELETE | `/api/v1/clusters/{namespace}/{name}` | Delete cluster |
| GET | `/api/v1/namespaces` | List available namespaces |
| GET | `/api/v1/compositions/{group}/{version}/{kind}` | List Crossplane compositions |
| GET | `/api/v1/models` | List deployed models |
| POST | `/api/v1/models` | Deploy a model |
| GET | `/api/v1/models/{namespace}/{name}` | Model details |
| DELETE | `/api/v1/models/{namespace}/{name}` | Undeploy model |
| GET | `/api/v1/catalog` | Search models from Hugging Face Hub |
| GET | `/api/v1/catalog/{id}` | Model details from HF (includes safetensors param counts for resource estimation) |
| GET | `/api/v1/schemas/{group}/{version}/{resource}` | CRD schema for dynamic form generation |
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
User fills form from CRD schema: { name: "my-cluster", spec fields as defined by CRD }
  → API creates Cluster CR with metadata.name + spec from form input
  → No field translation — CRD schema is the source of truth
```

**Model deployment** (`POST /api/v1/models`):
```
User selects model "Qwen/Qwen3.5-9B" from catalog
  → Backend fetches HF model details: safetensors.parameters.BF16 = 9.6B → ~19.2 GB VRAM (2 bytes/param)
  → Deploy form prepopulates: image=vllm/vllm-openai, gpuCount=1 (fits in 1x A100-40GB), tensorParallelism=1
  → Cluster selector shows only clusters with ≥24 GB GPU VRAM available
  → User confirms: { model: "Qwen/Qwen3.5-9B", cluster: "my-cluster", gpuCount: 1 }
  → LLMInference CR: spec.model, spec.gpu, spec.providerConfigName (from cluster), spec.ingressHost (auto-generated)
```

**HF model details** (used for resource estimation):
```
GET https://huggingface.co/api/models/{id}
  → safetensors.parameters: { BF16: 9653100528 }  — param count by dtype, key for VRAM estimation
  → safetensors.total: 9653104368                   — total param count
  → usedStorage: 19319118862                         — disk size in bytes (model weights)
  → config.architectures: ["Qwen3ForCausalLM"]       — model architecture
Note: the list API (/api/models?search=...) does NOT return safetensors data.
      The single-model API (/api/models/{id}) must be called when user selects a model.
```

## Directory Structure

```
dot-inference-plane/
├── setup/                        # Setup container
│   ├── Dockerfile
│   ├── scripts/bootstrap.sh
│   └── kind-config.yaml
├── api/                          # Go API server
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── handler/              # catalog, health, ui
│   │   ├── middleware/           # auth, logging
│   │   ├── catalog/              # Hugging Face API client + cache
│   │   ├── k8s/                  # client, CR operations, watcher
│   │   ├── types/                # domain types
│   │   └── config/
│   └── go.mod
├── ui/                           # React SPA
│   ├── src/
│   │   ├── components/           # catalog/, layout/, ui/ (shadcn)
│   │   ├── hooks/                # useAuth, useCatalog
│   │   ├── pages/                # LoginPage, CatalogPage, CatalogDetailPage
│   │   ├── api/                  # fetch client
│   │   └── types/                # TS types
│   ├── package.json
│   └── vite.config.ts
├── chart/                        # Helm chart
│   └── dot-inference-plane/
├── docs/                         # Documentation (detailed guides)
├── Dockerfile                    # Multi-stage: UI → Go → distroless
├── Makefile
└── README.md                     # Minimal — links to docs/
```

## Risks and Mitigations

| Risk | Mitigation |
|------|------------|
| CRDs must exist before API server can watch them | Helm chart pre-install hook verifies CRDs; startup probe retries for 60s |
| Cluster provisioning takes 10-20 minutes | SSE provides live status; UI shows progress with expected duration |
| User deploys model before cluster is ready | API validates cluster status before accepting model deployment |
| ProviderConfig must exist for LLMInference to reconcile | During local dev, MRs fail gracefully without ProviderConfig; in production, provider must be connected (M6) before clusters/models reconcile against cloud |
| HuggingFace models may need auth token | Platform config supports HF token as Secret reference; passed to vLLM |

## Market Context

Based on analysis of 17+ platforms (Baseten, Replicate, Modal, Together AI, Fireworks AI, Ray Serve, BentoML, Lepton AI, KServe, Seldon Core, Triton, vLLM Production Stack, Ollama, LocalAI, Kaito, GPUStack, llm-d). Key competitive insights:

- Every successful platform has a **model catalog** (biggest UX win for non-experts) — sourcing from Hugging Face ensures always-current data
- **Scale-to-zero** is table-stakes for cost management (P2 priority)
- **API playground** is offered by most competitors (P2 priority)
- Self-managed platforms (KServe, Kaito, GPUStack) all struggle with UX — this is our key differentiator
- Emerging competitors (llm-d, NVIDIA Dynamo) are converging on Kubernetes-native inference but lack user-friendly control planes
