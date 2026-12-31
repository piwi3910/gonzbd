import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { DEFAULT_PREFS, PrefsContext } from "../prefs/prefs.tsx";
import { Settings } from "./Settings.tsx";
import { FailHopelessSection, PropagationSection } from "./UsenetSections.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

function setup(
  props: Parameters<typeof Settings>[0] = {},
  extra: Record<string, unknown> = {},
) {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings {...props} />);
  return api;
}

/** The two settings of the Usenet page that were in the Downloads pane (GONZBD-279). */
function setupUsenetSections(extra: Record<string, unknown> = {}) {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(
    <>
      <PropagationSection push={vi.fn()} />
      <FailHopelessSection push={vi.fn()} />
    </>,
  );
  return api;
}

describe("Settings layout", () => {
  // A pane missing from the navigation would be unreachable.
  it("lists the groups and panes of the v2 design and opens on General", async () => {
    setup();
    const nav = screen.getByRole("navigation", { name: "Settings" });
    for (const group of ["Core", "Connect", "Security", "System"])
      expect(within(nav).getByText(group)).toBeTruthy();
    const labels = [
      "General",
      "Protocols",
      "Storage and categories",
      "Post-processing",
      "Sonarr and Radarr",
      "Notifications and webhooks",
      "Plugins",
      "RSS feeds",
      "Users",
      "Network and proxy",
      "Backup and import",
      "About and updates",
    ];
    for (const label of labels)
      expect(within(nav).getByRole("button", { name: label })).toBeTruthy();
    // The panes the design merged are no entries of their own any more.
    for (const gone of [
      "Downloads",
      "Appearance",
      "Metrics",
      "Watched folder",
      "Phone and desktop app",
    ])
      expect(within(nav).queryByRole("button", { name: gone })).toBeNull();
    expect(
      within(nav)
        .getByRole("button", { name: "General" })
        .getAttribute("aria-current"),
    ).toBe("page");
    expect(screen.queryByRole("heading", { name: "Reset" })).toBeNull();
  });

  // An old address lands on the pane that took the page over, at its section.
  it("opens the section an old pane address named, and the whole pane from its own entry", async () => {
    setup({ route: "settings", param: "storage/sorting" });
    await waitFor(() =>
      expect(document.querySelector("#pane-sorting")).not.toBeNull(),
    );
    expect(document.querySelector("#pane-storage")).toBeNull();
    cleanup();
    setup({ route: "settings", param: "storage" });
    await waitFor(() =>
      expect(document.querySelector("#pane-storage")).not.toBeNull(),
    );
    expect(document.querySelector("#pane-sorting")).not.toBeNull();
    expect(document.querySelector("#pane-watch")).not.toBeNull();
  });

  // The route decides the pane, so deep links and the old routes keep working.
  it("shows the pane its route names", async () => {
    setup({ route: "settings", param: "downloads" });
    expect(
      await screen.findByRole("heading", { name: "Bandwidth limit" }),
    ).toBeTruthy();
    cleanup();
    setup({ route: "settings-backup" });
    expect(
      await screen.findByRole("heading", { name: "Backups" }),
    ).toBeTruthy();
  });

  it("navigates with the hash and has no Scheduling entry (the Scheduler is its own screen)", async () => {
    setup();
    const nav = screen.getByRole("navigation", { name: "Settings" });
    await userEvent.click(
      within(nav).getByRole("button", { name: "Protocols" }),
    );
    expect(window.location.hash).toBe("#/settings/protocols");
    expect(
      within(nav).queryByRole("button", { name: "Scheduling" }),
    ).toBeNull();
  });

  it("has the notification channels on their own pane", async () => {
    setup({ route: "settings", param: "notifications" });
    expect(
      await screen.findByRole("heading", { name: "Notifications" }),
    ).toBeTruthy();
    expect(
      screen.queryByText("Notification channels are not available yet"),
    ).toBeNull();
  });

  it("opens the import page from the header", async () => {
    setup();
    await userEvent.click(
      screen.getByRole("button", { name: "Import sabnzbd.ini" }),
    );
    expect(window.location.hash).toBe("#/import");
  });

  it("makes a backup from the header and says so", async () => {
    const api = setup(
      {},
      {
        "POST /api/v1/backups": {
          name: "gonzo-manual.tar.gz",
          kind: "manual",
        },
      },
    );
    await userEvent.click(screen.getByRole("button", { name: "Back up now" }));
    expect(await screen.findByText("Backup made")).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/backups",
      ),
    ).toBe(true);
  });

  it("explains a failed backup", async () => {
    setup(
      {},
      {
        "POST /api/v1/backups": () =>
          new Response(JSON.stringify({ error: "disk full" }), { status: 500 }),
      },
    );
    await userEvent.click(screen.getByRole("button", { name: "Back up now" }));
    expect(await screen.findByText("The backup failed")).toBeTruthy();
    expect(screen.getByText("disk full")).toBeTruthy();
  });
});

