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
import { Shell } from "../shell/Shell.tsx";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { Setup } from "./Setup.tsx";
import type { SetupProtocol, SetupState, SetupStepId } from "./useSetup.ts";

const LABEL: Record<SetupStepId, string> = {
  account: "Admin account",
  protocols: "Protocols chosen",
  server: "A server added and tested",
  torrent: "BitTorrent set up",
  debrid: "A debrid account added",
  remote: "A remote source added",
  web: "Web sites set up",
  storage: "Storage folders checked",
  categories: "Categories",
  apps: "An app connected",
};

const ORDER = Object.keys(LABEL) as SetupStepId[];
const STEP_OF: Record<SetupProtocol, SetupStepId> = {
  nzb: "server",
  torrent: "torrent",
  debrid: "debrid",
  remote: "remote",
  http: "web",
};

/**
 * The state as GET /api/v1/setup/state answers: the ids in done are done, and only the steps of
 * the protocols chosen are listed (Usenet unless the test says otherwise).
 */
function state(
  done: SetupStepId[],
  over: Partial<SetupState> = {},
  protocols: SetupProtocol[] = ["nzb"],
): SetupState {
  const wanted = new Set<SetupStepId>([
    "account",
    "protocols",
    "storage",
    "categories",
    "apps",
    ...protocols.map((p) => STEP_OF[p]),
  ]);
  const steps = ORDER.filter((id) => wanted.has(id)).map((id) => ({
    id,
    label: LABEL[id],
    done: done.includes(id),
    skipped: false,
  }));
  const current = steps.find((s) => !s.done)?.id ?? "";
  return {
    steps,
    current,
    complete: current === "",
    dismissed: false,
    show: current !== "",
    protocols,
    ...over,
  };
}

const dirs = {
  dirs: [
    { role: "state", path: "/config", min_free_bytes: 0 },
    { role: "incomplete", path: "/downloads/incomplete", min_free_bytes: 0 },
    { role: "complete", path: "/downloads/complete", min_free_bytes: 0 },
  ],
};
const check = (path: string) => ({
  path,
  resolved: path,
  exists: true,
  is_dir: true,
  writable: true,
  free_bytes: 61 * 1024 ** 3,
  same_filesystem_as_incomplete: null,
  same_filesystem_as_complete: null,
});

/** The setup endpoints as a small server: choosing protocols and confirming steps change what GET answers. */
function routes(
  done: SetupStepId[],
  extra: Record<string, unknown> = {},
  protocols: SetupProtocol[] = ["nzb"],
) {
  const cur = { done: [...done], protocols: [...protocols] };
  const now = (over: Partial<SetupState> = {}) =>
    state(cur.done, over, cur.protocols);
  return {
    "GET /api/v1/setup/state": () => now(),
    "PUT /api/v1/setup/state": ({ init }: { init?: RequestInit }) => {
      const b = JSON.parse(String(init?.body));
      if (b.protocols) {
        cur.protocols = b.protocols;
        cur.done.push("protocols");
      }
      if (b.confirmed) cur.done.push(...b.confirmed);
      return now(b.dismissed ? { dismissed: true, show: false } : {});
    },
    "GET /api/v1/storage": dirs,
    "POST /api/v1/storage/check": ({ init }: { init?: RequestInit }) =>
      check(JSON.parse(String(init?.body)).path),
    "GET /api/v1/categories": { categories: [] },
    "GET /api/v1/settings/torrent-network": {
      mode: "direct",
      interface: "",
      proxy: "",
      port_mapping: false,
      port: 6881,
      interfaces: [],
      status: { state: "direct", running: false },
    },
    ...extra,
  };
}

