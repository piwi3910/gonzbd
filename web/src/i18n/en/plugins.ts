// Messages of the plugin interface (GONZBD-198): the pages and panels of plugins and the settings forms they declare. Keys: plugins.<area>.<name>.
export const plugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Plugin settings",

  "plugins.frame.failed": "The plugin's page could not be loaded.",
  "plugins.page.loading": "Loading the plugin page",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Plugin page",
  "plugins.page.frameTitle": "{title}, from the plugin {plugin}",
  "plugins.page.missing.title": "This plugin page is not available",
  "plugins.page.missing.body":
    "The plugin is switched off, was removed, or does not have this page.",
  "plugins.page.missing.back": "Back to the dashboard",
  "plugins.panel.aria": "{title}, from the plugin {plugin}",
  "plugins.panel.by": "Plugin: {plugin}",

  "plugins.settings.what": "the settings of {plugin}",
  "plugins.settings.save": "Save settings",
  "plugins.settings.saved": "Plugin settings saved",
  "plugins.settings.nothingToSave": "Nothing changed",
  "plugins.settings.footerNote":
    "{plugin} keeps these values in its own storage. Secrets are never shown again and are sealed in backups.",
  "plugins.settings.defaultSub": "Settings of this plugin.",
  "plugins.settings.off.title": "This plugin is switched off",
  "plugins.settings.off.body":
    "You can fill in the settings of {plugin} now; it uses them once it is switched on.",
  "plugins.settings.secretSet": "Saved. Type to replace.",
  "plugins.settings.clearSecret": "Clear",
  "plugins.settings.none": "None",
  "plugins.settings.listHint": "One entry per line",
  "plugins.settings.missing.title": "This plugin has no settings",
  "plugins.settings.missing.body":
    "The plugin was removed, or its settings form is gone.",
  "plugins.settings.error.required": "This field is required.",
  "plugins.settings.error.tooLong": "At most {max} characters.",
  "plugins.settings.error.pattern": "This does not have the expected form.",
  "plugins.settings.error.number": "Enter a number.",
  "plugins.settings.error.whole": "Enter a whole number.",
  "plugins.settings.error.min": "At least {min}.",
  "plugins.settings.error.max": "At most {max}.",
  "plugins.settings.error.items": "At most {max} entries.",
} as const;
