.PHONY: help tidy build run-identity run-application run-storage docker-build docker-up docker-down docker-deploy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

tidy: ## Tidy Go modules
	go mod tidy

build: ## Build all Go service binaries
	go build -o bin/identity ./cmd/identity
	go build -o bin/application ./cmd/application
	go build -o bin/storage ./cmd/storage

run-identity: ## Run identity service locally
	go run ./cmd/identity

run-application: ## Run application service locally
	go run ./cmd/application

run-storage: ## Run storage service locally
	go run ./cmd/storage

docker-build: ## Build Docker images
	./scripts/docker-build.sh

docker-up: ## Start the full Docker stack
	./scripts/docker-up.sh all

docker-down: ## Stop the Docker stack
	./scripts/docker-down.sh

docker-deploy: ## Build and deploy the full stack
	./scripts/docker-deploy.sh

docker-deploy-host: ## Deploy using host networking (workaround for broken docker-proxy)
	DOCKER_HOST_NETWORK=1 ./scripts/docker-deploy.sh
