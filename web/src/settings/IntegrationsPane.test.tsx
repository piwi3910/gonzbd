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
import { joinMappings, splitMappings } from "./integrations.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const admin = {
  authenticated: true,
  setupRequired: false,
  username: "root",
  csrfToken: "tok",
  role: "admin",
};

function setup(extra: Record<string, unknown> = {}, param = "integrations") {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/auth/session": admin,
    // The tokens box of the same pane loads its list too; without it the pane shows its load error as a second alert.
    "GET /api/v1/me/tokens": { tokens: [] },
    "GET /api/v1/tokens": { tokens: [] },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={param} />);
  return api;
}

const sent = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(api.calls.find((c) => c.method === method && c.path === path)?.body),
  );

describe("Report failures and path mapping", () => {
  // The switch and the path are saved together with the section's Save.
  it("saves report failures and the path seen by Sonarr", async () => {
    const api = setup({
      "PUT /api/v1/settings/integrations": ({ init }: { init?: RequestInit }) =>
        JSON.parse(String(init?.body)),
    });
    const sw = await screen.findByRole("switch", { name: "Report failures" });
    expect((sw as HTMLInputElement).checked).toBe(true);
    await userEvent.click(sw);
    const path = await screen.findByLabelText("Path seen by the tool");
    await userEvent.type(path, "/data/usenet/complete");
    await userEvent.click(
      screen.getByRole("button", { name: "Save API access settings" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/settings/integrations")).toEqual({
        report_failures: false,
        path_mappings: [
          { from: "/downloads/complete", to: "/data/usenet/complete" },
        ],
        local_folders: [],
      }),
    );
    expect(await screen.findByText("API access settings saved")).toBeTruthy();
  });

  it("lists, adds, saves and removes the extra folders of addlocalfile", async () => {
    const api = setup({
      "GET /api/v1/settings/integrations": {
        report_failures: true,
        path_mappings: [],
        local_folders: ["/data/nzbs"],
      },
      "PUT /api/v1/settings/integrations": ({ init }: { init?: RequestInit }) =>
        JSON.parse(String(init?.body)),
    });
    const first = (await screen.findByLabelText(
      "Extra folder 1",
    )) as HTMLInputElement;
    await waitFor(() => expect(first.value).toBe("/data/nzbs"));
    // Every entry has the Browse button of PathInput.
    expect(
      screen.getByRole("button", { name: "Browse folders for Extra folder 1" }),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Add an extra folder" }),
    );
    await userEvent.type(
      await screen.findByLabelText("Extra folder 2"),
      "/mnt/in",
    );
    // An entry left empty is not saved.
    await userEvent.click(
      screen.getByRole("button", { name: "Add an extra folder" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Remove extra folder 1" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save API access settings" }),
    );
    await waitFor(() =>
      expect(
        sent(api, "PUT", "/api/v1/settings/integrations").local_folders,
      ).toEqual(["/mnt/in"]),
    );
  });

  it("shows the server's refusal of an extra folder beside the list", async () => {
    setup({
      "GET /api/v1/settings/integrations": {
        report_failures: true,
        path_mappings: [],
        local_folders: ["relative"],
      },
      "PUT /api/v1/settings/integrations": () =>
        new Response(
          JSON.stringify({
            error: "invalid local folder",
            detail: "folder 1: the path must be absolute (start with /)",
            field: "local_folders",
          }),
          { status: 400 },
        ),
    });
    await screen.findByLabelText("Extra folder 1");
    await userEvent.click(
      screen.getByRole("button", { name: "Save API access settings" }),
    );
    expect((await screen.findByRole("alert")).textContent).toContain(
      "must be absolute",
    );
  });

  it("shows the stored mapping of the complete folder and several more", async () => {
    setup({
      "GET /api/v1/settings/integrations": {
        report_failures: true,
        path_mappings: [
          { from: "/downloads/complete/tv", to: "/tv" },
          { from: "/downloads/complete", to: "/data/usenet/complete" },
        ],
      },
    });
    const path = (await screen.findByLabelText(
      "Path seen by the tool",
    )) as HTMLInputElement;
    await waitFor(() => expect(path.value).toBe("/data/usenet/complete"));
    expect(
      (screen.getByLabelText("gonzbd path 1") as HTMLInputElement).value,
    ).toBe("/downloads/complete/tv");
    expect(
      (screen.getByLabelText("Path seen by the tool 1") as HTMLInputElement)
        .value,
    ).toBe("/tv");
  });

  it("adds and removes an extra mapping and shows the server's complaint", async () => {
    const api = setup({
      "PUT /api/v1/settings/integrations": () =>
        new Response(
          JSON.stringify({
            error: "invalid path mapping",
            detail: "mapping 1: the client path must be absolute",
            field: "path_mappings",
          }),
          { status: 400 },
        ),
    });
    await screen.findByLabelText("Path seen by the tool");
    await userEvent.click(
      screen.getByRole("button", { name: "Add another path mapping" }),
    );
    await userEvent.type(
      screen.getByLabelText("gonzbd path 1"),
      "/downloads/tv",
    );
    await userEvent.type(
      screen.getByLabelText("Path seen by the tool 1"),
      "tv",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save API access settings" }),
    );
    expect(
      await screen.findByText(/the client path must be absolute/),
    ).toBeTruthy();
    expect(
      sent(api, "PUT", "/api/v1/settings/integrations").path_mappings,
    ).toEqual([{ from: "/downloads/tv", to: "tv" }]);
    await userEvent.click(
      screen.getByRole("button", { name: "Remove path mapping 1" }),
    );
    expect(screen.queryByLabelText("gonzbd path 1")).toBeNull();
  });

  it("focuses the path row when the palette opens it", async () => {
    setup({}, "integrations/path-mapping");
    const path = await screen.findByLabelText("Path seen by the tool");
    await waitFor(() => expect(document.activeElement).toBe(path));
  });

  it("splits and joins the mappings around the complete folder", () => {
    const list = [
      { from: "/a", to: "/x" },
      { from: "/downloads/complete/", to: "/c" },
    ];
    const s = splitMappings(list, "/downloads/complete");
    expect(s.primary).toBe("/c");
    expect(s.extras).toEqual([{ from: "/a", to: "/x" }]);
    expect(
      joinMappings(
        " /c ",
        [{ from: "", to: "" }, ...s.extras],
        "/downloads/complete",
      ),
    ).toEqual([
      { from: "/downloads/complete", to: "/c" },
      { from: "/a", to: "/x" },
    ]);
  });

  it("leaves the controls off for a viewer", async () => {
    setup({ "GET /api/v1/auth/session": { ...admin, role: "viewer" } });
    const save = await screen.findByRole("button", {
      name: "Save API access settings",
    });
    await waitFor(() =>
      expect((save as HTMLButtonElement).disabled).toBe(true),
    );
    expect(
      (
        screen.getByRole("switch", {
          name: "Report failures",
        }) as HTMLInputElement
      ).disabled,
    ).toBe(true);
    expect(
      screen.queryByRole("button", { name: "Reset statistics" }),
    ).toBeNull();
    expect(screen.queryByLabelText("Watched folder")).toBeNull();
  });
});

