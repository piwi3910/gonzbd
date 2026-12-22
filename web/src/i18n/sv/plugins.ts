import type { plugins } from "../en/plugins.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svPlugins = {
  "app.route.plugin": "Tillägg",
  "settings.panes.group.plugins": "Tilläggsinställningar",
  "plugins.frame.failed": "Tilläggets sida kunde inte läsas in.",
  "plugins.page.loading": "Läser in tilläggssidan",
  "plugins.page.eyebrow": "Tillägg",
  "plugins.page.title": "Tilläggssida",
  "plugins.page.frameTitle": "{title}, från tillägget {plugin}",
  "plugins.page.missing.title": "Den här tilläggssidan är inte tillgänglig",
  "plugins.page.missing.body":
    "Tillägget är avstängt, har tagits bort eller har inte den här sidan.",
  "plugins.page.missing.back": "Tillbaka till översikten",
  "plugins.panel.aria": "{title}, från tillägget {plugin}",
  "plugins.panel.by": "Tillägg: {plugin}",
  "plugins.settings.what": "inställningarna för {plugin}",
  "plugins.settings.save": "Spara inställningar",
  "plugins.settings.saved": "Tilläggsinställningarna sparades",
  "plugins.settings.nothingToSave": "Inget har ändrats",
  "plugins.settings.footerNote":
    "{plugin} sparar de här värdena i sin egen lagring. Hemligheter visas aldrig igen och förseglas i säkerhetskopior.",
  "plugins.settings.defaultSub": "Inställningar för det här tillägget.",
  "plugins.settings.off.title": "Det här tillägget är avstängt",
  "plugins.settings.off.body":
    "Du kan fylla i inställningarna för {plugin} nu; de används när tillägget slås på.",
  "plugins.settings.secretSet": "Sparad. Skriv för att ersätta.",
  "plugins.settings.clearSecret": "Rensa",
  "plugins.settings.none": "Ingen",
  "plugins.settings.listHint": "En post per rad",
  "plugins.settings.missing.title": "Det här tillägget har inga inställningar",
  "plugins.settings.missing.body":
    "Tillägget har tagits bort, eller så finns dess inställningsformulär inte kvar.",
  "plugins.settings.error.required": "Det här fältet är obligatoriskt.",
  "plugins.settings.error.tooLong": "Högst {max} tecken.",
  "plugins.settings.error.pattern": "Det här har inte den förväntade formen.",
  "plugins.settings.error.number": "Ange ett tal.",
  "plugins.settings.error.whole": "Ange ett heltal.",
  "plugins.settings.error.min": "Minst {min}.",
  "plugins.settings.error.max": "Högst {max}.",
  "plugins.settings.error.items": "Högst {max} poster.",
} satisfies Record<keyof typeof plugins, string>;
