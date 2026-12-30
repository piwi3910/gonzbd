import type { statistics } from "../en/statistics.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frStatistics = {
  "statistics.model.days": "{count, plural, one {# jour} other {# jours}}",
  "statistics.model.overHours": ">{n} h",
  "statistics.model.hoursRange": "{from}–{to} h",
  "statistics.model.other": "Autre",
  "statistics.reason.missing_articles": "Trop d’articles manquants",
  "statistics.reason.password": "Mot de passe de l’archive erroné ou absent",
  "statistics.reason.nzb_fetch": "Échec de la récupération du NZB",
  "statistics.reason.no_space": "Espace disque insuffisant",
  "statistics.reason.repair_failed": "Échec de la réparation",
  "statistics.reason.extract_failed": "Échec de l’extraction",
  "statistics.reason.interrupted": "Interrompue par un redémarrage",
  "statistics.reason.cancelled": "Annulée",
  "statistics.reason.other": "Autres raisons",
  "statistics.hooks.loadError": "Impossible de charger les statistiques",
  "statistics.page.eyebrow": "Analyses",
  "statistics.page.title": "Statistiques",
  "statistics.page.sub":
    "Ce que Gonzo a fait pour vous, mesuré à partir des enregistrements de tâches et des compteurs des serveurs",
  "statistics.page.range.aria": "Période",
  "statistics.page.range.all": "Tout",
  "statistics.page.export": "Exporter",
  "statistics.page.loadError": "Impossible de charger les statistiques",
  "statistics.page.loading": "Chargement des statistiques…",
  "statistics.cards.downloaded": "Téléchargé",
  "statistics.cards.fromCounters": "d’après les compteurs des serveurs",
  "statistics.cards.vsPrevious": "par rapport à {span} précédent",
  "statistics.cards.jobsFinished": "Tâches terminées",
  "statistics.cards.noneInRange": "aucune sur cette période",
  "statistics.cards.succeeded": "{rate} réussies",
  "statistics.cards.succeededRecovered":
    "{rate} réussis, {recovered} récupérés dans un autre protocole",
  "statistics.cards.avgSpeed": "Vitesse moyenne",
  "statistics.cards.noSamples":
    "aucun téléchargement échantillonné pour l’instant",
  "statistics.cards.whileDownloading": "pendant le téléchargement",
  "statistics.cards.savedByRepair": "Sauvées par la réparation",
  "statistics.cards.jobsUnit": "tâches",
  "statistics.cards.wouldHaveFailed": "auraient échoué sans par2",
  "statistics.cards.fallbackUsed": "Secours utilisé",
  "statistics.cards.noArticles": "aucun article compté pour l’instant",
  "statistics.cards.fallbackShare":
    "des articles, {size} depuis des serveurs de secours",
  "statistics.volume.tip": "{label} : {size}",
  "statistics.volume.tipWeek": "{label} (semaine) : {size}",
  "statistics.volume.title": "Volume quotidien",
  "statistics.volume.sub":
    "Volume par {per, select, day {jour} week {semaine} other {mois}}, par {by, select, server {serveur} protocol {protocole} other {catégorie}}",
  "statistics.volume.server": "Serveur",
  "statistics.volume.category": "Catégorie",
  "statistics.volume.protocol": "Protocole",
  "statistics.volume.splitAria": "Répartir le volume par",
  "statistics.volume.loadingSplit": "Chargement de la répartition…",
  "statistics.volume.empty": "Rien n’a été téléchargé sur cette période.",
  "statistics.volume.aria":
    "Volume par {per, select, day {jour} week {semaine} other {mois}} et par {by, select, server {serveur} protocol {protocole} other {catégorie}}, {series}",
  "statistics.missing.title": "Articles manquants par serveur",
  "statistics.missing.sub": "% des articles demandés, par jour",
  "statistics.missing.aria":
    "Part des articles demandés signalés manquants, par serveur",
  "statistics.missing.empty":
    "Aucun résultat d’article n’a encore été compté sur cette période.",
  "statistics.protocol.col.protocol": "Protocole",
  "statistics.protocol.title": "Par protocole",
  "statistics.protocol.name.nzb": "Usenet",
  "statistics.protocol.name.http": "HTTP",
  "statistics.protocol.name.torrent": "BitTorrent",
  "statistics.protocol.name.remote": "Fichiers distants",
  "statistics.protocol.name.debrid": "Debrid",
  "statistics.category.title": "Par catégorie",
  "statistics.category.col.category": "Catégorie",
  "statistics.category.col.share": "Part des octets",
  "statistics.category.col.volume": "Volume",
  "statistics.category.col.jobs": "Tâches",
  "statistics.category.col.success": "Réussite",
  "statistics.category.empty": "Aucune tâche terminée sur cette période.",
  "statistics.heat.title": "Quand les téléchargements ont lieu",
  "statistics.heat.sub":
    "Vitesse moyenne par heure du jour et jour de la semaine",
  "statistics.heat.empty":
    "Aucun échantillon de vitesse sur cette période. Ils sont collectés pendant les téléchargements.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "inactif",
  "statistics.heat.aria": "Vitesse moyenne par jour de la semaine et par heure",
  "statistics.heat.ariaOverall":
    "Vitesse moyenne par jour de la semaine et par heure, {speed} au total",
  "statistics.duration.title": "Délai d’achèvement",
  "statistics.duration.sub":
    "Tâches par durée totale en minutes, de la file d’attente à la sortie",
  "statistics.duration.empty": "Aucune tâche terminée sur cette période.",
  "statistics.duration.aria":
    "Tâches terminées par minutes écoulées entre la file d’attente et la sortie",
  "statistics.failure.title": "Pourquoi les tâches ont échoué",
  "statistics.failure.sub":
    "{count, plural, one {# échec} other {# échecs}} sur la période",
  "statistics.failure.empty":
    "Aucune tâche n’a échoué ni été annulée sur cette période.",
  "statistics.quota.title": "Prévision du quota",
  "statistics.quota.sub": "{name} au rythme des 7 derniers jours",
  "statistics.quota.subNone": "Serveurs avec un quota",
  "statistics.quota.empty":
    "Aucun serveur n’a de quota. Définissez-en un sur un serveur pour voir quand il sera épuisé.",
  "statistics.quota.used": "{used} utilisés sur {total}",
  "statistics.quota.noTraffic":
    "Aucun trafic ces 7 derniers jours, il n’y a donc rien à prévoir.",
  "statistics.quota.lasts":
    "À {rate} par jour, le quota dure environ {days}, jusque vers le {date}.",
  "statistics.quota.days": "{count, plural, one {# jour} other {# jours}}",
  "statistics.quota.priced": "Coût du secours ce mois-ci : {amount}.",
  "statistics.quota.pricedTop":
    "Coût du secours ce mois-ci : {amount} ; {job} {jobCost}.",
  "statistics.quota.topJob": "tâche la plus coûteuse",
  "statistics.quota.blockTip": "Utilisation de blocs plus faible",
  "statistics.quota.noCost": "Pas encore de coût",
  "statistics.quota.noCostBody":
    "Gonzo enregistre chaque jour les octets livrés par chaque serveur ; le coût apparaît donc ici dès qu’un serveur a un prix.",
  "statistics.users.title": "Utilisation par utilisateur",
  "statistics.users.col.user": "Utilisateur",
  "statistics.users.col.bytes": "Téléchargé",
  "statistics.users.col.allowance": "Allocation",
  "statistics.users.col.completed": "Terminées",
  "statistics.users.col.failed": "Échouées",
  "statistics.users.system": "Système",
  "statistics.users.none": "Aucun",
  "statistics.users.empty": "Aucun téléchargement sur cette période",
} satisfies Record<keyof typeof statistics, string>;
