import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const frV2Import = {
  "import2.title": "Importer depuis {client}",
  "import2.sub":
    "Réglages uniquement : serveurs, catégories, clés d'API, dossiers et quelques réglages nommés. La file, l'historique, les torrents et les scripts ne sont jamais importés.",
  "import2.picker": "Application à importer",
  "import2.upload.title": "Réglages de {client}",
  "import2.upload.aria": "Téléverser les réglages de {client}",
  "import2.fileLabel": "Fichier de réglages de {client}",
  "import2.file.sabnzbd": "Choisissez sabnzbd.ini.",
  "import2.file.nzbget":
    "Choisissez nzbget.conf. Son mot de passe de contrôle n'est jamais lu.",
  "import2.file.qbittorrent":
    "Choisissez qBittorrent.conf et categories.json ensemble, ou un zip qui contient les deux.",
  "import2.file.transmission":
    "Choisissez settings.json, ou un zip du dossier de configuration de Transmission.",
  "import2.file.jdownloader":
    "Choisissez les fichiers JSON du dossier cfg de JDownloader, ou un zip de celui-ci. Les comptes chiffrés ne sont jamais déchiffrés.",
  "import2.chooseFiles": "Choisissez d'abord un fichier.",
  "import2.configOnly":
    "Seuls les réglages sont importés. La file, les téléchargements partiels, l'historique, les torrents et les scripts ne sont jamais importés.",
  "import2.step.upload": "Téléverser les réglages de {client}",
  "import2.counts": "Totaux de l'aperçu",
  "import2.status.supported": "Prêt",
  "import2.status.changed": "Diffère ici",
  "import2.status.unsupported": "Non importé",
  "import2.review.title": "Réglages trouvés dans le fichier {client}",
  "import2.review.sub":
    "Choisissez ce qui est importé. Les éléments qui diffèrent des réglages d'ici ne sont importés que sur demande.",
  "import2.none": "Rien dans ce fichier ne peut être importé.",
  "import2.col.import": "Importer",
  "import2.col.value": "Valeur",
  "import2.col.status": "Statut",
  "import2.col.notes": "Remarques",
  "import2.pick": "Importer {name}",
  "import2.kind.setting": "Réglage",
  "import2.kind.schedule": "Plage de vitesse",
  "import2.noLimit": "Sans limite",
  "import2.setting.speed_usenet": "Limite de vitesse Usenet",
  "import2.setting.speed_http": "Limite de vitesse des téléchargements web",
  "import2.setting.active_jobs_http": "Téléchargements web simultanés",
  "import2.setting.speed_torrent": "Limite de téléchargement BitTorrent",
  "import2.setting.speed_torrent_up": "Limite d'envoi BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Limite de téléchargement BitTorrent alternative",
  "import2.setting.alt_speed_torrent_up":
    "Limite d'envoi BitTorrent alternative",
  "import2.setting.seed_ratio": "Ratio de partage visé",
  "import2.setting.seed_minutes": "Durée de partage visée (minutes)",
  "import2.setting.torrent_port": "Port d'écoute BitTorrent",
  "import2.replace": "Remplacer les réglages d'ici qui diffèrent ({count})",
  "import2.rollbackNote":
    "Une copie de retour arrière est enregistrée avant toute modification.",
  "import2.chooseOther": "Choisir un autre fichier",
  "import2.apply": "Importer la sélection ({count})",
  "import2.done": "Import terminé",
  "import2.action.created": "Ajouté",
  "import2.action.updated": "Remplacé",
  "import2.action.skipped": "Ignoré",
  "setup2.import.other": "Importer depuis une autre application",
} satisfies Record<keyof typeof v2Import, string>;
