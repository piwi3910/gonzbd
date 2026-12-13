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

// GONZBD-156: the backup folder and the include-secrets switch are settings,
// secrets are encrypted with a passphrase asked for when it is needed, and the
// passphrase is never kept by the page.

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const settingsOn = {
  nightly_at: "12:00",
  keep_days: 14,
  folder: "/config/backups",
  default_folder: "/config/backups",
  include_secrets: true,
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings-backup" param="" />);
  return api;
}

const bodyOf = (c?: { body?: unknown }) => JSON.parse(String(c?.body));
const puts = (api: ReturnType<typeof mockApi>) =>
  api.calls.filter((c) => c.method === "PUT");
const posts = (api: ReturnType<typeof mockApi>, path: string) =>
  api.calls.filter((c) => c.method === "POST" && c.path === path);

const encryptedPreview = {
  ...restorePreview,
  name: "gonzbd-2026-12-12.tar.gz",
  secrets: "encrypted",
};

describe("Backup folder and include secrets", () => {
  it("edits the folder, sends it only when changed, and shows a refusal on the field", async () => {
    const api = setup({
      "PUT /api/v1/settings/backup": () =>
        new Response(
          JSON.stringify({
            error: "invalid backup folder",
            detail: "it is inside /downloads/complete, which holds downloads",
            field: "folder",
          }),
          { status: 400 },
        ),
    });
    const folder = (await screen.findByLabelText(
      "Backup folder",
    )) as HTMLInputElement;
    await waitFor(() => expect(folder.value).toBe("/config/backups"));
    expect(folder.readOnly).toBe(false);

    // A relative path is refused before it is sent.
    await userEvent.clear(folder);
    await userEvent.type(folder, "backups/here");
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    expect(
      await screen.findByText("Use an absolute path, one that starts with /."),
    ).toBeTruthy();
    expect(puts(api)).toHaveLength(0);

    // The server's refusal is shown on the folder field.
    await userEvent.clear(folder);
    await userEvent.type(folder, "/downloads/complete/backups");
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    expect(
      await screen.findByText(/inside \/downloads\/complete/),
    ).toBeTruthy();
    expect(bodyOf(puts(api)[0])).toMatchObject({
      folder: "/downloads/complete/backups",
    });
  });

  it("does not send the folder when it was not changed, and sends an empty one to go back to the default", async () => {
    const api = setup({
      "PUT /api/v1/settings/backup": settingsOn,
    });
    const folder = (await screen.findByLabelText(
      "Backup folder",
    )) as HTMLInputElement;
    await waitFor(() => expect(folder.value).toBe("/config/backups"));
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect("folder" in bodyOf(puts(api)[0])).toBe(false);

    await userEvent.clear(folder);
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(2));
    expect(bodyOf(puts(api)[1]).folder).toBe("");
  });

  it("has Include secrets off by default and saves it when turned on", async () => {
    const api = setup({ "PUT /api/v1/settings/backup": settingsOn });
    const sw = (await screen.findByRole("switch", {
      name: "Include secrets",
    })) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    await userEvent.click(sw);
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(bodyOf(puts(api)[0]).include_secrets).toBe(true);
  });
});

