# Translations of the interface

The interface is written in English and translated through message
catalogues (GONZBD-192). English is the source; Dutch (`nl`) and eleven more languages (GONZBD-216)
are translated in every key. The catalogues are kept
in this repository with a small sync script and no external service
(GONZBD-217; there is no Weblate): a translation is a pull request. This page
is a guide plus reference: it says how the pieces fit, how keys are named, how
to translate, and how to add a language.

| Code    | Language           |
| ------- | ------------------ |
| `en`    | English            |
| `nl`    | Nederlands         |
| `de`    | Deutsch            |
| `fr`    | Français           |
| `es`    | Español            |
| `it`    | Italiano           |
| `pt-BR` | Português (Brasil) |
| `pl`    | Polski             |
| `sv`    | Svenska            |
| `cs`    | Čeština            |
| `zh-CN` | 简体中文           |
| `ja`    | 日本語             |
| `ru`    | Русский            |

## How it works

- Every text the interface shows is a key in the English catalogue,
  `web/src/i18n/en/`. English is the source: it defines which keys exist.
- Code asks for a text with `t("queue.table.name")`, or with arguments,
  `t("queue.selected", { count: 3 })`. The argument names are read from the
  English text by the type checker, so a call that forgets one, passes an extra
  one, or uses a key that does not exist fails `tsc` (`npm run build`).
- The language follows the browser (`navigator.languages`, by primary subtag:
  `nl-BE` is Dutch; any `pt` is Brazilian Portuguese; `zh`, `zh-CN`,
  `zh-Hans` and `zh-SG` are Simplified Chinese, while `zh-TW`, `zh-HK` and
  `zh-Hant` fall back to English rather than show the wrong script) unless the person picked one in Settings > General, next to
  the speed units. The choice is the user's own, kept in the preferences
  (`GET/PUT /api/v1/me/preferences`, field `language`: `"auto"` or a language
  tag) and cached on the device so the next start opens in it without a flash.
- A language other than English is loaded when it is chosen (a separate chunk),
  so the main bundle carries English only. A key a language lacks shows the
  English text.
- Dates, numbers, sizes, speeds and money are formatted with `Intl` for the
  language in force (`web/src/format.ts`). The speed unit setting (bytes or
  bits) is kept; the number format follows the language. Use `formatNumber`,
  `formatPercent`, `formatBytes`, `formatSpeed`, `formatDate`, `formatClock`,
  `formatDay`, `formatDayMonth`, `formatMoney` and `formatList` ("a, b and c") instead of `toFixed` or `toLocaleString()`.
- When the language changes the whole interface is drawn again, so memoised
  components follow too.

### Why an in-house formatter

The library choice was made on bundle size and type safety.

| Option                          | Cost                                        | Typed keys and arguments                                      |
| ------------------------------- | ------------------------------------------- | ------------------------------------------------------------- |
| `i18next` + `react-i18next`     | about 15 kB gzipped, a plugin per feature   | keys typed through a generated declaration; arguments are not |
| `react-intl` / `@formatjs/intl` | about 20 kB gzipped with the message parser | keys by convention, arguments not typed                       |
| `web/src/i18n` (in house)       | about 1 kB gzipped, no dependency           | keys and argument names come from the literal English text    |

The interface needs three things: `{name}` interpolation, plural forms of the
language (`Intl.PluralRules`) and a select. That is the small subset
implemented in `web/src/i18n/message.ts`. A fourth need (relative time, lists)
is `Intl.RelativeTimeFormat` / `Intl.ListFormat` in `format.ts`, not a message
feature.

## Message syntax

```text
"Saved {name}"                                              interpolation
"{count, plural, one {# file} other {# files}}"             plural, # is the number
"{count, plural, =0 {No files} one {# file} other {# files}}"
"{kind, select, job {Job} other {Item}}"                    select on a word
```

- A number argument is printed in the language's number format.
- Plural case names are the CLDR categories of the language (`one`, `few`,
  `many`, `other`, ...) and `=0`, `=1` for exact values. `other` is required.
