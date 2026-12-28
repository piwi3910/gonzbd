// Checks a built extension folder (dist/chrome or dist/firefox) before it is packed: what a store's
// review rejects and what breaks an install. It replaces `web-ext lint`, whose linter pulled a
// vulnerable domutils 3 that cannot be updated without breaking it.
//
// The checks: the manifest is Manifest V3 JSON with a name, a description and a dotted version;
// every __MSG_ key exists in every locale, and every locale has the same keys; every file the
// manifest or a page names exists in the folder; each icon is a PNG of the size its key says;
// only known permissions are asked for; pages load no inline or remote scripts; scripts use no
// eval, new Function or document.write; for Firefox, a gecko id, a minimum version and the data
// collection declaration are set.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, normalize, relative, sep } from "node:path";

/** Browser is the build a folder holds: Chrome and Edge share one, Firefox has its own. */
export type Browser = "chrome" | "firefox";

// The parts of a manifest the checks read; everything is optional because a broken build is
// what the checks look for.
interface Manifest {
  manifest_version?: unknown;
  name?: unknown;
  description?: unknown;
  version?: unknown;
  default_locale?: string;
  icons?: Record<string, string>;
  options_ui?: { page?: unknown };
  action?: { default_popup?: unknown };
  background?: { scripts?: unknown; service_worker?: unknown };
  content_scripts?: { js?: unknown[]; css?: unknown[] }[];
  permissions?: string[];
  optional_permissions?: string[];
  host_permissions?: string[];
  optional_host_permissions?: string[];
  browser_specific_settings?: {
    gecko?: {
      id?: unknown;
      strict_min_version?: unknown;
      data_collection_permissions?: { required?: unknown };
    };
  };
}

const knownPermissions = new Set([
  "contextMenus",
  "storage",
  "notifications",
  "downloads",
  "scripting",
]);

// The largest file a store takes without a separate review of its size.
const maxFileBytes = 4 << 20;

