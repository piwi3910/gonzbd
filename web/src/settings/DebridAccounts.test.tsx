import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import type { DebridAccount, DebridHealth } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { healthLines } from "../protocols/health.tsx";
import { WithToasts } from "./testHarness.tsx";
import { DebridSection } from "./DebridSection.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

const services = [
  { id: "realdebrid", label: "Real-Debrid" },
  { id: "alldebrid", label: "AllDebrid" },
];

const health = (h: Partial<DebridHealth>): DebridHealth => ({
  state: "ok",
  token: "valid",
  slots_in_use: 0,
  slots: 0,
  premium_expiring: false,
  recent_errors: [],
  ...h,
});

const account = (id: string, name: string, h: DebridHealth): DebridAccount => ({
  id,
  name,
  service: "realdebrid",
  token: "********",
  slots: h.slots,
  created_at: "",
  health: h,
});

function setup(accounts: DebridAccount[]) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/settings/http-sites": { sites: [] },
    "GET /api/v1/settings/debrid-accounts": { accounts, services },
    "PUT /api/v1/settings/debrid-accounts/deb_2": {},
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<WithToasts>{(push) => <DebridSection push={push} />}</WithToasts>);
  return api;
}

describe("Debrid account health on the Debrid tab", () => {
  it("shows the state, the premium days left, the slots, the back-off and the recent errors of each account", async () => {
    // Fails if an account's health is not shown, or one account's numbers appear on another's row.
    const soon = new Date(Date.now() + 3 * 86_400_000).toISOString();
    setup([
      account(
        "deb_1",
        "Main",
        health({
          state: "full",
          premium: true,
          premium_expires_at: soon,
          premium_days_left: 3,
          premium_expiring: true,
          slots: 2,
          slots_in_use: 2,
        }),
      ),
      account(
        "deb_2",
        "Spare",
        health({
          state: "rate_limited",
          backoff_until: "2030-01-01T10:00:00Z",
          recent_errors: [
            { at: "2030-01-01T09:59:00Z", message: "Real-Debrid: slow down" },
          ],
        }),
      ),
    ]);
    const main = await screen.findByTestId("debrid-health-deb_1");
    expect(main.textContent).toContain("2 of 2 slots in use");
    expect(main.textContent).toContain("3 days left");
    expect(screen.getByText("All slots in use")).toBeTruthy();
    expect(screen.getByText("Premium ends soon")).toBeTruthy();

    const spare = screen.getByTestId("debrid-health-deb_2");
    expect(screen.getByText("Rate limited")).toBeTruthy();
    expect(spare.textContent).toContain("tries this account again at");
    expect(spare.textContent).toContain("Real-Debrid: slow down");
    expect(spare.textContent).not.toContain("slots in use");
  });

  it("says when a premium ended and when the token was refused", async () => {
    // Fails if an expired account reads as working.
    setup([
      account(
        "deb_1",
        "Old",
        health({
          state: "expired",
          premium: false,
          premium_expires_at: "2020-01-01T00:00:00Z",
          premium_days_left: -2000,
        }),
      ),
      account("deb_2", "Bad", health({ state: "refused", token: "refused" })),
    ]);
    expect(await screen.findByText("No premium")).toBeTruthy();
    expect(screen.getByText("Token refused")).toBeTruthy();
    expect(screen.getByTestId("debrid-health-deb_1").textContent).toContain(
      "Premium ended on",
    );
    expect(screen.queryByText("Premium ends soon")).toBeNull();
  });

  it("saves the slots of an account", async () => {
    // Fails if the slots are not sent with the account's own name, service and masked token.
    const api = setup([account("deb_2", "Spare", health({}))]);
    const input = await screen.findByLabelText(
      "Slots of the debrid account Spare",
    );
    fireEvent.change(input, { target: { value: "4" } });
    fireEvent.blur(input);
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.method === "PUT" &&
            c.path === "/api/v1/settings/debrid-accounts/deb_2",
        )?.body,
      ).toBe(
        JSON.stringify({
          name: "Spare",
          service: "realdebrid",
          token: "********",
          slots: 4,
        }),
      ),
    );
    const form = screen.getByRole("form", { name: "Debrid accounts" });
    expect(within(form).getByLabelText("Slots")).toBeTruthy();
  });
});

describe("Debrid on the sidebar health line", () => {
  it("counts the accounts that are skipped and the premiums that end soon, and links to the tab as trouble", () => {
    // Fails if a failing or expiring account leaves the line looking healthy.
    const base = { total: 3, valid: 3, invalid: 0, untested: 0 };
    const ok = healthLines({ debrid: base })[0]!;
    expect(ok.text).toBe("Debrid: 3 of 3 valid");
    expect(ok.trouble).toBe(false);
    const bad = healthLines({
      debrid: { ...base, unavailable: 1, expiring: 2 },
    })[0]!;
    expect(bad.text).toBe(
      "Debrid: 3 of 3 valid, 1 account unavailable, 2 premiums end soon",
    );
    expect(bad.trouble).toBe(true);
    expect(bad.tab).toBe("debrid");
  });
});
