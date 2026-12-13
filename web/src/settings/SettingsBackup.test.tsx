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
import { baseRoutes, restorePreview } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings-backup" param="" />);
  return api;
}

const restoreCalls = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter((c) => c.method === "POST" && c.path.endsWith("/restore"))
    .map((c) => JSON.parse(String(c.body)));

describe("Backups", () => {
  it("lists backups with size, kind and the actions", async () => {
    setup();
    const nightly = (
      await screen.findByText("gonzbd-2026-12-12.tar.gz")
    ).closest("tr")!;
    expect(within(nightly).getByText("Nightly").className).toContain(
      "az-badge--good",
    );
    expect(within(nightly).getByText("2.1 MiB")).toBeTruthy();
    for (const a of ["Download", "Restore", "Delete"])
      expect(
        within(nightly).getByRole("button", {
          name: `${a} gonzbd-2026-12-12.tar.gz`,
        }),
      ).toBeTruthy();
    const imp = screen.getByText("pre-import-sabnzbd.tar.gz").closest("tr")!;
    expect(within(imp).getByText("Before import").className).toContain(
      "az-badge--info",
    );
  });

  it("says so when there is no backup yet and when the list fails", async () => {
    setup({ "GET /api/v1/backups": { backups: [] } });
    expect(await screen.findByText(/No backups yet/)).toBeTruthy();
    cleanup();
    setup({
      "GET /api/v1/backups": () =>
        new Response(JSON.stringify({ error: "no state folder" }), {
          status: 500,
        }),
    });
    expect(await screen.findByText("Could not load the backups")).toBeTruthy();
    expect(screen.getByText("no state folder")).toBeTruthy();
  });

  it("makes a backup and reloads the list", async () => {
    const api = setup({
      "POST /api/v1/backups": { name: "gonzbd-manual.tar.gz", kind: "manual" },
    });
    await screen.findByText("gonzbd-2026-12-12.tar.gz");
    const before = api.calls.filter(
      (c) => c.path === "/api/v1/backups" && c.method === "GET",
    ).length;
    await userEvent.click(
      screen.getAllByRole("button", { name: "Back up now" }).slice(-1)[0]!,
    );
    await waitFor(() =>
      expect(
        api.calls.filter(
          (c) => c.path === "/api/v1/backups" && c.method === "GET",
        ).length,
      ).toBeGreaterThan(before),
    );
  });

  it("downloads an archive through the named route", async () => {
    const blob = new Response("archive", {
      headers: { "Content-Disposition": 'attachment; filename="x.tar.gz"' },
    });
    const api = setup({
      "GET /api/v1/backups/gonzbd-2026-12-12.tar.gz": () => blob,
    });
    vi.stubGlobal(
      "URL",
      Object.assign(URL, {
        createObjectURL: () => "blob:x",
        revokeObjectURL: () => undefined,
      }),
    );
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Download gonzbd-2026-12-12.tar.gz",
      }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "GET" &&
            c.path === "/api/v1/backups/gonzbd-2026-12-12.tar.gz",
        ),
      ).toBe(true),
    );
  });

  it("deletes a backup only after confirming", async () => {
    const api = setup({
      "DELETE /api/v1/backups/pre-import-sabnzbd.tar.gz": {},
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Delete pre-import-sabnzbd.tar.gz",
      }),
    );
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    const dlg = screen.getByRole("dialog", {
      name: "Delete pre-import-sabnzbd.tar.gz?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Delete backup" }),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "DELETE")).toBe(true),
    );
  });
});

