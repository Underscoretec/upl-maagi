# Deployment Configuration Templates

This directory contains configuration file templates used during automated deployment to the VPS.

## Files

### `env.template`
Environment variable template for the MAAGI application. Contains placeholders that are replaced with actual secrets during GitHub Actions deployment.

**Placeholders** (replaced during deployment):
- `__DB_PASSWORD__` → GitHub Secret: `DB_PASSWORD`
- `__REDIS_PASSWORD__` → GitHub Secret: `REDIS_PASSWORD`
- `__JWT_SECRET__` → GitHub Secret: `JWT_SECRET`
- `__ENCRYPTION_KEY__` → GitHub Secret: `ENCRYPTION_KEY`
- `__CORS_ORIGINS__` → GitHub Secret: `CORS_ORIGINS`
- `__GRAFANA_ADMIN_PASSWORD__` → GitHub Secret: `GRAFANA_ADMIN_PASSWORD`

**Static Configuration** (no placeholders):
- `SERVER_HOST=0.0.0.0` → Required for Docker container networking (allows nginx to reach backend)
- `SERVER_PORT=8080` → Backend API listening port

**Output**: `/opt/maagi/.env` on VPS

### `prometheus.yml`
Prometheus monitoring configuration. Static configuration with no placeholders.

**Output**: `/opt/maagi/monitoring/prometheus.yml` on VPS

### `grafana-datasource.yml`
Grafana datasource configuration for Prometheus. Static configuration with no placeholders.

**Output**: `/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml` on VPS

### `nginx.conf`
Nginx web server configuration for the frontend. Static configuration that proxies API requests to the backend and serves static frontend files.

**Features**:
- API reverse proxy to backend at `/api/`
- Static file serving with caching
- Gzip compression
- Security headers
- Rate limiting
- Health check endpoint at `/health`
- SSL/HTTPS support (commented out by default)

**Output**: `/opt/maagi/nginx/nginx.conf` on VPS

## Deployment Flow

1. **Copy templates to VPS** via SCP
2. **Replace placeholders** in env.template with actual secrets using `sed`
3. **Rename** env.template to .env
4. **Verify** all files created successfully

## Security

- ✅ Templates contain **placeholders only** - safe to commit to repository
- ✅ Actual secrets are **never** stored in templates
- ✅ Secrets injected **only during deployment** via GitHub Actions environment variables
- ✅ Deployed files on VPS contain actual secrets (not accessible via git)

## Adding New Environment Variables

1. Add to `env.template` with placeholder format: `VAR_NAME=__VAR_NAME__`
2. Add the GitHub secret to each environment that needs it (`staging`, `production`); a value both share goes at the repository level
3. Update `.github/workflows/deploy-vps-self-hosted.yml` (and `deploy-production-hetzner.yml` for production):
   - Add to `env:` block
   - Add `sed` replacement command
4. Document in this README

## Modifying Monitoring Configs

Simply edit the YAML files directly:
- `prometheus.yml` - Update scrape targets, intervals, etc.
- `grafana-datasource.yml` - Update datasource settings

Changes are automatically deployed on next workflow run.

## Local Testing

To test template rendering locally:

```bash
# Create test .env from template
cp env.template .env.test

# Replace placeholders with test values
sed -i 's|__DB_PASSWORD__|test_password|g' .env.test
sed -i 's|__REDIS_PASSWORD__|test_redis|g' .env.test
sed -i 's|__JWT_SECRET__|test_jwt_secret_32_characters_long|g' .env.test
sed -i 's|__ENCRYPTION_KEY__|test_encryption_key_exactly_32c|g' .env.test
sed -i 's|__CORS_ORIGINS__|http://localhost:3000|g' .env.test
sed -i 's|__GRAFANA_ADMIN_PASSWORD__|test_grafana|g' .env.test

# Verify
cat .env.test

# Cleanup
rm .env.test
```

## Validation

### YAML Validation

```bash
# Install yamllint
pip install yamllint

# Validate YAML files
yamllint prometheus.yml
yamllint grafana-datasource.yml
```

### Template Validation

```bash
# Check for unreplaced placeholders (should find __PLACEHOLDER__ patterns)
grep -E '__[A-Z_]+__' env.template

# Check for accidentally committed secrets
grep -E 'DB_PASSWORD=[^_]' env.template && echo "ERROR: Real secret found!" || echo "OK"
```

## Troubleshooting

### 502 Bad Gateway on API Calls
**Symptom**: Frontend loads but API calls fail with 502 error

**Root Cause**: Backend binding to `localhost` (127.0.0.1) instead of `0.0.0.0`, making it inaccessible from nginx container

**Solution**:
1. Verify `SERVER_HOST=0.0.0.0` exists in `/opt/maagi/.env`
2. Check backend logs: `docker-compose logs maagi-api | grep "Listening"`
3. Should see: `Listening and serving HTTP on 0.0.0.0:8080` (not `localhost:8080`)
4. Restart services if needed: `docker-compose restart maagi-api`

**Prevention**: Deployment workflow now automatically verifies SERVER_HOST is set correctly

### Placeholders not replaced
**Symptom**: Application logs show `DB_PASSWORD=__DB_PASSWORD__`

**Solution**:
1. Check GitHub Secret exists and is named correctly
2. Verify sed command in workflow has correct placeholder name
3. Check SSH environment variable passing

### Config files not found
**Symptom**: Prometheus/Grafana fail to start, mount errors

**Solution**:
1. Check SCP step completed successfully in workflow logs
2. Verify directory creation step ran before file copy
3. Check file permissions on VPS

### YAML syntax errors
**Symptom**: Prometheus/Grafana fail to parse config

**Solution**:
1. Run `yamllint` locally before committing
2. Check indentation (use spaces, not tabs)
3. Validate YAML syntax online: https://www.yamllint.com/
