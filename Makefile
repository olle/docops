# Run Go through mise so the version pinned in mise.toml is always used.
GO ?= mise exec -- go
GOFMT ?= $(shell $(GO) env GOROOT)/bin/gofmt

.PHONY: all
all: build run

.PHONY: run
run: verify
	$(GO) run ./cmd/docops -debug

##
## Cross-compile the docops Go binary for macOS.
## Outputs to bin/docops.
##
.PHONY: build build-macos
build: fmt verify build-macos
	@echo "Build complete. Binaries in bin/"
	@ls -lh bin/*

build-macos:
	@mkdir -p bin
	@echo "Building docops for macOS..."
	GOOS=darwin GOARCH=arm64 $(GO) build -o bin/docops ./cmd/docops

##
## Build and serve the example project from its own folder.
##
.PHONY: example
example: build-macos
	@echo "Serving examples/hello-world at http://localhost:8080"
	cd examples/hello-world && ../../bin/docops -web

##
## Regenerate embedded assets (e.g. minified CSS) from their sources.
##
.PHONY: generate
generate:
	$(GO) generate ./...

##
## Format all Go source files.
##
.PHONY: format fmt
format fmt:
	$(GO) fmt ./...

##
## Verify the codebase: formatting, generated assets, vetting, tests and
## parsing the example catalog.
##
.PHONY: verify v verify-fmt verify-generated verify-vet verify-test verify-catalog
verify v: verify-fmt verify-generated verify-vet verify-test verify-catalog

.PHONY: verify-fmt
verify-fmt:
	@files=$$($(GOFMT) -l .); \
	if [ -n "$$files" ]; then \
		echo "Go files need formatting (run 'make fmt'):" >&2; \
		echo "$$files" >&2; \
		exit 1; \
	fi

.PHONY: verify-generated
verify-generated:
	@tmp=$$(mktemp); \
	trap 'rm -f "$$tmp"' EXIT; \
	$(GO) run ./cmd/minifycss -in internal/assets/style.css -out "$$tmp" >/dev/null; \
	diff -u internal/assets/style.min.css "$$tmp"

.PHONY: verify-vet
verify-vet:
	$(GO) vet ./...

.PHONY: verify-test
verify-test:
	$(GO) test ./...

.PHONY: verify-catalog
verify-catalog:
	$(GO) run ./cmd/docops -debug > /dev/null

