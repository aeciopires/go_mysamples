# Makefile for go_mysamples.
#
# Every target here is a *shortcut* for go commands documented step by step
# in REQUIREMENTS.md, docs/TESTING.md and each lesson's README. Learn the
# long form first - `cd lessons && go run ./01_hello_world`,
# `go test ./...` - then use these once you know what they run.
# `make` (or `make help`) lists every target.

SHELL := /bin/bash

.DEFAULT_GOAL := help

## Lesson number for run/test-lesson/bench/fuzz, e.g. LESSON=10
LESSON ?=
## Extra arguments passed to the program by `make run`
ARGS ?=
## How long `make fuzz` fuzzes each target
FUZZTIME ?= 10s
## Minimum total coverage (percent) enforced by `make coverage`
COVERAGE_MIN ?= 80
## SKIP_COVERAGE_CHECK=1 makes `make coverage` report without failing
SKIP_COVERAGE_CHECK ?=
## Version injected into binaries with -ldflags "-X main.version=..."
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
## Platforms built by `make cross` (GOOS/GOARCH pairs - `go tool dist list`)
PLATFORMS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64
## Docker image built by `make docker-build` (lesson 22)
IMAGE ?= learning-go/build-distribute
# Pinned tool versions run with `go run tool@version` (no global install).
## govulncheck version run by vulncheck (go run, no global install)
GOVULNCHECK_VERSION ?= v1.8.0
## mermaid-cli version used by diagrams
MERMAID_CLI_VERSION ?= 12.0.0

LESSONS_DIR := lessons
TOOLS_DIR := tools
BIN_DIR := $(CURDIR)/bin
LESSON_DIR = $(firstword $(wildcard $(LESSONS_DIR)/$(LESSON)_*))
# Every lesson directory with a main package (lessons/NN_topic).
LESSON_DIRS := $(sort $(wildcard $(LESSONS_DIR)/[0-9][0-9]_*))
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: help check setup tidy fmt fmt-check vet lint test test-short test-lesson race coverage \
	bench fuzz run run-all build cross docker-build docker-run vulncheck docs-check docs-toc diagrams ci clean

##@ General