- An apostrophe is an ordinary character. Braces always open an argument; pass
  a literal brace as an argument.
- Put `{name}` arguments at the top level of a message. Arguments inside a
  plural or select case work at run time, but the type checker only reads the
  top level.
- Do not build a sentence from pieces. Translate whole sentences with
  arguments, because word order differs between languages. A message has no
  leading or trailing space: translators drop it, and Chinese and Japanese
  write none. Where two sentences sit side by side the code joins them with
  `joinText()` (a space, none in Chinese and Japanese); a sentence with a link
  or a bold figure in it is one message with an argument and `rich()`.
- A plural with an empty body (`{count, plural, other {}}`) is allowed: some
  languages need no word for a count the English sentence shows, and keep the
  argument only so the tests see it is still used.
- `<base>` and `<version>` in a text are literal placeholders of a topic or a
  user agent: leave them as written.

## Key naming

Keys of the shared blocks of the v2 pages (`web/src/v2`) are `shell.v2.*`.

`<area>.<component or concept>.<name>`, camelCase segments, dots between them.

- `area` is the screen or feature: `queue`, `history`, `job`, `settings`,
  `servers`, `scheduler`, `dashboard`, `statistics`, `diagnostics`, `shell`,
  `add`, `auth`, `setup`, `activity`, `forecast`, `sorting`, `tabstatus`, `v2Users`,
  `app` (route names, search, plugin pages). Words that several screens share are
  `common.*` (`common.cancel`, `common.save`). Format pieces are `format.*`.
- The leaf names the role, not the wording: `queue.table.col.name`,
  `servers.form.host.hint`, `settings.general.language.saved`. Suffixes in use:
  `.hint` (a description under a label), `.title`, `.placeholder`, `.aria`
  (a label only a screen reader gets).
- A text that two screens show keeps the key of the screen that has it first
  instead of a copy: the names of the protocols (Usenet, BitTorrent, Debrid,
  HTTP, Remote files) are `statistics.protocol.name.*`, and the protocol badge
  of the queue, the history, the job page, Discover, the command palette and the
  notification log reads them through `protocolName`. The protocol filter of the
  queue and the history adds only `common.protocol.all`. It always lists all five protocols, so no text of it depends on which jobs exist. The Add download dialog has no paste tab, so it has no `add.paste.*` texts except the default name of a pasted NZB (`add.paste.name.placeholder`).
- Keys live in `web/src/i18n/en/<file>.ts` and are `as const` objects of
  `"key": "text"`; `en/index.ts` merges the files. There are 27 files, mostly
  one per area. Some files hold more than one prefix: `health.ts` (system
  health findings, speed tests, the update toast), `failureReasons.ts`
  (`history.reason.*`), `pluginManager.ts` (`settings.panes.plugins` and the
  plugin manager) and `indexers.ts` (the Discover page). The settings area is split
  over `settingsA`, `settingsB` and `settingsC` only to keep the files small;
  its keys all begin `settings.`.
- A failure reason code needs a `history.reason.<code>` text in every language
  (for example `history.reason.download.checksum_mismatch` of the web file
  downloads, GONZBD-224).
- An activity entry that carries a code and params instead of a sentence (`seeding.goal_reached`, `torrent.killswitch`, `debrid.premium_expiring`, `source.down`, `source.up`; GONZBD-327, GONZBD-328, GONZBD-329) needs `activity.coded.<event>.*` texts in every language, put together by `codedText` in `activity/model.ts`; the notification log words its `code` the same way, and the server sends English text only to channels that cannot translate (ntfy, e-mail, chat, push).
- A message of the settings import needs an `importMsg.<code>` text in every language, the server code without its `import.` prefix (`importMsg.same_as_existing`, from `importMessages.ts`); the catalogue test lists the codes from `internal/clientimport`.
- A key built at run time (a failure code, a state name) is declared where it
  is built with a comment `// i18n: history.failure.*`, so the unused-key check
  knows the family is used.
