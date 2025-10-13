#================================
#== GOLANG ENVIRONMENT
#================================
PROJECT_NAME := golang-pos
VERSION ?= $(shell git describe --tags --always --dirty)

# Go parameters
GO := go
GOBUILD := $(GO) build
GOTEST := $(GO) test
GOMOD := $(GO) mod
GORUN := $(GO) run

# Directories
BUILD_DIR := ./build
MIGRATIONS_DIR := ./db/migrations

# Main application entry point
MAIN_APP := main.go

# Linting and formatting
GOLANGCI_LINT := golangci-lint

# Docker parameters
DOCKER_COMPOSE := docker-compose
DOCKERFILE := Dockerfile

# Targets
.PHONY: all build test lint run docker-build docker-push deps \
		migrate-up migrate-down migrate-create swagger dev-up dev-down help seeder

# Default target
all: deps lint test build

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@$(GOMOD) tidy
	@$(GOMOD) download

# Run linter
lint:
	@echo "Running linter..."
	@$(GOLANGCI_LINT) run ./...

# Run tests
test:
	@echo "Running tests..."
	@$(GOTEST) -v ./...

# Build the application
build:
	@echo "Building application..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) -o $(BUILD_DIR)/$(PROJECT_NAME) \
		-ldflags "-X main.Version=$(VERSION) \
				  -X main.BuildTime=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ") \
				  -X main.GitCommit=$(shell git rev-parse HEAD)" \
		$(MAIN_APP)

# Run the application locally
run:
	@echo "Running application..."
	@$(GORUN) $(MAIN_APP)

# Seeder
seeder:
	@echo "Running database seeder..."
	@$(GORUN) cmd/seeder/seeder.go -seed $(name)

# Migrate
migrate:
	@echo "Running database migration..."
	@$(GORUN) cmd/migrate/migrate.go -migrate $(name)

# Docker targets
docker-build:
	@echo "Building Docker image..."
	@docker build \
		--build-arg GO_VERSION=$(GO_VERSION) \
		-t $(PROJECT_NAME):$(VERSION) \
		-f $(DOCKERFILE) .

docker-push: docker-build
	@echo "Pushing Docker image..."
	@docker push $(DOCKER_REGISTRY)/$(PROJECT_NAME):$(VERSION)

# Development environment
dev-up: dev-down
	@echo "Starting development environment..."
	@$(DOCKER_COMPOSE) up -d --build

dev-down:
	@echo "Stopping development environment..."
	@$(DOCKER_COMPOSE) down

# Swagger documentation
swagger-init:
	@echo "Generating Swagger documentation..."
	@@swag init -g $(MAIN_APP)

# Help target
help:
	@echo "#=============================================="
	@echo "#== Golang POS - Makefile Command Reference ==#"
	@echo "#=============================================="
	@echo "Project Management:"
	@echo "  all             install deps, lint, test, and build the project"
	@echo "  deps            Install and download project dependencies"
	@echo
	@echo "Development Workflow:"
	@echo "  lint            Run code quality checks"
	@echo "  test            Execute all unit and integration tests"
	@echo "  build           Compile the application binary"
	@echo "  run             Start the application locally"
	@echo
	@echo "Database Management:"
	@echo "  migrate         Run database migration (e.g., make migrate name=up)"
	@echo "                  Available options: up, drop"
	@echo "                  merchants, outlets, products, transactions, rents, all"
	@echo "  seeder          Run database seeder (e.g., make seeder name=all)"
	@echo "                  Available options: roles, users, customers, suppliers,"
	@echo "                  merchants, outlets, products, transactions, rents, all"
	@echo
	@echo "Docker & Deployment:"
	@echo "  docker-build    Build Docker image"
	@echo "  docker-push     Push Docker image to registry"
	@echo "  dev-up          Start development environment"
	@echo "  dev-down        Stop development environment"
	@echo
	@echo "Documentation:"
	@echo "  swagger-init    Generate Swagger API documentation"