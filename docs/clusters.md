# Cluster Management

## Overview

Cluster management allows creating, viewing, and deleting Kubernetes cluster custom resources (`clusters.devopstoolkit.ai/v2`) through both the API and the React UI. The UI features a dynamic form generated from the CRD schema at runtime and real-time status updates via Server-Sent Events (SSE).

## API Endpoints

### Schema

- `GET /api/v1/schemas/{group}/{version}/{resource}` — Returns the normalized OpenAPI schema for a CRD's `.spec` field. Crossplane-internal fields are filtered out. Responses are cached for 5 minutes.

### Cluster CRUD

- `GET /api/v1/clusters` — List all clusters (returns `[]` when none exist)
- `GET /api/v1/clusters/{name}` — Get a single cluster (200 / 404)
- `POST /api/v1/clusters` — Create a cluster. Body: `{"name": "...", "spec": {...}}` (201 / 400 / 422)
- `DELETE /api/v1/clusters/{name}` — Delete a cluster (204 / 404)

### SSE Events

- `GET /api/v1/events` — Server-Sent Events stream for real-time updates. Sends `cluster` events when cluster CRs are added, modified, or deleted.

**Authentication**: All endpoints require a Bearer token via `Authorization` header. The SSE endpoint also accepts `?token=` query parameter since the browser `EventSource` API cannot set custom headers.

## UI Pages

- **Clusters list** (`/clusters`) — Shows all clusters with status badges, real-time updates via SSE, and delete functionality.
- **Create cluster** (`/clusters/new`) — Dynamic form generated from the CRD schema. Fields are rendered based on their type (text, number, select for enums, checkbox for booleans, nested fieldsets for objects).
- **Cluster detail** (`/clusters/:name`) — Displays cluster spec and conditions with real-time updates.

## Architecture

### Dynamic Schema

The CRD schema endpoint reads `CustomResourceDefinition` objects from the cluster and normalizes the OpenAPI v3 schema into a flat `FieldDescriptor` structure. This allows the UI to generate forms without hardcoding field definitions — any changes to the CRD schema are automatically reflected.

### SSE Broadcasting

A Go SSE broadcaster fans out Kubernetes watch events to all connected browser clients. The server starts a goroutine that watches cluster CRs and publishes events to the broadcaster. Slow clients (full buffers) have events dropped with a warning.

### Generic CR Methods

The K8s client provides generic CRUD and watch methods (`ListCR`, `GetCR`, `CreateCR`, `DeleteCR`, `WatchCR`) that work with any custom resource type. These are reused for model deployments in Milestone 5.
