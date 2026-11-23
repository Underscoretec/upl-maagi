# Tailscale GitHub Actions CI/CD Setup Guide

This document explains how to configure Tailscale for secure CI/CD deployments using GitHub Actions.

## Overview

Tailscale allows GitHub Actions runners to securely connect to your private infrastructure (VPS, internal services) without exposing SSH ports to the public internet. Each workflow run creates an ephemeral device on your tailnet that automatically cleans up after the job completes.

## Key Concepts

### Tags

Tags are identifiers used to group and control access to devices on your tailnet. They follow the format `tag:<name>`.

| Tag | Purpose |
|-----|---------|
| `tag:ci` | Applied to ephemeral GitHub Actions runners |
| `tag:dev` | Applied to development/staging servers |
| `tag:prod` | Applied to production servers |

**Important**: Tags are not users. Devices tagged with `tag:ci` are owned by that tag, not by a human user. This is crucial for ACL configuration.

### OAuth Clients

OAuth clients allow automated systems (like GitHub Actions) to authenticate with Tailscale without human interaction. They generate short-lived auth keys to register ephemeral devices.

**Key Properties:**
- **Client ID**: Public identifier (e.g., `kWxoFA5CNTRL`)
- **Client Secret**: Private credential (64 characters)
- **Scopes**: Permissions granted to the client
- **Tags**: Which tags the client can assign to devices it creates

### Scopes

Scopes define what the OAuth client can do:

| Scope | Description | Required for CI/CD |
|-------|-------------|-------------------|
| `devices:core` | Read-only access to devices | No (insufficient) |
| `devices:core:write` | Create and modify devices | **Yes** |
| `auth_keys` | Create authentication keys | **Yes** |
| `auth_keys:write` | Create and manage auth keys | **Yes** |

**Critical**: The OAuth client needs **write** access to both `devices:core` and `auth_keys` to register ephemeral runners.

### Access Control Lists (ACLs)

ACLs define who can access what on your tailnet. Key sections:

#### tagOwners

Defines which users/groups can assign tags to devices:

```json
"tagOwners": {
  "tag:ci": ["autogroup:admin"],
  "tag:dev": ["autogroup:admin"],
  "tag:prod": ["autogroup:admin"]
}
```

#### grants

Defines what tagged devices can access:

```json
"grants": [
  {
    "src": ["tag:ci"],
    "dst": ["tag:dev"],
    "app": {
      "tailscale.com/cap/ssh": [
        {
          "src": ["tag:ci"],
          "dst": ["tag:dev"],
          "users": ["autogroup:nonroot", "root"]
        }
      ]
    }
  }
]
```

This grant allows `tag:ci` devices (GitHub runners) to SSH into `tag:dev` devices (your servers).

#### ssh

Defines SSH access rules (alternative to grants):

```json
"ssh": [
  {
    "action": "accept",
    "src": ["tag:ci"],
    "dst": ["tag:dev"],
    "users": ["autogroup:nonroot", "root"]
  }
]
```

**Note**: SSH rules do NOT use port specifications (unlike regular ACL rules).

## Setup Instructions

### 1. Create Tags in ACL

Go to **Tailscale Admin Console** > **Access Controls** and add your tags:

```json
{
  "tagOwners": {
    "tag:ci": ["autogroup:admin"],
    "tag:dev": ["autogroup:admin"]
  }
}
```

### 2. Create OAuth Client

1. Go to **Tailscale Admin Console** > **Settings** > **OAuth clients**
2. Click **Generate OAuth client**
3. Configure the client:
   - **Description**: `GitHub Actions CI/CD`
   - **Scopes**:
     - Devices > Core: **Read** and **Write** (both checked)
     - Devices > Tags: Add `tag:ci`
     - Auth Keys: **Write** (if available as separate scope)
4. Click **Generate**
5. Save the **Client ID** and **Client Secret** securely

### 3. Configure Access Grants

Add a grant allowing CI runners to access your servers:

```json
{
  "grants": [
    {
      "src": ["tag:ci"],
      "dst": ["tag:dev"],
      "app": {
        "tailscale.com/cap/ssh": [
          {
            "src": ["tag:ci"],
            "dst": ["tag:dev"],
            "users": ["autogroup:nonroot", "root"]
          }
        ]
      }
    }
  ]
}
```

### 4. Tag Your Servers

Ensure your deployment target servers have the appropriate tag:

```bash
# On your VPS/server
sudo tailscale up --advertise-tags=tag:dev
```

Or set tags via the Admin Console on the device's settings page.

### 5. Configure GitHub Secrets

Add these secrets to your GitHub repository (**Settings** > **Secrets and variables** > **Actions**):

