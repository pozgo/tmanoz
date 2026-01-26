# =============================================================================
# TManOZ - Kanban Task Manager
# Multi-stage Docker build
# =============================================================================

# Build stage with xx for cross-compilation
FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

# xx provides cross-compilation support for multi-platform builds with CGO
COPY --from=tonistiigi/xx:1.4.0 / /

# Build arguments for versioning and platform
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
ARG TARGETPLATFORM
ARG TARGETOS
ARG TARGETARCH

# Install build dependencies for SQLite (CGO required)
# xx-apk installs packages for the target architecture
RUN apk add --no-cache clang lld git \
    && xx-apk add --no-cache \
        gcc \
        musl-dev \
        sqlite-dev

WORKDIR /app

# Install templ for generating templates
RUN go install github.com/a-h/templ/cmd/templ@latest

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Generate Templ templates
RUN templ generate

# Run tests (only on build platform, skip for cross-compilation)
RUN if [ "$(xx-info arch)" = "$(uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')" ]; then \
        CGO_ENABLED=1 go test ./... -v; \
    else \
        echo "Skipping tests for cross-compilation"; \
    fi

# Build the binary with version info using xx for cross-compilation
RUN xx-go --wrap \
    && CGO_ENABLED=1 go build \
        -ldflags="-s -w \
            -X main.version=${VERSION} \
            -X main.commit=${COMMIT} \
            -X main.date=${BUILD_DATE}" \
        -o tmanoz \
        ./cmd/tmanoz \
    && xx-verify tmanoz

# =============================================================================
# Runtime stage - minimal image
# =============================================================================
FROM alpine:3.20

# Labels for container metadata
LABEL org.opencontainers.image.title="TManOZ"
LABEL org.opencontainers.image.description="Kanban-style task manager with time tracking"
LABEL org.opencontainers.image.url="https://github.com/pozgo/tmanoz"
LABEL org.opencontainers.image.source="https://github.com/pozgo/tmanoz"
LABEL org.opencontainers.image.vendor="Polinux"
LABEL org.opencontainers.image.licenses="MIT"

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    sqlite-libs \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create non-root user for security
RUN addgroup -g 1000 tmanoz \
    && adduser -D -u 1000 -G tmanoz tmanoz

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/tmanoz .

# Create data directory with proper permissions
RUN mkdir -p /app/data \
    && chown -R tmanoz:tmanoz /app

# Switch to non-root user
USER tmanoz

# Environment variables with sensible defaults
ENV TMANOZ_PORT=8080
ENV TMANOZ_DATA_DIR=/app/data
ENV TMANOZ_THEME=system
# Auth disabled by default (set these to enable)
# ENV TMANOZ_AUTH_USER=
# ENV TMANOZ_AUTH_PASS=

# Expose the application port
EXPOSE 8080

# Volume for persistent data
VOLUME ["/app/data"]

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
ENTRYPOINT ["./tmanoz"]
