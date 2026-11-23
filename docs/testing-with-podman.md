# Running integration tests locally on Podman (macOS)

Integration tests use [testcontainers-go](https://golang.testcontainers.org/),
which talks to a **Docker-compatible API socket**. On macOS + Podman there is a
recurring gotcha that makes `make test-integration` fail with:

```
No Podman socket found, using default Docker configuration
... test panicked: rootless Docker not found
Cannot connect to the Docker daemon at unix:///var/run/docker.sock.
```

## Why it happens

- `make test-integration` runs with `DOCKER_HOST` **unset**, so testcontainers
  falls back to `/var/run/docker.sock` — which doesn't exist without Docker
  Desktop.
- Even when pointed at Podman, the machine's Docker-API forward socket lives
  under macOS `/var/folders/.../T/` (**temp**), which macOS reaps after idle /
  sleep. Podman machine restarts also leave **orphan `gvproxy`** processes. The
  result: the VM and the `podman` CLI keep working (they use ssh/vsock), but the
  Docker-API socket testcontainers needs is gone.

## The fix — `make test-integration` just works

```bash
make test-integration
```

The target auto-detects the container runtime and resolves `DOCKER_HOST`:

1. If `DOCKER_HOST` is already set (CI) → use it.
2. Else if native `/var/run/docker.sock` exists (Docker Desktop / Linux CI) → use it.
3. Else if a Podman machine is running (macOS dev) → run
   `scripts/podman-docker-socket.sh`, which ensures a **stable** socket at
   `~/.maagi/podman-docker.sock` that SSH-forwards to the Podman machine's
   **in-VM** API socket (`/run/user/<uid>/podman/podman.sock`). That in-VM socket
   is **not** under macOS temp, so it can't be reaped. The script is idempotent
   and self-healing — it reuses a live forward, re-establishes a dead one, and
   re-derives the (reassignable) ssh port + identity from
   `podman system connection list` each run.

It then runs the suites with the resolved `DOCKER_HOST` +
`TESTCONTAINERS_RYUK_DISABLED=true`. Prerequisite on macOS: the Podman machine
must be running (`podman machine start`).

### Use the stable socket for ad-hoc runs

```bash
bash scripts/podman-docker-socket.sh                    # prints the socket path
export DOCKER_HOST="unix://$HOME/.maagi/podman-docker.sock"
export TESTCONTAINERS_RYUK_DISABLED=true
go test -run Integration ./internal/shared/integration_tests/sqlc_pilot/ -v
```

You can also add those two `export`s to your shell profile; the socket path is
stable, and the script (re)creates the forward whenever it's stale.

## Notes

- CI (`.github/workflows/integration-tests.yml`) runs on native Docker on the
  Ubuntu runner, so it does **not** need any of this — it sets
  `DOCKER_HOST=unix:///var/run/docker.sock` itself.
- The set of packages run is `INTEGRATION_TEST_PACKAGES` in the `Makefile`.
- If a run still can't reach the socket, the underlying machine forward may be
  wedged; a `podman machine stop && podman machine start` (which restarts the dev
  stack) followed by `make dev-services` gives a clean slate.
