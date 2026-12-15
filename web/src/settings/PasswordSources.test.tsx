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
import {
  PASSWORD_SOURCES,
  type PasswordSource,
  type PasswordSourcesView,
} from "./passwordSources.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const sources: PasswordSource[] = [
  {
    id: "s1",
    name: "Community list",
    kind: "url",
    url: "https://lists.example/pw.txt?REDACTED",
    path: "",
    header_name: "Authorization",
    header_value: "********",
    interval: "6h",
    enabled: true,
    count: 1234,
    fetched_at: new Date(2026, 11, 14, 9, 30).toISOString(),
    attempted_at: new Date(2026, 11, 14, 9, 30).toISOString(),
  },
  {
    id: "s2",
    name: "My own file",
    kind: "file",
    url: "",
    path: "passwords/mine.txt",
    header_name: "",
    header_value: "",
    interval: "weekly",
    enabled: false,
    count: 0,
    attempted_at: new Date(2026, 11, 14, 9, 31).toISOString(),
    last_error: "the file does not exist",
  },
];

function view(over: Partial<PasswordSourcesView> = {}): PasswordSourcesView {
  return {
    sources,
    retry_encrypted: false,
    config_dir: "/config",
    max_entries: 10000,
    max_bytes: 1048576,
    ...over,
  };
}

