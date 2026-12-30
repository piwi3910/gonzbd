import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  Accordion,
  Checkbox,
  CodeBlock,
  CommandPalette,
  DateRangePicker,
  Drawer,
  DropdownMenu,
  Modal,
  Pagination,
  RadioGroup,
  SegmentedControl,
  Sidebar,
  Switch,
  Tabs,
  TagInput,
  Toast,
} from "./index.ts";
import { placeMenu } from "./disclosure.tsx";

afterEach(cleanup);

describe("controls", () => {
  // A checkbox ignoring `indeterminate` would never show the mixed state.
  it("Checkbox sets the indeterminate DOM property and swaps the icon", () => {
    const { container, rerender } = render(
      <Checkbox label="All" indeterminate readOnly />,
    );
    expect(
      (container.querySelector("input") as HTMLInputElement).indeterminate,
    ).toBe(true);
    expect(container.querySelector("i.icon-minus")).toBeTruthy();
    rerender(<Checkbox label="All" readOnly />);
    expect(
      (container.querySelector("input") as HTMLInputElement).indeterminate,
    ).toBe(false);
    expect(container.querySelector("i.icon-check")).toBeTruthy();
  });

  // The switch is a checkbox with role=switch, not a button, so forms and labels keep working.
  it("Switch toggles through its label and has the switch role", async () => {
    const onChange = vi.fn();
    render(
      <Switch
        label="Enabled"
        hint="why"
        onChange={onChange}
        labelPosition="end"
      />,
    );
    const sw = screen.getByRole("switch", { name: /Enabled/ });
    await userEvent.click(screen.getByText("Enabled"));
    expect((sw as HTMLInputElement).checked).toBe(true);
    expect(onChange).toHaveBeenCalledOnce();
    expect(sw.closest("label")!.className).toBe(
      "az-check az-check--switch az-check--end",
    );
  });

  // Uncontrolled it keeps its own choice, controlled it follows the prop.
  it("RadioGroup is uncontrolled by default and controlled with value", async () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <RadioGroup
        label="Mode"
        name="m"
        options={["a", "b"]}
        onChange={onChange}
      />,
    );
    expect(
      (screen.getByRole("radio", { name: "a" }) as HTMLInputElement).checked,
    ).toBe(true);
    await userEvent.click(screen.getByRole("radio", { name: "b" }));
    expect(
      (screen.getByRole("radio", { name: "b" }) as HTMLInputElement).checked,
    ).toBe(true);
    expect(onChange).toHaveBeenCalledWith("b");
    rerender(
      <RadioGroup
        label="Mode"
        name="m"
        options={["a", "b"]}
        value="a"
        onChange={onChange}
      />,
    );
    expect(
      (screen.getByRole("radio", { name: "a" }) as HTMLInputElement).checked,
    ).toBe(true);
  });
});

