#!/usr/bin/env bash
#
# Ensure a STABLE Docker-API unix socket at ~/.maagi/podman-docker.sock that
# forwards to the running Podman machine's in-VM API socket over SSH.
#
# Why this exists:
#   Podman machine's own Docker-API socket lives under macOS /var/folders/.../T/
#   (temp), which macOS reaps after idle/sleep. When that happens testcontainers
#   fails with "rootless Docker not found" even though `podman` still works
#   (the CLI uses ssh/vsock, a different path). This forward targets the in-VM
#   socket (/run/user/<uid>/podman/podman.sock — NOT in macOS temp) and lands it
#   at a stable $HOME path, so `DOCKER_HOST=unix://~/.maagi/podman-docker.sock`
#   keeps working. Podman serves the Docker-compat API on that socket.
#
# Idempotent + self-healing: reuses a live forward, re-establishes a dead one,
# and re-derives the (reassignable) ssh port + identity each run.
set -euo pipefail

SOCK="${HOME}/.maagi/podman-docker.sock"
mkdir -p "$(dirname "$SOCK")"

ping_ok() { curl -s --max-time 3 --unix-socket "$SOCK" "http://d/_ping" 2>/dev/null | grep -q "OK"; }

# Already healthy? Nothing to do. (Logs go to stderr; stdout is ONLY the socket
# path so callers can do: sock="$(podman-docker-socket.sh)".)
if [ -S "$SOCK" ] && ping_ok; then
  echo "podman Docker-API socket healthy: $SOCK" >&2
  echo "$SOCK"
  exit 0
fi

# The machine must be running (the CLI works over ssh even when the temp socket
# is gone, so this is the real prerequisite).
if ! podman machine list --format '{{.Name}} {{.Running}}' 2>/dev/null | grep -qiE 'true|running'; then
  echo "ERROR: no running podman machine. Run: podman machine start" >&2
  exit 1
fi

# Derive the rootless ssh connection (skip the -root entry). Port/identity can
# change across machine restarts, so always re-read them.
uri="$(podman system connection list --format '{{.Name}} {{.URI}}' \
        | awk '$1 ~ /-root$/ {next} $1 ~ /^podman-machine/ {print $2; exit}')"
if [ -z "${uri:-}" ]; then
  echo "ERROR: could not resolve the podman ssh connection URI" >&2
  exit 1
fi
# uri example: ssh://core@127.0.0.1:50812/run/user/501/podman/podman.sock
userhostport="${uri#ssh://}"          # core@127.0.0.1:50812/run/...
remote_sock="/${userhostport#*/}"     # /run/user/501/podman/podman.sock
authority="${userhostport%%/*}"       # core@127.0.0.1:50812
user="${authority%@*}"                # core
hostport="${authority#*@}"            # 127.0.0.1:50812
host="${hostport%%:*}"; port="${hostport##*:}"
identity="$(podman system connection list --format '{{.Identity}}' | head -1)"

# Drop any stale forward for this exact socket, then (re)create it.
pkill -f -- "-L ${SOCK}:" 2>/dev/null || true
rm -f "$SOCK"

ssh -f -N \
  -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
  -o IdentitiesOnly=yes -o ExitOnForwardFailure=yes -o StreamLocalBindUnlink=yes \
  -i "$identity" -p "$port" \
  -L "${SOCK}:${remote_sock}" "${user}@${host}"

# Wait for the forwarded socket to answer the Docker API.
for _ in $(seq 1 20); do
  if [ -S "$SOCK" ] && ping_ok; then
    echo "established podman Docker-API socket: $SOCK" >&2
    echo "$SOCK"
    exit 0
  fi
  sleep 0.5
done

echo "ERROR: forward created but $SOCK is not answering the Docker API" >&2
exit 1
