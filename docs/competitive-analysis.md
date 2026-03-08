# Competitive Analysis: Inference Platforms

Research conducted March 2026. Covers Baseten, Replicate, Modal, Together AI, and Fireworks AI — the primary competitors in the managed inference space.

## Platform Summaries

### Baseten

**Deployment flow**: CLI-first via open-source **Truss** tool. Define a Python `Model` class + `config.yaml`, run `truss push`. Engine Builder path compiles models with TensorRT-LLM for optimized inference. Development deployments support live reload via `truss watch`. Promote to production when ready.

**Dashboard**: Engineering-focused. Overview tab with call volume and response time, metrics tab with filterable graphs, one-click log access from graph hover, customizable drag-and-reorder layout. Activity log tracks workspace changes (deployments, scaling, teammates).

**Autoscaling**: Five levers — min/max replicas, autoscaling window (10–3600s), scale-down delay (0–3600s), concurrency target. Scale-to-zero supported. Asymmetric scaling (fast up, slow down). Per-environment settings.

**Metrics**: Inference volume by status code, concurrent requests, latency (end-to-end, inference-only, TTFB) at p50/p90/p95/p99, request/response sizes, active/starting replicas, CPU/memory/GPU usage, async queue metrics.

**Pricing**: Pre-optimized Model APIs billed per token ($0.10–$3.00/M input). Dedicated deployments billed per minute — T4 ~$0.63/hr, A100 ~$4.00/hr, H100 ~$6.50/hr, B200 ~$9.98/hr. Free Basic tier; Pro/Enterprise for volume discounts and dedicated compute.

### Replicate

**Deployment flow**: Two paths. (1) Public models: `replicate.run("model-id", input={...})` — 6 lines of code, no deployment step. (2) Custom models: package with **Cog** (`cog.yaml` + `predict.py`), `cog push`, optionally create a Deployment with dedicated hardware and autoscaling.

**Dashboard**: Auto-generated playground for every model (web form with all inputs). Deployment metrics dashboard with latency, throughput, error rates, instance health, GPU memory, queue depth. 24-hour history at 15-minute intervals.

**Model catalog**: Task-oriented browsing ("I want to...") with 30+ categories. Model cards show run count as popularity signal, creator, description, "Official" badge. 50+ curated collections. Search functionality.

**Pricing**: Per-second billing — T4 $0.81/hr, A100 $5.04/hr, H100 $5.49/hr. Public models: free during idle/setup. Private models: pay for all online time. Prepaid credits required.

### Modal

**Deployment flow**: Pure Python, no YAML/Docker/K8s. Decorate functions with `@app.function(gpu="H100")`, expose via `@modal.asgi_app`. `modal serve` for live-reload dev, `modal deploy` for production. Model weights cached in persistent Volumes.

**Dashboard**: App pages with streamed logs, containers tab with live profiling, function call history, CPU/RAM/GPU metrics. Debug shells into running containers. Datadog integration for external monitoring.

**Onboarding**: `pip install modal && modal setup` — opens browser for auth. 5–10 minutes to live endpoint. $30/month free credits, no credit card required.

**Pricing**: Pure pay-per-second, scale-to-zero. T4 $0.59/hr, A100 $2.50/hr, H100 $3.95/hr, B200 $6.25/hr. Starter free, Team $250/mo.

### Together AI

**Deployment flow**: Three tiers. (1) Serverless: call pre-hosted models via OpenAI-compatible API — no deployment step. (2) Dedicated Endpoints: select model + GPU + replicas from console, launches in minutes. (3) Batch: async processing at 50% discount. Also supports VPC/on-prem enterprise deployment.

**Model catalog**: 200+ models in card grid. Categories: Chat, Image, Vision, Video, Audio, Code, Embeddings, etc. Cards show pricing, parameter count, context window, capability badges. Search and category tabs but no advanced filtering (no sort by price/speed, no VRAM estimates).

**Pricing**: Serverless per-token — budget models $0.06/M, premium (405B) $3.50/M. Dedicated per-hour — H100 $3.99/hr, H200 $5.49/hr, B200 $9.95/hr. Batch at 50% off. LoRA fine-tuning from $0.48/M tokens.

