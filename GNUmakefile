# gfs — build, test, release scaffolding (GNU Make).
# Feature code lands via GSD against docs/SPECIFICATIONS.md.

APP_NAME := gfs
BIN_DIR  := bin
MODULE   := github.com/hrodrig/groot-share

VERSION_RAW ?= $(shell cat VERSION 2>/dev/null | tr -d '\n\r')
VERSION     := $(patsubst v%,%,$(VERSION_RAW))
TAG         := v$(VERSION)
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BRANCH      := $(shell git symbolic-ref --short HEAD 2>/dev/null || echo unknown)
BUILDDATE   := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -s -w \
	-X 'main.version=$(VERSION)' \
	-X 'main.commit=$(COMMIT)' \
	-X 'main.branch=$(BRANCH)' \
	-X 'main.buildDate=$(BUILDDATE)'

GOLANGCI_LINT_VERSION ?= v2.14.0
# Gate like groot: release-check runs cover; override locally with COVER_MIN=0 if needed.
COVER_MIN ?= 80
# Keep in sync with the go.mod replace for golang.org/x/net (CI check-x-net-pin).
X_NET_MIN_VERSION ?= v0.65.0
GOVULNCHECK_VERSION ?= v1.10.0
GOCYCLO_VERSION ?= v0.6.0
GOSEC_VERSION ?= v2.30.0
STATICCHECK_VERSION ?= 2026.2.2
GITLEAKS_VERSION ?= v8.30.1
GRYPE_FAIL_ON ?= high
GRYPE_DIR_EXCLUDES := --exclude './bin/**' --exclude './dist/**' --exclude './.gocache/**' --exclude './.gotmp/**'
GRYPE_IMAGE ?= anchore/grype:v0.122.1@sha256:661583704a253c0448ed63998b5ea2cd9d5a76ee71eedc4aed439b8ce3e93a1c
STRICT_RELEASE ?= 0
IMAGE     ?= $(APP_NAME):local
IMAGE_AMD64 ?= $(IMAGE)-amd64
PLATFORMS ?= linux/amd64,linux/arm64
DIST          := dist
FREEBSD_ARCH  ?= amd64
OPENBSD_ARCH  ?= amd64
ENV_FILE      ?= .env

check-docker = @docker info >/dev/null 2>&1 || { echo "Error: Docker is not running. Start Docker and try again."; exit 1; }

DOCKER_BUILD_ARGS := \
	--build-arg APP_VERSION=$(VERSION) \
	--build-arg GIT_COMMIT=$(COMMIT) \
	--build-arg GIT_BRANCH=$(BRANCH) \
	--build-arg BUILD_DATE=$(BUILDDATE)

