// Translation helper: `node scripts/i18n.ts <command>` (npm run i18n -- <command>).
//   export  write src/i18n/json/<code>.json from the TypeScript catalogues
//   import  write the TypeScript catalogues from the JSON files
//   check   fail when the two differ (what CI runs)
//   status  list the untranslated keys per language
// export and import also bring every language to English's key set: a new
// English key is added with the English text and listed in untranslated.json,
// a removed one is dropped. docs/translations.md explains the workflow.
import { spawnSync } from "node:child_process";
import {
  check,
  languageCodes,
  readUntranslated,
  sync,
} from "../src/i18n/sync.ts";

const cmd = process.argv[2];

if (cmd === "export" || cmd === "import") {
  const { report, changed } = await sync(cmd);
  report.forEach((l) => console.log(l));
  const ts = changed.filter((f) => f.endsWith(".ts"));
  if (ts.length > 0) {
    // The catalogues are formatted with prettier (procoder check); use it when found.
    const r = spawnSync("prettier", ["--write", ...ts], { stdio: "ignore" });
    if (r.status !== 0)
      console.log("prettier not found: run it over src/i18n before committing");
  }
  console.log(`${changed.length} files written`);
} else if (cmd === "check") {
  const problems = await check();
  problems.slice(0, 40).forEach((p) => console.error(p));
  if (problems.length > 0) {
    console.error(
      `${problems.length} differences: run "npm run i18n -- export" (TypeScript is the truth) or "import" (JSON is the truth)`,
    );
    process.exit(1);
  }
  console.log("catalogues and JSON agree");
} else if (cmd === "status") {
  const list = readUntranslated();
  for (const code of languageCodes())
    console.log(`${code}: ${(list[code] ?? []).length} untranslated`);
  for (const [code, keys] of Object.entries(list))
    keys.forEach((k) => console.log(`  ${code} ${k}`));
} else {
  console.error("usage: node scripts/i18n.ts export | import | check | status");
  process.exit(2);
}
