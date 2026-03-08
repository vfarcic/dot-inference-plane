# Model Deployment

## Overview

The model deployment feature allows users to deploy LLM models from the Hugging Face catalog onto GPU clusters managed by the platform. Deployments create `LLMInference` custom resources via Crossplane.

## API Reference

### Catalog Detail

```
GET /api/v1/catalog/{modelId}
```

Returns detailed information about a single model including safetensors parameters, architecture, and VRAM estimates.

**Response fields:**
- `safetensorsParameters` — map of dtype to parameter count
- `safetensorsTotal` — total parameter count
- `usedStorage` — model storage size in bytes
- `architectures` — model architecture names
- `vramEstimates` — array of VRAM estimates per dtype

### Deployed Models

```
GET    /api/v1/models                      — List all deployed models
POST   /api/v1/models                      — Deploy a new model
GET    /api/v1/models/{namespace}/{name}    — Get a deployed model
DELETE /api/v1/models/{namespace}/{name}    — Delete a deployed model
```

#### Create Request Body

```json
{
  "name": "my-llama",
  "namespace": "default",
  "composition": "llminference-aws",
  "spec": {
    "model": "meta-llama/Llama-3-8B",
    "gpu": 1,
    "providerConfigName": "my-cluster",
    "ingressHost": "llama.example.com"
  }
}
```

### Model Schema

```
GET /api/v1/schemas/inference.devopstoolkit.ai/v1alpha1/llminferences
```

Returns the dynamic form schema for the LLMInference CRD.

## VRAM Estimation

The platform estimates GPU memory requirements based on model parameters and data types:

| Dtype | Bytes per Parameter |
|-------|-------------------|
| FP32  | 4                 |
| FP16/BF16 | 2            |
| INT8/FP8  | 1            |
| INT4  | 0.5               |

A 20% overhead is added for KV cache. GPU count is estimated based on 80 GiB per GPU (A100/H100 class).

**Formula:** `VRAM = parameters × bytes_per_param × 1.20`

## UI Guide

1. **Browse Catalog** — Navigate to the Catalog page and select a model
2. **View Details** — See model architecture, parameter count, and VRAM estimates
3. **Deploy** — Click "Deploy" to open the deployment form
4. **Configure** — Fill in name, namespace, select a cluster, and adjust GPU settings
5. **Monitor** — View deployed models on the Models page with real-time status updates via SSE
6. **Inspect** — Click a deployed model to see conditions, spec, and OpenAI API endpoint

## SSE Events

The server broadcasts `model` events via SSE when LLMInference resources are created, modified, or deleted. The UI auto-refreshes the models list on these events.