const general = {
  instance_name: "gonzo",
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
  trusted_proxies: ["10.0.0.0/8"],
  public_url: "",
  outbound_proxy: "",
  news_proxy: "",
  dns_servers: [],
  dns_status: [],
  ipv6: "enabled",
  listen: ":8080",
  running: { trusted_proxies: ["10.0.0.0/8"], public_url: "" },
  provisioned: [],
  restart_required: false,
};
const about = {
  version: "1.2.0",
  commit: "abc1234",
  build_date: "2026-12-01T10:00:00Z",
  go_version: "go1.27.2",
  os: "linux",
  arch: "amd64",
  licences: [
    {
      name: "UnRAR",
      licence: "UnRAR licence (freeware)",
      note: "RAR extraction",
    },
    { name: "React and React DOM", licence: "MIT" },
  ],
  updates: { enabled: false, newer: false, ok: false },
  geo: {
    available: true,
    source: "DB-IP",
    source_url: "https://db-ip.com",
    licence: "CC BY 4.0",
    built: "2026-12",
  },
};
const body = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(
      api.calls.find((c) => c.method === method && c.path === path)?.body ??
        "null",
    ),
  );
const refusal = (field: string, detail: string) => () =>
  new Response(JSON.stringify({ error: "invalid value", detail, field }), {
    status: 400,
  });

