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
import { SchedulingSection } from "./SchedulingSection.tsx";

const schedule = {
  timezone: "Europe/Brussels",
  rules: [
    {
      id: "a",
      days: ["mon", "tue", "wed", "thu", "fri"],
      time: "23:00",
      action: "pause",
    },
    {
      id: "b",
      days: ["sat", "sun"],
      time: "08:00",
      action: "bandwidth",
      value: 5 * 1024 * 1024,
    },
  ],
  overrides: ["downloads"],
  next: { at: "2026-07-01T21:00:00Z", rule_id: "a", action: "pause" },
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({ "GET /api/v1/schedules": schedule, ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<SchedulingSection />);
  return api;
}

const putBody = (calls: { method: string; body: unknown }[]) =>
  JSON.parse(calls.find((c) => c.method === "PUT")!.body as string);

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Scheduling section", () => {
  // The zone, each rule's days, time, action and the bandwidth value (shown in MiB/s) must come from the API.
  it("loads the time zone and rules", async () => {
    setup();
    expect(await screen.findByLabelText("Time zone")).toHaveProperty(
      "value",
      "Europe/Brussels",
    );
    expect(screen.getByLabelText("Time for rule 1")).toHaveProperty(
      "value",
      "23:00",
    );
    expect(screen.getByLabelText("Action for rule 2")).toHaveProperty(
      "value",
      "bandwidth",
    );
    expect(screen.getByLabelText("Limit for rule 2")).toHaveProperty(
      "value",
      "5",
    );
    expect(screen.getByLabelText("Unit for rule 2")).toHaveProperty(
      "value",
      "MiB/s",
    );
    const rule1 = screen.getByRole("group", { name: "Rule 1" });
    expect(within(rule1).getByRole("checkbox", { name: "Mon" })).toHaveProperty(
      "checked",
      true,
    );
    expect(within(rule1).getByRole("checkbox", { name: "Sat" })).toHaveProperty(
      "checked",
      false,
    );
  });

  // A manual override and the next boundary are what tells the user the schedule is temporarily not in charge.
  it("says when a manual change holds a setting until the next rule", async () => {
    setup();
    expect(
      await screen.findByText(
        /Held by hand until the next schedule time: pausing and resuming downloads/,
      ),
    ).toBeTruthy();
    expect(screen.getByText(/Next schedule change:/)).toBeTruthy();
  });

  // Editing a time and removing a day must produce exactly that PUT, ids kept so the server can tell rules apart.
  it("saves edited rules with PUT /schedules", async () => {
    const { calls } = setup({ "PUT /api/v1/schedules": schedule });
    const time = await screen.findByLabelText("Time for rule 1");
    await userEvent.clear(time);
    await userEvent.type(time, "22:30");
    await userEvent.click(
      within(screen.getByRole("group", { name: "Rule 1" })).getByRole(
        "checkbox",
        { name: "Fri" },
      ),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save schedule" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    const body = putBody(calls);
    expect(body.timezone).toBe("Europe/Brussels");
    expect(body.rules[0]).toEqual({
      id: "a",
      days: ["mon", "tue", "wed", "thu"],
      time: "22:30",
      action: "pause",
    });
    expect(body.rules[1]).toEqual({
      id: "b",
      days: ["sat", "sun"],
      time: "08:00",
      action: "bandwidth",
      value: 5 * 1024 * 1024,
    });
    expect(await screen.findByText("Schedule saved and applied.")).toBeTruthy();
  });

  // Adding a rule and picking the bandwidth action must reveal the limit and send it in bytes.
  it("adds a bandwidth rule", async () => {
    const { calls } = setup({ "PUT /api/v1/schedules": schedule });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add rule" }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Action for rule 3"),
      "bandwidth",
    );
    await userEvent.clear(screen.getByLabelText("Limit for rule 3"));
    await userEvent.type(screen.getByLabelText("Limit for rule 3"), "512");
    await userEvent.selectOptions(
      screen.getByLabelText("Unit for rule 3"),
      "KiB/s",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save schedule" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    const added = putBody(calls).rules[2];
    expect(added).toMatchObject({
      action: "bandwidth",
      value: 512 * 1024,
      time: "00:00",
    });
    expect(added.id).toBeUndefined();
  });

  // A day-less rule must be stopped in the browser, naming the rule, with nothing sent.
  it("validates days and bandwidth inline before sending", async () => {
    const { calls } = setup();
    const rule2 = await screen.findByRole("group", { name: "Rule 2" });
    await userEvent.click(within(rule2).getByRole("checkbox", { name: "Sat" }));
    await userEvent.click(within(rule2).getByRole("checkbox", { name: "Sun" }));
    await userEvent.clear(screen.getByLabelText("Limit for rule 2"));
    await userEvent.type(screen.getByLabelText("Limit for rule 2"), "fast");
    await userEvent.click(
      screen.getByRole("button", { name: "Save schedule" }),
    );
    expect(screen.getByText("Pick at least one day.")).toBeTruthy();
    expect(
      screen.getByLabelText("Limit for rule 2").getAttribute("aria-invalid"),
    ).toBe("true");
    expect(screen.getByRole("alert").textContent).toContain("not saved");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  // The server's field path rules[1].time must land at rule 2's time input.
  it("shows a server validation error at the rule it names", async () => {
    setup({
      "PUT /api/v1/schedules": new Response(
        JSON.stringify({
          error: "invalid schedule",
          detail: 'use 24-hour HH:MM, for example "07:30"',
          field: "rules[1].time",
        }),
        { status: 400 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Save schedule" }),
    );
    const err = await screen.findByText(/use 24-hour HH:MM/);
    const input = screen.getByLabelText("Time for rule 2");
    expect(input.getAttribute("aria-describedby")).toContain(err.id);
    expect(input.getAttribute("aria-invalid")).toBe("true");
  });

  // A server without schedules must show a note, not an error screen.
  it("tolerates a server without schedules", async () => {
    vi.stubGlobal("fetch", mockApi({}).fetch);
    render(<SchedulingSection />);
    expect(
      await screen.findByText(/does not support schedules yet/),
    ).toBeTruthy();
  });
});
