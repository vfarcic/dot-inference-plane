# Provider Management

## Overview

Provider management allows connecting cloud provider credentials (AWS, GCP, Azure) to the platform by creating Kubernetes Secrets and Crossplane ProviderConfig custom resources. Once a provider is connected, clusters can reconcile against the cloud.

## API Endpoints

### Provider CRUD

- `GET /api/v1/providers` — List all connected providers across all cloud types (returns `[]` when none exist)
- `POST /api/v1/providers` — Connect a new provider. Body: `{"name": "...", "type": "aws|gcp|azure", "credentials": {...}}` (201 / 400 / 422 / 409)
- `DELETE /api/v1/providers/{name}` — Delete a provider and its credentials (204 / 404)

### Request/Response Examples

**Create AWS Provider:**
```json
POST /api/v1/providers
{
  "name": "my-aws",
  "type": "aws",
  "credentials": {
    "accessKeyId": "AKIA...",
    "secretAccessKey": "..."
  }
}
```

**Create GCP Provider:**
```json
POST /api/v1/providers
{
  "name": "my-gcp",
  "type": "gcp",
  "credentials": {
    "serviceAccountKey": "{\"type\": \"service_account\", ...}"
  }
}
```

**Create Azure Provider:**
```json
POST /api/v1/providers
{
  "name": "my-azure",
  "type": "azure",
  "credentials": {
    "clientId": "...",
    "clientSecret": "...",
    "tenantId": "...",
    "subscriptionId": "..."
  }
}
```

**Response (201 Created):**
```json
{
  "name": "my-aws",
  "type": "aws",
  "conditions": [],
  "ready": false,
  "createdAt": "2024-01-01T00:00:00Z"
}
```

**List Providers:**
```json
GET /api/v1/providers

[
  {
    "name": "my-aws",
    "type": "aws",
    "conditions": [
      {"type": "Ready", "status": "True", "reason": "Available"}
    ],
    "ready": true,
    "createdAt": "2024-01-01T00:00:00Z"
  }
]
```

## Credential Formats

| Provider | Fields | Storage Format |
|----------|--------|---------------|
| AWS | `accessKeyId`, `secretAccessKey` | INI file (`[default]` section) |
| GCP | `serviceAccountKey` | Raw JSON service account key |
| Azure | `clientId`, `clientSecret`, `tenantId`, `subscriptionId` | JSON object |

Credentials are stored as Kubernetes Secrets in the `crossplane-system` namespace with the naming convention `<type>-creds-<name>`.

## Creating Cloud Credentials

### AWS

Create an IAM user with programmatic access and the necessary permissions (e.g., EKS, EC2, IAM):

```bash
export AWS_USER="dot-ip-crossplane"

# Create an IAM user
aws iam create-user --user-name $AWS_USER

# Attach policies (adjust as needed)
aws iam attach-user-policy --user-name $AWS_USER \
  --policy-arn arn:aws:iam::aws:policy/AmazonEKSClusterPolicy
aws iam attach-user-policy --user-name $AWS_USER \
  --policy-arn arn:aws:iam::aws:policy/AmazonEC2FullAccess
aws iam attach-user-policy --user-name $AWS_USER \
  --policy-arn arn:aws:iam::aws:policy/IAMFullAccess

# Create access keys
aws iam create-access-key --user-name $AWS_USER
```

Use the `AccessKeyId` and `SecretAccessKey` from the output in the UI form.

### GCP

Create a service account and generate a JSON key:

```bash
export PROJECT_ID="your-gcp-project-id"
export EMAIL="your-email@example.com"
export GCP_SA_NAME="dot-ip-crossplane"
```

Create the project (skip if it already exists):

```bash
gcloud projects create $PROJECT_ID
```

List available billing accounts, then link one to the project:

```bash
gcloud billing accounts list
```

```bash
export BILLING_ACCOUNT_ID="your-billing-account-id"

gcloud billing projects link $PROJECT_ID \
  --billing-account=$BILLING_ACCOUNT_ID
```

Enable required APIs, grant permissions, create the service account, and generate the key:

```bash
gcloud services enable container.googleapis.com --project=$PROJECT_ID
gcloud services enable compute.googleapis.com --project=$PROJECT_ID
gcloud services enable iam.googleapis.com --project=$PROJECT_ID

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="user:$EMAIL" \
  --role="roles/iam.serviceAccountAdmin"

gcloud iam service-accounts create $GCP_SA_NAME \
  --display-name="dot-ip Crossplane" \
  --project=$PROJECT_ID

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${GCP_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/container.admin"

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${GCP_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/compute.admin"

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${GCP_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/iam.serviceAccountUser"

gcloud iam service-accounts keys create gcp-creds.json \
  --iam-account=${GCP_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com
```

Paste the contents of `gcp-creds.json` into the "Service Account Key" textarea in the UI.

### Azure

Create a service principal:

```bash
export SUBSCRIPTION_ID="your-azure-subscription-id"
export AZURE_SP_NAME="dot-ip-crossplane"

# Create a service principal with Contributor role
az ad sp create-for-rbac \
  --name $AZURE_SP_NAME \
  --role Contributor \
  --scopes /subscriptions/$SUBSCRIPTION_ID
```

The output provides `appId` (Client ID), `password` (Client Secret), and `tenant` (Tenant ID). Use these along with your Subscription ID in the UI form.

## SSE Events

The `/api/v1/events` endpoint sends `provider` events when ProviderConfig CRs are added, modified, or deleted. The UI uses these events to refresh the provider list in real-time.

```
event: provider
data: {"type":"MODIFIED","object":{...}}
```

## UI

- **Providers list** (`/providers`) — Shows all connected providers with type badges (AWS/GCP/Azure), ready/not-ready status, conditions, and delete functionality. Updates in real-time via SSE.
- **Connect form** — Inline form toggled by "Connect Provider" button. Dynamic credential fields change based on the selected provider type.

## Architecture

### Kubernetes Resources

For each connected provider, two resources are created:

1. **Secret** (`crossplane-system/<type>-creds-<name>`) — Contains the cloud credentials
2. **ProviderConfig** (`<type>.upbound.io/v1beta1`) — Cluster-scoped Crossplane resource referencing the secret

### RBAC

The ClusterRole grants `get`, `list`, `watch`, `create`, `delete` permissions for:
- Secrets in any namespace
- ProviderConfigs in `aws.upbound.io`, `gcp.upbound.io`, and `azure.upbound.io` API groups
