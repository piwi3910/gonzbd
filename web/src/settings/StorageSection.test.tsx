import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { StorageSection } from "./StorageSection.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Storage section", () => {
  // Free space and the minimum must both come from /storage, and a folder under its minimum must say so in words.
  it("shows each folder with free space, the minimum and a low-space warning", async () => {
    const api = mockApi({
      "GET /api/v1/storage": {
        dirs: [
          {
            role: "incomplete",
            path: "/downloads/incomplete",
            min_free_bytes: 1073741824,
            free_bytes: 536870912,
          },
          {
            role: "complete",
            path: "/downloads/complete",
            min_free_bytes: 0,
            free_bytes: 5368709120,
          },
          {
            role: "temp",
            path: "/tmp/gonzbd",
            min_free_bytes: 0,
            error: "free space is unknown: the directory cannot be read",
          },
        ],
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<StorageSection />);
    const row = (await screen.findByText("/downloads/incomplete")).closest(
      "tr",
    )!;
    expect(row.textContent).toContain("512 MiB");
    expect(row.textContent).toContain("1.0 GiB");
    expect(row.textContent).toContain("Below the minimum");
    const complete = screen.getByText("/downloads/complete").closest("tr")!;
    expect(complete.textContent).toContain("5.0 GiB");
    expect(complete.textContent).toContain("Not set");
    expect(complete.textContent).not.toContain("Below the minimum");
    expect(screen.getByText(/directory cannot be read/)).toBeTruthy();
    // Read-only: nothing to edit.
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  // An older server without /storage must not break the page.
  it("tolerates a server without the storage endpoint", async () => {
    vi.stubGlobal("fetch", mockApi({}).fetch);
    render(<StorageSection />);
    expect(
      await screen.findByText(/does not report its storage yet/),
    ).toBeTruthy();
  });
});
