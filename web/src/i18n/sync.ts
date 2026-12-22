// Keeps the TypeScript catalogues (src/i18n/<code>/*.ts) and their JSON form
// (src/i18n/json/<code>.json, one flat, sorted key -> text file per language)
// the same, and keeps every language's key set equal to English's. The CLI is
// web/scripts/i18n.ts; catalogue-sync.test.ts runs check() in CI. See
// docs/translations.md, "Translating by pull request".
//
// Untranslated convention: a key English gained is added to every language
// with the English text, so the interface falls back to English, and is
// listed in untranslated.json under the language's code. The list loses a key
// as soon as the language's text differs from English; a text that is rightly
// the same as English is taken off the list by hand.

import {
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";

export type Flat = Record<string, string>;
export type Untranslated = Record<string, string[]>;

const here = import.meta.dirname;
export const jsonDir = join(here, "json");
export const untranslatedFile = join(here, "untranslated.json");

/** The language directories next to en/ (the code is the directory name). */
export const languageCodes = (): string[] =>
  readdirSync(here)
    .filter((d) => d !== "en" && d !== "json")
    .filter((d) => statSync(join(here, d)).isDirectory())
    .sort();

/** "pt-BR" -> "ptBR": the prefix of the exports in a language's files. */
export const prefixOf = (code: string): string =>
  code.replace(/-([A-Za-z]+)/g, (_, r: string) => r.toUpperCase());

const byCodepoint = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);

/** The text a JSON file holds: flat, sorted by code point, two-space indent, final newline. */
export function toJson(cat: Flat): string {
  const out: Flat = {};
  for (const k of Object.keys(cat).sort(byCodepoint)) out[k] = cat[k]!;
  return JSON.stringify(out, null, 2) + "\n";
}

/** The English catalogue files: file name (without .ts) -> export name and keys, in file order. */
export async function englishFiles(): Promise<
  { file: string; exportName: string; keys: string[] }[]