describe("General pane", () => {
  // GONZBD-313: the switch shows the stored default and saves a change.
  // Fails if the switch ignores the stored value or the save leaves the field out.
  it("shows and saves the start paused default", async () => {
    const api = setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": {
          ...general,
          start_paused_default: true,
        },
        "PUT /api/v1/settings/general": {
          ...general,
          start_paused_default: false,
        },
      },
    );
    const sw = (await screen.findByLabelText(
      "Start new downloads paused",
    )) as HTMLInputElement;
    await waitFor(() => expect(sw.checked).toBe(true));
    await userEvent.click(sw);
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    await waitFor(() =>
      expect(
        body(api, "PUT", "/api/v1/settings/general").start_paused_default,
      ).toBe(false),
    );
  });

  // GONZBD-342: the switch shows the stored value and saves a change.
  // Fails if the switch ignores the stored value or the save leaves the field out.
  it("shows and saves allow unsigned plugins", async () => {
    const api = setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": {
          ...general,
          allow_unsigned_plugins: false,
        },
        "PUT /api/v1/settings/general": {
          ...general,
          allow_unsigned_plugins: true,
        },
      },
    );
    const sw = (await screen.findByLabelText(
      "Allow unsigned plugins",
    )) as HTMLInputElement;
    await waitFor(() => expect(sw.checked).toBe(false));
    await userEvent.click(sw);
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    await waitFor(() =>
      expect(
        body(api, "PUT", "/api/v1/settings/general").allow_unsigned_plugins,
      ).toBe(true),
    );
  });

  // The time zone is the scheduler's own; the General endpoint owns it for the pane.
  it("saves the instance name, time zone and base URL", async () => {
    const api = setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": general,
        "PUT /api/v1/settings/general": {
          ...general,
          instance_name: "Basement",
          base_url: "/gonzo",
          restart_required: true,
        },
      },
    );
    const name = await screen.findByLabelText("Instance name");
    await waitFor(() => expect((name as HTMLInputElement).value).toBe("gonzo"));
    expect((screen.getByLabelText("Time zone") as HTMLInputElement).value).toBe(
      "Europe/Brussels",
    );
    await userEvent.clear(name);
    await userEvent.type(name, "Basement");
    await userEvent.click(screen.getByLabelText("Time zone"));
    await userEvent.type(screen.getByLabelText("Time zone"), "tokyo");
    await userEvent.click(screen.getByRole("option", { name: "Asia/Tokyo" }));
    await userEvent.type(screen.getByLabelText("Base URL"), "/gonzo");
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/settings/general")).toEqual({
        instance_name: "Basement",
        time_zone: "Asia/Tokyo",
        use_host: false,
        start_paused_default: false,
        allow_unsigned_plugins: false,
        base_url: "/gonzo",
      }),
    );
    // A setting that only applies at the next start says so.
    expect(
      await screen.findByText("Restart Gonzo to apply the base URL"),
    ).toBeTruthy();
  });

  // Fails if the switch is ignored: the picker stays editable, the host zone is
  // not shown, or the save does not carry use_host.
  it("follows the host's time zone while the switch is on", async () => {
    const api = setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": general,
        "PUT /api/v1/settings/general": {
          ...general,
          use_host: true,
          time_zone: "America/New_York",
        },
      },
    );
    const zone = (await screen.findByLabelText(
      "Time zone",
    )) as HTMLInputElement;
    await waitFor(() => expect(zone.value).toBe("Europe/Brussels"));
    expect(zone.disabled).toBe(false);
    const sw = screen.getByRole("switch", {
      name: "Use the container's host time zone",
    });
    await userEvent.click(sw);
    expect(zone.disabled).toBe(true);
    expect(zone.value).toBe("America/New_York");
    expect(screen.getByRole("timer").textContent).toMatch(/E[SD]T|GMT-[45]/);
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/settings/general")).toMatchObject({
        use_host: true,
        time_zone: "Europe/Brussels",
      }),
    );
    // Off again: the zone chosen by hand comes back.
    await userEvent.click(sw);
    expect(zone.disabled).toBe(false);
    expect(zone.value).toBe("Europe/Brussels");
  });

  it("shows what the server refuses next to the field", async () => {
    setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": general,
        "PUT /api/v1/settings/general": refusal(
          "base_url",
          "must start with /",
        ),
      },
    );
    await screen.findByLabelText("Instance name");
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    expect(await screen.findByText(/must start with \//)).toBeTruthy();
  });

  it("does not offer a base URL that the environment sets", async () => {
    setup(
      { route: "settings", param: "general" },
      {
        "GET /api/v1/settings/general": {
          ...general,
          base_url: "/env",
          base_url_running: "/env",
          base_url_provisioned: true,
        },
      },
    );
    const base = await screen.findByLabelText("Base URL");
    await waitFor(() => expect((base as HTMLInputElement).value).toBe("/env"));
    expect((base as HTMLInputElement).disabled).toBe(true);
  });
});

