import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const plV2Users = {
  "v2users.plugins.network.granted":
    "Dostęp do sieci przyznano {count, plural, one {# hostowi} few {# hostom} many {# hostom} other {# hosta}}.",
  "v2users.plugins.network.none": "Nie przyznano dostępu do sieci.",
  "v2users.plugins.unsigned.on": "Niepodpisane wtyczki są dozwolone",
  "v2users.plugins.unsigned.off": "Niepodpisane wtyczki są odrzucane",
  "v2users.plugins.policy.title": "Zasady wtyczek",
  "v2users.plugins.policy.sub":
    "Wtyczki działają w izolowanym środowisku i tylko z uprawnieniami, które zatwierdziłeś",
  "v2users.import.title": "Importuj z innej aplikacji",
  "v2users.import.sub":
    "Tylko ustawienia: serwery, klucze, kategorie i foldery. Kolejka, częściowe pobierania i historia nigdy nie są importowane.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf i categories.json: kategorie, ścieżki zapisu, limity prędkości i udostępniania",
  "v2users.import.nzbget":
    "nzbget.conf: serwery, kategorie, foldery i limit prędkości",
  "v2users.import.transmission":
    "settings.json: foldery, limity prędkości i harmonogram alternatywnych prędkości",
  "v2users.import.jdownloader":
    "Folder cfg: folder pobierania, limit prędkości i równoczesne pobierania",
  "v2users.import.go": "Importuj",
  "v2users.import.goAria": "Importuj z {client}",
} satisfies Record<keyof typeof v2Users, string>;
