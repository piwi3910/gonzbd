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

// GONZBD-226: remote sources are the servers remote file downloads pull from. The page lists them
// without any credential, tests access with the Test button (pinning an SFTP host key from the first
// test), keeps a stored credential when the mask is sent back, and saves the watched folder with the
// delete of the remote copy off unless it is switched on.

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

const MASK = "********";

const seedbox = {
  id: "rs_1",
  name: "Seedbox FTP",
  kind: "ftp",
  max_parallel: 3,
  config: {
    host: "seed.example.net",
    username: "me",
    path: "/files",
    tls: "explicit",
  },
  secrets: {
    password: MASK,
    private_key: "",
    key_passphrase: "",
    secret_key: "",
  },
  watch: {
    enabled: true,
    path: "incoming",
    category: "tv",
    interval_seconds: 60,
    delete_remote: false,
    error: "the watched folder is not on the server",
  },
  location: "ftp://seed.example.net/files",
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/downloads": {
      cancel_policy: "retain",
      http_connections_per_host: 4,
      http_bandwidth_limit: 0,
      remote_bandwidth_limit: 0,
    },
    "GET /api/v1/settings/http-sites": { sites: [] },
    "GET /api/v1/remote-sources": {
      sources: [seedbox],
      kinds: ["ftp", "sftp", "webdav", "s3"],
    },
    "PUT /api/v1/settings/downloads": {},
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="downloads" />);
  return api;
}

const bodyOf = (c?: { body?: unknown }) => JSON.parse(String(c?.body));
const calls = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  api.calls.filter((c) => c.method === method && c.path === path);

async function section() {
  const heading = await screen.findByRole("heading", {
    name: "Remote sources",
  });
  return heading.closest("section") as HTMLElement;
}

describe("Remote sources", () => {
  it("lists the sources with their address and shows no credential", async () => {
    // Fails if a stored credential reaches the page, or a source is listed without its type and address.
    setup();
    const s = within(await section());
    expect(await s.findByText("Seedbox FTP")).toBeTruthy();
    expect(s.getByText("ftp://seed.example.net/files")).toBeTruthy();
    expect(s.getByText("the watched folder is not on the server")).toBeTruthy();
    expect(document.body.textContent).not.toContain(MASK);
  });

  it("tests access with the Test button and shows each step with its reason", async () => {
    // Fails if the test sends something other than the form (with the mask kept for a stored password), or a failed step is not shown with its error.
    const api = setup({
      "POST /api/v1/remote-sources/test": {
        ok: false,
        steps: [
          { name: "connect", ok: true },
          { name: "list", ok: false, error: "no such file or folder: /files" },
        ],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Seedbox FTP" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Test connection" }),
    );
    const result = await screen.findByRole("status", {
      name: "Connection test result",
    });
    expect(within(result).getByText("Connect and sign in")).toBeTruthy();
    expect(
      within(result).getByText("no such file or folder: /files"),
    ).toBeTruthy();
    const sent = bodyOf(calls(api, "POST", "/api/v1/remote-sources/test")[0]);
    expect(sent).toMatchObject({
      id: "rs_1",
      kind: "ftp",
      secrets: { password: MASK },
      config: { host: "seed.example.net", path: "/files" },
      watch: { enabled: true, path: "incoming", delete_remote: false },
    });
  });

  it("pins the SFTP host key from the first test and refuses to save without it", async () => {
    // Fails if an SFTP source can be saved before its host key was seen, or the key a test showed is not what is saved.
    const api = setup({
      "POST /api/v1/remote-sources/test": {
        ok: true,
        steps: [
          { name: "connect", ok: true },
          { name: "list", ok: true },
        ],
        host_key: "SHA256:abcdefg",
        host_key_matches_pin: true,
      },
      "POST /api/v1/remote-sources": {},
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add source" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Box");
    await userEvent.type(screen.getByLabelText("Host"), "ssh.example.net");
    await userEvent.type(screen.getByLabelText("User name"), "me");
    await userEvent.type(screen.getByLabelText("Password"), "hunter2");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText(/Test the connection first/)).toBeTruthy();
    expect(calls(api, "POST", "/api/v1/remote-sources")).toHaveLength(0);
    await userEvent.click(
      screen.getByRole("button", { name: "Test connection" }),
    );
    expect(await screen.findByText("SHA256:abcdefg")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(calls(api, "POST", "/api/v1/remote-sources")).toHaveLength(1),
    );
    expect(
      bodyOf(calls(api, "POST", "/api/v1/remote-sources")[0]),
    ).toMatchObject({
      name: "Box",
      kind: "sftp",
      secrets: { password: "hunter2" },
      config: { host: "ssh.example.net", host_key: "SHA256:abcdefg" },
      // The remote copy is never deleted unless the user switches that on.
      watch: { enabled: false, delete_remote: false },
    });
  });

  it("keeps the stored password when saved with the mask, and saves the watched folder options", async () => {
    // Fails if editing a source without retyping its password sends anything but the mask, or the delete switch is on without being switched on.
    const api = setup({ "PUT /api/v1/remote-sources/rs_1": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Seedbox FTP" }),
    );
    const delSwitch = screen.getByRole("switch", {
      name: /Delete the remote copy once the download is published/,
    }) as HTMLInputElement;
    expect(delSwitch.checked).toBe(false);
    await userEvent.click(delSwitch);
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(calls(api, "PUT", "/api/v1/remote-sources/rs_1")).toHaveLength(1),
    );
    expect(
      bodyOf(calls(api, "PUT", "/api/v1/remote-sources/rs_1")[0]),
    ).toMatchObject({
      secrets: { password: MASK },
      max_parallel: 3,
      watch: {
        enabled: true,
        path: "incoming",
        category: "tv",
        interval_seconds: 60,
        delete_remote: true,
      },
    });
  });

  it("removes a source after confirming", async () => {
    // Fails if a source is removed without the confirmation, or the wrong one is asked for.
    const api = setup({
      "DELETE /api/v1/remote-sources/rs_1": { deleted: "rs_1" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove Seedbox FTP" }),
    );
    expect(calls(api, "DELETE", "/api/v1/remote-sources/rs_1")).toHaveLength(0);
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove source" }),
    );
    await waitFor(() =>
      expect(calls(api, "DELETE", "/api/v1/remote-sources/rs_1")).toHaveLength(
        1,
      ),
    );
  });

  it("saves the speed limit of the remote downloads", async () => {
    // Fails if the limit is not sent as remote_bandwidth_limit in bytes per second.
    const api = setup();
    const form = await screen.findByRole("form", {
      name: "Remote file downloads",
    });
    const limit = within(form).getByLabelText("Speed limit");
    await userEvent.clear(limit);
    await userEvent.type(limit, "3");
    await userEvent.click(
      screen.getByRole("button", { name: "Save speed limit" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.method === "PUT" &&
            c.path === "/api/v1/settings/downloads" &&
            String(c.body).includes("remote_bandwidth_limit"),
        )?.body,
      ).toBe(JSON.stringify({ remote_bandwidth_limit: 3 * 1024 * 1024 })),
    );
  });
});
