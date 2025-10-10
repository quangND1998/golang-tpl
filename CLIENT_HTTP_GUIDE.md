# Client.http Usage Guide

## 📝 Tổng quan

File `client.http` cung cấp các ví dụ để test cả **HTTP** và **gRPC** APIs trên three-port architecture với smart interceptors.

## 🏗️ Architecture

```
Port 8080 (Public HTTP Gateway):  Web/App clients + JWT Auth
Port 8081 (Private HTTP Gateway): Partner clients + API-Key Auth  
Port 9090 (Internal gRPC Server):  Direct gRPC + Smart Interceptors
```

## 🚀 Quick Start

### 1. Start Server

```bash
# Terminal 1: Start server
API_KEYS="test-api-key-123" JWT_SECRET_KEY="my-secret" ./bin/server
```

### 2. Test với VS Code REST Client

1. Mở file `client.http` trong VS Code
2. Install extension: **REST Client** by Huachao Mao
3. Click vào "Send Request" phía trên mỗi request

### 3. Test với Curl (Copy từ file)

```bash
# Generate JWT Token
curl -X POST http://localhost:8080/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user123"}'

# Test Public API với JWT
TOKEN="your-token-here"
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/products

# Test Private API với API-Key
curl -H "X-API-Key: test-api-key-123" \
  http://localhost:8081/api/private/v1/products
```

### 4. Test với gRPC (grpcurl)

```bash
# Install grpcurl (nếu chưa có)
# MacOS: brew install grpcurl
# Linux: apt install grpcurl hoặc download binary

# Test Public gRPC (port 8080)
grpcurl -plaintext localhost:8080 list
grpcurl -plaintext localhost:8080 product.v1.ProductService/ListProducts

# Test Private gRPC (port 8081)
grpcurl -plaintext localhost:8081 list
grpcurl -plaintext localhost:8081 product.v1.ProductService/ListProducts

# Test Internal gRPC (port 9090) - Direct access
grpcurl -plaintext localhost:9090 list
grpcurl -plaintext localhost:9090 product.v1.ProductService/ListProducts

# Test Built-in gRPC Health Check
# Health check is built into the gRPC server (port 9090)

# Test Internal Health Server (port 9091)
curl http://localhost:9091/health
curl http://localhost:9091/ready
curl http://localhost:9091/live
```

## 📋 Available Requests trong client.http

### Health Checks
- ✅ Public Health Check (port 8080)
- ✅ Private Health Check (port 8081)
- ✅ Internal gRPC Health Check (port 9091)
- ✅ Built-in gRPC Health Check (port 9090)

### Public APIs (Port 8080 - JWT)
1. Generate JWT Token
2. Create Product
3. List Products
4. Get Product by ID
5. Update Product
6. Delete Product
7. Advanced queries (filters, search, pagination)

### Private APIs (Port 8081 - API-Key)
8. Create Product
9. List Products
10. Get Product by ID
11. Update Product
12. Delete Product

### Internal APIs (Port 8081 - API-Key)
13. Internal Create Product

### Advanced Queries
14. List with Filters
15. Search Products
16. Price Range Filter
17. Pagination

### gRPC Examples
- Public gRPC (port 8080)
- Private gRPC (port 8081)
- Internal gRPC (port 9090)
- Health Check (port 9091)
- Built-in gRPC Health Check (port 9090)

### Curl Examples
- Complete curl commands
- Ready to copy & paste

### Authentication Tests
- Test without auth (should fail)
- Test with invalid auth (should fail)

### Performance Tests
- Create multiple products
- Stress testing

## 🔐 Authentication

### Update JWT Token

1. Chạy request "Generate JWT Token"
2. Copy token từ response
3. Update variable `@jwtToken` trong file:

```http
@jwtToken = Bearer eyJhbGci...your-actual-token-here
```

### Update API Key

```http
@apiKey = your-actual-api-key
```

## 📊 Request Structure

### REST Client Format (VS Code)
```http
### Request Name
POST {{publicApiUrl}}/products
Content-Type: application/json
Authorization: {{jwtToken}}

{
  "name": "Product Name",
  "price": 29.99
}
```

### Curl Format (Terminal)
```bash
# Comment explaining what it does
curl -X POST http://localhost:8081/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Product Name","price":29.99}'
```

### grpcurl Format (Terminal)
```bash
# Comment explaining what it does
grpcurl -plaintext -d '{"name":"Product","price":29.99}' \
  localhost:8081 product.v1.ProductService/CreateProduct
```

## 🎯 Use Cases

### Test Public API (Web/Mobile Client)

```http
### 1. Generate token
POST {{publicUrl}}/auth/token
Content-Type: application/json
{ "user_id": "user123" }

### 2. Update @jwtToken variable with response

### 3. Test API
GET {{publicApiUrl}}/products
Authorization: {{jwtToken}}
```

### Test Private API (Internal/Partner)

```http
### Test with API-Key
GET {{privateApiUrl}}/products
X-API-Key: {{apiKey}}
```

### Test gRPC (Direct)

