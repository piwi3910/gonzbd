import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const svV2Users = {
  "v2users.plugins.network.granted":
    "Nätverksåtkomst är beviljad för {count, plural, one {# värd} other {# värdar}}.",
  "v2users.plugins.network.none": "Ingen nätverksåtkomst beviljad.",
  "v2users.plugins.unsigned.on": "Osignerade insticksmoduler är tillåtna",
  "v2users.plugins.unsigned.off": "Osignerade insticksmoduler avvisas",
  "v2users.plugins.policy.title": "Policy för insticksmoduler",
  "v2users.plugins.policy.sub":
    "Insticksmoduler körs isolerat och bara med de behörigheter du har godkänt",
  "v2users.import.title": "Importera från en annan app",
  "v2users.import.sub":
    "Endast inställningar: servrar, nycklar, kategorier och mappar. Kön, delvisa nedladdningar och historiken importeras aldrig.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf och categories.json: kategorier, sparsökvägar, hastighets- och seedgränser",
  "v2users.import.nzbget":
    "nzbget.conf: servrar, kategorier, mappar och hastighetsgräns",
  "v2users.import.transmission":
    "settings.json: mappar, hastighetsgränser och schemat för alternativ hastighet",
  "v2users.import.jdownloader":
    "Mappen cfg: nedladdningsmapp, hastighetsgräns och samtidiga nedladdningar",
  "v2users.import.go": "Importera",
  "v2users.import.goAria": "Importera från {client}",
} satisfies Record<keyof typeof v2Users, string>;
