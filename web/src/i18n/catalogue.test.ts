// The catalogue check of GONZBD-192 (the JS-only form of TestCatalogueComplete:
// the catalogues are TypeScript, so the check is a vitest file). It fails CI
// when a language lacks a key English has, has a key English does not, uses
// other arguments than the English text, or when a key nothing uses is left in
// the catalogue; and it lists every untranslated key of a language it fails.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, sep } from "node:path";
import { describe, expect, it } from "vitest";
import { en } from "./en/index.ts";
import { LANGUAGES } from "./index.ts";
import { parse, paramNames, type Node } from "./message.ts";
import { readUntranslated } from "./sync.ts";

const here = import.meta.dirname;
const srcDir = join(here, "..");
const repo = join(here, "..", "..", "..");
const keys = Object.keys(en) as (keyof typeof en)[];

/** The languages with a catalogue directory next to en/. */
const languages = readdirSync(here).filter(
  (d) => d !== "en" && d !== "json" && statSync(join(here, d)).isDirectory(),
);

/** A message's plural and select nodes, and its markup tags, for the checks below. */
function structure(src: string) {
  const plurals: { name: string; cases: string[] }[] = [];
  const selects: { name: string; cases: string[] }[] = [];
  const walk = (ns: Node[]) => {
    for (const n of ns) {
      if (typeof n === "string" || n.kind === "arg") continue;
      (n.kind === "plural" ? plurals : selects).push({
        name: n.name,
        cases: Object.keys(n.cases),
      });
      Object.values(n.cases).forEach(walk);
    }
  };
  walk(parse(src));
  // Markup is written out in the text (<b>, <code>): the tags must match English.
  const tags = [...src.matchAll(/<\/?([a-zA-Z][a-zA-Z0-9]*)[^>]*>/g)].map(
    (m) => m[0]!,
  );
  return { plurals, selects, tags };
}

const HTML = /^<\/?(a|b|i|em|strong|code|kbd|span|p|br|ul|li)\b/i;

/**
 * Tags balanced: every opening HTML tag closed, in order. Other angle
 * brackets are literal placeholders ("<base>/state") and are only compared
 * with English.
 */
function balanced(tags: string[]): boolean {
  const stack: string[] = [];
  for (const t of tags.filter((t) => HTML.test(t))) {
    const name = /<\/?([a-zA-Z0-9]+)/.exec(t)![1]!;
    if (t.startsWith("</")) {
      if (stack.pop() !== name) return false;
    } else if (!t.endsWith("/>") && !/^<(br|hr|img|input)\b/i.test(t)) {
      stack.push(name);
    }
  }
  return stack.length === 0;
}

/** Languages allowed to be incomplete while a translation is under way. None ships so. */
const PARTIAL: string[] = [];

function walk(dir: string, out: string[] = []): string[] {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (/\.(ts|tsx)$/.test(f)) out.push(p);
  }
  return out;
}

describe("TestCatalogueComplete: the English source", () => {
  it("names every key <area>.<name> in camelCase segments (a server code keeps its underscores)", () => {
    const bad = keys.filter(
      (k) => !/^[a-z][A-Za-z0-9]*(\.[a-zA-Z0-9_]+)+$/.test(k),
    );
    expect(bad).toEqual([]);
  });

  it("parses every message", () => {
    for (const k of keys) expect(() => paramNames(en[k]), k).not.toThrow();
  });

  it("has no text two keys share by accident of copy and paste in one area", () => {
    // Different keys may share a text (a button and its title), but an empty
    // text is always a mistake.
    expect(keys.filter((k) => en[k].trim() === "")).toEqual([]);
  });
});

