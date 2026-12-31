import type { servers } from "../en/servers.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frServers = {
  "servers.page.sub":
    "{servers, plural, one {# serveur} other {# serveurs}} · {conns} connexions autorisées · optimiseur {tuner, select, on {activé} other {désactivé}} · les articles manquants sont redemandés aux serveurs de secours par priorité",
  "servers.page.import": "Importer depuis SABnzbd",
  "servers.page.testAll": "Tout tester",
  "servers.page.add": "Ajouter un serveur",
  "servers.page.empty.title": "Aucun serveur pour l'instant",
  "servers.page.empty.description":
    "Ajoutez votre fournisseur Usenet pour commencer à télécharger.",
  "servers.page.error.delete": "Impossible de supprimer {name} : {error}",
  "servers.page.error.deleteAccount":
    "Impossible de supprimer le compte {name} : {error}",
  "servers.page.error.change": "Impossible de modifier {name} : {error}",
  "servers.page.delete.server.title": "Supprimer ce serveur ?",
  "servers.page.delete.server.confirm": "Supprimer le serveur",
  "servers.page.delete.server.body":
    "sera supprimé. Les tâches déjà téléchargées ne sont pas affectées.",
  "servers.page.delete.account.title": "Supprimer ce compte ?",
  "servers.page.delete.account.confirm": "Supprimer le compte",
  "servers.page.delete.account.bodyBefore": "Le compte",
  "servers.page.delete.account.bodyAfter":
    "est supprimé. Ses serveurs restent et chacun utilise sa propre limite de connexions.",
  "servers.serverCard.primary": "Principal",
  "servers.serverCard.fallback": "Secours",
  "servers.serverCard.noTls": "Sans TLS",
  "servers.serverCard.priority": "Priorité {n}",
  "servers.serverCard.required": "Obligatoire",
  "servers.serverCard.optional": "Facultatif",
  "servers.serverCard.group": "Groupe {name}",
  "servers.serverCard.skipped": "Ignoré",
  "servers.serverCard.down": "Hors service",
  "servers.replies.title": "Réponses du serveur",
  "servers.replies.line": "Erreurs : {top} ×{count} dans la dernière heure",
  "servers.replies.lineMore":
    "Erreurs : {top} ×{count} dans la dernière heure, et {more, plural, one {# autre réponse} other {# autres réponses}}",
  "servers.replies.details": "Détails",
  "servers.replies.hide": "Masquer",
  "servers.replies.col.reply": "Réponse",
  "servers.replies.col.what": "Signification",
  "servers.replies.col.hour": "Dernière heure",
  "servers.replies.col.total": "Depuis le démarrage",
  "servers.replies.col.last": "Dernière vue",
  "servers.replies.erroring": "Erreurs",
  "servers.replies.kind.not_found": "introuvable",
  "servers.replies.kind.removed": "retiré",
  "servers.replies.kind.error": "erreur",
  "servers.replies.kind.connection": "connexion",
  "servers.replies.explain.400":
    "Le serveur s'arrête ou demande de réessayer plus tard (service temporairement indisponible).",
  "servers.replies.explain.411":
    "Le serveur n'a pas l'article (aucun groupe de discussion ou article de ce nom).",
  "servers.replies.explain.423":
    "Le serveur n'a pas l'article (aucun article avec ce numéro).",
  "servers.replies.explain.430":
    "Le serveur n'a pas l'article : il a expiré ou n'a jamais été reçu.",
  "servers.replies.explain.451":
    "Retiré pour des raisons légales : le fournisseur a supprimé l'article (retrait sur demande). Un autre fournisseur peut encore l'avoir.",
  "servers.replies.explain.480":
    "Le serveur demande une connexion avant de répondre.",
  "servers.replies.explain.481":
    "Le serveur a refusé le nom d'utilisateur ou le mot de passe.",
  "servers.replies.explain.482":
    "La connexion a été refusée : le compte est bloqué ou l'authentification est hors séquence.",
  "servers.replies.explain.502":
    "Le serveur a refusé la connexion ou l'identification : trop de connexions pour le compte, ou compte non autorisé.",
  "servers.replies.explain.503":
    "Le serveur ne peut pas répondre pour le moment (défaillance du programme ou fonction non prise en charge).",
  "servers.replies.explain.other":
    "Le serveur a répondu avec un code que Gonzo ne connaît pas ; son propre texte est affiché.",
  "servers.replies.explain.timeout":
    "Le serveur n'a pas répondu à temps (délai dépassé).",
  "servers.replies.explain.reset":
    "La connexion a été réinitialisée ou interrompue par le serveur ou le réseau.",
  "servers.replies.explain.refused":
    "Le serveur a refusé la connexion : vérifiez l'hôte et le port.",
  "servers.replies.explain.tls":
    "La connexion sécurisée (TLS) a échoué : vérifiez le certificat et le réglage TLS.",
  "servers.replies.explain.dns": "Le nom d'hôte n'a pas pu être résolu.",
  "servers.replies.explain.eof":
    "Le serveur a fermé la connexion au milieu d'une réponse.",
  "servers.serverCard.healthy": "En bon état",
  "servers.serverCard.enable": "Activer {name}",
  "servers.serverCard.speed": "Vitesse",
  "servers.serverCard.latency": "Latence p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Manquants",
  "servers.serverCard.recovered": "Récupérés",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Aujourd'hui",
  "servers.serverCard.connections": "Connexions",
  "servers.serverCard.connections.tuner": "Connexions · optimiseur : {word}",
  "servers.serverCard.connections.fallback":
    "Connexions · utilisées seulement pour les articles manquants",
  "servers.serverCard.quotaUsed": "Le quota est épuisé.",
  "servers.serverCard.forecast":
    "{when} · {days} jours restants à {rate} par jour",
  "servers.serverCard.forecast.renews": "Se renouvelle avant l'épuisement",
  "servers.serverCard.forecast.runsOut": "Épuisé le {date}",
  "servers.serverCard.test.aria": "Tester {name}",
  "servers.serverCard.edit.aria": "Modifier {name}",
  "servers.serverCard.tuningLog": "Journal d'optimisation",
  "servers.serverCard.tuningLog.aria": "Journal d'optimisation de {name}",
  "servers.serverCard.more": "Plus d'actions pour {name}",
  "servers.serverCard.requiredNote":
    "Il est obligatoire : les téléchargements sont en pause tant qu'il ne répond pas.",
  "servers.model.cost.block": "Coût du bloc · {amount}",
  "servers.model.cost.blockFor": "Coût du bloc · {amount} pour {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} utilisés",
  "servers.model.cost.monthly": "Coût mensuel · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB au quota complet",
  "servers.model.tuner.starting": "démarrage",
  "servers.model.tuner.probing": "sondage",
  "servers.model.tuner.holding": "maintien",
  "servers.model.tuner.settled": "stabilisé",
  "servers.model.tuner.idle": "en attente de travail",
  "servers.model.tuner.pinned": "fixé",
  "servers.model.tuner.at": "{word} à {n}",
  "servers.model.decision.start": "démarrer",
  "servers.model.decision.cap": "plafonner",
  "servers.model.decision.pin": "fixer",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "augmenter",
  "servers.model.decision.shrink": "réduire",
  "servers.model.decision.hold": "maintenir",
  "servers.model.down.retryNow": "Nouvelle tentative en cours.",
  "servers.model.down.retryIn": "Prochaine tentative dans {time}.",
  "servers.model.down.failed": "Échec de la connexion",
  "servers.model.down.askedNow": "Redemandé maintenant.",
  "servers.model.down.askedAt": "Redemandé à {at}, dans {time}.",
  "servers.model.down.skipped":
    "Serveur facultatif, ignoré depuis {since} après {failures, plural, one {# échec} other {# échecs}}. {when}",
  "servers.model.down.body":
    "Hors service depuis {since} après {failures, plural, one {# échec} other {# échecs}}. {retry} Vérifiez le nom d'utilisateur et le mot de passe, ou l'expiration du compte.",
  "servers.model.quota.block": "Quota par bloc · sans réinitialisation",
  "servers.model.quota": "Quota",
  "servers.model.quota.period":
    "{period, select, daily {Quota quotidien} weekly {Quota hebdomadaire} other {Quota mensuel}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Quota quotidien} weekly {Quota hebdomadaire} other {Quota mensuel}} · réinitialisation {reset}",
  "servers.testAlert.dns": "Serveur introuvable",
  "servers.testAlert.tcp": "Connexion impossible",
  "servers.testAlert.proxy": "Échec du proxy",
  "servers.testAlert.tls": "Échec de la connexion sécurisée",
  "servers.testAlert.auth": "Échec de l'authentification",
  "servers.testAlert.failed": "Le test a échoué",
  "servers.testAlert.error": "Le test n'a pas pu s'exécuter",
  "servers.testAlert.testing": "Test de la connexion…",
  "servers.testAlert.connected": "Connecté",
  "servers.testAlert.connectedIn": "Connecté en {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining : pris en charge (profondeur utilisée : {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining : non pris en charge (profondeur utilisée : {depth}).",
  "servers.endpoints.pipeline.ok": "Profondeur de pipelining {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining non pris en charge : profondeur {depth} sur {configured}. {reason}",
  "servers.testAlert.noRetention": "Le serveur n'indique pas sa rétention.",
  "servers.testAlert.retention":
    "Rétention : {days, plural, one {# jour} other {# jours}}.",
  "servers.testAlert.used":
    "Utilisé : {family}{address}{asSet, select, yes {, défini manuellement} other {}}",
  "servers.testAlert.familySet": "Famille d'adresses définie sur {family}",
  "servers.testAlert.proxyUsed": "Via le proxy SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Sans proxy",
  "servers.testAlert.certExpired": "certificat expiré le {date}",
  "servers.testAlert.certValid": "certificat valide jusqu'au {date}",
  "servers.tunerCard.title": "Décisions de l'optimiseur · {name}",
  "servers.tunerCard.sub":
    "Mesuré toutes les {seconds} s avec hystérésis ; les forçages fixent le nombre",
  "servers.tunerCard.pinned.aria": "Connexions fixées pour {name}",
  "servers.tunerCard.set": "Définir",
  "servers.tunerCard.set.aria": "Fixer {name} à ce nombre de connexions",
  "servers.tunerCard.mode.aria": "Mode d'optimisation",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Fixe",
  "servers.tunerCard.error.range": "Saisissez un entier de 1 à {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Saisissez un entier de 1 jusqu'au plafond",
  "servers.tunerCard.notRunning":
    "L'optimisation adaptative n'est pas active pour ce serveur.",
  "servers.tunerCard.disabled":
    "L'optimisation est suspendue tant que ce serveur est désactivé.",
  "servers.tunerCard.none": "Aucune décision d'optimisation pour l'instant.",
  "servers.tunerCard.table.aria": "Décisions d'optimisation de {name}",
  "servers.tunerCard.col.time": "Heure",
  "servers.tunerCard.col.connections": "Connexions",
  "servers.tunerCard.col.decision": "Décision",
  "servers.tunerCard.col.reason": "Raison",
  "servers.tunerCard.col.goodput": "Débit utile",
  "servers.tunerCard.fewer": "Afficher moins",
  "servers.tunerCard.older": "Afficher {count} de plus anciens",
  "servers.accountsCard.title": "Comptes partagés",
  "servers.accountsCard.sub":
    "Les entrées qui partagent un compte fournisseur se répartissent son quota de connexions",
  "servers.accountsCard.new": "Nouveau compte",
  "servers.accountsCard.none":
    "Aucun compte partagé. Donnez le même quota à deux entrées d'un même compte fournisseur en les ajoutant à un compte.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "aucun serveur pour l'instant",
  "servers.accountsCard.connections": "{used} / {max} connexions",
  "servers.accountsCard.edit": "Modifier le compte {name}",
  "servers.accountsCard.error.name": "Le nom du compte est obligatoire",
  "servers.accountsCard.error.max":
    "Un compte exige une limite de connexions partagée d'au moins 1",
  "servers.accountsCard.name": "Nom du compte",
  "servers.accountsCard.shared": "Connexions partagées",
  "servers.accountsCard.shared.hint": "Toutes ses entrées ensemble",
  "servers.accountsCard.members": "Serveurs de ce compte",
  "servers.accountsCard.addFirst": "Ajoutez d'abord un serveur.",
  "servers.accountsCard.save": "Enregistrer le compte",
  "servers.form.error.host": "Le nom d'hôte est obligatoire",
  "servers.form.error.port": "Le port doit être compris entre 1 et 65535",
  "servers.form.error.maxConns": "Au moins une connexion est requise",
  "servers.form.error.pipelineDepth":
    "La profondeur de pipeline doit être d'au moins 1",
  "servers.form.error.priority": "La priorité doit être un entier",
  "servers.form.error.retention": "La rétention ne peut pas être négative",
  "servers.form.error.providerGroup":
    "Le nom du groupe compte au plus 64 caractères",
  "servers.form.error.proxy":
    "Utilisez une adresse socks5://, par exemple socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Le nom du compte est obligatoire",
  "servers.form.error.accountMax":
    "Un compte exige une limite de connexions partagée d'au moins 1",
  "servers.form.error.costNegative": "Le coût ne peut pas être négatif",
  "servers.form.error.currency":
    "La devise doit être un code de trois lettres, comme USD",
  "servers.form.error.quotaNegative": "Le quota ne peut pas être négatif",
  "servers.form.error.quotaPeriod":
    "Choisissez quotidien, hebdomadaire ou mensuel pour un quota",
  "servers.form.error.weekday":
    "Le jour de la semaine doit être de dimanche à samedi",
  "servers.form.error.monthDay":
    "Le jour du mois doit être compris entre 1 et 28",
  "servers.serverForm.error.save": "Impossible d'enregistrer le serveur",
  "servers.serverForm.edit": "Modifier {name}",
  "servers.serverForm.description":
    "Enregistré seulement après un test réussi, sauf si vous enregistrez quand même",
  "servers.serverForm.saveChanges": "Enregistrer les modifications",
  "servers.serverForm.saveServer": "Enregistrer le serveur",
  "servers.serverForm.saveAnyway": "Enregistrer quand même",
  "servers.serverForm.name": "Nom affiché",
  "servers.serverForm.host": "Hôte",
  "servers.serverForm.port": "Port",
  "servers.serverForm.tls": "TLS avec validation du certificat",
  "servers.serverForm.username": "Nom d'utilisateur",
  "servers.serverForm.password": "Mot de passe",
  "servers.serverForm.password.stored":
    "Un mot de passe est enregistré. Il ne peut plus être affiché. Saisissez-en un nouveau pour le remplacer ; laissez ce champ inchangé pour le conserver.",
  "servers.serverForm.password.hint":
    "Stocké sur ce serveur et masqué dans l'interface ; le masquage n'est pas du chiffrement.",
  "servers.serverForm.password.show": "Afficher",
  "servers.serverForm.password.hide": "Masquer",
  "servers.serverForm.maxConns": "Connexions max.",
  "servers.serverForm.maxConns.hint":
    "Un plafond ; l'optimiseur trouve le meilleur nombre",
  "servers.serverForm.pipelineDepth": "Profondeur de pipeline",
  "servers.serverForm.ipVersion": "Famille d'adresses",
  "servers.serverForm.ipVersion.hint":
    "Automatique prend celle que préfère le système. Choisissez-en une quand l'autre a une route défaillante",
  "servers.serverForm.ipVersion.auto": "Automatique",
  "servers.serverForm.ipVersion.v4": "IPv4 uniquement",
  "servers.serverForm.ipVersion.v6": "IPv6 uniquement",
  "servers.serverForm.proxy": "Proxy SOCKS5",
  "servers.serverForm.proxy.placeholder":
    "Utiliser le proxy des serveurs de news",
  "servers.serverForm.proxy.hint":
    "socks5://[utilisateur:motdepasse@]hôte:port. Vide, utilise le proxy des serveurs de news des paramètres, s'il est défini. Le TLS reste de bout en bout",
  "servers.serverForm.role": "Rôle",
  "servers.serverForm.account": "Compte fournisseur",
  "servers.serverForm.account.hint":
    "Partager un quota avec d'autres entrées du même compte",
  "servers.serverForm.account.own": "Son propre compte",
  "servers.serverForm.account.new": "Nouveau compte partagé…",
  "servers.serverForm.group": "Groupe de fournisseur",
  "servers.serverForm.group.hint":
    "Les entrées du même groupe forment un seul fournisseur : un article que l'une signale manquant n'est pas redemandé aux autres. Les entrées d'un même compte partagé sont déjà groupées.",
  "servers.serverForm.whenDown": "Quand il est injoignable",
  "servers.serverForm.whenDown.hint":
    "Obligatoire met les téléchargements en pause jusqu'à ce qu'il réponde de nouveau. Facultatif l'ignore pendant un délai d'attente après des échecs de connexion répétés.",
  "servers.serverForm.whenDown.normal": "Le contourner",
  "servers.serverForm.whenDown.required":
    "Obligatoire : mettre les téléchargements en pause",
  "servers.serverForm.whenDown.optional": "Facultatif : l'ignorer un moment",
  "servers.serverForm.quota": "Quota",
  "servers.serverForm.quota.placeholder": "Aucun quota",
  "servers.serverForm.retention": "Rétention (jours)",
  "servers.serverForm.retention.hint":
    "Les articles plus anciens sont demandés à ce serveur après les autres ; 0 signifie inconnue ou illimitée",
  "servers.serverForm.skipRetention":
    "Ignorer les articles plus anciens que la rétention",
  "servers.serverForm.skipRetention.hint":
    "Désactivé, la rétention ne fait que décider de l'ordre. Activé, ce serveur n'est jamais interrogé pour un article plus ancien que sa rétention, et les requêtes vouées à l'échec ne sont pas faites. Elle exige une rétention supérieure à 0.",
  "servers.serverForm.quotaUnit": "Unité du quota",
  "servers.serverForm.quotaPeriod": "Période du quota",
  "servers.serverForm.period.none": "Aucun quota",
  "servers.serverForm.period.block": "Bloc (sans réinitialisation)",
  "servers.serverForm.period.daily": "Quotidien",
  "servers.serverForm.period.weekly": "Hebdomadaire",
  "servers.serverForm.period.monthly": "Mensuel",
  "servers.serverForm.resetsOn": "Réinitialisation le",
  "servers.serverForm.resetsDay": "Réinitialisation le jour du mois",
  "servers.serverForm.resetsDay.hint": "1 à 28",
  "servers.serverForm.priority": "Priorité",
  "servers.serverForm.priority.hint":
    "Les nombres les plus bas sont essayés en premier",
  "servers.serverForm.cost": "Coût",
  "servers.serverForm.cost.placeholder": "Aucun coût",
  "servers.serverForm.currency": "Devise",
  "servers.serverForm.costPer": "Le coût est",
  "servers.serverForm.costPer.block": "Payé une fois pour le quota",
  "servers.serverForm.costPer.month": "Payé chaque mois",
  "servers.endpoints.primaryLabel": "Libellé de cette adresse",
  "servers.endpoints.label": "Libellé",
  "servers.endpoints.label.hint":
    "Par exemple US ou EU. Affiché à côté de l'adresse dans les statistiques",
  "servers.endpoints.row": "Adresse alternative {n}",
  "servers.endpoints.add": "Ajouter une adresse alternative",
  "servers.endpoints.hint":
    "Un autre nom d'hôte ou port du même compte, par exemple l'autre région. Utilisée quand celle-ci échoue ou se comporte mal, dans la même limite de connexions",
  "servers.endpoints.makePrimary": "Rendre principale",
  "servers.endpoints.makePrimary.aria":
    "Rendre principale : adresse alternative {n}",
  "servers.endpoints.moveUp": "Monter l'adresse alternative {n}",
  "servers.endpoints.moveDown": "Descendre l'adresse alternative {n}",
  "servers.endpoints.remove": "Retirer l'adresse alternative {n}",
  "servers.endpoints.mode": "Utilisation des adresses",
  "servers.endpoints.mode.failover": "Basculement",
  "servers.endpoints.mode.failover.hint":
    "Chaque connexion utilise la première adresse saine. Quand elle échoue ou se comporte nettement moins bien, les connexions passent à la suivante, et reviennent dès que la première répond aux sondes depuis un moment",
  "servers.endpoints.mode.balance": "Répartition de charge",
  "servers.endpoints.mode.balance.hint":
    "Les connexions sont réparties entre les adresses saines selon ce que chacune délivre et sa fréquence d'erreurs. Une adresse en mauvais état n'en reçoit aucune tant qu'une sonde n'a pas réussi",
  "servers.endpoints.tuning": "Laisser l'optimisation réordonner les adresses",
  "servers.endpoints.tuning.hint":
    "Quand une alternative est durablement plus stable que la première ou a un débit nettement supérieur, l'optimisation la place en tête et note pourquoi. Vous pouvez l'annuler, ce qui conserve aussi l'ordre actuel",
  "servers.endpoints.spools": "Les adresses détiennent des articles différents",
  "servers.endpoints.spools.hint":
    "Désactivé pour les régions d'un même fournisseur : un article qu'une adresse dit manquant n'est pas redemandé aux autres. Activez quand ce sont des stockages distincts",
  "servers.endpoints.ceiling":
    "La limite de connexions et la limite partagée du compte comptent toutes les adresses ensemble, y compris quand les connexions passent de l'une à l'autre",
  "servers.endpoints.state.down": "Hors service",
  "servers.endpoints.state.using": "Utilisée",
  "servers.endpoints.state.balancing": "En rotation",
  "servers.endpoints.state.standby": "En attente",
  "servers.endpoints.weight": "Part {pct}",
  "servers.endpoints.downSince":
    "Hors service depuis {since} : {error}. Prochaine sonde {next}, {ok} réussies d'affilée",
  "servers.endpoints.fig.connections": "Connexions",
  "servers.endpoints.fig.data": "Données",
  "servers.endpoints.fig.articles": "Articles",
  "servers.endpoints.fig.answers":
    "{ok} trouvés, {missing} manquants, {failed} en échec",
  "servers.endpoints.fig.articles.title":
    "{pct} des réponses étaient « manquant »",
  "servers.endpoints.fig.latency": "Latence p95",
  "servers.endpoints.stats.aria": "Adresses de {name}",
  "servers.endpoints.stats.failover": "Adresses, basculement",
  "servers.endpoints.stats.balance": "Adresses, répartition de charge",
  "servers.serverCard.endpoints.failover": "{n} adresses, basculement",
  "servers.serverCard.endpoints.balance": "{n} adresses, répartition",
  "servers.form.error.endpointLabel": "Le libellé compte au plus 32 caractères",
  "servers.form.error.endpointTwice": "Cette adresse figure deux fois",
  "servers.replies.col.endpoint": "Adresse",
  "servers.testAlert.endpoints.allOk": "Les {n} adresses se connectent",
  "servers.testAlert.endpoints.failed":
    "{bad} adresses sur {n} ne se connectent pas",
  "servers.testAlert.endpoints.row.ok": "connecté en {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "sans TLS",
  "servers.endpointTuner.title": "Ordre des adresses de {name}",
  "servers.endpointTuner.sub":
    "L'optimisation place une adresse en tête seulement après qu'elle a été durablement meilleure que la première sur au moins 15 minutes (trois échantillons) : moins d'erreurs, plus stable ou débit nettement supérieur. Chaque changement indique ses chiffres",
  "servers.endpointTuner.none":
    "L'optimisation n'a pas modifié l'ordre des adresses",
  "servers.endpointTuner.locked":
    "L'ordre est verrouillé : l'optimisation le laisse tel quel",
  "servers.endpointTuner.table.aria":
    "Changements d'ordre des adresses de {name}",
  "servers.endpointTuner.col.order": "Nouvel ordre",
  "servers.endpointTuner.figure":
    "{name} : {requests} requêtes, {errors} erreurs, {speed} par connexion, hors service {downs} fois",
  "servers.endpointTuner.undone": "Annulé",
  "servers.endpointTuner.undo": "Annuler",
  "servers.endpointTuner.undo.aria":
    "Annuler le dernier réordonnancement des adresses de {name}",
  "servers.hours.title": "Heures du fournisseur de {name}",
  "servers.hours.sub":
    "Gonzo compare chaque jour de la semaine et chaque heure aux autres heures du serveur sur les 4 dernières semaines. Les jours et les heures sont dans le fuseau horaire du planning, {zone}",
  "servers.hours.server": "Serveur",
  "servers.hours.mode.label": "Heures du fournisseur de {name}",
  "servers.hours.mode.off": "Désactivé",
  "servers.hours.mode.suggest": "Suggérer seulement",
  "servers.hours.mode.apply": "Appliquer",
  "servers.hours.mode.hint.off":
    "Désactivé : les heures de ce serveur ne sont pas examinées et rien n'est modifié",
  "servers.hours.mode.hint.suggest":
    "Suggérer seulement : les mauvaises heures sont affichées ici et rien n'est modifié",
  "servers.hours.mode.hint.apply":
    "Appliquer : pendant une mauvaise heure, ce serveur perd en priorité pour les nouveaux articles et les autres serveurs sont utilisés en premier ; chaque changement est consigné et peut être annulé",
  "servers.hours.hold": "Suspendre ce serveur pendant les mauvaises heures",
  "servers.hours.hold.hint":
    "Au lieu de seulement baisser sa priorité. Un serveur suspendu est quand même interrogé pour les articles qu'aucun autre serveur n'a, et n'est jamais suspendu quand aucun autre serveur ne peut prendre sa place",
  "servers.hours.notEnough.title": "Pas encore assez de données",
  "servers.hours.notEnough.body":
    "{days} jours d'historique pour l'instant. Gonzo en demande environ 3 semaines, et au moins 6 jours et heures de la semaine avec 3 observations ou plus chacun, avant de marquer quoi que ce soit",
  "servers.hours.now.none":
    "{day} {hour} n'est pas une mauvaise heure pour ce serveur",
  "servers.hours.now.lowered":
    "{day} {hour} est une mauvaise heure : la priorité de ce serveur est baissée jusqu'à sa fin",
  "servers.hours.now.held":
    "{day} {hour} est une mauvaise heure : ce serveur est suspendu jusqu'à sa fin",
  "servers.hours.now.wouldLower":
    "{day} {hour} est une mauvaise heure. Avec Appliquer, la priorité de ce serveur serait baissée",
  "servers.hours.now.wouldHold":
    "{day} {hour} est une mauvaise heure. Avec Appliquer, ce serveur serait suspendu",
  "servers.hours.now.blocked":
    "{day} {hour} est une mauvaise heure, mais rien n'est modifié : aucun autre serveur ne pourrait prendre le relais à cette heure",
  "servers.hours.grid.region": "Carte jour de la semaine par heure de {name}",
  "servers.hours.grid.aria":
    "Heures du fournisseur de {name}, jour de la semaine par heure en {zone}. Les flèches déplacent, Entrée sélectionne une heure",
  "servers.hours.corner": "Jour et heure",
  "servers.hours.legend.aria": "Signification des cellules",
  "servers.hours.kind.none": "Aucune donnée",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Lent",
  "servers.hours.kind.failing": "En échec",
  "servers.hours.kind.both": "Lent et en échec",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "É",
  "servers.hours.glyph.both": "LÉ",
  "servers.hours.cell.detail":
    "{speed} contre {typical} habituellement, {failed} des articles en échec, observé {n} fois",
  "servers.hours.cell.aria": "{day} {hour} : {state}. {detail}",
  "servers.hours.detail.none":
    "Sélectionnez une heure sur la carte pour voir ses chiffres",
  "servers.hours.detail.title": "{day}, de {from} à {to}",
  "servers.hours.detail.noData":
    "Le serveur a livré trop peu pendant cette heure, ces 4 dernières semaines, pour en tirer une conclusion",
  "servers.hours.detail.speed": "Vitesse pendant le transfert",
  "servers.hours.detail.fail": "Articles en échec",
  "servers.hours.detail.obs": "Observé",
  "servers.hours.detail.vs": "{value} (habituel {typical})",
  "servers.hours.detail.obsValue": "{n} fois en 4 semaines",
  "servers.hours.detail.fine":
    "Non marquée : cette heure est proche des autres heures du serveur",
  "servers.hours.rule.button": "Convertir en règle du planificateur",
  "servers.hours.rule.aria":
    "Convertir en règle du planificateur : {day}, de {from} à {to} pour {name}",
  "servers.hours.rule.hint":
    "Ajoute une règle qui désactive le serveur le {day}, de {from} à {to}",
  "servers.hours.rule.added":
    "Règle du planificateur « {name} » ajoutée. Modifiez-la ou retirez-la dans Paramètres, Planning",
  "servers.hours.marked.title": "Heures marquées comme moins bonnes",
  "servers.hours.marked.none":
    "Aucun jour et heure de la semaine n'est marqué comme nettement moins bon pour ce serveur",
  "servers.hours.marked.aria": "Heures marquées comme moins bonnes pour {name}",
  "servers.hours.col.when": "Jour et heure",
  "servers.hours.col.kind": "Type",
  "servers.hours.col.change": "Changement",
  "servers.hours.log.title": "Changements faits par l'optimisation",
  "servers.hours.log.none":
    "L'optimisation n'a rien changé pour les heures de ce serveur",
  "servers.hours.log.aria": "Changements des heures du fournisseur de {name}",
  "servers.hours.change.lower": "Priorité baissée",
  "servers.hours.change.hold": "Suspendu",
  "servers.hours.change.restore": "Terminé",
  "servers.hours.undone": "Annulé",
  "servers.hours.undo": "Annuler",
  "servers.hours.undo.aria":
    "Annuler le changement des heures du fournisseur de {name} ; le serveur passe en mode suggestion seulement",
  "sources.add": "Ajouter une source",
  "sources.add.nzb": "Serveur Usenet",
  "sources.add.debrid": "Compte Debrid",
  "sources.add.remote": "Source distante",
  "sources.add.http": "Identifiants d’un site web",
  "sources.col.source": "Source",
  "sources.col.kind": "Protocole",
  "sources.col.state": "État",
  "sources.col.speed": "Vitesse",
  "sources.col.conns": "Connexions ou pairs",
  "sources.col.quota": "Quota",
  "sources.col.error": "Dernière erreur",
  "sources.col.enabled": "Actif",
  "sources.detail": "Source sélectionnée",
  "sources.empty.title": "Aucune source pour l’instant",
  "sources.empty.description":
    "Ajoutez un serveur Usenet, un compte Debrid ou une source distante pour que Gonzo ait de quoi télécharger.",
  "sources.empty.filtered": "Aucune source ne correspond à ces filtres",
  "sources.filter.all": "Toutes",
  "sources.filter.kind": "Protocole",
  "sources.filter.state": "État",
  "sources.quota.bytes": "{used} sur {limit}",
  "sources.quota.slots": "{used} sur {limit} emplacements",
  "sources.rename": "Renommer",
  "sources.rename.invalid": "Le nom est vide ou trop long.",
  "sources.rename.label": "Nom",
  "sources.settings.title": "Réglages du protocole",
  "sources.settings.sub":
    "Limites partagées, classement et règles d’un protocole entier",
  "sources.stat.of": "sur {total} fonctionnent",
  "sources.stat.peers": "{n} pairs",
  "sources.stat.problems": "{slow} lentes · {down} en panne",
  "sources.stat.remote": "Distantes et web",
  "sources.stat.servers": "{n} serveurs · {conns} connexions",
  "sources.stat.sources": "Sources",
  "sources.stat.working": "{n} fonctionnent",
  "sources.sub": "{up} sources sur {total} fonctionnent",
  "sources.switch": "Activer ou désactiver {name}",
  "sources.table": "Sources",
  "sources.torrentNetwork": "Réseau torrent",
  "sources.reason.switched_off": "Désactivée",
  "sources.reason.unavailable":
    "Cette version n’a pas de client pour ce protocole",
  "sources.reason.server_down":
    "En panne après {failures} échecs, nouvel essai à {time}",
  "sources.reason.erroring": "{n} erreurs durant la dernière heure",
  "sources.reason.high_latency": "Réponses lentes (p95 {ms} ms)",
  "sources.reason.other": "Voir la source pour les détails",
  "sources.reason.path_down":
    "Le chemin réseau est coupé, les torrents sont retenus",
  "sources.reason.premium_expired": "Le premium est terminé",
  "sources.reason.protocol_disabled":
    "{protocol} est désactivé dans les réglages des protocoles",
  "sources.reason.rate_limited": "Limitée jusqu’à {time}",
  "sources.reason.service_down":
    "Le service est en panne, nouvel essai à {time}",
  "sources.reason.slots_full": "{used} sur {limit} emplacements utilisés",
  "sources.reason.token_refused": "Le service a refusé le jeton",
  "sources.reason.unreachable": "Injoignable",
  "sources.error.auth_failed": "Authentification refusée",
  "sources.error.connection_lost": "Connexion perdue",
  "sources.error.connection_refused": "Connexion refusée",
  "sources.error.dns_failed": "Résolution du nom échouée",
  "sources.error.failed": "Échec",
  "sources.error.path_down": "Chemin réseau coupé",
  "sources.error.rate_limited": "Débit limité",
  "sources.error.timeout": "Délai dépassé",
  "sources.error.tls_failed": "TLS échoué",
} satisfies Record<keyof typeof servers, string>;
