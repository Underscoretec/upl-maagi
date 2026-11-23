#!/bin/bash

export VAULT_TOKEN=$(sudo cat /root/.vault-root-token)

# Check each secret path
for path in database auth redis smtp s3 s3-backup monitoring; do
    echo "=== $path ==="
    docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
      vault kv get secret/maagi/$path 2>&1
    echo ""
done
