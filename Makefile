.PHONY: test cover lint check fmt tidy integration clean help

test: ## Run unit tests with race detector
	go test -race ./...

cover: ## Run tests and open an HTML coverage report
	go test -coverprofile=coverage.out -coverpkg=./... ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "wrote coverage.html"

lint: ## Run golangci-lint and the ast-grep rules (both must be installed)
	golangci-lint run
	(cd examples && golangci-lint run)
	(cd integration && golangci-lint run --build-tags=integration)
	ast-grep test --skip-snapshot-tests
	ast-grep scan

check: lint test ## Run every CI check that does not need the network
	go mod tidy -diff
	(cd examples && go mod tidy -diff)
	(cd integration && go mod tidy -diff)
	test -z "$$(gofmt -s -l .)"
	go vet ./...
	(cd examples && go vet ./...)
	go fix -diff ./...
	(cd examples && go fix -diff ./...)

fmt: ## Format code
	gofmt -s -w .
	go run golang.org/x/tools/cmd/goimports@latest -w .

integration: ## Run integration tests against real databases (needs Docker)
	go test -race -tags=integration -timeout=15m ./integration/...

tidy: ## Tidy modules
	go mod tidy

clean: ## Remove build artifacts
	rm -rf bin coverage.out coverage.html

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'
