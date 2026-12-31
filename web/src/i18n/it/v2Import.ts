import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const itV2Import = {
  "import2.title": "Importa da {client}",
  "import2.sub":
    "Solo impostazioni: server, categorie, chiavi API, cartelle e alcune impostazioni con nome. Coda, cronologia, torrent e script non vengono mai importati.",
  "import2.picker": "App da cui importare",
  "import2.upload.title": "Impostazioni di {client}",
  "import2.upload.aria": "Carica le impostazioni di {client}",
  "import2.fileLabel": "File delle impostazioni di {client}",
  "import2.file.sabnzbd": "Scegli sabnzbd.ini.",
  "import2.file.nzbget":
    "Scegli nzbget.conf. La sua password di controllo non viene mai letta.",
  "import2.file.qbittorrent":
    "Scegli insieme qBittorrent.conf e categories.json, oppure uno zip che li contiene.",
  "import2.file.transmission":
    "Scegli settings.json, oppure uno zip della cartella di configurazione di Transmission.",
  "import2.file.jdownloader":
    "Scegli i file JSON della cartella cfg di JDownloader, oppure uno zip. Gli account cifrati non vengono mai decifrati.",
  "import2.chooseFiles": "Scegli prima un file.",
  "import2.configOnly":
    "Si importano solo le impostazioni. Coda, download parziali, cronologia, torrent e script non vengono mai importati.",
  "import2.step.upload": "Carica le impostazioni di {client}",
  "import2.counts": "Totali dell'anteprima",
  "import2.status.supported": "Pronto",
  "import2.status.changed": "Differisce qui",
  "import2.status.unsupported": "Non importato",
  "import2.review.title": "Impostazioni trovate nel file di {client}",
  "import2.review.sub":
    "Scegli cosa importare. Gli elementi che differiscono da quanto impostato qui si importano solo se lo chiedi.",
  "import2.none": "Nulla in questo file può essere importato.",
  "import2.col.import": "Importa",
  "import2.col.value": "Valore",
  "import2.col.status": "Stato",
  "import2.col.notes": "Note",
  "import2.pick": "Importa {name}",
  "import2.kind.setting": "Impostazione",
  "import2.kind.schedule": "Pianificazione velocità",
  "import2.noLimit": "Nessun limite",
  "import2.setting.speed_usenet": "Limite di velocità Usenet",
  "import2.setting.speed_http": "Limite di velocità dei download web",
  "import2.setting.active_jobs_http": "Download web contemporanei",
  "import2.setting.speed_torrent": "Limite di download BitTorrent",
  "import2.setting.speed_torrent_up": "Limite di upload BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Limite alternativo di download BitTorrent",
  "import2.setting.alt_speed_torrent_up":
    "Limite alternativo di upload BitTorrent",
  "import2.setting.seed_ratio": "Rapporto di condivisione da raggiungere",
  "import2.setting.seed_minutes":
    "Tempo di condivisione da raggiungere (minuti)",
  "import2.setting.torrent_port": "Porta di ascolto BitTorrent",
  "import2.replace":
    "Sostituisci le impostazioni di qui che differiscono ({count})",
  "import2.rollbackNote":
    "Prima di ogni modifica viene salvata una copia per il ripristino.",
  "import2.chooseOther": "Scegli un altro file",
  "import2.apply": "Importa la selezione ({count})",
  "import2.done": "Importazione terminata",
  "import2.action.created": "Aggiunto",
  "import2.action.updated": "Sostituito",
  "import2.action.skipped": "Saltato",
  "setup2.import.other": "Importa da un'altra app",
} satisfies Record<keyof typeof v2Import, string>;