function setup(
  done: SetupStepId[],
  extra: Record<string, unknown> = {},
  protocols: SetupProtocol[] = ["nzb"],
) {
  const api = mockApi(routes(done, extra, protocols));
  vi.stubGlobal("fetch", api.fetch);
  render(<Setup username="admin" />);
  return api;
}

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  setCsrfToken("tok");
  window.location.hash = "#/setup";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Setup wizard", () => {
  // The wizard resumes at the first step the server reports as not done.
  it.each([
    [[], "Step 1 of 6", "Your administrator account"],
    [["account"], "Step 2 of 6", "Choose what you will download"],
    [["account", "protocols"], "Step 3 of 6", "Add your first Usenet server"],
    [
      ["account", "protocols", "server"],
      "Step 4 of 6",
      "Check the folders and add categories",
    ],
    [
      ["account", "protocols", "server", "storage"],
      "Step 4 of 6",
      "Check the folders and add categories",
    ],
    [
      ["account", "protocols", "server", "storage", "categories"],
      "Step 5 of 6",
      "Connect an app",
    ],
    [
      ["account", "protocols", "server", "storage", "categories", "apps"],
      "Step 6 of 6",
      "You are all set",
    ],
  ] as [SetupStepId[], string, string][])(
    "resumes after %j at %s",
    async (done, step, title) => {
      setup(done);
      expect(await screen.findByRole("heading", { name: title })).toBeTruthy();
      expect(screen.getByText(step)).toBeTruthy();
    },
  );

  it("tests the server, saves it and shows the result", async () => {
    const api = setup(["account", "protocols"], {
      "POST /api/v1/servers/test": {
        ok: true,
        stage: "done",
        message: "TLS 1.3 · 20 connections accepted",
        latency_ms: 212,
        tls_version: "TLS 1.3",
      },
      "POST /api/v1/servers": { id: "s1" },
    });
    await screen.findByRole("heading", {
      name: "Add your first Usenet server",
    });
    await userEvent.type(screen.getByLabelText("Host"), "news.alpha.example");
    await userEvent.type(screen.getByLabelText("Username"), "pascal");
    await userEvent.type(screen.getByLabelText("Password"), "secretpass");
    await userEvent.click(
      screen.getByRole("button", { name: "Test and continue" }),
    );
    expect(await screen.findByText("Connected in 212 ms")).toBeTruthy();
    const tested = api.calls.find((c) => c.path === "/api/v1/servers/test")!;
    const sent = JSON.parse(String(tested.body));
    expect(sent).toMatchObject({
      host: "news.alpha.example",
      port: 563,
      tls: true,
      username: "pascal",
      password: "secretpass",
    });
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "POST" && c.path === "/api/v1/servers",
        ),
      ).toBe(true),
    );
  });

  it("does not save a server whose test fails", async () => {
    const api = setup(["account", "protocols"], {
      "POST /api/v1/servers/test": {
        ok: false,
        stage: "auth",
        message: "Login refused",
      },
    });
    await screen.findByRole("heading", {
      name: "Add your first Usenet server",
    });
    await userEvent.type(screen.getByLabelText("Host"), "news.alpha.example");
    await userEvent.click(
      screen.getByRole("button", { name: "Test and continue" }),
    );
    expect(await screen.findByText("Authentication failed")).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/servers",
      ),
    ).toBe(false);
  });

  it("asks for a host before testing", async () => {
    const api = setup(["account", "protocols"]);
    await screen.findByRole("heading", {
      name: "Add your first Usenet server",
    });
    await userEvent.click(
      screen.getByRole("button", { name: "Test and continue" }),
    );
    expect(await screen.findByText("The host name is required")).toBeTruthy();
    expect(api.calls.some((c) => c.path === "/api/v1/servers/test")).toBe(
      false,
    );
  });

  it("skips a step and moves on, and goes back", async () => {
    const api = setup(["account", "protocols"]);
    await screen.findByRole("heading", {
      name: "Add your first Usenet server",
    });
    await userEvent.click(screen.getByRole("button", { name: "Skip for now" }));
    await screen.findByRole("heading", {
      name: "Check the folders and add categories",
    });
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toEqual({ skipped: ["server"] });
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(
      await screen.findByRole("heading", {
        name: "Add your first Usenet server",
      }),
    ).toBeTruthy();
  });

  it("checks both folders on the storage step and adds a category", async () => {
    const api = setup(["account", "protocols", "server"], {
      "PUT /api/v1/categories/tv": {},
    });
    await screen.findByRole("heading", {
      name: "Check the folders and add categories",
    });
    expect(await screen.findAllByText("Writable")).toHaveLength(2);
    const checked = api.calls
      .filter((c) => c.path === "/api/v1/storage/check")
      .map((c) => JSON.parse(String(c.body)).path);
    expect(checked.sort()).toEqual([
      "/downloads/complete",
      "/downloads/incomplete",
    ]);
    await userEvent.type(screen.getByLabelText("Category"), "tv");
    await userEvent.click(screen.getByRole("button", { name: "Add" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/categories/tv",
        ),
      ).toBe(true),
    );
    const put = api.calls.find((c) => c.path === "/api/v1/categories/tv")!;
    expect(JSON.parse(String(put.body))).toEqual({ dir: "tv" });
  });

  it("shows when a client connected on the apps step", async () => {
    const all: SetupStepId[] = [
      "account",
      "protocols",
      "server",
      "storage",
      "categories",
      "apps",
    ];
    setup(all, {
      "GET /api/v1/setup/state": () => {
        const s = state(all);
        s.steps.find((x) => x.id === "apps")!.detail = "Sonarr";
        s.current = "apps";
        s.complete = false;
        return s;
      },
    });
    expect(await screen.findByText("A client is connected")).toBeTruthy();
    expect(screen.getByText(/Sonarr called the API/)).toBeTruthy();
  });

  it("dismisses the wizard and opens the dashboard", async () => {
    const api = setup([]);
    await screen.findByRole("heading", { name: "Your administrator account" });
    await userEvent.click(screen.getByRole("button", { name: "Skip setup" }));
    await waitFor(() => expect(window.location.hash).toBe("#/overview"));
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toEqual({ dismissed: true });
  });
});