### Fireworks AI

**Deployment flow**: Three paths. (1) Serverless: instant API access to 100+ models. (2) On-Demand: dedicated GPUs via `firectl` CLI or dashboard with autoscaling (including scale-to-zero, auto-delete after 7 days idle). (3) BYOM: upload custom checkpoints in HF format.

**Standout feature**: Multi-LoRA serving — up to 100 LoRA adapters on a single base model at no additional cost.

**Pricing**: Serverless $0.18–$7.00/M tokens. On-demand per GPU-second (no charge for startup). At 500K+ tokens/min, cost drops to ~$0.092/M tokens for Llama 3 8B. $1 free credits. Fine-tuning from $0.50/M tokens.

**Performance**: Proprietary FireAttention engine claims ~50% lower latency and 250% higher throughput. 140B+ tokens/day, 99.99% uptime. JSON mode at 120 tokens/sec (vs 30 industry average).

---

## What They Do Well

### Developer experience
- **Replicate**: 6 lines of code to first prediction. Auto-generated playground for every model — try before you code. Best-in-class for simplicity.
- **Modal**: Zero-config Python decorators. `modal serve` live-reloads. Debug shells into running containers. No YAML, no Docker, no K8s.
- **Baseten**: `truss push` / `truss watch` tight iteration loop. Open-source Truss reduces lock-in.
- **Together AI**: OpenAI-compatible API means zero code changes for teams migrating from OpenAI.
- **Fireworks AI**: OpenAI-compatible, playground per model with copy-paste code snippets.

### Model catalog and discovery
- **Replicate**: Task-oriented "I want to..." framing. Run counts as social proof. 50+ curated collections. "Official" quality tier.
- **Together AI**: 200+ models, broadest catalog across text/image/video/audio/code/embeddings. New models added within days of release.
- **Fireworks AI**: Per-model playground pages with interactive parameter controls and code samples.

### Autoscaling and cost efficiency
- **Baseten**: Five-lever autoscaling. Per-environment settings. Scale-to-zero with optimized cold starts (~9s for SDXL on A100). Customizable metrics dashboard.
- **Modal**: True scale-to-zero with per-second billing. Sub-second container boot. GPU memory snapshots (alpha) for 10x faster model loading.
- **Fireworks AI**: Scale-to-zero on dedicated GPUs. No charge for startup time. Auto-delete idle deployments.

### Production operations
- **Replicate**: Rolling updates, canary testing, instant rollbacks, version pinning.
- **Baseten**: Multi-cloud active-active with 99.99% uptime. Baseten Delivery Network for fast cold starts.
- **Fireworks AI**: 99.99% API uptime. SOC2 + HIPAA. 16+ third-party observability integrations.

### Unique capabilities
- **Fireworks AI**: Multi-LoRA serving (100 adapters on one base model). Compound AI (f1) model.
- **Together AI**: LoRA adapter serving on serverless without dedicated endpoints. VPC/on-prem enterprise deployment.
- **Baseten**: Customizable drag-and-reorder metrics dashboard. One-click log access from graph hover.

---

## What's Missing (Gaps We Can Exploit)

