import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const deV2Users = {
  "v2users.plugins.network.granted":
    "Netzwerkzugriff ist für {count, plural, one {# Host} other {# Hosts}} freigegeben.",
  "v2users.plugins.network.none": "Kein Netzwerkzugriff freigegeben.",
  "v2users.plugins.unsigned.on": "Unsignierte Plugins sind erlaubt",
  "v2users.plugins.unsigned.off": "Unsignierte Plugins werden abgelehnt",
  "v2users.plugins.policy.title": "Plugin-Richtlinie",
  "v2users.plugins.policy.sub":
    "Plugins laufen in einer Sandbox und nur mit den Berechtigungen, die Sie freigegeben haben",
  "v2users.import.title": "Aus einer anderen App importieren",
  "v2users.import.sub":
    "Nur Einstellungen: Server, Schlüssel, Kategorien und Ordner. Warteschlange, unvollständige Downloads und Verlauf werden nie importiert.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf und categories.json: Kategorien, Speicherpfade, Geschwindigkeits- und Seeding-Limits",
  "v2users.import.nzbget":
    "nzbget.conf: Server, Kategorien, Ordner und Geschwindigkeitslimit",
  "v2users.import.transmission":
    "settings.json: Ordner, Geschwindigkeitslimits und der Zeitplan für alternative Geschwindigkeiten",
  "v2users.import.jdownloader":
    "Der cfg-Ordner: Download-Ordner, Geschwindigkeitslimit und gleichzeitige Downloads",
  "v2users.import.go": "Importieren",
  "v2users.import.goAria": "Aus {client} importieren",
} satisfies Record<keyof typeof v2Users, string>;
