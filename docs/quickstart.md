# Quickstart

## Prerequisites

- Docker (with Docker socket accessible)
- `make`
- `kubectl`

## Bootstrap

Build the images and create a local KinD cluster with everything installed:

```bash
make bootstrap
```

This will:
1. Build the app and setup Docker images
2. Create a KinD cluster named `dot-ip`
3. Install NGINX Ingress Controller
4. Install Crossplane with inference configurations
5. Deploy dot-inference-plane with Ingress

## Access

Open the UI in your browser:

```
http://dot-ip.127.0.0.1.nip.io
```

Retrieve the admin token:

```bash
kubectl get secret admin-token -n dot-inference-plane -o jsonpath='{.data.token}' | base64 -d; echo
```

Paste the token into the login page to access the catalog.

## Verify

Test the health endpoint:

```bash
curl http://dot-ip.127.0.0.1.nip.io/healthz
```

Test the catalog API (replace `<token>` with your admin token):

```bash
curl -H "Authorization: Bearer <token>" http://dot-ip.127.0.0.1.nip.io/api/v1/catalog
```

## Teardown

Delete the KinD cluster:

```bash
kind delete cluster --name dot-ip
```
