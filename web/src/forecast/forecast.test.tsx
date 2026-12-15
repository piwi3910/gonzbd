import { readFileSync } from "node:fs";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { en } from "../i18n/en/index.ts";
import { mockApi } from "../test/helpers.ts";
import { ForecastCard } from "./ForecastCard.tsx";
import { RankingCard } from "./RankingCard.tsx";
import { ageText, reasonText, type ForecastRecord } from "./model.ts";

const record = (over: Partial<ForecastRecord> = {}): ForecastRecord => ({
  job_id: "j1",
  class: "doubtful",
  sampled: 12,
  missing_share: 0.08,
  par2_coverage: 0.1,
  age_days: 400,
  age_rate: 0.9,
  created_at: "2026-12-12T10:00:00Z",
  outcome: "",
  finished_at: null,
  reasons: [
    {
      code: "sample_missing",
      severity: "warn",
      params: { missing: 1, sampled: 12 },
    },
    {
      code: "age_rate",
      severity: "warn",
      params: { age_days: 400, rate_pct: 90 },
    },
  ],
  ...over,
});

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("forecast reasons", () => {
  it("has a sentence for every reason code the server sends", () => {
    // Fails if a code added to internal/forecast has no key, so the interface would show a code.
    const go = readFileSync(
      join(
        import.meta.dirname,
        "..",
        "..",
        "..",
        "internal",
        "forecast",
        "forecast.go",
      ),
      "utf8",
    );
    const codes = [...go.matchAll(/Reason\w+ += "([a-z0-9_]+)"/g)].map(
      (m) => m[1]!,
    );
    expect(codes.length).toBeGreaterThanOrEqual(9);
    expect(
      codes.filter((c) => !(`forecast.reason.${c}` in en)),
      "reason codes the interface cannot word",
    ).toEqual([]);
  });

  it("words a reason from its code and figures, and shows an unknown code as it is", () => {
    // Fails if the figures land in the wrong place or a newer server's code hides.
    expect(
      reasonText({
        code: "par2_short",
        severity: "bad",
        params: { coverage_pct: 8, missing_pct: 12.5 },
      }),
    ).toBe("PAR2 covers 8 % but 12.5 % look missing");
    expect(
      reasonText({
        code: "age_rate",
        severity: "warn",
        params: { age_days: 3300, rate_pct: 61 },
      }),
    ).toBe("Posted 9 years ago; your servers have 61 % success at that age");
    expect(reasonText({ code: "from_the_future", severity: "info" })).toBe(
      "from_the_future",
    );
  });

  it("states an age in the unit that suits it", () => {
    // Fails if a young NZB is given in years or an old one in days.
    expect([ageText(1), ageText(45), ageText(90), ageText(800)]).toEqual([
      "1 day",
      "45 days",
      "3 months",
      "2 years",
    ]);
  });
});

describe("ForecastCard", () => {
  it("shows the badge, the reasons and, once the job ended, what happened", () => {
    // Fails if the job detail leaves out the class, a reason or the outcome.
    render(
      <ForecastCard
        record={record({ outcome: "failed" })}
        name="Show.S01E01"
      />,
    );
    expect(screen.getByText("Doubtful")).toBeTruthy();
    expect(
      screen.getByText("1 of 12 sampled articles missing on all servers"),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "Posted 13 months ago; your servers have 90 % success at that age",
      ),
    ).toBeTruthy();
    expect(screen.getByText("What happened: the job failed")).toBeTruthy();
  });

  it("is left out until a forecast exists", () => {
    // Fails if a job without a forecast shows an empty card.
    const { container } = render(<ForecastCard record={null} name="x" />);
    expect(container.textContent).toBe("");
  });
});

describe("RankingCard", () => {
  it("is off until switched on, and stores the choice", async () => {
    // Fails if ranking starts on, the switch does not call the API, or the card
    // claims a state the server did not confirm.
    let enabled = false;
    const api = mockApi({
      "GET /api/v1/servers/ranking": () => ({ enabled, min_samples: 100 }),
      "PUT /api/v1/servers/ranking": ({ init }: { init?: RequestInit }) => {
        enabled = (JSON.parse(String(init?.body)) as { enabled: boolean })
          .enabled;
        return { enabled, min_samples: 100 };
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<RankingCard />);
    const sw = await screen.findByRole("switch", {
      name: "Rank servers of the same priority by measured success",
    });
    expect((sw as HTMLInputElement).checked).toBe(false);
    expect(
      screen.getByText(/never moves across a priority tier or a role/),
    ).toBeTruthy();
    expect(screen.getByText(/needs 100 lookups in an age band/)).toBeTruthy();
    await userEvent.click(sw);
    await waitFor(() => expect((sw as HTMLInputElement).checked).toBe(true));
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toEqual({ enabled: true });
  });

  it("is left out when the server has no ranking", async () => {
    // Fails if a failed load leaves a broken switch.
    vi.stubGlobal("fetch", mockApi({}).fetch);
    const { container } = render(<RankingCard />);
    await new Promise((r) => setTimeout(r, 20));
    expect(container.textContent).toBe("");
  });
});
