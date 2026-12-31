import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  Col,
  DataTable,
  DensityScope,
  EmptyBlock,
  ErrorBlock,
  FilterBar,
  Grid,
  LoadingBlock,
  PageHeader,
  Panel,
  ProtocolChip,
  SOURCE_STATES,
  SplitView,
  StatCard,
  StatePill,
  StatStrip,
  asKind,
  defaultMd,
  pillLook,
  type PillState,
} from "./index.ts";

afterEach(cleanup);

describe("PageHeader", () => {
  it("draws the trail with links before the page, the title, the line of context and the actions", () => {
    render(
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: "#/overview" },
          { label: "Downloads" },
        ]}
        title="Downloads"
        sub="14 jobs"
        actions={<button type="button">Add</button>}
      />,
    );
    const trail = screen.getByRole("navigation", { name: "Breadcrumb" });
    expect(
      within(trail).getByRole("link", { name: "Gonzo" }).getAttribute("href"),
    ).toBe("#/overview");
    expect(
      within(trail).getByText("Downloads").getAttribute("aria-current"),
    ).toBe("page");
    expect(
      screen.getByRole("heading", { level: 1, name: "Downloads" }),
    ).toBeTruthy();
    expect(screen.getByText("14 jobs")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add" })).toBeTruthy();
  });

  it("draws no trail without crumbs", () => {
    render(<PageHeader title="Sources" />);
    expect(screen.queryByRole("navigation")).toBeNull();
  });
});

describe("Panel and StatCard", () => {
  it("names a panel by its title and puts the actions in its header", () => {
    render(
      <Panel
        title="Throughput"
        subtitle="by protocol"
        actions={<button type="button">1h</button>}
      >
        body
      </Panel>,
    );
    const p = screen.getByRole("region", { name: "Throughput" });
    expect(within(p).getByText("by protocol")).toBeTruthy();
    expect(within(p).getByRole("button", { name: "1h" })).toBeTruthy();
    expect(within(p).getByText("body")).toBeTruthy();
  });

  it("draws a figure with its unit and sub-line, and a link when given an address", () => {
    render(
      <StatStrip label="Totals">
        <StatCard
          label="Download"
          value="86.3"
          unit="MiB/s"
          sub="Usenet 61"
          tone="good"
        />
        <StatCard label="Jobs" value="5" href="#/downloads" />
      </StatStrip>,
    );
    const strip = screen.getByRole("region", { name: "Totals" });
    expect(within(strip).getByText("86.3")).toBeTruthy();
    expect(within(strip).getByText("MiB/s")).toBeTruthy();
    expect(within(strip).getByText("Usenet 61")).toBeTruthy();
    expect(
      within(strip).getByRole("link", { name: /Jobs/ }).getAttribute("href"),
    ).toBe("#/downloads");
  });
});

describe("Grid", () => {
  it("gives a column its span and defaults for the medium and small screens", () => {
    render(
      <Grid>
        <Col span={8}>a</Col>
        <Col span={4} sm={6}>
          b
        </Col>
        <Col span={6} md={4}>
          c
        </Col>
      </Grid>,
    );
    const col = (name: string) => screen.getByText(name) as HTMLElement;
    expect(col("a").style.getPropertyValue("--gz2-span")).toBe("8");
    // A wide column takes the whole row on a medium screen, a narrow one doubles.
    expect(col("a").style.getPropertyValue("--gz2-span-md")).toBe("12");
    expect(col("b").style.getPropertyValue("--gz2-span-md")).toBe("8");
    expect(col("b").style.getPropertyValue("--gz2-span-sm")).toBe("6");
    expect(col("c").style.getPropertyValue("--gz2-span-md")).toBe("4");
    expect(col("a").style.getPropertyValue("--gz2-span-sm")).toBe("12");
    expect(defaultMd(6)).toBe(12);
    expect(defaultMd(3)).toBe(6);
  });
});

describe("ProtocolChip", () => {
  it("shows each of the five kinds with its icon and name, and treats web as http and an unknown one as an NZB", () => {
    const names = ["Usenet", "BitTorrent", "Debrid", "HTTP", "Remote files"];
    ["nzb", "torrent", "debrid", "http", "remote"].forEach((kind, i) => {
      const { container, unmount } = render(<ProtocolChip kind={kind} />);
      expect(
        container.querySelector(".gz2-kind")?.getAttribute("data-kind"),
      ).toBe(kind);
      expect(container.querySelector("i")).not.toBeNull();
      expect(container.textContent).toBe(names[i]);
      unmount();
    });
    expect(asKind("web")).toBe("http");
    expect(asKind("")).toBe("nzb");
    expect(asKind(undefined)).toBe("nzb");
    expect(asKind("zip")).toBe("nzb");
  });

  it("is an image with the name as its text alternative when only the icon shows", () => {
    render(<ProtocolChip kind="torrent" iconOnly />);
    const chip = screen.getByRole("img");
    expect(chip.getAttribute("aria-label")).toBeTruthy();
    expect(chip.textContent).toBe("");
  });
});