| Secret Name | Value |
|-------------|-------|
| `TS_OAUTH_CLIENT_ID` | Your OAuth client ID |
| `TS_OAUTH_SECRET` | Your OAuth client secret |
| `VPS_HOST` | Tailscale hostname of your server (e.g., `my-server`) |
| `VPS_USER` | SSH username on the server |

### 6. Add Tailscale to GitHub Workflow

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Tailscale
        uses: tailscale/github-action@v4
        with:
          oauth-client-id: ${{ secrets.TS_OAUTH_CLIENT_ID }}
          oauth-secret: ${{ secrets.TS_OAUTH_SECRET }}
          tags: tag:ci
          version: latest

      - name: Deploy to server
        run: |
          ssh -o StrictHostKeyChecking=no ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            echo 'Deploying...'
            # Your deployment commands
          "
```

## Complete ACL Example

Here's a complete ACL configuration for a typical CI/CD setup:

```json
{
  "tagOwners": {
    "tag:ci": ["autogroup:admin"],
    "tag:dev": ["autogroup:admin"],
    "tag:prod": ["autogroup:admin"]
  },
  "grants": [
    {
      "src": ["tag:ci"],
      "dst": ["tag:dev"],
      "app": {
        "tailscale.com/cap/ssh": [
          {
            "src": ["tag:ci"],
            "dst": ["tag:dev"],
            "users": ["autogroup:nonroot", "root"]
          }
        ]
      }
    }
  ],
  "acls": [
    {
      "action": "accept",
      "src": ["autogroup:admin"],
      "dst": ["*:*"]
    },
    {
      "action": "accept",
      "src": ["tag:ci"],
      "dst": ["tag:dev:22"]
    }
  ],
  "ssh": [
    {
      "action": "accept",
      "src": ["autogroup:admin"],
      "dst": ["*"],
      "users": ["autogroup:nonroot", "root"]
    }
  ]
}
```

## Troubleshooting

### Error: "sudo failed with exit code 1"

This generic error from the GitHub Action typically means authentication failed. Check:

1. **OAuth scopes**: Ensure both `devices:core` **Write** and `auth_keys` **Write** are enabled
2. **Tags configured**: The OAuth client must have `tag:ci` in its allowed tags
3. **Regenerate secret**: After changing scopes, you may need to regenerate the client secret

**Debug step** (add temporarily to diagnose):

```yaml
- name: Debug - Test OAuth
  run: |
    OAUTH_RESPONSE=$(curl -s -X POST "https://api.tailscale.com/api/v2/oauth/token" \
      -H "Content-Type: application/x-www-form-urlencoded" \
      -d "client_id=${TS_OAUTH_CLIENT_ID}&client_secret=${TS_OAUTH_SECRET}&grant_type=client_credentials")
    echo "Response: $OAUTH_RESPONSE"
  env:
    TS_OAUTH_CLIENT_ID: ${{ secrets.TS_OAUTH_CLIENT_ID }}
    TS_OAUTH_SECRET: ${{ secrets.TS_OAUTH_SECRET }}
```

The response should include `"scope":"devices"` or `"scope":"devices:core devices:write"` (not just `"devices:core"`).

### Error: "Permission denied" when SSHing

1. Verify the target server has the correct tag (`tag:dev`)
2. Check ACL grants allow `tag:ci` to SSH to `tag:dev`
3. Verify the SSH user exists on the target server
4. Check `users` in the grant includes the user (`autogroup:nonroot` covers non-root users)

### Ephemeral devices not cleaning up

The GitHub Action automatically logs out and removes the device after the job. If devices persist:

1. Check the workflow completed (even on failure, cleanup runs)
2. Manually remove stale devices from Admin Console
3. Consider setting device expiry in Tailscale settings

### Multiple workflow jobs need Tailscale

Each job that needs Tailscale access must include the Tailscale step. The ephemeral device is scoped to that specific job:

```yaml
jobs:
  deploy-backend:
    steps:
      - name: Tailscale
        uses: tailscale/github-action@v4
        # ... config

  deploy-frontend:
    steps:
      - name: Tailscale
        uses: tailscale/github-action@v4
        # ... same config needed again
```

## Security Best Practices

1. **Use minimal scopes**: Only grant the OAuth client the permissions it needs
2. **Separate tags**: Use different tags for CI vs production access
3. **Limit grants**: CI runners should only access deployment targets, not all devices
4. **Rotate secrets**: Periodically regenerate OAuth client secrets
5. **Audit logs**: Review Tailscale logs for unexpected access patterns
6. **Ephemeral only**: Never use long-lived auth keys for CI/CD

## References

- [Tailscale GitHub Action](https://github.com/tailscale/github-action)
- [Tailscale OAuth Clients](https://tailscale.com/kb/1215/oauth-clients)
- [Tailscale ACLs](https://tailscale.com/kb/1018/acls)
- [Tailscale SSH](https://tailscale.com/kb/1193/tailscale-ssh)
