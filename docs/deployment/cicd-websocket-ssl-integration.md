# CI/CD Integration: WebSocket & SSL Automated Deployment

**Last Updated:** 2025-11-08
**Status:** Production Ready

This document explains the automated Tailscale SSL certificate and WebSocket configuration that has been integrated into the CI/CD pipeline.

---

## Overview

The GitHub Actions workflow now automatically:
1. ✅ Generates or renews Tailscale SSL certificates
2. ✅ Configures nginx with HTTPS and WebSocket support
3. ✅ Enables HTTP to HTTPS redirects
4. ✅ Verifies certificate validity
5. ✅ Tests WebSocket endpoints
6. ✅ Runs comprehensive health checks

**No manual intervention required!** The deployment is fully automated.

---

## What Happens During Deployment

### Step 1: SSL Certificate Setup (Automated)

**Workflow File:** `.github/workflows/deploy-vps-self-hosted.yml` (lines 422-530)

```yaml
- name: Setup Tailscale SSL Certificates
  run: |
    # Automatically detects Tailscale hostname
    TAILSCALE_HOSTNAME=$(tailscale status --json | jq -r '.Self.DNSName')

    # Checks if certificates exist and are valid
    # Regenerates only if:
    # - Certificates don't exist
    # - Certificates expire in < 30 days

    # Sets up proper permissions
    # Enables HTTPS in nginx configuration
```

**What It Does:**
- Detects your Tailscale machine's hostname automatically
- Checks existing certificate expiration
- Generates new certificate if needed (or if expires in < 30 days)
- Moves certificates to `/etc/maagi/ssl/`
- Sets secure permissions (`600` for private key, `644` for public cert)
- Updates nginx configuration to enable HTTPS
- Enables HTTP to HTTPS redirect

**Idempotent:** Safe to run multiple times - only generates certificates when needed.

### Step 2: Nginx Configuration (Automated)

The deployment automatically:
- Copies the updated `nginx.conf` with WebSocket support
- Uncomments the HTTPS server block
- Updates `server_name` with actual Tailscale hostname
- Enables HTTP → HTTPS redirect

**Before Deployment:**
```nginx
# server {
#     listen 443 ssl http2;
#     server_name your-domain.com;
```

**After Deployment:**
```nginx
server {
    listen 443 ssl http2;
    server_name rpi5-01.tail3d46db.ts.net;
```

### Step 3: Health Checks (Automated)

**Workflow File:** `.github/workflows/deploy-vps-self-hosted.yml` (lines 911-964)

The workflow automatically verifies:

**HTTPS Tests:**
- ✅ HTTPS health endpoint responds
- ✅ HTTP to HTTPS redirect works
- ✅ SSL certificate is valid

**WebSocket Tests:**
- ✅ WebSocket endpoint responds (expects 401 auth required)
- ✅ WebSocket upgrade headers configured in nginx
- ✅ WebSocket proxy configuration present

---

## How It Works

### Certificate Generation

```bash
# Automatic hostname detection
TAILSCALE_HOSTNAME=$(tailscale status --json | jq -r '.Self.DNSName' | sed 's/\.$//')

# Generate certificate
sudo tailscale cert "$TAILSCALE_HOSTNAME"

# Move to proper location
sudo mv "${TAILSCALE_HOSTNAME}.crt" /etc/maagi/ssl/fullchain.pem
sudo mv "${TAILSCALE_HOSTNAME}.key" /etc/maagi/ssl/privkey.pem
```

### Certificate Validation

```bash
# Check expiration
EXPIRY_DATE=$(openssl x509 -in "$CERT_FILE" -noout -enddate | cut -d= -f2)
DAYS_LEFT=$(( (EXPIRY_EPOCH - NOW_EPOCH) / 86400 ))

# Regenerate if < 30 days remaining
if [ $DAYS_LEFT -lt 30 ]; then
  echo "Certificate expires soon, regenerating..."
  sudo tailscale cert "$TAILSCALE_HOSTNAME"
fi
```

### Nginx HTTPS Enablement

```bash
# Uncomment HTTPS server block
sudo sed -i 's/^    # server {$/    server {/g' nginx.conf
sudo sed -i 's/^    #     listen 443 ssl http2;$/        listen 443 ssl http2;/g' nginx.conf

# Update server name
sudo sed -i "s/server_name your-domain.com;/server_name $TAILSCALE_HOSTNAME;/g" nginx.conf

# Enable redirect
sudo sed -i 's|# location / {|location / {|g' nginx.conf
sudo sed -i 's|#     return 301 https://\$host\$request_uri;|    return 301 https://\$host\$request_uri;|g' nginx.conf
```

---

## Deployment Workflow

### Complete Flow

