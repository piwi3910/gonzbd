import type { remote } from "../en/remote.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csRemote = {
  "settings.remoteSources.title": "Vzdálené zdroje",
  "settings.remoteSources.description":
    "Servery, ze kterých se soubory a složky stahují přes FTP, FTPS, SFTP, WebDAV nebo S3. Jejich přihlašovací údaje se zde zobrazují maskované, což není šifrování, a v zálohách jsou zapečetěné.",
  "settings.remoteSources.add": "Přidat zdroj",
  "settings.remoteSources.empty": "Zatím žádný vzdálený zdroj.",
  "settings.remoteSources.what": "vzdálené zdroje",
  "settings.remoteSources.col.source": "Zdroj",
  "settings.remoteSources.col.type": "Typ",
  "settings.remoteSources.col.actions": "Akce",
  "settings.remoteSources.edit": "Upravit {name}",
  "settings.remoteSources.remove": "Odebrat {name}",
  "settings.remoteSources.removeTitle": "Odebrat {name}?",
  "settings.remoteSources.removeBody":
    "Zdroj se zapomene i s tím, co si pamatovala jeho sledovaná složka. Na serveru se ničeho nedotkne. Stahování, která ho používají, selžou, dokud nebude přidán znovu.",
  "settings.remoteSources.removeButton": "Odebrat zdroj",
  "settings.remoteSources.removed": "Vzdálený zdroj odebrán",
  "settings.remoteSources.couldNotRemove": "Zdroj se nepodařilo odebrat",
  "settings.remoteSources.addTitle": "Přidat vzdálený zdroj",
  "settings.remoteSources.editTitle": "Upravit vzdálený zdroj · {name}",
  "settings.remoteSources.added": "Vzdálený zdroj přidán",
  "settings.remoteSources.saved": "Vzdálený zdroj uložen",
  "settings.remoteSources.couldNotSave": "Vzdálený zdroj se nepodařilo uložit",
  "settings.remoteSources.err.name": "Zadejte zdroji název.",
  "settings.remoteSources.root": "Počáteční složka",
  "settings.remoteSources.root.hint":
    "Cesty stahování začínají tady. Prázdné je přihlašovací složka.",
  "settings.remoteSources.prefix.hint":
    "Cesty stahování začínají pod tímto prefixem klíče.",
  "settings.remoteSources.parallel": "Paralelní přenosy",
  "settings.remoteSources.parallel.hint":
    "Otevřené k tomuto serveru současně, napříč všemi stahováními (1 až 8).",
  "settings.remoteSources.parallel.error": "Zadejte celé číslo od 1 do 8.",
  "settings.remoteSources.watch.enable": "Sledovat složku",
  "settings.remoteSources.watch.enable.hint":
    "Každá nová položka ve složce se stane stahováním. Položka se vezme, když se její velikost a čas při dvou kontrolách po sobě shodovaly, takže soubor, který se ještě zapisuje, zůstane na pokoji.",
  "settings.remoteSources.watch.path": "Sledovaná složka",
  "settings.remoteSources.watch.path.hint":
    "Vzhledem k počáteční složce. Prázdné je samotná počáteční složka.",
  "settings.remoteSources.watch.category": "Kategorie",
  "settings.remoteSources.watch.interval": "Kontrolovat každých (sekund)",
  "settings.remoteSources.watch.interval.error":
    "Zadejte celé číslo od 10 do 86400.",
  "settings.remoteSources.watch.delete":
    "Smazat vzdálenou kopii po zveřejnění stahování",
  "settings.remoteSources.watch.delete.hint":
    "Ve výchozím stavu vypnuto. Maže jen soubory tohoto stahování na serveru, až po zveřejnění výsledku a jen dokud jsou beze změny. Složky zůstanou na místě.",
  "settings.remoteSources.watch.error": "Poslední kontrola selhala: {error}",
  "settings.remoteSources.step.list": "Vypsat počáteční složku",
  "settings.remoteSources.step.watch": "Vypsat sledovanou složku",
  "settings.remoteSources.works": "Zdroj je dostupný.",
  "settings.remoteSources.limit.title": "Stahování vzdálených souborů",
  "settings.remoteSources.limit.description":
    "Soubory ze vzdálených zdrojů se stahují několika přenosy najednou na zdroj. Platí pro ně i globální omezení rychlosti.",
  "settings.remoteSources.limit.save": "Uložit omezení rychlosti",
  "settings.remoteSources.limit.saved":
    "Omezení rychlosti vzdálených souborů uloženo",
  "add.tabs.remote": "Vzdálené",
  "add.remote.source": "Vzdálený zdroj",
  "add.remote.path": "Cesta",
  "add.remote.path.hint":
    "Soubor nebo složka vzhledem k počáteční složce zdroje. Prázdné je vše.",
  "add.remote.add": "Přidat do seznamu",
  "add.remote.none":
    "Zatím žádný vzdálený zdroj. Přidejte ho v Nastavení, Stahování a pak ho vyberte tady.",
  "add.remote.loading": "Načítání vzdálených zdrojů…",
  "add.remote.loadFailed": "Vzdálené zdroje se nepodařilo načíst",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "vše",
} satisfies Record<keyof typeof remote, string>;
