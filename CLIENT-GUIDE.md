# Public reachability check — 10-minute guide

We'd like to confirm that a service running inside your network can be reached **from the public internet**. This container is a stand-in for the real service: expose it the same way you plan to expose the real thing, and we'll test from our side. It's a single ~7 MB open-source container ([source](https://github.com/Pollamin/docker-sentinel)) that serves a status page and collects nothing.

## What you need

- A machine inside the network with Docker installed.
- The ability to route public traffic to that machine (a firewall/NAT rule, or your load balancer / reverse proxy).

## 1. Start it

```sh
docker run -d --name sentinel -p 8080:8080 ghcr.io/pollamin/docker-sentinel:latest
```

If this command fails to download the image, that's useful information by itself — send us the error message.

Sanity check before going further: `http://<docker-machine-ip>:8080` should load from inside your network.

## 2. Expose it to the internet

Route the public address and port the **real service** will use to this machine's port 8080:

- **If you have a load balancer or reverse proxy** (whatever will terminate HTTPS for the real service): add `<docker-machine-ip>:8080` as its backend. This is the best test — it exercises the exact path production traffic will take.
- **Otherwise**: add a firewall/NAT rule forwarding `<public-ip>:<port>` → `<docker-machine-ip>:8080`.

> Note: the container itself speaks plain HTTP only. Pointing it at port 443 does **not** make it HTTPS — if the test needs to be `https://`, TLS must be terminated by your load balancer/proxy in front of it.

## 3. Send us the public URL

Tell us the public URL to hit, e.g. `https://sentinel.example.com/` or `http://203.0.113.7:8080/`, and we'll test from outside. To self-check first, open it from a phone on cellular data (Wi-Fi off).

The page loading means ingress works; it also runs outbound-connectivity checks automatically and shows those results on the same page.

## 4. If we can't reach it

Run this on the Docker machine and send us the output:

```sh
docker logs sentinel
```

Every incoming request is logged, so this tells us whether our traffic is reaching the container at all or being blocked before it gets there.

## 5. Tear down when we're done

This is a diagnostic, not something to leave exposed. Once we confirm the results:

```sh
docker rm -f sentinel
```

…and remove the firewall/LB rule you added.

That's it — thank you!