- Not translated: product and protocol names (Gonzo, SABnzbd API, NZB, PAR2,
  NNTP), file and path text, units with fixed symbols (KiB, MiB/s, Mbit/s), and
  anything the server wrote (see below).

## Text the server writes

Decision: the server sends **codes and the numbers behind them**, and the
interface translates; the server does not read `Accept-Language`.

- A failed job carries a stable `failure.code` (`articles_missing`,
  `no_space`, ...). The interface shows the translated title
  `history.failure.<code>`.
- A failed job also carries a precise reason, a code from a closed set
  (`download.articles_missing`, `unpack.password_missing`, ...) with `params`
  (GONZBD-206, listed in [Troubleshooting](troubleshooting.md)). The interface
  writes the sentence from `history.reason.<code>` and the parameters; the
  server's English `failure.reason` text is shown unchanged for a code the
  interface does not know (a newer server).
- A job Gonzo recorded as paused at intake carries `paused_reason` (`start_paused`,
  GONZBD-313) and no text. The queue row writes the note from
  `queue.queueTable.startPaused`.
- A plugin that declares settings gives labels, help and validation texts per
  locale (`en`, `nl`, `pt-BR`, ...); English is required and is what a locale
  without its own text shows (see [Plugins](plugins.md)). These texts belong
  to the plugin, not to these catalogues.
- A system health finding (Diagnostics) carries a stable `code`
  (`servers_no_tls`, `folder_slow`, ...) and `params`, the facts behind it
  (server names, a folder's role and path, rates in bytes per second, the clock
  offset in seconds). The interface writes the sentence from
  `diagnostics.health.<code>.title` and `.detail`; the server's English `title`
  and `detail` stay as the fallback for a code the interface does not know.
  `catalogue.test.ts` fails when a `Code:` of `internal/syshealth` has no
  keys.
- A health check carries `verdict` and the counts (`sampled`,
  `predicted_missing`, `par2_blocks`, ...). The interface writes the sentence
  from them; `detail` is the English fallback for a verdict the interface does
  not know.
- English only for now: job explanations (`explanation`, transition notes),
  error messages of the API (`error` and `detail` of a refusal), notification
  texts sent to webhooks, logs and the SABnzbd API. Where the interface shows
  one of these, it shows the server's text unchanged, so a Dutch screen can
  carry an English sentence in these places.

## Translating by pull request

The catalogues exist in two forms that CI keeps identical:

- TypeScript, `web/src/i18n/<code>/*.ts` (27 files typed against English), which
  the interface is built from;
- JSON, `web/src/i18n/json/<code>.json`, one flat file per language, sorted by
  key, `{ "queue.table.col.name": "Name", ... }`. It is the easy form to
  translate in an editor or a spreadsheet tool. `json/en.json` is English.

Either form can be edited, but not both in one change:

1. Edit the texts. JSON: edit `json/<code>.json`, then run
   `cd web && npm run i18n -- import`, which writes the TypeScript from the
   JSON. TypeScript: edit `<code>/*.ts`, then run `npm run i18n -- export`,
   which writes the JSON from the TypeScript.
2. Run `npm run i18n -- check` (what CI runs) and
   `npx vitest run src/i18n`. The tests check placeholders, plural
   categories, selects and markup (see Checks).
3. Commit the TypeScript, the JSON and `untranslated.json` together and open a
   pull request.

`import` and `export` also follow English's keys:

- A **new English key** is added to every language with the English text, so
  the interface falls back to English for it, and is listed under the
  language's code in `web/src/i18n/untranslated.json`. `npm run i18n -- status`
  prints the list. Translate the key in the JSON (or TypeScript) and run the
  command again: the key leaves the list as soon as the text differs from
  English. If English is right for a language (a product name), delete the key
  from the list by hand.
- A **removed English key** is removed from every language, both forms, and
  from the list.

Developers adding a key write it in `web/src/i18n/en/` and run
`npm run i18n -- export`; the sync adds it everywhere, so `tsc` stays green and
the translators see what is new.