const unsafeScript: [RegExp, string][] = [
  [/\beval\s*\(/, "eval"],
  [/\bnew\s+Function\s*\(/, "new Function"],
  [/\bdocument\.write(ln)?\s*\(/, "document.write"],
  [/\bsetTimeout\s*\(\s*["'`]/, "setTimeout with a string"],
  [/\bsetInterval\s*\(\s*["'`]/, "setInterval with a string"],
];

function files(dir: string): string[] {
  const out: string[] = [];
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) out.push(...files(p));
    else out.push(p);
  }
  return out;
}

function pngSize(b: Buffer): [number, number] | null {
  const sig = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
  if (b.length < 24 || sig.some((v, i) => b[i] !== v)) return null;
  return [b.readUInt32BE(16), b.readUInt32BE(20)];
}

/** checkDist returns every problem of the built extension in dir; an empty list means it passes. */
export function checkDist(dir: string, browser: Browser): string[] {
  const errs: string[] = [];
  const has = (rel: string) => {
    const p = normalize(join(dir, rel));
    return (
      p.startsWith(normalize(dir) + sep) &&
      existsSync(p) &&
      statSync(p).isFile()
    );
  };
  const need = (rel: unknown, what: string) => {
    if (typeof rel !== "string" || rel === "")
      errs.push(`${what}: no file named`);
    else if (!has(rel)) errs.push(`${what}: ${rel} is not in the build`);
  };

  let m: Manifest;
  try {
    m = JSON.parse(readFileSync(join(dir, "manifest.json"), "utf8"));
  } catch (e) {
    return [`manifest.json: ${(e as Error).message}`];
  }
  if (m.manifest_version !== 3) errs.push("manifest_version is not 3");
  for (const k of ["name", "description", "version"] as const) {
    if (typeof m[k] !== "string" || m[k] === "") errs.push(`${k} is missing`);
  }
  if (typeof m.version === "string" && !/^\d+(\.\d+){0,3}$/.test(m.version)) {
    errs.push(`version ${m.version} is not one to four dotted numbers`);
  }

  // Locales: the default exists, every __MSG_ key is in each of them, and they agree on the keys.
  const raw = JSON.stringify(m);
  const used = [...raw.matchAll(/__MSG_(\w+)__/g)].map((x) => x[1]);
  if (used.length > 0 && m.default_locale === undefined)
    errs.push("__MSG_ keys are used without a default_locale");
  const locDir = join(dir, "_locales");
  const locales = existsSync(locDir) ? readdirSync(locDir) : [];
  if (m.default_locale !== undefined && !locales.includes(m.default_locale)) {
    errs.push(`default_locale ${m.default_locale} has no _locales folder`);
  }
  let keys: Set<string> | null = null;
  for (const loc of locales) {
    let msgs: Record<string, { message?: unknown }>;
    try {
      msgs = JSON.parse(
        readFileSync(join(locDir, loc, "messages.json"), "utf8"),
      );
    } catch (e) {
      errs.push(`_locales/${loc}/messages.json: ${(e as Error).message}`);
      continue;
    }
    for (const k of used) {
      if (typeof msgs[k]?.message !== "string")
        errs.push(`_locales/${loc}: no message ${k}`);
    }
    const ks = new Set(Object.keys(msgs));
    if (keys === null) keys = ks;
    else if (ks.size !== keys.size || [...ks].some((k) => !keys!.has(k))) {
      errs.push(`_locales/${loc}: its keys differ from those of ${locales[0]}`);
    }
  }

  // Icons exist and are PNGs of the size their key names.
  for (const [size, rel] of Object.entries(m.icons ?? {})) {
    if (!has(rel)) {
      errs.push(`icon ${size}: ${rel} is not in the build`);
      continue;
    }
    const wh = pngSize(readFileSync(join(dir, rel)));
    if (wh === null) errs.push(`icon ${size}: ${rel} is not a PNG`);
    else if (wh[0] !== Number(size) || wh[1] !== Number(size)) {
      errs.push(`icon ${size}: ${rel} is ${wh[0]}x${wh[1]}`);
    }
  }

  // Every file the manifest names.
  if (m.options_ui) need(m.options_ui.page, "options_ui.page");
  if (m.action?.default_popup)
    need(m.action.default_popup, "action.default_popup");
  if (browser === "firefox") {
    const scripts = m.background?.scripts;
    if (!Array.isArray(scripts) || scripts.length === 0)
      errs.push("background.scripts is missing");
    else scripts.forEach((s: unknown) => need(s, "background.scripts"));
  } else {
    need(m.background?.service_worker, "background.service_worker");
  }
  for (const cs of m.content_scripts ?? []) {
    for (const s of [...(cs.js ?? []), ...(cs.css ?? [])])
      need(s, "content_scripts");
  }

  for (const k of ["permissions", "optional_permissions"] as const) {
    for (const p of m[k] ?? []) {
      if (!knownPermissions.has(p))
        errs.push(`${k}: ${p} is not a permission the extension uses`);
    }
  }
  for (const p of [
    ...(m.host_permissions ?? []),
    ...(m.optional_host_permissions ?? []),
  ]) {
    if (p === "<all_urls>") errs.push("<all_urls> is asked for");
  }

  if (browser === "firefox") {
    const g = m.browser_specific_settings?.gecko;
    if (!g) errs.push("browser_specific_settings.gecko is missing");
    else {
      if (
        typeof g.id !== "string" ||
        !/^([\w.-]+@[\w.-]+|\{[0-9a-f-]{36}\})$/i.test(g.id)
      ) {
        errs.push(
          `gecko.id ${String(g.id)} is not an email-like or a {uuid} id`,
        );
      }
      if (typeof g.strict_min_version !== "string")
        errs.push("gecko.strict_min_version is missing");
      if (!Array.isArray(g.data_collection_permissions?.required)) {
        errs.push("gecko.data_collection_permissions.required is missing");
      }
    }
  } else if (m.browser_specific_settings) {
    errs.push("browser_specific_settings is set in the Chrome build");
  }

  // Pages and scripts.
  for (const p of files(dir)) {
    const rel = relative(dir, p).split(sep).join("/");
    if (rel.split("/").some((part) => part.startsWith(".")))
      errs.push(`${rel}: hidden file in the build`);
    if (statSync(p).size > maxFileBytes) errs.push(`${rel}: larger than 4 MiB`);
    if (rel.endsWith(".html")) {
      const html = readFileSync(p, "utf8");
      for (const tag of html.matchAll(
        /<script\b([^>]*)>([\s\S]*?)<\/script>/gi,
      )) {
        const src = /\bsrc\s*=\s*["']([^"']+)["']/i.exec(tag[1])?.[1];
        if (!src) errs.push(`${rel}: inline script`);
        else if (/^(https?:)?\/\//i.test(src))
          errs.push(`${rel}: remote script ${src}`);
        else need(src.replace(/^\.?\//, ""), `${rel} script`);
      }
      for (const link of html.matchAll(
        /<link\b[^>]*\bhref\s*=\s*["']([^"']+)["']/gi,
      )) {
        if (/^(https?:)?\/\//i.test(link[1]))
          errs.push(`${rel}: remote stylesheet ${link[1]}`);
        else need(link[1].replace(/^\.?\//, ""), `${rel} link`);
      }
      if (/\son[a-z]+\s*=/i.test(html))
        errs.push(`${rel}: inline event handler`);
    }
    if (rel.endsWith(".js")) {
      const js = readFileSync(p, "utf8");
      for (const [re, what] of unsafeScript) {
        if (re.test(js)) errs.push(`${rel}: uses ${what}`);
      }
    }
  }
  return errs;
}

if (import.meta.main) {
  let failed = false;
  for (const browser of ["chrome", "firefox"] as const) {
    const dir = join(import.meta.dirname, "..", "dist", browser);
    const errs = checkDist(dir, browser);
    for (const e of errs) console.error(`dist/${browser}: ${e}`);
    if (errs.length === 0) console.log(`dist/${browser}: ok`);
    failed ||= errs.length > 0;
  }
  process.exit(failed ? 1 : 0);
}
