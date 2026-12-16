# Reverse proxy, base path and trusted proxies

gonzbd speaks plain HTTP on one port and has no TLS of its own. To reach it
over HTTPS, or under a shared host name, put a reverse proxy in front. This
page covers what the proxy must do and what gonzbd must be told.

## Checklist

1. Forward to `http://gonzbd:8080` (the container port).
2. **Keep the original `Host` header.** State-changing browser requests (login,
   setup, saving settings, uploads from the UI) are accepted only when the
   `Origin` (or `Referer`) host equals the request's `Host`. A proxy that
   rewrites `Host` to the upstream name makes these requests fail with
   `403`, unless the public origin is listed in `GONZBD_TRUSTED_ORIGINS`
   (for example `https://dl.example.com`).
3. Set `GONZBD_PUBLIC_URL` (for example `https://dl.example.com`) if you use
   passkeys: without it a proxied request has no usable origin and passkey
   sign-in is reported unavailable ([users.md](users.md)).
4. Send `X-Forwarded-For` and `X-Forwarded-Proto`, and list the proxy in
   `GONZBD_TRUSTED_PROXIES` (below).
5. If you serve gonzbd under a path, set `GONZBD_BASE_URL` (below) and do
   **not** strip the prefix in the proxy.
6. Do not buffer, and do not time out, the live-update stream
   `GET /api/v1/events` (Server-Sent Events). A buffering proxy makes the UI
   look frozen until the stream is closed.
7. Allow request bodies large enough for NZB uploads and for a SABnzbd
   config import (a few MiB is plenty; nginx's default 1 MiB can be too
   small for large NZBs).
8. Keep `/healthz/*` reachable for your monitoring if it goes through the
   proxy; the probes need no authentication. `/metrics` needs a key with the
   `metrics` scope or the main API key, unless the request comes from the
   trusted network (see [metrics.md](metrics.md)).
9. Pass `Range` requests and the `Authorization` header through unchanged: the
   stream endpoints (`/api/v1/jobs/{id}/stream/file`, see
   [streaming.md](streaming.md)) answer byte ranges, and the MCP endpoint
   (`POST /mcp`, see [mcp.md](mcp.md)) takes a Bearer key.

The base URL, the public URL and the trusted proxies can also be saved in
Settings (General, and Network and proxy). They are read before the listener
starts, so a change needs a restart, and a value set by the environment or the
config file is read-only there (see [configuration.md](configuration.md)).

## Trusted proxies

gonzbd believes `X-Forwarded-For` and `X-Forwarded-Proto` only when the TCP
peer is listed in `trusted_proxies` / `GONZBD_TRUSTED_PROXIES`
(comma-separated CIDRs or bare IPs, for example
`172.16.0.0/12,10.0.0.5`). For every other peer the headers are ignored, so a
client cannot forge them.

What the trusted headers change:

- the client address in request logs and in the **login rate limit** (without
  it, every user looks like the proxy's address and one bad actor can lock
  everybody out);
- whether a request counts as HTTPS: with `X-Forwarded-Proto: https` the
  session cookie is set with the `Secure` attribute.

`X-Forwarded-For` is read from the right: the first address that is not
itself a trusted proxy is the client. With nothing configured, no proxy is
trusted: that is safe, only less informative.

On a Docker network, find your proxy's range with
`docker network inspect <network>` (compose default networks are in
`172.16.0.0/12`) and use the narrowest range that covers it.

## Base path

To serve gonzbd under `https://example.org/gonzbd/`:

```yaml
environment:
  GONZBD_BASE_URL: /gonzbd
```

`base_url` must be empty or start with `/` and not end with `/`. Everything
is then served below it: the UI at `/gonzbd/`, the native API at
`/gonzbd/api/v1/...`, the SABnzbd-compatible API at `/gonzbd/api` and
`/gonzbd/sabnzbd/api`, metrics at `/gonzbd/metrics`. gonzbd does **not**
answer the API or the UI at the root any more, so the proxy must pass the
full path through unchanged (no `rewrite`, no trailing-slash path stripping).
The health probes are served at both `/healthz/...` and
`/gonzbd/healthz/...`, so container health checks need no change.

Sonarr and Radarr use this value as their **URL Base** (`/gonzbd`) in the
SABnzbd download client settings; see [sonarr-radarr.md](sonarr-radarr.md).
The `backup` command takes the base path in `-url`.

## Examples

These are starting points; adjust names and addresses. The nginx and Caddy
snippets were run in front of the gonzbd image with `GONZBD_BASE_URL=/gonzbd`
(health, UI, first-run setup POST and the SABnzbd `version` call all worked
through them, and the trusted-proxy client address reached the logs). The
Traefik labels were not run.

### nginx

```nginx
location /gonzbd/ {
    proxy_pass http://gonzbd:8080;          # no URI part: the path passes unchanged
    proxy_set_header Host $http_host;       # keep the original Host
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_http_version 1.1;
    proxy_buffering off;                    # live-update stream
    proxy_read_timeout 1h;
    client_max_body_size 64m;
}
```

Without a base path use `location / { ... }` the same way and leave
`GONZBD_BASE_URL` empty.

### Caddy

```caddyfile
example.org {
    reverse_proxy /gonzbd/* gonzbd:8080 {
        flush_interval -1
    }
}
```

Caddy keeps `Host`, adds the forwarded headers and handles TLS certificates.
Set `GONZBD_TRUSTED_PROXIES` to the Caddy container's network.

### Traefik

```yaml
labels:
  - traefik.http.routers.gonzbd.rule=Host(`example.org`) && PathPrefix(`/gonzbd`)
  - traefik.http.routers.gonzbd.tls=true
  - traefik.http.services.gonzbd.loadbalancer.server.port=8080
```

Do not add a `StripPrefix` middleware.

## Troubleshooting

| Symptom                                            | Likely cause                                                                                             |
| -------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| Login or saving settings fails with 403            | Proxy changed `Host`, or the page is reached under a different host name than the one the proxy forwards |
| UI loads but assets or API calls 404 under a path  | `GONZBD_BASE_URL` not set, or the proxy strips the prefix                                                |
| Live updates stall, queue refreshes only on reload | Proxy buffers or times out `/api/v1/events`                                                              |
| Logs show the proxy's address for every client     | Proxy not in `GONZBD_TRUSTED_PROXIES`                                                                    |
| Sonarr/Radarr test fails with "API key incorrect"  | Wrong key scope: use the main key, not the NZB-only key                                                  |