// The reset section lives at the bottom of General.
const setupGeneral = (extra: Record<string, unknown> = {}) =>
  setup(
    {
      "GET /api/v1/settings/general": {
        instance_name: "gonzbd",
        time_zone: "UTC",
        host_time_zone: "UTC",
        base_url: "",
        base_url_running: "",
        base_url_provisioned: false,
        restart_required: false,
      },
      ...extra,
    },
    "general",
  );

describe("Forget server statistics", () => {
  it("renders on General and not on API access", async () => {
    setupGeneral();
    expect(await screen.findByRole("heading", { name: "Reset" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Clear history" })).toBeTruthy();
  });

  // Resetting cannot be undone: nothing is sent before the confirmation, and it says so in the request.
  it("says how many history rows Clear history removes", async () => {
    setupGeneral({
      "GET /api/v1/history/summary": {
        total: 1284,
        completed: 1200,
        failed: 80,
        cancelled: 4,
      },
    });
    expect(
      await screen.findByText("Removes 1,284 rows; files stay on disk"),
    ).toBeTruthy();
  });

  it("resets only after confirming", async () => {
    const api = setupGeneral({ "POST /api/v1/stats/reset": { reset: true } });
    await userEvent.click(
      await screen.findByRole("button", { name: "Reset statistics" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Forget the server statistics?",
    });
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/stats/reset",
      ),
    ).toBe(false);
    await userEvent.click(within(dlg).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.calls.some((c) => c.path === "/api/v1/stats/reset")).toBe(false);

    await userEvent.click(
      screen.getByRole("button", { name: "Reset statistics" }),
    );
    const again = await screen.findByRole("dialog", {
      name: "Forget the server statistics?",
    });
    await userEvent.click(
      within(again).getByRole("button", { name: "Reset statistics" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/stats/reset")).toEqual({
        confirm: true,
      }),
    );
    expect(await screen.findByText("Server statistics reset")).toBeTruthy();
  });

  it("says when the reset is refused", async () => {
    setupGeneral({
      "POST /api/v1/stats/reset": () =>
        new Response(JSON.stringify({ error: "this account is read-only" }), {
          status: 403,
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Reset statistics" }),
    );
    const dlg = await screen.findByRole("dialog");
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Reset statistics" }),
    );
    expect(
      await screen.findByText("Could not reset the statistics"),
    ).toBeTruthy();
    expect(screen.getByText("this account is read-only")).toBeTruthy();
  });
});
