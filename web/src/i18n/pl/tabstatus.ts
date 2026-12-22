import type { tabstatus } from "../en/tabstatus.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plTabstatus = {
  "tabstatus.queued": "W kolejce: {count}",
  "tabstatus.paused": "Wstrzymano",
  "tabstatus.section.title": "Karta przeglądarki i ikona aplikacji",
  "tabstatus.section.description":
    "Co gonzbd pokazuje, gdy ta strona działa w tle",
  "tabstatus.pref":
    "Pokazuj stan pobierania na karcie przeglądarki i ikonie aplikacji",
  "tabstatus.pref.hint":
    "Prędkość, liczbę zadań i postęp w tytule karty, pierścień postępu na ikonie karty oraz, w zainstalowanej aplikacji, liczbę zadań na ikonie na pasku zadań lub w Docku. Zapisywane w tej przeglądarce dla Twojego konta",
} satisfies Record<keyof typeof tabstatus, string>;
