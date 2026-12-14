import type { plugins } from "../en/plugins.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlPlugins = {
  "app.route.plugin": "Plug-in",
  "settings.panes.group.plugins": "Plug-in-instellingen",

  "plugins.frame.failed": "De pagina van de plug-in kon niet worden geladen.",
  "plugins.page.loading": "Plug-in-pagina laden",
  "plugins.page.eyebrow": "Plug-in",
  "plugins.page.title": "Plug-in-pagina",
  "plugins.page.frameTitle": "{title}, van de plug-in {plugin}",
  "plugins.page.missing.title": "Deze plug-in-pagina is niet beschikbaar",
  "plugins.page.missing.body":
    "De plug-in staat uit, is verwijderd of heeft deze pagina niet.",
  "plugins.page.missing.back": "Terug naar het dashboard",
  "plugins.panel.aria": "{title}, van de plug-in {plugin}",
  "plugins.panel.by": "Plug-in: {plugin}",

  "plugins.settings.what": "de instellingen van {plugin}",
  "plugins.settings.save": "Instellingen opslaan",
  "plugins.settings.saved": "Plug-in-instellingen opgeslagen",
  "plugins.settings.nothingToSave": "Er is niets gewijzigd",
  "plugins.settings.footerNote":
    "{plugin} bewaart deze waarden in een eigen opslag. Geheimen worden nooit meer getoond en zijn verzegeld in back-ups.",
  "plugins.settings.defaultSub": "Instellingen van deze plug-in.",
  "plugins.settings.off.title": "Deze plug-in staat uit",
  "plugins.settings.off.body":
    "Je kunt de instellingen van {plugin} nu al invullen; de plug-in gebruikt ze zodra hij aan staat.",
  "plugins.settings.secretSet": "Opgeslagen. Typ om te vervangen.",
  "plugins.settings.clearSecret": "Wissen",
  "plugins.settings.none": "Geen",
  "plugins.settings.listHint": "Eén item per regel",
  "plugins.settings.missing.title": "Deze plug-in heeft geen instellingen",
  "plugins.settings.missing.body":
    "De plug-in is verwijderd of het instellingenformulier bestaat niet meer.",
  "plugins.settings.error.required": "Dit veld is verplicht.",
  "plugins.settings.error.tooLong": "Maximaal {max} tekens.",
  "plugins.settings.error.pattern": "Dit heeft niet de verwachte vorm.",
  "plugins.settings.error.number": "Voer een getal in.",
  "plugins.settings.error.whole": "Voer een geheel getal in.",
  "plugins.settings.error.min": "Minimaal {min}.",
  "plugins.settings.error.max": "Maximaal {max}.",
  "plugins.settings.error.items": "Maximaal {max} items.",
} satisfies Record<keyof typeof plugins, string>;
