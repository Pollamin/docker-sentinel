FROM golang:1.26-alpine AS build
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /sentinel

# scratch keeps the image tiny and the attack surface at zero: no shell,
# no package manager, nothing but the static binary and the CA bundle.
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /sentinel /sentinel
USER 65534:65534
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=15s --start-period=5s CMD ["/sentinel", "-check"]
ENTRYPOINT ["/sentinel"]
