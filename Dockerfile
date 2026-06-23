FROM docker.io/golang:1.25-alpine AS backend-builder
WORKDIR /app

# Install deps
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .


# Build backend binary
RUN CGO_ENABLED=0 GOOS=linux go build -o fibo-server ./cmd/app

# --- Stage 3: Final Image (minimal, no Node.js) ---
FROM docker.io/alpine:3.21
WORKDIR /app

# Add ca-certificates for HTTPS requests
RUN apk add --no-cache ca-certificates

# Run as non-root user (best practice for Podman rootless)
RUN adduser -D -u 1001 appuser
USER appuser

# Copy backend binary
COPY --from=backend-builder --chown=appuser:appuser /app/fibo-server ./fibo-server

# Copy swagger docs
COPY --from=backend-builder --chown=appuser:appuser /app/docs ./docs

# Expose only backend port
EXPOSE 8000

CMD ["./pos-server"]