#!/usr/bin/env bash
set -euo pipefail

# ── Configuration ────────────────────────────────────────────────────────────
CLUSTER_NAME="${CLUSTER_NAME:-dot-ip}"
CROSSPLANE_VERSION="${CROSSPLANE_VERSION:-1.19}"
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

# ── Step 2: Install Crossplane ──────────────────────────────────────────────
info "Step 2: Installing Crossplane ${CROSSPLANE_VERSION}"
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

# ── Step 3: Wait for Crossplane ─────────────────────────────────────────────
info "Step 3: Waiting for Crossplane to be ready"
kubectl wait deployment/crossplane \
  -n crossplane-system \
  --for=condition=Available \
  --timeout=120s
ok "Crossplane is ready"

# ── Step 4: Apply Configuration CRs ─────────────────────────────────────────
info "Step 4: Applying Crossplane Configuration packages"
kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: dot-kubernetes
spec:
  package: xpkg.upbound.io/devopstoolkit/dot-kubernetes:v0.12.1
EOF

kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: dot-inference
spec:
  package: xpkg.upbound.io/devopstoolkit/dot-inference:v0.0.4
EOF
ok "Configurations applied"

# ── Step 5: Wait for CRDs ───────────────────────────────────────────────────
info "Step 5: Waiting for CRDs to become available"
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

# ── Step 6: Install dot-inference-plane ──────────────────────────────────────
info "Step 6: Installing dot-inference-plane"

HELM_ARGS=(
  dot-inference-plane "${DOT_IP_CHART}"
  --namespace "${DOT_IP_NAMESPACE}"
  --create-namespace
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
echo "  Port-forward:"
echo "    kubectl port-forward svc/dot-inference-plane -n ${DOT_IP_NAMESPACE} 8080:80"
echo ""
echo "  Test:"
echo "    curl http://localhost:8080/healthz"
