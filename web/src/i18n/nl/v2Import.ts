import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const nlV2Import = {
  "import2.title": "Importeren uit {client}",
  "import2.sub":
    "Alleen instellingen: servers, categorieën, API-sleutels, mappen en enkele benoemde instellingen. De wachtrij, geschiedenis, torrents en scripts worden nooit geïmporteerd.",
  "import2.picker": "App om uit te importeren",
  "import2.upload.title": "Instellingen van {client}",
  "import2.upload.aria": "Instellingen van {client} uploaden",
  "import2.fileLabel": "Instellingenbestand van {client}",
  "import2.file.sabnzbd": "Kies sabnzbd.ini.",
  "import2.file.nzbget":
    "Kies nzbget.conf. Het controlewachtwoord wordt nooit gelezen.",
  "import2.file.qbittorrent":
    "Kies qBittorrent.conf en categories.json samen, of één zip met beide.",
  "import2.file.transmission":
    "Kies settings.json, of een zip van de configuratiemap van Transmission.",
  "import2.file.jdownloader":
    "Kies de JSON-bestanden uit de cfg-map van JDownloader, of een zip ervan. Versleutelde accounts worden nooit ontsleuteld.",
  "import2.chooseFiles": "Kies eerst een bestand.",
  "import2.configOnly":
    "Alleen instellingen worden geïmporteerd. De wachtrij, gedeeltelijke downloads, geschiedenis, torrents en scripts nooit.",
  "import2.step.upload": "Instellingen van {client} uploaden",
  "import2.counts": "Totalen van het voorbeeld",
  "import2.status.supported": "Klaar",
  "import2.status.changed": "Wijkt hier af",
  "import2.status.unsupported": "Niet geïmporteerd",
  "import2.review.title": "Instellingen in het bestand van {client}",
  "import2.review.sub":
    "Kies wat je importeert. Items die afwijken van wat hier is ingesteld, worden alleen op verzoek geïmporteerd.",
  "import2.none": "Niets in dit bestand kan worden geïmporteerd.",
  "import2.col.import": "Importeren",
  "import2.col.value": "Waarde",
  "import2.col.status": "Status",
  "import2.col.notes": "Opmerkingen",
  "import2.pick": "{name} importeren",
  "import2.kind.setting": "Instelling",
  "import2.kind.schedule": "Snelheidsschema",
  "import2.noLimit": "Geen limiet",
  "import2.setting.speed_usenet": "Snelheidslimiet voor Usenet",
  "import2.setting.speed_http": "Snelheidslimiet voor webdownloads",
  "import2.setting.active_jobs_http": "Webdownloads tegelijk",
  "import2.setting.speed_torrent": "BitTorrent-downloadlimiet",
  "import2.setting.speed_torrent_up": "BitTorrent-uploadlimiet",
  "import2.setting.alt_speed_torrent": "Alternatieve BitTorrent-downloadlimiet",
  "import2.setting.alt_speed_torrent_up":
    "Alternatieve BitTorrent-uploadlimiet",
  "import2.setting.seed_ratio": "Doel voor deelratio",
  "import2.setting.seed_minutes": "Doel voor deeltijd (minuten)",
  "import2.setting.torrent_port": "BitTorrent-luisterpoort",
  "import2.replace": "Instellingen vervangen die hier afwijken ({count})",
  "import2.rollbackNote":
    "Voor elke wijziging wordt een kopie voor terugdraaien bewaard.",
  "import2.chooseOther": "Kies een ander bestand",
  "import2.apply": "{count} geselecteerde importeren",
  "import2.done": "Import voltooid",
  "import2.action.created": "Toegevoegd",
  "import2.action.updated": "Vervangen",
  "import2.action.skipped": "Overgeslagen",
  "setup2.import.other": "Importeren uit een andere app",
} satisfies Record<keyof typeof v2Import, string>;
