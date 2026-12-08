.DEFAULT_GOAL := help

.PHONY: help setup run demo test check

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-8s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

setup: ## Install the git hooks (once per clone)
	git config core.hooksPath .githooks

# The service is built and then started in place of the shell, so that the
# signal that stops it reaches the service itself and it can finish the
# requests under way. Behind "go run" it would never hear of a SIGTERM.
run: ## Serve on http://127.0.0.1:4700 (ARGS="-addr 127.0.0.1:9000" for another port)
	go build -o bin/skillpath ./cmd/skillpath && exec bin/skillpath $(ARGS)

demo: ## Serve with the demo controls: failing model calls, a clock to move
	go build -o bin/skillpath ./cmd/skillpath && exec bin/skillpath -demo $(ARGS)

test: ## Run the tests with the race detector
	go test -race ./...

check: ## Run everything CI runs: format, vet, lint, tests, repository rules
	scripts/check
