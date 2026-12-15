import { t } from "../i18n/index.ts";
import { api } from "../api/client.ts";
import { formatFixed, getSpeedMode } from "../format.ts";
import { parseSpeed, type SpeedMode } from "../settings/units.ts";

// The Queue order card, the measured line speed and "Import NZB folder"
// (GONZBD-157): one function per call.

/** GET/PUT /api/v1/queue/order: where new jobs go. */
export interface QueueOrder {
  placement: "priority" | "bottom" | "top" | "size";
  small_first: boolean;
  small_seconds: number;
  /** position: the queue as it is; users: the jobs of different users start in turns (GONZBD-253). */
  owner_order: "position" | "users";
}

/** GET /api/v1/line-speed: the measured line speed. */
export interface LineSpeed {
  bytes_per_sec: number;
  measured: boolean;
  samples: number;
  measured_at?: string;
  /** The size up to which small jobs start first; 0 while off or unmeasured. */
  small_bytes: number;
}

/** POST /api/v1/queue/import-folder. */
export interface ImportFolderResult {
  path: string;
  added: number;
  failed: number;
  moved: boolean;
  failures: { file: string; reason: string }[];
}

export const PLACEMENTS: { value: QueueOrder["placement"]; label: string }[] = [
  {
    value: "priority",
    get label() {
      return t("queue.order.placement.priority");
    },
  },
  {
    value: "bottom",
    get label() {
      return t("queue.order.placement.bottom");
    },
  },
  {
    value: "top",
    get label() {
      return t("queue.order.placement.top");
    },
  },
  {
    value: "size",
    get label() {
      return t("queue.order.placement.size");
    },
  },
];

export const OWNER_ORDERS: {
  value: QueueOrder["owner_order"];
  label: string;
}[] = [
  {
    value: "position",
    get label() {
      return t("queue.queue.order.byQueue");
    },
  },
  {
    value: "users",
    get label() {
      return t("queue.queue.order.byUser");
    },
  },
];

export const fetchQueueOrder = () => api<QueueOrder>("/api/v1/queue/order");

export const putQueueOrder = (update: Partial<QueueOrder>) =>
  api<QueueOrder>("/api/v1/queue/order", { method: "PUT", body: update });

export const fetchLineSpeed = () => api<LineSpeed>("/api/v1/line-speed");

export const importFolder = (path: string) =>
  api<ImportFolderResult>("/api/v1/queue/import-folder", {
    method: "POST",
    body: { path },
  });

/** "1 min", "30 s", "2 min": the threshold of "start small jobs first". */
export function smallText(seconds: number): string {
  if (seconds < 60) return t("queue.order.seconds", { n: seconds });
  const m = seconds / 60;
  return t("queue.order.minutes", {
    n: Number.isInteger(m) ? m : formatFixed(m, 1),
  });
}

/** A limit typed as a number of the chosen unit ("75"), with a unit ("300 Mbit/s", "40 MB/s", "40MiB") or as a share of the line speed ("60%"). */
export function parseLimit(
  text: string,
  mode: SpeedMode = getSpeedMode(),
): { bytes: number } | { percent: number } | null {
  const pc = /^\s*(\d{1,3})\s*%\s*$/.exec(text);
  if (pc) {
    const n = Number(pc[1]);
    return n >= 1 && n <= 100 ? { percent: n } : null;
  }
  const bytes = parseSpeed(text, mode);
  return bytes === null ? null : { bytes };
}
