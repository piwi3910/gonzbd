import type { tabstatus } from "../en/tabstatus.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deTabstatus = {
  "tabstatus.queued": "{count} wartend",
  "tabstatus.paused": "Pausiert",
  "tabstatus.section.title": "Browser-Tab und App-Symbol",
  "tabstatus.section.description":
    "Was gonzbd anzeigt, während diese Seite im Hintergrund ist",
  "tabstatus.pref": "Download-Status im Browser-Tab und im App-Symbol anzeigen",
  "tabstatus.pref.hint":
    "Die Geschwindigkeit, die Anzahl der Aufträge und der Fortschritt im Tab-Titel, ein Fortschrittsring auf dem Tab-Symbol und, bei der installierten App, die Anzahl der Aufträge auf ihrem Symbol in Taskleiste oder Dock. Wird in diesem Browser für Ihr Konto gespeichert",
} satisfies Record<keyof typeof tabstatus, string>;
