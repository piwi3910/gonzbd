import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const deV2Import = {
  "import2.title": "Import aus {client}",
  "import2.sub":
    "Nur Einstellungen: Server, Kategorien, API-Schlüssel, Ordner und einige benannte Einstellungen. Warteschlange, Verlauf, Torrents und Skripte werden nie importiert.",
  "import2.picker": "App, aus der importiert wird",
  "import2.upload.title": "Einstellungen von {client}",
  "import2.upload.aria": "Einstellungen von {client} hochladen",
  "import2.fileLabel": "Einstellungsdatei von {client}",
  "import2.file.sabnzbd": "Wähle sabnzbd.ini.",
  "import2.file.nzbget":
    "Wähle nzbget.conf. Das Kontrollpasswort wird nie gelesen.",
  "import2.file.qbittorrent":
    "Wähle qBittorrent.conf und categories.json zusammen oder ein ZIP, das beide enthält.",
  "import2.file.transmission":
    "Wähle settings.json oder ein ZIP des Transmission-Konfigurationsordners.",
  "import2.file.jdownloader":
    "Wähle die JSON-Dateien des JDownloader-Ordners cfg oder ein ZIP davon. Verschlüsselte Konten werden nie entschlüsselt.",
  "import2.chooseFiles": "Wähle zuerst eine Datei.",
  "import2.configOnly":
    "Es werden nur Einstellungen importiert. Warteschlange, Teil-Downloads, Verlauf, Torrents und Skripte werden nie importiert.",
  "import2.step.upload": "{client}-Einstellungen hochladen",
  "import2.counts": "Summen der Vorschau",
  "import2.status.supported": "Bereit",
  "import2.status.changed": "Weicht hier ab",
  "import2.status.unsupported": "Nicht importiert",
  "import2.review.title": "Einstellungen in der {client}-Datei",
  "import2.review.sub":
    "Wähle, was importiert wird. Einträge, die von den hiesigen Einstellungen abweichen, werden nur auf Wunsch importiert.",
  "import2.none": "Aus dieser Datei lässt sich nichts importieren.",
  "import2.col.import": "Import",
  "import2.col.value": "Wert",
  "import2.col.status": "Status",
  "import2.col.notes": "Hinweise",
  "import2.pick": "{name} importieren",
  "import2.kind.setting": "Einstellung",
  "import2.kind.schedule": "Geschwindigkeitsplan",
  "import2.noLimit": "Kein Limit",
  "import2.setting.speed_usenet": "Geschwindigkeitslimit für Usenet",
  "import2.setting.speed_http": "Geschwindigkeitslimit für Web-Downloads",
  "import2.setting.active_jobs_http": "Gleichzeitige Web-Downloads",
  "import2.setting.speed_torrent": "BitTorrent-Downloadlimit",
  "import2.setting.speed_torrent_up": "BitTorrent-Uploadlimit",
  "import2.setting.alt_speed_torrent": "Alternatives BitTorrent-Downloadlimit",
  "import2.setting.alt_speed_torrent_up": "Alternatives BitTorrent-Uploadlimit",
  "import2.setting.seed_ratio": "Ziel-Ratio beim Seeden",
  "import2.setting.seed_minutes": "Ziel-Zeit beim Seeden (Minuten)",
  "import2.setting.torrent_port": "BitTorrent-Listening-Port",
  "import2.replace": "Hier abweichende Einstellungen ersetzen ({count})",
  "import2.rollbackNote":
    "Vor jeder Änderung wird eine Kopie zum Zurücksetzen gespeichert.",
  "import2.chooseOther": "Andere Datei wählen",
  "import2.apply": "{count} Ausgewählte importieren",
  "import2.done": "Import abgeschlossen",
  "import2.action.created": "Hinzugefügt",
  "import2.action.updated": "Ersetzt",
  "import2.action.skipped": "Übersprungen",
  "setup2.import.other": "Aus einer anderen App importieren",
} satisfies Record<keyof typeof v2Import, string>;
