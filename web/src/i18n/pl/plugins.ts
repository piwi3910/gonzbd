import type { plugins } from "../en/plugins.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plPlugins = {
  "app.route.plugin": "Wtyczka",
  "settings.panes.group.plugins": "Ustawienia wtyczek",
  "plugins.frame.failed": "Nie udało się załadować strony wtyczki.",
  "plugins.page.loading": "Ładowanie strony wtyczki",
  "plugins.page.eyebrow": "Wtyczka",
  "plugins.page.title": "Strona wtyczki",
  "plugins.page.frameTitle": "{title}, z wtyczki {plugin}",
  "plugins.page.missing.title": "Ta strona wtyczki jest niedostępna",
  "plugins.page.missing.body":
    "Wtyczka jest wyłączona, została usunięta lub nie ma tej strony.",
  "plugins.page.missing.back": "Wróć do przeglądu",
  "plugins.panel.aria": "{title}, z wtyczki {plugin}",
  "plugins.panel.by": "Wtyczka: {plugin}",
  "plugins.settings.what": "ustawienia wtyczki {plugin}",
  "plugins.settings.save": "Zapisz ustawienia",
  "plugins.settings.saved": "Zapisano ustawienia wtyczki",
  "plugins.settings.nothingToSave": "Nic się nie zmieniło",
  "plugins.settings.footerNote":
    "Wtyczka {plugin} przechowuje te wartości we własnym magazynie. Sekrety nie są już nigdy pokazywane i są szyfrowane w kopiach zapasowych.",
  "plugins.settings.defaultSub": "Ustawienia tej wtyczki.",
  "plugins.settings.off.title": "Ta wtyczka jest wyłączona",
  "plugins.settings.off.body":
    "Możesz już teraz wypełnić ustawienia wtyczki {plugin}; zostaną użyte po jej włączeniu.",
  "plugins.settings.secretSet": "Zapisano. Wpisz, aby zastąpić.",
  "plugins.settings.clearSecret": "Wyczyść",
  "plugins.settings.none": "Brak",
  "plugins.settings.listHint": "Jeden wpis w wierszu",
  "plugins.settings.missing.title": "Ta wtyczka nie ma ustawień",
  "plugins.settings.missing.body":
    "Wtyczka została usunięta lub jej formularz ustawień już nie istnieje.",
  "plugins.settings.error.required": "To pole jest wymagane.",
  "plugins.settings.error.tooLong": "Najwyżej {max} znaków.",
  "plugins.settings.error.pattern": "Wartość nie ma oczekiwanego formatu.",
  "plugins.settings.error.number": "Wpisz liczbę.",
  "plugins.settings.error.whole": "Wpisz liczbę całkowitą.",
  "plugins.settings.error.min": "Co najmniej {min}.",
  "plugins.settings.error.max": "Najwyżej {max}.",
  "plugins.settings.error.items": "Najwyżej {max} wpisów.",
} satisfies Record<keyof typeof plugins, string>;
