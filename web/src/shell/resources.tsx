import { cores, cpuLimit } from "../diagnostics/model.ts";
import type { MetricsSummary } from "../diagnostics/types.ts";
import { useMetrics } from "../diagnostics/useMetrics.ts";
import { Icon } from "../ds/index.ts";
import { formatBytes, formatPercent } from "../format.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";

/** The memory readout turns to the warning colour above this share of the limit. */
export const MEMORY_WARN_SHARE = 0.85;

export interface Resources {
  /** gonzbd's CPU as a share of the CPUs it may use (1 = all of them). */
  cpuShare: number;
  /** Memory in use, and its limit (0 when there is none). */
  memory: number;
  memoryLimit: number;
  /** The memory figure is the container's (cgroup v2), not the process's. */
  container: boolean;
  warn: boolean;
}

/** CPU and memory of gonzbd as the header shows them, from the metrics digest. */
export function resources(s: MetricsSummary): Resources {
  const p = s.process;
  const limit = cpuLimit(s);
  // The container figure already holds the workers that are running; the sum
  // of the process and the reaped workers is the fallback without cgroup v2.
  const total = p.cgroup
    ? p.cgroup_cpu_percent
    : p.cpu_percent + p.worker_cpu_percent;
  const memory = p.cgroup ? p.cgroup_memory_bytes : p.resident_bytes;
  const memoryLimit = p.cgroup ? p.cgroup_memory_max_bytes : 0;
  return {
    cpuShare: limit > 0 ? Math.max(0, total) / (limit * 100) : 0,
    memory,
    memoryLimit,
    container: p.cgroup,
    warn: memoryLimit > 0 && memory > memoryLimit * MEMORY_WARN_SHARE,
  };
}

function cpuTitle(s: MetricsSummary, r: Resources): string {
  const p = s.process;
  const lines = [
    t("shell.resources.cpu.title", { value: formatPercent(r.cpuShare) }),
    t("shell.resources.cpu.process", { cores: cores(p.cpu_percent) }),
    t("shell.resources.cpu.workers", { cores: cores(p.worker_cpu_percent) }),
    t("shell.resources.cpu.available", { cores: cores(cpuLimit(s) * 100) }),
  ];
  if (p.cgroup && p.cgroup_throttled_sec > 0)
    lines.push(
      t("shell.resources.cpu.throttled", {
        seconds: Math.round(p.cgroup_throttled_sec),
      }),
    );
  return lines.join("\n");
}

function memoryTitle(s: MetricsSummary, r: Resources): string {
  const p = s.process;
  const lines = [
    r.memoryLimit > 0
      ? t("shell.resources.memory.ofLimit", {
          used: formatBytes(r.memory),
          limit: formatBytes(r.memoryLimit),
        })
      : t("shell.resources.memory.title", { used: formatBytes(r.memory) }),
  ];
  if (r.container)
    lines.push(
      t("shell.resources.memory.container", {
        value: formatBytes(p.cgroup_memory_bytes),
      }),
    );
  lines.push(
    t("shell.resources.memory.process", {
      value: formatBytes(p.resident_bytes),
    }),
    t("shell.resources.memory.heap", { value: formatBytes(p.go_bytes) }),
  );
  return lines.join("\n");
}

/** CPU and memory of gonzbd next to the download speed; each links to Diagnostics. */
export function ResourceReadout() {
  const { summary } = useMetrics();
  if (!summary) return null;
  const r = resources(summary);
  return (
    <div
      className="gz-res"
      role="group"
      aria-label={t("shell.resources.label")}
    >
      <a
        className="gz-mono gz-res__item"
        href={hrefFor("diagnostics")}
        title={cpuTitle(summary, r)}
      >
        <Icon name="cpu" size={14} />
        {t("shell.resources.cpu", { value: formatPercent(r.cpuShare) })}
      </a>
      <a
        className={
          "gz-mono gz-res__item" + (r.warn ? " gz-res__item--warn" : "")
        }
        href={hrefFor("diagnostics")}
        title={memoryTitle(summary, r)}
        data-warn={r.warn || undefined}
      >
        <Icon name="memory-stick" size={14} />
        {t("shell.resources.memory", { value: formatBytes(r.memory) })}
      </a>
    </div>
  );
}
