import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import type { QueueJob, RowFact } from "../api/types.ts";
import { en } from "../i18n/en/index.ts";
import nl from "../i18n/nl/index.ts";
import { setCatalogueForTest } from "../i18n/index.ts";
import { queueJob, queueList } from "../test/fixtures.ts";
import { QueueTable } from "./QueueTable.tsx";
import { JobRowFacts, factText, factTexts } from "./JobRowFacts.tsx";

const f = (code: string, params: RowFact["params"] = {}): RowFact => ({
  code,
  params,
});

afterEach(() => {
  cleanup();
  setCatalogueForTest("en", en);
});

describe("JobRowFacts (GONZBD-310)", () => {
  // Fails if a fact code of the server has no wording, or a param is shown wrongly.
  it("words every fact code from the catalogue", () => {
    expect(factText(f("servers", { count: 4 }))).toBe("4 servers");
    expect(factText(f("servers", { count: 1 }))).toBe("1 server");
    expect(factText(f("articles_ok_percent", { percent: 98.2 }))).toBe(
      "98.2% of articles",
    );
    expect(factText(f("seeds", { count: 12 }))).toBe("12 seeds");
    expect(factText(f("peers", { count: 1 }))).toBe("1 peer");
    expect(factText(f("service", { service: "realdebrid" }))).toBe(
      "via Real-Debrid",
    );
    expect(factText(f("cached", { cached: "cached" }))).toBe("cached");
    expect(factText(f("cached", { cached: "not_cached" }))).toBe("not cached");
    expect(factText(f("cached", { cached: "unknown" }))).toBe("cache unknown");
    expect(factText(f("mirrors", { count: 3 }))).toBe("3 mirrors");
    expect(factText(f("host", { host: "seedbox.example.net" }))).toBe(
      "from seedbox.example.net",
    );
  });

  // Fails if the fact is worded in English while another language is in force.
  it("follows the language in force", () => {
    setCatalogueForTest("nl", nl);
    expect(factText(f("servers", { count: 4 }))).toBe("4 servers");
    expect(factText(f("host", { host: "h.example" }))).toBe("van h.example");
    expect(factText(f("cached", { cached: "not_cached" }))).toBe(
      "niet in cache",
    );
  });

  // Fails if an unknown code or a malformed fact breaks the row or shows its code.
  it("ignores a code it does not know and keeps the rest of the row", () => {
    const facts = [
      f("servers", { count: 2 }),
      f("from_the_future", { x: 1 }),
      null as unknown as RowFact,
      f("seeds"),
    ];
    expect(factText(f("from_the_future"))).toBeNull();
    expect(factTexts(facts).slice(0, 1)).toEqual(["2 servers"]);
    expect(factTexts(undefined)).toEqual([]);
    expect(factTexts(null)).toEqual([]);
    render(
      <p data-testid="line">
        <JobRowFacts facts={facts} />
      </p>,
    );
    const line = screen.getByTestId("line").textContent ?? "";
    expect(line).toContain("2 servers");
    expect(line).not.toContain("from_the_future");
  });

  it("puts a separator before the first fact only when the line has something before it", () => {
    const facts = [f("servers", { count: 2 }), f("mirrors", { count: 2 })];
    const { container, rerender } = render(<JobRowFacts facts={facts} />);
    expect(container.textContent).toBe("2 servers · 2 mirrors");
    rerender(<JobRowFacts facts={facts} lead />);
    expect(container.textContent).toBe(" · 2 servers · 2 mirrors");
  });

  // Fails if the queue row does not show the facts of its job under the name.
  it("shows the facts under the name of a queue row, and survives a code it does not know", () => {
    const jobs: QueueJob[] = queueList([
      queueJob("a", {
        facts: [f("servers", { count: 3 }), f("brand_new", { n: 1 })],
      }),
    ]).jobs;
    render(
      <QueueTable
        jobs={jobs}
        variant="queue"
        selected={new Set()}
        onSelectedChange={() => undefined}
        progress={{}}
        actions={{ busy: new Set<string>() } as never}
        sortable={false}
        caption="Queue"
      />,
    );
    const row = screen
      .getByRole("link", { name: jobs[0]!.name })
      .closest("tr")!;
    expect(row.textContent).toContain("3 servers");
    expect(row.textContent).not.toContain("brand_new");
  });
});
