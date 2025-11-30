# Multi-stage Dockerfile for PesaWallet Backend

# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/bin/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/bin/websocket ./cmd/websocket
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/bin/worker ./cmd/worker

# API Server stage
FROM alpine:latest AS api
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/api .
EXPOSE 3000
CMD ["./api"]

# WebSocket Server stage
FROM alpine:latest AS websocket
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/websocket .
EXPOSE 8080
CMD ["./websocket"]

# Worker stage
FROM alpine:latest AS worker
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/worker .
CMD ["./worker"]