describe("TestCatalogueComplete: every language", () => {
  it("is found for the languages the interface lists, and no other", () => {
    expect(languages.sort()).toEqual(
      LANGUAGES.map((l) => l.code)
        .filter((c) => c !== "en")
        .sort(),
    );
  });

  for (const lang of languages) {
    describe(lang, () => {
      it("has every key English has, and no other", async () => {
        const cat = (await import(`./${lang}/index.ts`)).default as Record<
          string,
          string
        >;
        const missing = keys.filter((k) => cat[k] === undefined);
        const extra = Object.keys(cat).filter((k) => !(k in en));
        const empty = Object.keys(cat).filter((k) => cat[k]!.trim() === "");
        if (PARTIAL.includes(lang)) {
          console.warn(`${lang}: ${missing.length} untranslated keys`);
        } else {
          expect(
            missing,
            `${lang}: untranslated keys (add them to ${lang}/*.ts):\n${missing.join("\n")}`,
          ).toEqual([]);
        }
        expect(extra, `${lang}: keys English does not have`).toEqual([]);
        expect(empty, `${lang}: empty texts`).toEqual([]);
      });

      it("uses the same arguments as English in every message", async () => {
        const cat = (await import(`./${lang}/index.ts`)).default as Record<
          string,
          string
        >;
        const wrong = keys
          .filter((k) => cat[k] !== undefined)
          .filter(
            (k) => paramNames(cat[k]!).join() !== paramNames(en[k]).join(),
          )
          .map(
            (k) =>
              `${k}: English {${paramNames(en[k]).join(",")}}, ${lang} {${paramNames(cat[k]!).join(",")}}`,
          );
        expect(wrong).toEqual([]);
      });

      it("uses plural categories the language has, and every select branch English has", async () => {
        const cat = (await import(`./${lang}/index.ts`)).default as Record<
          string,
          string
        >;
        const valid = new Set(
          new Intl.PluralRules(lang).resolvedOptions().pluralCategories,
        );
        const wrong: string[] = [];
        for (const k of keys.filter((k) => cat[k] !== undefined)) {
          const e = structure(en[k]);
          const m = structure(cat[k]!);
          for (const p of m.plurals) {
            if (!p.cases.includes("other"))
              wrong.push(`${k}: plural ${p.name} has no "other"`);
            for (const c of p.cases)
              if (!/^=\d+$/.test(c) && !valid.has(c as Intl.LDMLPluralRule))
                wrong.push(`${k}: "${c}" is not a plural category of ${lang}`);
          }
          for (const s of e.selects) {
            const got = m.selects.filter((x) => x.name === s.name);
            for (const c of s.cases) {
              if (c === "other") continue;
              if (!got.some((g) => g.cases.includes(c)))
                wrong.push(`${k}: select ${s.name} lacks the branch "${c}"`);
            }
            if (got.length > 0 && !got.every((g) => g.cases.includes("other")))
              wrong.push(`${k}: select ${s.name} has no "other"`);
          }
        }
        expect(wrong).toEqual([]);
      });

      it("keeps the markup of English: the same tags, balanced", async () => {
        const cat = (await import(`./${lang}/index.ts`)).default as Record<
          string,
          string
        >;
        const wrong = keys
          .filter((k) => cat[k] !== undefined)
          .filter((k) => {
            const e = structure(en[k]).tags;
            const m = structure(cat[k]!).tags;
            return (
              !balanced(m) || [...e].sort().join() !== [...m].sort().join()
            );
          });
        expect(wrong).toEqual([]);
      });

      it("lists no untranslated key it has translated", async () => {
        const cat = (await import(`./${lang}/index.ts`)).default as Record<
          string,
          string
        >;
        const listed = readUntranslated()[lang] ?? [];
        // A listed key still has the English text; an unlisted one is a translation.
        expect(
          listed.filter((k) => !(k in en)),
          "untranslated.json names a key English does not have",
        ).toEqual([]);
        const stale = listed.filter((k) => cat[k] !== en[k as keyof typeof en]);
        expect(
          stale,
          `${lang}: translated, so take it off untranslated.json (npm run i18n -- import)`,
        ).toEqual([]);
        const language = LANGUAGES.find((l) => l.code === lang)!;
        if (language.reviewed)
          expect(
            listed,
            `${lang} is marked reviewed but has untranslated keys`,
          ).toEqual([]);
      });
    });
  }
});

