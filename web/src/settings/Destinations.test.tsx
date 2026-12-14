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
import {
  baseRoutes,
  destinations,
  remoteBackups,
  restorePreview,
} from "./testFixtures.ts";

// GONZBD-213: backups are copied to remote destinations. The page lists them
// with the result of the last upload, never shows a credential, pins an SFTP
// host key from the first connection test, and downloads a backup from a
// destination into the normal restore dialog.

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/backup-destinations": destinations,
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings-backup" param="" />);
  return api;
}

const bodyOf = (c?: { body?: unknown }) => JSON.parse(String(c?.body));
const calls = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  api.calls.filter((c) => c.method === method && c.path === path);

async function card() {
  const heading = await screen.findByRole("heading", {
    name: "Remote destinations",
  });
  return heading.closest("section") as HTMLElement;
}

describe("Remote destinations list", () => {
  it("lists each destination with its last result and retention, and shows no credential", async () => {
    setup();
    const c = within(await card());
    expect(await c.findByText("Offsite bucket")).toBeTruthy();
    expect(c.getByText("s3://gonzbd-backups/kw")).toBeTruthy();
    expect(c.getByText("Uploaded")).toBeTruthy();
    expect(c.getByText("Keeps newest 14")).toBeTruthy();
    expect(c.getByText("Failed")).toBeTruthy();
    expect(
      c.getByText("dial tcp 192.168.1.20:22: connect: no route to host"),
    ).toBeTruthy();
    expect(c.getByText("Keeps newer than 30 days")).toBeTruthy();
    // The mask is not even printed in the list.
    expect(document.body.textContent).not.toContain("********");
  });

  it("says so when there is none", async () => {
    setup({
      "GET /api/v1/backup-destinations": { kinds: [], destinations: [] },
    });
    const c = within(await card());
    expect(await c.findByText(/No remote destinations/)).toBeTruthy();
  });

  it("removes a destination after a confirmation and says the backups there stay", async () => {
    const api = setup({
      "DELETE /api/v1/backup-destinations/dst_b2": { deleted: "dst_b2" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove NAS" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Remove NAS?" });
    expect(within(dlg).getByText(/are not deleted/)).toBeTruthy();
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove destination" }),
    );
    await waitFor(() =>
      expect(
        calls(api, "DELETE", "/api/v1/backup-destinations/dst_b2"),
      ).toHaveLength(1),
    );
  });
});

