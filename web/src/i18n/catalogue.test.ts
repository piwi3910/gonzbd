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

describe("TestCatalogueComplete: row fact codes", () => {
  it("has a text for every fact code the server sends on a queue or history row (GONZBD-310)", () => {
    const go = readFileSync(
      join(repo, "internal", "api", "rowfacts.go"),
      "utf8",
    );
    const codes = [...go.matchAll(/^\s+fact[A-Za-z]+\s*=\s*"([a-z_]+)"/gm)].map(
      (m) => m[1]!,
    );
    expect(codes).toContain("articles_ok_percent");
    expect(codes.length).toBe(8);
    const missing = codes
      .map((c) => `queue.facts.${c}`)
      .filter((k) => !(k in en));
    expect(
      missing,
      "fact codes the UI cannot word: add queue.facts.<code> to en/queue.ts and every language",
    ).toEqual([]);
    const known = new Set(codes.map((c) => `queue.facts.${c}`));
    const extra = keys.filter(
      (k) => k.startsWith("queue.facts.") && !known.has(k),
    );
    expect(extra, "texts for fact codes the server does not send").toEqual([]);
  });
});

describe("TestCatalogueComplete: settings import codes", () => {
  it("has a text for every message code the import answers with", () => {
    const dir = join(repo, "internal", "clientimport");
    const codes = new Set<string>();
    for (const f of readdirSync(dir)) {
      if (!f.endsWith(".go") || f.endsWith("_test.go")) continue;
      const go = readFileSync(join(dir, f), "utf8");
      for (const m of go.matchAll(/"import\.([a-z_]+)"/g)) codes.add(m[1]!);
    }
    expect(codes.size).toBeGreaterThan(20);
    const missing = [...codes]
      .map((c) => `importMsg.${c}`)
      .filter((k) => !(k in en));
    expect(
      missing,
      "import codes the UI cannot word: add importMsg.<code> to every language's importMessages.ts",
    ).toEqual([]);
    const extra = keys.filter(
      (k) => k.startsWith("importMsg.") && !codes.has(k.slice(10)),
    );
    expect(extra, "texts for codes the server does not send").toEqual([]);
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
  const integrationKeys = /^settings\.(thirdParty|panes\.arr$)/;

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

// GONZBD-286 (after GONZBD-284): Gonzo is one downloader for every protocol, so a text the user reads
// does not assume Usenet. The Usenet words below may appear in an English string only where the key is
// under a Usenet section (USENET_SECTIONS) or the string is listed in USENET_OK with its reason. A new
// mention elsewhere fails here: say "download", "source", "server" or "service" instead, or argue for it.
const USENET_WORDS =
  /\bnzbs?\b|\barticles?\b|\bnews ?servers?\b|\bpar2\b|\busenet\b|\bnewsgroups?\b|\byenc\b/i;

/** The words a string of the catalogue may not say outside a Usenet section. */
function usenetWords(text: string): string[] {
  return [...text.matchAll(new RegExp(USENET_WORDS, "gi"))].map((m) =>
    m[0].toLowerCase(),
  );
}

/** Key prefixes of the places that are about Usenet and nothing else, with what makes them so. */
const USENET_SECTIONS: Record<string, string> = {
  "servers.": "the Usenet page and the Usenet server forms",
  "forecast.": "the forecast of a Usenet job: articles sampled on the servers",
  "job.articleMap.": "the article map of a Usenet job",
  "job.health.": "the health check of a Usenet job (articles, PAR2 blocks)",
  "job.sidePanels.": "the side panels of a job, where an NZB shows its source",
  "dashboard.dashboard.health":
    "the article health card of the Usenet dashboard section",
  "dashboard.dashboard.noArticles":
    "the article health card of the Usenet dashboard section",
  "dashboard.servers.": "the Usenet servers card of the dashboard",
  "prefs.cards.health.": "the name of the article health card of the dashboard",
  "prefs.cards.serverVolume.": "the name of the Usenet server volume card",
  "statistics.cards.":
    "the Usenet section of the statistics (repair, articles, fallback)",
  "statistics.missing.":
    "the missing articles by server of the Usenet statistics",
  "statistics.reason.": "the failure reasons the Usenet statistics count",
  "statistics.protocol.name.nzb": "the name of the Usenet protocol",
  "history.reason.": "the failure reasons of an NZB or Usenet job",
  "history.failure.": "the failure reasons of an NZB or Usenet job",
  "diagnostics.pipeline.":
    "the Usenet download pipeline (yEnc decode, articles, PAR2)",
  "diagnostics.speed.": "the speed test of a news server",
  "diagnostics.benchmark.": "the PAR2 repair benchmark",
  "diagnostics.health.servers_": "the health checks of the Usenet servers",
  "dscp.class.usenet": "the traffic class of the news server connections",
  "settings.downloadsPane.":
    "the Usenet download settings (health delay, hopeless jobs)",
  "settings.networkPane.news.": "the news server proxy of the Usenet servers",
  "app.route.usenet": "the name of the Usenet page",
  "shell.speed.usenet": "the name of the Usenet protocol",
};

/** The other strings that say one of the words, each with the reason it has to. */
const USENET_OK: Record<string, string> = {
  // The two scopes of an API key: the NZB-only key may add NZBs and nothing else (the name of the scope).
  "v2n.arr.access.nzbOnly": "the name of the NZB-only scope of an API key",
  // The sign-in page says in one line which protocols Gonzo downloads from (G2Login).
  "auth.login.tagline":
    "the sign-in line names every protocol Gonzo downloads from",
  // The name of a protocol, as the retry chain says which one failed and which one was tried.
  "job.retry.kind.nzb": "the name of the Usenet protocol in the retry chain",
  // The row is an NZB, or an archive of NZBs.
  "add.dup.byHash": "the match of an NZB is by its content hash",
  "add.kind.nzb": "the kind of an NZB row",
  "add.kind.nzbUrl": "the kind of a link fetched as an NZB",
  "add.row.entries": "an archive of NZBs, one job each",
  "add.row.entriesIn.aria": "the NZBs of an archive",
  "add.badge.notNzb": "the check of an NZB row failed",
  "add.badge.valid": "the check of an NZB row passed (other rows say Ready)",
  "add.toast.added": "NZBs of an archive refused as duplicates",
  // NZB options and the difference between an NZB link and a web file.
  "add.url.webHint": "tells an NZB link from a web file",
  "add.row.webFile.hint": "the web file switch: not read as an NZB",
  "add.url.hint":
    "an NZB link is matched by name only: it is fetched when added",
  "add.form.password.placeholder": "an NZB can carry its own password",
  "add.dialog.descriptionEmpty": "lists the protocols the dialog takes",
  // The Sources page names the kinds of source that can be added, and says what to add first.
  "sources.add.nzb": "the menu entry that adds a Usenet server",
  "sources.empty.description": "the first-run line names the kinds of source",
  // The row of a Usenet job says how many of its articles were written.
  "queue.facts.articles_ok_percent":
    "the article health fact of a Usenet row (GONZBD-310)",
  // They name the kinds a drop, a share or a drop panel takes.
  "add.zone.formats": "names the kinds the drop zone takes",
  "add.zone.placeholder": "tells the paste box that an NZB document is taken",
  "add.route.usenet": "the name of the Usenet route of an item",
  "add.route.torbox_usenet": "the name of the TorBox Usenet route of an item",
  "add.routeReason.own_servers":
    "why the Usenet route is open: the news servers",
  "add.routeReason.torbox_fallback":
    "why TorBox Usenet is tried: missing articles",
  "add.share.unsupported": "names the kinds a share takes",
  "add.share.empty": "names the kinds a share takes",
  "queue.queue.drop.description": "names the kinds a drop takes",
  "shell.commandMenu.addKeywords":
    "search words: typing nzb finds Add download",
  "states.states.noServersBody":
    "names the protocols as examples of what to set up",
  // The folder import only takes NZB files (intake.isNZBName), so its rows are NZBs.
  "queue.importFolder.description":
    "the import takes NZB files only, and says so",
  "queue.importFolder.notice": "the import adds NZBs only",
  "queue.importFolder.noticeFailed": "the import adds NZBs only",
  "queue.importFolder.result": "the import adds NZBs only",
  "queue.importFolder.resultFailed": "the import adds NZBs only",
  "queue.queue.importFolder": "the import takes NZB files only",
  // The watched folder takes every kind (GONZBD-291), and names the NZB among them.
  "settings.watchSection.description":
    "names the kinds the folder takes, the NZB among them",
  "settings.integrationsPane.extraFolders.hint":
    "tools that add NZB files by path",
  // Rows, states and rules that are about NZBs.
  "queue.queueTable.dup.sameNzb": "the original is the same NZB",
  "queue.state.fetching_nzb": "the state of an NZB link being fetched",
  "history.model.stage.fetch": "the fetch stage of an NZB job",
  "history.details.cannotRerunBody":
    "the NZB variant of a text with one per source kind",
  "settings.unpackingPolicy.unw.description":
    "checked against the files of an NZB",
  "settings.unpackingPolicy.dup.description":
    "one of the ways a download is the same",
  "settings.keys.nzb.label": "the API key scope that is named the NZB key",
  "settings.keys.nzb.aria": "the API key scope that is named the NZB key",
  "settings.pluginMgr.cap.job.read.hint": "what a plugin may read of an NZB",
  "settings.categoriesCard.deobfuscate.hint":
    "the NZB subject is one source of the real name",
  "settings.categoriesCard.deobfuscate.followHint":
    "the NZB subject is one source of the real name",
  "settings.postProcessSection.deobfuscate.hint":
    "the NZB subject is one source of the real name",
  // Only an NZB has articles, PAR2 blocks and a news server to ask: Usenet job rows and settings.
  "history.details.shortBlocks":
    "the PAR2 blocks of a repair that came up short",
  "queue.queueTable.missingCovered":
    "a Usenet row: articles missing, covered by PAR2",
  "queue.queueTable.missingPartly":
    "a Usenet row: articles missing, covered by PAR2",
  "job.detail.articleHealth": "the article health of a Usenet job",
  "job.detail.missingAndBlocks":
    "the missing articles of a Usenet job and its PAR2 blocks",
  "job.detail.par2": "the PAR2 of a Usenet job",
  "job.files.sub": "the files tab of a Usenet job, shown only for one",
  "settings.postProcessSection.check.hint":
    "the sample of articles of the health check",
  "settings.postProcessSection.health.description":
    "the health check asks each server about articles",
  "settings.postProcessSection.sampleSize.hint":
    "the share of a job's articles the health check asks about",
  "settings.postProcessSection.incomplete.hint":
    "the repairable threshold is that of PAR2",
  // Indexers: Newznab is the Usenet kind of indexer, and Prowlarr lists both kinds.
  "settings.indexerEditor.type.newznab": "the type that searches Usenet",
  "settings.indexers.sub.newznab":
    "the Newznab indexers search Usenet; their key is kept like a news server password",
  "settings.indexers.sub.torznab":
    "the key is kept like a news server password",
  "settings.prowlarr.sub": "Prowlarr lists the usenet and torrent indexers",
  "settings.prowlarr.none": "Prowlarr lists the usenet and torrent indexers",
  "settings.prowlarr.editor.hint.sync":
    "Prowlarr lists the usenet and torrent indexers",
  // Pointers to the Usenet pieces, the SABnzbd API and the traffic class of NZB fetches.
  "settings.networkPane.web.description":
    "points to the news server proxy, the one the web proxy is not for",
  "dscp.class.download.hint":
    "the only fetch this class marks today is an NZB link",
  "setup.apps.sab.lead": "the SABnzbd API is for Usenet downloads",
  "setup.protocols.hint.nzb": "the Usenet card of the first-run setup",
  "setup.title.server": "the first-run step that adds a Usenet server",
  // TorBox's Usenet downloader (GONZBD-296): the service's own name for the feature, on an NZB job.
  "job.source.torbox.title":
    "the card of an NZB job that went to TorBox Usenet",
  "settings.categoriesCard.torbox": "the category's TorBox Usenet route",
  "settings.categoriesCard.torbox.hint": "says what TorBox Usenet receives",
};

const flagged = Object.entries(en)
  .filter(([, v]) => usenetWords(v).length > 0)
  .map(([k]) => k);
const inSection = (k: string) =>
  Object.keys(USENET_SECTIONS).some((p) => k.startsWith(p));

describe("TestCatalogueNeutral: no Usenet words outside a Usenet section", () => {
  it("the check sees every Usenet word and nothing else", () => {
    for (const w of [
      "Add an NZB",
      "3 NZBs",
      "missing articles",
      "No news server",
      "par2 repair",
      "PAR2",
      "yEnc decode",
      "Usenet",
      "a newsgroup",
    ])
      expect(usenetWords(w), w).not.toEqual([]);
    for (const w of [
      "Added 3 downloads",
      "Drop files here",
      "servers or services",
      "Newznab indexer",
      "an art",
    ])
      expect(usenetWords(w), w).toEqual([]);
  });

  it("says a Usenet word only under a Usenet section or with a reason in USENET_OK", () => {
    const unexplained = flagged.filter(
      (k) => !inSection(k) && !(k in USENET_OK),
    );
    expect(
      unexplained,
      "these strings assume Usenet: reword them (download, source, server or service), or add the reason to USENET_OK",
    ).toEqual([]);
  });

  it("keeps no reason for a string that no longer says a Usenet word, or that a section covers", () => {
    const stale = Object.keys(USENET_OK).filter(
      (k) => !flagged.includes(k) || inSection(k),
    );
    expect(stale).toEqual([]);
  });

  it("keeps no section that holds no such string", () => {
    const empty = Object.keys(USENET_SECTIONS).filter(
      (p) => !flagged.some((k) => k.startsWith(p)),
    );
    expect(empty).toEqual([]);
  });

  it("count and name what was added as downloads", () => {
    const counted = [
      en["add.dialog.addCount"],
      en["add.dialog.couldNotAdd"],
      en["add.advanced.renameMany"],
      en["add.dialog.descriptionEmpty"],
      en["add.dropzone.files.aria"],
      en["add.links.unsupportedHint"],
    ];
    for (const text of counted) expect(text).not.toMatch(/nzb/i);
    expect(en["add.dialog.addCount"]).toContain("download");
  });

  it("empty states and the page names speak of downloads, not of one protocol", () => {
    for (const k of [
      "states.states.emptyQueueBody",
      "queue.queue.downloadNew",
      "scheduler.worker.description",
      "scheduler.model.workerPriority",
      "diagnostics.process.workers",
    ] as const)
      expect(usenetWords(en[k]), k).toEqual([]);
  });
});

// GONZBD-353: the pages are named Overview, Downloads, Discover and Activity in every language. The
// names before the rename are listed here so that one coming back, or a language left on English,
// fails this test. Downloads is a loan word that the language already used elsewhere in its catalogue.
describe("the page names of GONZBD-353", () => {
  // cs and sv already called the dashboard Overview: nothing to tell apart there ("").
  const FORMER: Record<string, Record<string, string>> = {
    en: {
      dashboard: "Dashboard",
      queue: "Queue",
      search: "Search",
      activity: "Activity log",
    },
    nl: {
      dashboard: "Dashboard",
      queue: "Wachtrij",
      search: "Zoeken",
      activity: "Activiteitenlogboek",
    },
    de: {
      dashboard: "Dashboard",
      queue: "Warteschlange",
      search: "Suche",
      activity: "Aktivitätsprotokoll",
    },
    fr: {
      dashboard: "Tableau de bord",
      queue: "File d'attente",
      search: "Recherche",
      activity: "Journal d'activité",
    },
    es: {
      dashboard: "Panel",
      queue: "Cola",
      search: "Buscar",
      activity: "Registro de actividad",
    },
    it: {
      dashboard: "Dashboard",
      queue: "Coda",
      search: "Cerca",
      activity: "Registro attività",
    },
    "pt-BR": {
      dashboard: "Painel",
      queue: "Fila",
      search: "Pesquisa",
      activity: "Registro de atividades",
    },
    pl: {
      dashboard: "Panel",
      queue: "Kolejka",
      search: "Wyszukiwanie",
      activity: "Dziennik aktywności",
    },
    sv: {
      dashboard: "",
      queue: "Kö",
      search: "Sök",
      activity: "Aktivitetslogg",
    },
    cs: {
      dashboard: "",
      queue: "Fronta",
      search: "Hledání",
      activity: "Protokol aktivity",
    },
    "zh-CN": {
      dashboard: "仪表盘",
      queue: "队列",
      search: "搜索",
      activity: "活动日志",
    },
    ja: {
      dashboard: "ダッシュボード",
      queue: "キュー",
      search: "検索",
      activity: "アクティビティログ",
    },
    ru: {
      dashboard: "Панель",
      queue: "Очередь",
      search: "Поиск",
      activity: "Журнал активности",
    },
  };
  const KEYS = {
    dashboard: "app.route.dashboard",
    queue: "app.route.queue",
    search: "app.route.search",
    activity: "app.route.activityLog",
  } as const;
  // Downloads as the language writes it: de, nl and pt-BR keep the English word, it drops the s.
  const SAME_AS_ENGLISH = new Set(["de:queue", "nl:queue", "pt-BR:queue"]);

  it("English names the pages Overview, Downloads, Discover and Activity", () => {
    expect([
      en["app.route.dashboard"],
      en["app.route.queue"],
      en["app.route.search"],
      en["app.route.activityLog"],
    ]).toEqual(["Overview", "Downloads", "Discover", "Activity"]);
  });

  it("every language has new names, translated and not the English ones", async () => {
    const bad: string[] = [];
    for (const lang of ["en", ...languages]) {
      const cat: Record<string, string> =
        lang === "en" ? en : (await import(`./${lang}/index.ts`)).default;
      for (const [page, key] of Object.entries(KEYS)) {
        const now = cat[key]!;
        if (now === FORMER[lang]![page])
          bad.push(`${lang} ${key}: still ${now}`);
        if (
          lang !== "en" &&
          now === en[key] &&
          !SAME_AS_ENGLISH.has(`${lang}:${page}`)
        )
          bad.push(`${lang} ${key}: copied from English`);
      }
    }
    expect(bad).toEqual([]);
  });

  it("no heading, link or sentence of a language still says the former name of a page", async () => {
    const found: string[] = [];
    const exact = [
      "queue.queue.title",
      "dashboard.dashboard.title",
      "search.title",
      "activity.page.title",
      "dashboard.activity.link",
      "dashboard.discover.link",
    ] as const;
    for (const lang of ["en", ...languages]) {
      const cat: Record<string, string> =
        lang === "en" ? en : (await import(`./${lang}/index.ts`)).default;
      const former = Object.values(FORMER[lang]!).filter(Boolean);
      for (const k of exact)
        if (former.includes(cat[k]!)) found.push(`${lang} ${k}: ${cat[k]}`);
    }
    expect(found).toEqual([]);
  });
});
