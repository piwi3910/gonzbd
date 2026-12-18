import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { PipelineCard } from "./Diagnostics.tsx";
import type { LocalSummary, MetricsSummary } from "./types.ts";

const MIB = 1_048_576;

const local: LocalSummary = {
  decode_cpu_percent: 38.5,
  write_bytes_per_sec: 37_748_736,
  write_queue_depth: 3,
  write_backlog_bytes: 2 * MIB,
  write_backlog_peak_bytes: 9 * MIB,
  memory_budget_bytes: 440 * MIB,
  memory_in_use_bytes: 33 * MIB,
  memory_budget_auto: true,
  memory_budget_wanted_bytes: 440 * MIB,
  memory_budget_max_bytes: 1024 * MIB,
  memory_limit_bytes: 4096 * MIB,
  write_latency_ms: 0.4,
  checkpoint_latency_ms: 3.2,
  active_downloads: 1,
};

function card(over: Partial<LocalSummary>) {
  const s = {
    decoded_bytes_per_sec: 41_943_040,
    network_bytes_per_sec: 44_040_192,
    articles: { per_sec: 12.5 },
    local: { ...local, ...over },
    process: { cpu_cores: 8 },
    servers: [],
  } as unknown as MetricsSummary;
  return render(<PipelineCard s={s} />);
}

afterEach(cleanup);

// The pipeline card must say whether the buffer budget is automatic or fixed
// and why it has its size, so an admin never has to guess where the figure
// comes from (GONZBD-259).
describe("PipelineCard budget", () => {
  it("names an automatic budget and what it was sized for", () => {
    card({});
    const why = screen.getByTestId("budget-why").textContent ?? "";
    expect(why).toContain("Automatic budget of 440 MiB");
    expect(why).toContain("requests in flight (440 MiB");
    expect(why).toContain("Memory limit 4.0 GiB");
  });

  it("says when the automatic budget sits at its ceiling and what to do", () => {
    card({
      memory_budget_bytes: 1024 * MIB,
      memory_budget_wanted_bytes: 1500 * MIB,
    });
    const why = screen.getByTestId("budget-why").textContent ?? "";
    expect(why).toContain("at its ceiling of 1.0 GiB");
    expect(why).toContain("Raise the container memory or set memory_budget");
  });

  it("says when the budget is at its minimum", () => {
    card({
      memory_budget_bytes: 256 * MIB,
      memory_budget_wanted_bytes: 60 * MIB,
    });
    expect(screen.getByTestId("budget-why").textContent).toContain(
      "its minimum",
    );
  });

  it("says a set budget is fixed", () => {
    card({
      memory_budget_auto: false,
      memory_budget_bytes: 1024 * MIB,
      memory_budget_wanted_bytes: 0,
      memory_budget_max_bytes: 1024 * MIB,
      memory_limit_bytes: 0,
    });
    const why = screen.getByTestId("budget-why").textContent ?? "";
    expect(why).toContain("Fixed budget of 1.0 GiB");
    expect(why).not.toContain("Automatic");
  });

  it("does not guess a limit it does not know", () => {
    card({ memory_limit_bytes: 0 });
    expect(screen.getByTestId("budget-why").textContent).toContain(
      "memory limit is unknown",
    );
  });
});
