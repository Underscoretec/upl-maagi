# Multi-stage build for MAAGI Frontend Final (Vue 3)
# Build optimized production bundle with static assets

# ============================================================================
# Stage 1: Build Stage
# ============================================================================
FROM node:26-alpine AS builder

# Set working directory
WORKDIR /app

# Copy package files for dependency installation
COPY frontend/maagi-ui-final/package.json frontend/maagi-ui-final/package-lock.json ./

# Base path for asset URLs:
#   '/'    — domain-based routing (each frontend on its own subdomain)
#   '/v2/' — path-based routing (single domain, frontend-final under /v2/)
ARG VITE_BASE_PATH=/
ARG VITE_SELF_SIGNUP_ENABLED=false

# Install dependencies with production optimizations
RUN npm ci --prefer-offline --no-audit --legacy-peer-deps || npm ci --legacy-peer-deps

# Copy application source code
COPY frontend/maagi-ui-final/ ./

# Build Vue.js application for production
ENV VITE_BASE_PATH=${VITE_BASE_PATH}
ENV VITE_SELF_SIGNUP_ENABLED=${VITE_SELF_SIGNUP_ENABLED}
RUN npm run build-only

# Verify build output exists
RUN test -f dist/index.html || (echo "ERROR: Build failed - dist/index.html not found" && exit 1)

# ============================================================================
# Stage 2: Production Stage
# ============================================================================
FROM nginx:1.31-alpine

# Install curl for health checks
RUN apk add --no-cache curl

# Copy built static assets from build stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy custom nginx configuration
COPY docker/frontend-final/nginx.conf /etc/nginx/conf.d/default.conf

# Set up permissions for non-root nginx user
# Create directories and set ownership
RUN chown -R nginx:nginx /usr/share/nginx/html && \
    chown -R nginx:nginx /var/cache/nginx && \
    chown -R nginx:nginx /var/log/nginx && \
    # Create directory for PID file with nginx user ownership
    mkdir -p /tmp/nginx && \
    chown -R nginx:nginx /tmp/nginx && \
    # Remove existing user and pid directives from main nginx.conf
    sed -i '/^user /d' /etc/nginx/nginx.conf && \
    sed -i '/^pid /d' /etc/nginx/nginx.conf

# Add health check endpoint
HEALTHCHECK --interval=30s --timeout=3s --start-period=40s --retries=3 \
  CMD curl --fail http://localhost/health || exit 1

# Expose port 80
EXPOSE 80

# Use non-root user for security
USER nginx

# Start nginx with custom PID location via command-line
# Now this won't be a duplicate since we removed the existing one
CMD ["nginx", "-g", "daemon off; pid /tmp/nginx/nginx.pid;"]
