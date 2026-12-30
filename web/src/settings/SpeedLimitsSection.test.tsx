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
import { setSpeedMode } from "../format.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";

const MIB = 1024 * 1024;
const MBIT = 125_000; // bytes per second in 1 Mbit/s
const zero = {
  global: 0,
  usenet: 0,
  direct: 0,
  http: 0,
  remote: 0,
  debrid: 0,
  torrent: 0,
  torrent_up: 0,
};
const route = (limits: Partial<typeof zero>) => {
  const doc = {
    limits: { ...zero, ...limits },
    alt: { ...zero },
    alt_active: false,
    effective: { ...zero },
  };
  return mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/settings/speed-limits": doc,
    "PUT /api/v1/settings/speed-limits": doc,
  });
};

async function saved(api: ReturnType<typeof route>) {
  await userEvent.click(
    screen.getByRole("button", { name: "Save limits per protocol" }),
  );
  await waitFor(() =>
    expect(
      api.calls.some(
        (c) => c.method === "PUT" && c.path === "/api/v1/settings/speed-limits",
      ),
    ).toBe(true),
  );
  const put = api.calls.find(
    (c) => c.method === "PUT" && c.path === "/api/v1/settings/speed-limits",
  )!;
  return JSON.parse(put.body as string) as {
    limits: Record<string, number>;
  };
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  setSpeedMode("bytes");
  window.location.hash = "";
});

describe("the limit inputs follow the speed unit setting (GONZBD-354)", () => {
  // Fails if the unit select ignores the setting, shows the figure in the wrong
  // unit, or sends bits as bytes.
  it("shows Mbit/s and sends bytes per second when the unit is bits", async () => {
    setSpeedMode("bits");
    const api = route({ usenet: 100 * MBIT });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="downloads" />);
    const form = await screen.findByRole("form", {
      name: "Limits per protocol",
    });
    const usenet = within(form).getByLabelText("Usenet") as HTMLInputElement;
    await waitFor(() => expect(usenet.value).toBe("100"));
    const unit = within(form).getByRole("combobox") as HTMLSelectElement;
    expect(unit.value).toBe("Mbit/s");
    expect([...unit.options].map((o) => o.value)).toEqual([
      "Kbit/s",
      "Mbit/s",
      "Gbit/s",
    ]);
    await userEvent.clear(usenet);
    await userEvent.type(usenet, "250");
    expect((await saved(api)).limits.usenet).toBe(250 * MBIT);
  });

  it("shows MiB/s and sends bytes per second when the unit is bytes", async () => {
    setSpeedMode("bytes");
    const api = route({ usenet: 20 * MIB });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="downloads" />);
    const form = await screen.findByRole("form", {
      name: "Limits per protocol",
    });
    const usenet = within(form).getByLabelText("Usenet") as HTMLInputElement;
    await waitFor(() => expect(usenet.value).toBe("20"));
    const unit = within(form).getByRole("combobox") as HTMLSelectElement;
    expect(unit.value).toBe("MiB/s");
    expect([...unit.options].map((o) => o.value)).toEqual([
      "KiB/s",
      "MiB/s",
      "GiB/s",
    ]);
    expect((await saved(api)).limits.usenet).toBe(20 * MIB);
  });
});
