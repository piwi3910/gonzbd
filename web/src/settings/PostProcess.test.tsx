import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes, postprocess } from "./testFixtures.ts";
import { fromLines, toLines } from "./UnpackingPolicy.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(extra: Record<string, unknown> = {}, param = "pp") {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/postprocess/passwords": {
      passwords: ["Summer2019", "p4ss word"],
    },
    "PUT /api/v1/settings/postprocess": ({ init }: { init?: RequestInit }) => ({
      ...postprocess,
      ...JSON.parse(String(init?.body)),
      passwords: undefined,
    }),
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={param} />);
  return api;
}

const lastPut = (api: ReturnType<typeof mockApi>, path: string) => {
  const call = [...api.calls]
    .reverse()
    .find((c) => c.method === "PUT" && c.path === path);
  return call ? JSON.parse(String(call.body)) : undefined;
};

describe("Password list", () => {
  it("keeps the list hidden until it is asked for, then shows it one per line", async () => {
    const api = setup();
    expect(
      await screen.findByText(/2 passwords stored as a secret/),
    ).toBeTruthy();
    expect(screen.queryByText("Summer2019")).toBeNull();
    expect(screen.queryByLabelText("Passwords")).toBeNull();
    // Nothing asked for the list yet: only the count is loaded.
    expect(
      api.calls.some(
        (c) => c.path === "/api/v1/settings/postprocess/passwords",
      ),
    ).toBe(false);
    await userEvent.click(
      screen.getByRole("button", { name: "Show and edit" }),
    );
    const box = (await screen.findByLabelText(
      "Passwords",
    )) as HTMLTextAreaElement;
    expect(box.value).toBe("Summer2019\np4ss word");
  });

  it("saves an edited list with the attempt limit and the action", async () => {
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Show and edit" }),
    );
    const box = await screen.findByLabelText("Passwords");
    await userEvent.clear(box);
    await userEvent.type(box, "alpha{enter}{enter}beta");
    const tries = screen.getByLabelText("Passwords tried per archive");
    await userEvent.clear(tries);
    await userEvent.type(tries, "4");
    await userEvent.selectOptions(
      screen.getByLabelText("Encrypted archive action"),
      "pause",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save encrypted archive settings" }),
    );
    await waitFor(() =>
      expect(lastPut(api, "/api/v1/settings/postprocess")).toEqual({
        encrypted_action: "pause",
        password_attempts: 4,
        passwords: ["alpha", "beta"],
      }),
    );
    expect(await screen.findByText("Password settings saved")).toBeTruthy();
  });

  // GONZBD-181: the global default for a job that duplicates another one.
  it("saves the duplicate action on its own", async () => {
    const api = setup();
    await userEvent.selectOptions(
      await screen.findByLabelText("Duplicate action"),
      "backup",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save duplicate handling" }),
    );
    await waitFor(() =>
      expect(lastPut(api, "/api/v1/settings/postprocess")).toEqual({
        duplicate_action: "backup",
      }),
    );
    expect(await screen.findByText("Duplicate handling saved")).toBeTruthy();
  });

  it("does not send the list unless it was opened, and refuses a bad limit", async () => {
    const api = setup();
    const tries = await screen.findByLabelText("Passwords tried per archive");
    await userEvent.clear(tries);
    await userEvent.type(tries, "0");
    await userEvent.click(
      screen.getByRole("button", { name: "Save encrypted archive settings" }),
    );
    expect(
      await screen.findByText("Enter a number from 1 to 100."),
    ).toBeTruthy();
    expect(lastPut(api, "/api/v1/settings/postprocess")).toBeUndefined();
    await userEvent.clear(tries);
    await userEvent.type(tries, "7");
    await userEvent.click(
      screen.getByRole("button", { name: "Save encrypted archive settings" }),
    );
    await waitFor(() =>
      expect(lastPut(api, "/api/v1/settings/postprocess")).toEqual({
        encrypted_action: "fail",
        password_attempts: 7,
      }),
    );
  });

  it("offers the box straight away when no password is stored", async () => {
    setup({
      "GET /api/v1/settings/postprocess": { ...postprocess, password_count: 0 },
    });
    expect(await screen.findByText(/No passwords stored/)).toBeTruthy();
    expect(screen.getByLabelText("Passwords")).toBeTruthy();
  });

  it("splits lines the way the server keeps them", () => {
    expect(fromLines("a\n\n  \nb c\n")).toEqual(["a", "b c"]);
    expect(toLines(["a", "b c"])).toBe("a\nb c");
  });
});

describe("Unwanted files and encrypted archives", () => {
  it("shows the list, the action and where it is checked", async () => {
    setup();
    expect(
      await screen.findByRole("heading", { name: "Unwanted files" }),
    ).toBeTruthy();
    expect(
      screen.getByText(
        /file names of an NZB when the job is added, and again against everything extracted/,
      ),
    ).toBeTruthy();
    expect(
      (screen.getByLabelText("Unwanted extension mode") as HTMLSelectElement)
        .value,
    ).toBe("block");
    expect(screen.getByText("exe")).toBeTruthy();
    expect(screen.getByText("scr")).toBeTruthy();
    expect(
      (screen.getByLabelText("Unwanted file action") as HTMLSelectElement)
        .value,
    ).toBe("pause");
    expect(screen.getByText(/The reason shows on the job/)).toBeTruthy();
  });

  it("saves the mode, the extensions with wildcards and the action", async () => {
    const api = setup();
    await userEvent.selectOptions(
      await screen.findByLabelText("Unwanted extension mode"),
      "allow",
    );
    await userEvent.type(screen.getByLabelText("Extensions"), "r??{enter}");
    await userEvent.click(screen.getByRole("button", { name: "Remove scr" }));
    await userEvent.selectOptions(
      screen.getByLabelText("Unwanted file action"),
      "fail",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save unwanted file settings" }),
    );
    await waitFor(() =>
      expect(lastPut(api, "/api/v1/settings/postprocess")).toEqual({
        unwanted_mode: "allow",
        unwanted_extensions: ["exe", "r??"],
        unwanted_action: "fail",
      }),
    );
    expect(
      await screen.findByText("Unwanted file settings saved"),
    ).toBeTruthy();
  });

  it("shows the server's reason for a refused list under the field", async () => {
    setup({
      "PUT /api/v1/settings/postprocess": () =>
        new Response(
          JSON.stringify({
            title: "invalid unwanted extensions",
            detail: '"a/b" is not an extension',
            field: "unwanted_extensions",
          }),
          {
            status: 400,
            headers: { "Content-Type": "application/problem+json" },
          },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Save unwanted file settings",
      }),
    );
    expect(await screen.findByText(/is not an extension/)).toBeTruthy();
  });
});

describe("Category encrypted archive action", () => {
  it("follows the global default until the category chooses", async () => {
    const api = setup({ "PUT /api/v1/categories/*": () => ({}) }, "storage");
    const select = (await screen.findByLabelText(
      "Encrypted archives",
    )) as HTMLSelectElement;
    expect(select.value).toBe("");
    expect(
      screen.getByRole("option", { name: "Follow the default (fail the job)" }),
    ).toBeTruthy();
    await userEvent.selectOptions(select, "continue");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(lastPut(api, "/api/v1/categories/movies")?.encrypted_action).toBe(
        "continue",
      ),
    );
  });
});