GREEN  := \033[0;32m
YELLOW := \033[0;33m
CYAN   := \033[0;36m
RESET  := \033[0m
ifneq ($(NO_COLOR),)
  GREEN  :=
  YELLOW :=
  CYAN   :=
  RESET  :=
endif

.DEFAULT_GOAL := help

.PHONY: help all build test cover cover-patch-check fmt fmt-check lint-fix lint vet run serve clean install \
	docker-build docker-build-amd64 docker-scan goreleaser-check release-check release-sync-check ci \
	gocyclo govulncheck vulncheck grype gosec staticcheck gitleaks tools security check-x-net-pin \
	dist-freebsd dist-openbsd port-freebsd-sync port-openbsd-sync man-sync

help:
	@echo "$(GREEN)gfs$(RESET) — groot files share"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "$(YELLOW)Build:$(RESET)"
	@echo "  $(GREEN)build$(RESET)              Build $(BIN_DIR)/$(APP_NAME)"
	@echo "  $(GREEN)run$(RESET)                Run $(BIN_DIR)/$(APP_NAME) (env from shell)"
	@echo "  $(GREEN)serve$(RESET)              Run with $(ENV_FILE) (cp .env.example $(ENV_FILE))"
	@echo "  $(GREEN)install$(RESET)            Install to GOPATH/bin"
	@echo "  $(GREEN)clean$(RESET)              Remove $(BIN_DIR)/$(APP_NAME) and dist/"
	@echo ""
	@echo "$(YELLOW)Test / quality:$(RESET)"
	@echo "  $(GREEN)test$(RESET)               go test ./... -race -count=1"
	@echo "  $(GREEN)cover$(RESET)              Coverage; gate COVER_MIN=$(COVER_MIN)"
	@echo "  $(GREEN)cover-patch-check$(RESET)  Changed-line coverage ≥80% (BASE=origin/develop)"
	@echo "  $(GREEN)fmt-check$(RESET)          Fail if gofmt -s would change files"
	@echo "  $(GREEN)lint$(RESET)               golangci-lint ($(GOLANGCI_LINT_VERSION)) + x/net floor"
	@echo "  $(GREEN)vet$(RESET)                go vet ./..."
	@echo "  $(GREEN)gocyclo$(RESET)            Fail if complexity > 14"
	@echo "  $(GREEN)ci$(RESET)                 fmt-check + lint + gocyclo + test"
	@echo ""
	@echo "$(YELLOW)Security:$(RESET)"
	@echo "  $(GREEN)govulncheck$(RESET)        golang.org/x/vuln ($(GOVULNCHECK_VERSION))"
	@echo "  $(GREEN)gosec$(RESET)              securego/gosec ($(GOSEC_VERSION))"
	@echo "  $(GREEN)staticcheck$(RESET)        honnef.co/go/tools ($(STATICCHECK_VERSION))"
	@echo "  $(GREEN)gitleaks$(RESET)           git + tracked-files scan ($(GITLEAKS_VERSION))"
	@echo "  $(GREEN)grype$(RESET)              Directory scan (fail-on $(GRYPE_FAIL_ON); pinned image)"
	@echo "  $(GREEN)security$(RESET)           govulncheck + gocyclo + grype + gosec + staticcheck + gitleaks"
	@echo "  $(GREEN)check-x-net-pin$(RESET)    Verify golang.org/x/net replace ≥ $(X_NET_MIN_VERSION)"
	@echo ""
	@echo "$(YELLOW)Docker / release:$(RESET)"
	@echo "  $(GREEN)docker-build$(RESET)       Local image ($(IMAGE)) — native arch"
	@echo "  $(GREEN)docker-build-amd64$(RESET)  Local image for x86_64 VPS ($(IMAGE_AMD64)); use this from Apple Silicon"
	@echo "  $(GREEN)docker-scan$(RESET)        docker-build + Grype image scan"
	@echo "  $(GREEN)goreleaser-check$(RESET)   goreleaser check"
	@echo "  $(GREEN)release-check$(RESET)      VERSION + sync-check + goreleaser + fmt-check + lint + cover + security"
	@echo "  $(GREEN)release-sync-check$(RESET) Fail if README/man/BSD ports drift from VERSION"
	@echo ""
	@echo "$(YELLOW)BSD ports:$(RESET)"
	@echo "  $(GREEN)man-sync$(RESET)            Bump .TH in contrib/man from VERSION"
	@echo "  $(GREEN)port-freebsd-sync$(RESET)   PORTVERSION in contrib/freebsd/Makefile"
	@echo "  $(GREEN)port-openbsd-sync$(RESET)   Version fields in contrib/openbsd/port/Makefile"
	@echo "  $(GREEN)dist-freebsd$(RESET)        Tarball FREEBSD_ARCH=$(FREEBSD_ARCH)"
	@echo "  $(GREEN)dist-openbsd$(RESET)        Tarball OPENBSD_ARCH=$(OPENBSD_ARCH)"
	@echo ""
	@echo "$(CYAN)Contract:$(RESET) docs/SPECIFICATIONS.md  |  VERSION=$(VERSION)  |  COVER_MIN=$(COVER_MIN)"

all: build

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME) ./cmd/$(APP_NAME)

install: build
	install -m 755 $(BIN_DIR)/$(APP_NAME) $$(go env GOPATH)/bin/$(APP_NAME)

clean:
	rm -rf $(BIN_DIR)/$(APP_NAME) dist coverage.out

run: build
	$(BIN_DIR)/$(APP_NAME)

serve: build
	@test -f $(ENV_FILE) || { echo "Error: $(ENV_FILE) missing — cp .env.example $(ENV_FILE)"; exit 1; }
	@set -a && . ./$(ENV_FILE) && set +a && mkdir -p "$$GFS_DATA_DIR" && exec $(BIN_DIR)/$(APP_NAME)

test:
	go test ./... -race -count=1

cover:
	go test ./... -race -count=1 -covermode=atomic -coverpkg=./... -coverprofile=coverage.out
	@P=$$(go tool cover -func=coverage.out | tail -1 | sed 's/^.*[[:space:]]\([0-9.]*\)%.*/\1/'); \
		echo "total (merged) statement coverage: $$P% (minimum $(COVER_MIN)%)"; \
		if [ "$(COVER_MIN)" -gt 0 ]; then \
			command -v bc >/dev/null 2>&1 || { echo "COVER_MIN>0 requires bc"; exit 1; }; \
			if [ "$$(echo "$$P < $(COVER_MIN)" | bc)" -eq 1 ]; then \
				echo "coverage below $(COVER_MIN)%"; exit 1; \
			fi; \
		fi

# cover-patch-check: changed coverable Go lines >= COVER_MIN%. Needs coverage.out and BASE=<git-ref>.
cover-patch-check:
	@test -n "$(BASE)" || (echo "Error: set BASE=<git-ref> (e.g. origin/develop)"; exit 2)
	@test -f coverage.out || (echo "Error: coverage.out missing — run make cover first"; exit 2)
	go run ./tools/cmd/coverpatch -profile=coverage.out -base="$(BASE)" -min=$(COVER_MIN)

fmt:
	gofmt -w .

fmt-check:
	@out=$$(gofmt -s -l .); if [ -n "$$out" ]; then echo "Run: make lint-fix"; echo "$$out"; exit 1; fi

lint-fix:
	gofmt -s -w .

lint:
	@$(MAKE) check-x-net-pin
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...; \
	fi

# Verify the golang.org/x/net floor (see X_NET_MIN_VERSION).
check-x-net-pin:
	@echo "Checking golang.org/x/net floor (minimum $(X_NET_MIN_VERSION))..."
	@replace_ver=$$(sed -nE 's/^replace golang\.org\/x\/net => golang\.org\/x\/net (v[0-9][^[:space:]]*).*/\1/p' go.mod | head -n1); \
	if [ -z "$$replace_ver" ]; then \
		echo "go.mod is missing the golang.org/x/net replace directive."; \
		echo "add it with: go mod edit -replace golang.org/x/net=golang.org/x/net@$(X_NET_MIN_VERSION)"; \
		exit 1; \
	fi; \
	lowest=$$(printf '%s\n%s\n' "$(X_NET_MIN_VERSION)" "$$replace_ver" | sort -V | head -n1); \
	if [ "$$lowest" != "$(X_NET_MIN_VERSION)" ]; then \
		echo "go.mod replace pins golang.org/x/net at $$replace_ver (< $(X_NET_MIN_VERSION))."; \
		exit 1; \
	fi; \
	if ! grep -qE '^golang\.org/x/net '"$$replace_ver"'([[:space:]]|/)' go.sum; then \
		echo "go.sum is missing hashes for golang.org/x/net $$replace_ver."; \
		echo "run: go get golang.org/x/net@$(X_NET_MIN_VERSION) && go mod tidy"; \
		exit 1; \
	fi; \
	echo "OK: golang.org/x/net replace $$replace_ver (≥ $(X_NET_MIN_VERSION))"

vet:
	go vet ./...

gocyclo:
	go run github.com/fzipp/gocyclo/cmd/gocyclo@$(GOCYCLO_VERSION) -over 14 .

govulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

vulncheck: govulncheck

grype:
	@if command -v grype >/dev/null 2>&1; then \
		grype dir:. $(GRYPE_DIR_EXCLUDES) --fail-on $(GRYPE_FAIL_ON); \
	else \
		echo "grype not found locally, using container image..."; \
		docker run --rm --pull=always -v "$(CURDIR):/workspace" $(GRYPE_IMAGE) \
			dir:/workspace $(GRYPE_DIR_EXCLUDES) --fail-on $(GRYPE_FAIL_ON); \
	fi

tools:
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	go install github.com/fzipp/gocyclo/cmd/gocyclo@$(GOCYCLO_VERSION)
	go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)

gosec:
	go run github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION) -quiet -nosec-require-rules -nosec-require-justification ./...

staticcheck:
	go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) ./...

