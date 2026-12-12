import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { Shell } from "../shell/Shell.tsx";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { Setup } from "./Setup.tsx";
import type { SetupState, SetupStepId } from "./useSetup.ts";

const LABEL: Record<SetupStepId, string> = {
  account: "Admin account",
  server: "A server added and tested",
  storage: "Storage folders checked",
  categories: "Categories",
  apps: "Sonarr or Radarr connected",
};

/** The state as GET /api/v1/setup/state answers: the ids in done are done. */
function state(
  done: SetupStepId[],
  over: Partial<SetupState> = {},
): SetupState {
  const steps = (Object.keys(LABEL) as SetupStepId[]).map((id) => ({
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

function routes(done: SetupStepId[], extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/setup/state": () => state(done),
    "PUT /api/v1/setup/state": ({ init }: { init?: RequestInit }) => ({
      ...state(done),
      ...JSON.parse(String(init?.body)),
    }),
    "GET /api/v1/storage": dirs,
    "POST /api/v1/storage/check": ({ init }: { init?: RequestInit }) =>
      check(JSON.parse(String(init?.body)).path),
    "GET /api/v1/categories": { categories: [] },
    ...extra,
  };
}

function setup(done: SetupStepId[], extra: Record<string, unknown> = {}) {
  const api = mockApi(routes(done, extra));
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
    [[], "Step 1 of 5", "Your administrator account"],
    [["account"], "Step 2 of 5", "Add your first Usenet server"],
    [
      ["account", "server"],
      "Step 3 of 5",
      "Check the folders and add categories",
    ],
    [
      ["account", "server", "storage"],
      "Step 3 of 5",
      "Check the folders and add categories",
    ],
    [
      ["account", "server", "storage", "categories"],
      "Step 4 of 5",
      "Connect Sonarr and Radarr",
    ],
    [
      ["account", "server", "storage", "categories", "apps"],
      "Step 5 of 5",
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
    const api = setup(["account"], {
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
    const api = setup(["account"], {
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
    const api = setup(["account"]);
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
    const api = setup(["account"]);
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
    const api = setup(["account", "server"], {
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
    setup(["account", "server", "storage", "categories", "apps"], {
      "GET /api/v1/setup/state": () => {
        const s = state(["account", "server", "storage", "categories", "apps"]);
        s.steps[4]!.detail = "Sonarr";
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
    await waitFor(() => expect(window.location.hash).toBe("#/dashboard"));
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toEqual({ dismissed: true });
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
    window.location.hash = "#/dashboard";
    render(<Shell session={session} onLogout={() => undefined} />);
    return api;
  }

  // First run: the wizard instead of an empty dashboard.
  it("opens the wizard on a fresh install", async () => {
    shell(true);
    expect(
      await screen.findByText("Set up gonzbd in about two minutes"),
    ).toBeTruthy();
    expect(window.location.hash).toBe("#/setup");
  });

  it("stays on the dashboard once the wizard is dismissed or the install is in use", async () => {
    const api = shell(false);
    await screen.findByRole("heading", { name: "Dashboard", level: 1 });
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/setup/state")).toBe(
        true,
      ),
    );
    expect(screen.queryByText("Set up gonzbd in about two minutes")).toBeNull();
    expect(window.location.hash).toBe("#/dashboard");
  });
});
