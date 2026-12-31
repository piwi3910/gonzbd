import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const svV2Import = {
  "import2.title": "Importera från {client}",
  "import2.sub":
    "Bara inställningar: servrar, kategorier, API-nycklar, mappar och några namngivna inställningar. Kön, historiken, torrents och skript importeras aldrig.",
  "import2.picker": "App att importera från",
  "import2.upload.title": "Inställningar från {client}",
  "import2.upload.aria": "Ladda upp inställningarna från {client}",
  "import2.fileLabel": "Inställningsfil från {client}",
  "import2.file.sabnzbd": "Välj sabnzbd.ini.",
  "import2.file.nzbget":
    "Välj nzbget.conf. Dess kontrolllösenord läses aldrig.",
  "import2.file.qbittorrent":
    "Välj qBittorrent.conf och categories.json tillsammans, eller en zip med båda.",
  "import2.file.transmission":
    "Välj settings.json, eller en zip av Transmissions konfigurationsmapp.",
  "import2.file.jdownloader":
    "Välj JSON-filerna i JDownloaders cfg-mapp, eller en zip av den. Krypterade konton dekrypteras aldrig.",
  "import2.chooseFiles": "Välj en fil först.",
  "import2.configOnly":
    "Bara inställningar importeras. Kön, delvisa nedladdningar, historiken, torrents och skript importeras aldrig.",
  "import2.step.upload": "Ladda upp inställningar från {client}",
  "import2.counts": "Summor i förhandsgranskningen",
  "import2.status.supported": "Redo",
  "import2.status.changed": "Skiljer sig här",
  "import2.status.unsupported": "Importeras inte",
  "import2.review.title": "Inställningar i filen från {client}",
  "import2.review.sub":
    "Välj vad som importeras. Poster som skiljer sig från det som är inställt här importeras bara om du ber om det.",
  "import2.none": "Inget i den här filen kan importeras.",
  "import2.col.import": "Importera",
  "import2.col.value": "Värde",
  "import2.col.status": "Status",
  "import2.col.notes": "Anteckningar",
  "import2.pick": "Importera {name}",
  "import2.kind.setting": "Inställning",
  "import2.kind.schedule": "Hastighetsschema",
  "import2.noLimit": "Ingen gräns",
  "import2.setting.speed_usenet": "Hastighetsgräns för Usenet",
  "import2.setting.speed_http": "Hastighetsgräns för webbnedladdningar",
  "import2.setting.active_jobs_http": "Webbnedladdningar samtidigt",
  "import2.setting.speed_torrent": "BitTorrent-nedladdningsgräns",
  "import2.setting.speed_torrent_up": "BitTorrent-uppladdningsgräns",
  "import2.setting.alt_speed_torrent":
    "Alternativ BitTorrent-nedladdningsgräns",
  "import2.setting.alt_speed_torrent_up":
    "Alternativ BitTorrent-uppladdningsgräns",
  "import2.setting.seed_ratio": "Mål för delningskvot",
  "import2.setting.seed_minutes": "Mål för delningstid (minuter)",
  "import2.setting.torrent_port": "BitTorrent-lyssningsport",
  "import2.replace": "Ersätt inställningarna här som skiljer sig ({count})",
  "import2.rollbackNote":
    "En kopia för återställning sparas innan något ändras.",
  "import2.chooseOther": "Välj en annan fil",
  "import2.apply": "Importera de {count} valda",
  "import2.done": "Importen är klar",
  "import2.action.created": "Tillagd",
  "import2.action.updated": "Ersatt",
  "import2.action.skipped": "Hoppades över",
  "setup2.import.other": "Importera från en annan app",
} satisfies Record<keyof typeof v2Import, string>;
