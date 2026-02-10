# BUILD STAGE
FROM golang:1.25.4-alpine AS builder

# Install build essentials for potential CGO dependencies
RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

# Leverage Docker cache for dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source tree
COPY . .

# Build both binaries. Using -ldflags="-s -w" reduces binary size.
RUN go build -ldflags="-s -w" -o /app/bin/grpc-server ./cmd/grpc-server
RUN go build -ldflags="-s -w" -o /app/bin/rest-server ./cmd/rest-server

# FINAL STAGE
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /root/

# Copy only the compiled binaries from the builder
COPY --from=builder /app/bin/grpc-server .
COPY --from=builder /app/bin/rest-server .

# Default to REST, but this will be overridden in Docker Compose
CMD ["./rest-server"]