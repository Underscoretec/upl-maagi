# Build stage - use smaller base image
FROM golang:1.27-alpine AS builder

# Set working directory
WORKDIR /app

# Install required packages for building
RUN apk add --no-cache git ca-certificates curl

# Set Go environment variables for cross-compilation
# TARGETARCH is automatically set by Docker buildx based on --platform
ARG TARGETARCH
ENV CGO_ENABLED=0
ENV GOOS=linux
# Use TARGETARCH if available, otherwise let Go auto-detect
ENV GOARCH=${TARGETARCH:-}

# Copy go module files first for better caching
COPY go.mod go.sum ./

# Download dependencies with BuildKit cache mount for faster builds
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy all source code
COPY . .

# Verify dependencies (skip tidy to avoid cache invalidation)
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod verify

# Build the application with version info
ARG BUILD_VERSION=dev
ARG BUILD_TIME=unknown
ARG GIT_COMMIT=unknown
ENV GO111MODULE=on
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -a -installsuffix cgo \
    -ldflags="-s -w -X main.version=${BUILD_VERSION} -X main.buildTime=${BUILD_TIME} -X main.gitCommit=${GIT_COMMIT}" \
    -o main ./cmd/api

# Final stage
FROM alpine:3.24

# Install runtime dependencies:
# - ca-certificates: HTTPS connections
# - curl: healthcheck
# - chromium: headless PDF generation via ChromeDP
# - font-dejavu: glyphs Open Sans lacks (✓ and other symbols printed blank)
# - poppler-utils: pdftotext, which reads the text of the tax authority's official receipts
RUN apk --no-cache add ca-certificates curl chromium font-dejavu poppler-utils

# Keep every template font (Arial, Helvetica, Segoe UI, Roboto, generic
# families) on Open Sans as before; DejaVu only fills missing glyphs. Same
# mapping as the pdf-renderer image, so both render alike.
COPY docker/pdf-renderer/fonts.conf /etc/fonts/local.conf

# ChromeDP needs to know where Chromium is installed
ENV CHROME_BIN=/usr/bin/chromium-browser
ENV CHROMEDP_NO_SANDBOX=true

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -S appuser -u 1001 -G appgroup

# Set working directory
WORKDIR /home/appuser

# Copy the binary and runtime configs (role templates, feature flags, etc.)
# already owned by appuser: a separate `chown -R` would copy both into a
# second 108 MB layer. `go build` output is already executable.
COPY --from=builder --chown=appuser:appgroup /app/main .
COPY --from=builder --chown=appuser:appgroup /app/configs/ ./configs/

USER appuser

# Expose port
EXPOSE 8080

# Add health check endpoint (we'll need to implement this)
#HEALTHCHECK --interval=30s --timeout=10s --start-period=45s --retries=3 \
#  CMD curl -f http://localhost:8080/health || exit 1

# Run the binary
CMD ["./main"]
