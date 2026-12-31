import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const csV2Import = {
  "import2.title": "Import z {client}",
  "import2.sub":
    "Jen nastavení: servery, kategorie, klíče API, složky a několik pojmenovaných nastavení. Fronta, historie, torrenty a skripty se nikdy neimportují.",
  "import2.picker": "Aplikace, ze které importovat",
  "import2.upload.title": "Nastavení {client}",
  "import2.upload.aria": "Nahrát nastavení {client}",
  "import2.fileLabel": "Soubor nastavení {client}",
  "import2.file.sabnzbd": "Vyberte sabnzbd.ini.",
  "import2.file.nzbget":
    "Vyberte nzbget.conf. Jeho kontrolní heslo se nikdy nečte.",
  "import2.file.qbittorrent":
    "Vyberte společně qBittorrent.conf a categories.json nebo jeden zip s oběma.",
  "import2.file.transmission":
    "Vyberte settings.json nebo zip konfigurační složky Transmission.",
  "import2.file.jdownloader":
    "Vyberte soubory JSON ze složky cfg aplikace JDownloader nebo její zip. Šifrované účty se nikdy nedešifrují.",
  "import2.chooseFiles": "Nejprve vyberte soubor.",
  "import2.configOnly":
    "Importuje se jen nastavení. Fronta, částečná stahování, historie, torrenty a skripty se nikdy neimportují.",
  "import2.step.upload": "Nahrát nastavení {client}",
  "import2.counts": "Součty náhledu",
  "import2.status.supported": "Připraveno",
  "import2.status.changed": "Zde se liší",
  "import2.status.unsupported": "Neimportuje se",
  "import2.review.title": "Nastavení nalezená v souboru {client}",
  "import2.review.sub":
    "Vyberte, co importovat. Položky, které se liší od nastavení zde, se importují jen na požádání.",
  "import2.none": "Z tohoto souboru nelze nic importovat.",
  "import2.col.import": "Importovat",
  "import2.col.value": "Hodnota",
  "import2.col.status": "Stav",
  "import2.col.notes": "Poznámky",
  "import2.pick": "Importovat {name}",
  "import2.kind.setting": "Nastavení",
  "import2.kind.schedule": "Plán rychlosti",
  "import2.noLimit": "Bez omezení",
  "import2.setting.speed_usenet": "Limit rychlosti Usenetu",
  "import2.setting.speed_http": "Limit rychlosti webových stahování",
  "import2.setting.active_jobs_http": "Souběžná webová stahování",
  "import2.setting.speed_torrent": "Limit stahování BitTorrentu",
  "import2.setting.speed_torrent_up": "Limit odesílání BitTorrentu",
  "import2.setting.alt_speed_torrent":
    "Alternativní limit stahování BitTorrentu",
  "import2.setting.alt_speed_torrent_up":
    "Alternativní limit odesílání BitTorrentu",
  "import2.setting.seed_ratio": "Cílový poměr sdílení",
  "import2.setting.seed_minutes": "Cílová doba sdílení (minuty)",
  "import2.setting.torrent_port": "Naslouchací port BitTorrentu",
  "import2.replace": "Nahradit nastavení, která se zde liší ({count})",
  "import2.rollbackNote": "Před jakoukoli změnou se uloží kopie pro vrácení.",
  "import2.chooseOther": "Vybrat jiný soubor",
  "import2.apply": "Importovat vybrané ({count})",
  "import2.done": "Import dokončen",
  "import2.action.created": "Přidáno",
  "import2.action.updated": "Nahrazeno",
  "import2.action.skipped": "Přeskočeno",
  "setup2.import.other": "Importovat z jiné aplikace",
} satisfies Record<keyof typeof v2Import, string>;