### Improving a translation

A speaker of the language fixes what reads wrong in a pull request, using the
glossary of its terms ([Translation glossaries](translation-glossaries.md); the
Dutch one is below) so a term stays the same everywhere. A language with keys in
`untranslated.json` still shows those texts in English until they are
translated.

### Fonts

The bundled fonts (Geist, Instrument Sans) cover Latin only and nothing is
loaded from a CDN. Cyrillic, Chinese and Japanese text is drawn with the
system fonts named in `web/src/ds/tokens.css` (`--font-sans` and the
`:lang(zh)` and `:lang(ja)` rules put PingFang SC, Microsoft YaHei, Noto Sans
CJK SC or Hiragino Sans, Yu Gothic, Noto Sans CJK JP first). A system without a
CJK font shows boxes for Chinese and Japanese: install one (Noto Sans CJK).

### Layout

A translation is longer than English. Fix a layout that breaks with CSS
(wrapping, `min-width`, an ellipsis with the whole text in a `title`) before
shortening a text. `web/e2e/i18n.e2e.ts` opens every page in each language at
1440 px and 390 px and fails on text that is cut off, text over other text, a
page wider than the screen or a request to another host.

## Adding a language

1. Copy `web/src/i18n/nl/` to `web/src/i18n/<code>/` (a BCP 47 tag such as
   `de` or `pt-BR`) and rename the exports (`nlQueue` to `deQueue`; the prefix
   of `pt-BR` is `ptBR`).
2. Translate every value. The files are typed against the English keys
   (`satisfies Record<keyof typeof queue, string>`), so a key you leave out
   fails `tsc`. Keep the arguments (`{name}`, `{count, plural, ...}`) as they
   are; translate the text around them, and write the plural categories your
   language has (`Intl.PluralRules(code).resolvedOptions().pluralCategories`).
3. Register it in `web/src/i18n/index.ts`: add a line to `LANGUAGES` (the name
   in the language itself, "Deutsch") and a loader to
   `LOADERS`. If the browser's tags need mapping beyond the primary subtag,
   extend `languageOfTag`. For a script that needs its own font, add a
   `:root:lang(xx)` rule to `web/src/ds/tokens.css`.
4. Run `cd web && npm run i18n -- export` to write its JSON,
   then `npx tsc -b && npx vitest run src/i18n src/format.test.ts`.
   `catalogue.test.ts` fails with the list of untranslated keys, and when an
   argument, a plural category, a select branch or a markup tag differs from
   English. While a translation is under way, list the code in `PARTIAL` in
   that test: it then prints the missing keys without failing, and the
   interface falls back to English for them. A shipped language is not partial.
5. Add the language to the lists in `web/e2e/i18n.e2e.ts` and run it.
6. The server accepts any well-formed tag in `language`, so there is nothing to
   change in the Go code.

## Checks

The suite runs in CI as `npm test` in `web/` (and in `make test`).
`web/src/i18n/catalogue.test.ts` (a vitest file: the catalogues are
TypeScript, so the check lives with them; it plays the role of
`TestCatalogueComplete`) fails when:

- a language lacks a key English has, or has one English does not;
- a message takes different arguments than the English one;
- a plural uses a category the language does not have (`Intl.PluralRules`), has
  no `other`, or a select lacks a branch English has;
- a text has other markup tags than English, or unbalanced ones;
- a key listed in `untranslated.json` is translated already;
- a key is not used anywhere in the source (delete it, or declare the family
  that builds it);
- a failure code of `internal/job/failure.go` has no `history.failure.<code>`
  title, or a reason code of `internal/job/reason.go` has no
  `history.reason.<code>` text;
- a `Code:` of `internal/syshealth` has no `diagnostics.health.<code>` keys;
- a text names a media manager, Sonarr or Radarr outside the list of
  ready-made integrations (`settings.thirdParty*`): the interface speaks of
  "the app that added the job".
