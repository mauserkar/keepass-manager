GO ?= go
GOFMT ?= gofmt
SRC_DIR := src
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
DIST_DIR := $(CURDIR)/dist/$(VERSION)
BIN := $(DIST_DIR)/kp
LDFLAGS := -X main.version=$(VERSION)

.DEFAULT_GOAL := help

.PHONY: help build build-versioned vet fmt fmt-check check install clean dist

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build kp into dist/<version>/kp
	@mkdir -p $(DIST_DIR)
	cd $(SRC_DIR) && $(GO) build -o $(BIN) .

build-versioned: ## Build kp into dist/<version>/kp with a version stamp (VERSION=x.y.z make build-versioned)
	@mkdir -p $(DIST_DIR)
	cd $(SRC_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o $(BIN) .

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

install: build ## Install dist/<version>/kp to ~/go/bin/kp
	install -m755 $(BIN) $(HOME)/go/bin/kp

clean: ## Remove built binaries and dist artifacts
	rm -rf dist

dist: ## Cross-compile linux/darwin x amd64/arm64 into dist/<version>/
	@mkdir -p $(DIST_DIR)
	@for os in linux darwin; do \
		for arch in amd64 arm64; do \
			out="$(DIST_DIR)/kp_$(VERSION)_$${os}_$${arch}"; \
			echo "Building $$out"; \
			( cd $(SRC_DIR) && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
				$(GO) build -ldflags "$(LDFLAGS)" -o "$$out" . ) || exit 1; \
		done; \
	done