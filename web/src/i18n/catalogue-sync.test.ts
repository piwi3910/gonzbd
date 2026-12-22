// GONZBD-217: the TypeScript catalogues and the JSON files in json/ are two
// forms of the same texts, and every language follows English's key set. This
// is the CI check ("npm run i18n -- check") and the tests of the rules the
// sync script follows.
import { describe, expect, it } from "vitest";
import {
  check,
  languageCodes,
  reconcile,
  renderFile,
  toJson,
  untranslatedJson,
} from "./sync.ts";

describe("TS and JSON catalogues agree", () => {
  it("has a JSON file per language and no difference to the TypeScript", async () => {
    expect(languageCodes().length).toBe(12);
    const problems = await check();
    expect(
      problems,
      'run "cd web && npm run i18n -- export" (you edited the TypeScript) or "import" (you edited the JSON), then commit both',
    ).toEqual([]);
  });
});

describe("reconcile: English decides the keys", () => {
  const en = { "a.one": "One", "a.two": "Two {n}", "a.three": "Three" };

  it("adds a new English key with the English text and lists it untranslated", () => {
    const r = reconcile(en, { "a.one": "Eins", "a.two": "Zwei {n}" });
    expect(r.cat).toEqual({
      "a.one": "Eins",
      "a.two": "Zwei {n}",
      "a.three": "Three",
    });
    expect(r.added).toEqual(["a.three"]);
    expect(r.untranslated).toEqual(["a.three"]);
  });

  it("removes a key English no longer has, and drops it from the list", () => {
    const r = reconcile(
      { "a.one": "One" },
      { "a.one": "Eins", "a.old": "Alt" },
      ["a.old"],
    );
    expect(r.cat).toEqual({ "a.one": "Eins" });
    expect(r.removed).toEqual(["a.old"]);
    expect(r.untranslated).toEqual([]);
  });

  it("takes a key off the list once its text differs from English", () => {
    const r = reconcile(en, { ...en, "a.three": "Drei" }, ["a.three"]);
    expect(r.untranslated).toEqual([]);
    // Still the English text: stays listed.
    expect(reconcile(en, en, ["a.three"]).untranslated).toEqual(["a.three"]);
  });
});

describe("renderFile keeps the file's layout", () => {
  const file = `import type { x } from "../en/x.ts";

// Comment kept.
export const deX = {
  "a.one": "Eins",

  // a group
  "a.two":
    "Zwei {n}",
  "a.old": 'Alt "q"',
} satisfies Record<keyof typeof x, string>;
`;

  it("replaces a text, deletes a removed key, inserts a new one in English's order", () => {
    const out = renderFile(file, ["a.one", "a.new", "a.two"], {
      "a.one": "Eins!",
      "a.new": "Neu",
      "a.two": "Zwei {n}",
    });
    expect(out).toContain("// Comment kept.");
    expect(out).toContain("// a group");
    expect(out).toContain('"a.one": "Eins!",\n  "a.new": "Neu",');
    expect(out).not.toContain("a.old");
    expect(out).toContain("} satisfies Record<keyof typeof x, string>;");
  });

  it("recognises single-quoted values prettier wrote, without duplicating them", () => {
    const out = renderFile(file, ["a.one", "a.two", "a.old"], {
      "a.one": "Eins",
      "a.two": "Zwei {n}",
      "a.old": 'Alt "q"',
    });
    expect(out.match(/"a\.old"/g)).toHaveLength(1);
    expect(out).toBe(file);
  });
});

describe("JSON form", () => {
  it("is flat, sorted by key and ends with a newline", () => {
    expect(toJson({ b: "2", a: "1" })).toBe('{\n  "a": "1",\n  "b": "2"\n}\n');
    expect(untranslatedJson({ de: ["z", "a"], fr: [] })).toBe(
      '{\n  "de": [\n    "a",\n    "z"\n  ]\n}\n',
    );
  });
});
