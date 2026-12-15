import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { MetricsSummary } from "../diagnostics/types.ts";
import { mockApi } from "../test/helpers.ts";
import { ResourceReadout, resources } from "./resources.tsx";

const MIB = 1024 * 1024;

const base = {
  time: "2026-05-01T12:00:00Z",
  interval_seconds: 2,
  process: {
    cpu_percent: 80,
    worker_cpu_percent: 40,
    cpu_cores: 8,
    resident_bytes: 150 * MIB,
    go_bytes: 90 * MIB,
    goroutines: 90,
    cgroup: true,
    cgroup_cpu_percent: 92,
    cgroup_cpu_limit: 4,
    cgroup_throttled_sec: 12,
    cgroup_memory_bytes: 412 * MIB,
    cgroup_memory_max_bytes: 4096 * MIB,
  },
} as unknown as MetricsSummary;

const withProcess = (p: Partial<MetricsSummary["process"]>) =>
  ({ ...base, process: { ...base.process, ...p } }) as MetricsSummary;

function show(s: MetricsSummary) {
  const api = mockApi({ "GET /api/v1/metrics": { summary: s, families: [] } });
  vi.stubGlobal("fetch", api.fetch);
  render(<ResourceReadout />);
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("resources", () => {
  it("takes the container figures against the quota when cgroup v2 is present", () => {
    const r = resources(base);
    // 92% of one core out of a 4-core quota.
    expect(r.cpuShare).toBeCloseTo(0.23);
    expect(r.memory).toBe(412 * MIB);
    expect(r.memoryLimit).toBe(4096 * MIB);
    expect(r.warn).toBe(false);
  });

  it("adds the workers to the process and uses its RSS without cgroup", () => {
    const r = resources(withProcess({ cgroup: false, cgroup_cpu_limit: 0 }));
    // (80 + 40)% of one core out of every core (8).
    expect(r.cpuShare).toBeCloseTo(0.15);
    expect(r.memory).toBe(150 * MIB);
    expect(r.memoryLimit).toBe(0);
    expect(r.warn).toBe(false);
  });

  it("warns above 85% of the memory limit and not at it", () => {
    const at = withProcess({ cgroup_memory_bytes: 3481.6 * MIB });
    expect(resources(at).warn).toBe(false);
    const over = withProcess({ cgroup_memory_bytes: 3500 * MIB });
    expect(resources(over).warn).toBe(true);
  });

  it("never warns without a limit", () => {
    const r = resources(
      withProcess({
        cgroup_memory_bytes: 9000 * MIB,
        cgroup_memory_max_bytes: 0,
      }),
    );
    expect(r.warn).toBe(false);
  });
});

describe("ResourceReadout", () => {
  it("shows CPU and memory, each linking to Diagnostics, with the breakdown as tooltip", async () => {
    show(base);
    const cpu = await screen.findByText("CPU 23%");
    const mem = screen.getByText("RAM 412 MiB");
    const cpuLink = cpu.closest("a")!;
    const memLink = mem.closest("a")!;
    expect(cpuLink.getAttribute("href")).toBe("#/diagnostics");
    expect(memLink.getAttribute("href")).toBe("#/diagnostics");
    const cpuTip = cpuLink.getAttribute("title")!;
    expect(cpuTip).toContain("gonzbd process: 0.8 cores");
    expect(cpuTip).toContain("Repair and extract workers: 0.4 cores");
    expect(cpuTip).toContain("Cores available: 4.0");
    expect(cpuTip).toContain("throttled for 12 s");
    const memTip = memLink.getAttribute("title")!;
    expect(memTip).toContain("Memory 412 MiB / 4.0 GiB");
    expect(memTip).toContain("Container: 412 MiB");
    expect(memTip).toContain("gonzbd process: 150 MiB");
    expect(memTip).toContain("Go heap: 90.0 MiB");
    expect(memLink.hasAttribute("data-warn")).toBe(false);
  });

  it("turns the memory readout to the warning colour above 85% of the limit", async () => {
    show(withProcess({ cgroup_memory_bytes: 3600 * MIB }));
    const mem = (await screen.findByText("RAM 3.5 GiB")).closest("a")!;
    expect(mem.className).toContain("gz-res__item--warn");
    expect(mem.getAttribute("data-warn")).toBe("true");
    expect(screen.getByText("CPU 23%").closest("a")!.className).not.toContain(
      "warn",
    );
  });

  it("shows the process figures without cgroup", async () => {
    show(withProcess({ cgroup: false, cgroup_cpu_limit: 0 }));
    expect(await screen.findByText("CPU 15%")).toBeTruthy();
    const mem = screen.getByText("RAM 150 MiB").closest("a")!;
    expect(mem.getAttribute("title")).not.toContain("Container:");
    expect(mem.getAttribute("title")).toContain("Memory 150 MiB");
  });
});
