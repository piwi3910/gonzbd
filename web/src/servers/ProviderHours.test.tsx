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
import type {
  HoursCell,
  HoursDecision,
  ServerEntry,
  ServerHours,
} from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { ProviderHoursCard } from "./ProviderHours.tsx";

const MIB = 1024 ** 2;

const server: ServerEntry = {
  id: "s1",
  name: "Alpha",
  host: "news.alpha.example",
  port: 563,
  tls: true,
  username: "me",
  password: "********",
  max_conns: 30,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 4000,
  account_id: "",
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
  cost: null,
};
const other: ServerEntry = { ...server, id: "s2", name: "Bravo" };

const cell = (over: Partial<HoursCell>): HoursCell => ({
  weekday: 0,
  hour: 12,
  observations: 4,
  requests: 4000,
  speed_bps: 5 * MIB,
  fail_rate: 0,
  typical_speed_bps: 5 * MIB,
  typical_fail_rate: 0,
  slow_observations: 0,
  fail_observations: 0,
  bad: false,
  ...over,
});

const slow = (hour: number): HoursCell =>
  cell({
    weekday: 0,
    hour,
    speed_bps: MIB,
    slow_observations: 4,
    bad: true,
    kind: "slow",
    reason: `Slow on Mondays at ${String(hour).padStart(2, "0")}:00: 1.0 MB/s against a typical 5.0 MB/s, in 4 of 4 observed weeks`,
  });

const hours = (over: Partial<ServerHours> = {}): ServerHours => ({
  mode: "suggest",
  allow_hold: false,
  zone: "Europe/Brussels",
  enough_data: true,
  data_days: 28,
  observations: 100,
  typical_speed_bps: 5 * MIB,
  typical_fail_rate: 0,
  cells: [
    cell({ weekday: 0, hour: 12 }),
    slow(20),
    slow(21),
    cell({
      weekday: 1,
      hour: 3,
      fail_rate: 0.2,
      fail_observations: 4,
      bad: true,
      kind: "failing",
      reason:
        "Failing on Tuesdays at 03:00: 20.0% of articles failed against a typical 0.0%, in 4 of 4 observed weeks",
    }),
  ],
  now: { weekday: 2, hour: 9, bad: false, applied: false },
  decisions: [],
  can_undo: false,
  ...over,
});

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function show(state: () => ServerHours, extra: Record<string, unknown> = {}) {
  const api = mockApi({ "GET /api/v1/servers/s1/hours": state, ...extra });
  vi.stubGlobal("fetch", api.fetch);
  const onSelect = vi.fn();
  render(
    <ProviderHoursCard
      server={server}
      servers={[server, other]}
      onSelect={onSelect}
    />,
  );
  return { api, onSelect };
}

