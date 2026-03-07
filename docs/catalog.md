# Model Catalog

## Overview

The model catalog provides a curated list of ~20 LLM models with recommended GPU configurations. Users can browse, search, and filter models through the Web UI or query the API directly.

## Browsing the Catalog

### Web UI

Navigate to the **Catalog** page after login. You can:

- **Search** by model name, provider, or ID
- **Filter** by category: Chat, Code, Embedding, Vision
- **Click** a model card to view details and GPU recommendations

### API

```bash
curl -H "Authorization: Bearer <token>" http://dot-ip.127.0.0.1.nip.io/api/v1/catalog
```

Returns a JSON array of models with their metadata and GPU configurations.

## Included Models

The default catalog includes models from:

| Provider | Categories |
|----------|-----------|
| Alibaba (Qwen) | Chat, Code, Vision |
| Meta (Llama) | Chat, Code |
| Mistral AI | Chat |
| DeepSeek | Chat (reasoning) |
| BAAI | Embedding |
| LLaVA | Vision |

Each model includes:
- **Parameters** — model size (e.g., 7B, 70B)
- **License** — Apache-2.0, MIT, Llama, etc.
- **Use case** — what the model is best suited for
- **GPU recommendations** — tested configurations with GPU type, VRAM, count, and quantization

## Customizing the Catalog

You can override the embedded catalog with your own models via Helm values:

```yaml
catalog:
  customModels: |
    models:
      - id: my-custom-model
        name: My Custom Model
        provider: Internal
        category: chat
        params: "7B"
        license: Proprietary
        useCase: Internal chat assistant
        gpuConfigs:
          - gpu: "L4"
            vram: "24GB"
            count: 1
            quantization: "fp16"
```

Install or upgrade with:

```bash
helm upgrade dot-inference-plane chart/dot-inference-plane \
  -n dot-inference-plane \
  -f custom-values.yaml
```

When `catalog.customModels` is set, the platform creates a ConfigMap and mounts it into the pod, overriding the embedded default catalog entirely.

## Source File

The default catalog is defined in [`catalog/models.yaml`](../catalog/models.yaml). During the Docker build, this file is copied into the Go binary's embed directory.
