// Fixtures for the General, Network and proxy and About panes (GONZBD-154),
// used by mock.ts. State lives in the closure so a saved value reads back.

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

export function createInstanceMock() {
  const general = {
    instance_name: "Gonzo",
    time_zone: "Europe/Brussels",
    chosen_time_zone: "Europe/Brussels",
    use_host: false,
    host_time_zone: "America/New_York",
    base_url: "",
    base_url_running: "",
    base_url_provisioned: false,
    restart_required: false,
  };
  const network = {
    trusted_proxies: ["172.16.0.0/12", "192.168.1.5"],
    public_url: "https://dl.example.com",
    outbound_proxy: "http://bob:********@proxy.lan:3128",
    news_proxy: "socks5://sam:********@news-proxy.lan:1080",
    listen: ":8080",
    running: {
      trusted_proxies: ["172.16.0.0/12", "192.168.1.5"],
      public_url: "https://dl.example.com",
    },
    provisioned: [] as string[],
    restart_required: false,
  };
  const updates = {
    enabled: false,
    newer: false,
    ok: false,
  } as Record<string, unknown>;
  const about = {
    version: "1.2.0",
    commit: "0f3c9a1b7d2e4c58a6b19d03e7f2a4c1b8e5d6f7",
    build_date: "2026-12-10T09:30:00Z",
    go_version: "go1.27.2",
    os: "linux",
    arch: "amd64",
    licences: [
      {
        name: "SQLite (through go-sqlite3)",
        licence: "Public domain; go-sqlite3 is MIT",
      },
      { name: "golang.org/x/crypto", licence: "BSD-3-Clause" },
      { name: "golang.org/x/sys", licence: "BSD-3-Clause" },
      { name: "gopkg.in/yaml.v3", licence: "MIT and Apache-2.0" },
      {
        name: "rapidyenc",
        licence: "Public domain (CC0)",
        note: "yEnc decoding",
      },
      {
        name: "ParPar GF(2^16) kernels",
        licence: "Public domain (CC0)",
        note: "PAR2 repair",
      },
      {
        name: "UnRAR",
        licence: "UnRAR licence (freeware)",
        note: "RAR extraction; may not be used to create RAR archives",
      },
      {
        name: "React and React DOM",
        licence: "MIT",
        note: "the web interface",
      },
    ],
  };

  // Traffic marking (GONZBD-258): off by default; once on, usenet shows as marked
  // and the web class as refused by the system, so both states are drawn.
  const dscp = {
    enabled: false,
    classes: { usenet: "CS1", download: "CS1", api: "", web: "" } as Record<
      string,
      string
    >,
  };
  const dscpView = () => ({
    enabled: dscp.enabled,
    classes: ["usenet", "download", "api", "web"].map((k) => {
      const d = dscp.classes[k] ?? "";
      const on = dscp.enabled && d !== "";
      const refused = on && k === "web";
      return {
        class: k,
        dscp: d,
        value: d === "" ? -1 : 8,
        on,
        effect: !on
          ? "off"
          : refused
            ? "refused"
            : k === "usenet"
              ? "ok"
              : "pending",
        error: refused ? "operation not permitted" : undefined,
        marked: on && !refused && k === "usenet" ? 7 : 0,
        refused: refused ? 2 : 0,
      };
    }),
  });

  // HTTPS certificate (GONZBD-352): off by default; once on it reads back as a certificate in place.
  const ZERO = "0001-01-01T00:00:00Z";
  const acme = {
    enabled: false,
    domains: [] as string[],
    email: "",
    directory: "production",
    accept_terms: false,
    https_listen: ":8443",
    challenge_listen: "",
    challenge: "http-01",
    dns_provider: "",
    dns_zone: "",
    dns_server: "",
    dns_key_name: "",
    dns_key_algorithm: "",
    dns_secret: "",
    directory_url: "https://acme-v02.api.letsencrypt.org/directory",
  };
  const acmeView = () => ({
    ...acme,
    status: acme.enabled
      ? {
          state: "ready",
          domains: acme.domains,
          issuer: "Example CA R3",
          not_after: "2027-03-01T12:00:00Z",
          renew_at: "2027-01-30T12:00:00Z",
          next_attempt: ZERO,
          failures: 0,
        }
      : {
          state: "off",
          domains: [],
          not_after: ZERO,
          renew_at: ZERO,
          next_attempt: ZERO,
          failures: 0,
        },
  });

  return (
    method: string,
    path: string,
    postData: string | null,
  ): Reply | null => {
    if (!path.startsWith("/api/v1/settings/") && path !== "/api/v1/about")
      return null;
    const body = postData
      ? (JSON.parse(postData) as Record<string, unknown>)
      : {};
    switch (`${method} ${path}`) {
      case "GET /api/v1/settings/general":
        return ok(general);
      case "PUT /api/v1/settings/general": {
        Object.assign(general, body);
        if (typeof body.time_zone === "string")
          general.chosen_time_zone = body.time_zone;
        general.time_zone = general.use_host
          ? general.host_time_zone
          : general.chosen_time_zone;
        general.restart_required =
          general.base_url !== general.base_url_running;
        return ok(general);
      }
      case "GET /api/v1/settings/network":
        return ok(network);
      case "PUT /api/v1/settings/network": {
        Object.assign(network, body);
        network.restart_required =
          network.public_url !== network.running.public_url ||
          network.trusted_proxies.join() !==
            network.running.trusted_proxies.join();
        return ok(network);
      }
      case "GET /api/v1/settings/network/dscp":
        return ok(dscpView());
      case "PUT /api/v1/settings/network/dscp": {
        if (typeof body.enabled === "boolean") dscp.enabled = body.enabled;
        Object.assign(dscp.classes, body.classes ?? {});
        return ok(dscpView());
      }
      case "GET /api/v1/settings/network/acme":
        return ok(acmeView());
      case "PUT /api/v1/settings/network/acme": {
        const next = { ...acme, ...body } as typeof acme;
        if (next.enabled && !next.accept_terms)
          return ok(
            {
              error: "terms of service not accepted",
              field: "accept_terms",
              reason: "terms_not_accepted",
            },
            400,
          );
        if (next.enabled && next.domains.length === 0)
          return ok(
            { error: "no domain", field: "domains", reason: "no_domain" },
            400,
          );
        Object.assign(acme, next);
        if (
          typeof body.dns_secret === "string" &&
          body.dns_secret !== "********"
        )
          acme.dns_secret = body.dns_secret === "" ? "" : "********";
        return ok(acmeView());
      }
      case "GET /api/v1/about":
        return ok({ ...about, updates });
      case "PUT /api/v1/settings/updates": {
        Object.assign(updates, body);
        if (body.enabled) {
          Object.assign(updates, {
            latest: "1.4.0",
            url: "https://example.test/releases/tag/v1.4.0",
            newer: true,
            checked_at: new Date().toISOString(),
            ok: true,
          });
        } else {
          updates.newer = false;
        }
        return ok(updates);
      }
    }
    return null;
  };
}
