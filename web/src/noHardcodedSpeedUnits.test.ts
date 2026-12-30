// GONZBD-354: every speed the interface shows or takes goes through the one
// formatter (format.ts, with the unit table of settings/units.ts), so it follows
// the bytes/bits setting. This parses every .ts and .tsx file, catalogues
// included, and fails on a string, template or JSX text that writes out a speed
// unit ("MB/s", "MiB/s", "Mbit/s", "Kb/s", "mbps") instead of asking for one.
// It cannot see a unit assembled from pieces; that is what code review is for.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { parseAst } from "rolldown/parseAst";
import { describe, expect, it } from "vitest";

const srcDir = import.meta.dirname;

/** The formatter and its unit table, and the design-system documentation pages. */
const ALLOWED_FILES = new Set([
  "format.ts",
  "settings/units.ts",
  "ds/docs.tsx",
  "states/StatesPage.tsx",
]);

/**
 * Catalogue keys that name a unit on purpose. The speed unit setting offers the
 * two units by name, and the MQTT command has a fixed unit in its payload
 * (docs/mqtt-widgets.md), which is not a displayed speed.
 */
const ALLOWED_KEYS = new Set([
  "settings.general.speedUnits.hint",
  "settings.general.speedUnits.bytes",
  "settings.general.speedUnits.bits",
  "settings.mqtt.action.limit",
]);

/** A speed unit written out: B/s, KiB/s, MB/s, Kbit/s, Mb/s, or a "mbps". */
const SPEED_UNIT =
  /(?<![A-Za-z])(?:[KMGT]i?B|[KMGT]?bit|[KkMmGgTt]b|B|b)\/s(?![A-Za-z])|(?<![A-Za-z])[KkMmGgTt]?bps(?![A-Za-z])/;

interface Node {
  type: string;
  start: number;
  end: number;
  [k: string]: unknown;
}

function visit(
  n: unknown,
  fn: (node: Node, parent: Node | null) => void,
  parent: Node | null = null,
): void {
  if (Array.isArray(n)) {
    for (const c of n) visit(c, fn, parent);
    return;
  }
  if (!n || typeof n !== "object") return;
  const node = n as Node;
  if (typeof node.type === "string") {
    fn(node, parent);
    parent = node;
  }
  for (const k of Object.keys(node)) {
    if (k === "type" || k === "start" || k === "end") continue;
    visit(node[k], fn, parent);
  }
}

/** The places in one source file that write a speed unit, as "line: text". */
export function speedUnitLiterals(src: string, file: string): string[] {
  const ast = parseAst(src, { lang: file.endsWith("x") ? "tsx" : "ts" });
  const out: string[] = [];
  const add = (n: Node, text: string) =>
    out.push(
      `${src.slice(0, n.start).split("\n").length}: ${JSON.stringify(text.trim().slice(0, 80))}`,
    );
  visit(ast, (n, parent) => {
    let text: string | null = null;
    if (n.type === "Literal" && typeof n.value === "string") text = n.value;
    else if (n.type === "TemplateElement")
      text = (n.value as { raw: string }).raw;
    else if (n.type === "JSXText") text = src.slice(n.start, n.end);
    if (text === null || !SPEED_UNIT.test(text)) return;
    if (parent?.type === "Property") {
      const key = (parent as { key?: { value?: string; name?: string } }).key;
      if (ALLOWED_KEYS.has(key?.value ?? key?.name ?? "")) return;
    }
    add(n, text);
  });
  return out;
}

function sources(dir: string, out: string[] = []): string[] {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) {
      if (f !== "node_modules") sources(p, out);
    } else if (/\.tsx?$/.test(f) && !/\.(test|e2e)\.tsx?$/.test(f)) {
      out.push(p);
    }
  }
  return out;
}

describe("speed units are never typed into the interface", () => {
  // Fails if a component or a catalogue string writes a unit instead of using
  // the formatter, or if the files that may (the formatter, the docs pages) are
  // no longer exempt.
  it("finds no hard-coded speed unit in the sources or the catalogues", () => {
    const found: string[] = [];
    for (const file of sources(srcDir)) {
      const rel = relative(srcDir, file).split(sep).join("/");
      if (ALLOWED_FILES.has(rel)) continue;
      for (const hit of speedUnitLiterals(readFileSync(file, "utf8"), file))
        found.push(`${rel}:${hit}`);
    }
    expect(
      found,
      `a speed unit typed out; use formatSpeed, speedExample or a {unit} parameter:\n${found.join("\n")}`,
    ).toEqual([]);
  });

  it("catches a planted literal in a component, a template, JSX text and a catalogue", () => {
    expect(
      speedUnitLiterals(`const a = "Limit 50 MB/s";`, "a.ts"),
    ).toHaveLength(1);
    expect(speedUnitLiterals("const a = `${n} Mbit/s`;", "a.ts")).toHaveLength(
      1,
    );
    expect(
      speedUnitLiterals(`const a = <b>12 MiB/s</b>;`, "a.tsx"),
    ).toHaveLength(1);
    expect(
      speedUnitLiterals(
        `export const x = { "dashboard.speed.hint": "up to 100 Mb/s" };`,
        "i18n/en/x.ts",
      ),
    ).toHaveLength(1);
    expect(speedUnitLiterals(`const a = "300mbps";`, "a.ts")).toHaveLength(1);
  });

  it("does not trip on rates that are no speed, or on the named exceptions", () => {
    expect(
      speedUnitLiterals(`const a = "{perSec} articles/s";`, "a.ts"),
    ).toEqual([]);
    expect(speedUnitLiterals(`const a = "Req/s";`, "a.ts")).toEqual([]);
    expect(
      speedUnitLiterals(
        `export const x = { "settings.general.speedUnits.bytes": "Bytes (MiB/s)" };`,
        "i18n/en/x.ts",
      ),
    ).toEqual([]);
    // Words in a comment are not strings.
    expect(
      speedUnitLiterals(`// shows 40 MiB/s\nconst a = 1;`, "a.ts"),
    ).toEqual([]);
  });
});
