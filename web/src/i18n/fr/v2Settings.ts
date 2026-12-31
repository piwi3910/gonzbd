import type { v2Settings } from "../en/v2Settings.ts";

// fr. Typed against the English keys: a key missing here fails tsc.
export const frV2Settings = {
  "settings.v2.sub.general":
    "Langue, apparence, détection des doublons et comportement des nouveaux téléchargements",
  "settings.v2.sub.protocols":
    "Activer ou désactiver chaque protocole, régler sa limite de vitesse et ses objectifs de partage",
  "settings.v2.sub.storage":
    "Dossiers, catégories, règles de tri, dossier surveillé et ce qui est nettoyé",
  "settings.v2.sub.pp":
    "Ce qui arrive à un téléchargement terminé : réparation, extraction et mots de passe",
  "settings.v2.sub.arr":
    "Connecter vos applications multimédia via les API SABnzbd et qBittorrent",
  "settings.v2.sub.notify":
    "Où Gonzo vous prévient : canaux, événements, alertes de quota, webhooks et notifications push",
  "settings.v2.sub.plugins":
    "Installer des plugins, vérifier ce que chacun peut faire et choisir à qui faire confiance",
  "settings.v2.sub.rss": "Des flux qui ajoutent des téléchargements tout seuls",
  "settings.v2.sub.users": "Comptes, quotas, clés d'API et jetons",
  "settings.v2.sub.network":
    "DNS, proxys, certificats, ports et points d'accès des métriques",
  "settings.v2.sub.backup":
    "Sauvegarder et restaurer la configuration, ou la reprendre d'un autre client",
  "settings.v2.sub.about":
    "La version utilisée et l'existence d'une version plus récente",
  "settings.v2.sub.plugin": "Les réglages de ce plugin",
  "settings.v2.unsaved.title": "Modifications non enregistrées",
  "settings.v2.unsaved.save": "Enregistrer les modifications",
  "settings.v2.unsaved.discard": "Annuler les modifications",
  "settings.v2.unsaved.section": "Cette section",
  "settings.v2.leave.title": "Quitter sans enregistrer ?",
  "settings.v2.leave.body":
    "Ces éléments ont des modifications non enregistrées : {names}.",
  "settings.v2.leave.stay": "Rester ici",
  "settings.v2.leave.leave": "Quitter sans enregistrer",
  "settings.v2.protocols.title": "Protocoles",
  "settings.v2.protocols.sub":
    "Un protocole désactivé n'accepte plus de nouvelle tâche et ses tâches en file attendent",
  "settings.v2.protocols.col.protocol": "Protocole",
  "settings.v2.protocols.col.limit": "Limite de vitesse actuelle",
  "settings.v2.protocols.col.state": "État",
  "settings.v2.protocols.use": "Utiliser {name}",
  "settings.v2.protocols.switchedOn": "{name} activé",
  "settings.v2.protocols.switchedOff":
    "{name} désactivé, ses tâches en file sont en pause",
  "settings.v2.protocols.loadError": "Impossible de charger les protocoles",
  "settings.v2.orphans.title": "Fichiers orphelins",
  "settings.v2.orphans.sub": "Fichiers qui n'appartiennent à aucune tâche",
  "settings.v2.orphans.find": "Chercher les restes",
  "settings.v2.orphans.body":
    "Une simulation liste les fichiers des dossiers incomplets et temporaires et des dossiers de publication interrompue qu'aucune tâche ne possède. Rien n'est supprimé tant que vous ne l'avez pas coché et confirmé.",
} satisfies Record<keyof typeof v2Settings, string>;
