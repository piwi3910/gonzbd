import type { plugins } from "../en/plugins.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csPlugins = {
  "app.route.plugin": "Zásuvný modul",
  "settings.panes.group.plugins": "Nastavení zásuvných modulů",
  "plugins.frame.failed": "Stránku zásuvného modulu se nepodařilo načíst.",
  "plugins.page.loading": "Načítání stránky zásuvného modulu",
  "plugins.page.eyebrow": "Zásuvný modul",
  "plugins.page.title": "Stránka zásuvného modulu",
  "plugins.page.frameTitle": "{title}, ze zásuvného modulu {plugin}",
  "plugins.page.missing.title":
    "Tato stránka zásuvného modulu není k dispozici",
  "plugins.page.missing.body":
    "Zásuvný modul je vypnutý, byl odebrán, nebo tuto stránku nemá.",
  "plugins.page.missing.back": "Zpět na přehled",
  "plugins.panel.aria": "{title}, ze zásuvného modulu {plugin}",
  "plugins.panel.by": "Zásuvný modul: {plugin}",
  "plugins.settings.what": "nastavení modulu {plugin}",
  "plugins.settings.save": "Uložit nastavení",
  "plugins.settings.saved": "Nastavení zásuvného modulu uloženo",
  "plugins.settings.nothingToSave": "Nic se nezměnilo",
  "plugins.settings.footerNote":
    "{plugin} uchovává tyto hodnoty ve vlastním úložišti. Tajné údaje se už nikdy nezobrazí a v zálohách jsou zapečetěny.",
  "plugins.settings.defaultSub": "Nastavení tohoto zásuvného modulu.",
  "plugins.settings.off.title": "Tento zásuvný modul je vypnutý",
  "plugins.settings.off.body":
    "Nastavení modulu {plugin} můžete vyplnit už nyní; použije se, jakmile bude zapnut.",
  "plugins.settings.secretSet": "Uloženo. Pro nahrazení pište.",
  "plugins.settings.clearSecret": "Vymazat",
  "plugins.settings.none": "Žádné",
  "plugins.settings.listHint": "Jedna položka na řádek",
  "plugins.settings.missing.title": "Tento zásuvný modul nemá nastavení",
  "plugins.settings.missing.body":
    "Zásuvný modul byl odebrán, nebo jeho formulář nastavení zmizel.",
  "plugins.settings.error.required": "Toto pole je povinné.",
  "plugins.settings.error.tooLong": "Nejvýše {max} znaků.",
  "plugins.settings.error.pattern": "Hodnota nemá očekávaný tvar.",
  "plugins.settings.error.number": "Zadejte číslo.",
  "plugins.settings.error.whole": "Zadejte celé číslo.",
  "plugins.settings.error.min": "Nejméně {min}.",
  "plugins.settings.error.max": "Nejvýše {max}.",
  "plugins.settings.error.items": "Nejvýše {max} položek.",
} satisfies Record<keyof typeof plugins, string>;
