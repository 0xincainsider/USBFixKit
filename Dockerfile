# ==========================================
# ForensicUSB Docker Build
# Multi-stage build for minimal image size
# ==========================================

# ---- Build Stage ----
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache \
    git \
    make \
    gcc \
    musl-dev

WORKDIR /src

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.Version=$(git describe --tags 2>/dev/null || echo '1.0.0')" \
    -o /usr/local/bin/forensicUSB \
    ./cmd/forensicUSB/

# ---- Runtime Stage ----
FROM alpine:3.19

RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    util-linux \
    e2fsprogs \
    smartmontools \
    # Optional tools (for better functionality)
    && apk add --no-cache --virtual .optional \
    testdisk \
    grep \
    coreutils \
    || true

# Create forensicUSB directories
RUN mkdir -p /etc/forensicUSB \
    /mnt/forensicUSB \
    /var/log/forensicUSB

# Copy binary from builder
COPY --from=builder /usr/local/bin/forensicUSB /usr/local/bin/forensicUSB

# Copy default configuration
COPY configs/forensicUSB.yaml /etc/forensicUSB/forensicUSB.yaml

# Create volume mount points for data
VOLUME ["/mnt/forensicUSB", "/var/log/forensicUSB"]

# Set entry point
ENTRYPOINT ["forensicUSB"]

# Default command (shows help)
CMD ["--help"]

LABEL \
    org.opencontainers.image.title="ForensicUSB" \
    org.opencontainers.image.description="Forensic analysis and data recovery tool for USB storage devices" \
    org.opencontainers.image.version="1.0.0-MVP" \
    org.opencontainers.image.licenses="MIT"
