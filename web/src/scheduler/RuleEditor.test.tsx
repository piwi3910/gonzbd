import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RuleEditor } from "./RuleEditor.tsx";
import { emptyRule } from "./model.ts";
import type { ScheduleRule } from "./types.ts";

afterEach(cleanup);

function setup(rule: ScheduleRule, onSave = vi.fn()) {
  render(
    <RuleEditor
      rule={rule}
      isNew={false}
      categories={["tv", "movies"]}
      servers={[
        { id: "s1", name: "Newshosting" },
        { id: "s2", name: "Eweka" },
      ]}
      serverErrors={{}}
      busy={false}
      onSave={onSave}
      onCancel={() => undefined}
    />,
  );
  return onSave;
}

describe("RuleEditor categories", () => {
  it("no longer says a rule with categories is not enforced", () => {
    // Fails if the old "Not enforced yet" hint comes back, or the editor stops explaining what categories do.
    setup(
      emptyRule({
        name: "Kids",
        action: "pause",
        categories: ["tv"],
      }),
    );
    expect(screen.queryByText(/Not enforced yet/)).toBeNull();
    expect(
      screen.getByText(
        "Applies to jobs of these categories only; other jobs are not held or limited by it",
      ),
    ).toBeTruthy();
  });

  it("says an empty rule applies to every job", () => {
    setup(emptyRule({ name: "All" }));
    expect(screen.getByText("Empty applies to every job")).toBeTruthy();
    expect(screen.queryByText(/Not enforced yet/)).toBeNull();
  });

  it("saves the categories with the rule", async () => {
    // Fails if the categories typed in the editor are dropped on save.
    const onSave = setup(
      emptyRule({ name: "Kids", action: "pause", categories: ["tv"] }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect(onSave.mock.calls[0]![0]).toMatchObject({
      name: "Kids",
      action: "pause",
      categories: ["tv"],
    });
  });
});

describe("RuleEditor speed as a share of the line speed", () => {
  // Fails if "40%" is saved as bytes, is refused, or the editor does not offer it.
  it("saves a percentage as percent and no value", async () => {
    const onSave = setup(emptyRule({ name: "Evenings", from: "18:00" }));
    expect(
      screen.getByText("Or a % of the measured line speed, e.g. 40%"),
    ).toBeTruthy();
    const box = screen.getByLabelText("Speed limit");
    await userEvent.clear(box);
    await userEvent.type(box, "40%");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved).toMatchObject({ action: "bandwidth", percent: 40 });
    expect(saved.value).toBeUndefined();
  });

  it("shows a stored percentage and keeps it when saved again", async () => {
    const onSave = setup(emptyRule({ percent: 25, value: undefined }));
    expect(
      (screen.getByLabelText("Speed limit") as HTMLInputElement).value,
    ).toBe("25%");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect(onSave.mock.calls[0]![0]).toMatchObject({ percent: 25 });
  });

  it("refuses 0% and 150%", async () => {
    const onSave = setup(emptyRule());
    const box = screen.getByLabelText("Speed limit");
    for (const bad of ["0%", "150%", "fast"]) {
      await userEvent.clear(box);
      await userEvent.type(box, bad);
      await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
      expect(
        await screen.findByText(/or a percentage of the line speed/),
      ).toBeTruthy();
    }
    expect(onSave).not.toHaveBeenCalled();
  });

  it("a value in MiB/s still saves as bytes", async () => {
    const onSave = setup(emptyRule());
    const box = screen.getByLabelText("Speed limit");
    await userEvent.clear(box);
    await userEvent.type(box, "12");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved.value).toBe(12 * 1024 * 1024);
    expect(saved.percent).toBeUndefined();
  });
});