# History scan plus tracked files only, so ignored local artifacts do not fail the gate.
gitleaks:
	go run github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION) git --redact=100 --no-banner --config .gitleaks.toml .
	@set -e; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	git ls-files -z | while IFS= read -r -d '' f; do \
		mkdir -p "$$tmp/$$(dirname "$$f")"; \
		cp "$$f" "$$tmp/$$f"; \
	done; \
	go run github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION) dir --redact=100 --no-banner --config "$(CURDIR)/.gitleaks.toml" "$$tmp"

security: govulncheck gocyclo grype gosec staticcheck gitleaks
	@echo "$(GREEN)OK: security (govulncheck, gocyclo, grype, gosec, staticcheck, gitleaks)$(RESET)"

ci: fmt-check lint gocyclo test
	@echo "$(GREEN)OK: ci (fmt-check, lint, gocyclo, test)$(RESET)"

docker-build:
	$(check-docker)
	docker build $(DOCKER_BUILD_ARGS) -t $(IMAGE) .

docker-build-amd64:
	$(check-docker)
	docker buildx build $(DOCKER_BUILD_ARGS) --platform linux/amd64 --load -t $(IMAGE_AMD64) .

docker-scan: docker-build
	@command -v grype >/dev/null 2>&1 || { echo "grype required: https://github.com/anchore/grype"; exit 1; }
	grype docker:$(IMAGE) --fail-on $(GRYPE_FAIL_ON)