describe("Back up now with secrets", () => {
  it("makes a backup without secrets and without a prompt while the switch is off", async () => {
    const api = setup({
      "POST /api/v1/backups": { name: "backup-1.tar.gz", kind: "manual" },
    });
    await screen.findByText("gonzbd-2026-12-12.tar.gz");
    await userEvent.click(
      screen.getAllByRole("button", { name: "Back up now" }).slice(-1)[0]!,
    );
    await waitFor(() => expect(posts(api, "/api/v1/backups")).toHaveLength(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(bodyOf(posts(api, "/api/v1/backups")[0])).toEqual({
      include_secrets: false,
    });
  });

  it("asks for a passphrase twice when the switch is on and sends it once", async () => {
    const api = setup({
      "GET /api/v1/settings/backup": settingsOn,
      "POST /api/v1/backups": { name: "backup-2.tar.gz", kind: "manual" },
    });
    await screen.findByText("gonzbd-2026-12-12.tar.gz");
    await userEvent.click(
      screen.getAllByRole("button", { name: "Back up now" }).slice(-1)[0]!,
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Passphrase for secrets",
    });
    expect(within(dlg).getByText(/does not store it/)).toBeTruthy();
    const confirm = () =>
      userEvent.click(
        within(dlg).getByRole("button", { name: "Back up with secrets" }),
      );
    // Too short, then not the same: nothing is sent.
    await userEvent.type(within(dlg).getByLabelText("Passphrase"), "short");
    await confirm();
    expect(await within(dlg).findByText(/at least 8 characters/)).toBeTruthy();
    await userEvent.clear(within(dlg).getByLabelText("Passphrase"));
    await userEvent.type(
      within(dlg).getByLabelText("Passphrase"),
      "fake passphrase 1",
    );
    await userEvent.type(
      within(dlg).getByLabelText("Repeat passphrase"),
      "fake passphrase 2",
    );
    await confirm();
    expect(await within(dlg).findByText(/not the same/)).toBeTruthy();
    expect(posts(api, "/api/v1/backups")).toHaveLength(0);

    await userEvent.clear(within(dlg).getByLabelText("Repeat passphrase"));
    await userEvent.type(
      within(dlg).getByLabelText("Repeat passphrase"),
      "fake passphrase 1",
    );
    await confirm();
    await waitFor(() => expect(posts(api, "/api/v1/backups")).toHaveLength(1));
    expect(bodyOf(posts(api, "/api/v1/backups")[0])).toEqual({
      include_secrets: true,
      passphrase: "fake passphrase 1",
    });
    expect(screen.queryByRole("dialog")).toBeNull();
    // The page keeps no copy: nothing is stored in the browser.
    expect(JSON.stringify({ ...localStorage })).not.toContain(
      "fake passphrase",
    );
    expect(JSON.stringify({ ...sessionStorage })).not.toContain(
      "fake passphrase",
    );
  });
});

describe("Restore with encrypted secrets", () => {
  const restoreRoute = (
    result: unknown,
    onApply?: (body: Record<string, unknown>) => Response | undefined,
  ) => ({
    "POST /api/v1/backups/gonzbd-2026-12-12.tar.gz/restore": ({
      init,
    }: {
      init?: RequestInit;
    }) => {
      const body = JSON.parse(String(init?.body));
      if (body.dry_run) return encryptedPreview;
      return onApply?.(body) ?? result;
    },
  });
  const open = async () => {
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Restore gonzbd-2026-12-12.tar.gz",
      }),
    );
    return screen.findByRole("dialog", { name: /Restore/ });
  };

  it("shows the passphrase field only for an encrypted backup and sends the passphrase with the restore", async () => {
    const api = setup(
      restoreRoute({
        restored: true,
        name: "gonzbd-2026-12-12.tar.gz",
        previous_backup: "pre-restore-1.tar.gz",
        was_paused: false,
        resumed: true,
        requeued: 0,
        secrets_restored: true,
      }),
    );
    const dlg = await open();
    const field = (await within(dlg).findByLabelText(
      "Passphrase for secrets",
    )) as HTMLInputElement;
    expect(field.type).toBe("password");
    await userEvent.type(field, "fake passphrase 1");
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(
      await within(dlg).findByText(/restored from the backup/),
    ).toBeTruthy();
    const bodies = api.calls
      .filter((c) => c.method === "POST" && c.path.endsWith("/restore"))
      .map(bodyOf);
    expect(bodies).toEqual([
      { dry_run: true },
      { dry_run: false, passphrase: "fake passphrase 1" },
    ]);
    // The field is gone from the finished dialog.
    expect(within(dlg).queryByLabelText("Passphrase for secrets")).toBeNull();
  });

  it("restores without a passphrase, keeping the secrets in use", async () => {
    const api = setup(
      restoreRoute({
        restored: true,
        name: "gonzbd-2026-12-12.tar.gz",
        previous_backup: "",
        was_paused: false,
        resumed: true,
        requeued: 0,
        secrets_kept: true,
      }),
    );
    const dlg = await open();
    await userEvent.click(
      await within(dlg).findByRole("button", { name: "Restore" }),
    );
    expect(
      await within(dlg).findByText(/in use before were kept/),
    ).toBeTruthy();
    const apply = api.calls
      .filter((c) => c.method === "POST" && c.path.endsWith("/restore"))
      .map(bodyOf)[1];
    expect(apply).toEqual({ dry_run: false });
  });

  it("shows a wrong passphrase on the field and lets it be typed again", async () => {
    let n = 0;
    setup(
      restoreRoute(
        {
          restored: true,
          name: "gonzbd-2026-12-12.tar.gz",
          previous_backup: "",
          was_paused: false,
          resumed: true,
          requeued: 0,
          secrets_restored: true,
        },
        () =>
          ++n === 1
            ? new Response(
                JSON.stringify({
                  error: "wrong passphrase",
                  detail:
                    "the passphrase does not decrypt the secrets in this backup",
                  field: "passphrase",
                }),
                { status: 400 },
              )
            : undefined,
      ),
    );
    const dlg = await open();
    const field = await within(dlg).findByLabelText("Passphrase for secrets");
    await userEvent.type(field, "fake WRONG passphrase");
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(
      await within(dlg).findByText(/does not decrypt the secrets/),
    ).toBeTruthy();
    // Still on the compare step, with the Restore button available again.
    expect(
      within(dlg).queryByText("This backup cannot be restored"),
    ).toBeNull();
    const again = within(dlg).getByLabelText("Passphrase for secrets");
    await userEvent.clear(again);
    await userEvent.type(again, "fake passphrase 1");
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(await within(dlg).findByText("Restored")).toBeTruthy();
  });
});