describe("StatePill", () => {
  const jobStates = [
    "submitted",
    "fetching_nzb",
    "queued",
    "downloading",
    "verifying",
    "repairing",
    "extracting",
    "finalizing",
    "completed",
    "paused",
    "waiting_for_space",
    "failed",
    "cancelled",
  ] as const;

  it("has a word for every job and source state, so colour is never alone", () => {
    const all: PillState[] = [...jobStates, "seeding", ...SOURCE_STATES];
    for (const s of all) {
      const look = pillLook(s);
      expect(look.label, s).toBeTruthy();
      expect(look.label, s).not.toMatch(/^(queue|shell|common)\./);
    }
    expect(new Set(all.map((s) => pillLook(s).label)).size).toBe(all.length);
  });

  it("uses mint for good, amber for waiting and rose for failed", () => {
    expect(pillLook("healthy").tone).toBe("good");
    expect(pillLook("slow").tone).toBe("warn");
    expect(pillLook("down").tone).toBe("bad");
    expect(pillLook("failed").tone).toBe("bad");
    expect(pillLook("waiting_for_space").tone).toBe("warn");
    expect(pillLook("downloading").tone).toBe("info");
  });

  it("renders the label and marks the state on the element", () => {
    render(<StatePill state="seeding" />);
    expect(
      screen
        .getByText("Seeding")
        .closest("[data-state]")
        ?.getAttribute("data-state"),
    ).toBe("seeding");
  });
});

describe("FilterBar", () => {
  const options = [
    { value: "all", label: "All", count: 14 },
    { value: "nzb", label: "Usenet", icon: "newspaper", count: 6 },
    { value: "torrent", label: "BitTorrent" },
  ];

  it("chooses one chip at a time and marks it pressed", async () => {
    const onChange = vi.fn();
    render(
      <FilterBar
        label="Protocol"
        options={options}
        value="all"
        onChange={onChange}
      />,
    );
    const bar = screen.getByRole("group", { name: "Protocol" });
    expect(
      within(bar)
        .getByRole("button", { name: /^All/ })
        .getAttribute("aria-pressed"),
    ).toBe("true");
    expect(
      within(bar)
        .getByRole("button", { name: /Usenet/ })
        .getAttribute("aria-pressed"),
    ).toBe("false");
    await userEvent.click(within(bar).getByRole("button", { name: /Usenet/ }));
    expect(onChange).toHaveBeenCalledWith("nzb");
    expect(within(bar).getByText("14")).toBeTruthy();
  });

  it("toggles chips in the multiple mode", async () => {
    const onChange = vi.fn();
    render(
      <FilterBar
        multiple
        label="Protocol"
        options={options}
        value={["nzb"]}
        onChange={onChange}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: /BitTorrent/ }));
    expect(onChange).toHaveBeenLastCalledWith(["nzb", "torrent"]);
    await userEvent.click(screen.getByRole("button", { name: /Usenet/ }));
    expect(onChange).toHaveBeenLastCalledWith([]);
  });
});

