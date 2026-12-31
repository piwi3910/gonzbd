import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { OrphansPanel } from "./OrphansPanel.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Leftover files", () => {
  it("lists what a dry run finds and removes only the ticked paths", async () => {
    const orphans = [
      {
        path: "/dl/incomplete/old-a",
        role: "incomplete",
        kind: "dir",
        bytes: 100,
      },
      {
        path: "/dl/incomplete/old-b",
        role: "incomplete",
        kind: "dir",
        bytes: 200,
      },
    ];
    const api = mockApi({
      "POST /api/v1/storage/cleanup": ({ init }: { init?: RequestInit }) => {
        const body = JSON.parse(String(init?.body)) as { dry_run: boolean };
        return body.dry_run
          ? { dry_run: true, orphans, total_bytes: 300 }
          : {
              dry_run: false,
              orphans: [],
              removed: [orphans[1]],
              freed_bytes: 200,
            };
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<OrphansPanel />);
    await userEvent.click(
      screen.getByRole("button", { name: "Find leftovers" }),
    );
    const first = await screen.findByRole("checkbox", {
      name: /\/dl\/incomplete\/old-a/,
    });
    // Nothing was removed by looking.
    expect(
      api.calls.every((c) => JSON.parse(String(c.body)).dry_run === true),
    ).toBe(true);
    await userEvent.click(first);
    await userEvent.click(
      screen.getAllByRole("button", { name: /remove|clean/i }).at(-1)!,
    );
    await waitFor(() => {
      const put = api.calls.find(
        (c) => JSON.parse(String(c.body)).dry_run === false,
      );
      expect(JSON.parse(String(put?.body)).paths).toEqual([
        "/dl/incomplete/old-b",
      ]);
    });
  });
});
