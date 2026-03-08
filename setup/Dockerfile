# syntax=docker/dockerfile:1

FROM debian:bookworm-slim

ARG TARGETARCH

# Pinned tool versions
ARG KIND_VERSION=0.31.0
ARG KUBECTL_VERSION=1.35.2
ARG HELM_VERSION=4.1.0
ARG DOCKER_VERSION=28.1.1

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    jq \
  && rm -rf /var/lib/apt/lists/*

# Install Docker CLI (static binary — avoids outdated docker.io Debian package)
RUN curl -fsSL "https://download.docker.com/linux/static/stable/$(uname -m)/docker-${DOCKER_VERSION}.tgz" \
    | tar xz -C /usr/local/bin --strip-components=1 docker/docker

# Install kind
RUN curl -Lo /usr/local/bin/kind \
    "https://kind.sigs.k8s.io/dl/v${KIND_VERSION}/kind-linux-${TARGETARCH}" \
  && chmod +x /usr/local/bin/kind

# Install kubectl
RUN curl -Lo /usr/local/bin/kubectl \
    "https://dl.k8s.io/release/v${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl" \
  && chmod +x /usr/local/bin/kubectl

# Install helm
RUN curl -fsSL "https://get.helm.sh/helm-v${HELM_VERSION}-linux-${TARGETARCH}.tar.gz" \
    | tar xz -C /usr/local/bin --strip-components=1 "linux-${TARGETARCH}/helm"

COPY kind-config.yaml /setup/kind-config.yaml
COPY providers/ /setup/providers/
COPY scripts/bootstrap.sh /setup/scripts/bootstrap.sh
RUN chmod +x /setup/scripts/bootstrap.sh

ENTRYPOINT ["/setup/scripts/bootstrap.sh"]
