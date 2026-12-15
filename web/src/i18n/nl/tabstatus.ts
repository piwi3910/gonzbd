import type { tabstatus } from "../en/tabstatus.ts";

export const nlTabstatus = {
  "tabstatus.queued": "{count} in wachtrij",
  "tabstatus.paused": "Gepauzeerd",
  "tabstatus.section.title": "Browsertabblad en app-icoon",
  "tabstatus.section.description":
    "Wat gonzbd toont terwijl deze pagina op de achtergrond staat",
  "tabstatus.pref": "Downloadstatus tonen in het browsertabblad en app-icoon",
  "tabstatus.pref.hint":
    "De snelheid, het aantal taken en de voortgang in de titel van het tabblad, een voortgangsring op het tabbladicoon en, voor de geïnstalleerde app, het aantal taken op het icoon in de taakbalk of het dock. Bewaard in deze browser voor jouw account",
} satisfies Record<keyof typeof tabstatus, string>;