describe("Adding a destination", () => {
  it("pins the SFTP host key from the first test, refuses to save before, and sends no mask for a new secret", async () => {
    const api = setup({
      "POST /api/v1/backup-destinations/test": {
        ok: true,
        steps: [
          { name: "connect", ok: true },
          { name: "write", ok: true },
          { name: "read", ok: true },
          { name: "delete", ok: true },
        ],
        host_key: "SHA256:abcDEF123",
        host_key_matches_pin: true,
      },
      "POST /api/v1/backup-destinations": { id: "dst_new" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add destination" }),
    );
    await userEvent.type(await screen.findByLabelText("Name"), "Home NAS");
    await userEvent.type(screen.getByLabelText("Host"), "nas.lan");
    await userEvent.type(screen.getByLabelText("User name"), "gonzbd");
    await userEvent.type(screen.getByLabelText("Password"), "FAKE-sftp-pass");

    // Saving before the host key is pinned is refused on the page.
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText(/Test the connection first/)).toBeTruthy();
    expect(calls(api, "POST", "/api/v1/backup-destinations")).toHaveLength(0);

    await userEvent.click(
      screen.getByRole("button", { name: "Test connection" }),
    );
    const result = await screen.findByRole("status", {
      name: "Connection test result",
    });
    expect(within(result).getByText("Write a test file")).toBeTruthy();
    expect(within(result).getByText(/The destination works/)).toBeTruthy();
    expect(screen.getByLabelText("Pinned host key").textContent).toBe(
      "SHA256:abcDEF123",
    );
    // The test sent what was typed, without a pinned key yet.
    const tested = bodyOf(
      calls(api, "POST", "/api/v1/backup-destinations/test")[0],
    );
    expect(tested.config.host_key).toBeUndefined();
    expect(tested.secrets.password).toBe("FAKE-sftp-pass");

    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(calls(api, "POST", "/api/v1/backup-destinations")).toHaveLength(1),
    );
    const saved = bodyOf(calls(api, "POST", "/api/v1/backup-destinations")[0]);
    expect(saved).toMatchObject({
      name: "Home NAS",
      kind: "sftp",
      enabled: true,
      config: {
        host: "nas.lan",
        username: "gonzbd",
        host_key: "SHA256:abcDEF123",
      },
      secrets: { password: "FAKE-sftp-pass", private_key: "", secret_key: "" },
    });
  });

  it("shows which step of the test failed and why, and offers to pin an untrusted certificate", async () => {
    const api = setup({
      "POST /api/v1/backup-destinations/test": {
        ok: false,
        steps: [
          {
            name: "connect",
            ok: false,
            error: "the server's certificate is not trusted (SHA-256 aa11)",
          },
        ],
        certificate: "aa11".repeat(16),
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add destination" }),
    );
    await userEvent.selectOptions(screen.getByLabelText("Type"), "ftp");
    await userEvent.type(await screen.findByLabelText("Name"), "Seedbox");
    await userEvent.type(screen.getByLabelText("Host"), "ftp.example.com");
    await userEvent.click(
      screen.getByRole("button", { name: "Test connection" }),
    );
    const result = await screen.findByRole("status", {
      name: "Connection test result",
    });
    expect(within(result).getByText(/certificate is not trusted/)).toBeTruthy();
    // Steps after the failed one are shown as not run, not as passed.
    expect(result.querySelectorAll("li.skipped")).toHaveLength(3);
    await userEvent.click(
      within(result).getByRole("button", { name: "Pin this certificate" }),
    );
    expect(
      (screen.getByLabelText("Certificate pin") as HTMLInputElement).value,
    ).toBe("aa11".repeat(16));
    expect(
      bodyOf(calls(api, "POST", "/api/v1/backup-destinations/test")[0]),
    ).toMatchObject({
      kind: "ftp",
      config: { tls: "explicit" },
    });
  });

  it("checks the form before sending and shows a field the server refuses", async () => {
    const api = setup({
      "POST /api/v1/backup-destinations": () =>
        new Response(
          JSON.stringify({
            error: "invalid destination",
            detail: "that is the folder gonzbd keeps its own backups in",
            field: "path",
          }),
          { status: 400 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add destination" }),
    );
    await userEvent.selectOptions(screen.getByLabelText("Type"), "folder");
    await userEvent.type(await screen.findByLabelText("Name"), "Mount");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(
      await screen.findByText("Use an absolute path, one that starts with /."),
    ).toBeTruthy();
    expect(calls(api, "POST", "/api/v1/backup-destinations")).toHaveLength(0);

    await userEvent.type(screen.getByLabelText("Folder"), "/config/backups");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText(/keeps its own backups in/)).toBeTruthy();
  });
});

describe("Editing a destination", () => {
  it("shows a stored secret as a mask and sends the mask back to keep it", async () => {
    const api = setup({
      "PUT /api/v1/backup-destinations/dst_a1": destinations.destinations[0],
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Offsite bucket" }),
    );
    const secret = (await screen.findByLabelText(
      "Secret key",
    )) as HTMLInputElement;
    expect(secret.type).toBe("password");
    expect(secret.value).toBe("********");
    // The type of a stored destination cannot be changed.
    expect((screen.getByLabelText("Type") as HTMLSelectElement).disabled).toBe(
      true,
    );
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        calls(api, "PUT", "/api/v1/backup-destinations/dst_a1"),
      ).toHaveLength(1),
    );
    const sent = bodyOf(
      calls(api, "PUT", "/api/v1/backup-destinations/dst_a1")[0],
    );
    expect(sent.secrets.secret_key).toBe("********");
    expect(sent).toMatchObject({
      keep_count: 14,
      keep_days: 0,
      before_upgrade: true,
    });
  });

  it("lets the SFTP key be replaced when the server saw another", async () => {
    setup({
      "POST /api/v1/backup-destinations/test": {
        ok: false,
        steps: [
          {
            name: "connect",
            ok: false,
            error: "host key is not the pinned one",
          },
        ],
        host_key: "SHA256:other",
        host_key_matches_pin: false,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit NAS" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Test connection" }),
    );
    expect(
      await screen.findByText("The server's host key changed"),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Pin the new key" }),
    );
    expect(screen.getByLabelText("Pinned host key").textContent).toBe(
      "SHA256:other",
    );
  });
});

describe("Restoring from a destination", () => {
  it("lists what is there, downloads one and opens the normal restore dialog on it", async () => {
    const api = setup({
      "GET /api/v1/backup-destinations/dst_a1/backups": remoteBackups,
      "POST /api/v1/backup-destinations/dst_a1/backups/nightly-20261201T110000Z.tar.gz/fetch":
        {
          name: "nightly-20261201T110000Z.tar.gz",
          kind: "nightly",
          size: 2097152,
          created_at: "2026-12-01T11:00:00Z",
          app_version: "0.8.4",
          schema_version: 137,
        },
      "POST /api/v1/backups/nightly-20261201T110000Z.tar.gz/restore": {
        ...restorePreview,
        name: "nightly-20261201T110000Z.tar.gz",
        kind: "nightly",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Backups on Offsite bucket" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Backups on Offsite bucket",
    });
    expect(
      await within(dlg).findByText("nightly-20261212T110000Z.tar.gz"),
    ).toBeTruthy();
    // One is local already; the other has to be downloaded first.
    expect(
      within(dlg).getByRole("button", {
        name: "Restore nightly-20261212T110000Z.tar.gz",
      }),
    ).toBeTruthy();
    await userEvent.click(
      within(dlg).getByRole("button", {
        name: "Download nightly-20261201T110000Z.tar.gz",
      }),
    );
    expect(
      await screen.findByRole("dialog", {
        name: "Restore nightly-20261201T110000Z.tar.gz?",
      }),
    ).toBeTruthy();
    expect(
      calls(
        api,
        "POST",
        "/api/v1/backup-destinations/dst_a1/backups/nightly-20261201T110000Z.tar.gz/fetch",
      ),
    ).toHaveLength(1);
    expect(
      bodyOf(
        calls(
          api,
          "POST",
          "/api/v1/backups/nightly-20261201T110000Z.tar.gz/restore",
        )[0],
      ),
    ).toEqual({
      dry_run: true,
    });
  });

  it("says why a destination cannot be listed", async () => {
    setup({
      "GET /api/v1/backup-destinations/dst_b2/backups": () =>
        new Response(
          JSON.stringify({
            error: "the destination could not be reached",
            detail: "dial tcp: no route to host",
          }),
          { status: 502 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Backups on NAS" }),
    );
    expect(
      await screen.findByText(/Could not list the backups there/),
    ).toBeTruthy();
  });
});
