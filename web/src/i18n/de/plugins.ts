import type { plugins } from "../en/plugins.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const dePlugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Plugin-Einstellungen",
  "plugins.frame.failed": "Die Seite des Plugins konnte nicht geladen werden.",
  "plugins.page.loading": "Die Plugin-Seite wird geladen",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Plugin-Seite",
  "plugins.page.frameTitle": "{title}, vom Plugin {plugin}",
  "plugins.page.missing.title": "Diese Plugin-Seite ist nicht verfügbar",
  "plugins.page.missing.body":
    "Das Plugin ist ausgeschaltet, wurde entfernt oder hat diese Seite nicht.",
  "plugins.page.missing.back": "Zurück zum Dashboard",
  "plugins.panel.aria": "{title}, vom Plugin {plugin}",
  "plugins.panel.by": "Plugin: {plugin}",
  "plugins.settings.what": "die Einstellungen von {plugin}",
  "plugins.settings.save": "Einstellungen speichern",
  "plugins.settings.saved": "Plugin-Einstellungen gespeichert",
  "plugins.settings.nothingToSave": "Nichts geändert",
  "plugins.settings.footerNote":
    "{plugin} speichert diese Werte in seinem eigenen Speicher. Geheimnisse werden nie wieder angezeigt und in Sicherungen versiegelt.",
  "plugins.settings.defaultSub": "Einstellungen dieses Plugins.",
  "plugins.settings.off.title": "Dieses Plugin ist ausgeschaltet",
  "plugins.settings.off.body":
    "Sie können die Einstellungen von {plugin} schon jetzt ausfüllen; sie werden verwendet, sobald es eingeschaltet ist.",
  "plugins.settings.secretSet": "Gespeichert. Tippen zum Ersetzen.",
  "plugins.settings.clearSecret": "Löschen",
  "plugins.settings.none": "Keine",
  "plugins.settings.listHint": "Ein Eintrag pro Zeile",
  "plugins.settings.missing.title": "Dieses Plugin hat keine Einstellungen",
  "plugins.settings.missing.body":
    "Das Plugin wurde entfernt, oder sein Einstellungsformular ist weg.",
  "plugins.settings.error.required": "Dieses Feld ist erforderlich.",
  "plugins.settings.error.tooLong": "Höchstens {max} Zeichen.",
  "plugins.settings.error.pattern": "Das hat nicht die erwartete Form.",
  "plugins.settings.error.number": "Geben Sie eine Zahl ein.",
  "plugins.settings.error.whole": "Geben Sie eine ganze Zahl ein.",
  "plugins.settings.error.min": "Mindestens {min}.",
  "plugins.settings.error.max": "Höchstens {max}.",
  "plugins.settings.error.items": "Höchstens {max} Einträge.",
} satisfies Record<keyof typeof plugins, string>;
