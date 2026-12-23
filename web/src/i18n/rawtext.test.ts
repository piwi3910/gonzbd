// Catches interface text that skipped the catalogues (GONZBD-192 follow-up).
// catalogue.test.ts sees keys; it cannot see a sentence typed straight into a
// component. This parses every .ts and .tsx file of the interface and fails on
//   - JSX text with letters in it,
//   - a string-literal value on an attribute that shows text to a person
//     (title, label, placeholder, aria-label, ...),
//   - a string-literal value on a property of an object that is shown the same
//     way (title, body, label, description, ...), for example a toast.
// Product and protocol names, units and paths may stay as they are: list the
// exact text in ALLOWED below. ds/docs.tsx and states/StatesPage.tsx are the
// design-system documentation pages and are not translated.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { parseAst } from "rolldown/parseAst";
import { describe, expect, it } from "vitest";

const srcDir = join(import.meta.dirname, "..");

const SKIP_FILES = new Set([
  "ds/docs.tsx",
  "states/StatesPage.tsx",
  // Fixtures of the settings tests.
  "settings/testFixtures.ts",
]);

/** Text that is the same in every language: names, protocols, symbols. */
const ALLOWED = new Set([
  "gonzbd",
  "SABnzbd",
  "Torznab",
  "NZB",
  "PAR2",
  "NNTP",
  "TLS",
  "SSL",
  "SOCKS5",
  "IPv4",
  "IPv6",
  "HTTP",
  "HTTPS",
  "API",
  "RSS",
  "URL",
  "KiB",
  "MiB",
  "GiB",
  "MiB/s",
  "Mbit/s",
  "Deutsch",
  "Nederlands",
  "English",
  "Par2",
  "STARTTLS",
  "TLS (SMTPS)",
  "gonzbd.log · tail",
  // The logo placeholder of the design system, shown only without an emblem.
  "Emblem",
  // Example values in a placeholder: the shape of what to type, not a sentence.
  "tv*, 5030",
  "500 MB",
  "8 GB",
  "- CD%1",
  "-----BEGIN OPENSSH PRIVATE KEY-----",
  "gonzbd <gonzbd@example.com>",
  '<?xml version="1.0"?><nzb …',
  "hunter2\nsecond-password",
  '{"text": "{{title}}", "job": "{{job.name}}"}',
]);

const TEXT_ATTRS = new Set([
  "title",
  "label",
  "placeholder",
  "aria-label",
  "aria-description",
  "alt",
  "description",
  "sub",
  "eyebrow",
  "caption",
  "tooltip",
  "hint",
  "heading",
  "text",
  "confirmLabel",
  "cancelLabel",
]);

const TEXT_PROPS = new Set([
  "title",
  "body",
  "label",
  "description",
  "placeholder",
  "message",
  "hint",
  "sub",
  "text",
  "tooltip",
  "detail",
]);

interface Node {
  type: string;
  start: number;
  end: number;
  [k: string]: unknown;
}

function walk(dir: string, out: string[] = []): string[] {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) {
      if (f === "i18n" || f === "node_modules") continue;
      walk(p, out);
    } else if (/\.(ts|tsx)$/.test(f) && !/\.(test|e2e)\.tsx?$/.test(f)) {
      out.push(p);
    }
  }
  return out;
}

function looksLikeText(s: string): boolean {
  // An HTML entity (&rarr;) is a symbol, not a word.
  const v = s.replace(/&[a-z]+;/g, "").trim();
  if (!/[A-Za-z]{2,}/.test(v)) return false;
  if (ALLOWED.has(v)) return false;
  // One lowercase word without spaces is an id, a class or a unit key.
  if (!/\s/.test(v) && /^[a-z][a-z0-9_.:/-]*$/.test(v)) return false;
  if (/^(https?:|\/|\.|#)/.test(v)) return false;
  return true;
}

function visit(
  n: unknown,
  fn: (n: Node, parent: Node | null) => void,
  parent: Node | null = null,
) {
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

/**
 * The text a value can show: a string literal, the fixed parts of a template
 * literal, and the same inside the branches of a ternary or of && / ||. A call
 * (t(...), a helper) is not followed: it is where the text should come from.
 */
function literalTexts(n: Node | null | undefined): string[] {
  if (!n) return [];
  switch (n.type) {
    case "Literal":
      return typeof n.value === "string" ? [n.value] : [];
    case "TemplateLiteral": {
      const quasis = n.quasis as { value: { cooked?: string } }[];
      const text = quasis.map((q) => q.value.cooked ?? "").join(" ");
      return [text];
    }
    case "ConditionalExpression":
      return [
        ...literalTexts(n.consequent as Node),
        ...literalTexts(n.alternate as Node),
      ];
    case "LogicalExpression":
      return [
        ...literalTexts(n.left as Node),
        ...literalTexts(n.right as Node),
      ];
    case "ParenthesizedExpression":
    case "TSAsExpression":
    case "TSNonNullExpression":
      return literalTexts(n.expression as Node);
  }
  return [];
}

function findings(file: string): string[] {
  const src = readFileSync(file, "utf8");
  const ast = parseAst(src, { lang: file.endsWith("x") ? "tsx" : "ts" });
  const line = (pos: number) => src.slice(0, pos).split("\n").length;
  const rel = relative(srcDir, file).split(sep).join("/");
  const out: string[] = [];
  const add = (n: Node, what: string, text: string) =>
    out.push(
      `${rel}:${line(n.start)} ${what}: ${JSON.stringify(text.trim().slice(0, 70))}`,
    );
  visit(ast, (n, parent) => {
    if (n.type === "JSXText") {
      const raw = src.slice(n.start, n.end);
      if (looksLikeText(raw)) add(n, "JSX text", raw);
    } else if (
      n.type === "JSXExpressionContainer" &&
      parent?.type !== "JSXAttribute"
    ) {
      for (const text of literalTexts(n.expression as Node))
        if (looksLikeText(text)) add(n, "JSX expression", text);
    } else if (n.type === "JSXAttribute") {
      const name = n.name as { name?: string; type: string };
      if (name.type !== "JSXIdentifier" || !TEXT_ATTRS.has(name.name!)) return;
      const value = n.value as Node | null;
      const expr =
        value?.type === "JSXExpressionContainer"
          ? (value.expression as Node)
          : value;
      for (const text of literalTexts(expr))
        if (looksLikeText(text)) add(n, `attribute ${name.name}`, text);
    } else if (n.type === "Property" && parent?.type === "ObjectExpression") {
      const key = n.key as { type: string; name?: string; value?: string };
      const k = key.type === "Identifier" ? key.name : key.value;
      if (!k || !TEXT_PROPS.has(k)) return;
      for (const text of literalTexts(n.value as Node))
        if (/\s/.test(text.trim()) && looksLikeText(text))
          add(n, `property ${k}`, text);
    }
  });
  return out;
}

describe("interface text goes through the catalogues", () => {
  it("has no sentence typed into JSX, a text attribute or a message object", () => {
    const found: string[] = [];
    for (const file of walk(srcDir)) {
      const rel = relative(srcDir, file).split(sep).join("/");
      if (SKIP_FILES.has(rel)) continue;
      found.push(...findings(file));
    }
    expect(
      found,
      `text that skipped t(); add a key to web/src/i18n/en and nl, or list a name that never changes in ALLOWED:\n${found.join("\n")}`,
    ).toEqual([]);
  });
});
