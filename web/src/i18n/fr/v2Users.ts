import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const frV2Users = {
  "v2users.plugins.network.granted":
    "L’accès au réseau est accordé à {count, plural, one {# hôte} other {# hôtes}}.",
  "v2users.plugins.network.none": "Aucun accès au réseau accordé.",
  "v2users.plugins.unsigned.on": "Les plugins non signés sont autorisés",
  "v2users.plugins.unsigned.off": "Les plugins non signés sont refusés",
  "v2users.plugins.policy.title": "Politique des plugins",
  "v2users.plugins.policy.sub":
    "Les plugins s’exécutent isolés et seulement avec les autorisations que vous avez approuvées",
  "v2users.import.title": "Importer depuis une autre application",
  "v2users.import.sub":
    "Réglages uniquement : serveurs, clés, catégories et dossiers. La file, les téléchargements partiels et l’historique ne sont jamais importés.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf et categories.json : catégories, chemins d’enregistrement, limites de vitesse et de partage",
  "v2users.import.nzbget":
    "nzbget.conf : serveurs, catégories, dossiers et limite de vitesse",
  "v2users.import.transmission":
    "settings.json : dossiers, limites de vitesse et planning de vitesse alternative",
  "v2users.import.jdownloader":
    "Le dossier cfg : dossier de téléchargement, limite de vitesse et téléchargements simultanés",
  "v2users.import.go": "Importer",
  "v2users.import.goAria": "Importer depuis {client}",
} satisfies Record<keyof typeof v2Users, string>;
