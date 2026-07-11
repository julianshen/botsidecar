# botsidecar

[![CI](https://github.com/julianshen/botsidecar/actions/workflows/ci.yml/badge.svg)](https://github.com/julianshen/botsidecar/actions/workflows/ci.yml)

Kubernetes **pod sidecar** that is the public GitHub webhook edge for a co-located bot:

1. Receive `POST` webhook deliveries  
2. Verify `X-Hub-Signature-256` (HMAC-SHA256 over the **raw** body)  
3. Drop non-allowlisted `repository.full_name` (still **202**)  
4. Publish allowed deliveries to **embedded NATS on localhost only**

Co-located containers subscribe with:

```bash
nats sub "github.webhook.>"
```

## Status policy

| Condition | HTTP | NATS |
|-----------|------|------|
| Bad/missing signature | **401** | no |
| Valid signature, not allowlisted / missing repo | **202** | no |
| Valid signature, allowlisted, publish OK | **202** | yes (`github.webhook.<event>`) |
| Valid signature, allowlisted, publish error | **500** | no |

## Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `WEBHOOK_SECRET` or `WEBHOOK_SECRET_FILE` | yes | — | Shared secret for HMAC |
| `ALLOWLIST` or `ALLOWLIST_FILE` | yes | — | Exact `owner/repo` list (CSV or file) |
| `HTTP_ADDR` | no | `:8080` | Webhook listen address |
| `WEBHOOK_PATH` | no | `/webhook` | POST path |
| `NATS_HOST` | no | `127.0.0.1` | Embedded NATS bind (**loopback only**) |
| `NATS_PORT` | no | `4222` | Embedded NATS port |
| `METRICS_ADDR` | no | empty | Optional metrics listen (e.g. `127.0.0.1:9090`) |

Non-loopback `NATS_HOST` values (e.g. `0.0.0.0`) are **rejected at startup**.

## NATS envelope

Subject: `github.webhook.<X-GitHub-Event>`

```json
{
  "event": "pull_request",
  "delivery": "<X-GitHub-Delivery>",
  "hook_id": "<X-GitHub-Hook-ID>",
  "repository": "owner/repo",
  "payload": { }
}
```

## Local run

```bash
export WEBHOOK_SECRET='test-secret'
export ALLOWLIST='acme/widgets'
export HTTP_ADDR=':8080'
export NATS_HOST=127.0.0.1
export NATS_PORT=4222
go run ./cmd/botsidecar
```

## Tests

```bash
go test ./... -count=1
```

## Security notes

- Always verify the signature over the **raw** request body before trusting JSON.  
- Do not log `WEBHOOK_SECRET` or full payloads at info level in production.  
- Embedded NATS must stay on loopback so only the pod can connect.

## Layout

See `cmd/botsidecar`, `internal/*`, and `deploy/k8s/example-sidecar.yaml`.


## Container image (GHCR)

Published to GitHub Container Registry on version tags (`v*`):

```bash
# public pull (after package visibility is public)
docker pull ghcr.io/julianshen/botsidecar:latest
# or pin a version
docker pull ghcr.io/julianshen/botsidecar:0.1.0
```

Run (webhook on `:8080`, NATS on loopback inside the container network namespace):

```bash
docker run --rm -p 8080:8080   -e WEBHOOK_SECRET='test-secret'   -e ALLOWLIST='acme/widgets'   -e HTTP_ADDR=':8080'   -e NATS_HOST=127.0.0.1   -e NATS_PORT=4222   ghcr.io/julianshen/botsidecar:latest
```

Image tags: `latest`, semver (`0.1.0`, `0.1`), and `sha-<short>`.

Release workflow: [`.github/workflows/release.yml`](.github/workflows/release.yml) (tag push or `workflow_dispatch`).

## CI

GitHub Actions workflow (`.github/workflows/ci.yml`) runs on every push and pull request to `main`:

| Job | Checks |
|-----|--------|
| **Test** | `go mod verify`, `go vet`, `gofmt`, `go test -race`, coverage profile |
| **Build** | static binary `dist/botsidecar` (artifact) |
| **Docker** | multi-stage image build (no push; release workflow pushes to GHCR) |

Locally:

```bash
go test ./... -count=1 -race
go vet ./...
gofmt -l .
CGO_ENABLED=0 go build -o dist/botsidecar ./cmd/botsidecar
```