goreleaser-check:
	@command -v goreleaser >/dev/null 2>&1 || { echo "goreleaser required: https://goreleaser.com/install/"; exit 1; }
	@if git remote get-url origin >/dev/null 2>&1; then \
		goreleaser check; \
	else \
		echo "$(YELLOW)goreleaser check skipped: no git remote origin (local-first)$(RESET)"; \
	fi

# goreleaser-check skips gracefully only if origin is missing.
release-check:
	@test -f VERSION || { echo "VERSION file is required"; exit 1; }
	@echo "Release version: $(VERSION) (tag: $(TAG))"
	@echo "$(VERSION)" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "VERSION must be semver (e.g. 0.1.0)"; exit 1; }
	@$(MAKE) release-sync-check
	@$(MAKE) goreleaser-check
	@$(MAKE) fmt-check
	@$(MAKE) lint
	@$(MAKE) cover
	@$(MAKE) security
	@if [ "$(STRICT_RELEASE)" = "1" ]; then $(MAKE) docker-scan; fi
	@echo "$(GREEN)release-check OK$(RESET)"

# Fail if any version surface drifts from VERSION (README badge, man page .TH, BSD ports, CHANGELOG heading).
release-sync-check:
	@badge=$$(grep -o 'badge/version-[0-9][0-9.]*' README.md | head -1); \
	man=$$(grep -o '"gfs v[0-9][0-9.]*"' contrib/man/man1/gfs.1 | head -1); \
	fport=$$(grep -o '^PORTVERSION=	[0-9][0-9.]*' contrib/freebsd/Makefile | head -1); \
	opkg=$$(grep -o '^PKGNAME =	gfs-[0-9][0-9.]*' contrib/openbsd/port/Makefile | head -1); \
	chead=$$(grep -o '^## \[[0-9][0-9.]*\]' CHANGELOG.md | head -1); \
	fail=0; \
	[ "$$badge" = "badge/version-$(VERSION)" ] || { echo "DRIFT: README badge $$badge != $(VERSION)"; fail=1; }; \
	[ "$$man" = "\"gfs v$(VERSION)\"" ] || { echo "DRIFT: man .TH $$man != v$(VERSION)"; fail=1; }; \
	[ "$$fport" = "PORTVERSION=	$(VERSION)" ] || { echo "DRIFT: freebsd PORTVERSION $$fport != $(VERSION)"; fail=1; }; \
	[ "$$opkg" = "PKGNAME =	gfs-$(VERSION)" ] || { echo "DRIFT: openbsd PKGNAME $$opkg != $(VERSION)"; fail=1; }; \
	[ "$$chead" = "## [$(VERSION)]" ] || { echo "DRIFT: CHANGELOG heading $$chead != [$(VERSION)]"; fail=1; }; \
	if [ $$fail -ne 0 ]; then echo "Run 'make man-sync port-freebsd-sync port-openbsd-sync' and update README badge + CHANGELOG."; exit 1; fi; \
	echo "version surfaces in sync with $(VERSION)"

man-sync:
	@today=$$(date +%Y-%m-%d); \
	f=contrib/man/man1/gfs.1; \
	test -f "$$f" || { echo "Error: $$f not found"; exit 1; }; \
	sed -i.bak "s/^\.TH .*/.TH GFS 1 \"$$today\" \"gfs v$(VERSION)\" \"User Commands\"/" "$$f"; \
	rm -f "$$f.bak"; \
	echo "Updated $$f .TH to gfs v$(VERSION) ($$today)"

port-freebsd-sync:
	@[ -n "$(VERSION)" ] || { echo "Error: VERSION file empty or missing"; exit 1; }
	@sed -i.bak "s/^PORTVERSION=.*/PORTVERSION=\t$(VERSION)/" contrib/freebsd/Makefile
	@rm -f contrib/freebsd/Makefile.bak
	@echo "Updated contrib/freebsd/Makefile PORTVERSION to $(VERSION)"

