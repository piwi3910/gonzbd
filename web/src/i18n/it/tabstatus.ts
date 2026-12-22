import type { tabstatus } from "../en/tabstatus.ts";

export const itTabstatus = {
  "tabstatus.queued": "{count} in coda",
  "tabstatus.paused": "In pausa",
  "tabstatus.section.title": "Scheda del browser e icona dell’app",
  "tabstatus.section.description":
    "Cosa mostra gonzbd mentre questa pagina è in background",
  "tabstatus.pref":
    "Mostra lo stato dei download nella scheda del browser e nell’icona dell’app",
  "tabstatus.pref.hint":
    "La velocità, il numero di job e l’avanzamento nel titolo della scheda, un anello di avanzamento sull’icona della scheda e, per l’app installata, il numero di job sull’icona nella barra delle applicazioni o nel dock. Conservato in questo browser per il proprio account",
} satisfies Record<keyof typeof tabstatus, string>;
