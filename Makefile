.DEFAULT_GOAL := help

.PHONY: help setup test check

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-8s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

setup: ## Install the git hooks (once per clone)
	git config core.hooksPath .githooks

test: ## Run the tests with the race detector
	go test -race ./...

check: ## Run everything CI runs: format, vet, lint, tests, repository rules
	scripts/check
