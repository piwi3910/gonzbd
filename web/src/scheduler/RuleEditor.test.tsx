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
