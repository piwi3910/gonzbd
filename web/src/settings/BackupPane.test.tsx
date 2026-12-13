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

// GONZBD-156, GONZBD-161: the backup folder is a setting, every backup holds
// the secrets sealed with the instance backup key (or a passphrase typed for
// one backup), the backup key is shown only after signing in again, and
// neither the passphrase nor the key is kept by the page.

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
  key_id: "a1b2c3d4e5f60718",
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

describe("Backup folder", () => {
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

  it("has no Include secrets switch, and sends nothing about secrets when saving", async () => {
    const api = setup({ "PUT /api/v1/settings/backup": settingsOn });
    await screen.findByLabelText("Backup folder");
    expect(
      screen.queryByRole("switch", { name: "Include secrets" }),
    ).toBeNull();
    expect(
      screen.getByText(/encrypted by this instance's backup key/),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Save automatic backups" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect("include_secrets" in bodyOf(puts(api)[0])).toBe(false);
  });
});

describe("Back up now", () => {
  it("makes a backup at once, with no prompt and no body: the secrets go in sealed with the backup key", async () => {
    const api = setup({
      "POST /api/v1/backups": { name: "backup-1.tar.gz", kind: "manual" },
    });
    await screen.findByText("gonzbd-2026-12-12.tar.gz");
    await userEvent.click(
      screen.getAllByRole("button", { name: "Back up now" }).slice(-1)[0]!,
    );
    await waitFor(() => expect(posts(api, "/api/v1/backups")).toHaveLength(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(posts(api, "/api/v1/backups")[0]?.body ?? null).toBeNull();
  });

  it("seals with a passphrase instead when asked: twice, then sent once", async () => {
    const api = setup({
      "POST /api/v1/backups": { name: "backup-2.tar.gz", kind: "manual" },
    });
    await screen.findByText("gonzbd-2026-12-12.tar.gz");
    await userEvent.click(
      screen.getByRole("button", { name: "Seal with a passphrase instead" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Seal with a passphrase",
    });
    expect(within(dlg).getByText(/does not store/)).toBeTruthy();
    const confirm = () =>
      userEvent.click(
        within(dlg).getByRole("button", { name: "Back up with passphrase" }),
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

describe("Backup key", () => {
  const KEY = "ab".repeat(32);

  it("shows the key id, and the key only after the password is sent again (TestBackupKeyNeedsReauth)", async () => {
    let wrong = true;
    const api = setup({
      "POST /api/v1/backups/key": () =>
        wrong
          ? new Response(
              JSON.stringify({ error: "current password is incorrect" }),
              { status: 403 },
            )
          : { key_id: "a1b2c3d4e5f60718", key: KEY },
    });
    expect(
      await screen.findByRole("heading", { name: "Backup key" }),
    ).toBeTruthy();
    expect(screen.getByText("a1b2c3d4e5f60718")).toBeTruthy();
    expect(
      screen.getByText(/Keep a copy of the key somewhere other/),
    ).toBeTruthy();
    // Nothing on the page holds the key before signing in again.
    expect(document.body.textContent).not.toContain(KEY);
    expect(posts(api, "/api/v1/backups/key")).toHaveLength(0);

    await userEvent.click(
      screen.getByRole("button", { name: "Show backup key" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Show the backup key",
    });
    const show = within(ask).getByRole("button", { name: "Show key" });
    expect((show as HTMLButtonElement).disabled).toBe(true);
    // No two-factor field for a user without one.
    expect(within(ask).queryByLabelText("Two-factor code")).toBeNull();
    await userEvent.type(
      within(ask).getByLabelText("Current password"),
      "fake wrong password",
    );
    await userEvent.click(show);
    expect(
      await within(ask).findByText("current password is incorrect"),
    ).toBeTruthy();
    expect(document.body.textContent).not.toContain(KEY);

    wrong = false;
    await userEvent.clear(within(ask).getByLabelText("Current password"));
    await userEvent.type(
      within(ask).getByLabelText("Current password"),
      "fake right password",
    );
    await userEvent.click(show);
    const shown = (await screen.findByRole("textbox", {
      name: "Backup key",
    })) as HTMLInputElement;
    expect(shown.value).toBe(KEY);
    expect(screen.getByText("Keep a copy somewhere else")).toBeTruthy();
    expect(posts(api, "/api/v1/backups/key").map(bodyOf)).toEqual([
      { password: "fake wrong password" },
      { password: "fake right password" },
    ]);

    // Copy puts it on the clipboard; closing forgets it.
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal("navigator", { clipboard: { writeText } });
    await userEvent.click(screen.getByRole("button", { name: "Copy" }));
    await waitFor(() => expect(writeText).toHaveBeenCalledWith(KEY));
    await userEvent.click(
      screen.getAllByRole("button", { name: "Close" }).slice(-1)[0]!,
    );
    expect(document.body.textContent).not.toContain(KEY);
    expect(JSON.stringify({ ...localStorage })).not.toContain(KEY);
    expect(JSON.stringify({ ...sessionStorage })).not.toContain(KEY);
  });

  it("asks for the two-factor code too when the user has one on", async () => {
    const api = setup({
      "GET /api/v1/auth/session": { authenticated: true, totp: true },
      "POST /api/v1/backups/key": { key_id: "a1b2c3d4e5f60718", key: KEY },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Show backup key" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Show the backup key",
    });
    await userEvent.type(
      within(ask).getByLabelText("Current password"),
      "fake right password",
    );
    const show = within(ask).getByRole("button", { name: "Show key" });
    expect((show as HTMLButtonElement).disabled).toBe(true);
    await userEvent.type(
      within(ask).getByLabelText("Two-factor code"),
      "123456",
    );
    await userEvent.click(show);
    await screen.findByRole("textbox", { name: "Backup key" });
    expect(posts(api, "/api/v1/backups/key").map(bodyOf)).toEqual([
      { password: "fake right password", totp: "123456" },
    ]);
  });

  it("downloads the key as a text file named for the key id", async () => {
    setup({
      "POST /api/v1/backups/key": { key_id: "a1b2c3d4e5f60718", key: KEY },
    });
    const create = vi.fn(() => "blob:key");
    Object.assign(URL, { createObjectURL: create, revokeObjectURL: vi.fn() });
    const names: string[] = [];
    const click = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        names.push(this.download);
      });
    await userEvent.click(
      await screen.findByRole("button", { name: "Show backup key" }),
    );
    const ask = await screen.findByRole("dialog");
    await userEvent.type(
      within(ask).getByLabelText("Current password"),
      "fake",
    );
    await userEvent.click(
      within(ask).getByRole("button", { name: "Show key" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Download" }),
    );
    expect(names).toEqual(["gonzbd-backup-key-a1b2c3d4e5f60718.txt"]);
    click.mockRestore();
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

describe("Restore with the backup key", () => {
  const route = (
    preview: Record<string, unknown>,
    onApply?: (b: Record<string, unknown>) => Response | undefined,
  ) => ({
    "POST /api/v1/backups/gonzbd-2026-12-12.tar.gz/restore": ({
      init,
    }: {
      init?: RequestInit;
    }) => {
      const body = JSON.parse(String(init?.body));
      if (body.dry_run) return { ...encryptedPreview, ...preview };
      return (
        onApply?.(body) ?? {
          restored: true,
          name: "gonzbd-2026-12-12.tar.gz",
          previous_backup: "",
          was_paused: false,
          resumed: true,
          requeued: 0,
          secrets_restored: true,
        }
      );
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

  it("asks for nothing when the backup was made with this instance's key", async () => {
    const api = setup(route({ sealing: "key", secrets_open: true }));
    const dlg = await open();
    expect(
      await within(dlg).findByText(/restored without asking/),
    ).toBeTruthy();
    expect(within(dlg).queryByLabelText("Passphrase for secrets")).toBeNull();
    expect(within(dlg).queryByLabelText("Backup key for secrets")).toBeNull();
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    await within(dlg).findByText("Restored");
    const apply = api.calls
      .filter((c) => c.method === "POST" && c.path.endsWith("/restore"))
      .map(bodyOf)[1];
    expect(apply).toEqual({ dry_run: false });
  });

  it("takes a pasted backup key for a backup of another instance, and shows a wrong one on the field", async () => {
    let n = 0;
    const api = setup(
      route({ sealing: "key", secrets_open: false }, () =>
        ++n === 1
          ? new Response(
              JSON.stringify({
                error: "wrong backup key",
                detail: "the backup key does not match this backup's secrets",
                field: "key",
              }),
              { status: 400 },
            )
          : undefined,
      ),
    );
    const dlg = await open();
    const field = (await within(dlg).findByLabelText(
      "Backup key for secrets",
    )) as HTMLInputElement;
    expect(within(dlg).queryByLabelText("Passphrase for secrets")).toBeNull();
    await userEvent.type(field, " " + "cd".repeat(32) + " ");
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(await within(dlg).findByText(/does not match/)).toBeTruthy();
    const again = within(dlg).getByLabelText("Backup key for secrets");
    await userEvent.clear(again);
    await userEvent.type(again, "ab".repeat(32));
    await userEvent.click(within(dlg).getByRole("button", { name: "Restore" }));
    expect(await within(dlg).findByText("Restored")).toBeTruthy();
    const bodies = api.calls
      .filter((c) => c.method === "POST" && c.path.endsWith("/restore"))
      .map(bodyOf);
    expect(bodies).toEqual([
      { dry_run: true },
      { dry_run: false, key: "cd".repeat(32) },
      { dry_run: false, key: "ab".repeat(32) },
    ]);
  });
});
