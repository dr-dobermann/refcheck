GO = go
GOLANGCI_LINT_VERSION ?= v2.15.0
COVERCHECK_VERSION ?= latest
# Releases before v1.11.0 cannot load the standard library of Go 1.27.
GOVULNCHECK_VERSION ?= v1.11.0
GOBIN ?= $(shell $(GO) env GOPATH)/bin

# Coverage gate over the changed lines.
COVER_MIN ?= 80
COVER_BASE ?= origin/master
COVER_PROFILES ?= coverage.txt
COVER_EXCLUDE_LINES ?=
COVER_EXCLUDE_PATHS ?=

# The installer is saved first: in a pipe a failed download would go unnoticed.
# It comes from the tag of the linter: the one on master may be broken.
tools:
	@mkdir -p bin
	curl -sSfL -o bin/install-golangci-lint.sh \
		https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_LINT_VERSION)/install.sh
	sh bin/install-golangci-lint.sh -b "$(GOBIN)" $(GOLANGCI_LINT_VERSION)
	$(GO) install github.com/dr-dobermann/covercheck/cmd/covercheck@$(COVERCHECK_VERSION)
.PHONY: tools

build:
	$(GO) build ./...
.PHONY: build

test:
	$(GO) test -race -coverprofile=coverage.txt ./...
.PHONY: test

lint:
	golangci-lint run --timeout=5m
.PHONY: lint

vuln:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...
.PHONY: vuln

# Check the coverage of the changed lines (cmd/ is excluded by default).
# Consumes the coverage profile that `test` writes. Fetch the base branch first
# if local origin/master is stale.
cover-check:
	covercheck -min $(COVER_MIN) -base $(COVER_BASE) -profiles $(COVER_PROFILES) $(if $(COVER_EXCLUDE_LINES),-exclude-lines "$(COVER_EXCLUDE_LINES)") $(if $(COVER_EXCLUDE_PATHS),-exclude-paths "$(COVER_EXCLUDE_PATHS)")
.PHONY: cover-check

# Check the references from the code to the design documents with the utility of
# this working copy.
refs:
	$(GO) build -o bin/refcheck ./cmd/refcheck
	PATH="$(CURDIR)/bin:$$PATH" scripts/refcheck.sh $(COVER_BASE)
.PHONY: refs

# Local equivalent of the GitHub check job.
# Keep this as a recipe, not prerequisites, so order is stable under `make -j`.
check:
	$(MAKE) lint
	$(MAKE) build
	$(MAKE) test
	$(MAKE) cover-check
	$(MAKE) refs
	$(MAKE) vuln
.PHONY: check