```
┌─────────────────────────────────────────────────────────────┐
│         Automated SSL & WebSocket Deployment Flow           │
└─────────────────────────────────────────────────────────────┘

1. Code Push to Main Branch
   │
   ▼
2. GitHub Actions Triggered
   │
   ▼
3. Connect to VPS via Tailscale
   │
   ▼
4. Copy nginx.conf (with WebSocket support)
   │
   ▼
5. SSL Certificate Setup
   │   ├─► Check if certificates exist
   │   ├─► Check expiration (< 30 days?)
   │   ├─► Generate new cert if needed
   │   ├─► Move to /etc/maagi/ssl/
   │   ├─► Set permissions
   │   └─► Verify certificate
   │
   ▼
6. Enable HTTPS in nginx
   │   ├─► Uncomment HTTPS server block
   │   ├─► Update server_name
   │   └─► Enable HTTP redirect
   │
   ▼
7. Deploy Application Services
   │
   ▼
8. Health Checks
   │   ├─► Test HTTP endpoints
   │   ├─► Test HTTPS endpoints
   │   ├─► Test WebSocket upgrade
   │   └─► Verify SSL certificate
   │
   ▼
9. Deployment Complete ✅
```

### First-Time Deployment

**First deployment will:**
1. Generate new Tailscale certificates
2. Configure nginx for HTTPS
3. Set up WebSocket proxy
4. Enable HTTP to HTTPS redirect

**Subsequent deployments will:**
1. Check certificate expiration
2. Reuse existing certificates (if valid > 30 days)
3. Update application code only

---

## Certificate Lifecycle

### Automatic Renewal

**Tailscale certificates are valid for 90 days.**

The CI/CD pipeline handles renewal automatically:

```yaml
# Check certificate expiration
if [ $DAYS_LEFT -lt 30 ]; then
  echo "Certificate expires in $DAYS_LEFT days, regenerating..."
  sudo tailscale cert "$TAILSCALE_HOSTNAME"
fi
```

**Renewal Trigger:** Any deployment within 30 days of expiration

**Recommended:** Deploy at least once every 60 days to ensure certificates are always fresh.

### Manual Certificate Renewal

If needed, you can manually trigger certificate renewal:

```bash
# Option 1: Manual deployment via GitHub Actions
# Go to: Actions → Deploy to VPS → Run workflow → Select branch

# Option 2: SSH to server and run
ssh user@rpi5-01.tail3d46db.ts.net
sudo tailscale cert $(tailscale status --json | jq -r '.Self.DNSName' | sed 's/\.$//')
sudo mv *.crt /etc/maagi/ssl/fullchain.pem
sudo mv *.key /etc/maagi/ssl/privkey.pem
sudo systemctl reload nginx
```

---

## Monitoring & Verification

### Post-Deployment Checks

After deployment, the workflow automatically verifies:

**Logged Output:**
```
=== Testing HTTPS Configuration ===
✓ HTTPS health endpoint accessible at https://rpi5-01.tail3d46db.ts.net/health
✓ HTTP to HTTPS redirect working (status: 301)
✓ SSL certificate is valid and trusted

=== Testing WebSocket Configuration ===
✓ WebSocket endpoint responding (401 = auth required, which is correct)
✓ Nginx WebSocket proxy headers configured

✅ All health checks and verifications passed!
```

### Manual Verification

After deployment, you can manually verify:

```bash
# Test HTTPS
curl -I https://rpi5-01.tail3d46db.ts.net/health

# Test HTTP redirect
curl -I http://rpi5-01.tail3d46db.ts.net/

# Test WebSocket upgrade (expect 401 or 101)
curl -i -N \
  -H "Connection: Upgrade" \
  -H "Upgrade: websocket" \
  -H "Sec-WebSocket-Version: 13" \
  -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
  https://rpi5-01.tail3d46db.ts.net/ws

# Check certificate expiration
openssl s_client -connect rpi5-01.tail3d46db.ts.net:443 -servername rpi5-01.tail3d46db.ts.net 2>/dev/null | openssl x509 -noout -dates
```

---

## Troubleshooting

### Issue: Certificate generation fails

**Check:**
```bash
# Verify Tailscale is running
ssh user@rpi5-01 "tailscale status"

# Check if HTTPS is enabled in Tailscale admin console
# Visit: https://login.tailscale.com/admin/machines
```

**Solution:** Ensure HTTPS certificates are enabled in your Tailscale network settings.

### Issue: HTTPS health check fails

**Check:**
```bash
# View nginx error logs
ssh user@rpi5-01 "docker logs maagi-frontend | grep -i error"

# Check certificate paths
ssh user@rpi5-01 "ls -la /etc/maagi/ssl/"

# Verify nginx configuration
ssh user@rpi5-01 "docker exec maagi-frontend nginx -t"
```

