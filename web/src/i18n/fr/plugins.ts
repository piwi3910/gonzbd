import type { plugins } from "../en/plugins.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frPlugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Paramètres des plugins",
  "plugins.frame.failed": "La page du plugin n'a pas pu être chargée.",
  "plugins.page.loading": "Chargement de la page du plugin",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Page du plugin",
  "plugins.page.frameTitle": "{title}, du plugin {plugin}",
  "plugins.page.missing.title": "Cette page de plugin n'est pas disponible",
  "plugins.page.missing.body":
    "Le plugin est désactivé, a été supprimé ou ne possède pas cette page.",
  "plugins.page.missing.back": "Retour à la vue d'ensemble",
  "plugins.panel.aria": "{title}, du plugin {plugin}",
  "plugins.panel.by": "Plugin : {plugin}",
  "plugins.settings.what": "les paramètres de {plugin}",
  "plugins.settings.save": "Enregistrer les paramètres",
  "plugins.settings.saved": "Paramètres du plugin enregistrés",
  "plugins.settings.nothingToSave": "Rien n'a changé",
  "plugins.settings.footerNote":
    "{plugin} conserve ces valeurs dans son propre stockage. Les secrets ne sont jamais réaffichés et sont scellés dans les sauvegardes.",
  "plugins.settings.defaultSub": "Paramètres de ce plugin.",
  "plugins.settings.off.title": "Ce plugin est désactivé",
  "plugins.settings.off.body":
    "Vous pouvez renseigner dès maintenant les paramètres de {plugin} ; il les utilisera une fois activé.",
  "plugins.settings.secretSet": "Enregistré. Saisissez pour remplacer.",
  "plugins.settings.clearSecret": "Effacer",
  "plugins.settings.none": "Aucun",
  "plugins.settings.listHint": "Une entrée par ligne",
  "plugins.settings.missing.title": "Ce plugin n'a aucun paramètre",
  "plugins.settings.missing.body":
    "Le plugin a été supprimé ou son formulaire de paramètres a disparu.",
  "plugins.settings.error.required": "Ce champ est obligatoire.",
  "plugins.settings.error.tooLong": "{max} caractères au maximum.",
  "plugins.settings.error.pattern": "Le format attendu n'est pas respecté.",
  "plugins.settings.error.number": "Saisissez un nombre.",
  "plugins.settings.error.whole": "Saisissez un nombre entier.",
  "plugins.settings.error.min": "{min} au minimum.",
  "plugins.settings.error.max": "{max} au maximum.",
  "plugins.settings.error.items": "{max} entrées au maximum.",
} satisfies Record<keyof typeof plugins, string>;
