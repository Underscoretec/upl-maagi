# Tailscale SSL/TLS Certificate Setup for MAAGI

This guide explains how to set up SSL/TLS certificates using Tailscale for secure WebSocket (WSS) and HTTPS connections in your MAAGI deployment.

## Overview

Tailscale provides automatic HTTPS certificates for your tailnet machines using Let's Encrypt. This enables secure WebSocket connections (`wss://`) and HTTPS API access without manual certificate management.

---

## Step 1: Generate Tailscale Certificates

On your staging server (e.g., `rpi5-01`), run:

```bash
# Generate certificate for your Tailscale machine
sudo tailscale cert rpi5-01.tail3d46db.ts.net

# Alternatively, use the full domain name from Tailscale
sudo tailscale cert $(tailscale status --json | jq -r '.Self.DNSName' | sed 's/\.$//')
```

**Output:**
```
Wrote public cert to rpi5-01.tail3d46db.ts.net.crt
Wrote private key to rpi5-01.tail3d46db.ts.net.key
```

**Certificate Files Created:**
- `rpi5-01.tail3d46db.ts.net.crt` - Public certificate (fullchain)
- `rpi5-01.tail3d46db.ts.net.key` - Private key

---

## Step 2: Move Certificates to Proper Location

Create a dedicated directory for SSL certificates and set proper permissions:

```bash
# Create SSL directory
sudo mkdir -p /etc/maagi/ssl

# Move certificates
sudo mv rpi5-01.tail3d46db.ts.net.crt /etc/maagi/ssl/fullchain.pem
sudo mv rpi5-01.tail3d46db.ts.net.key /etc/maagi/ssl/privkey.pem

# Set permissions (readable by maagi service user)
sudo chown maagi:maagi /etc/maagi/ssl/*.pem
sudo chmod 600 /etc/maagi/ssl/privkey.pem
sudo chmod 644 /etc/maagi/ssl/fullchain.pem
```

---

## Step 3: Configure Nginx for SSL

Update your nginx configuration to use the Tailscale certificates:

### Edit `/etc/nginx/nginx.conf` or `/etc/nginx/sites-available/maagi`

```nginx
# HTTPS server with Tailscale certificate
server {
    listen 443 ssl http2;
    server_name rpi5-01.tail3d46db.ts.net;

    # Tailscale SSL certificates
    ssl_certificate /etc/maagi/ssl/fullchain.pem;
    ssl_certificate_key /etc/maagi/ssl/privkey.pem;

    # SSL configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    # Health check endpoints
    location = /health {
        access_log off;
        return 200 "nginx healthy\n";
        add_header Content-Type text/plain;
    }

    location = /api/health {
        proxy_pass http://maagi_api/health;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        access_log off;
    }

    # WebSocket proxy (HTTPS)
    location /ws {
        proxy_pass http://maagi_api;
        proxy_http_version 1.1;

        # WebSocket upgrade headers
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "Upgrade";

        # Standard proxy headers
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;

        # WebSocket-specific timeouts (24 hours)
        proxy_connect_timeout 7d;
        proxy_send_timeout 7d;
        proxy_read_timeout 7d;

        # Disable buffering for WebSocket
        proxy_buffering off;
    }

    # API proxy
    location /api/ {
        proxy_pass http://maagi_api;
        proxy_http_version 1.1;

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header Connection "";

        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # Frontend static files
    location / {
        root /usr/share/nginx/html;
        index index.html;
        try_files $uri $uri/ /index.html;

        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }
}

# HTTP server - redirect to HTTPS
server {
    listen 80;
    server_name rpi5-01.tail3d46db.ts.net;

    # Health check (allow HTTP)
    location = /health {
        access_log off;
        return 200 "nginx healthy\n";
        add_header Content-Type text/plain;
    }

    # Redirect all other traffic to HTTPS
    location / {
        return 301 https://$host$request_uri;
    }
}
```

### Test Nginx Configuration

```bash
# Test configuration syntax
sudo nginx -t

# Reload nginx if test passes
sudo systemctl reload nginx
```

---

## Step 4: Configure Go Backend (Optional - Direct TLS)

If you want the Go backend to serve HTTPS directly (without nginx):

### Update `.env` or deployment configuration:

```bash
# Enable TLS
TLS_ENABLED=true
TLS_CERT_FILE=/etc/maagi/ssl/fullchain.pem
TLS_KEY_FILE=/etc/maagi/ssl/privkey.pem
SERVER_PORT=8443
```

### Update `cmd/api/main.go` to support TLS:

```go
// In main() function, add TLS support
func main() {
    // ... existing initialization code ...

    // Start server with optional TLS
    tlsEnabled := os.Getenv("TLS_ENABLED") == "true"
    serverPort := os.Getenv("SERVER_PORT")
    if serverPort == "" {
        serverPort = "8080"
    }

    if tlsEnabled {
        certFile := os.Getenv("TLS_CERT_FILE")
        keyFile := os.Getenv("TLS_KEY_FILE")

        log.Printf("🔒 Starting HTTPS server on port %s", serverPort)
        if err := router.RunTLS(":"+serverPort, certFile, keyFile); err != nil {
            log.Fatalf("Failed to start HTTPS server: %v", err)
        }
    } else {
        log.Printf("🚀 Starting HTTP server on port %s", serverPort)
        if err := router.Run(":" + serverPort); err != nil {
            log.Fatalf("Failed to start HTTP server: %v", err)
        }
    }
}
```

**Note:** For production, using nginx as reverse proxy (Step 3) is recommended for better performance and flexibility.

---

## Step 5: Update Environment Variables for CORS

Since we've updated the CORS settings to be dynamic, configure allowed origins:

### Update `.env` or `.env.production`:

```bash
# CORS Configuration
ALLOWED_ORIGINS=https://rpi5-01.tail3d46db.ts.net,https://app.maagi.com,https://staging.maagi.com

# Environment (affects CORS strictness)
SERVER_ENV=production
APP_ENV=production
```

**Note:** With the updated CORS logic:
- **Tailscale domains** (`*.ts.net`) are automatically allowed
- **Development mode** (`SERVER_ENV=development`) allows all origins
- **Production mode** requires explicit configuration via `ALLOWED_ORIGINS`

---

## Step 6: Restart Services

```bash
# Restart nginx
sudo systemctl restart nginx

# Restart MAAGI API (if using systemd)
sudo systemctl restart maagi

# Or restart via Docker/Podman
docker-compose restart maagi-api

# Check status
sudo systemctl status nginx
sudo systemctl status maagi
```

---

## Step 7: Verify SSL/TLS Setup

### Test HTTPS Connection

```bash
# Test with curl
curl -I https://rpi5-01.tail3d46db.ts.net/health

# Expected output:
# HTTP/2 200
# server: nginx
# content-type: text/plain

# Test WebSocket upgrade
curl -i -N \
  -H "Connection: Upgrade" \
  -H "Upgrade: websocket" \
  -H "Sec-WebSocket-Version: 13" \
  -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
  https://rpi5-01.tail3d46db.ts.net/ws?token=YOUR_JWT_TOKEN

# Expected response:
# HTTP/2 101 Switching Protocols
# Upgrade: websocket
# Connection: Upgrade
```

### Test from Browser Console

```javascript
// In browser console on https://rpi5-01.tail3d46db.ts.net
const token = localStorage.getItem('auth_token')
const ws = new WebSocket(`wss://rpi5-01.tail3d46db.ts.net/ws?token=${token}`)

ws.onopen = () => console.log('✅ WSS Connected')
ws.onerror = (e) => console.error('❌ Error:', e)
ws.onclose = (e) => console.log('Connection closed:', e.code, e.reason)
```

### Verify Certificate

```bash
# Check certificate details
openssl s_client -connect rpi5-01.tail3d46db.ts.net:443 -servername rpi5-01.tail3d46db.ts.net

# Check certificate expiration
echo | openssl s_client -connect rpi5-01.tail3d46db.ts.net:443 2>/dev/null | openssl x509 -noout -dates
```

---

## Certificate Renewal

Tailscale certificates are valid for **90 days** and need periodic renewal.

### Manual Renewal

```bash
# Renew certificate
sudo tailscale cert rpi5-01.tail3d46db.ts.net