describe("SplitView", () => {
  it("gives the list the width until a detail is shown, then names the pane", () => {
    const { rerender, container } = render(
      <SplitView list={<p>list</p>} detail={null} detailLabel="Job details" />,
    );
    expect(container.querySelector(".gz2-split--open")).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
    rerender(
      <SplitView
        list={<p>list</p>}
        detail={<p>detail</p>}
        detailLabel="Job details"
        onClose={() => {}}
      />,
    );
    expect(container.querySelector(".gz2-split--open")).not.toBeNull();
    expect(
      screen.getByRole("complementary", { name: "Job details" }),
    ).toBeTruthy();
  });

  it("closes from the button and from Escape inside the pane", async () => {
    const onClose = vi.fn();
    render(
      <SplitView
        list={<p>list</p>}
        detail={<button type="button">inside</button>}
        detailLabel="Details"
        onClose={onClose}
      />,
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Close details" }),
    );
    expect(onClose).toHaveBeenCalledTimes(1);
    screen.getByRole("button", { name: "inside" }).focus();
    await userEvent.keyboard("{Escape}");
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});

describe("DataTable", () => {
  interface Row {
    id: string;
    name: string;
    size: string;
  }
  const rows: Row[] = [
    { id: "a", name: "alpha.nzb", size: "1 GB" },
    { id: "b", name: "beta.iso", size: "2 GB" },
  ];
  const columns = [
    { id: "name", header: "Name", cell: (r: Row) => r.name },
    {
      id: "size",
      header: "Size",
      cell: (r: Row) => r.size,
      align: "end" as const,
      hideBelow: "md" as const,
    },
  ];

  it("lists the rows under named column headers", () => {
    render(
      <DataTable
        label="Jobs"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    const table = screen.getByRole("table", { name: "Jobs" });
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((h) => h.textContent),
    ).toEqual(["Name", "Size"]);
    expect(within(table).getAllByRole("row")).toHaveLength(3);
    expect(within(table).getByText("2 GB").className).toContain("gz2-end");
    expect(within(table).getByText("2 GB").className).toContain("gz2-hide-md");
  });

  it("activates a row by click, Enter and Space, and moves between rows with the arrow keys", async () => {
    const onActivate = vi.fn();
    render(
      <DataTable
        label="Jobs"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        onActivate={onActivate}
        activeKey="b"
      />,
    );
    const [first, second] = screen.getAllByRole("row").slice(1);
    expect(second!.getAttribute("aria-selected")).toBe("true");
    expect(first!.getAttribute("aria-selected")).toBe("false");
    await userEvent.click(first!);
    expect(onActivate).toHaveBeenLastCalledWith(rows[0]);
    first!.focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(second);
    await userEvent.keyboard("{Enter}");
    expect(onActivate).toHaveBeenLastCalledWith(rows[1]);
    await userEvent.keyboard(" ");
    expect(onActivate).toHaveBeenCalledTimes(3);
    await userEvent.keyboard("{ArrowUp}");
    expect(document.activeElement).toBe(first);
  });

  it("selects rows with checkboxes that name the row, and all of them from the header", async () => {
    const onChange = vi.fn();
    render(
      <DataTable
        label="Jobs"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        rowLabel={(r) => r.name}
        selection={{ keys: new Set(["a"]), onChange }}
      />,
    );
    expect(
      (
        screen.getByRole("checkbox", {
          name: "Select alpha.nzb",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select beta.iso" }),
    );
    expect([...onChange.mock.calls.at(-1)![0]]).toEqual(["a", "b"]);
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select all rows" }),
    );
    expect([...onChange.mock.calls.at(-1)![0]]).toEqual(["a", "b"]);
  });

  it("shows the empty block instead of a table without rows", () => {
    render(
      <DataTable
        label="Jobs"
        columns={columns}
        rows={[]}
        rowKey={(r: Row) => r.id}
        empty={<p>nothing</p>}
      />,
    );
    expect(screen.queryByRole("table")).toBeNull();
    expect(screen.getByText("nothing")).toBeTruthy();
  });

  it("pins the density on the table", () => {
    render(
      <DataTable
        label="Jobs"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        density="compact"
      />,
    );
    expect(screen.getByRole("table").className).toContain("gz2-table--compact");
  });
});

describe("empty, loading and error states", () => {
  it("says what is missing and offers the next step", () => {
    render(
      <EmptyBlock
        icon="server"
        title="No sources yet"
        description="Add one."
        action={<button type="button">Add a source</button>}
      />,
    );
    expect(
      screen.getByRole("heading", { name: "No sources yet" }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add a source" })).toBeTruthy();
  });

  it("announces a loading list as busy", () => {
    render(<LoadingBlock rows={3} />);
    const s = screen.getByRole("status");
    expect(s.getAttribute("aria-busy")).toBe("true");
    expect(within(s).getByText("Loading…")).toBeTruthy();
  });

  it("gives a failed request a title, a reason and Retry", async () => {
    const onRetry = vi.fn();
    render(
      <ErrorBlock message="The server is not answering." onRetry={onRetry} />,
    );
    const a = screen.getByRole("alert");
    expect(within(a).getByText("Could not load this")).toBeTruthy();
    expect(within(a).getByText("The server is not answering.")).toBeTruthy();
    await userEvent.click(within(a).getByRole("button", { name: "Retry" }));
    expect(onRetry).toHaveBeenCalled();
  });
});

describe("density", () => {
  it("pins a part of the page to one density", () => {
    const { container } = render(
      <DensityScope density="compact">x</DensityScope>,
    );
    expect(container.firstElementChild?.getAttribute("data-density")).toBe(
      "compact",
    );
  });
});

// The review's floor (v2-review.md section 4): nothing smaller than 12px text, no row below 28px.
describe("the stylesheet", () => {
  const css = readFileSync(join(import.meta.dirname, "v2.css"), "utf8");

  it("sets no font size below 12px", () => {
    const sizes = [...css.matchAll(/font-size:\s*([\d.]+)px/g)].map((m) =>
      Number(m[1]),
    );
    expect(sizes.length).toBeGreaterThan(2);
    for (const px of sizes) expect(px).toBeGreaterThanOrEqual(12);
    expect(css).toContain("--gz2-small: 12px");
  });

  it("keeps a table row at 28px or more at both densities", () => {
    expect(css).toMatch(/--gz2-row:\s*36px/);
    expect(css).toMatch(/\[data-density="compact"\][^}]*--gz2-row:\s*28px/s);
    expect(css).toMatch(/\.gz2-table--compact td\s*\{\s*height:\s*28px/);
    const heights = [
      ...css.matchAll(
        /\.gz2-table[^{]*td\s*\{[^}]*?(?<![-\w])height:\s*(\d+)px/g,
      ),
    ].map((m) => Number(m[1]));
    for (const px of heights) expect(px).toBeGreaterThanOrEqual(28);
  });

  it("gives a chip a target of 24px at least", () => {
    expect(css).toMatch(/\.gz2-chip\s*\{[^}]*min-height:\s*28px/s);
  });
});