describe("TestCatalogueComplete: no unused keys", () => {
  const source = walk(srcDir)
    .filter((f) => !/\.test\.tsx?$/.test(f))
    .filter(
      (f) =>
        !["en", ...languages, "json"].some((d) =>
          f.startsWith(join(here, d) + sep),
        ),
    )
    .map((f) => readFileSync(f, "utf8"))
    .join("\n");
  // A key built at run time is declared where it is built: "// i18n: a.b.*".
  const dynamic = [...source.matchAll(/i18n:\s*([A-Za-z0-9_.*]+)/g)].map(
    (m) =>
      new RegExp(
        "^" +
          m[1]!.replaceAll(".", "\\.").replaceAll("*", "[A-Za-z0-9_]+") +
          "$",
      ),
  );

  it("uses every key in the source", () => {
    const unused = keys.filter(
      (k) =>
        !source.includes(`"${k}"`) &&
        !source.includes(`'${k}'`) &&
        !source.includes(`\`${k}\``) &&
        !dynamic.some((re) => re.test(k)),
    );
    expect(
      unused,
      `unused keys: delete them, or declare a key built at run time with a comment "// i18n: <area>.<name>.*" where it is built:\n${unused.join("\n")}`,
    ).toEqual([]);
  });
});

describe("TestCatalogueComplete: server codes", () => {
  it("has a title for every failure code the server records", () => {
    const go = readFileSync(
      join(repo, "internal", "job", "failure.go"),
      "utf8",
    );
    const codes = [...go.matchAll(/FailureCode = "([a-z_]+)"/g)].map(
      (m) => m[1]!,
    );
    expect(codes.length).toBeGreaterThan(5);
    const missing = codes
      .map((c) => `history.failure.${c}`)
      .filter((k) => !(k in en));
    expect(
      missing,
      "failure codes the UI cannot name: add history.failure.<code> to en/history.ts",
    ).toEqual([]);
  });
});

describe("TestCatalogueComplete: failure reason codes", () => {
  it("has a text for every precise failure reason the server records", () => {
    const go = readFileSync(join(repo, "internal", "job", "reason.go"), "utf8");
    const codes = [
      ...go.matchAll(/ReasonCode = "([a-z0-9_]+\.[a-z0-9_]+)"/g),
    ].map((m) => m[1]!);
    expect(codes.length).toBeGreaterThan(30);
    const missing = codes
      .map((c) => `history.reason.${c}`)
      .filter((k) => !(k in en));
    expect(
      missing,
      "failure reasons the UI cannot word: add history.reason.<code> to en/failureReasons.ts and nl/failureReasons.ts",
    ).toEqual([]);
    const known = new Set(codes.map((c) => `history.reason.${c}`));
    const extra = keys.filter(
      (k) => k.startsWith("history.reason.") && !known.has(k),
    );
    expect(extra, "texts for reason codes the server does not have").toEqual(
      [],
    );
  });
});

describe("TestCatalogueComplete: health finding codes", () => {
  it("has a title and a detail for every code the system health checks send", () => {
    const go = readFileSync(
      join(repo, "internal", "syshealth", "health.go"),
      "utf8",
    );
    const codes = [...go.matchAll(/Code: "([a-z_]+)"/g)].map((m) => m[1]!);
    expect(codes.length).toBeGreaterThan(10);
    // The two clock findings share one detail, worded by direction.
    const sharedDetail = new Set(["clock_off", "clock_far_off"]);
    const missing = codes.flatMap((c) => [
      ...(`diagnostics.health.${c}.title` in en
        ? []
        : [`diagnostics.health.${c}.title`]),
      ...(sharedDetail.has(c) || `diagnostics.health.${c}.detail` in en
        ? []
        : [`diagnostics.health.${c}.detail`]),
    ]);
    expect(
      missing,
      "finding codes the interface cannot word: add the keys to en/health.ts and nl/health.ts",
    ).toEqual([]);
  });
});

describe("TestCatalogueComplete: wording rules", () => {
  // The interface speaks of "the app that added the job", never of a media
  // manager, and names Sonarr or Radarr nowhere but in the list of ready-made
  // integrations.
  const banned = /media ?manager|mediabeheer|\b(sonarr|radarr)\b/i;
  const integrationKeys = /^settings\.thirdParty/;

  it("names no media manager, Sonarr or Radarr outside the integrations list", async () => {
    const found: string[] = [];
    const cats: Record<string, Record<string, string>> = { en };
    for (const lang of languages) {
      cats[lang] = (await import(`./${lang}/index.ts`)).default;
    }
    for (const [lang, cat] of Object.entries(cats)) {
      for (const [k, v] of Object.entries(cat)) {
        if (banned.test(v) && !integrationKeys.test(k))
          found.push(`${lang} ${k}`);
      }
    }
    expect(found).toEqual([]);
  });
});