port-openbsd-sync:
	@[ -n "$(VERSION)" ] || { echo "Error: VERSION file empty or missing"; exit 1; }
	@test -f contrib/openbsd/port/Makefile || { echo "Error: contrib/openbsd/port/Makefile not found"; exit 1; }
	@sed -i.bak \
	  -e 's#^DISTNAME =.*#DISTNAME =\tgfs_v$(VERSION)_openbsd_$${MACHINE_ARCH:S/aarch64/arm64/}#' \
	  -e 's#^PKGNAME =.*#PKGNAME =\tgfs-$(VERSION)#' \
	  -e 's#^MASTER_SITES =.*#MASTER_SITES =\thttps://github.com/hrodrig/groot-share/releases/download/v$(VERSION)/#' \
	  -e 's#^DISTFILES =.*#DISTFILES =\tgfs_v$(VERSION)_openbsd_$${MACHINE_ARCH:S/aarch64/arm64/}.tar.gz#' \
	  contrib/openbsd/port/Makefile
	@rm -f contrib/openbsd/port/Makefile.bak
	@echo "Updated contrib/openbsd/port/Makefile to $(VERSION)"

dist-freebsd:
	@set -e; \
	ver="$(VERSION)"; \
	[ -n "$$ver" ] || { echo "Error: VERSION file is required"; exit 1; }; \
	echo "$$ver" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "Error: VERSION must be semantic MAJOR.MINOR.PATCH (got: $$ver)"; exit 1; }; \
	echo "$(FREEBSD_ARCH)" | grep -qE '^(amd64|arm64)$$' || { echo "Error: FREEBSD_ARCH must be amd64 or arm64"; exit 1; }; \
	arch="$(FREEBSD_ARCH)"; \
	out="$(DIST)/gfs_v$${ver}_freebsd_$$arch.tar.gz"; \
	stage="/tmp/gfs-dist-root-$$PPID"; \
	tmpbin="$(DIST)/gfs-freebsd-$$arch-$$PPID"; \
	echo "Building gfs for FreeBSD $$arch with VERSION=v$$ver..."; \
	mkdir -p "$(DIST)"; \
	GOOS=freebsd GOARCH="$$arch" go build -trimpath -ldflags "$(LDFLAGS)" -o "$$tmpbin" ./cmd/gfs; \
	rm -rf "$$stage"; \
	mkdir -p "$$stage/share/doc/gfs" "$$stage/share/man/man1"; \
	cp "$$tmpbin" "$$stage/gfs"; \
	rm -f "$$tmpbin"; \
	cp LICENSE "$$stage/share/doc/gfs/LICENSE"; \
	cp README.md "$$stage/share/doc/gfs/README.md"; \
	cp contrib/man/man1/gfs.1 "$$stage/share/man/man1/gfs.1"; \
	tar -C "$$stage" -czf "$$out" .; \
	rm -rf "$$stage"; \
	echo "Wrote $$out"

dist-openbsd:
	@set -e; \
	ver="$(VERSION)"; \
	[ -n "$$ver" ] || { echo "Error: VERSION file is required"; exit 1; }; \
	echo "$$ver" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "Error: VERSION must be semantic MAJOR.MINOR.PATCH (got: $$ver)"; exit 1; }; \
	echo "$(OPENBSD_ARCH)" | grep -qE '^(amd64|arm64)$$' || { echo "Error: OPENBSD_ARCH must be amd64 or arm64"; exit 1; }; \
	arch="$(OPENBSD_ARCH)"; \
	out="$(DIST)/gfs_v$${ver}_openbsd_$$arch.tar.gz"; \
	stage="/tmp/gfs-openbsd-dist-root-$$PPID"; \
	tmpbin="$(DIST)/gfs-openbsd-$$arch-$$PPID"; \
	echo "Building gfs for OpenBSD $$arch with VERSION=v$$ver..."; \
	mkdir -p "$(DIST)"; \
	GOOS=openbsd GOARCH="$$arch" go build -trimpath -ldflags "$(LDFLAGS)" -o "$$tmpbin" ./cmd/gfs; \
	rm -rf "$$stage"; \
	mkdir -p "$$stage/share/doc/gfs" "$$stage/share/man/man1"; \
	cp "$$tmpbin" "$$stage/gfs"; \
	rm -f "$$tmpbin"; \
	cp LICENSE "$$stage/share/doc/gfs/LICENSE"; \
	cp README.md "$$stage/share/doc/gfs/README.md"; \
	cp contrib/man/man1/gfs.1 "$$stage/share/man/man1/gfs.1"; \
	tar -C "$$stage" -czf "$$out" .; \
	rm -rf "$$stage"; \
	echo "Wrote $$out"
