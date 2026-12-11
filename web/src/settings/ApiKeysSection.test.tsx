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
import { ApiKeysSection } from "./ApiKeysSection.tsx";

const keys = {
  keys: [
    { scope: "main", masked: "************abcd" },
    { scope: "nzb", masked: "************wxyz" },
  ],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({ "GET /api/v1/apikeys": keys, ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<ApiKeysSection />);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("API keys section", () => {
  // Both scopes must show, masked, with their purpose, and no reveal request may happen on load.
  it("lists the main and NZB keys masked, with their scopes", async () => {
    const { calls } = setup();
    expect(await screen.findByTestId("key-main")).toHaveProperty(
      "textContent",
      "************abcd",
    );
    expect(screen.getByTestId("key-nzb").textContent).toBe("************wxyz");
    expect(screen.getByText("scope: main")).toBeTruthy();
    expect(screen.getByText("scope: nzb")).toBeTruthy();
    expect(screen.getByText(/Can only add NZB files/)).toBeTruthy();
    expect(calls.some((c) => c.path.endsWith("/reveal"))).toBe(false);
  });

  // Masking must not be sold as encryption.
  it("says masking is not encryption", async () => {
    setup();
    expect(await screen.findByText(/masking, not encryption/)).toBeTruthy();
  });

  // Only an explicit click may fetch the real key, and Hide must put the mask back.
  it("reveals a key only on click and hides it again", async () => {
    const { calls } = setup({
      "GET /api/v1/apikeys/main/reveal": { key: "revealed value abcd" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Show key (main)" }),
    );
    expect((await screen.findByTestId("key-main")).textContent).toBe(
      "revealed value abcd",
    );
    expect(calls.filter((c) => c.path.endsWith("/reveal"))).toHaveLength(1);
    expect(screen.getByTestId("key-nzb").textContent).toBe("************wxyz");
    await userEvent.click(
      screen.getByRole("button", { name: "Hide key (main)" }),
    );
    expect(screen.getByTestId("key-main").textContent).toBe("************abcd");
  });

  // Regenerating invalidates a key, so it must wait for a confirmation and then POST for the right scope.
  it("regenerates a key after confirmation", async () => {
    const { calls } = setup({
      "POST /api/v1/apikeys/nzb/regenerate": {
        scope: "nzb",
        masked: "************new1",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Regenerate (nzb)" }),
    );
    expect(calls.some((c) => c.method === "POST")).toBe(false);
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByText(/stops working at once/)).toBeTruthy();
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Regenerate key" }),
    );
    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.method === "POST" && c.path === "/api/v1/apikeys/nzb/regenerate",
        ),
      ).toBe(true),
    );
    expect(await screen.findByText(/was regenerated/)).toBeTruthy();
  });

  // Until the key endpoints exist the section explains itself instead of failing.
  it("tolerates a server without key management", async () => {
    vi.stubGlobal("fetch", mockApi({}).fetch);
    render(<ApiKeysSection />);
    expect(
      await screen.findByText(/not available on this server yet/),
    ).toBeTruthy();
  });
});