describe("Restore", () => {
  // The dialog must show the comparison before anything is replaced, and a dry run must change nothing.
  it("compares first (dry run), then restores on confirmation", async () => {
    const api = setup({
      "POST /api/v1/backups/pre-import-sabnzbd.tar.gz/restore": ({
        init,
      }: {
        init?: RequestInit;
      }) =>
        JSON.parse(String(init?.body)).dry_run
          ? restorePreview
          : {
              restored: true,
              name: "pre-import-sabnzbd.tar.gz",
              previous_backup: "pre-restore-20261212.tar.gz",
              was_paused: false,
              resumed: true,
              requeued: 4,
            },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Restore pre-import-sabnzbd.tar.gz",
      }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Restore pre-import-sabnzbd.tar.gz?",
    });
    expect(
      await within(dlg).findByText(
        "3 in backup · 4 now · Delta would be removed",
      ),
    ).toBeTruthy();
    expect(
      within(dlg).getByText("6 in backup · 6 now, 2 changed"),
    ).toBeTruthy();
    expect(
      within(dlg).getByText("2 in backup · 5 now: 3 would change"),
    ).toBeTruthy();
    expect(
      within(dlg).getByText("1,102 rows in backup · 1,284 now"),
    ).toBeTruthy();
    expect(
      within(dlg).getByText("Downloads pause during restore"),
    ).toBeTruthy();
    expect(within(dlg).getByText(/About 20 seconds/)).toBeTruthy();
    // This backup holds no secrets: no warning and no passphrase field.
    expect(within(dlg).queryByText(/not encrypted/)).toBeNull();
    expect(within(dlg).queryByLabelText("Passphrase for secrets")).toBeNull();
    // Step 2 of 4 is current while the comparison is shown.
    expect(
      within(dlg)
        .getByText("Compare")
        .closest("li")
        ?.getAttribute("aria-current"),
    ).toBe("step");
    expect(restoreCalls(api)).toEqual([{ dry_run: true }]);

    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(await within(dlg).findByText("Restored")).toBeTruthy();
    expect(within(dlg).getByText(/pre-restore-20261212.tar.gz/)).toBeTruthy();
    expect(
      within(dlg).getByText(/4 queued jobs were re-checked; downloads resumed/),
    ).toBeTruthy();
    expect(restoreCalls(api)).toEqual([{ dry_run: true }, { dry_run: false }]);
    await userEvent.click(within(dlg).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog", { name: /Restore/ })).toBeNull();
  });

  it("keeps downloads paused when they were paused before", async () => {
    setup({
      "POST /api/v1/backups/gonzbd-2026-12-12.tar.gz/restore": ({
        init,
      }: {
        init?: RequestInit;
      }) =>
        JSON.parse(String(init?.body)).dry_run
          ? { ...restorePreview, name: "gonzbd-2026-12-12.tar.gz" }
          : {
              restored: true,
              name: "gonzbd-2026-12-12.tar.gz",
              previous_backup: "",
              was_paused: true,
              resumed: false,
              requeued: 1,
            },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Restore gonzbd-2026-12-12.tar.gz",
      }),
    );
    const dlg = await screen.findByRole("dialog", { name: /Restore/ });
    await userEvent.click(
      await within(dlg).findByRole("button", { name: "Restore" }),
    );
    expect(
      await within(dlg).findByText(
        /1 queued job was re-checked; downloads stay paused/,
      ),
    ).toBeTruthy();
  });

  // A backup the server cannot read must not offer a Restore button.
  it("refuses a bad file at the check step", async () => {
    setup({
      "POST /api/v1/backups/gonzbd-2026-12-12.tar.gz/restore": () =>
        new Response(
          JSON.stringify({
            error: "invalid backup",
            detail: "checksum does not match",
          }),
          { status: 422 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Restore gonzbd-2026-12-12.tar.gz",
      }),
    );
    const dlg = await screen.findByRole("dialog", { name: /Restore/ });
    expect(
      await within(dlg).findByText("This backup cannot be restored"),
    ).toBeTruthy();
    expect(within(dlg).getByText(/checksum does not match/)).toBeTruthy();
    expect(
      (
        within(dlg).getByRole("button", {
          name: "Restore",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  it("cancels without restoring", async () => {
    const api = setup({
      "POST /api/v1/backups/pre-import-sabnzbd.tar.gz/restore": restorePreview,
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Restore pre-import-sabnzbd.tar.gz",
      }),
    );
    const dlg = await screen.findByRole("dialog", { name: /Restore/ });
    await within(dlg).findByText("Downloads pause during restore");
    await userEvent.click(within(dlg).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog", { name: /Restore/ })).toBeNull();
    expect(restoreCalls(api)).toEqual([{ dry_run: true }]);
  });
});

describe("Automatic backups and import", () => {
  it("saves the nightly time and retention and checks both", async () => {
    const api = setup({
      "PUT /api/v1/settings/backup": {
        nightly_at: "03:30",
        keep_days: 7,
        folder: "/config/backups",
      },
    });
    const at = (await screen.findByLabelText(
      "Backup time",
    )) as HTMLInputElement;
    await waitFor(() => expect(at.value).toBe("12:00"));
    expect(
      (screen.getByLabelText("Backup folder") as HTMLInputElement).value,
    ).toBe("/config/backups");
    await userEvent.clear(at);
    await userEvent.type(at, "25:00");
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    expect(
      await screen.findByText("Use 24-hour HH:MM, for example 12:00."),
    ).toBeTruthy();
    await userEvent.clear(at);
    await userEvent.type(at, "03:30");
    const days = screen.getByLabelText("Days to keep");
    await userEvent.clear(days);
    await userEvent.type(days, "7");
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    await waitFor(() =>
      expect(
        JSON.parse(String(api.calls.find((c) => c.method === "PUT")?.body)),
      ).toEqual({ nightly_at: "03:30", keep_days: 7, include_secrets: false }),
    );
  });

  it("links to the import and shows the last one", async () => {
    setup({
      "GET /api/v1/import/sabnzbd": {
        last: {
          id: "i",
          applied_at: "2026-12-09T20:41:00Z",
          rollback_available: true,
          summary: {
            servers: [{ action: "created" }, { action: "skipped" }],
            categories: [{ action: "updated" }],
            api_keys: null,
          },
        },
      },
    });
    expect(
      await screen.findByText(
        /1 servers, 0 keys, 1 categories · rollback copy kept/,
      ),
    ).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "Open import" }).getAttribute("href"),
    ).toBe("#/import");
  });
});
