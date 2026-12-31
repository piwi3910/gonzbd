import { describe, expect, it } from "vitest";
import { comparisonRows, madeLabel, type RestorePreview } from "./backup.ts";
import {
  categoryStatus,
  unsupportedRows,
  unsupportedSummary,
  type Preview,
} from "./import.ts";
import { formatCap, parseCap, reorder } from "./model.ts";
import { PANES, paneFor } from "./panes.ts";
import { parsePercent, percent } from "./PostProcessSection.tsx";

describe("speed caps", () => {
  // A cap typed as "50 MB/s" that came out as another number would throttle a category wrongly.
  it("reads what people type and prints it back the same way", () => {
    expect(parseCap("50 MB/s")).toBe(50 * 1024 * 1024);
    expect(parseCap("50")).toBe(50 * 1024 * 1024);
    expect(parseCap("512 kb")).toBe(512 * 1024);
    expect(parseCap("2 GiB/s")).toBe(2 * 1024 ** 3);
    expect(parseCap("1.5 MB/s")).toBe(1.5 * 1024 * 1024);
    expect(parseCap("")).toBe(0);
    expect(parseCap("No limit")).toBe(0);
    expect(parseCap("fast")).toBeNull();
    expect(parseCap("-5")).toBeNull();
    expect(formatCap(50 * 1024 * 1024)).toBe("50 MiB/s");
    expect(formatCap(0)).toBe("No limit");
    expect(formatCap(512 * 1024)).toBe("512 KiB/s");
  });
});

describe("reorder", () => {
  // A drag that lost or duplicated a name would send a wrong precedence list.
  it("moves one name and leaves bad moves alone", () => {
    const l = ["a", "b", "c"];
    expect(reorder(l, 0, 2)).toEqual(["b", "c", "a"]);
    expect(reorder(l, 2, 1)).toEqual(["a", "c", "b"]);
    expect(reorder(l, 0, 3)).toBe(l);
    expect(reorder(l, 1, 1)).toBe(l);
  });
});

describe("percent", () => {
  it("round-trips shares", () => {
    expect(percent(0.02)).toBe("2%");
    expect(percent(0.9)).toBe("90%");
    expect(parsePercent("2%")).toBeCloseTo(0.02);
    expect(parsePercent(" 90 ")).toBeCloseTo(0.9);
    expect(parsePercent("abc")).toBeNull();
  });
});

describe("panes", () => {
  // Old deep links must keep landing on the pane that replaced them.
  it("maps the old routes and unknown names", () => {
    expect(paneFor("settings-storage", "")).toBe("storage");
    expect(paneFor("settings-backup", "")).toBe("backup");
    expect(paneFor("settings-users", "")).toBe("users");
    expect(paneFor("settings-webhooks", "")).toBe("notify");
    expect(paneFor("settings", "watch")).toBe("storage");
    expect(paneFor("settings", "integrations")).toBe("arr");
    expect(paneFor("settings", "nonsense")).toBe("general");
    expect(new Set(PANES.map((p) => p.id)).size).toBe(PANES.length);
  });
});

describe("backups", () => {
  const now = new Date(2026, 11, 12, 15, 0);
  it("labels when a backup was made", () => {
    expect(madeLabel(new Date(2026, 11, 12, 12, 0).toISOString(), now)).toBe(
      "Today 12:00",
    );
    expect(madeLabel(new Date(2026, 11, 11, 12, 0).toISOString(), now)).toBe(
      "Yesterday 12:00",
    );
    expect(madeLabel(new Date(2026, 11, 10, 9, 14).toISOString(), now)).toBe(
      "10 Dec 09:14",
    );
    expect(madeLabel("garbage", now)).toBe("—");
  });

  // The dialog must tell what a restore would remove, or the person cannot decide.
  it("words the comparison of a restore", () => {
    const p = {
      comparison: {
        servers: {
          backup: 3,
          now: 4,
          only_now: ["Delta"],
          only_backup: [],
        },
        categories: { backup: 6, now: 6, changed: 2 },
        api_keys: { backup: 2, now: 5, changed: 3 },
        history: { backup: 1102, now: 1284 },
      },
    } as unknown as RestorePreview;
    const rows = Object.fromEntries(
      comparisonRows(p).map((r) => [r.label, r.value]),
    );
    expect(rows.Servers).toBe("3 in backup · 4 now · Delta would be removed");
    expect(rows.Categories).toBe("6 in backup · 6 now, 2 changed");
    expect(rows["API keys"]).toBe("2 in backup · 5 now: 3 would change");
  });
});

describe("import plan", () => {
  const base = {
    items: [],
    unsupported_groups: [],
  } as unknown as Preview;
  it("falls back to the older fields and always lists queue and history", () => {
    expect(categoryStatus({ exists: true } as never)).toBe("changes");
    expect(categoryStatus({ exists: false } as never)).toBe("new");
    const rows = unsupportedRows(base);
    expect(rows.map((r) => r.label)).toEqual(["Queue and history"]);
    const grouped = unsupportedRows({
      ...base,
      unsupported_groups: [
        { label: "Post-processing scripts", count: 3, reason: "Never run" },
        { label: "RSS feeds", count: 2, reason: "Out of scope" },
        { label: "Sorting rules", count: 0, reason: "Renamed by Sonarr" },
        { label: "Skin", count: 1, reason: "n/a" },
      ],
    });
    expect(unsupportedSummary(grouped)).toBe(
      "Post-processing, RSS, Sorting, 1 more",
    );
  });
});
