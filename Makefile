APP_IMAGE   ?= dot-inference-plane
SETUP_IMAGE ?= dot-ip-setup
TAG         ?= latest
CHART_DIR   := chart/dot-inference-plane
CLUSTER_NAME ?= dot-ip

.PHONY: build-app build-setup helm-lint helm-template bootstrap dev-ui build-ui

build-app:
	docker build -t $(APP_IMAGE):$(TAG) .

build-setup:
	docker build -t $(SETUP_IMAGE):$(TAG) setup/

helm-lint:
	helm lint $(CHART_DIR)

helm-template:
	helm template dot-inference-plane $(CHART_DIR)

dev-ui:
	cd ui && npm run dev

build-ui:
	cd ui && npm ci && npm run build

bootstrap: build-app build-setup
	@touch $(CURDIR)/kubeconfig.yaml
	docker run --rm \
		--network host \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v $(CURDIR)/$(CHART_DIR):/chart/dot-inference-plane \
		-v $(CURDIR)/kubeconfig.yaml:/output/kubeconfig.yaml \
		-e CLUSTER_NAME=$(CLUSTER_NAME) \
		-e APP_IMAGE=$(APP_IMAGE):$(TAG) \
		-e KUBECONFIG_OUTPUT=/output/kubeconfig.yaml \
		$(SETUP_IMAGE):$(TAG)
