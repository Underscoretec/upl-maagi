# Testing with Podman

This document explains how to run integration tests using Podman instead of Docker.

## Overview

The project uses testcontainers for integration tests, which by default expects Docker. However, we can configure it to work with Podman using several approaches.

## Prerequisites

1. Install Podman:
   ```bash
   brew install podman
   ```

2. Initialize and start Podman machine:
   ```bash
   podman machine init
   podman machine start
   ```

## Current Status

The current testcontainers integration has challenges with Podman's SSH-based connection on macOS. We have implemented several configurations:

### Configuration Files

1. **`.testcontainers.properties`** - Configures testcontainers for Podman compatibility:
   ```properties
   testcontainers.ryuk.disabled=true
   checks.disable=true
   testcontainers.reuse.enable=true
   ```

2. **`scripts/test-integration-podman.sh`** - Script to set up environment and run tests

3. **Alternative test setup** - `integration_test_setup_podman.go` with Podman-specific configuration

## Running Tests

### Method 1: Using the provided script
```bash
./scripts/test-integration-podman.sh
```

### Method 2: Manual environment setup
```bash
export DOCKER_HOST="$(podman system connection list --format "{{.URI}}" | head -1)"
export TESTCONTAINERS_RYUK_DISABLED=true
export TESTCONTAINERS_CHECKS_DISABLE=true
go test -v -run "Integration" ./internal/modules/property/infrastructure/repositories
```

### Method 3: Using Make targets
```bash
make test-integration-podman
```

## Known Issues and Workarounds

### SSH Connection Issue
Testcontainers has trouble with Podman's SSH-based connection format (`ssh://core@127.0.0.1:port/path`). 

**Workaround Options:**

1. **Use Docker Desktop alongside Podman** (if available):
   ```bash
   # Start Docker Desktop, then run:
   make test-integration
   ```

2. **Use Podman with Docker-compatible socket** (Linux/WSL only):
   ```bash
   # On Linux systems:
   sudo podman system service --time=0 unix:///var/run/docker.sock
   export DOCKER_HOST=unix:///var/run/docker.sock
   ```

3. **Use alternative container solutions**:
   - Run PostgreSQL directly with `podman run`
   - Use existing database for testing
   - Mock the database layer for unit tests

## Alternative: Manual Container Setup

If testcontainers doesn't work, you can manually set up containers:

```bash
# Start PostgreSQL container
podman run -d --name postgres-test \
  -e POSTGRES_PASSWORD=testpass \
  -e POSTGRES_USER=testuser \
  -e POSTGRES_DB=testdb \
  -p 5432:5432 \
  postgres:15-alpine

# Run tests with connection to this database
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=testuser
export DB_PASSWORD=testpass
export DB_NAME=testdb

go test -v ./internal/modules/property/infrastructure/repositories
```

## Testing Without Containers

For development and CI environments where containers are not available:

1. **Unit Tests Only**:
   ```bash
   make test-unit
   ```

2. **Mock-based Integration Tests**:
   Consider implementing in-memory database tests using SQLite or similar.

## Future Improvements

1. **Add SQLite integration tests** - For environments without container support
2. **Improve Podman compatibility** - Update testcontainers configuration
3. **Add GitHub Actions support** - Configure CI with proper container runtime

## Contributing

When adding new integration tests:

1. Ensure they work with both Docker and Podman when possible
2. Add appropriate skip conditions for unsupported environments
3. Document any special requirements or limitations

## Troubleshooting

### Common Issues

1. **"Cannot connect to Podman"**
   - Ensure Podman machine is running: `podman machine start`
   - Check connection: `podman ps`

2. **"No such host" errors**
   - This indicates testcontainers cannot parse the SSH connection string
   - Try the manual container setup approach

3. **Permission denied**
   - Ensure user has proper permissions for container operations
   - Try running with `sudo` if on Linux

### Debug Information

To debug connection issues:
```bash
podman system connection list
podman machine info
echo $DOCKER_HOST
```

### Getting Help

1. Check Podman documentation: https://docs.podman.io/
2. Testcontainers documentation: https://testcontainers.com/
3. Project issues: GitHub issues for specific problems