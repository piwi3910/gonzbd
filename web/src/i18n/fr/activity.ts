import type { activity } from "../en/activity.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frActivity = {
  "activity.hooks.loadFailed": "Impossible de charger le journal d'activité",
  "activity.hooks.markFailed": "Impossible de marquer les entrées comme lues",
  "activity.hooks.logFailed": "Impossible de charger le journal",
  "activity.hooks.levelFailed":
    "Impossible de modifier le niveau de journalisation",
  "activity.retry.added":
    "{name} a échoué ; une autre version a été ajoutée en {to}",
  "activity.retry.none":
    "{name} a échoué ; aucune autre version n'a été ajoutée",
  "activity.retry.openNew": "Ouvrir le nouveau travail",
  "activity.retry.reason.no_indexers":
    "Aucun indexeur n'est configuré pour la recherche",
  "activity.retry.reason.indexers_failed":
    "Tous les indexeurs n'ont pas répondu",
  "activity.retry.reason.no_results": "Les indexeurs n'ont rien trouvé",
  "activity.retry.reason.no_match": "Aucun résultat n'était la même version",
  "activity.retry.reason.search_failed": "La recherche a échoué",
  "activity.retry.reason.result_expired":
    "Le résultat a expiré avant de pouvoir être ajouté",
  "activity.retry.reason.torrents_off": "BitTorrent n'est pas activé ici",
  "activity.retry.reason.fetch_failed": "Le torrent n'a pas pu être récupéré",
  "activity.retry.reason.duplicate": "Cette version est déjà un travail",
  "activity.retry.reason.route_refused":
    "Le routage de la catégorie a refusé le torrent",
  "activity.retry.reason.add_refused": "Gonzo a refusé d'ajouter la version",
  "activity.retry.reason.add_failed": "L'ajout de la version a échoué",
  "activity.retry.reason.interrupted":
    "Gonzo s'est arrêté pendant la recherche",
  "activity.retry.reason.shutting_down": "Gonzo s'arrêtait",
  "activity.retry.reason.protocol_tried":
    "Cette version a déjà été essayée dans ce protocole",
  "activity.source.all": "Toutes les sources",
  "activity.source.job": "Tâche",
  "activity.source.server": "Serveur",
  "activity.source.storage": "Stockage",
  "activity.source.scheduler": "Planificateur",
  "activity.source.settings": "Paramètres",
  "activity.source.audit": "Audit",
  "activity.source.notification": "Notification",
  "activity.source.queue": "File d'attente",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Sauvegarde",
  "activity.source.plugin": "Plugin",
  "activity.day.today": "Aujourd'hui · {date}",
  "activity.day.yesterday": "Hier · {date}",
  "activity.event.jobAdded": "Tâche ajoutée",
  "activity.event.jobFailed": "Tâche échouée",
  "activity.event.jobNotImported": "Résultat non importé",
  "activity.event.jobHeld": "Tâche retenue",
  "activity.event.jobCompleted": "Tâche terminée",
  "activity.event.diskLow": "Disque sous le seuil",
  "activity.event.serverDown": "Serveur hors service",
  "activity.event.quotaLow": "Quota du serveur",
  "activity.event.queueFinished": "File d'attente terminée",
  "activity.event.queuePaused": "File d'attente en pause",
  "activity.event.queueResumed": "File d'attente reprise",
  "activity.event.updateAvailable": "Mise à jour disponible",
  "activity.event.backupUploadFailed": "Échec de l'envoi de la sauvegarde",
  "activity.group.chat": "Messagerie",
  "activity.group.push": "Push",
  "activity.group.email": "E-mail",
  "activity.group.homeMedia": "Maison et médias",
  "activity.group.other": "Autre",
  "activity.channel.email": "E-mail (SMTP)",
  "activity.channel.ntfy": "Sujet {topic} sur {host}",
  "activity.channel.webhookSigned":
    "POST JSON vers n'importe quelle URL, signé avec HMAC-SHA256",
  "activity.channel.webhook": "POST JSON vers n'importe quelle URL",
  "activity.channel.email.summary": "SMTP via {host}, vers {to}",
  "activity.channel.apprise":
    "POST vers un point de terminaison de l'API Apprise",
  "activity.row.markRead.aria": "Marquer comme lu : {title}",
  "activity.tabs.all": "Tout",
  "activity.tabs.unread": "Non lus",
  "activity.tabs.warnings": "Avertissements",
  "activity.tabs.errors": "Erreurs",
  "activity.tabs.audit": "Audit",
  "activity.page.eyebrow": "Système",
  "activity.page.title": "Journal d'activité",
  "activity.page.sub":
    "Tout ce que Gonzo a fait et tout ce qui lui a été fait, du plus récent au plus ancien. Les secrets sont masqués",
  "activity.page.follow": "Suivre en direct",
  "activity.page.markAllRead": "Tout marquer comme lu",
  "activity.page.export": "Exporter",
  "activity.list.aria": "Activité",
  "activity.list.loading": "Chargement du journal d'activité",
  "activity.list.loadEarlier": "Charger les événements précédents",
  "activity.filters.search": "Rechercher des événements",
  "activity.filters.source": "Source",
  "activity.empty.title": "Rien ne s'est encore passé",
  "activity.empty.noMatch": "Aucune entrée ne correspond",
  "activity.empty.body":
    "Les tâches terminées, les serveurs hors service, les changements de paramètres et les connexions apparaissent ici.",
  "activity.empty.noMatchBody":
    "Changez d'onglet, de source ou de recherche pour en voir plus.",
  "activity.logs.title": "Journaux bruts",
  "activity.logs.sub": "JSON structuré, masqué",
  "activity.logs.level": "Niveau",
  "activity.logs.empty": "Aucune ligne de journal à ce niveau pour l'instant.",
  "activity.logs.debugHint":
    "Les lignes de débogage ne sont conservées que lorsque la journalisation de débogage est activée.",
  "activity.logs.download": "Télécharger les journaux",
  "activity.logs.debugUntil": "Débogage jusqu'à {time} · Arrêter",
  "activity.logs.debug15": "Débogage pendant 15 min",
  "activity.bell.label": "Notifications",
  "activity.bell.labelUnread": "Notifications, {count} non lues",
  "activity.bell.panel.aria": "Dernière activité",
  "activity.bell.empty": "Rien pour l'instant.",
  "activity.bell.list.aria": "Dernières entrées",
  "activity.bell.open": "Ouvrir le journal d'activité",
  "activity.bell.view": "Voir l'activité",
  "activity.event.debridPremium": "Fin prochaine du premium debrid",
  "activity.event.seedingGoal": "Objectif de partage atteint",
  "activity.event.killSwitch": "Coupe-circuit torrent",
  "activity.coded.seedingGoal.title":
    "{name} a atteint son objectif de partage",
  "activity.coded.seedingGoal.ratio": "Ratio {ratio} atteint.",
  "activity.coded.seedingGoal.time": "Partagé pendant {minutes} min.",
  "activity.coded.killSwitch.down":
    "Réseau torrent coupé : les torrents sont en pause",
  "activity.coded.killSwitch.up":
    "Le réseau torrent est de retour : les torrents reprennent",
  "activity.coded.killSwitch.reason.noInterface":
    "Aucune interface réseau n'est choisie.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "Les interfaces réseau ne peuvent pas être listées.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "L'interface {interface} est arrêtée.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "L'interface {interface} n'a pas d'adresse.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "L'interface {interface} n'existe pas.",
  "activity.coded.killSwitch.reason.noProxy":
    "Aucun proxy SOCKS5 n'est défini.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "L'adresse du proxy SOCKS5 n'est pas valide.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "Le proxy SOCKS5 ne répond pas.",
  "activity.coded.killSwitch.reason.unknown":
    "Le chemin réseau n'est pas utilisable.",
  "activity.coded.debridPremium.ending":
    "{name} : le premium se termine dans {days, plural, one {# jour} other {# jours}}",
  "activity.coded.debridPremium.today":
    "{name} : le premium se termine aujourd'hui",
  "activity.coded.debridPremium.ended": "{name} : le premium est terminé",
  "activity.coded.debridPremium.detail":
    "Compte {service} {name}, premium jusqu'au {date}. Renouvelez-le pour que les téléchargements continuent de passer par ce compte.",
  "activity.coded.source.down":
    "{kind, select, debrid {Compte debrid} remote {Source distante} http {Site} other {Source}} {name} est hors service",
  "activity.coded.source.up":
    "{kind, select, debrid {Compte debrid} remote {Source distante} http {Site} other {Source}} {name} fonctionne de nouveau",
  "activity.coded.source.reason.tokenRefused":
    "Le service a refusé le jeton d'API.",
  "activity.coded.source.reason.premiumExpired": "Le premium est terminé.",
  "activity.coded.source.reason.serviceDown": "Le service est en panne.",
  "activity.coded.source.reason.unreachable": "La source est injoignable.",
  "activity.coded.source.reason.unknown": "Elle ne fonctionne pas.",
  "activity.event.sourceDown": "Source hors service ou rétablie",
} satisfies Record<keyof typeof activity, string>;
