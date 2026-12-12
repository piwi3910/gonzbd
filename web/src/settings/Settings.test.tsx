import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Settings view", () => {
  // Every group of spec section 13 must have its own heading, even when the server implements none of the endpoints yet.
  it("has a section per setting group and survives missing endpoints", async () => {
    vi.stubGlobal("fetch", mockApi({}).fetch);
    render(<Settings />);
    expect(
      screen.getByRole("heading", { level: 1, name: "Settings" }),
    ).toBeTruthy();
    for (const name of [
      "Storage",
      "Categories",
      "Scheduling",
      "Downloads",
      "Servers and credentials",
      "API keys",
      "Import from SABnzbd",
      "Backup",
    ]) {
      expect(screen.getByRole("heading", { level: 2, name })).toBeTruthy();
    }
    expect(
      screen.getByRole("link", { name: "Servers" }).getAttribute("href"),
    ).toBe("#/servers");
    // Rules live on the Scheduler page; the section only points there.
    expect(
      screen.getByRole("link", { name: "Scheduler" }).getAttribute("href"),
    ).toBe("#/scheduler");
  });
});
