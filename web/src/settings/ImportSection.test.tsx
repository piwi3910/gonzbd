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
import { ImportSection } from "./ImportSection.tsx";

const preview = {
  token: "tok-1",
  servers: [
    {
      key: "servers/a",
      name: "Eweka",
      host: "news.eweka.nl",
      port: 563,
      tls: true,
      username: "me",
      password: "********",
      importable: true,
      duplicate: false,
      selected: true,
    },
    {
      key: "servers/b",
      name: "Old",
      host: "old.example",
      port: 119,
      tls: false,
      username: "",
      password: "",
      importable: false,
      problem: "no host name",
      duplicate: false,
      selected: false,
    },
    {
      key: "servers/c",
      name: "Dup",
      host: "dup.example",
      port: 563,
      tls: true,
      username: "x",
      password: "********",
      importable: true,
      duplicate: true,
      duplicate_of: "Dup server",
      selected: true,
    },
  ],
  categories: [
    { name: "tv", dir: "tv", exists: true, selected: true },
    { name: "movies", dir: "movies", exists: false, selected: false },
  ],
  api_keys: [
    {
      scope: "main",
      value: "************1234",
      present: true,
      conflict: true,
      selected: false,
    },
  ],
  paths: [
    {
      setting: "complete_dir",
      value: "/mnt/old",
      target: "complete dir",
      current: "/downloads/complete",
      conflict: true,
    },
  ],
  bandwidth: {
    raw: "80%",
    percent: 80,
    bytes_per_second: 10485760,
    current: 0,
    conflict: false,
    selected: true,
  },
  items: [
    {
      area: "server",
      name: "Eweka",
      setting: "host",
      status: "supported",
      value: "news.eweka.nl",
    },
    {
      area: "script",
      setting: "script_dir",
      status: "unsupported",
      reason: "scripts are never run",
    },
    {
      area: "category",
      name: "tv",
      setting: "dir",
      status: "changed",
      target: "relative to the complete folder",
    },
  ],
  conflicts: [
    {
      kind: "api_key",
      subject: "main API key",
      detail: "differs from the key in use",
    },
  ],
  warnings: ["Servers: passwords are masked here but imported in full."],
  counts: { supported: 5, unsupported: 2, changed: 1 },
};

const result = {
  import_id: "imp-1",
  servers: [{ name: "Eweka", action: "created" }],
  categories: [{ name: "tv", action: "updated" }],
  api_keys: [
    { name: "main", action: "skipped", reason: "kept the key in use" },
  ],
  server_checks: [
    {
      name: "Eweka",
      host: "news.eweka.nl",
      port: 563,
      ok: false,
      stage: "auth",
      message: "The server rejected the login",
    },
  ],
  path_checks: [
    {
      role: "complete",
      path: "/downloads/complete",
      ok: true,
      message: "writable",
    },
  ],
  rollback_available: true,
  warnings: [],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/import/sabnzbd": { last: null, rollback_available: false },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<ImportSection />);
  return api;
}