describe("selection and navigation", () => {
  it("SegmentedControl reports the chosen value and marks it checked", async () => {
    const onChange = vi.fn();
    render(
      <SegmentedControl
        aria-label="Range"
        options={["15m", "1h", "6h"]}
        defaultValue="1h"
        onChange={onChange}
      />,
    );
    expect(
      screen.getByRole("radio", { name: "1h" }).getAttribute("aria-checked"),
    ).toBe("true");
    await userEvent.click(screen.getByRole("radio", { name: "6h" }));
    expect(onChange).toHaveBeenCalledWith("6h");
    expect(screen.getByRole("radio", { name: "6h" }).className).toContain(
      "az-seg__item--active",
    );
  });

  // A controlled Tabs must not move on click until the parent changes `value`.
  it("Tabs is controlled when value is given", async () => {
    const onChange = vi.fn();
    render(
      <Tabs
        value="a"
        onChange={onChange}
        items={[
          { id: "a", label: "A", count: 2 },
          { id: "b", label: "B" },
        ]}
      />,
    );
    await userEvent.click(screen.getByRole("tab", { name: "B" }));
    expect(onChange).toHaveBeenCalledWith("b");
    expect(
      screen.getByRole("tab", { name: /A/ }).getAttribute("aria-selected"),
    ).toBe("true");
    expect(
      screen.getByRole("tab", { name: "B" }).getAttribute("aria-selected"),
    ).toBe("false");
  });

  it("Pagination clamps, disables the ends and elides long ranges", async () => {
    const onChange = vi.fn();
    render(
      <Pagination
        page={1}
        pageCount={20}
        total={200}
        pageSize={10}
        onChange={onChange}
      />,
    );
    expect(screen.getByText("1–10 of 200")).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Previous page",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    expect(screen.getByText("…")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Next page" }));
    expect(onChange).toHaveBeenCalledWith(2);
    await userEvent.click(screen.getByRole("button", { name: "20" }));
    expect(onChange).toHaveBeenCalledWith(20);
  });

  it("Accordion opens one panel at a time unless multiple", async () => {
    const items = [
      { id: "a", title: "First", content: "one" },
      { id: "b", title: "Second", content: "two" },
    ];
    const { rerender } = render(<Accordion items={items} />);
    await userEvent.click(screen.getByRole("button", { name: "First" }));
    await userEvent.click(screen.getByRole("button", { name: "Second" }));
    expect(
      screen
        .getByRole("button", { name: "First" })
        .getAttribute("aria-expanded"),
    ).toBe("false");
    expect(
      screen
        .getByRole("button", { name: "Second" })
        .getAttribute("aria-expanded"),
    ).toBe("true");
    rerender(<Accordion key="m" items={items} multiple defaultOpen={["a"]} />);
    await userEvent.click(screen.getByRole("button", { name: "Second" }));
    expect(
      screen
        .getByRole("button", { name: "First" })
        .getAttribute("aria-expanded"),
    ).toBe("true");
    expect(
      screen
        .getByRole("button", { name: "Second" })
        .getAttribute("aria-expanded"),
    ).toBe("true");
  });

  it("Sidebar highlights the active item, shows the badge, status and signs out", async () => {
    const onSelect = vi.fn();
    const onSignOut = vi.fn();
    render(
      <Sidebar
        items={[
          {
            id: "q",
            label: "Queue",
            icon: "download",
            badge: 2,
            href: "#/downloads",
          },
          { id: "h", label: "History", icon: "history" },
        ]}
        active="q"
        onSelect={onSelect}
        status="3 of 4 servers up"
        user={{ name: "Pascal", role: "Admin" }}
        onSignOut={onSignOut}
      />,
    );
    const q = screen.getByRole("link", { name: /Queue/ });
    expect(q.getAttribute("aria-current")).toBe("page");
    expect(within(q).getByText("2").className).toBe("az-nav__badge");
    await userEvent.click(screen.getByRole("button", { name: "History" }));
    expect(onSelect).toHaveBeenCalledWith("h");
    expect(screen.getByText("3 of 4 servers up")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Sign out" }));
    expect(onSignOut).toHaveBeenCalledOnce();
  });
});

