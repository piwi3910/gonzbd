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
import { Settings } from "./Settings.tsx";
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

describe("Settings layout", () => {
  // A pane missing from the navigation would be unreachable.
  it("lists the artboard's groups and panes and opens on Sonarr and Radarr", async () => {
    setup();
    const nav = screen.getByRole("navigation", { name: "Settings" });
    for (const group of ["Core", "Connect", "Security", "System"])
      expect(within(nav).getByText(group)).toBeTruthy();
    for (const label of [
      "General",
      "Downloads",
      "Scheduling",
      "Storage and categories",
      "Post-processing",
      "Sonarr and Radarr",
      "Notifications",
      "Webhooks and app",
      "Watched folder",
      "Users and keys",
      "Network and proxy",
      "Backup and import",
      "Appearance",
      "About and updates",
    ])
      expect(within(nav).getByRole("button", { name: label })).toBeTruthy();
    expect(
      within(nav)
        .getByRole("button", { name: "Sonarr and Radarr" })
        .getAttribute("aria-current"),
    ).toBe("page");
    expect(
      await screen.findByRole("heading", { name: "Sonarr and Radarr" }),
    ).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Reset" })).toBeTruthy();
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

  it("navigates with the hash and sends Scheduling to the Scheduler", async () => {
    setup();
    const nav = screen.getByRole("navigation", { name: "Settings" });
    await userEvent.click(
      within(nav).getByRole("button", { name: "Downloads" }),
    );
    expect(window.location.hash).toBe("#/settings/downloads");
    await userEvent.click(
      within(nav).getByRole("button", { name: "Scheduling" }),
    );
    expect(window.location.hash).toBe("#/scheduler");
  });

  // Panes whose backend does not exist yet say so instead of showing dead controls.
  it("marks the panes that are not built yet", async () => {
    setup({ route: "settings", param: "general" });
    expect(
      await screen.findByText("General is not available yet"),
    ).toBeTruthy();
    cleanup();
    setup({ route: "settings", param: "webhooks" });
    expect(
      await screen.findByText("Webhooks and app is not available yet"),
    ).toBeTruthy();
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
          name: "gonzbd-manual.tar.gz",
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