function setup(extra: Record<string, unknown> = {}, v = view()) {
  const api = mockApi({
    ...baseRoutes(),
    [`GET ${PASSWORD_SOURCES}`]: v,
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="pp" />);
  return api;
}

const body = (
  api: ReturnType<typeof mockApi>,
  method: string,
  path: string,
) => {
  const call = [...api.calls]
    .reverse()
    .find((c) => c.method === method && c.path === path);
  return call ? JSON.parse(String(call.body)) : undefined;
};

// GONZBD-235.1 (PasswordSources.test.tsx). Settings, Post-processing has the
// password list sources: an https address (with an optional header, sealed and
// masked) or a file in the config folder, each with a refresh interval, a
// switch, "Refresh now" and its last fetch time, entry count and last error.
describe("Password list sources", () => {
  it("lists the sources with interval, entries, last fetch and last error, and no secret", async () => {
    setup();
    const table = await screen.findByRole("table", {
      name: "Password list sources",
    });
    const rows = within(table).getAllByRole("row");
    const first = rows[1]!;
    expect(within(first).getByText("Community list")).toBeTruthy();
    expect(within(first).getByText("Every 6 hours")).toBeTruthy();
    expect(within(first).getByText("1,234 passwords")).toBeTruthy();
    expect(within(first).getByText(/2026/)).toBeTruthy();
    // The address shows without its query string.
    expect(
      within(first).getByText("https://lists.example/pw.txt?REDACTED"),
    ).toBeTruthy();
    const second = rows[2]!;
    expect(within(second).getByText("passwords/mine.txt")).toBeTruthy();
    expect(within(second).getByText("Weekly")).toBeTruthy();
    expect(within(second).getByText("Not fetched yet")).toBeTruthy();
    expect(within(second).getByText("Failed")).toBeTruthy();
    expect(within(second).getByText("the file does not exist")).toBeTruthy();
    expect(
      (
        screen.getByRole("switch", {
          name: "Use My own file",
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
    expect(document.body.textContent).not.toContain("hunter2");
  });

  it("adds a web address with a header and an interval, keeping the value out of sight", async () => {
    const api = setup({
      [`POST ${PASSWORD_SOURCES}`]: { ...sources[0], id: "s3" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add source" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Token list");
    await userEvent.type(
      screen.getByLabelText("Address"),
      "https://lists.example/p.txt?t=abc",
    );
    await userEvent.type(screen.getByLabelText("Header name"), "X-Token");
    const value = screen.getByLabelText("Header value") as HTMLInputElement;
    await userEvent.type(value, "fake-HEADER-VALUE-BBBB");
    expect(value.type).toBe("password");
    await userEvent.selectOptions(screen.getByLabelText("Refresh"), "hourly");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(body(api, "POST", PASSWORD_SOURCES)).toEqual({
        name: "Token list",
        kind: "url",
        url: "https://lists.example/p.txt?t=abc",
        path: "",
        header_name: "X-Token",
        header_value: "fake-HEADER-VALUE-BBBB",
        interval: "hourly",
        enabled: true,
      }),
    );
    expect(await screen.findByText("Source added")).toBeTruthy();
  });

  it("adds a file in the config folder with the path field", async () => {
    const api = setup({
      [`POST ${PASSWORD_SOURCES}`]: { ...sources[1], id: "s4" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add source" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Local");
    await userEvent.click(
      screen.getByRole("radio", { name: "File in the config folder" }),
    );
    expect(screen.queryByLabelText("Address")).toBeNull();
    const file = screen.getByLabelText("File");
    expect(screen.getByRole("button", { name: /Browse/ })).toBeTruthy();
    expect(screen.getByText(/config folder \(\/config\)/)).toBeTruthy();
    await userEvent.type(file, "passwords/mine.txt");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(body(api, "POST", PASSWORD_SOURCES)).toMatchObject({
        kind: "file",
        path: "passwords/mine.txt",
        url: "",
        header_name: "",
        header_value: "",
        interval: "daily",
      }),
    );
  });

  it("shows the reason when the server refuses a path", async () => {
    setup({
      [`POST ${PASSWORD_SOURCES}`]: ({ init }: { init?: RequestInit }) => {
        void init;
        return new Response(
          JSON.stringify({
            error: "invalid password list source",
            detail: "the file must be inside the config folder (/config)",
            field: "path",
          }),
          { status: 400 },
        );
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add source" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Outside");
    await userEvent.click(
      screen.getByRole("radio", { name: "File in the config folder" }),
    );
    await userEvent.type(screen.getByLabelText("File"), "/etc/passwd");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(
      await screen.findByText(/must be inside the config folder/),
    ).toBeTruthy();
  });

  it("refreshes one source now and says what it found, or why it failed", async () => {
    let answer: PasswordSource = { ...sources[0]!, count: 1300 };
    const api = setup({
      [`POST ${PASSWORD_SOURCES}/s1/refresh`]: () => answer,
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Refresh Community list now" }),
    );
    expect(await screen.findByText("Community list refreshed")).toBeTruthy();
    expect(screen.getByText("1,300 passwords")).toBeTruthy();
    expect(
      api.calls.some(
        (c) =>
          c.method === "POST" && c.path === `${PASSWORD_SOURCES}/s1/refresh`,
      ),
    ).toBe(true);

    answer = { ...sources[0]!, last_error: "the server answered 503" };
    await userEvent.click(
      screen.getByRole("button", { name: "Refresh Community list now" }),
    );
    expect(
      await screen.findByText("Community list was not refreshed"),
    ).toBeTruthy();
  });

  it("refreshes every source", async () => {
    setup({
      [`POST ${PASSWORD_SOURCES}/refresh`]: {
        refreshed: 1,
        failed: 1,
        added: 12,
        retried: 0,
        sources,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Refresh all" }),
    );
    expect(await screen.findByText("Password lists refreshed")).toBeTruthy();
    expect(
      screen.getByText(/1 source refreshed, 1 failed, 12 new passwords/),
    ).toBeTruthy();
  });

  it("switches a source off without losing its address or header", async () => {
    const api = setup({
      [`PUT ${PASSWORD_SOURCES}/s1`]: { ...sources[0], enabled: false },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Use Community list" }),
    );
    await waitFor(() =>
      expect(body(api, "PUT", `${PASSWORD_SOURCES}/s1`)).toMatchObject({
        enabled: false,
        url: "https://lists.example/pw.txt?REDACTED",
        header_value: "********",
        interval: "6h",
      }),
    );
  });

  it("edits a source and sends the address and header as shown, so the stored ones are kept", async () => {
    const api = setup({
      [`PUT ${PASSWORD_SOURCES}/s1`]: sources[0],
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Community list" }),
    );
    expect(await screen.findByText("Edit Community list")).toBeTruthy();
    expect(
      (screen.getByLabelText("Header value") as HTMLInputElement).value,
    ).toBe("********");
    expect(screen.getByText(/The stored address is hidden/)).toBeTruthy();
    await userEvent.selectOptions(screen.getByLabelText("Refresh"), "daily");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(body(api, "PUT", `${PASSWORD_SOURCES}/s1`)).toMatchObject({
        url: "https://lists.example/pw.txt?REDACTED",
        header_name: "Authorization",
        header_value: "********",
        interval: "daily",
      }),
    );
  });

  it("removes a source after a confirmation", async () => {
    const api = setup({
      [`DELETE ${PASSWORD_SOURCES}/s2`]: new Response(null, { status: 204 }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit My own file" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Delete" }));
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      screen.getByRole("button", { name: "Remove and forget its passwords" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "DELETE" && c.path === `${PASSWORD_SOURCES}/s2`,
        ),
      ).toBe(true),
    );
  });

  it("keeps the retry switch off until it is turned on", async () => {
    const api = setup({
      [`PUT ${PASSWORD_SOURCES}/options`]: view({ retry_encrypted: true }),
    });
    const sw = (await screen.findByRole("switch", {
      name: "Retry failed jobs when a refresh adds passwords",
    })) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(body(api, "PUT", `${PASSWORD_SOURCES}/options`)).toEqual({
        retry_encrypted: true,
      }),
    );
  });

  it("says what the tries limit covers", async () => {
    setup();
    expect(
      await screen.findByText(
        /Stops after this many from your list and the subscribed lists together/,
      ),
    ).toBeTruthy();
  });

  it("shows an empty state that says gonzbd ships no list", async () => {
    setup({}, view({ sources: [] }));
    expect(await screen.findByText(/gonzbd ships no list/)).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Refresh all",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  it("is hidden from a viewer", async () => {
    setup({
      "GET /api/v1/auth/session": { authenticated: true, role: "viewer" },
    });
    expect(
      await screen.findByText(/Only administrators can see or change/),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Add source" })).toBeNull();
  });
});