describe("overlays", () => {
  // Menus that stay open after a choice, Escape or an outside click trap the user.
  // A card with overflow:hidden must not clip the panel, so it lives in document.body.
  it("DropdownMenu renders its panel in document.body, outside a clipping ancestor", async () => {
    const { container } = render(
      <div style={{ overflow: "hidden" }}>
        <DropdownMenu
          trigger={<button>More</button>}
          items={[{ label: "Pause" }]}
        />
      </div>,
    );
    await userEvent.click(screen.getByRole("button", { name: "More" }));
    const menu = screen.getByRole("menu");
    expect(container.contains(menu)).toBe(false);
    expect(menu.parentElement).toBe(document.body);
    expect(menu.className).toContain("az-menu--float");
  });

  it("placeMenu opens below, flips above when cramped, and keeps align and the viewport edge", () => {
    const vp = { width: 800, height: 600 };
    const size = { width: 200, height: 120 };
    const at = (top: number, left = 100, w = 80) => ({
      top,
      bottom: top + 30,
      left,
      right: left + w,
    });
    expect(placeMenu(at(100), size, vp, "start")).toEqual({
      top: 136,
      left: 100,
      above: false,
      maxHeight: 456,
    });
    // No room below the trigger: flips above, with the same 6px gap.
    expect(placeMenu(at(540), size, vp, "start")).toEqual({
      top: 414,
      left: 100,
      above: true,
      maxHeight: 526,
    });
    // Too tall for either side: opens on the roomier one and is capped to it, so it scrolls.
    expect(
      placeMenu(at(200), { width: 200, height: 700 }, vp, "start"),
    ).toEqual({
      top: 236,
      left: 100,
      above: false,
      maxHeight: 356,
    });
    expect(
      placeMenu(at(400), { width: 200, height: 700 }, vp, "start"),
    ).toEqual({
      top: 8,
      left: 100,
      above: true,
      maxHeight: 386,
    });
    // No room either way: stays below.
    expect(
      placeMenu(at(50), size, { width: 800, height: 150 }, "start").above,
    ).toBe(false);
    // align end right-aligns to the trigger.
    expect(placeMenu(at(100, 500), size, vp, "end").left).toBe(380);
    // Clamped to the viewport on both sides.
    expect(placeMenu(at(100, 700), size, vp, "start").left).toBe(592);
    expect(placeMenu(at(100, 0, 40), size, vp, "end").left).toBe(8);
  });

  it("DropdownMenu opens, runs an item and closes; Escape and outside clicks close it", async () => {
    const onSelect = vi.fn();
    render(
      <div>
        <DropdownMenu
          trigger={<button>More</button>}
          items={[
            { heading: "Job" },
            { label: "Pause", onSelect },
            { divider: true },
            { label: "Delete", danger: true },
          ]}
        />
        <p>outside</p>
      </div>,
    );
    expect(screen.queryByRole("menu")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "More" }));
    expect(screen.getByRole("menu")).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "Delete" }).className,
    ).toContain("az-menu__item--danger");
    await userEvent.click(screen.getByRole("menuitem", { name: "Pause" }));
    expect(onSelect).toHaveBeenCalledOnce();
    expect(screen.queryByRole("menu")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "More" }));
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "More" }));
    await userEvent.click(screen.getByText("outside"));
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("Modal closes on Escape, the close button and the backdrop but not on a click inside", async () => {
    const onClose = vi.fn();
    render(
      <Modal
        title="Cancel job?"
        description="sure"
        onClose={onClose}
        actions={<button>Yes</button>}
      >
        body
      </Modal>,
    );
    const dlg = screen.getByRole("dialog", { name: "Cancel job?" });
    expect(dlg.getAttribute("aria-modal")).toBe("true");
    await userEvent.click(screen.getByText("body"));
    expect(onClose).not.toHaveBeenCalled();
    await userEvent.keyboard("{Escape}");
    expect(onClose).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalledTimes(2);
    await userEvent.click(dlg.parentElement!);
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  it("Modal and Drawer render nothing when closed and inline ones are not modal", () => {
    const { container, rerender } = render(<Modal open={false} title="t" />);
    expect(container.innerHTML).toBe("");
    rerender(<Drawer open={false} title="d" />);
    expect(container.innerHTML).toBe("");
    rerender(<Drawer inline title="Details" footer={<i>f</i>} />);
    const d = screen.getByRole("dialog", { name: "Details" });
    expect(d.getAttribute("aria-modal")).toBeNull();
    expect(d.className).toBe("az-drawer az-drawer--inline");
    expect(container.querySelector(".az-drawer-backdrop")).toBeNull();
  });

  it("Drawer moves focus in on open and back to the opener on close", async () => {
    function Host() {
      const [open, setOpen] = useState(false);
      return (
        <div>
          <button onClick={() => setOpen(true)}>Open</button>
          <Drawer open={open} title="Job" onClose={() => setOpen(false)}>
            <button>Inside</button>
          </Drawer>
        </div>
      );
    }
    render(<Host />);
    const opener = screen.getByRole("button", { name: "Open" });
    await userEvent.click(opener);
    expect(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Close" }),
    ).toBe(document.activeElement);
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(opener);
  });

  it("CommandPalette filters, groups, moves with arrows and runs the chosen item with Enter", async () => {
    const onSelect = vi.fn();
    const onClose = vi.fn();
    const items = [
      { group: "Actions", label: "Pause all downloads", hint: "P" },
      { group: "Pages", label: "Scheduler" },
      { group: "Pages", label: "Settings" },
    ];
    render(
      <CommandPalette items={items} onSelect={onSelect} onClose={onClose} />,
    );
    const input = screen.getByRole("textbox");
    expect(document.activeElement).toBe(input);
    expect(screen.getAllByRole("option")).toHaveLength(3);
    await userEvent.type(input, "s");
    // "Pause all downloads" matches too ("s" in downloads), so all three stay.
    await userEvent.type(input, "ch");
    expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual([
      "Scheduler",
    ]);
    await userEvent.clear(input);
    await userEvent.keyboard("{ArrowDown}{ArrowDown}{Enter}");
    expect(onSelect).toHaveBeenCalledWith(items[2]);
    expect(onClose).toHaveBeenCalled();
    await userEvent.type(input, "zzz");
    expect(screen.getByText(/No results for/)).toBeTruthy();
  });

  it("CommandPalette accepts a custom ranking function", async () => {
    const items = [{ label: "alpha" }, { label: "beta" }];
    render(
      <CommandPalette
        items={items}
        filter={(all, q) => (q ? [...all].reverse() : all)}
      />,
    );
    await userEvent.type(screen.getByRole("textbox"), "x");
    expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual([
      "beta",
      "alpha",
    ]);
  });

  it("Toast announces bad as an alert and dismisses", async () => {
    const onClose = vi.fn();
    render(
      <Toast tone="bad" title="Failed" onClose={onClose} static>
        detail
      </Toast>,
    );
    expect(screen.getByRole("alert").className).toContain("az-toast--static");
    await userEvent.click(screen.getByRole("button", { name: "Dismiss" }));
    expect(onClose).toHaveBeenCalledOnce();
  });
});

