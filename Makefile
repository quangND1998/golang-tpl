# Ensure GOPATH/bin is in PATH for buf and protoc-gen plugins
export PATH := $(shell go env GOPATH)/bin:$(PATH)

.PHONY: help
help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: deps
deps: ## Install dependencies
	go mod download
	go mod tidy
	# Buf CLI for protobuf management (replaces protoc)
	go install github.com/bufbuild/buf/cmd/buf@latest
	# Wire removed - using Uber FX for dependency injection
	# Protoc-gen plugins (used by buf generate)
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# Wire removed - using Uber FX for dependency injection

.PHONY: proto
proto: ## Generate protobuf files using buf
	buf generate

.PHONY: buf-lint
buf-lint: ## Lint protobuf files
	buf lint

.PHONY: buf-format
buf-format: ## Format protobuf files
	buf format -w

.PHONY: buf-breaking
buf-breaking: ## Check for breaking changes
	buf breaking --against '.git#branch=main'

.PHONY: buf-update
buf-update: ## Update buf dependencies
	cd proto && buf mod update

.PHONY: check-buf
check-buf: ## Check if buf is installed
	@which buf > /dev/null || (echo "❌ Buf is not installed. Run 'make deps' to install." && exit 1)
	@echo "✅ Buf is installed: $$(buf --version)"

.PHONY: tidy
tidy: ## Tidy go modules
	go mod tidy

.PHONY: build
build: ## Build the application
	go build -o bin/server cmd/server/main.go

.PHONY: run
run: ## Run the application
	go run cmd/server/main.go

.PHONY: run-dev
run-dev: ## Run with development config (API-Key + JWT)
	API_KEYS="test-api-key-123,dev-key-456" \
	JWT_SECRET_KEY="dev-secret-key-change-in-production" \
	go run cmd/server/main.go

.PHONY: run-prod
run-prod: ## Run with production config (requires env vars)
	@if [ -z "$$API_KEYS" ]; then echo "❌ API_KEYS not set"; exit 1; fi
	@if [ -z "$$JWT_SECRET_KEY" ]; then echo "❌ JWT_SECRET_KEY not set"; exit 1; fi
	./bin/server

.PHONY: test
test: ## Run tests
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

.PHONY: test-api
test-api: ## Run API routing tests (requires running server)
	@echo "🧪 Testing API routing..."
	@if [ ! -f ./scripts/test_api_routing.sh ]; then \
		echo "❌ Test script not found"; \
		exit 1; \
	fi
	@chmod +x ./scripts/test_api_routing.sh
	./scripts/test_api_routing.sh

.PHONY: test-integration
test-integration: docker-up ## Run integration tests with infrastructure
	@echo "⏳ Waiting for services to be ready..."
	@sleep 5
	$(MAKE) test
	@echo "✅ Integration tests completed"

.PHONY: test-coverage
test-coverage: test ## Run tests with coverage report
	go tool cover -html=coverage.txt -o coverage.html

.PHONY: lint
lint: ## Run linter
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format code
	go fmt ./...
	gofmt -s -w .

.PHONY: docker-up
docker-up: ## Start docker compose services
	docker compose up -d mysql mongodb

.PHONY: docker-stop
docker-stop: ## Stop docker compose services (keep containers)
	@echo "⏸️  Stopping Docker services..."
	@docker compose stop mysql mongodb
	@echo "✅ Docker services stopped"

.PHONY: docker-down
docker-down: ## Stop and remove docker compose services
	docker compose down

.PHONY: docker-restart
docker-restart: ## Restart docker compose services (start if stopped)
	@echo "🔄 Restarting Docker services..."
	@docker compose start mysql mongodb
	@echo "✅ Docker services restarted"

.PHONY: docker-logs
docker-logs: ## Show docker compose logs
	docker compose logs -f

.PHONY: docker-status
docker-status: ## Show docker containers status
	@docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" --filter "name=go125-"

.PHONY: migrate-up
migrate-up: ## Run database migrations up
	migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" up

.PHONY: migrate-down
migrate-down: ## Run database migrations down
	migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" down

.PHONY: migrate-force
migrate-force: ## Force migration to specific version (usage: make migrate-force version=1)
	@if [ -z "$(version)" ]; then echo "❌ Please specify version: make migrate-force version=1"; exit 1; fi
	migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" force $(version)
	@echo "✅ Migration forced to version $(version)"

.PHONY: migrate-reset
migrate-reset: ## Reset database migrations (down then up)
	@echo "🔄 Resetting database migrations..."
	@-migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" down -all 2>/dev/null || true
	@migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" up
	@echo "✅ Migrations reset complete"

