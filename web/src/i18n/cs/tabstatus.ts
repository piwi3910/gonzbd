import type { tabstatus } from "../en/tabstatus.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csTabstatus = {
  "tabstatus.queued": "{count} ve frontě",
  "tabstatus.paused": "Pozastaveno",
  "tabstatus.section.title": "Karta prohlížeče a ikona aplikace",
  "tabstatus.section.description":
    "Co gonzbd zobrazuje, když je tato stránka na pozadí",
  "tabstatus.pref":
    "Zobrazovat stav stahování na kartě prohlížeče a na ikoně aplikace",
  "tabstatus.pref.hint":
    "Rychlost, počet úloh a průběh v názvu karty, ukazatel průběhu na ikoně karty a u nainstalované aplikace počet úloh na ikoně na hlavním panelu nebo v Docku. Uloženo v tomto prohlížeči pro váš účet",
} satisfies Record<keyof typeof tabstatus, string>;