describe("Setup per protocol", () => {
  const puts = (api: ReturnType<typeof setup>) =>
    api.calls
      .filter((c) => c.method === "PUT" && c.path === "/api/v1/setup/state")
      .map((c) => JSON.parse(String(c.body)));
  const choose = async (name: string) =>
    userEvent.click(
      await screen.findByRole("checkbox", { name: new RegExp(`^${name}`) }),
    );
  const next = () =>
    userEvent.click(screen.getByRole("button", { name: "Continue" }));

  // A BitTorrent-only user is never asked for a Usenet server and still reaches the end.
  it("finishes with only BitTorrent chosen, without a Usenet server", async () => {
    const api = setup(["account"], {}, []);
    await screen.findByRole("heading", {
      name: "Choose what you will download",
    });
    await choose("BitTorrent");
    await next();
    expect(
      await screen.findByRole("heading", { name: "Set up BitTorrent" }),
    ).toBeTruthy();
    expect(puts(api)[0]).toEqual({ protocols: ["torrent"] });
    expect(screen.getByText("Step 3 of 6")).toBeTruthy();
    await next();
    await screen.findByRole("heading", {
      name: "Check the folders and add categories",
    });
    expect(puts(api)[1]).toEqual({ confirmed: ["torrent"] });
    await next();
    await screen.findByRole("heading", { name: "Connect an app" });
    await next();
    await screen.findByRole("heading", { name: "You are all set" });
    await userEvent.click(
      screen.getByRole("button", { name: "Open the overview" }),
    );
    await waitFor(() => expect(window.location.hash).toBe("#/overview"));
    expect(puts(api).at(-1)).toEqual({ dismissed: true });
    expect(
      screen.queryByRole("heading", { name: "Add your first Usenet server" }),
    ).toBeNull();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path.startsWith("/api/v1/servers"),
      ),
    ).toBe(false);
  });

  it("asks for a Usenet server when Usenet is chosen", async () => {
    const api = setup(["account"], {}, []);
    await choose("Usenet");
    await next();
    expect(
      await screen.findByRole("heading", {
        name: "Add your first Usenet server",
      }),
    ).toBeTruthy();
    expect(puts(api)[0]).toEqual({ protocols: ["nzb"] });
  });

  it("gives each protocol chosen a step, in the order of the list", async () => {
    setup(["account"], {}, []);
    await choose("BitTorrent");
    await choose("Usenet");
    await next();
    await screen.findByRole("heading", {
      name: "Add your first Usenet server",
    });
    // Usenet and BitTorrent each have a pill next to the others.
    expect(screen.getByText("Step 3 of 7")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Skip for now" }));
    expect(
      await screen.findByRole("heading", { name: "Set up BitTorrent" }),
    ).toBeTruthy();
  });

  it("asks for a protocol before moving on", async () => {
    const api = setup(["account"], {}, []);
    await screen.findByRole("heading", {
      name: "Choose what you will download",
    });
    await next();
    expect(
      await screen.findByText(
        "Choose at least one protocol, or skip this step.",
      ),
    ).toBeTruthy();
    expect(puts(api)).toEqual([]);
  });

  it("preselects Usenet when a server exists, as after a SABnzbd import", async () => {
    setup(["account"], { "GET /api/v1/servers": [{ id: "s1" }] }, []);
    const box = await screen.findByRole("checkbox", { name: /^Usenet/ });
    await waitFor(() => expect((box as HTMLInputElement).checked).toBe(true));
    expect(
      (
        screen.getByRole("checkbox", {
          name: /^BitTorrent/,
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
  });

  it("chooses Usenet before it opens the SABnzbd import", async () => {
    const api = setup(["account"], {}, []);
    await choose("BitTorrent");
    await userEvent.click(
      screen.getByRole("button", { name: "Upload sabnzbd.ini" }),
    );
    await waitFor(() => expect(window.location.hash).toBe("#/import"));
    expect(puts(api)[0]).toEqual({ protocols: ["nzb", "torrent"] });
  });

  it("opens the import page for another app from the protocols step", async () => {
    setup(["account"], {}, []);
    await userEvent.click(
      await screen.findByRole("button", { name: "Import from another app" }),
    );
    await waitFor(() => expect(window.location.hash).toBe("#/import"));
  });

  const qbit = {
    "GET /api/v1/settings/qbittorrent": {
      enabled: true,
      path: "/gonzo",
      version: "v5.1.0",
      webapi_version: "2.11.4",
    },
  };
  const toApps: SetupStepId[] = [
    "account",
    "protocols",
    "server",
    "torrent",
    "storage",
    "categories",
  ];

  // The apps step offers the qBittorrent API values when BitTorrent was chosen.
  it("shows the qBittorrent API values on the apps step when BitTorrent is chosen", async () => {
    setup(toApps, qbit, ["nzb", "torrent"]);
    expect(
      await screen.findByRole("heading", { name: "qBittorrent API" }),
    ).toBeTruthy();
    expect((await screen.findByTestId("setup-qbit-host")).textContent).toBe(
      window.location.hostname,
    );
    expect(screen.getByTestId("setup-qbit-port").textContent).not.toBe("");
    // The URL base comes from GET /api/v1/settings/qbittorrent, which can resolve after host and port render.
    expect(await screen.findByText("/gonzo")).toBeTruthy();
    // Key-only sign-in: no user name value is shown, the instruction says any name and an API key.
    const list = screen.getByTestId("setup-qbit");
    expect(within(list).queryByText("User name")).toBeNull();
    expect(
      screen.getByText(/User name: anything\. Password: an API key/),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Copy Host" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Copy Port" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "SABnzbd API" })).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Copy Host and port" }),
    ).toBeTruthy();
  });

  it("leaves the qBittorrent API out of the apps step without BitTorrent", async () => {
    setup(
      toApps.filter((id) => id !== "torrent"),
      qbit,
    );
    await screen.findByRole("heading", { name: "SABnzbd API" });
    expect(
      screen.queryByRole("heading", { name: "qBittorrent API" }),
    ).toBeNull();
    expect(screen.queryByTestId("setup-qbit")).toBeNull();
  });

  it("tells when the qBittorrent API is off", async () => {
    setup(
      toApps,
      {
        "GET /api/v1/settings/qbittorrent": {
          enabled: false,
          path: "",
        },
      },
      ["nzb", "torrent"],
    );
    expect(
      await screen.findByText("The qBittorrent-compatible API is off."),
    ).toBeTruthy();
  });
});

describe("First run in the shell", () => {
  function shell(show: boolean) {
    const api = mockApi({
      "GET /api/v1/setup/state": state([], { show }),
      "PUT /api/v1/setup/state": state([], { dismissed: true, show: false }),
      "GET /api/v1/storage": dirs,
      "GET /api/v1/categories": { categories: [] },
    });
    vi.stubGlobal("fetch", api.fetch);
    window.location.hash = "#/overview";
    render(<Shell session={session} onLogout={() => undefined} />);
    return api;
  }

  // First run: the wizard instead of an empty dashboard.
  it("opens the wizard on a fresh install", async () => {
    shell(true);
    expect(
      await screen.findByText("Set up Gonzo in about two minutes"),
    ).toBeTruthy();
    expect(window.location.hash).toBe("#/setup");
  });

  it("stays on the dashboard once the wizard is dismissed or the install is in use", async () => {
    const api = shell(false);
    await screen.findByRole("heading", { name: "Overview", level: 1 });
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/setup/state")).toBe(
        true,
      ),
    );
    expect(screen.queryByText("Set up Gonzo in about two minutes")).toBeNull();
    expect(window.location.hash).toBe("#/overview");
  });
});
