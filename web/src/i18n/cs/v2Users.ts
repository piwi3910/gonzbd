import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const csV2Users = {
  "v2users.plugins.network.granted":
    "Přístup k síti je povolen pro {count, plural, one {# hostitele} few {# hostitele} other {# hostitelů}}.",
  "v2users.plugins.network.none": "Žádný přístup k síti není povolen.",
  "v2users.plugins.unsigned.on": "Nepodepsané pluginy jsou povoleny",
  "v2users.plugins.unsigned.off": "Nepodepsané pluginy jsou odmítány",
  "v2users.plugins.policy.title": "Pravidla pro pluginy",
  "v2users.plugins.policy.sub":
    "Pluginy běží v izolovaném prostředí a jen s oprávněními, která jste schválili",
  "v2users.import.title": "Import z jiné aplikace",
  "v2users.import.sub":
    "Pouze nastavení: servery, klíče, kategorie a složky. Fronta, rozestavěná stahování a historie se nikdy neimportují.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf a categories.json: kategorie, cesty pro ukládání, limity rychlosti a sdílení",
  "v2users.import.nzbget":
    "nzbget.conf: servery, kategorie, složky a limit rychlosti",
  "v2users.import.transmission":
    "settings.json: složky, limity rychlosti a plán alternativních rychlostí",
  "v2users.import.jdownloader":
    "Složka cfg: složka stahování, limit rychlosti a souběžná stahování",
  "v2users.import.go": "Importovat",
  "v2users.import.goAria": "Importovat z {client}",
} satisfies Record<keyof typeof v2Users, string>;