describe("RuleEditor disable a server", () => {
  // Fails if the action is missing, saves without a server or an end, or sends categories with it.
  it("saves the chosen servers with a window", async () => {
    const onSave = setup(
      emptyRule({ name: "Backups", from: "01:00", until: "05:00" }),
    );
    await userEvent.selectOptions(screen.getByLabelText("Action"), "disable");
    expect(screen.queryByLabelText("Speed limit")).toBeNull();
    expect(screen.queryByText("Only for categories")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(await screen.findByText("Pick at least one server.")).toBeTruthy();
    expect(onSave).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("checkbox", { name: "Eweka" }));
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved).toMatchObject({
      action: "disable_server",
      servers: ["s2"],
      categories: [],
      from: "01:00",
      until: "05:00",
    });
    expect(saved.value).toBeUndefined();
  });

  it("needs an end so the server can be switched back on", async () => {
    const onSave = setup(emptyRule({ from: "01:00", until: "" }));
    await userEvent.selectOptions(screen.getByLabelText("Action"), "disable");
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Newshosting" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(
      await screen.findByText(
        "A disabled server needs an end time, so it can be switched back on.",
      ),
    ).toBeTruthy();
    expect(onSave).not.toHaveBeenCalled();
  });

  it("opens a stored rule with its servers ticked", () => {
    setup(
      emptyRule({
        action: "disable_server",
        value: undefined,
        servers: ["s1"],
        from: "01:00",
        until: "05:00",
      }),
    );
    expect(
      (
        screen.getByRole("checkbox", {
          name: "Newshosting",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
    expect(
      (screen.getByRole("checkbox", { name: "Eweka" }) as HTMLInputElement)
        .checked,
    ).toBe(false);
  });
});

describe("RuleEditor refresh action", () => {
  // GONZBD-235.5. "Refresh password lists" is an event at one time: no end,
  // no categories, nothing to ignore, and nothing left of an earlier end.
  // Fails if the action is not offered, still asks for an end or categories,
  // or saves a stale end time, categories or a speed with it.
  it("offers the action without an end, categories or force flag, and saves it plain", async () => {
    const onSave = setup(
      emptyRule({
        name: "Lists",
        from: "04:00",
        until: "05:00",
        categories: ["tv"],
      }),
    );
    await userEvent.selectOptions(screen.getByLabelText("Action"), "refresh");
    expect(screen.queryByLabelText("Until")).toBeNull();
    expect(screen.queryByText("Only for categories")).toBeNull();
    expect(screen.queryByLabelText("Speed limit")).toBeNull();
    expect(
      screen.getByText(/Fetches every enabled password list source/),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved).toMatchObject({
      action: "refresh_passwords",
      from: "04:00",
      until: "",
      categories: [],
    });
    expect(saved.value).toBeUndefined();
    expect(saved.servers).toBeUndefined();
  });

  it("opens a stored refresh rule with its action chosen", () => {
    setup(
      emptyRule({
        action: "refresh_passwords",
        value: undefined,
        from: "04:00",
        until: "",
        categories: [],
      }),
    );
    expect((screen.getByLabelText("Action") as HTMLSelectElement).value).toBe(
      "refresh",
    );
    expect(screen.queryByLabelText("Until")).toBeNull();
  });
});

describe("RuleEditor limit per protocol and alternative speeds", () => {
  // GONZBD-251. Fails if a protocol's limit is saved without its target, as a percent, with
  // categories, or opens as the global limit.
  it("saves the limit of one protocol with its target, in bytes and for no category", async () => {
    const onSave = setup(emptyRule({ name: "Nights", categories: ["tv"] }));
    await userEvent.selectOptions(
      screen.getByLabelText("Limit for"),
      "torrent_up",
    );
    expect(screen.queryByLabelText("Only for categories")).toBeNull();
    const box = screen.getByLabelText("Speed limit");
    await userEvent.clear(box);
    await userEvent.type(box, "30%");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(onSave).not.toHaveBeenCalled(); // a percent is for the global limit
    await userEvent.clear(box);
    await userEvent.type(box, "2 MiB/s");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved).toMatchObject({
      action: "bandwidth",
      target: "torrent_up",
      value: 2 * 1024 * 1024,
      categories: [],
    });
    expect(saved.percent).toBeUndefined();
  });

  it("opens a stored protocol rule with its target and leaves the global one without", async () => {
    const onSave = setup(
      emptyRule({ target: "usenet", value: 5 * 1024 * 1024 }),
    );
    expect(
      (screen.getByLabelText("Limit for") as HTMLSelectElement).value,
    ).toBe("usenet");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect((onSave.mock.calls[0]![0] as ScheduleRule).target).toBe("usenet");
    cleanup();
    const again = setup(emptyRule({ name: "Plain" }));
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(again).toHaveBeenCalledTimes(1));
    expect("target" in (again.mock.calls[0]![0] as ScheduleRule)).toBe(false);
  });

  // GONZBD-321. Fails if editing a rule that pauses one protocol turns it into the global pause.
  it("keeps the protocol of a pause rule when the rule is saved again", async () => {
    const onSave = setup(
      emptyRule({
        name: "Remote off hours",
        action: "pause",
        target: "remote",
      }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect(onSave.mock.calls[0]![0]).toMatchObject({
      action: "pause",
      target: "remote",
      categories: [],
    });
  });

  // GONZBD-322. Fails if a pause_seeding rule opens as another action and is saved as one.
  it("opens and saves a pause_seeding rule without changing its action", async () => {
    const onSave = setup(
      emptyRule({ name: "Quiet", action: "pause_seeding", until: "07:00" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect(onSave.mock.calls[0]![0]).toMatchObject({
      action: "pause_seeding",
      until: "07:00",
    });
  });

  it("saves the alternative speeds as an action without value, percent or categories", async () => {
    const onSave = setup(
      emptyRule({
        name: "Day",
        from: "08:00",
        until: "18:00",
        categories: ["tv"],
      }),
    );
    await userEvent.selectOptions(screen.getByLabelText("Action"), "altspeed");
    expect(screen.queryByLabelText("Speed limit")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    const saved = onSave.mock.calls[0]![0] as ScheduleRule;
    expect(saved).toMatchObject({
      action: "alt_speed",
      categories: [],
      until: "18:00",
    });
    expect(saved.value).toBeUndefined();
    expect(saved.percent).toBeUndefined();
    expect(saved.target).toBeUndefined();
  });
});