- an English text says a Usenet word (NZB, article, news server, PAR2, Usenet,
  newsgroup, yEnc) and its key is neither under a Usenet section
  (`USENET_SECTIONS`: the Usenet tab of Sources and server forms, the forecast, the
  article map and health of a job, the Usenet cards of the dashboard and the
  statistics, the failure reasons of an NZB job, the Usenet pipeline
  diagnostics and the Usenet download settings) nor listed with its reason in
  `USENET_OK` (the NZB rows and the NZB-only folder import and the NZB among the kinds the watch folder takes, the
  SABnzbd API, the Newznab indexers). Everywhere else the interface says
  "download", "source", "server" or "service", so a torrent never reads as an
  NZB.

`web/src/i18n/rawtext.test.ts` parses every interface source file and fails
on text that skipped the catalogues: JSX text, a string (also in a ternary or a
template) on a text attribute (`title`, `label`, `placeholder`, `aria-label`,
...) or on a `title`, `body`, `label`, `description` property of an object,
such as a toast. Names that never change (product and protocol names, example
values in a placeholder) are listed in `ALLOWED` in that file; the design-system
and states documentation pages are skipped. The catalogue test cannot see a
raw string, this test can.

`web/src/i18n/catalogue-sync.test.ts` fails when the TypeScript catalogues and
the JSON files differ, and tests the sync rules (a new English key, a removed
one, the untranslated list). CI runs it with the rest of `npm test`.

`web/src/i18n/i18n.test.ts` covers the formatter, language choice, the English
fallback and the compile-time argument checks; `web/src/format.test.ts` covers
the `Intl` formats in English, Dutch and the eleven added languages (Polish, Czech and Russian plural forms, CJK number style).

## Glossaries

The glossaries of the eleven added languages are on
[Translation glossaries](translation-glossaries.md). The Dutch one follows.

### Dutch glossary

The terms the Dutch catalogue keeps the same everywhere: download (noun)
"download", to download "downloaden", job "taak", queue "wachtrij", history
"geschiedenis", connection "verbinding", category "categorie", repair
"herstellen", verify "controleren", extract "uitpakken", retention
"bewaartermijn", schedule "schema", scheduler "planner", post-processing
"nabewerking", settings "instellingen", notification "melding", backup
"back-up", destination "bestemming", folder "map", API key "API-sleutel",
sign in "inloggen", not imported "niet geïmporteerd". The tone is informal ("je"), sentence case like the
English, without a full stop unless the English has one.

The traffic marking texts keep the standard code point names (CS1, AF21, EF,
LE) and "DSCP" untranslated; Dutch says "markeren" for marking.

The Add download dialog and the protocol views keep "download" (the dialog is
"Download toevoegen"), "torrent", "magnet" and "Usenet" as they are, and say
"protocol" for the kind of source a download comes from ("per protocol").

The tabs of Sources and the protocol lines of the sidebar (`shell.health.*`, "Usenet",
"BitTorrent", "Debrid") keep the protocol names as they are; the words around them
are translated ("Remote sources" and "Web sites" are, as tab names; "Sources" is the page). A line reads
as a status, "Debrid: 1 of 2 valid", with no noun to inflect, so it needs no plural form.

The pipelining texts of the Usenet tab of Sources use "pipelining" as the English term
in Dutch too ("Pipelining: niet ondersteund"), with "diepte" for depth.

The "Downloaded per server" texts (Overview and the Usenet tab of Sources) say "Decoded" for
what was actually downloaded and "Network" for what crossed the wire; Dutch
uses "Gedecodeerd" and "Netwerk", and "laatste {n} d" for the 30-day range.

The memory budget line of the Diagnostics pipeline card
(`diagnostics.pipeline.budget.*`) says "budget" in Dutch too, with "plafond"
for its ceiling and "geheugenlimiet" for the container's memory limit. The
verdict findings next to it (`findings` of the verdict, such as
`budget_limited`) carry English `title`, `summary` and `suggestion` from the
server; they are not in the catalogues yet.
