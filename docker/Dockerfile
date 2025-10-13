# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/bin/server cmd/server/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/bin/server .

# Copy config file
COPY --from=builder /app/config/config.yaml ./config/

# Expose ports for complete server architecture
# Port 8080: Public HTTP Gateway (Web/App clients)
# Port 8081: Private HTTP Gateway (Partner clients)
# Port 9090: Internal gRPC Server (Direct gRPC)
# Port 9091: Internal gRPC Health Server
# Built-in gRPC health check is available on port 9090
EXPOSE 8080 8081 9090 9091

# Run application
CMD ["./server"]

