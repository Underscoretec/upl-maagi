# Multi-stage build for Vue.js frontend
FROM node:26-alpine AS builder

# Set working directory
WORKDIR /app

# Copy package files
COPY frontend/maagi-ui/package*.json ./

# Install dependencies with BuildKit cache mount for faster builds
RUN --mount=type=cache,target=/root/.npm \
    npm ci --prefer-offline --no-audit

# Feature flags (baked into the frontend at build time)
ARG VITE_SELF_SIGNUP_ENABLED=false

# Copy source code
COPY frontend/maagi-ui/ ./

# Build the application
# NOTE: Do NOT use --mount=type=cache for Vite's cache directory (.vite).
# Persisting Vite's cache across Docker builds can produce stale output when
# source files change but Vite's internal hashing considers them unchanged.
# The npm cache mount (/root/.npm) is safe — it only caches downloaded packages.
ENV VITE_SELF_SIGNUP_ENABLED=${VITE_SELF_SIGNUP_ENABLED}
RUN --mount=type=cache,target=/root/.npm \
    npm run build-only

# Production stage
FROM nginx:1.31-alpine

# Copy built application from builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy custom nginx configuration
COPY docker/frontend/nginx.conf /etc/nginx/conf.d/default.conf

# Create directory for nginx logs
RUN mkdir -p /var/log/nginx

# Expose port 80
EXPOSE 80

# Add health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost/ || exit 1

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
