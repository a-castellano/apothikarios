# Makefile of Apothikarios. Every target runs inside the development container:
#   podman compose -f development/docker-compose.yml exec golang make <target>
# Written by an AI agent (Claude).

PROJECT_NAME := apothikarios

# The version of the executable and of the package, from the Git tags, as a
# Debian version (packaging/version.sh): 0.1.0 on the tag v0.1.0,
# 0.1.0+git3.abc1234 after it, 0.0.0~git<date>.<hash> without tags. It is
# injected with -ldflags into main.version. Without Git it is empty, and the
# executable reports itself as dev.
VERSION ?= $(shell packaging/version.sh 2>/dev/null)
BUILD_DIR ?= build
LDFLAGS = -X main.version=$(VERSION)

# The architectures that make package builds a package for.
ARCHS ?= amd64 arm64
NFPM_CONFIG := $(CURDIR)/packaging/nfpm/nfpm.yaml

.PHONY: build package lint test tests tests_unit test_integration \
	test_domain test_domain_unit test_app test_app_unit test_cli test_cli_unit test_packaging test_packaging_unit test_docs \
	test_config test_config_unit test_state test_state_unit test_aptly test_aptly_unit \
	test_debfile test_debfile_unit test_webhook test_webhook_unit test_systemd test_systemd_unit \
	race coverage coverhtml help

build: ## Build the executable with the version given by the Git tags
	@CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(PROJECT_NAME) ./cmd/apothikarios

# package first writes the shell completion scripts, which are the same for
# every architecture (decision 0014). For each architecture it stages the
# executable built for it, the embedded schema, the changelog and those
# scripts in $(BUILD_DIR)/package/<arch>/ and runs nfpm there
# (packaging/nfpm/nfpm.yaml says why), which writes
# $(BUILD_DIR)/package/apothikarios_<version>_<arch>.deb.
package: ## Build the .deb package of every architecture of ARCHS with nfpm
	@test -n "$(VERSION)" || { echo "the version cannot be computed: Git is needed" >&2; exit 1; }
	@rm -rf "$(BUILD_DIR)/package/completion"
	@go run ./packaging/completion "$(BUILD_DIR)/package/completion"
	@set -e; for arch in $(ARCHS); do \
		stage="$(BUILD_DIR)/package/$$arch"; \
		rm -rf "$$stage"; \
		mkdir -p "$$stage"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -ldflags "$(LDFLAGS)" -o "$$stage/$(PROJECT_NAME)" ./cmd/apothikarios; \
		cp internal/infra/config/config.schema.json packaging/nfpm/changelog.yaml "$$stage/"; \
		cp -r "$(BUILD_DIR)/package/completion" "$$stage/"; \
		(cd "$$stage" && ARCH=$$arch VERSION="$(VERSION)" nfpm package --config "$(NFPM_CONFIG)" --packager deb --target ..); \
	done

lint: ## Lint the code and the tests (go vet)
	@go vet --tags=integration_tests ./...

# Canonical targets, used by the CI. Build tags:
#   unit_tests        -> only *_test.go files (excludes *_integration_test.go)
#   integration_tests -> every test file (integration + unit), the superset
test: ## Run unit tests only
	@go test --tags=unit_tests -short ./...

# The integration tests of every package share the same aptly, and some of
# them change what is global to it, such as its keyring: -p 1 runs the
# packages one after another, never at the same time.
test_integration: ## Run all tests: integration + unit
	@go test --tags=integration_tests -short -p 1 ./...

# Friendly aliases
tests: test_integration ## Run all tests (integration + unit)

tests_unit: test ## Run unit tests only

# Per-package tests. Each <package>_tests tag runs the integration and unit
# tests of that package, each <package>_unit_tests tag only its unit tests.
test_domain: ## Run domain tests
	@go test --tags=domain_tests -short ./...
test_domain_unit: ## Run domain unit tests only
	@go test --tags=domain_unit_tests -short ./...

test_app: ## Run app (use case) tests
	@go test --tags=app_tests -short ./...
test_app_unit: ## Run app unit tests only
	@go test --tags=app_unit_tests -short ./...

test_cli: ## Run cli tests
	@go test --tags=cli_tests -short ./...
test_cli_unit: ## Run cli unit tests only
	@go test --tags=cli_unit_tests -short ./...

test_packaging: ## Run the tests of the version and the package
	@go test --tags=packaging_tests -short ./...
test_packaging_unit: ## Run the tests of the version and the package (all of them are unit tests)
	@go test --tags=packaging_unit_tests -short ./...

test_docs: ## Check the links between the documents of the repository
	@go test --tags=docs_tests -short ./cmd/apothikarios/

test_config: ## Run config tests
	@go test --tags=config_tests -short ./...
test_config_unit: ## Run config unit tests only
	@go test --tags=config_unit_tests -short ./...

test_state: ## Run state file and lock tests
	@go test --tags=state_tests -short ./...
test_state_unit: ## Run state file and lock unit tests only
	@go test --tags=state_unit_tests -short ./...

test_aptly: ## Run aptly API client tests
	@go test --tags=aptly_tests -short ./...
test_aptly_unit: ## Run aptly API client unit tests only
	@go test --tags=aptly_unit_tests -short ./...

test_debfile: ## Run .deb file tests
	@go test --tags=debfile_tests -short ./...
test_debfile_unit: ## Run .deb file unit tests only
	@go test --tags=debfile_unit_tests -short ./...

test_webhook: ## Run webhook tests
	@go test --tags=webhook_tests -short ./...
test_webhook_unit: ## Run webhook unit tests only
	@go test --tags=webhook_unit_tests -short ./...

test_systemd: ## Run systemd unit tests
	@go test --tags=systemd_tests -short ./...
test_systemd_unit: ## Run systemd unit tests only (no integration)
	@go test --tags=systemd_unit_tests -short ./...

race: ## Run the data race detector on every test
	@go test --tags=integration_tests -race -short ./...

coverage: ## Generate the global code coverage report
	@./development/coverage.sh

coverhtml: ## Generate the global code coverage report in HTML
	@go tool cover -html=cover/coverage.report -o coverage.html

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
