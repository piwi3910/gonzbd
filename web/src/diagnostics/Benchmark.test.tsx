import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Benchmark } from "./Benchmark.tsx";
import type { BenchmarkControl } from "./hooks.ts";
import type { BenchmarkStatus } from "./types.ts";

afterEach(cleanup);

function control(
  status: BenchmarkStatus | null,
  over: Partial<BenchmarkControl> = {},
): BenchmarkControl {
  return {
    status,
    available: true,
    running: false,
    starting: false,
    error: "",
    start: vi.fn(() => Promise.resolve()),
    ...over,
  };
}

const MiB = 1048576;

// The select used to be disabled with one choice; each mode must be offered,
// say what it costs, and be the one that starts.
describe("Benchmark modes", () => {
  it("offers the four modes with what each costs and starts the chosen one", async () => {
    const bench = control({ state: "idle" });
    render(<Benchmark bench={bench} />);
    const select = screen.getByLabelText("Next run") as HTMLSelectElement;
    expect(select.disabled).toBe(false);
    expect(Array.from(select.options).map((o) => o.value)).toEqual([
      "full",
      "provider",
      "disk",
      "repair",
    ]);
    expect(Array.from(select.options).map((o) => o.text)).toEqual([
      "Full: provider, decode, disk",
      "Provider only",
      "Disk only",
      "par2 repair, 1 GB",
    ]);
    const user = userEvent.setup();
    await user.selectOptions(select, "repair");
    expect(screen.getByText(/Writes about 2.5 GB/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Run benchmark" }));
    expect(bench.start).toHaveBeenCalledWith("repair");
    await user.selectOptions(select, "disk");
    expect(screen.getByText(/No network/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Run benchmark" }));
    expect(bench.start).toHaveBeenLastCalledWith("disk");
  });

  it("runs the full mode by default", async () => {
    const bench = control({ state: "idle" });
    render(<Benchmark bench={bench} />);
    await userEvent.click(
      screen.getByRole("button", { name: "Run benchmark" }),
    );
    expect(bench.start).toHaveBeenCalledWith("full");
  });

  it("keeps the mode from being changed while a run is going", () => {
    render(
      <Benchmark bench={control({ state: "running" }, { running: true })} />,
    );
    expect(
      (screen.getByLabelText("Next run") as HTMLSelectElement).disabled,
    ).toBe(true);
  });

  // Each mode shows its own figure and nothing it did not measure.
  it("shows the figure of a repair run and no bottleneck", () => {
    render(
      <Benchmark
        bench={control({
          state: "done",
          mode: "repair",
          finished_at: "2026-05-01T12:00:20Z",
          measurements: {
            repair: {
              data_bytes: 1024 * MiB,
              bad_slices: 10,
              threads: 4,
              kernel: "avx2",
              verify_sec: 3.1,
              repair_sec: 6.3,
              bytes_per_sec: 109 * MiB,
            },
          },
        })}
      />,
    );
    // The option of the select and the row of the figure.
    expect(screen.getAllByText("par2 repair, 1 GB")).toHaveLength(2);
    expect(screen.getByText("9.4 s")).toBeTruthy();
    expect(screen.queryByText(/Most likely limit/)).toBeNull();
    expect(screen.queryByText(/^Provider \(/)).toBeNull();
  });

  it("shows only the disk figure after a disk-only run", () => {
    render(
      <Benchmark
        bench={control({
          state: "done",
          mode: "disk",
          finished_at: "2026-05-01T12:00:20Z",
          measurements: {
            storage: {
              write_sync: { bytes_per_sec: 612 * MiB, samples: 9 },
              dir: "/downloads/incomplete",
            },
          },
        })}
      />,
    );
    const card = screen
      .getByRole("heading", { name: "Benchmark" })
      .closest("section")!;
    expect(
      within(card).getByText("Disk write, /downloads/incomplete"),
    ).toBeTruthy();
    expect(within(card).getByText("612 MiB/s")).toBeTruthy();
    expect(within(card).queryByText(/Decode/)).toBeNull();
    expect(within(card).queryByText(/Most likely limit/)).toBeNull();
  });

  it("shows why a mode could not measure", () => {
    render(
      <Benchmark
        bench={control({
          state: "failed",
          mode: "provider",
          error: "no enabled server is available to probe.",
        })}
      />,
    );
    expect(
      screen.getByText(/The benchmark failed: no enabled server is available/),
    ).toBeTruthy();
  });
});