# Move to SSL directory
sudo mv rpi5-01.tail3d46db.ts.net.crt /etc/maagi/ssl/fullchain.pem
sudo mv rpi5-01.tail3d46db.ts.net.key /etc/maagi/ssl/privkey.pem

# Set permissions
sudo chown maagi:maagi /etc/maagi/ssl/*.pem
sudo chmod 600 /etc/maagi/ssl/privkey.pem
sudo chmod 644 /etc/maagi/ssl/fullchain.pem

# Reload nginx
sudo systemctl reload nginx
```

### Automated Renewal (Recommended)

Create a cron job for automatic renewal:

```bash
# Edit crontab
sudo crontab -e

# Add renewal job (runs weekly on Sunday at 3 AM)
0 3 * * 0 /usr/local/bin/renew-tailscale-cert.sh
```

Create renewal script `/usr/local/bin/renew-tailscale-cert.sh`:

```bash
#!/bin/bash
# Tailscale Certificate Renewal Script

DOMAIN="rpi5-01.tail3d46db.ts.net"
SSL_DIR="/etc/maagi/ssl"
LOG_FILE="/var/log/maagi/cert-renewal.log"

echo "[$(date)] Starting certificate renewal for $DOMAIN" >> "$LOG_FILE"

# Generate new certificate
tailscale cert "$DOMAIN" 2>&1 >> "$LOG_FILE"

if [ $? -eq 0 ]; then
    # Move certificates
    mv "${DOMAIN}.crt" "${SSL_DIR}/fullchain.pem"
    mv "${DOMAIN}.key" "${SSL_DIR}/privkey.pem"

    # Set permissions
    chown maagi:maagi "${SSL_DIR}"/*.pem
    chmod 600 "${SSL_DIR}/privkey.pem"
    chmod 644 "${SSL_DIR}/fullchain.pem"

    # Reload nginx
    systemctl reload nginx

    echo "[$(date)] Certificate renewed successfully" >> "$LOG_FILE"
else
    echo "[$(date)] ERROR: Certificate renewal failed" >> "$LOG_FILE"
    exit 1
fi
```

Make it executable:

```bash
sudo chmod +x /usr/local/bin/renew-tailscale-cert.sh
```

---

## Troubleshooting

### Issue: "Certificate not found" Error

**Solution:**
```bash
# Check if Tailscale is running
sudo tailscale status

# Verify your machine's DNS name
tailscale status --json | jq -r '.Self.DNSName'

# Ensure HTTPS is enabled in Tailscale admin console
# Visit: https://login.tailscale.com/admin/machines
```

### Issue: WebSocket Connection Fails with SSL

**Check:**
1. Nginx WebSocket proxy configuration (see Step 3)
2. Certificate validity: `openssl x509 -in /etc/maagi/ssl/fullchain.pem -noout -dates`
3. Nginx error logs: `sudo tail -f /var/log/nginx/error.log`
4. MAAGI API logs: `sudo journalctl -u maagi -f`

### Issue: CORS Errors

**Solution:**
```bash
# Verify ALLOWED_ORIGINS is set
grep ALLOWED_ORIGINS /etc/maagi/.env

# Check backend logs for origin validation
sudo journalctl -u maagi -f | grep -i "CheckOrigin"

# Tailscale domains (*.ts.net) should be auto-allowed
```

---

## Security Best Practices

1. **Certificate Permissions:** Keep private keys restricted (`chmod 600`)
2. **Automatic Renewal:** Set up automated certificate renewal
3. **HTTPS Redirect:** Always redirect HTTP to HTTPS (except health checks)
4. **Strong TLS:** Use TLS 1.2+ with secure cipher suites
5. **Security Headers:** Enable HSTS, X-Frame-Options, CSP
6. **Monitor Expiration:** Set up alerts for certificate expiration

---

## Additional Resources

- [Tailscale HTTPS Documentation](https://tailscale.com/kb/1153/enabling-https)
- [Let's Encrypt Certificate Renewal](https://letsencrypt.org/docs/integration-guide/)
- [Nginx WebSocket Proxying](https://nginx.org/en/docs/http/websocket.html)
- [MDN WebSocket Security](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API/Writing_WebSocket_servers#security)

---

**Last Updated:** 2025-11-08
**Version:** 1.0
**Author:** MAAGI Development Team
