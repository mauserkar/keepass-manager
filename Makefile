# Makefile for the kp KeePass client (the Go module lives in src/).

GO ?= go
GOFMT ?= gofmt
SRC_DIR := src
BIN := $(SRC_DIR)/kp
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DIST_DIR := dist/$(VERSION)
LDFLAGS := -X main.version=$(VERSION)

.DEFAULT_GOAL := help

.PHONY: help build build-versioned vet fmt fmt-check check install clean dist

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build src/kp
	cd $(SRC_DIR) && $(GO) build -o kp .

build-versioned: ## Build src/kp with a version stamp (VERSION=x.y.z make build-versioned)
	cd $(SRC_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o kp .

vet: ## Run go vet from src/
	cd $(SRC_DIR) && $(GO) vet ./...

fmt: ## Format Go sources with gofmt -w
	cd $(SRC_DIR) && $(GOFMT) -w .

fmt-check: ## Fail if any Go source is not gofmt-formatted (CI parity)
	@unformatted="$$(cd $(SRC_DIR) && $(GOFMT) -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "These files are not gofmt-formatted:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

check: fmt-check vet build ## Run local CI checks (fmt-check, vet, build)

install: build ## Install src/kp to ~/go/bin/kp
	install -m755 $(BIN) $(HOME)/go/bin/kp

clean: ## Remove built binaries and dist artifacts
	rm -f $(BIN)
	rm -rf $(DIST_DIR)
	@rmdir dist 2>/dev/null || true

dist: ## Cross-compile linux/darwin x amd64/arm64 into dist/<version>/
	@mkdir -p $(DIST_DIR)
	@for os in linux darwin; do \
		for arch in amd64 arm64; do \
			out="../$(DIST_DIR)/kp_$(VERSION)_$${os}_$${arch}"; \
			echo "Building $(DIST_DIR)/kp_$(VERSION)_$${os}_$${arch}"; \
			( cd $(SRC_DIR) && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
				$(GO) build -ldflags "$(LDFLAGS)" -o "$$out" . ) || exit 1; \
		done; \
	done
