import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  Alert,
  Avatar,
  Badge,
  Breadcrumbs,
  Button,
  Callout,
  ChartLegend,
  EmptyState,
  Icon,
  IconButton,
  Input,
  Kbd,
  LineChart,
  Meter,
  PropertyList,
  SettingsRow,
  SettingsSection,
  Skeleton,
  Sparkline,
  Spinner,
  StatCard,
  Stepper,
  Textarea,
  Topbar,
  Select,
} from "./index.ts";

afterEach(cleanup);

// The design system's value is its class names and DOM, which the stylesheet
// targets. Each case pins the markup of the bundle component it was ported from.

describe("markup identical to the Azrty bundle", () => {
  it("Icon is an <i> with the lucide class, size and aria-hidden", () => {
    const { container } = render(<Icon name="server" size={20} />);
    const i = container.querySelector("i")!;
    expect(i.className).toBe("icon-server az-icon");
    expect(i.style.fontSize).toBe("20px");
    expect(i.getAttribute("aria-hidden")).toBe("true");
  });

  it("Icon with a label is an image with that name", () => {
    const { getByRole } = render(<Icon name="x" label="Close" />);
    expect(getByRole("img", { name: "Close" })).toBeTruthy();
  });

  it("Button maps variant, size, block and icon-only to modifier classes", () => {
    const { container, rerender } = render(
      <Button variant="secondary" size="sm" icon="pause">
        Pause
      </Button>,
    );
    const b = container.querySelector("button")!;
    expect(b.className).toBe("az-btn az-btn--secondary az-btn--sm");
    expect(b.type).toBe("button");
    expect(b.querySelector("i")!.style.fontSize).toBe("13px");
    rerender(<Button block variant="ghost" icon="plus" />);
    expect(container.querySelector("button")!.className).toBe(
      "az-btn az-btn--ghost az-btn--block az-btn--icon-only",
    );
  });

  it("IconButton labels itself with aria-label and title", () => {
    const { getByRole } = render(
      <IconButton icon="bell" label="Notifications" />,
    );
    const b = getByRole("button", { name: "Notifications" });
    expect(b.className).toBe("az-iconbtn");
    expect(b.getAttribute("title")).toBe("Notifications");
  });

  it("Badge renders tone, dot and icon", () => {
    const { container } = render(
      <Badge tone="good" dot icon="check">
        Done
      </Badge>,
    );
    expect(
      container.querySelector(".az-badge.az-badge--good .az-badge__dot"),
    ).toBeTruthy();
    expect(container.querySelector("i.icon-check")).toBeTruthy();
  });

  it("Alert is role=alert for bad and status otherwise, with title, body and action", () => {
    const { container, rerender } = render(
      <Alert tone="bad" title="Oops" action={<button>Retry</button>}>
        Details
      </Alert>,
    );
    const a = container.querySelector(".az-alert")!;
    expect(a.className).toBe("az-alert az-alert--bad");
    expect(a.getAttribute("role")).toBe("alert");
    expect(a.querySelector(".az-alert__title")!.textContent).toBe("Oops");
    expect(a.querySelector(".az-alert__action button")).toBeTruthy();
    expect(a.querySelector("i.icon-circle-x")).toBeTruthy();
    rerender(<Alert tone="warn">x</Alert>);
    expect(container.querySelector(".az-alert")!.getAttribute("role")).toBe(
      "status",
    );
  });

  it("Meter exposes a meter role and sizes bars by percentage; auto tone warns at 75% and fails at 90%", () => {
    const { container, rerender } = render(
      <Meter value={50} label="Disk" valueLabel="50 / 100" />,
    );
    const t = container.querySelector(".az-meter__track")!;
    expect(t.getAttribute("role")).toBe("meter");
    expect(t.getAttribute("aria-valuenow")).toBe("50");
    expect(
      (container.querySelector(".az-meter__bar") as HTMLElement).style.width,
    ).toBe("50%");
    rerender(<Meter value={80} tone="auto" />);
    expect(
      (container.querySelector(".az-meter__bar") as HTMLElement).style
        .background,
    ).toContain("--az-warn");
    rerender(<Meter value={95} tone="auto" size="lg" />);
    expect(container.querySelector(".az-meter")!.className).toContain(
      "az-meter--lg",
    );
    expect(
      (container.querySelector(".az-meter__bar") as HTMLElement).style
        .background,
    ).toContain("--az-bad");
  });

  it("StatCard lays out head, value, unit, sub and a sparkline", () => {
    const { container } = render(
      <StatCard
        label="Speed"
        value="84.2"
        unit="MB/s"
        icon="arrow-down"
        sub="wire"
        trend={[1, 2, 3]}
      />,
    );
    expect(
      container.querySelector(".az-card.az-stat .az-stat__head"),
    ).toBeTruthy();
    expect(
      container.querySelector(".az-stat__value .az-stat__unit")!.textContent,
    ).toBe("MB/s");
    expect(container.querySelector(".az-stat__sub")!.textContent).toBe("wire");
    expect(
      container.querySelector(".az-stat__spark svg polyline"),
    ).toBeTruthy();
  });

  it("Sparkline needs two points; LineChart draws a line per series and the axis ticks", () => {
    const { container, rerender } = render(
      <Sparkline data={[1]} height={20} />,
    );
    expect(container.querySelector("svg")).toBeNull();
    rerender(<Sparkline data={[1, 3, 2]} />);
    expect(container.querySelectorAll("polyline")).toHaveLength(1);
    rerender(
      <LineChart
        series={[{ data: [1, 2, 3] }, { data: [3, 2, 1] }]}
        labels={["a", "b"]}
        yTicks={4}
      />,
    );
    expect(container.querySelectorAll("polyline")).toHaveLength(2);
    expect(container.querySelectorAll(".az-chart__scale span")).toHaveLength(5);
    expect(container.querySelectorAll(".az-chart__x span")).toHaveLength(2);
  });

  it("ChartLegend colours swatches from the chart palette", () => {
    const { container } = render(
      <ChartLegend items={[{ label: "A", value: "1" }, { label: "B" }]} />,
    );
    const sw = container.querySelectorAll<HTMLElement>(".az-legend__swatch");
    expect(sw[1]!.style.background).toContain("--az-chart-2");
    expect(container.querySelector(".az-legend__value")!.textContent).toBe("1");
  });

  it("Input links its label, marks errors and shows hint or error text", () => {
    const { container, getByLabelText, rerender } = render(
      <Input label="Host name" hint="the host" />,
    );
    expect(getByLabelText("Host name").id).toBe("az-host-name");
    expect(container.querySelector(".az-field__hint")!.textContent).toBe(
      "the host",
    );
    rerender(
      <Input label="Host name" error="Required" icon="server" mono size="sm" />,
    );
    expect(container.querySelector(".az-field")!.className).toBe(
      "az-field az-field--error",
    );
    expect(container.querySelector(".az-input-wrap")!.className).toBe(
      "az-input-wrap az-input-wrap--icon",
    );
    const input = container.querySelector("input")!;
    expect(input.className).toBe("az-input az-input--mono az-input--sm");
    expect(input.getAttribute("aria-invalid")).toBe("true");
  });

  it("Select takes strings or {value,label} and adds the chevron", () => {
    const { container } = render(
      <Select label="Role" options={["a", { value: "b", label: "Bee" }]} />,
    );
    expect(
      [...container.querySelectorAll("option")].map((o) => o.textContent),
    ).toEqual(["a", "Bee"]);
    expect(
      container.querySelector(".az-select-wrap .az-select__chev"),
    ).toBeTruthy();
  });

  it("Textarea defaults to four rows with the mono modifier", () => {
    const { container } = render(<Textarea label="Notes" mono />);
    const t = container.querySelector("textarea")!;
    expect(t.rows).toBe(4);
    expect(t.className).toBe("az-input az-textarea az-input--mono");
  });

  it("Topbar renders crumbs with the current page in <b>, and the LIVE marker", () => {
    const { container, rerender } = render(
      <Topbar crumbs={["gonzbd", "Queue"]}>x</Topbar>,
    );
    expect(container.querySelector(".az-crumbs b")!.textContent).toBe("Queue");
    expect(container.querySelector(".az-live")!.textContent).toBe("LIVE");
    rerender(<Topbar crumbs={["a"]} live={false} />);
    expect(container.querySelector(".az-live")).toBeNull();
  });

  it("Breadcrumbs marks the last crumb as the current page", () => {
    const { getByText } = render(
      <Breadcrumbs
        items={["Home", { label: "Docs", href: "#/docs" }, "Page"]}
      />,
    );
    expect(getByText("Page").getAttribute("aria-current")).toBe("page");
    expect(getByText("Docs").getAttribute("href")).toBe("#/docs");
  });

  it("Callout, EmptyState, Kbd, Avatar, Skeleton, Spinner keep their classes", () => {
    const { container } = render(
      <div>
        <Callout kind="warning" title="Careful">
          body
        </Callout>
        <EmptyState title="Nothing" description="d" action={<b>go</b>} />
        <Kbd keys={["G", "Q"]} />
        <Avatar name="Pascal Watteel" />
        <Skeleton lines={3} />
        <Spinner label="Loading" />
      </div>,
    );
    expect(
      container.querySelector(
        ".az-callout.az-callout--warning i.icon-triangle-alert",
      ),
    ).toBeTruthy();
    expect(
      container.querySelector(".az-empty h3.az-empty__title")!.textContent,
    ).toBe("Nothing");
    expect(container.querySelectorAll(".az-kbd-combo kbd.az-kbd")).toHaveLength(
      2,
    );
    expect(container.querySelector(".az-av")!.textContent).toBe("PW");
    expect(container.querySelectorAll(".az-skel-lines .az-skel")).toHaveLength(
      3,
    );
    expect(
      container.querySelector(".az-spinner-wrap .az-spinner"),
    ).toBeTruthy();
  });

  it("Stepper marks done, current and todo steps", () => {
    const { container } = render(
      <Stepper
        steps={["A", "B", { label: "C", description: "last" }]}
        current={1}
      />,
    );
    const li = [...container.querySelectorAll("li")].map((l) => l.className);
    expect(li).toEqual([
      "az-step az-step--done",
      "az-step az-step--current",
      "az-step az-step--todo",
    ]);
    expect(
      container
        .querySelector(".az-step--current")!
        .getAttribute("aria-current"),
    ).toBe("step");
  });

  it("PropertyList and Settings parts use the design's classes", () => {
    const { container } = render(
      <div>
        <PropertyList items={[{ label: "Id", value: "42", mono: true }]} />
        <SettingsSection
          title="Paths"
          description="where"
          footer={<button>Save</button>}
          footerNote="note"
          form
        >
          <SettingsRow label="Folder" description="d">
            <input />
          </SettingsRow>
        </SettingsSection>
      </div>,
    );
    expect(
      container.querySelector("dl.az-props dd.az-props__mono"),
    ).toBeTruthy();
    expect(
      container.querySelector(
        "section.az-card.az-set-section .az-set-section__body--form",
      ),
    ).toBeTruthy();
    expect(
      container.querySelector(
        ".az-set-section__foot .az-set-section__foot-note",
      ),
    ).toBeTruthy();
    expect(
      container.querySelector(
        ".az-set-row .az-set-row__text .az-set-row__label",
      )!.textContent,
    ).toBe("Folder");
    expect(container.querySelector(".az-set-row__control input")).toBeTruthy();
  });
});