# Self-documented help. To show a new target in the help, add a comment
# starting with "##" on the line of the target ("target: ## Description").
# "##@ Name" starts a new section. Variables that can be overridden from the
# command line are documented with a "## Description" line just above the
# "VAR ?= value" line (a comment on the same line would add spaces to the
# value). Plain explanations use a single "#".
help: ## Show this list of targets
	@awk 'BEGIN { FS = ":.*## " } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5); next } \
		/^[a-zA-Z0-9_.-]+:.*## / { printf "  \033[36m%-21s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@awk '/^## / { desc = substr($$0, 4); next } \
		/^[A-Z_][A-Z0-9_]* *[?]=/ && desc != "" { n = split($$0, kv, / *[?]= */); def = (n > 1 && kv[2] != "") ? kv[2] : "empty"; \
			if (def ~ /[$$][(](shell|if) /) def = "computed, see the Makefile"; \
			if (!found++) printf "\n\033[1mVariables (override with make TARGET VAR=value)\033[0m\n"; \
			printf "  \033[36m%-21s\033[0m %s (default: %s)\n", kv[1], desc, def } \
		{ desc = "" }' $(MAKEFILE_LIST)
	@echo ""
	@echo "Examples:"
	@echo "  make run LESSON=01 ARGS=Gopher       make test-lesson LESSON=10"
	@echo "  make fuzz LESSON=10 FUZZTIME=30s     make cross VERSION=1.0.0"

check: ## Check your OS and every required/recommended/optional tool (REQUIREMENTS.md section 3)
	@bash scripts/check-deps.sh

setup: ## Install the pinned tools with mise and download the Go modules
	mise trust && mise install
	cd $(LESSONS_DIR) && go mod download
	cd $(TOOLS_DIR) && go mod download

##@ Quality

tidy: ## Run go mod tidy in every module
	cd $(LESSONS_DIR) && go mod tidy
	cd $(TOOLS_DIR) && go mod tidy

fmt: ## Format every Go file with gofmt
	gofmt -w $(LESSONS_DIR) $(TOOLS_DIR)

fmt-check: ## Fail if any Go file is not gofmt-formatted
	@files="$$(gofmt -l $(LESSONS_DIR) $(TOOLS_DIR))"; \
	if [ -n "$$files" ]; then echo "Not formatted (run 'make fmt'):"; echo "$$files"; exit 1; fi

vet: ## Run go vet in every module
	cd $(LESSONS_DIR) && go vet ./...
	cd $(TOOLS_DIR) && go vet ./...

lint: ## Run golangci-lint (v2) in every module
	cd $(LESSONS_DIR) && golangci-lint run ./...
	cd $(TOOLS_DIR) && golangci-lint run ./...

##@ Tests

test: ## Run every test, example and fuzz seed (no network, Docker or AWS needed)
	cd $(LESSONS_DIR) && go test ./...
	cd $(TOOLS_DIR) && go test ./...

test-short: ## Run the tests in -short mode (skips the slower ones, e.g. building binaries)
	cd $(LESSONS_DIR) && go test -short ./...
	cd $(TOOLS_DIR) && go test -short ./...

test-lesson: ## Run one lesson's tests verbosely (LESSON=10)
	@$(call require_lesson)
	cd $(LESSONS_DIR) && go test -v ./$(notdir $(LESSON_DIR))/...

race: ## Run every test with the race detector (needs cgo and a C compiler on Linux)
	cd $(LESSONS_DIR) && go test -race ./...
	cd $(TOOLS_DIR) && go test -race ./...

coverage: ## Run the tests with coverage; fails below COVERAGE_MIN% (SKIP_COVERAGE_CHECK=1 to only report)
	cd $(LESSONS_DIR) && go test -coverprofile=../coverage.out ./...
	cd $(LESSONS_DIR) && go tool cover -html=../coverage.out -o ../coverage.html
	@total="$$(cd $(LESSONS_DIR) && go tool cover -func=../coverage.out | awk '/^total:/ {sub("%", "", $$3); print $$3}')"; \
	echo "Total coverage: $$total% (minimum $(COVERAGE_MIN)%) - HTML report: coverage.html"; \
	if [ -z "$(SKIP_COVERAGE_CHECK)" ] && awk -v t="$$total" -v m="$(COVERAGE_MIN)" 'BEGIN {exit !(t < m)}'; then \
		echo "Coverage $$total% is below $(COVERAGE_MIN)%." >&2; exit 1; \
	fi

bench: ## Run the benchmarks (every lesson, or LESSON=10)
	cd $(LESSONS_DIR) && go test -run '^$$' -bench . -benchmem $(if $(LESSON),./$(notdir $(LESSON_DIR))/...,./...)

fuzz: ## Fuzz every Fuzz* target of a lesson for FUZZTIME each (LESSON=10)
	@$(call require_lesson)
	@cd $(LESSONS_DIR) && pkg=./$(notdir $(LESSON_DIR)); \
	targets="$$(go test -list '^Fuzz' $$pkg | grep '^Fuzz' || true)"; \
	if [ -z "$$targets" ]; then echo "No Fuzz* targets in $$pkg."; exit 0; fi; \
	for t in $$targets; do \
		echo "go test -run '^$$' -fuzz '^$$t$$' -fuzztime $(FUZZTIME) $$pkg"; \
		go test -run '^$$' -fuzz "^$$t$$" -fuzztime $(FUZZTIME) $$pkg || exit 1; \
	done

##@ Run and build

run: ## Run one lesson's program (LESSON=01 ARGS="Gopher")
	@$(call require_lesson)
	cd $(LESSONS_DIR) && go run ./$(notdir $(LESSON_DIR)) $(ARGS)

run-all: ## Run every lesson's program in order (skips servers and the AWS lesson - see scripts/run-all.sh)
	@bash scripts/run-all.sh

build: ## Build every lesson's program into bin/ (with VERSION injected)
	@mkdir -p $(BIN_DIR)
	@cd $(LESSONS_DIR) && for dir in $(notdir $(LESSON_DIRS)); do \
		name="$${dir#[0-9][0-9]_}"; \
		echo "go build -o bin/$$name ./$$dir"; \
		CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o "$(BIN_DIR)/$$name" "./$$dir" || exit 1; \
	done

cross: ## Cross-compile lesson 22 for every platform in PLATFORMS into bin/
	@mkdir -p $(BIN_DIR)
	@cd $(LESSONS_DIR) && for p in $(PLATFORMS); do \
		os="$${p%/*}"; arch="$${p#*/}"; ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		out="$(BIN_DIR)/build_distribute-$$os-$$arch$$ext"; \
		echo "GOOS=$$os GOARCH=$$arch go build -o bin/$$(basename $$out) ./22_build_distribute"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o "$$out" ./22_build_distribute || exit 1; \
	done

##@ Container image (lesson 22)

docker-build: ## Build lesson 22's container image (multi-stage, distroless)
	docker build -f $(LESSONS_DIR)/22_build_distribute/Dockerfile --build-arg VERSION=$(VERSION) \
		-t $(IMAGE):$(VERSION) $(LESSONS_DIR)

docker-run: ## Run the image built by docker-build
	docker run --rm $(IMAGE):$(VERSION)

##@ Security and docs

vulncheck: ## Scan the code and its dependencies for known vulnerabilities (govulncheck)
	cd $(LESSONS_DIR) && go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...
	cd $(TOOLS_DIR) && go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

docs-check: ## Check TOCs, anchors, relative links and lesson README sections
	cd $(TOOLS_DIR) && go run ./checkdocs -root ..

docs-toc: ## Regenerate the TOC of every Markdown file that has <!-- TOC --> markers
	cd $(TOOLS_DIR) && go run ./checkdocs -fix-toc $$(grep -rl --include="*.md" --exclude-dir=src --exclude-dir=.git --exclude-dir=node_modules -- "<!-- TOC -->" $(CURDIR))

diagrams: ## Render every Mermaid diagram to .diagrams/ to catch syntax errors (needs Node.js)
	@MERMAID_CLI_VERSION=$(MERMAID_CLI_VERSION) bash scripts/render-mermaid.sh

##@ CI and cleanup

ci: fmt-check vet lint test race coverage docs-check ## Everything a pull request must pass

clean: ## Remove binaries, coverage reports and rendered diagrams
	rm -rf $(BIN_DIR) coverage.out coverage.html .diagrams

define require_lesson
	if [ -z "$(LESSON)" ]; then echo "Pick a lesson: LESSON=01 (see docs/LEARNING-PATH.md)." >&2; exit 1; fi; \
	if [ -z "$(LESSON_DIR)" ]; then echo "No lesson directory matches $(LESSONS_DIR)/$(LESSON)_*." >&2; exit 1; fi
endef