describe("Network and proxy pane", () => {
  it("saves the trusted proxies and public URL, and says they need a restart", async () => {
    const api = setup(
      { route: "settings", param: "network" },
      {
        "GET /api/v1/settings/network": network,
        "PUT /api/v1/settings/network": {
          ...network,
          trusted_proxies: ["10.0.0.0/8", "192.168.1.5"],
          public_url: "https://dl.example.com",
          restart_required: true,
        },
      },
    );
    const proxies = await screen.findByLabelText("Trusted proxies");
    await waitFor(() =>
      expect((proxies as HTMLTextAreaElement).value).toBe("10.0.0.0/8"),
    );
    expect(screen.getByText("Applies after Gonzo restarts")).toBeTruthy();
    await userEvent.type(proxies, "{Enter}192.168.1.5");
    await userEvent.type(
      screen.getByLabelText("Public URL"),
      "https://dl.example.com",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save reverse proxy settings" }),
    );
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/settings/network")).toEqual({
        trusted_proxies: ["10.0.0.0/8", "192.168.1.5"],
        public_url: "https://dl.example.com",
      }),
    );
    expect(
      await screen.findByText("Restart Gonzo to apply these settings"),
    ).toBeTruthy();
  });

  it("saves the outbound proxy on its own and names a refused address", async () => {
    let refuse = true;
    const api = setup(
      { route: "settings", param: "network" },
      {
        "GET /api/v1/settings/network": network,
        "PUT /api/v1/settings/network": () => {
          if (!refuse)
            return { ...network, outbound_proxy: "http://p.lan:3128" };
          refuse = false;
          return refusal("outbound_proxy", "use a proxy address")();
        },
      },
    );
    const input = await screen.findByLabelText("Web requests proxy");
    await userEvent.type(input, "p.lan:3128");
    await userEvent.click(
      screen.getByRole("button", { name: "Save web requests proxy" }),
    );
    expect(await screen.findByText(/use a proxy address/)).toBeTruthy();
    await userEvent.clear(input);
    await userEvent.type(input, "http://p.lan:3128");
    await userEvent.click(
      screen.getByRole("button", { name: "Save web requests proxy" }),
    );
    expect(await screen.findByText("Web requests proxy saved")).toBeTruthy();
    const puts = api.calls.filter(
      (c) => c.method === "PUT" && c.path === "/api/v1/settings/network",
    );
    expect(puts.length).toBe(2);
    expect(JSON.parse(String(puts[1]?.body))).toEqual({
      outbound_proxy: "http://p.lan:3128",
    });
  });

  it("saves the news server proxy separately from the web requests proxy", async () => {
    const api = setup(
      { route: "settings", param: "network" },
      {
        "GET /api/v1/settings/network": network,
        "PUT /api/v1/settings/network": {
          ...network,
          news_proxy: "socks5://p.lan:1080",
        },
      },
    );
    const input = await screen.findByLabelText("News server proxy");
    await userEvent.type(input, "socks5://p.lan:1080");
    await userEvent.click(
      screen.getByRole("button", { name: "Save news server proxy" }),
    );
    expect(await screen.findByText("News server proxy saved")).toBeTruthy();
    const put = api.calls.find((c) => c.method === "PUT");
    expect(JSON.parse(String(put?.body))).toEqual({
      news_proxy: "socks5://p.lan:1080",
    });
  });

  it("locks the values the environment sets", async () => {
    setup(
      { route: "settings", param: "network" },
      {
        "GET /api/v1/settings/network": {
          ...network,
          public_url: "https://env.example.com",
          provisioned: ["public_url"],
        },
      },
    );
    const url = await screen.findByLabelText("Public URL");
    await waitFor(() =>
      expect((url as HTMLInputElement).value).toBe("https://env.example.com"),
    );
    expect((url as HTMLInputElement).disabled).toBe(true);
    expect(
      (screen.getByLabelText("Trusted proxies") as HTMLTextAreaElement)
        .disabled,
    ).toBe(false);
  });
});