```bash
# Private gRPC
grpcurl -plaintext localhost:8080 product.v1.ProductService/ListProducts

# Public gRPC
grpcurl -plaintext localhost:8081 product.v1.ProductService/ListProducts
```

## 🔍 Debugging

### Check Response Status

**REST Client** sẽ hiển thị:
- Status code (200, 401, 403, etc.)
- Response headers
- Response body (JSON formatted)
- Response time

### Common Issues

1. **401 Unauthorized**
   - JWT token expired hoặc invalid
   - API-Key missing hoặc incorrect
   - **Fix**: Generate new token hoặc check API-Key

2. **403 Forbidden**
   - API-Key invalid
   - **Fix**: Use correct API-Key

3. **404 Not Found**
   - Wrong URL hoặc endpoint
   - **Fix**: Check port và path

4. **Connection Refused**
   - Server chưa chạy
   - **Fix**: Start server

## 💡 Tips

### VS Code REST Client

1. **Variables**: Dùng `@variable` để reuse values
2. **Send Request**: Click vào link phía trên request
3. **Send All**: Ctrl/Cmd + Shift + R
4. **History**: View past requests
5. **Environment**: Có thể define different environments

### Curl Tips

```bash
# Pretty print JSON response
curl ... | jq

# Save to file
curl ... -o response.json

# Show headers
curl -i ...

# Verbose mode
curl -v ...

# Silent mode
curl -s ...
```

### grpcurl Tips

```bash
# List all services
grpcurl -plaintext localhost:8080 list

# Describe a service
grpcurl -plaintext localhost:8080 describe product.v1.ProductService

# Get help for a method
grpcurl -plaintext localhost:8080 describe product.v1.ProductService.CreateProduct

# With metadata (headers)
grpcurl -plaintext \
  -H "x-api-key: test-key" \
  localhost:8080 product.v1.ProductService/ListProducts
```

## 📚 Examples

### Complete Workflow: Public API

```bash
# 1. Start server
API_KEYS="test-key" JWT_SECRET_KEY="secret" ./bin/server

# 2. Generate token
TOKEN=$(curl -s -X POST http://localhost:8080/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user123"}' \
  | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

# 3. Create product
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Coffee","price":15.99,"currency":"USD","category":"coffee","stock":100}'

# 4. List products
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/products
```

### Complete Workflow: Private API

```bash
# 1. Start server
API_KEYS="test-key" ./bin/server

# 2. Create product
curl -X POST http://localhost:8081/api/private/v1/products \
  -H "Content-Type: application/json" \
  -H "X-API-Key: test-key" \
  -d '{"name":"Enterprise Product","price":999.99,"currency":"USD","category":"enterprise","stock":10}'

# 3. List products
curl -H "X-API-Key: test-key" \
  http://localhost:8081/api/private/v1/products
```

### gRPC Workflow

```bash
# 1. Start server
./bin/server

# 2. List services (Public gRPC)
grpcurl -plaintext localhost:8080 list

# 3. List services (Private gRPC)
grpcurl -plaintext localhost:8081 list

# 4. List services (Internal gRPC)
grpcurl -plaintext localhost:9090 list

# 5. Create product via gRPC (Public)
grpcurl -plaintext \
  -d '{"name":"gRPC Product","price":25.99,"currency":"USD","category":"test","stock":50}' \
  localhost:8080 product.v1.ProductService/CreateProduct

# 6. List products via gRPC (Public)
grpcurl -plaintext localhost:8080 product.v1.ProductService/ListProducts

# 7. Test health checks
curl http://localhost:9091/health
# Built-in gRPC health check is available on port 9090
```

## 🧪 Testing

### Automated Testing

```bash
# Run test script
./scripts/test_api_routing.sh
```

### Manual Testing Checklist

- [ ] Health checks (all ports: 8080, 8081, 9091)
- [ ] Generate JWT token
- [ ] Public API with JWT (port 8080)
- [ ] Public API without JWT (should fail)
- [ ] Private API with API-Key (port 8081)
- [ ] Private API without API-Key (should fail)
- [ ] gRPC on port 8080 (Public)
- [ ] gRPC on port 8081 (Private)
- [ ] gRPC on port 9090 (Internal)
- [ ] Built-in gRPC health check (port 9090)
- [ ] Internal health server (port 9091)
- [ ] CRUD operations (Create, Read, Update, Delete)
- [ ] Advanced queries (filter, search, pagination)

## 🎓 Learning Resources

- [REST Client Extension](https://marketplace.visualstudio.com/items?itemName=humao.rest-client)
- [grpcurl GitHub](https://github.com/fullstorydev/grpcurl)
- [curl Documentation](https://curl.se/docs/)
- [JWT.io](https://jwt.io/) - Decode JWT tokens

## 📞 Support

Nếu gặp vấn đề:
1. Check server logs
2. Verify server đang chạy
3. Check authentication credentials
4. Test với curl để isolate issue
5. Check `CMUX_ARCHITECTURE.md` cho details

Happy Testing! 🚀