### No self-managed / BYOC option
None of these platforms let users run on their own infrastructure (except Together AI's enterprise VPC tier). This is dot-ip's core differentiator. Organizations needing data sovereignty, compliance, or cost control at scale have no option in this market.

### No visual deployment for non-technical users
Every platform is built for ML engineers and developers. No GUI-based deployment wizard, no low-code interface, no business-user-friendly abstraction. dot-ip's web UI with dynamic forms from CRDs is a genuine differentiator.

### Weak model catalog filtering
- No platform shows VRAM estimates (dot-ip already does this via HF API)
- No benchmark comparisons between models
- No sorting by price, speed, or quality
- Together AI and Fireworks AI have flat catalogs with minimal filtering

### Limited built-in observability
- **Replicate**: 24-hour retention, 15-minute granularity, no alerting outside enterprise
- **Modal**: No per-model inference metrics (tokens/sec, TTFB), no cost-per-endpoint breakdown, Datadog-only integration
- **Fireworks AI**: Basic billing dashboard; advanced monitoring requires third-party tools
- **Together AI**: No prompt quality evaluation, no model drift monitoring

### No cost optimization guidance
No platform suggests cheaper hardware that could run a model adequately, or flags over-provisioned deployments. No built-in cost calculators or budget caps (except Together AI's limited alerts).

### Python-only model serving
Baseten, Modal, and Replicate require Python. If your inference code is in Go, Rust, or C++, you cannot use their custom model paths.

### No A/B testing or traffic splitting
None offer built-in percentage-based traffic splitting or experiment frameworks between model versions. Replicate has canary support, but no metric-driven automated routing.

---

## Ideas to Adopt in dot-ip

### High priority (addresses current UI gaps)

| Idea | Source | How it applies |
|------|--------|----------------|
| **Skeleton loaders** | All platforms use loading animations, not "Loading..." text | Replace all "Loading..." text with skeleton components |
| **Rich empty states** | Replicate's catalog with action-oriented empty states | Icon + description + primary action button on empty Clusters/Models/Providers pages |
| **Structured error messages** | Baseten returns detailed JSON errors, Fireworks includes error codes | Parse JSON error bodies in `apiFetch` instead of generic status text |
| **Confirmation dialogs** | All platforms use styled modals for destructive actions | Replace `window.confirm()` with AlertDialog component |
| **Copy-to-clipboard** | Fireworks and Replicate show endpoint URLs with copy buttons | Add copy button on model endpoint URL and curl snippet |
| **Structured spec display** | Baseten/Replicate show resource config as structured key-value pairs | Replace raw JSON on detail pages with key-value table |
| **Field descriptions as tooltips** | Together AI and Fireworks show param descriptions on hover | Show DynamicForm field descriptions as tooltip icons |

### Medium priority (future enhancements)

| Idea | Source | Notes |
|------|--------|-------|
| **Model playground** | Replicate's try-before-deploy UX | Let users test a deployed model endpoint from the UI |
| **Task-oriented catalog browsing** | Replicate's "I want to..." framing | Group catalog models by use case, not just model family |
| **Popularity signals** | Replicate's run counts, HF download counts | Surface download counts or trending indicators in catalog |
| **Customizable metrics dashboard** | Baseten's drag-and-reorder layout | When metrics are added, allow users to rearrange widgets |
| **One-click log access** | Baseten's hover-on-graph-to-see-logs | Link from resource status to relevant K8s events/logs |

### Low priority (long-term differentiation)

| Idea | Source | Notes |
|------|--------|-------|
| **Cost optimization suggestions** | Gap across all platforms | Suggest GPU type based on VRAM estimation vs. available hardware |
| **Multi-LoRA support** | Fireworks AI | Support deploying LoRA adapters on base models |
| **Canary deployments** | Replicate | Gradual rollout between model versions |
| **Budget alerts** | Gap across all platforms | Alert when cluster/model costs exceed thresholds |

---

## Pricing Comparison (GPU $/hour)

| GPU | Baseten | Replicate | Modal | Together AI | Fireworks AI |
|-----|---------|-----------|-------|-------------|-------------|
| T4 | $0.63 | $0.81 | $0.59 | — | — |
| L4 | $0.85 | — | $0.80 | — | — |
| A100 80GB | $4.00 | $5.04 | $2.50 | — | — |
| H100 | $6.50 | $5.49 | $3.95 | $3.99 | per-second |
| H200 | — | — | $4.54 | $5.49 | per-second |
| B200 | $9.98 | — | $6.25 | $9.95 | per-second |

dot-ip users run on their own infrastructure, so the relevant comparison is cloud GPU instance pricing (typically 30–60% cheaper than these managed rates at sustained utilization).

---

## Key Takeaway

The managed inference market is well-served for developers who want someone else to manage infrastructure. The gap is clear: **no platform serves teams that want a polished UI and simple UX but need to run on their own clusters**. dot-ip occupies this gap. The UX improvements identified above (skeleton loaders, rich empty states, structured errors, confirmation dialogs, copy-to-clipboard, structured spec display, tooltip descriptions) will bring dot-ip's interface closer to the polish level of these managed platforms while maintaining the self-managed advantage.