describe("inputs", () => {
  it("TagInput adds on Enter and comma, ignores duplicates, removes by button and Backspace", async () => {
    const onChange = vi.fn();
    render(<TagInput label="Tags" onChange={onChange} defaultValue={["tv"]} />);
    const input = screen.getByRole("textbox", { name: "Tags" });
    await userEvent.type(input, "movies{Enter}tv,");
    expect(onChange).toHaveBeenLastCalledWith(["tv", "movies"]);
    await userEvent.click(screen.getByRole("button", { name: "Remove tv" }));
    expect(onChange).toHaveBeenLastCalledWith(["movies"]);
    await userEvent.type(input, "{Backspace}");
    expect(onChange).toHaveBeenLastCalledWith([]);
  });

  it("DateRangePicker applies presets and picks a range in two clicks", async () => {
    const onChange = vi.fn();
    render(<DateRangePicker today="2026-12-10" onChange={onChange} />);
    expect(screen.getByRole("button", { name: /4 Dec . 10 Dec/ })).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: /4 Dec/ }));
    await userEvent.click(screen.getByRole("button", { name: "Last 30 days" }));
    const r = onChange.mock.calls.at(-1)![0] as { from: Date; to: Date };
    expect(r.from.getDate()).toBe(11);
    expect(r.from.getMonth()).toBe(10);
    expect(r.to.getDate()).toBe(10);
    await userEvent.click(
      screen.getByRole("button", { name: "Previous month" }),
    );
    // November 2026: pick the 3rd then the 1st; the range orders itself.
    const grid = document.querySelector(".az-drp__grid")!;
    fireEvent.click(within(grid as HTMLElement).getAllByText("3")[0]!);
    fireEvent.click(within(grid as HTMLElement).getAllByText("1")[0]!);
    const picked = onChange.mock.calls.at(-1)![0] as { from: Date; to: Date };
    expect([picked.from.getDate(), picked.to.getDate()]).toEqual([1, 3]);
  });

  it("CodeBlock copies its code and shows Copied", async () => {
    const writeText = vi.fn(async () => undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });
    render(<CodeBlock title="curl" code="curl -X POST" />);
    await userEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(writeText).toHaveBeenCalledWith("curl -X POST");
    expect(screen.getByRole("button", { name: "Copied" })).toBeTruthy();
  });
});
