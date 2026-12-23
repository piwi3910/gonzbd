import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { SeedingSection } from "./SeedingSection.tsx";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("SeedingSection", () => {
  it("shows the stored limits and saves the switch and the two limits as numbers", async () => {
    // Fails if the stored values are not shown, a bad ratio is sent, or the save PUTs anything but the three numbers.
    setCsrfToken("tok");
    const api = mockApi({
      "GET /api/v1/settings/downloads": {
        seeding_enabled: true,
        seed_ratio_limit: 1,
        seed_minutes_limit: 0,
      },
      "PUT /api/v1/settings/downloads": {},
    });
    vi.stubGlobal("fetch", api.fetch);
    const push = vi.fn();
    render(<SeedingSection push={push} />);
    const ratio = await screen.findByLabelText("Ratio limit");
    await waitFor(() => expect((ratio as HTMLInputElement).value).toBe("1"));
    await userEvent.clear(ratio);
    await userEvent.type(ratio, "x");
    await userEvent.click(
      screen.getByRole("button", { name: "Save seeding settings" }),
    );
    expect(
      await screen.findByText("Enter a ratio from 0 to 1000"),
    ).toBeTruthy();
    expect(api.calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.clear(ratio);
    await userEvent.type(ratio, "1.5");
    await userEvent.type(
      screen.getByLabelText("Seed time limit (minutes)"),
      "{Backspace}2880",
    );
    await userEvent.click(
      screen.getByRole("switch", { name: /Keep finished torrents seeding/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save seeding settings" }),
    );
    await waitFor(() => {
      const put = api.calls.find((c) => c.method === "PUT")!;
      expect(JSON.parse(String(put.body))).toEqual({
        seeding_enabled: false,
        seed_ratio_limit: 1.5,
        seed_minutes_limit: 2880,
      });
    });
  });
});