async function upload() {
  const file = new File(["[misc]\n"], "sabnzbd.ini", { type: "text/plain" });
  await userEvent.upload(
    await screen.findByLabelText("SABnzbd config file (sabnzbd.ini)"),
    file,
  );
  await userEvent.click(screen.getByRole("button", { name: "Preview import" }));
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Import section", () => {
  // The upload must be multipart with the file in the "file" field, and the preview must show every group.
  it("uploads the ini and shows the preview with counts, conflicts, warnings and masked keys", async () => {
    const { calls } = setup({ "POST /api/v1/import/sabnzbd/preview": preview });
    await upload();
    expect(
      await screen.findByText(
        /5 settings supported, 1 changed, 2 not imported/,
      ),
    ).toBeTruthy();
    const post = calls.find(
      (c) => c.path === "/api/v1/import/sabnzbd/preview",
    )!;
    expect((post.body as FormData).get("file")).toBeInstanceOf(File);
    expect(
      screen.getByText(
        "Servers: passwords are masked here but imported in full.",
      ),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { name: "Conflicts to look at" })
        .parentElement?.textContent,
    ).toContain("main API key: differs from the key in use");
    expect(screen.getByText("************1234")).toBeTruthy();
    expect(
      screen.getByText("Replaces the existing server Dup server."),
    ).toBeTruthy();
    expect(screen.getByText("no host name")).toBeTruthy();
    expect(
      screen.getByRole("checkbox", { name: "Import server Old" }),
    ).toHaveProperty("disabled", true);
    expect(screen.getByText("Not imported")).toBeTruthy();
    expect(screen.getByText("Supported")).toBeTruthy();
    expect(screen.getByText("Changed")).toBeTruthy();
    expect(screen.getByText(/gonzbd uses \/downloads\/complete/)).toBeTruthy();
  });

  // Apply must send exactly what the user ticked: the default selection, minus and plus their changes.
  it("applies the chosen servers, categories, key replacement and speed limit", async () => {
    const { calls } = setup({
      "POST /api/v1/import/sabnzbd/preview": preview,
      "POST /api/v1/import/sabnzbd/apply": result,
    });
    await upload();
    await userEvent.click(
      await screen.findByRole("checkbox", { name: "Import server Dup" }),
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Import category movies" }),
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Replace the API keys in use/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Import selected" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.path.endsWith("/apply"))).toBe(true),
    );
    const body = JSON.parse(
      calls.find((c) => c.path.endsWith("/apply"))!.body as string,
    );
    expect(body).toEqual({
      token: "tok-1",
      servers: ["servers/a"],
      categories: ["tv", "movies"],
      replace_api_keys: true,
      bandwidth: true,
    });
  });

  // After apply the user needs the per-item outcome, the connection checks and a way back.
  it("shows the results with the server check and rolls back", async () => {
    const { calls } = setup({
      "POST /api/v1/import/sabnzbd/preview": preview,
      "POST /api/v1/import/sabnzbd/apply": result,
      "POST /api/v1/import/sabnzbd/rollback": {
        import_id: "imp-1",
        rolled_back_at: "2026-07-01T10:00:00Z",
      },
    });
    await upload();
    await userEvent.click(
      await screen.findByRole("button", { name: "Import selected" }),
    );
    expect(await screen.findByText("Import finished.")).toBeTruthy();
    expect(screen.getByText("created")).toBeTruthy();
    expect(screen.getByText("kept the key in use")).toBeTruthy();
    expect(
      screen.getByText(
        /Eweka \(news.eweka.nl:563\): failed\. The server rejected the login/,
      ),
    ).toBeTruthy();
    expect(screen.getByText(/writable/)).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Roll back this import" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.path.endsWith("/rollback"))).toBe(true),
    );
    expect(
      JSON.parse(
        calls.find((c) => c.path.endsWith("/rollback"))!.body as string,
      ),
    ).toEqual({ id: "imp-1" });
    expect(await screen.findByText(/The import was rolled back/)).toBeTruthy();
  });

  // Nothing ticked means nothing to apply; the button must say so rather than send an empty import.
  it("disables the import when nothing is chosen", async () => {
    setup({
      "POST /api/v1/import/sabnzbd/preview": {
        ...preview,
        servers: [],
        categories: [],
        api_keys: [],
        bandwidth: undefined,
      },
    });
    await upload();
    const button = await screen.findByRole("button", {
      name: "Import selected",
    });
    expect(button).toHaveProperty("disabled", true);
    expect(
      screen.getByText("Choose at least one thing to import."),
    ).toBeTruthy();
  });

  // Cancelling a preview must release the server-side token and return to the upload step.
  it("cancels the preview", async () => {
    const { calls } = setup({
      "POST /api/v1/import/sabnzbd/preview": preview,
      "POST /api/v1/import/sabnzbd/cancel": { cancelled: true },
    });
    await upload();
    await userEvent.click(
      await screen.findByRole("button", { name: "Cancel" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.path.endsWith("/cancel"))).toBe(true),
    );
    expect(
      JSON.parse(calls.find((c) => c.path.endsWith("/cancel"))!.body as string),
    ).toEqual({ token: "tok-1" });
    expect(
      await screen.findByRole("button", { name: "Preview import" }),
    ).toBeTruthy();
  });

  // A file that is not a sabnzbd.ini must show the server's reason next to the upload field.
  it("shows an upload error inline", async () => {
    setup({
      "POST /api/v1/import/sabnzbd/preview": new Response(
        JSON.stringify({ error: "this does not look like a sabnzbd.ini" }),
        { status: 422 },
      ),
    });
    await upload();
    const err = await screen.findByText(
      "this does not look like a sabnzbd.ini",
    );
    expect(
      screen
        .getByLabelText("SABnzbd config file (sabnzbd.ini)")
        .getAttribute("aria-describedby"),
    ).toBe(err.id);
  });

  // Choosing no file must be caught before any request.
  it("asks for a file first", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Preview import" }),
    );
    expect(
      screen.getByText("Choose your sabnzbd.ini file first."),
    ).toBeTruthy();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  // A previous import that can still be undone is offered on return to the page.
  it("offers to roll back the last import", async () => {
    const api = mockApi({
      "GET /api/v1/import/sabnzbd": {
        last: {
          id: "imp-0",
          applied_at: "2026-06-30T10:00:00Z",
          rollback_available: true,
        },
        rollback_available: true,
      },
      "POST /api/v1/import/sabnzbd/rollback": {},
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<ImportSection />);
    const panel = (
      await screen.findByRole("heading", { name: "Last import" })
    ).closest("div")!;
    await userEvent.click(
      within(panel).getByRole("button", { name: "Roll back this import" }),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.path.endsWith("/rollback"))).toBe(true),
    );
    expect(
      JSON.parse(
        api.calls.find((c) => c.path.endsWith("/rollback"))!.body as string,
      ),
    ).toEqual({ id: "imp-0" });
  });
});
