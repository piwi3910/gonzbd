import type { tabstatus } from "../en/tabstatus.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svTabstatus = {
  "tabstatus.queued": "{count} i kö",
  "tabstatus.paused": "Pausad",
  "tabstatus.section.title": "Webbläsarflik och appikon",
  "tabstatus.section.description":
    "Vad gonzbd visar medan den här sidan ligger i bakgrunden",
  "tabstatus.pref": "Visa nedladdningsstatus i webbläsarfliken och appikonen",
  "tabstatus.pref.hint":
    "Hastigheten, antalet jobb och förloppet i fliktiteln, en förloppsring på flikikonen och, för den installerade appen, antalet jobb på ikonen i aktivitetsfältet eller dockan. Sparas i den här webbläsaren för ditt konto",
} satisfies Record<keyof typeof tabstatus, string>;