.PHONY: migrate-status
migrate-status: ## Show current migration version
	@migrate -path db/migrations -database "mysql://root:secret@tcp(localhost:3306)/go125_db?multiStatements=true" version 2>&1 || echo "No migrations applied yet"

.PHONY: migrate-create
migrate-create: ## Create new migration file (usage: make migrate-create name=create_users_table)
	migrate create -ext sql -dir db/migrations -seq $(name)

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf dist/
	rm -f coverage.txt coverage.html

.PHONY: dev-setup
dev-setup: ## Setup development environment
	@echo "🔧 Setting up development environment..."
	$(MAKE) deps
	$(MAKE) proto
	# Wire removed - using Uber FX
	$(MAKE) docker-up
	@echo "⏳ Waiting for services..."
	@sleep 5
	@echo "🗄️  Setting up database..."
	@$(MAKE) migrate-up || (echo "⚠️  Migration error detected, attempting to fix..." && $(MAKE) migrate-force version=1 && $(MAKE) migrate-up)
	@echo "✅ Development environment ready!"
	@echo ""
	@echo "Next steps:"
	@echo "  make run-dev    - Start server with dev config"
	@echo "  make test       - Run tests"
	@echo "  make test-api   - Test API endpoints"

.PHONY: server-info
server-info: ## Show server information
	@echo "📡 Server Information"
	@echo "===================="
	@echo ""
	@echo "🌐 Public Port (8080) - Web/App clients"
	@echo "  HTTP APIs:      http://localhost:8080/api/*"
	@echo "  gRPC:          localhost:8080"
	@echo "  Health:        http://localhost:8080/health"
	@echo "  Token:         http://localhost:8080/auth/token"
	@echo "  Auth:          Authorization: Bearer <token>"
	@echo ""
	@echo "🔒 Private Port (8081) - Partner clients"
	@echo "  HTTP APIs:      http://localhost:8081/api/private/*"
	@echo "  Internal APIs:  http://localhost:8081/api/internal/*"
	@echo "  gRPC:          localhost:8081"
	@echo "  Health:        http://localhost:8081/health"
	@echo "  Auth:          X-API-Key header"
	@echo ""
	@echo "⚙️  Internal Port (9090) - Direct gRPC"
	@echo "  gRPC:          localhost:9090"
	@echo "  Health:        http://localhost:9091/health"
	@echo "  Auth:          Smart interceptors based on metadata"
	@echo ""
	@echo "📊 Health Check - Built-in gRPC Health"
	@echo "  Health:        Built-in gRPC health check (port 9090)"
	@echo ""
	@echo "📖 Documentation"
	@echo "  README.md              - Overview"
	@echo "  CLIENT_HTTP_GUIDE.md   - API testing guide"
	@echo "  client.http            - Test collection"

.PHONY: test-ports
test-ports: ## Check if ports are available
	@echo "🔍 Checking port availability..."
	@if lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "❌ Port 8080 is already in use"; \
		lsof -Pi :8080 -sTCP:LISTEN; \
		exit 1; \
	else \
		echo "✅ Port 8080 is available"; \
	fi
	@if lsof -Pi :8081 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "❌ Port 8081 is already in use"; \
		lsof -Pi :8081 -sTCP:LISTEN; \
		exit 1; \
	else \
		echo "✅ Port 8081 is available"; \
	fi
	@if lsof -Pi :9090 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "❌ Port 9090 is already in use"; \
		lsof -Pi :9090 -sTCP:LISTEN; \
		exit 1; \
	else \
		echo "✅ Port 9090 is available"; \
	fi
	@if lsof -Pi :9091 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "❌ Port 9091 is already in use"; \
		lsof -Pi :9091 -sTCP:LISTEN; \
		exit 1; \
	else \
		echo "✅ Port 9091 is available"; \
	fi
	@echo "✅ All required ports are available"

.PHONY: kill-ports
kill-ports: ## Kill processes on all server ports
	@echo "🔪 Killing processes on all server ports..."
	@-lsof -ti:8080 | xargs kill -9 2>/dev/null || true
	@-lsof -ti:8081 | xargs kill -9 2>/dev/null || true
	@-lsof -ti:9090 | xargs kill -9 2>/dev/null || true
	@-lsof -ti:9091 | xargs kill -9 2>/dev/null || true
	@echo "✅ All ports cleared"