describe("Appearance pane", () => {
  // The pane edits the signed-in user's own preferences, not a global setting.
  it("saves theme and density to the user's preferences", async () => {
    const save = vi.fn(() => Promise.resolve());
    vi.stubGlobal("fetch", mockApi(baseRoutes()).fetch);
    render(
      <PrefsContext.Provider
        value={{ prefs: DEFAULT_PREFS, loaded: true, save }}
      >
        <Settings route="settings" param="appearance" />
      </PrefsContext.Provider>,
    );
    const theme = await screen.findByRole("radiogroup", { name: "Theme" });
    expect(
      within(theme)
        .getByRole("radio", { name: "System" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    await userEvent.click(within(theme).getByRole("radio", { name: "Dark" }));
    await userEvent.click(
      within(screen.getByRole("radiogroup", { name: "Density" })).getByRole(
        "radio",
        { name: "Compact" },
      ),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save appearance" }),
    );
    await waitFor(() =>
      expect(save).toHaveBeenCalledWith({
        theme: "dark",
        density: "compact",
        show_resources: true,
        show_torrent_files: true,
      }),
    );
    expect(await screen.findByText("Appearance saved")).toBeTruthy();
    // The speed units moved to General.
    expect(
      screen.queryByRole("radiogroup", { name: "Speed units" }),
    ).toBeNull();
  });
});

describe("General pane speed units", () => {
  // A per-user preference on a pane of server settings: saved on change, through
  // the user's preferences and not through the General endpoint.
  it("saves the speed units to the user's preferences at once, with a toast", async () => {
    const save = vi.fn(() => Promise.resolve());
    const api = mockApi({
      ...baseRoutes(),
      "GET /api/v1/settings/general": general,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <PrefsContext.Provider
        value={{ prefs: DEFAULT_PREFS, loaded: true, save }}
      >
        <Settings route="settings" param="general" />
      </PrefsContext.Provider>,
    );
    const group = await screen.findByRole("radiogroup", {
      name: "Speed units",
    });
    await userEvent.click(
      within(group).getByRole("radio", { name: "Bits (Mbit/s)" }),
    );
    await waitFor(() =>
      expect(save).toHaveBeenCalledWith({ speed_units: "bits" }),
    );
    expect(await screen.findByText("Speed units saved")).toBeTruthy();
  });
});

describe("About pane", () => {
  it("shows the build details and no licences card", async () => {
    setup(
      { route: "settings", param: "about" },
      { "GET /api/v1/about": about },
    );
    expect(await screen.findByText("1.2.0")).toBeTruthy();
    expect(screen.getByText("abc1234")).toBeTruthy();
    expect(screen.getByText("go1.27.2")).toBeTruthy();
    expect(screen.getByText("linux/amd64")).toBeTruthy();
    expect(screen.queryByText("Licences")).toBeNull();
    expect(screen.queryByText("UnRAR")).toBeNull();
  });

  // GONZBD-332: the DB-IP data is CC BY 4.0 and the credit with a link to db-ip.com is mandatory.
  it("credits DB-IP with a link and says which database it has", async () => {
    setup(
      { route: "settings", param: "about" },
      { "GET /api/v1/about": about },
    );
    const link = await screen.findByRole("link", {
      name: "IP Geolocation by DB-IP",
    });
    expect(link.getAttribute("href")).toBe("https://db-ip.com");
    expect(screen.getByText(/CC BY 4\.0/)).toBeTruthy();
    expect(screen.getByText("Database of 2026-12")).toBeTruthy();
  });

  it("says when the build has no country database, and still credits DB-IP", async () => {
    setup(
      { route: "settings", param: "about" },
      {
        "GET /api/v1/about": {
          ...about,
          geo: { ...about.geo, available: false, built: undefined },
        },
      },
    );
    expect(await screen.findByText("Not in this build")).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "IP Geolocation by DB-IP" }),
    ).toBeTruthy();
  });

  // Off by default; turning it on is the admin's decision and the pane says what is sent.
  it("keeps the update check off until the admin turns it on", async () => {
    const api = setup(
      { route: "settings", param: "about" },
      {
        "GET /api/v1/about": about,
        "PUT /api/v1/settings/updates": {
          enabled: true,
          newer: true,
          latest: "1.4.0",
          url: "https://example.test/releases/tag/v1.4.0",
          checked_at: "2026-12-13T08:00:00Z",
          ok: true,
        },
      },
    );
    const sw = await screen.findByRole("switch", {
      name: "Check for new releases",
    });
    expect((sw as HTMLInputElement).checked).toBe(false);
    expect(screen.getByText("The check is off")).toBeTruthy();
    expect(api.calls.some((c) => c.path === "/api/v1/settings/updates")).toBe(
      false,
    );
    await userEvent.click(sw);
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/settings/updates")).toEqual({
        enabled: true,
      }),
    );
    expect(await screen.findByText("Version 1.4.0 is available")).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "Release notes" }).getAttribute("href"),
    ).toBe("https://example.test/releases/tag/v1.4.0");
  });

  it("says a failed check could not reach the server without raising an error", async () => {
    setup(
      { route: "settings", param: "about" },
      {
        "GET /api/v1/about": {
          ...about,
          updates: {
            enabled: true,
            newer: false,
            latest: "1.2.0",
            checked_at: "2026-12-13T08:00:00Z",
            ok: false,
          },
        },
      },
    );
    expect(await screen.findByText(/could not be reached/)).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("Downloads pane", () => {
  // Every setting the old page had must still be reachable and saved.
  it("saves the bandwidth limit, cancel behaviour and history retention", async () => {
    const api = setup(
      { route: "settings", param: "downloads" },
      {
        "PUT /api/v1/status": {},
        "PUT /api/v1/settings/downloads": {},
        "PUT /api/v1/history/retention": {},
      },
    );
    const form = await screen.findByRole("form", { name: "Bandwidth limit" });
    const limit = within(form).getByLabelText("Limit");
    await waitFor(() =>
      expect((limit as HTMLInputElement).disabled).toBe(false),
    );
    await userEvent.clear(limit);
    await userEvent.type(limit, "25");
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    await waitFor(() =>
      expect(
        JSON.parse(
          String(
            api.calls.find(
              (c) => c.method === "PUT" && c.path === "/api/v1/status",
            )?.body,
          ),
        ),
      ).toEqual({ bandwidth_limit: 25 * 1024 * 1024 }),
    );

    await userEvent.selectOptions(
      screen.getByLabelText("Downloaded files"),
      "delete",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save cancel behaviour" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.path === "/api/v1/settings/downloads" && c.method === "PUT",
        )?.body,
      ).toBe(JSON.stringify({ cancel_policy: "delete" })),
    );

    const days = screen.getByLabelText("Keep entries for (days)");
    await waitFor(() => expect((days as HTMLInputElement).value).toBe("30"));
    await userEvent.clear(days);
    await userEvent.type(days, "abc");
    await userEvent.click(
      screen.getByRole("button", { name: "Save history retention" }),
    );
    expect(
      await screen.findByText("Enter a whole number, 0 or more."),
    ).toBeTruthy();
  });

  // GONZBD-178: the delay is saved alone, so the cancel behaviour is not touched.
  it("saves the propagation delay and rejects a value that is not minutes", async () => {
    const api = setupUsenetSections({
      "PUT /api/v1/settings/downloads": {},
    });
    const field = await screen.findByLabelText("Propagation delay (minutes)");
    await waitFor(() =>
      expect((field as HTMLInputElement).disabled).toBe(false),
    );
    await userEvent.clear(field);
    await userEvent.type(field, "soon");
    await userEvent.click(
      screen.getByRole("button", { name: "Save propagation delay" }),
    );
    expect(
      await screen.findByText("Enter a whole number of minutes, 0 to 1440."),
    ).toBeTruthy();
    await userEvent.clear(field);
    await userEvent.type(field, "15");
    await userEvent.click(
      screen.getByRole("button", { name: "Save propagation delay" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.path === "/api/v1/settings/downloads" && c.method === "PUT",
        )?.body,
      ).toBe(JSON.stringify({ propagation_delay_minutes: 15 })),
    );
  });

  it("saves Jobs downloaded at once and rejects a number outside 1 to 8", async () => {
    const api = setup(
      { route: "settings", param: "downloads" },
      { "PUT /api/v1/settings/downloads": {} },
    );
    const field = await screen.findByLabelText("Jobs downloaded at once");
    await waitFor(() =>
      expect((field as HTMLInputElement).disabled).toBe(false),
    );
    await userEvent.clear(field);
    await userEvent.type(field, "12");
    await userEvent.click(
      screen.getByRole("button", { name: "Save jobs at once" }),
    );
    expect(
      await screen.findByText("Enter a whole number from 1 to 8."),
    ).toBeTruthy();
    await userEvent.clear(field);
    await userEvent.type(field, "2");
    await userEvent.click(
      screen.getByRole("button", { name: "Save jobs at once" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.path === "/api/v1/settings/downloads" && c.method === "PUT",
        )?.body,
      ).toBe(JSON.stringify({ max_active_jobs: 2 })),
    );
  });

  it("shows Fail jobs that cannot complete on and saves it off", async () => {
    const api = setupUsenetSections({
      "GET /api/v1/settings/downloads": {
        cancel_policy: "retain",
        propagation_delay_minutes: 0,
        fail_hopeless_jobs: true,
      },
      "PUT /api/v1/settings/downloads": {},
    });
    const sw = await screen.findByLabelText("Fail jobs that cannot complete");
    await waitFor(() => expect((sw as HTMLInputElement).disabled).toBe(false));
    expect((sw as HTMLInputElement).checked).toBe(true);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.path === "/api/v1/settings/downloads" && c.method === "PUT",
        )?.body,
      ).toBe(JSON.stringify({ fail_hopeless_jobs: false })),
    );
  });

  it("rejects a bandwidth limit that is not a number", async () => {
    setup({ route: "settings", param: "downloads" });
    const form = await screen.findByRole("form", { name: "Bandwidth limit" });
    const limit = within(form).getByLabelText("Limit");
    await waitFor(() =>
      expect((limit as HTMLInputElement).disabled).toBe(false),
    );
    await userEvent.clear(limit);
    await userEvent.type(limit, "fast");
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    expect(
      await screen.findByText("Enter a number, 0 or more. 0 means no limit."),
    ).toBeTruthy();
  });
});
