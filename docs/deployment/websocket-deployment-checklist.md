# WebSocket Deployment Checklist for MAAGI

Quick reference guide for deploying WebSocket support with SSL/TLS on staging/production servers.

## Pre-Deployment Checklist

- [ ] Tailscale is installed and running on the server
- [ ] Server is part of your Tailscale network
- [ ] Backend API is running and accessible
- [ ] Nginx is installed and configured
- [ ] You have SSH access to the deployment server

---

## Deployment Steps

### 1. Generate SSL Certificates

```bash
# SSH into your server
ssh user@rpi5-01.tail3d46db.ts.net

# Generate Tailscale certificate
sudo tailscale cert $(hostname -f)
```

**Expected output:**
```
Wrote public cert to rpi5-01.tail3d46db.ts.net.crt
Wrote private key to rpi5-01.tail3d46db.ts.net.key
```

### 2. Install Certificates

```bash
# Create SSL directory
sudo mkdir -p /etc/maagi/ssl

# Move certificates
sudo mv *.crt /etc/maagi/ssl/fullchain.pem
sudo mv *.key /etc/maagi/ssl/privkey.pem

# Set permissions
sudo chown -R maagi:maagi /etc/maagi/ssl
sudo chmod 600 /etc/maagi/ssl/privkey.pem
sudo chmod 644 /etc/maagi/ssl/fullchain.pem
```

### 3. Update Nginx Configuration

Copy the updated `deployment/configs/nginx.conf` to the server:

```bash
# From local machine
scp deployment/configs/nginx.conf user@rpi5-01:/tmp/

# On server
sudo cp /tmp/nginx.conf /etc/nginx/nginx.conf
sudo nginx -t  # Test configuration
```

**OR** manually add WebSocket location block in existing config:

```nginx
location /ws {
    proxy_pass http://maagi_api;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "Upgrade";
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_connect_timeout 7d;
    proxy_send_timeout 7d;
    proxy_read_timeout 7d;
    proxy_buffering off;
}
```

### 4. Configure Environment Variables

Add to `.env` or `/etc/maagi/.env.production`:

```bash
# CORS Configuration (optional - Tailscale domains auto-allowed)
ALLOWED_ORIGINS=https://app.maagi.com,https://staging.maagi.com

# Environment
SERVER_ENV=production
APP_ENV=production
```

### 5. Rebuild and Deploy Backend

```bash
# Build with updated CORS logic
make build

# Copy binary to server
scp bin/maagi user@rpi5-01:/tmp/

# On server
sudo mv /tmp/maagi /usr/local/bin/maagi
sudo systemctl restart maagi
```

**OR** if using Docker/Podman:

```bash
# Rebuild image
docker-compose build maagi-api

# Restart services
docker-compose up -d maagi-api
```

### 6. Restart Services

```bash
# On server
sudo systemctl restart nginx
sudo systemctl restart maagi  # or docker-compose restart

# Verify status
sudo systemctl status nginx
sudo systemctl status maagi
```

### 7. Verify Deployment

```bash
# Test HTTPS
curl -I https://rpi5-01.tail3d46db.ts.net/health

# Test WebSocket upgrade
curl -i -N \
  -H "Connection: Upgrade" \
  -H "Upgrade: websocket" \
  -H "Sec-WebSocket-Version: 13" \
  -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
  https://rpi5-01.tail3d46db.ts.net/ws?token=YOUR_TOKEN

# Check logs
sudo journalctl -u maagi -f --since "5 minutes ago"
sudo tail -f /var/log/nginx/error.log
```

---

## Verification Checklist

- [ ] HTTPS endpoint responds: `curl https://rpi5-01.tail3d46db.ts.net/health`
- [ ] WebSocket upgrade works (HTTP 101 response)
- [ ] No CORS errors in browser console
- [ ] Frontend connects successfully to WebSocket
- [ ] No certificate warnings in browser
- [ ] Backend logs show successful WebSocket connections

---

## Frontend Verification

Open browser console on your deployed frontend and run:

```javascript
// Get auth token (adjust based on your auth storage)
const token = localStorage.getItem('auth_token') || 'YOUR_TEST_TOKEN'

// Test WebSocket connection
const ws = new WebSocket(`wss://${window.location.host}/ws?token=${token}`)

ws.onopen = () => {
  console.log('✅ WebSocket Connected')
  ws.send(JSON.stringify({ type: 'ping' }))
}

ws.onmessage = (event) => {
  console.log('📨 Message:', event.data)
}

ws.onerror = (error) => {
  console.error('❌ WebSocket Error:', error)
}

ws.onclose = (event) => {
  console.log('🔌 WebSocket Closed:', event.code, event.reason)
}
```

**Expected Console Output:**
```
✅ WebSocket Connected
📨 Message: {"type":"pong"}
```

---

## Troubleshooting Quick Fixes

### Error: Connection refused
```bash
# Check if backend is running
sudo systemctl status maagi
sudo netstat -tulpn | grep 8080
```

### Error: SSL handshake failed
```bash
# Verify certificate
openssl x509 -in /etc/maagi/ssl/fullchain.pem -noout -text

# Check nginx SSL config
sudo nginx -T | grep -A 10 ssl_certificate
```

### Error: CORS policy blocked
```bash
# Check backend logs for origin
sudo journalctl -u maagi -f | grep "CheckOrigin"

# Verify ALLOWED_ORIGINS
cat /etc/maagi/.env | grep ALLOWED_ORIGINS
```

### Error: WebSocket upgrade failed (non-101 response)
```bash
# Check nginx config has Upgrade headers
sudo nginx -T | grep -A 5 "location /ws"

# Check nginx error log
sudo tail -50 /var/log/nginx/error.log
```

---

## Rollback Procedure

If deployment fails:

```bash
# 1. Restore previous nginx config
sudo cp /etc/nginx/nginx.conf.backup /etc/nginx/nginx.conf
sudo systemctl reload nginx

# 2. Restore previous backend binary
sudo cp /usr/local/bin/maagi.backup /usr/local/bin/maagi
sudo systemctl restart maagi

# 3. Verify services
sudo systemctl status nginx maagi
```

---

## Post-Deployment Tasks

- [ ] Set up automated certificate renewal (cron job)
- [ ] Configure monitoring/alerting for WebSocket connections
- [ ] Update documentation with actual deployment URLs
- [ ] Test all WebSocket-dependent features
- [ ] Monitor error logs for 24 hours
- [ ] Set up log rotation for WebSocket logs

---

## Files Modified in This Deployment

- `deployment/configs/nginx.conf` - Added WebSocket proxy configuration
- `internal/modules/realtime/handlers/websocket_handler.go` - Dynamic CORS with Tailscale support
- `/etc/maagi/ssl/fullchain.pem` - Tailscale SSL certificate
- `/etc/maagi/ssl/privkey.pem` - Tailscale SSL private key
- `/etc/maagi/.env.production` - Environment variables for CORS

---

## Reference Documentation

- [Full Tailscale SSL Setup Guide](./tailscale-ssl-setup.md)
- [WebSocket Error Analysis](./websocket-errors.md)
- [Nginx WebSocket Proxy Guide](https://nginx.org/en/docs/http/websocket.html)

---

**Deployment Date:** _______________
**Deployed By:** _______________
**Server:** rpi5-01.tail3d46db.ts.net
**Status:** ☐ Success ☐ Partial ☐ Failed

**Notes:**
```
[Add any deployment-specific notes or issues here]
```