.PHONY: install-tools
install-tools: ## Install additional development tools
	@echo "🔧 Installing development tools..."
	# REST Client for VS Code (manual install)
	@echo "  Install REST Client extension in VS Code"
	# grpcurl for gRPC testing
	@if ! command -v grpcurl >/dev/null 2>&1; then \
		echo "  Installing grpcurl..."; \
		go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest; \
	else \
		echo "  ✅ grpcurl already installed"; \
	fi
	# jq for JSON processing
	@if ! command -v jq >/dev/null 2>&1; then \
		echo "  ⚠️  jq not found - install manually for better JSON handling"; \
		echo "     MacOS: brew install jq"; \
		echo "     Linux: apt install jq"; \
	else \
		echo "  ✅ jq already installed"; \
	fi
	@echo "✅ Tools installation complete"

.PHONY: curl-examples
curl-examples: ## Show curl examples
	@echo "📝 Curl Examples"
	@echo "================"
	@echo ""
	@echo "🌐 Public API (Port 8080 - JWT)"
	@echo ""
	@echo "1. Generate JWT Token:"
	@echo "   curl -X POST http://localhost:8080/auth/token \\"
	@echo "     -H 'Content-Type: application/json' \\"
	@echo "     -d '{\"user_id\":\"user123\"}'"
	@echo ""
	@echo "2. List Products with JWT:"
	@echo "   TOKEN=\"your-token-here\""
	@echo "   curl -H \"Authorization: Bearer \$$TOKEN\" \\"
	@echo "     http://localhost:8080/api/v1/products"
	@echo ""
	@echo "🔒 Private API (Port 8081 - API-Key)"
	@echo ""
	@echo "3. List Products with API-Key:"
	@echo "   curl -H 'X-API-Key: test-api-key-123' \\"
	@echo "     http://localhost:8081/api/private/v1/products"
	@echo ""
	@echo "4. Create Product with API-Key:"
	@echo "   curl -X POST http://localhost:8081/api/private/v1/products \\"
	@echo "     -H 'Content-Type: application/json' \\"
	@echo "     -H 'X-API-Key: test-api-key-123' \\"
	@echo "     -d '{\"name\":\"Coffee\",\"price\":15.99,\"currency\":\"USD\",\"category\":\"coffee\",\"stock\":100}'"
	@echo ""
	@echo "📖 See client.http for more examples"

.PHONY: grpc-examples
grpc-examples: ## Show grpcurl examples
	@echo "📝 gRPC Examples"
	@echo "================"
	@echo ""
	@echo "🌐 Public gRPC (Port 8080)"
	@echo ""
	@echo "1. List services:"
	@echo "   grpcurl -plaintext localhost:8080 list"
	@echo ""
	@echo "2. List products:"
	@echo "   grpcurl -plaintext localhost:8080 product.v1.ProductService/ListProducts"
	@echo ""
	@echo "3. Create product:"
	@echo "   grpcurl -plaintext -d '{\"name\":\"Coffee\",\"price\":25.99,\"currency\":\"USD\",\"category\":\"coffee\",\"stock\":100}' \\"
	@echo "     localhost:8080 product.v1.ProductService/CreateProduct"
	@echo ""
	@echo "🔒 Private gRPC (Port 8081)"
	@echo ""
	@echo "4. List services:"
	@echo "   grpcurl -plaintext localhost:8081 list"
	@echo ""
	@echo "5. List products:"
	@echo "   grpcurl -plaintext localhost:8081 product.v1.ProductService/ListProducts"
	@echo ""
	@echo "⚙️  Internal gRPC (Port 9090) - Direct access"
	@echo ""
	@echo "6. List services:"
	@echo "   grpcurl -plaintext localhost:9090 list"
	@echo ""
	@echo "7. List products:"
	@echo "   grpcurl -plaintext localhost:9090 product.v1.ProductService/ListProducts"
	@echo ""
	@echo "📖 See client.http for more examples"

.PHONY: quick-start
quick-start: ## Quick start guide
	@echo "🚀 Quick Start Guide"
	@echo "===================="
	@echo ""
	@echo "1️⃣  Setup (first time only):"
	@echo "   make dev-setup"
	@echo ""
	@echo "2️⃣  Start server:"
	@echo "   make run-dev"
	@echo ""
	@echo "3️⃣  Test (in another terminal):"
	@echo "   make curl-examples    - Show curl examples"
	@echo "   make grpc-examples    - Show grpcurl examples"
	@echo "   make test-api         - Run automated tests"
	@echo ""
	@echo "4️⃣  VS Code testing:"
	@echo "   - Open client.http"
	@echo "   - Install REST Client extension"
	@echo "   - Click 'Send Request' on any request"
	@echo ""
	@echo "5️⃣  Server info:"
	@echo "   make server-info"
	@echo ""
	@echo "📖 Full documentation: README.md"

.PHONY: all
all: deps fmt lint test build ## Run all checks and build
