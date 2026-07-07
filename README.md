# docker-sentinel

[![CI](https://github.com/Pollamin/docker-sentinel/actions/workflows/ci.yml/badge.svg)](https://github.com/Pollamin/docker-sentinel/actions/workflows/ci.yml)

A tiny (~7 MB, `FROM scratch`) container you drop inside a private network to answer one question: **can this network talk to the world, and can the world's traffic reach a service running here?**

- **Ingress** — serves an HTTP status page on port 8080. If you can load it, traffic reaches the container.
- **Egress** — probes a few public HTTPS endpoints from inside the container and reports which are reachable.

Typical use: hand it to a customer/partner hosting software inside their VPN, have them run it, and look at one page together instead of debugging firewalls blind. There's a ready-made handout in [CLIENT-GUIDE.md](CLIENT-GUIDE.md).

## Quick start

Prebuilt image (multi-arch, amd64 + arm64):

```sh
docker run --rm -p 8080:8080 ghcr.io/pollamin/docker-sentinel:latest
```

Or build from source — it's ~200 lines of dependency-free Go, easy to audit first:

```sh
git clone https://github.com/Pollamin/docker-sentinel.git
cd docker-sentinel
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

Example `/egress` response:

```json
{
  "ok": true,
  "hostname": "ee4ce8fd5654",
  "version": "0.1.0",
  "uptime_seconds": 160,
  "checked_at": "2026-07-06T06:28:52Z",
  "results": [
    {"target": "https://1.1.1.1", "ok": true, "status": 200, "latency_ms": 481},
    {"target": "https://www.google.com/generate_204", "ok": true, "status": 204, "latency_ms": 172},
    {"target": "https://api.github.com/zen", "ok": true, "status": 200, "latency_ms": 402},
    {"target": "https://neutron.opendock.com/", "ok": true, "status": 200, "latency_ms": 574}
  ]
}
```

## Interpreting results

The default egress targets are chosen to isolate the failure:

| Target | If it fails |
|---|---|
| `https://1.1.1.1` (raw IP, no DNS) | Outbound traffic is blocked entirely |
| `https://www.google.com/generate_204` | DNS resolution is broken (if `1.1.1.1` succeeds) |
| `https://api.github.com/zen` | Same, via an independent provider |
| `https://neutron.opendock.com/` | The Opendock API specifically is blocked (if the others succeed) |

A `403`/`407` status or a TLS certificate error usually means an intercepting proxy or firewall.

Every incoming request is logged, so `docker logs <container>` shows whether ingress traffic arrives at all — useful when the status page won't load and you need to know if packets are even getting there.

## Configuration

| Env var | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | Listen port |
| `EGRESS_TARGETS` | the three targets above | Comma-separated URLs to probe instead |

Example — probe your own API instead of the defaults:

```sh
docker run --rm -p 8080:8080 -e EGRESS_TARGETS=https://api.example.com/health docker-sentinel
```

## Security notes

- Anyone who can reach the page can trigger the (fixed, operator-chosen) egress probes and read the diagnostic output. Keep it on **trusted internal networks** — except when the point is testing public reachability ([CLIENT-GUIDE.md](CLIENT-GUIDE.md)): then expose it only for the duration of the test and take it down afterwards.
- The image is built `FROM scratch` and runs as a non-root user: it contains a single static binary and a CA bundle — no shell, no package manager.
- The probes are plain HTTPS `GET`s; nothing is sent beyond the request itself, and nothing is collected.

## Development

```sh
go run .        # serve on :8080
go test ./...   # hermetic tests, no network needed
```

CI runs gofmt/vet/tests, builds the image, smoke-tests it, and publishes a multi-arch image to GHCR on pushes to `main` and `v*` tags.

## License

[MIT](LICENSE)
