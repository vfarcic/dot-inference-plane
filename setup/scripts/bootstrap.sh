#!/usr/bin/env bash
set -euo pipefail

# ── Configuration ────────────────────────────────────────────────────────────
CLUSTER_NAME="${CLUSTER_NAME:-dot-ip}"
CROSSPLANE_VERSION="${CROSSPLANE_VERSION:-2.2}"
DOT_IP_CHART="${DOT_IP_CHART:-/chart/dot-inference-plane}"
DOT_IP_NAMESPACE="${DOT_IP_NAMESPACE:-dot-inference-plane}"
ADMIN_TOKEN="${ADMIN_TOKEN:-}"
KIND_CONFIG="${KIND_CONFIG:-/setup/kind-config.yaml}"

info()  { echo "==> $*"; }
ok()    { echo "  ✓ $*"; }

# ── Step 1: Kind cluster ────────────────────────────────────────────────────
info "Step 1: Creating kind cluster '${CLUSTER_NAME}'"
if kind get clusters 2>/dev/null | grep -q "^${CLUSTER_NAME}$"; then
  ok "Cluster '${CLUSTER_NAME}' already exists, skipping"
else
  kind create cluster --name "${CLUSTER_NAME}" --config "${KIND_CONFIG}" --wait 120s
  ok "Cluster created"
fi

kubectl cluster-info --context "kind-${CLUSTER_NAME}"

# ── Step 2: Install NGINX Ingress Controller ──────────────────────────────
info "Step 2: Installing NGINX Ingress Controller"
if helm list -n ingress-nginx 2>/dev/null | grep -q ingress-nginx; then
  ok "NGINX Ingress already installed, skipping"
else
  helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx || true
  helm repo update
  helm install ingress-nginx ingress-nginx/ingress-nginx \
    --namespace ingress-nginx \
    --create-namespace \
    --set controller.hostPort.enabled=true \
    --set controller.service.type=NodePort \
    --set controller.watchIngressWithoutClass=true \
    --wait --timeout 120s
  ok "NGINX Ingress installed"
fi

# ── Step 3: Install Crossplane ──────────────────────────────────────────────
info "Step 3: Installing Crossplane ${CROSSPLANE_VERSION}"
if helm list -n crossplane-system 2>/dev/null | grep -q crossplane; then
  ok "Crossplane already installed, skipping"
else
  helm repo add crossplane-stable https://charts.crossplane.io/stable || true
  helm repo update
  helm install crossplane crossplane-stable/crossplane \
    --namespace crossplane-system \
    --create-namespace \
    --version "${CROSSPLANE_VERSION}" \
    --wait --timeout 120s
  ok "Crossplane installed"
fi

# ── Step 4: Wait for Crossplane ─────────────────────────────────────────────
info "Step 4: Waiting for Crossplane to be ready"
kubectl wait deployment/crossplane \
  -n crossplane-system \
  --for=condition=Available \
  --timeout=120s
ok "Crossplane is ready"

# ── Step 5: Apply Configuration CRs ─────────────────────────────────────────
info "Step 5: Applying Crossplane Configuration packages"
kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: dot-kubernetes
spec:
  package: xpkg.upbound.io/devops-toolkit/dot-kubernetes:v2.0.21
EOF

kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: dot-inference
spec:
  package: xpkg.upbound.io/devops-toolkit/dot-inference:v0.1.6
EOF
ok "Configurations applied"

# ── Step 6: Wait for CRDs ───────────────────────────────────────────────────
info "Step 6: Waiting for CRDs to become available"
echo "  Waiting for clusters.devopstoolkit.ai..."
kubectl wait --for=condition=Established \
  crd/clusters.devopstoolkit.ai \
  --timeout=300s 2>/dev/null || \
  (echo "  Waiting for CRD to appear..." && \
   until kubectl get crd clusters.devopstoolkit.ai &>/dev/null; do sleep 5; done && \
   kubectl wait --for=condition=Established crd/clusters.devopstoolkit.ai --timeout=300s)

echo "  Waiting for llminferences.inference.devopstoolkit.ai..."
kubectl wait --for=condition=Established \
  crd/llminferences.inference.devopstoolkit.ai \
  --timeout=300s 2>/dev/null || \
  (echo "  Waiting for CRD to appear..." && \
   until kubectl get crd llminferences.inference.devopstoolkit.ai &>/dev/null; do sleep 5; done && \
   kubectl wait --for=condition=Established crd/llminferences.inference.devopstoolkit.ai --timeout=300s)
ok "CRDs are available"

# ── Step 7: Load application image into kind ──────────────────────────────────
info "Step 7: Loading application image into kind"
APP_IMAGE="${APP_IMAGE:-dot-inference-plane:latest}"
kind load docker-image "${APP_IMAGE}" --name "${CLUSTER_NAME}"
ok "Image loaded"

# ── Step 8: Install dot-inference-plane ──────────────────────────────────────
info "Step 8: Installing dot-inference-plane"

INGRESS_HOST="dot-ip.127.0.0.1.nip.io"

HELM_ARGS=(
  dot-inference-plane "${DOT_IP_CHART}"
  --namespace "${DOT_IP_NAMESPACE}"
  --create-namespace
  --set ingress.enabled=true
  --set "ingress.host=${INGRESS_HOST}"
  --wait --timeout 120s
)

if [ -n "${ADMIN_TOKEN}" ]; then
  HELM_ARGS+=(--set "auth.adminToken=${ADMIN_TOKEN}")
fi

if helm list -n "${DOT_IP_NAMESPACE}" 2>/dev/null | grep -q dot-inference-plane; then
  helm upgrade "${HELM_ARGS[@]}"
  ok "dot-inference-plane upgraded"
else
  helm install "${HELM_ARGS[@]}"
  ok "dot-inference-plane installed"
fi

# ── Done ─────────────────────────────────────────────────────────────────────
echo ""
info "Bootstrap complete!"
echo ""
echo "  Admin token:"
echo "    kubectl get secret admin-token -n ${DOT_IP_NAMESPACE} -o jsonpath='{.data.token}' | base64 -d; echo"
echo ""
echo "  Application URL:"
echo "    http://${INGRESS_HOST}"
echo ""
echo "  Test:"
echo "    curl http://${INGRESS_HOST}/healthz"
