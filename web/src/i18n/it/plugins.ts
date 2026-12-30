import type { plugins } from "../en/plugins.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itPlugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Impostazioni dei plugin",
  "plugins.frame.failed": "Impossibile caricare la pagina del plugin.",
  "plugins.page.loading": "Caricamento della pagina del plugin",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Pagina del plugin",
  "plugins.page.frameTitle": "{title}, dal plugin {plugin}",
  "plugins.page.missing.title": "Questa pagina del plugin non è disponibile",
  "plugins.page.missing.body":
    "Il plugin è disattivato, è stato rimosso oppure non ha questa pagina.",
  "plugins.page.missing.back": "Torna alla panoramica",
  "plugins.panel.aria": "{title}, dal plugin {plugin}",
  "plugins.panel.by": "Plugin: {plugin}",
  "plugins.settings.what": "le impostazioni di {plugin}",
  "plugins.settings.save": "Salva le impostazioni",
  "plugins.settings.saved": "Impostazioni del plugin salvate",
  "plugins.settings.nothingToSave": "Nulla è cambiato",
  "plugins.settings.footerNote":
    "{plugin} conserva questi valori nel proprio archivio. I segreti non vengono più mostrati e sono cifrati nei backup.",
  "plugins.settings.defaultSub": "Impostazioni di questo plugin.",
  "plugins.settings.off.title": "Questo plugin è disattivato",
  "plugins.settings.off.body":
    "È possibile compilare subito le impostazioni di {plugin}; le userà una volta attivato.",
  "plugins.settings.secretSet": "Salvato. Digitare per sostituire.",
  "plugins.settings.clearSecret": "Cancella",
  "plugins.settings.none": "Nessuno",
  "plugins.settings.listHint": "Una voce per riga",
  "plugins.settings.missing.title": "Questo plugin non ha impostazioni",
  "plugins.settings.missing.body":
    "Il plugin è stato rimosso, oppure il suo modulo di impostazioni non c’è più.",
  "plugins.settings.error.required": "Questo campo è obbligatorio.",
  "plugins.settings.error.tooLong": "Al massimo {max} caratteri.",
  "plugins.settings.error.pattern": "Non ha il formato previsto.",
  "plugins.settings.error.number": "Inserire un numero.",
  "plugins.settings.error.whole": "Inserire un numero intero.",
  "plugins.settings.error.min": "Almeno {min}.",
  "plugins.settings.error.max": "Al massimo {max}.",
  "plugins.settings.error.items": "Al massimo {max} voci.",
} satisfies Record<keyof typeof plugins, string>;