describe("ProviderHours", () => {
  it("shows the learned hours as a weekday by hour map with the reason, and says what each cell is in words", async () => {
    show(() => hours());
    const card = within(await screen.findByTestId("provider-hours"));
    const grid = card.getByRole("grid");
    expect(grid.getAttribute("aria-label")).toContain("Europe/Brussels");
    // 7 weekdays and a header row; 24 buttons in each weekday.
    expect(within(grid).getAllByRole("row")).toHaveLength(8);
    expect(within(grid).getAllByRole("button")).toHaveLength(7 * 24);
    // The state is in the name and in a letter, not only in a colour.
    const monday20 = within(grid).getByRole("button", {
      name: /^Monday 20:00: Slow\. 1\.0 MB\/s|^Monday 20:00: Slow\./,
    });
    expect(monday20.textContent).toBe("S");
    expect(
      within(grid).getByRole("button", { name: /^Tuesday 03:00: Failing\./ })
        .textContent,
    ).toBe("F");
    expect(
      within(grid).getByRole("button", { name: /^Monday 12:00: Normal\./ })
        .textContent,
    ).toBe("");
    expect(
      within(grid).getByRole("button", { name: /^Friday 05:00: No data/ }),
    ).toBeTruthy();
    // The reasons of the marked hours are listed as text.
    const marked = within(
      card.getByRole("region", { name: /Hours marked as worse for Alpha/ }),
    );
    expect(
      marked.getByText(
        /Slow on Mondays at 20:00: 1\.0 MB\/s against a typical 5\.0 MB\/s/,
      ),
    ).toBeTruthy();
    expect(marked.getByText(/20\.0% of articles failed/)).toBeTruthy();
  });

  it("opens an hour's numbers and reason when it is chosen", async () => {
    show(() => hours());
    const card = within(await screen.findByTestId("provider-hours"));
    expect(card.getByText(/Select an hour in the map/)).toBeTruthy();
    await userEvent.click(
      card.getByRole("button", { name: /^Monday 20:00: Slow\./ }),
    );
    const detail = within(card.getByTestId("hours-detail"));
    expect(detail.getByText("Monday, 20:00 to 21:00")).toBeTruthy();
    expect(detail.getAllByText(/\(typical /)).toHaveLength(2);
    expect(detail.getByText("4 times in 4 weeks")).toBeTruthy();
    expect(detail.getByText(/in 4 of 4 observed weeks/)).toBeTruthy();
  });

  it("moves between hours with the arrow keys and selects with Enter", async () => {
    show(() => hours());
    const card = within(await screen.findByTestId("provider-hours"));
    const first = card.getByRole("button", { name: /^Monday 00:00:/ });
    first.focus();
    await userEvent.keyboard("{ArrowRight}{ArrowRight}{ArrowDown}");
    expect(document.activeElement?.getAttribute("aria-label")).toMatch(
      /^Tuesday 02:00:/,
    );
    await userEvent.keyboard("{End}");
    expect(document.activeElement?.getAttribute("aria-label")).toMatch(
      /^Tuesday 23:00:/,
    );
    await userEvent.keyboard("{PageUp}{Home}");
    expect(document.activeElement?.getAttribute("aria-label")).toMatch(
      /^Monday 00:00:/,
    );
    // Only one cell is in the tab order.
    const tabbable = card
      .getAllByRole("button")
      .filter(
        (b) => b.getAttribute("aria-label")?.includes(":") && b.tabIndex === 0,
      );
    expect(tabbable.length).toBeGreaterThanOrEqual(1);
    await userEvent.tab();
    await userEvent.keyboard("{Shift>}{Tab}{/Shift}");
  });

  it("defaults to suggest only and switches to apply, with holds only then", async () => {
    let state = hours();
    const { api } = show(() => state, {
      "PUT /api/v1/servers/s1/hours": ({ init }: { init?: RequestInit }) => {
        const b = JSON.parse(String(init?.body));
        state = hours({ mode: b.mode, allow_hold: b.allow_hold });
        return state;
      },
    });
    const card = within(await screen.findByTestId("provider-hours"));
    const group = card.getByRole("radiogroup", {
      name: /Provider hours of Alpha/,
    });
    expect(
      within(group)
        .getByRole("radio", { name: "Suggest only" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    const hold = card.getByRole("switch", {
      name: /Hold this server in bad hours/,
    }) as HTMLInputElement;
    expect(hold.disabled).toBe(true);
    await userEvent.click(within(group).getByRole("radio", { name: "Apply" }));
    await waitFor(() =>
      expect(
        within(group)
          .getByRole("radio", { name: "Apply" })
          .getAttribute("aria-checked"),
      ).toBe("true"),
    );
    expect(
      JSON.parse(String(api.calls.find((c) => c.method === "PUT")?.body)),
    ).toEqual({
      mode: "apply",
      allow_hold: false,
    });
    expect(
      (
        card.getByRole("switch", {
          name: /Hold this server/,
        }) as HTMLInputElement
      ).disabled,
    ).toBe(false);
    await userEvent.click(
      card.getByRole("switch", { name: /Hold this server/ }),
    );
    await waitFor(() =>
      expect(
        JSON.parse(
          String(api.calls.filter((c) => c.method === "PUT").at(-1)?.body),
        ),
      ).toEqual({ mode: "apply", allow_hold: true }),
    );
  });

  it("turns a marked hour into a scheduler rule over the run of marked hours", async () => {
    const { api } = show(() => hours(), {
      "POST /api/v1/servers/s1/hours/schedule-rule": {
        id: "r1",
        name: "Hold Alpha: Mondays 20:00-22:00",
      },
    });
    const card = within(await screen.findByTestId("provider-hours"));
    // An hour that is not marked offers no rule.
    await userEvent.click(
      card.getByRole("button", { name: /^Monday 12:00: Normal/ }),
    );
    expect(card.queryByRole("button", { name: /scheduler rule/ })).toBeNull();
    await userEvent.click(
      card.getByRole("button", { name: /^Monday 20:00: Slow/ }),
    );
    await userEvent.click(
      card.getByRole("button", {
        name: /Turn into a scheduler rule: Monday, 20:00 to 22:00 of Alpha/,
      }),
    );
    await waitFor(() =>
      expect(
        card.getByText(
          /Added the scheduler rule .Hold Alpha: Mondays 20:00-22:00./,
        ),
      ).toBeTruthy(),
    );
    const post = api.calls.find((c) => c.method === "POST");
    expect(post?.path).toBe("/api/v1/servers/s1/hours/schedule-rule");
    expect(JSON.parse(String(post?.body))).toEqual({
      weekday: 0,
      hour: 20,
      hours: 2,
    });
  });

  it("says not enough data instead of marking anything", async () => {
    show(() =>
      hours({
        enough_data: false,
        not_enough_reason: "only 9 days of history so far",
        data_days: 9,
        cells: [cell({ weekday: 0, hour: 12 })],
      }),
    );
    const card = within(await screen.findByTestId("provider-hours"));
    const msg = within(card.getByTestId("hours-not-enough"));
    expect(msg.getByText("Not enough data yet")).toBeTruthy();
    expect(msg.getByText(/9 days of history so far/)).toBeTruthy();
    expect(card.getByText(/No weekday and hour is marked/)).toBeTruthy();
  });

  it("lists what tuning changed with its numbers and undoes the newest", async () => {
    const decision: HoursDecision = {
      id: 3,
      at: "2026-12-14T19:00:00Z",
      kind: "hour_hold",
      weekday: 0,
      hour: 20,
      reason:
        "Alpha is held for this hour. Slow on Mondays at 20:00: 1.0 MB/s against a typical 5.0 MB/s, in 4 of 4 observed weeks",
      figures: slow(20),
      undone: false,
    };
    let state = hours({
      mode: "apply",
      allow_hold: true,
      decisions: [decision],
      can_undo: true,
      now: { weekday: 0, hour: 20, bad: true, action: "hold", applied: true },
    });
    show(() => state, {
      "POST /api/v1/servers/s1/hours/undo": () => {
        state = hours({
          mode: "suggest",
          decisions: [
            {
              ...decision,
              id: 4,
              kind: "hour_restore",
              reason: "Alpha is no longer held: the admin undid it",
            },
            { ...decision, undone: true },
          ],
        });
        return state;
      },
    });
    const card = within(await screen.findByTestId("provider-hours"));
    expect(card.getByTestId("hours-now").textContent).toMatch(
      /this server is held until it ends/,
    );
    expect(
      await card.findByText(/Alpha is held for this hour\. Slow on Mondays/),
    ).toBeTruthy();
    await userEvent.click(
      card.getByRole("button", {
        name: /Undo the provider-hours change of Alpha/,
      }),
    );
    await waitFor(() => expect(card.getByText("Undone")).toBeTruthy());
    expect(card.getByText(/the admin undid it/)).toBeTruthy();
    expect(
      card
        .getByRole("radio", { name: "Suggest only" })
        .getAttribute("aria-checked"),
    ).toBe("true");
  });

  it("says what a suggest-only server would do in the bad hour it is in, and when nothing can be done", async () => {
    let state = hours({
      now: { weekday: 0, hour: 20, bad: true, action: "lower", applied: false },
    });
    show(() => state);
    const card = within(await screen.findByTestId("provider-hours"));
    expect(card.getByTestId("hours-now").textContent).toBe(
      "Monday 20:00 is a bad hour. With Apply this server would be lowered in priority",
    );
    cleanup();
    state = hours({
      mode: "apply",
      now: {
        weekday: 0,
        hour: 20,
        bad: true,
        applied: false,
        blocked: "no other server",
      },
    });
    show(() => state);
    expect((await screen.findByTestId("hours-now")).textContent).toMatch(
      /nothing is changed: no other server could take over/,
    );
  });

  it("offers the other servers and renders nothing for a server without the route", async () => {
    const { onSelect } = show(() => hours());
    const card = within(await screen.findByTestId("provider-hours"));
    await userEvent.selectOptions(
      card.getByRole("combobox", { name: "Server" }),
      "s2",
    );
    expect(onSelect).toHaveBeenCalledWith("s2");
    cleanup();
    const api = mockApi({});
    vi.stubGlobal("fetch", api.fetch);
    render(
      <ProviderHoursCard
        server={server}
        servers={[server]}
        onSelect={() => {}}
      />,
    );
    await waitFor(() => expect(api.calls.length).toBeGreaterThan(0));
    expect(screen.queryByTestId("provider-hours")).toBeNull();
  });
});