> {
  const dir = join(here, "en");
  const files = readdirSync(dir)
    .filter((f) => f.endsWith(".ts") && f !== "index.ts")
    .sort();
  const out = [];
  for (const f of files) {
    const src = readFileSync(join(dir, f), "utf8");
    const exportName = /export const (\w+) = \{/.exec(src)![1]!;
    const mod = (await import(`./en/${f.slice(0, -3)}.ts`)) as Record<
      string,
      Flat
    >;
    out.push({ file: f, exportName, keys: Object.keys(mod[exportName]!) });
  }
  return out;
}

export async function loadTs(code: string): Promise<Flat> {
  const mod = (await import(`./${code}/index.ts`)) as { default: Flat };
  return { ...mod.default };
}

export const loadEnglish = async (): Promise<Flat> =>
  ((await import("./en/index.ts")) as { en: Flat }).en;

export function readJson(code: string): Flat | undefined {
  const f = join(jsonDir, `${code}.json`);
  return existsSync(f)
    ? (JSON.parse(readFileSync(f, "utf8")) as Flat)
    : undefined;
}

export function readUntranslated(): Untranslated {
  return existsSync(untranslatedFile)
    ? (JSON.parse(readFileSync(untranslatedFile, "utf8")) as Untranslated)
    : {};
}

export function untranslatedJson(u: Untranslated): string {
  const out: Untranslated = {};
  for (const c of Object.keys(u).sort(byCodepoint)) {
    if (u[c]!.length > 0) out[c] = [...u[c]!].sort(byCodepoint);
  }
  return JSON.stringify(out, null, 2) + "\n";
}

export interface Reconciled {
  cat: Flat;
  /** Keys English has and the language lacked: now English text, listed untranslated. */
  added: string[];
  /** Keys the language had and English no longer has. */
  removed: string[];
  untranslated: string[];
}

/**
 * Brings one language's texts to English's key set. A key English gained is
 * added with the English text and listed as untranslated; a key English lost
 * is dropped; a listed key whose text now differs from English is taken off
 * the list.
 */
export function reconcile(
  en: Flat,
  source: Flat,
  listed: readonly string[] = [],
): Reconciled {
  const cat: Flat = {};
  const added: string[] = [];
  for (const k of Object.keys(en)) {
    if (k in source) cat[k] = source[k]!;
    else {
      cat[k] = en[k]!;
      added.push(k);
    }
  }
  const removed = Object.keys(source).filter((k) => !(k in en));
  const untranslated = [...new Set([...listed, ...added])].filter(
    (k) => k in en && cat[k] === en[k],
  );
  return { cat, added, removed, untranslated };
}

// A value is a double-quoted string, or single-quoted when prettier chose that
// for a text with double quotes in it.
const STR = `(?:"(?:[^"\\\\]|\\\\.)*"|'(?:[^'\\\\]|\\\\.)*')`;
const ENTRY = new RegExp(`^ {2}(${STR}):\\s*(${STR}),\\n`, "gm");

/** The text a string literal of a catalogue file stands for. */
function unquote(lit: string): string {
  return lit[0] === '"'
    ? (JSON.parse(lit) as string)
    : lit
        .slice(1, -1)
        .replace(/\\(.)/g, (_, c: string) => (c === "n" ? "\n" : c));
}

/**
 * The text of a language file with `cat`'s texts: a changed text replaced in
 * place, a removed key's entry deleted and a new key's entry inserted after
 * the entry of the key before it in English's order. Comments, blank lines
 * and the hand layout of the other entries stay; prettier does the rest.
 */
export function renderFile(
  existing: string,
  keys: string[],
  cat: Flat,
): string {
  const start = existing.indexOf("= {\n");
  const end = existing.lastIndexOf("\n} satisfies");
  if (start < 0 || end < 0) throw new Error("not a catalogue file");
  let body = existing.slice(start + 4, end + 1);
  const have = new Set<string>();
  body = body.replace(ENTRY, (whole, k: string, v: string) => {
    const key = unquote(k);
    if (!(key in cat)) return "";
    have.add(key);
    return unquote(v) === cat[key]
      ? whole
      : `  ${k}: ${JSON.stringify(cat[key])},\n`;
  });
  const entry = (k: string) =>
    `  ${JSON.stringify(k)}: ${JSON.stringify(cat[k])},\n`;
  keys.forEach((k, i) => {
    if (have.has(k)) return;
    // After the previous English key this file has, else at the top.
    let at = 0;
    for (let j = i - 1; j >= 0; j--) {
      if (!have.has(keys[j]!)) continue;
      const m = [...body.matchAll(ENTRY)].find(
        (x) => unquote(x[1]!) === keys[j],
      )!;
      at = m.index + m[0].length;
      break;
    }
    body = body.slice(0, at) + entry(k) + body.slice(at);
    have.add(k);
  });
  return (
    existing.slice(0, start + 4) + body.replace(/\n$/, "") + existing.slice(end)
  );
}

/** The language file for an English file name: queue.ts -> deQueue in de/queue.ts. */
export const langExport = (code: string, enExport: string): string =>
  prefixOf(code) + enExport[0]!.toUpperCase() + enExport.slice(1);

/** Writes `cat` into the TypeScript files of a language; returns the files whose text changed. */
export async function writeTs(code: string, cat: Flat): Promise<string[]> {
  const changed: string[] = [];
  for (const f of await englishFiles()) {
    const path = join(here, code, f.file);
    const existing = readFileSync(path, "utf8");
    const next = renderFile(existing, f.keys, cat);
    if (next !== existing) {
      writeFileSync(path, next);
      changed.push(path);
    }
  }
  return changed;
}

export type Direction = "export" | "import";

/**
 * export: the TypeScript catalogues are the truth, and the JSON files are
 * written from them. import: the JSON files are the truth, and the
 * TypeScript files are written from them. Either way the key sets follow
 * English and untranslated.json is brought up to date. Returns a report.
 */
export async function sync(dir: Direction): Promise<{
  report: string[];
  changed: string[];
}> {
  const en = await loadEnglish();
  const report: string[] = [];
  const changed: string[] = [];
  const list = readUntranslated();
  const next: Untranslated = {};
  mkdirSync(jsonDir, { recursive: true });
  const write = (path: string, text: string) => {
    if (!existsSync(path) || readFileSync(path, "utf8") !== text) {
      writeFileSync(path, text);
      changed.push(path);
    }
  };
  write(join(jsonDir, "en.json"), toJson(en));
  for (const code of languageCodes()) {
    const source = dir === "export" ? await loadTs(code) : readJson(code);
    if (!source) throw new Error(`json/${code}.json is missing: run export`);
    const r = reconcile(en, source, list[code] ?? []);
    if (r.added.length)
      report.push(`${code}: ${r.added.length} new keys, untranslated`);
    if (r.removed.length) report.push(`${code}: ${r.removed.length} removed`);
    next[code] = r.untranslated;
    write(join(jsonDir, `${code}.json`), toJson(r.cat));
    changed.push(...(await writeTs(code, r.cat)));
  }
  write(untranslatedFile, untranslatedJson(next));
  return { report, changed };
}

/** What differs between the TypeScript catalogues, the JSON files and English; empty when all agree. */
export async function check(): Promise<string[]> {
  const en = await loadEnglish();
  const problems: string[] = [];
  const compare = (name: string, ts: Flat, json: Flat | undefined) => {
    if (!json) {
      problems.push(`json/${name}.json is missing`);
      return;
    }
    for (const k of Object.keys(ts))
      if (!(k in json)) problems.push(`${name}: ${k} is in TS, not in JSON`);
      else if (json[k] !== ts[k]) problems.push(`${name}: ${k} differs`);
    for (const k of Object.keys(json))
      if (!(k in ts)) problems.push(`${name}: ${k} is in JSON, not in TS`);
    if (readFileSync(join(jsonDir, `${name}.json`), "utf8") !== toJson(json))
      problems.push(`json/${name}.json is not sorted and formatted`);
  };
  compare("en", en, readJson("en"));
  const list = readUntranslated();
  for (const code of languageCodes()) {
    compare(code, await loadTs(code), readJson(code));
    for (const k of list[code] ?? [])
      if (!(k in en)) problems.push(`${code}: untranslated ${k} is not a key`);
  }
  for (const code of Object.keys(list))
    if (!languageCodes().includes(code))
      problems.push(`untranslated.json names ${code}, which has no catalogue`);
  if (
    existsSync(untranslatedFile) &&
    readFileSync(untranslatedFile, "utf8") !== untranslatedJson(list)
  )
    problems.push("untranslated.json is not sorted and formatted");
  return problems;
}
