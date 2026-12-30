import type { scheduler } from "../en/scheduler.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frScheduler = {
  "scheduler.hooks.loadError": "Impossible de charger le planning",
  "scheduler.page.eyebrow": "Automatisation",
  "scheduler.page.title": "Planificateur",
  "scheduler.page.sub":
    "Les règles modifient la vitesse et la mise en pause selon l’heure. Les règles les plus récentes l’emportent en cas de chevauchement",
  "scheduler.page.pause": "Suspendre le planning",
  "scheduler.page.resume": "Reprendre le planning",
  "scheduler.page.addRule": "Ajouter une règle",
  "scheduler.page.unavailable":
    "Ce serveur ne prend pas encore en charge les plannings",
  "scheduler.page.notSaved": "Le planning n’a pas été enregistré",
  "scheduler.page.loading": "Chargement du planning…",
  "scheduler.page.requestFailed": "La requête a échoué",
  "scheduler.page.aServer": "un serveur",
  "scheduler.page.copyName": "Copie de {name}",
  "scheduler.page.toast.saved": "Règle enregistrée et appliquée",
  "scheduler.page.toast.duplicated": "Règle dupliquée",
  "scheduler.page.toast.deleted": "Règle supprimée",
  "scheduler.page.week": "Semaine",
  "scheduler.page.week.hint":
    "Cliquez et faites glisser pour peindre une règle sur des heures",
  "scheduler.page.week.aria": "Semaine effective",
  "scheduler.page.legend.full": "Pleine vitesse",
  "scheduler.page.legend.limited": "Limitée",
  "scheduler.page.legend.ppPaused": "Post-traitement en pause",
  "scheduler.page.legend.paused": "En pause",
  "scheduler.page.legend.serverOff": "Serveur désactivé",
  "scheduler.page.serverOff.aria":
    "{rule} : {servers} désactivé, {day} {time}. Modifier la règle",
  "scheduler.page.rules": "Règles",
  "scheduler.page.rules.sub":
    "{count, plural, one {# règle} other {# règles}} · évaluées chaque minute dans le fuseau {zone}, défini dans Paramètres > Général",
  "scheduler.page.rules.none":
    "Aucune règle pour l’instant. Sans règle, rien n’est mis en pause ni limité selon un planning. Ajoutez une règle, ou faites glisser sur la semaine pour en peindre une.",
  "scheduler.page.rules.caption": "Règles du planning",
  "scheduler.page.col.rule": "Règle",
  "scheduler.page.col.when": "Quand",
  "scheduler.page.col.action": "Action",
  "scheduler.page.col.actions": "Actions",
  "scheduler.page.enable": "Activer {name}",
  "scheduler.page.edit": "Modifier {name}",
  "scheduler.page.duplicate": "Dupliquer {name}",
  "scheduler.page.delete": "Supprimer {name}",
  "scheduler.page.delete.title": "Supprimer {name} ?",
  "scheduler.page.delete.description":
    "La règle cesse de s’appliquer aussitôt. Ce qu’elle imposait, une pause ou une limite, est levé.",
  "scheduler.page.delete.confirm": "Supprimer la règle",
  "scheduler.editor.new": "Nouvelle règle",
  "scheduler.editor.edit": "Modifier la règle",
  "scheduler.editor.save": "Enregistrer la règle",
  "scheduler.editor.days": "Jours",
  "scheduler.editor.pickDays": "Choisir les jours",
  "scheduler.editor.from": "De",
  "scheduler.editor.until": "Jusqu’à",
  "scheduler.editor.until.placeholder": "règle suivante",
  "scheduler.editor.until.hint": "Vide, la règle tient jusqu’à la suivante",
  "scheduler.editor.until.hintServer": "Le serveur est alors réactivé",
  "scheduler.editor.action": "Action",
  "scheduler.editor.target": "Limite pour",
  "scheduler.editor.limit.hintTarget":
    "Une vitesse, par exemple {example}. La limite d'un protocole ne dépasse jamais la limite globale.",
  "scheduler.editor.altspeed.hint":
    "Tant que la règle s'applique, les vitesses alternatives de Réglages, Téléchargements sont actives.",
  "scheduler.editor.limit": "Limite de vitesse",
  "scheduler.editor.limit.hint":
    "Ou un % de la vitesse mesurée de la ligne, p. ex. 40 %",
  "scheduler.editor.servers": "Serveurs à désactiver",
  "scheduler.editor.servers.none": "Aucun serveur n’est encore configuré.",
  "scheduler.editor.refresh.hint":
    "Récupère une fois, à cette heure, chaque source de listes de mots de passe activée. Sans heure de fin, et sans modifier aucun paramètre",
  "scheduler.editor.servers.hint":
    "Chacun revient à son état d’origine à la fin de la plage.",
  "scheduler.editor.categories": "Seulement pour les catégories",
  "scheduler.editor.categories.hintSome":
    "S’applique uniquement aux tâches de ces catégories ; les autres tâches ne sont ni retenues ni limitées par cette règle",
  "scheduler.editor.categories.hintAll":
    "Vide, la règle s’applique à toutes les tâches",
  "scheduler.editor.ignoreForce":
    "Laisser les tâches de priorité Forcée ignorer cette règle",
  "scheduler.editor.error.days": "Choisissez au moins un jour.",
  "scheduler.editor.error.from":
    "Saisissez une heure au format HH:MM, par exemple 18:00.",
  "scheduler.editor.error.until":
    "Saisissez une heure au format HH:MM, ou laissez vide.",
  "scheduler.editor.error.untilSame": "« Jusqu’à » doit différer de « De ».",
  "scheduler.editor.error.limit":
    "Saisissez une vitesse supérieure à 0 en {unit}, par exemple {example}, ou un pourcentage de la vitesse de la ligne, par exemple 40 %.",
  "scheduler.editor.error.servers": "Choisissez au moins un serveur.",
  "scheduler.editor.error.disableUntil":
    "Un serveur désactivé a besoin d’une heure de fin pour pouvoir être réactivé.",
  "scheduler.overrides.title": "Dérogations",
  "scheduler.overrides.vacation": "Mode vacances",
  "scheduler.overrides.vacation.until":
    "Pleine vitesse jour et nuit jusqu’à la fin du {day}",
  "scheduler.overrides.vacation.hint":
    "Pleine vitesse jour et nuit jusqu’à une date",
  "scheduler.overrides.vacation.ends": "Les vacances se terminent après le",
  "scheduler.overrides.disk": "Mettre en pause sous",
  "scheduler.overrides.disk.hint": "Vérifié avant le démarrage de chaque tâche",
  "scheduler.overrides.disk.aria": "Seuil d’espace libre",
  "scheduler.overrides.error.size":
    "« {text} » n’est pas une taille ; utilisez un nombre suivi de MB, GB ou TB, par exemple 50 GB",
  "scheduler.overrides.worker":
    "Baisser la priorité des processus de travail quand vous utilisez le NAS",
  "scheduler.overrides.worker.edit": "Modifier la règle",
  "scheduler.overrides.worker.edit.aria":
    "Modifier la règle de priorité des processus de travail",
  "scheduler.overrides.worker.switch":
    "Baisser la priorité des processus de travail",
  "scheduler.worker.title": "Modifier la priorité des processus de travail",
  "scheduler.worker.description":
    "La réparation et l’extraction s’exécutent avec cette valeur nice pendant ces heures, afin que le NAS reste réactif.",
  "scheduler.worker.nice": "Valeur nice",
  "scheduler.worker.nice.hint":
    "1 est à peine inférieure à la normale, {max} est la priorité la plus basse",
  "scheduler.worker.until.hint": "Une plage peut passer minuit",
  "scheduler.worker.error.nice": "Utilisez un nombre entier de 1 à {max}.",
  "scheduler.worker.error.from":
    "Saisissez une heure au format HH:MM, par exemple 08:00.",
  "scheduler.worker.error.until":
    "Saisissez une heure au format HH:MM, par exemple 23:00.",
  "scheduler.model.days.every": "Tous les jours",
  "scheduler.model.days.none": "Aucun jour",
  "scheduler.model.days.pick": "Choisir",
  "scheduler.model.from": "à partir de {time}",
  "scheduler.model.when": "{days} · {time}",
  "scheduler.model.ruleName": "Règle {n}",
  "scheduler.model.workerPriority":
    "nice {nice} pour la réparation et l’extraction, {from}–{until}",
  "scheduler.model.action.limit": "Limiter à {limit}",
  "scheduler.model.action.limit.verb": "limite à {limit}",
  "scheduler.model.action.full": "Pleine vitesse, sans limite",
  "scheduler.model.action.full.verb": "passe à pleine vitesse",
  "scheduler.model.target.global": "Limite globale",
  "scheduler.model.action.targetLimit": "{name} : {limit}",
  "scheduler.model.action.targetLimit.verb": "limite {name} à {limit}",
  "scheduler.model.action.targetFull": "{name} : aucune limite",
  "scheduler.model.action.targetFull.verb": "lève la limite de {name}",
  "scheduler.model.action.pauseseeding": "Mettre le partage en pause",
  "scheduler.model.action.pauseseeding.verb": "met le partage en pause",
  "scheduler.model.action.altspeed": "Vitesses alternatives",
  "scheduler.model.action.altspeed.verb": "active les vitesses alternatives",
  "scheduler.model.action.pause": "Mettre les téléchargements en pause",
  "scheduler.model.action.pause.verb": "met les téléchargements en pause",
  "scheduler.model.action.resume": "Reprendre les téléchargements",
  "scheduler.model.action.resume.verb": "reprend les téléchargements",
  "scheduler.model.action.pausepp": "Mettre le post-traitement en pause",
  "scheduler.model.action.pausepp.verb": "met le post-traitement en pause",
  "scheduler.model.action.resumepp": "Reprendre le post-traitement",
  "scheduler.model.action.resumepp.verb": "reprend le post-traitement",
  "scheduler.model.action.disable": "Désactiver un serveur",
  "scheduler.model.action.disable.verb": "désactive un serveur",
  "scheduler.model.action.refresh": "Actualiser les listes de mots de passe",
  "scheduler.model.action.refresh.verb":
    "actualise les listes de mots de passe",
  "scheduler.model.choice.limit": "Limiter la vitesse",
  "scheduler.model.choice.full": "Pleine vitesse",
  "scheduler.model.cell.full": "Pleine vitesse",
  "scheduler.model.cell.paused": "En pause",
  "scheduler.model.cell.ppPaused": "Post-traitement en pause",
  "scheduler.model.cell.scoped": "{rule} : {what} pour {categories}",
  "scheduler.model.cell.serversOff": "{rule} : {servers} désactivé",
  "scheduler.model.cell.mixed": "change au cours de cette heure",
  "scheduler.model.scoped.limit": "limite {limit}",
  "scheduler.model.scoped.paused": "en pause",
  "scheduler.model.scoped.ppPaused": "post-traitement en pause",
  "scheduler.model.scoped.full": "pleine vitesse",
  "scheduler.model.in.under": "moins d’une minute",
  "scheduler.model.in.dh": "{d} j {h} h",
  "scheduler.model.in.d": "{d} j",
  "scheduler.model.in.hm": "{h} h {m} min",
  "scheduler.model.in.h": "{h} h",
  "scheduler.model.in.m": "{m} min",
  "scheduler.model.next.at": "{time}, dans {in}",
  "scheduler.model.next.end": "{rule} se termine à {at}.",
  "scheduler.model.next.start": "{rule} commence à {at} et {verb}.",
  "scheduler.model.next.startFor":
    "{rule} commence à {at} et {verb} pour {categories}.",
  "scheduler.model.next.startUntil":
    "{rule} commence à {at} et {verb} jusqu’à {end}.",
  "scheduler.model.next.startForUntil":
    "{rule} commence à {at} et {verb} pour {categories} jusqu’à {end}.",
  "scheduler.model.parts.ends": "se termine à {time}",
  "scheduler.model.parts.span": "de {from} à {to}",
  "scheduler.model.parts.rest": "{what}, {span}",
  "scheduler.model.parts.restFor": "{what} pour {categories}, {span}",
  "scheduler.model.head.paused.title": "Le planning est suspendu",
  "scheduler.model.head.paused.body":
    "Aucune règle ne s’applique tant que vous ne le reprenez pas. La vitesse et la mise en pause restent telles que vous les avez réglées à la main.",
  "scheduler.model.head.vacation.title":
    "Mode vacances jusqu’à la fin du {day}",
  "scheduler.model.head.vacation.body":
    "Pleine vitesse jour et nuit ; les règles et les changements programmés sont mis de côté. Il se désactive alors de lui-même et le planning reprend la main.",
  "scheduler.model.head.timedPause.title":
    "Actuellement : en pause jusqu’à {time}",
  "scheduler.model.head.timedPause.body":
    "Une pause programmée ; le planning reprend la main ensuite.",
  "scheduler.model.head.ruleTitle": "Actuellement : en pause par {rule}",
  "scheduler.model.head.endsAt": "Elle se termine à {time}.",
  "scheduler.model.head.holds": "Elle tient jusqu’à la règle suivante.",
  "scheduler.model.head.byHand.title": "Actuellement : en pause manuelle",
  "scheduler.model.head.byHand.body":
    "Réglée à la main ; elle tient jusqu’à la règle suivante.",
  "scheduler.model.head.timedLimit.title":
    "Actuellement : limite programmée {limit}",
  "scheduler.model.head.timedLimit.body":
    "Maintenue jusqu’à {time} ; le planning reprend la main ensuite.",
  "scheduler.model.head.ruleLimit.title":
    "Actuellement : {rule} limite à {limit}",
  "scheduler.model.head.ruleLimit.anon":
    "Actuellement : limite {limit} imposée par une règle",
  "scheduler.model.head.manualLimit.title":
    "Actuellement : limite manuelle {limit}",
  "scheduler.model.head.full.rule": "Actuellement : pleine vitesse par {rule}",
  "scheduler.model.head.full.none":
    "Actuellement : pleine vitesse, sans limite",
  "scheduler.model.head.noRule": "Aucune règle à venir.",
} satisfies Record<keyof typeof scheduler, string>;
