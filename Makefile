.DEFAULT_GOAL := help
.PHONY: help check fmt vet test test-race test-live openapi clean

help: ## List the available commands
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "  make %-10s  %s\n", $$1, $$2}' $(MAKEFILE_LIST)

check: vet test ## Run vet and test

fmt: ## Format the code
	gofmt -w .

vet: ## Check the formatting and look for common mistakes
	@files=$$(gofmt -l .); test -z "$$files" || { echo "Not formatted. Run make fmt:"; echo "$$files"; exit 1; }
	go vet ./...

test: ## Run the tests (no server needed)
	go test -count=1 ./...

test-race: ## Run the tests with the race detector
	go test -count=1 -race ./...

test-live: ## Check the SDK against real servers (read-only)
	go test -count=1 -v -run '^TestLive$$' ./pve ./pbs

openapi: ## Generate the API documentation in openapi/
	go run ./internal/openapi

clean: ## Delete the generated files
	rm -rf openapi
