# docker-sentinel

A single-purpose diagnostic container that clients run inside their private networks to test **ingress** (HTTP server on :8080) and **egress** (probes to public HTTPS endpoints). See README.md for user-facing docs.

## Design constraints

- Keep it SMALL and SIMPLE: one `main.go`, Go stdlib only, zero third-party dependencies. Resist adding features — this is a diagnostic probe, not a monitoring platform.
- The final image builds `FROM scratch`: the binary must stay fully static (`CGO_ENABLED=0`) and cannot rely on a shell, curl, or any OS files beyond the CA bundle the Dockerfile copies in. That's why the Docker HEALTHCHECK re-invokes the binary with `-check`.
- Clients run this unattended and screenshot/paste results back to us — favor clear log lines, actionable error strings, and self-explanatory JSON over cleverness.

## Layout

- `main.go` — the entire server: routing, egress probes, `-check` healthcheck mode
- `index.html` — status page, embedded into the binary via `go:embed`
- `main_test.go` — behavioral tests against the HTTP surface (hermetic, no real network)

## Commands

- `go test ./...` — run tests
- `go run .` — serve locally on :8080
- `docker build -t docker-sentinel .` — build the image
- `docker compose up` — build and run

## Releases

CI (`.github/workflows/ci.yml`) publishes a multi-arch (amd64/arm64) image to `ghcr.io/pollamin/docker-sentinel` on every push to `main` (`:latest`) and on `v*` tags (`:x.y.z`). Keep the `version` const in `main.go` in sync when tagging a release.
