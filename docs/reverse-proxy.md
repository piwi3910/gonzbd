# Reverse proxy, base path and trusted proxies

Gonzo speaks plain HTTP on one port. To reach it over HTTPS, or under a shared
host name, put a reverse proxy in front: that is the usual setup, and this page
covers what the proxy must do and what Gonzo must be told. Without a proxy,
Gonzo can get a Let's Encrypt certificate for itself (see
[Gonzo's own HTTPS](#gonzos-own-https-lets-encrypt)); it is off by default and
changes nothing for the proxy setup below.

## Checklist

1. Forward to `http://gonzo:8080` (the container port).
2. **Keep the original `Host` header.** State-changing browser requests (login,
   setup, saving settings, uploads from the UI) are accepted only when the
   `Origin` (or `Referer`) host equals the request's `Host`. A proxy that
   rewrites `Host` to the upstream name makes these requests fail with
   `403`, unless the public origin is listed in `GONZO_TRUSTED_ORIGINS`
   (for example `https://dl.example.com`).
3. Set `GONZO_PUBLIC_URL` (for example `https://dl.example.com`) if you use
   passkeys: without it a proxied request has no usable origin and passkey
   sign-in is reported unavailable ([users.md](users.md)).
4. Send `X-Forwarded-For` and `X-Forwarded-Proto`, and list the proxy in
   `GONZO_TRUSTED_PROXIES` (below).
5. If you serve Gonzo under a path, set `GONZO_BASE_URL` (below) and do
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

Gonzo believes `X-Forwarded-For` and `X-Forwarded-Proto` only when the TCP
peer is listed in `trusted_proxies` / `GONZO_TRUSTED_PROXIES`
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

To serve Gonzo under `https://example.org/gonzo/`:

```yaml
environment:
  GONZO_BASE_URL: /gonzo
```

`base_url` must be empty or start with `/` and not end with `/`. Everything
is then served below it: the UI at `/gonzo/`, the native API at
`/gonzo/api/v1/...`, the SABnzbd-compatible API at `/gonzo/api` and
`/gonzo/sabnzbd/api`, metrics at `/gonzo/metrics`. Gonzo does **not**
answer the API or the UI at the root any more, so the proxy must pass the
full path through unchanged (no `rewrite`, no trailing-slash path stripping).
The health probes are served at both `/healthz/...` and
`/gonzo/healthz/...`, so container health checks need no change.

Sonarr and Radarr use this value as their **URL Base** (`/gonzo`) in the
SABnzbd download client settings; see [sonarr-radarr.md](sonarr-radarr.md).
The `backup` command takes the base path in `-url`.

## Examples

These are starting points; adjust names and addresses. The nginx and Caddy
snippets were run in front of the Gonzo image with `GONZO_BASE_URL=/gonzo`
(health, UI, first-run setup POST and the SABnzbd `version` call all worked
through them, and the trusted-proxy client address reached the logs). The
Traefik labels were not run.

### nginx

```nginx
location /gonzo/ {
    proxy_pass http://gonzo:8080;          # no URI part: the path passes unchanged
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
`GONZO_BASE_URL` empty.

### Caddy

```caddyfile
example.org {
    reverse_proxy /gonzo/* gonzo:8080 {
        flush_interval -1
    }
}
```

Caddy keeps `Host`, adds the forwarded headers and handles TLS certificates.
Set `GONZO_TRUSTED_PROXIES` to the Caddy container's network.

### Traefik

```yaml
labels:
  - traefik.http.routers.gonzo.rule=Host(`example.org`) && PathPrefix(`/gonzo`)
  - traefik.http.routers.gonzo.tls=true
  - traefik.http.services.gonzo.loadbalancer.server.port=8080
```

Do not add a `StripPrefix` middleware.

## Troubleshooting

| Symptom                                            | Likely cause                                                                                             |
| -------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| Login or saving settings fails with 403            | Proxy changed `Host`, or the page is reached under a different host name than the one the proxy forwards |
| UI loads but assets or API calls 404 under a path  | `GONZO_BASE_URL` not set, or the proxy strips the prefix                                                 |
| Live updates stall, queue refreshes only on reload | Proxy buffers or times out `/api/v1/events`                                                              |
| Logs show the proxy's address for every client     | Proxy not in `GONZO_TRUSTED_PROXIES`                                                                     |
| Sonarr/Radarr test fails with "API key incorrect"  | Wrong key scope: use the main key, not the NZB-only key                                                  |

## Gonzo's own HTTPS (Let's Encrypt)

For a host without a reverse proxy, Gonzo can serve HTTPS itself with a
certificate from an ACME authority such as Let's Encrypt. It is **off by
default**; while it is off Gonzo opens no other port and never contacts a
certificate authority. The reverse proxy above stays the better choice when you
already run one or share the host name.

In the web app it is the section **HTTPS certificate** under Settings, Network.
It is off by default and shows the names, issuer and expiry of the certificate
once there is one, and why the last attempt failed. Turning it on asks first: the
confirmation links the authority's terms of service (Let's Encrypt's for the
`production` and `staging` directories), needs the terms accepted, and suggests
staging as the first try. The same settings are available through
`PUT /api/v1/settings/network/acme` (see the [API reference](api-reference.md)):

| Field                                                                                       | Meaning                                                                                                    |
| ------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `enabled`                                                                                   | Off until set.                                                                                             |
| `domains`                                                                                   | The host names on the one certificate. No IP addresses; a wildcard such as `*.example.com` needs `dns-01`. |
| `email`                                                                                     | Optional; where the authority sends expiry notices.                                                        |
| `directory`                                                                                 | `production` (default), `staging` or the URL of another ACME directory.                                    |
| `accept_terms`                                                                              | Must be `true` to turn it on: you accept the authority's terms of service.                                 |
| `https_listen`                                                                              | Where HTTPS is served, default `:8443`. Map public port 443 to it.                                         |
| `challenge_listen`                                                                          | Optional extra address for the HTTP-01 challenge (for example `:80`); empty uses the main listener only.   |
| `challenge`                                                                                 | `http-01` (default) or `dns-01`, see below.                                                                |
| `dns_provider`, `dns_zone`, `dns_server`, `dns_key_name`, `dns_key_algorithm`, `dns_secret` | The DNS-01 settings, see below.                                                                            |

Turning it on without `accept_terms` or a domain answers 400.

**Ports.** The authority proves you control the name by fetching
`http://<domain>/.well-known/acme-challenge/<token>` on **port 80**. The main
listener answers that path (ahead of sign-in) while the setting is on, so the
simplest mapping is public port 80 to Gonzo's HTTP port and public port 443 to
`https_listen`. A container that runs as a normal user cannot bind ports below
1024 itself; map them in Docker or the router instead. Plain HTTP stays
available on the main port: Gonzo does not redirect it.

**DNS-01 (no inbound port).** Behind NAT, or for a wildcard name, set
`challenge` to `dns-01`. Gonzo then proves the name by creating a TXT record at
`_acme-challenge.<name>` in your DNS zone, waits about 20 seconds for it to
spread, asks the authority to check it and removes the record again, after
success and after failure. Nothing needs to reach Gonzo from the internet, so
the port 80 mapping above is not needed (`challenge_listen` is ignored). The
list of providers is short on purpose, and there are no command hooks:

| `dns_provider` | Settings                                                                                                                                                                                                                                                                                                          |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cloudflare`   | `dns_secret` is an API token with the permission Zone, DNS, Edit for the zone (add Zone, Zone, Read to let Gonzo find the zone; or name it in `dns_zone`).                                                                                                                                                        |
| `rfc2136`      | A name server that takes signed dynamic updates (BIND, Knot, PowerDNS): `dns_server` (`host` or `host:port`, default port 53, over TCP), `dns_zone` (the zone to update), `dns_key_name`, `dns_key_algorithm` (`hmac-sha256` by default, `hmac-sha384`, `hmac-sha512`) and `dns_secret` (the base64 TSIG secret). |

Names that are CNAMEs to another zone (delegation of `_acme-challenge`) are not
followed: the zone you name must hold the record. A certificate for
`example.com` and `*.example.com` needs two TXT records at the same name, which
Gonzo makes one after the other and removes one by one. A wrong token or a
refused update is reported as the failure `dns_provider_failed` with the
provider, the step and the provider's status; the credential is never in it.

**The credential is a secret.** `dns_secret` is stored apart from the rest of
the setting, shown as `********` by the API (sending the mask back keeps it, an
empty value removes it), masked in logs and diagnostics, and in a backup only
in its encrypted entry (the instance backup key or the passphrase), like the
passwords of news servers. Masking is not encryption: the value is stored in
the database as it is.

**Try staging first.** Let's Encrypt limits failed validations and
certificates per name. Set `directory` to `staging` until the certificate is
issued, then switch to `production`; the two keep separate accounts and
certificates, and a staging certificate is not trusted by browsers.

**Renewal.** The certificate is requested ahead of time (never from a TLS
handshake) and renewed from 30 days before it expires. After a failed attempt
Gonzo waits 15 minutes before the next one, doubling to at most 12 hours (the
`Retry-After` of a rate limit is honoured), and the wait survives a restart.
Every failed attempt raises one Activity entry with the reason; a certificate
that cannot be renewed keeps being served until it expires.

**Files.** The account key, the certificate and its key are files under
`<state dir>/acme` (`/config/acme` in the container), readable by their owner
only; Gonzo writes nothing else for this, so the root filesystem can stay
read-only. They are not part of backups and never appear in logs or the API:
after a restore the certificate is requested again. If you use the HTTPS
address, set `GONZO_PUBLIC_URL` (for passkeys) to it.
