# docker-sentinel

A tiny (~5 MB) self-contained container you run inside a private network to verify connectivity in both directions:

- **Ingress** — serves an HTTP status page on port 8080. If you can load it, traffic reaches the container.
- **Egress** — probes a few public HTTPS endpoints from inside the container and reports which are reachable.

## Quick start

```sh
docker build -t docker-sentinel .
docker run --rm -p 8080:8080 docker-sentinel
```

Then open `http://<host>:8080` from a machine on the network. Or: `docker compose up`.

## Endpoints

| Path | Purpose |
|---|---|
| `/` | Human-friendly status page |
| `/healthz` | Ingress check for scripts/monitors — always `200 ok` |
| `/egress` | Runs egress probes, returns JSON. `200` if all targets reachable, `503` otherwise (so `curl -f` works). |

## Interpreting results

The default egress targets are chosen to isolate the failure:

| Target | If it fails |
|---|---|
| `https://1.1.1.1` (raw IP, no DNS) | Outbound traffic is blocked entirely |
| `https://www.google.com/generate_204` | DNS resolution is broken (if `1.1.1.1` succeeds) |
| `https://api.github.com/zen` | Same, via an independent provider |

A `403`/`407` status or TLS certificate error usually means an intercepting proxy or firewall.

Every incoming request is also logged, so `docker logs <container>` shows whether ingress traffic arrives at all.

## Configuration

| Env var | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | Listen port |
| `EGRESS_TARGETS` | the three targets above | Comma-separated URLs to probe instead |

Example: probe a client-specific API:

```sh
docker run --rm -p 8080:8080 -e EGRESS_TARGETS=https://api.example.com/health docker-sentinel
```

## Development

```sh
go run .        # serve on :8080
go test ./...   # hermetic tests, no network needed
```
