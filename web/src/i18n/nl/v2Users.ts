import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const nlV2Users = {
  "v2users.plugins.network.granted":
    "Netwerktoegang is verleend aan {count, plural, one {# host} other {# hosts}}.",
  "v2users.plugins.network.none": "Geen netwerktoegang verleend.",
  "v2users.plugins.unsigned.on": "Niet-ondertekende plugins zijn toegestaan",
  "v2users.plugins.unsigned.off": "Niet-ondertekende plugins worden geweigerd",
  "v2users.plugins.policy.title": "Pluginbeleid",
  "v2users.plugins.policy.sub":
    "Plugins draaien afgeschermd en alleen met de rechten die u hebt goedgekeurd",
  "v2users.import.title": "Importeren uit een andere app",
  "v2users.import.sub":
    "Alleen instellingen: servers, sleutels, categorieën en mappen. De wachtrij, gedeeltelijke downloads en de geschiedenis worden nooit geïmporteerd.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf en categories.json: categorieën, opslagpaden, snelheids- en seedlimieten",
  "v2users.import.nzbget":
    "nzbget.conf: servers, categorieën, mappen en snelheidslimiet",
  "v2users.import.transmission":
    "settings.json: mappen, snelheidslimieten en het schema voor alternatieve snelheid",
  "v2users.import.jdownloader":
    "De cfg-map: downloadmap, snelheidslimiet en gelijktijdige downloads",
  "v2users.import.go": "Importeren",
  "v2users.import.goAria": "Importeren uit {client}",
} satisfies Record<keyof typeof v2Users, string>;