**Solution:** Restart nginx container:
```bash
ssh user@rpi5-01 "cd /opt/maagi && docker-compose restart maagi-frontend"
```

### Issue: WebSocket connection fails

**Check:**
```bash
# Verify WebSocket proxy config
ssh user@rpi5-01 "docker exec maagi-frontend grep -A 10 'location /ws' /etc/nginx/nginx.conf"

# Check backend logs
ssh user@rpi5-01 "docker logs maagi-api | grep -i websocket"
```

**Solution:** Ensure nginx.conf has WebSocket upgrade headers (should be automatic with latest deployment).

---

## Security Considerations

### Certificate Storage

- **Location:** `/etc/maagi/ssl/`
- **Private Key Permission:** `600` (owner read/write only)
- **Public Cert Permission:** `644` (world-readable)
- **Owner:** Deployment user (not root)

### CORS Configuration

**Backend automatically allows:**
- All Tailscale domains (`*.ts.net`, `*.tailscale.com`)
- Domains in `ALLOWED_ORIGINS` environment variable
- Localhost in development mode

**No hardcoded domains** - fully dynamic based on environment.

### SSL/TLS Configuration

**Nginx HTTPS settings:**
- TLS 1.2 and 1.3 only
- Strong cipher suites (HIGH:!aNULL:!MD5)
- HSTS enabled (max-age=31536000)
- Security headers (X-Frame-Options, X-Content-Type-Options, X-XSS-Protection)

---

## What Changed

### Files Modified

**1. `.github/workflows/deploy-vps-self-hosted.yml`**
- Added "Setup Tailscale SSL Certificates" step (lines 422-530)
- Added HTTPS health checks (lines 911-936)
- Added WebSocket health checks (lines 938-961)

**2. `deployment/configs/nginx.conf`**
- Added `/ws` location block for WebSocket proxying
- Configured WebSocket upgrade headers
- Added HTTPS server block (commented by default)
- HTTP to HTTPS redirect (commented by default)

**3. `internal/modules/realtime/handlers/websocket_handler.go`**
- Dynamic CORS with Tailscale domain auto-allow
- Environment variable support (`ALLOWED_ORIGINS`)
- Development mode auto-allow

### What's Automatic

✅ Certificate generation
✅ Certificate renewal (< 30 days expiration)
✅ HTTPS enablement
✅ HTTP to HTTPS redirect
✅ WebSocket proxy configuration
✅ Health checks and verification
✅ Logging and monitoring

### What's Manual (Optional)

⏸️ Emergency certificate regeneration (if deployment doesn't run)
⏸️ Custom CORS origins (via `ALLOWED_ORIGINS` env var)

---

## Deployment Checklist

Before first deployment:
- [ ] Tailscale installed on VPS
- [ ] HTTPS enabled in Tailscale admin console
- [ ] VPS accessible via Tailscale network
- [ ] GitHub Actions secrets configured

After first deployment:
- [ ] Verify HTTPS works: `https://your-hostname.ts.net/health`
- [ ] Verify HTTP redirect: `curl -I http://your-hostname.ts.net/`
- [ ] Test WebSocket: Open browser console and connect
- [ ] Check certificate expiration: Should be ~90 days
- [ ] Set calendar reminder for certificate renewal (optional - automatic via CI/CD)

---

## Future Enhancements

Potential improvements (not currently needed):

- [ ] Email alerts for certificate expiration
- [ ] Prometheus metrics for certificate expiration
- [ ] Automated certificate rotation via cron (currently CI/CD handles this)
- [ ] Certificate backup and restore
- [ ] Multi-domain certificate support

---

## Related Documentation

- **Manual SSL Setup:** `docs/deployment/tailscale-ssl-setup.md`
- **Deployment Checklist:** `docs/deployment/websocket-deployment-checklist.md`
- **WebSocket Fixes Summary:** `WEBSOCKET_FIXES_SUMMARY.md`
- **Main Workflow:** `.github/workflows/deploy-vps-self-hosted.yml`

---

## Questions?

**How often are certificates renewed?**
- Automatically during any deployment if < 30 days remaining
- Tailscale certificates valid for 90 days
- Recommended: Deploy at least once every 60 days

**What if I need to deploy more frequently?**
- No problem! Certificate check is idempotent
- Only regenerates when needed
- No performance impact

**Can I disable HTTPS?**
- Not recommended in production
- For testing, comment out HTTPS server block in nginx.conf
- Certificate generation will still run (harmless)

**What if certificate generation fails?**
- Deployment will fail with clear error message
- Check Tailscale admin console for HTTPS enablement
- Manual certificate generation instructions in error output

---

**Status:** ✅ Fully Automated
**Maintenance:** Zero - handles renewal automatically
**Next Action:** Push code to trigger automated deployment!
