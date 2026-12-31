import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const itV2Users = {
  "v2users.plugins.network.granted":
    "L’accesso alla rete è concesso a {count, plural, one {# host} other {# host}}.",
  "v2users.plugins.network.none": "Nessun accesso alla rete concesso.",
  "v2users.plugins.unsigned.on": "I plugin non firmati sono consentiti",
  "v2users.plugins.unsigned.off": "I plugin non firmati sono rifiutati",
  "v2users.plugins.policy.title": "Criteri dei plugin",
  "v2users.plugins.policy.sub":
    "I plugin vengono eseguiti in un ambiente isolato e solo con le autorizzazioni che hai approvato",
  "v2users.import.title": "Importa da un’altra app",
  "v2users.import.sub":
    "Solo impostazioni: server, chiavi, categorie e cartelle. La coda, i download parziali e la cronologia non vengono mai importati.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf e categories.json: categorie, percorsi di salvataggio, limiti di velocità e di condivisione",
  "v2users.import.nzbget":
    "nzbget.conf: server, categorie, cartelle e limite di velocità",
  "v2users.import.transmission":
    "settings.json: cartelle, limiti di velocità e pianificazione della velocità alternativa",
  "v2users.import.jdownloader":
    "La cartella cfg: cartella di download, limite di velocità e download simultanei",
  "v2users.import.go": "Importa",
  "v2users.import.goAria": "Importa da {client}",
} satisfies Record<keyof typeof v2Users, string>;
