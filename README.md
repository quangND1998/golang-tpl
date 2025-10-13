# 🚀 Go125-TPL - Clean Architecture Template

Template dự án Go sử dụng **Clean Architecture**, **Domain-Driven Design (DDD)**, **CQRS Patterns**, và **Event-Driven Architecture** với **Three-Port Smart Interceptors Architecture**.

## 🎯 Kiến trúc

```
Port 8080 (Public HTTP Gateway):  Web/App clients + JWT Authentication
Port 8081 (Private HTTP Gateway): Partner clients + API-Key Authentication  
Port 9090 (Internal gRPC Server):  Direct gRPC + Smart Interceptors
```

**Tính năng chính:**
- ✅ **Three-Port Architecture** - Tách biệt rõ ràng theo client type
- ✅ **Smart Interceptors** - Tự động routing dựa trên metadata["x-source"]
- ✅ **Dual Authentication** - JWT cho public, API-Key cho private
- ✅ **Clean Architecture** - Separation of concerns
- ✅ **Domain-Driven Design** - Business logic trong domain layer

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.25.1+** - [Download](https://go.dev/dl/)
- **Docker & Docker Compose** - [Install](https://docs.docker.com/get-docker/)
- **Buf CLI** - [Install](https://docs.buf.build/installation)
- **Make** - Build automation
- **grpcurl** (optional) - [Install](https://github.com/fullstorydev/grpcurl) - For gRPC testing

### Installation

```bash
# 1. Clone repository
git clone git@gitlab.saobang.vn:nextpay1/nextlend/go/go125-tpl.git
cd go125-tpl

# 2. Install dependencies
make deps

# 3. Generate code
make proto      # Generate Protobuf code
make build      # Build the application

# 4. Start infrastructure (MySQL, MongoDB)
make docker-up

# 5. Run migrations
make migrate-up

# 6. Start server
make run
```

### Server Endpoints

**Public Port (8080)** - Web/App clients:
- HTTP APIs: `http://localhost:8080/api/*`
- gRPC: `localhost:8080`
- Health Check: `http://localhost:8080/health`
- Token Generation: `http://localhost:8080/auth/token`
- **Auth**: JWT via `Authorization: Bearer <token>` header

**Private Port (8081)** - Partner clients:
- HTTP APIs: `http://localhost:8081/api/private/*`
- Internal APIs: `http://localhost:8081/api/internal/*`
- gRPC: `localhost:8081`
- Health Check: `http://localhost:8081/health`
- **Auth**: API-Key via `X-API-Key` header

**Internal Port (9090)** - Direct gRPC:
- gRPC: `localhost:9090`
- Health Check: `http://localhost:9091/health` (port 9091)
- **Auth**: Smart interceptors based on metadata["x-source"]

**Health Check** - Built-in gRPC Health:
- Health Check: Built-in gRPC health check (port 9090)

---

## 📖 Quick Examples

### Test HTTP APIs

```bash
# 1. Generate JWT Token (Public)
curl -X POST http://localhost:8080/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user123"}'

# 2. Test Public API với JWT
TOKEN="your-token-here"
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/products

# 3. Test Private API với API-Key
curl -H "X-API-Key: test-api-key-123" \
  http://localhost:8081/api/private/v1/products
```

### Test gRPC APIs

```bash
# Public gRPC (port 8080)
grpcurl -plaintext localhost:8080 list
grpcurl -plaintext localhost:8080 product.v1.ProductService/ListProducts

# Private gRPC (port 8081)
grpcurl -plaintext localhost:8081 list
grpcurl -plaintext localhost:8081 product.v1.ProductService/ListProducts

# Internal gRPC (port 9090) - Direct access
grpcurl -plaintext localhost:9090 list
grpcurl -plaintext localhost:9090 product.v1.ProductService/ListProducts
```

### Using client.http (VS Code)

```bash
# 1. Open client.http in VS Code
# 2. Install REST Client extension
# 3. Click "Send Request" on any request
# 4. See results immediately!
```

---

## 🔧 Configuration

### Environment Variables

```bash
# Server Ports
PRIVATE_PORT=8080           # Private HTTP+gRPC port
PUBLIC_PORT=8081            # Public HTTP+gRPC port

# Authentication
API_KEYS=key1,key2,key3     # Comma-separated API keys
JWT_SECRET_KEY=your-secret  # JWT signing secret
JWT_EXPIRATION_TIME=24h     # Token expiration

# Server Settings
HTTP_ENABLED=true
GRPC_ENABLED=true
```

### Run with Custom Config

```bash
# With environment variables
API_KEYS="test-key-123" JWT_SECRET_KEY="my-secret" make run

# With config file
make run CONFIG_PATH=./config/production.yaml
```

---

## 🧪 Testing

### Automated Tests

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Run test script (HTTP + Auth)
./scripts/test_api_routing.sh
```

### Manual Testing

Xem `client.http` để test với VS Code REST Client hoặc copy curl/grpcurl commands.

---

## 📚 Documentation

- **[CLIENT_HTTP_GUIDE.md](CLIENT_HTTP_GUIDE.md)** - Hướng dẫn sử dụng client.http
- **[ARCHITECTURE_ANALYSIS.md](docs/ARCHITECTURE_ANALYSIS.md)** - Chi tiết kiến trúc
- **[client.http](client.http)** - API test collection

---

## 🏗️ Project Structure

```
go125-tpl/
├── cmd/
│   └── server/              # Application entry point
├── internal/
│   ├── app/                 # Application initialization (Uber FX)
│   ├── application/         # Application layer (Use cases, DTOs)
│   ├── domain/              # Domain layer (Business logic, Entities)
│   ├── infrastructure/      # Infrastructure (DB, gRPC, HTTP, Config)
│   │   ├── server/          # Cmux, HTTP/gRPC servers, Auth middlewares
│   │   ├── config/          # Configuration
│   │   └── persistence/     # Database implementations
│   └── interfaces/          # Interface adapters (gRPC handlers)
├── pkg/
│   ├── logger/              # Structured logging
│   └── pb/                  # Generated protobuf code
├── proto/                   # Protobuf definitions
├── config/                  # Configuration files
├── scripts/                 # Utility scripts
├── client.http              # API testing (REST Client)
└── Makefile                 # Build automation
```

---

## 🔐 Security

### API-Key Authentication (Private Port)

```bash
# Configure API keys
export API_KEYS="partner-key-1,partner-key-2,internal-key-3"

# Use in request
curl -H "X-API-Key: partner-key-1" \
  http://localhost:8080/api/private/v1/products
```

### JWT Authentication (Public Port)

```bash
# 1. Generate token
curl -X POST http://localhost:8081/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user123"}'

# 2. Use token
curl -H "Authorization: Bearer <token>" \
  http://localhost:8081/api/v1/products
```

---

## 📦 Available Make Commands

### Development
```bash
make help              # Show all available commands
make deps              # Install dependencies
make dev-setup         # Complete development setup
make run               # Run application
make run-dev           # Run with dev config (API-Key + JWT preset)
make run-prod          # Run with production config
```

### Code Generation
```bash
make proto             # Generate protobuf code
make build             # Build application
make build             # Build application
```

### Testing
```bash
make test              # Run tests
make test-coverage     # Run tests with coverage
make test-api          # Test API endpoints (requires running server)
make test-integration  # Run integration tests with infrastructure
```

### Database
```bash
make migrate-up        # Run migrations
make migrate-down      # Rollback migrations
make migrate-reset     # Reset all migrations
make migrate-force     # Force migration version (usage: make migrate-force version=1)
make migrate-status    # Show current migration version
make migrate-create    # Create new migration file
```

### Docker
```bash
make docker-up         # Start infrastructure
make docker-down       # Stop infrastructure
make docker-restart    # Restart infrastructure
make docker-status     # Show container status
```

### Utilities
```bash
make server-info       # Show server endpoints
make curl-examples     # Show curl examples
make grpc-examples     # Show grpcurl examples
make quick-start       # Quick start guide
make test-ports        # Check port availability
make kill-ports        # Kill processes on ports 8080/8081
make install-tools     # Install dev tools (grpcurl, etc.)
make clean             # Clean build artifacts
```

---

## 🚢 Deployment

### Docker

```bash
# Build image
docker build -t go125-tpl:latest .

# Run container
docker run -p 8080:8080 -p 8081:8081 -p 9090:9090 -p 9091:9091 \
  -e API_KEYS="key1,key2" \
  -e JWT_SECRET_KEY="secret" \
  go125-tpl:latest
```

### Production Considerations

- Set strong API keys và JWT secrets
- Use HTTPS/TLS in production
- Configure authentication và authorization
- Setup logging và health checks
- Use secrets manager (AWS Secrets Manager, Vault, etc.)
- Restrict direct gRPC access via firewall

---

## 🔧 Troubleshooting

### Port Already in Use

```bash
# Check what's using the ports
make test-ports

# Kill processes on ports 8080, 8081 and 9090
make kill-ports

# Then restart server
make run-dev
```

### Migration Errors

```bash
# Error: "no migration found for version X"
# Fix: Force migration to correct version
make migrate-force version=1
make migrate-up

# Or reset all migrations
make migrate-reset

# Check current migration status
make migrate-status
```

### Docker Services Not Running

```bash
# Check docker status
make docker-status

# Restart services
make docker-restart

# Or restart from scratch
make docker-down
make docker-up
```

### Database Connection Failed

```bash
# Ensure docker services are running
make docker-status

# Wait a few seconds for services to be ready
sleep 5

# Check MySQL is accessible
docker exec -it go125-mysql mysql -uroot -psecret -e "SHOW DATABASES;"
```

### Cannot Generate Protobuf

```bash
# Ensure buf is installed
make check-buf

# Reinstall dependencies
make deps

# Try generating again
make proto
```

### Build Issues

```bash
# Clean and rebuild
go mod tidy
go build ./cmd/server

# Or use make
make build
```

### gRPC Gateway Not Working

```bash
# Check if all ports are serving correctly
curl http://localhost:8080/health  # Public HTTP Gateway
curl http://localhost:8081/health  # Private HTTP Gateway
curl http://localhost:9091/health  # Internal gRPC Health Server

# Verify three-port architecture is working correctly
grpcurl -plaintext localhost:8080 list  # Public gRPC
grpcurl -plaintext localhost:8081 list  # Private gRPC
grpcurl -plaintext localhost:9090 list  # Internal gRPC
```

### Authentication Errors

**API-Key Authentication (Private Port):**
```bash
# Ensure API-Key header is correct
curl -H "X-API-Key: test-api-key-123" http://localhost:8081/api/private/v1/products

# Check configured API keys
grep API_KEYS config/config.yaml
```

**JWT Authentication (Public Port):**
```bash
# Generate new token
TOKEN=$(curl -s -X POST http://localhost:8080/auth/token \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"user123"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

# Use the token
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/products
```

### Module/Import Errors

```bash
# Clean and tidy modules
make tidy

# If still having issues, clean go cache
go clean -modcache
go mod download
make deps
```

### General Debug Steps

1. **Check logs**: Server logs will show detailed error messages
2. **Verify config**: Check `config/config.yaml` for correct settings
3. **Environment variables**: Ensure required env vars are set
4. **Port conflicts**: Use `make test-ports` to check availability
5. **Docker status**: Use `make docker-status` to verify infrastructure
6. **Migration state**: Use `make migrate-status` to check database

---

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

---

## 📝 License

This project is licensed under the MIT License.

---

## 🙏 Acknowledgments

- Clean Architecture by Robert C. Martin
- Domain-Driven Design by Eric Evans
- gRPC-Gateway
- Cmux for protocol multiplexing

---

**Happy Coding! 🚀**
