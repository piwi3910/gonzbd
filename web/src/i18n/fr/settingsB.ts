import type { settingsB } from "../en/settingsB.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frSettingsB = {
  "settings.import.neverMigrated": "Jamais migré, par conception",
  "settings.import.queueAndHistory": "File d'attente et historique",
  "settings.import.summaryMore": "{list}, {count} de plus",
  "settings.importPage.backupMade":
    "Une sauvegarde nommée {name} a d'abord été créée. ",
  "settings.importPage.cancel": "Annuler l'import",
  "settings.importPage.changeHost":
    "Remplacez l'hôte dans les applications qui utilisent l'API par celui-ci pour qu'elles utilisent Gonzo.",
  "settings.importPage.check.connected": "Connecté.",
  "settings.importPage.check.failed": "Échec.",
  "settings.importPage.check.ok": "OK.",
  "settings.importPage.check.problem": "Problème.",
  "settings.importPage.check.skipped": "Ignoré.",
  "settings.importPage.checks.folders": "Vérifications des dossiers",
  "settings.importPage.checks.servers":
    "Vérifications de connexion aux serveurs",
  "settings.importPage.chooseFile":
    "Choisissez d'abord votre fichier sabnzbd.ini.",
  "settings.importPage.col.item": "Élément",
  "settings.importPage.col.outcome": "Résultat",
  "settings.importPage.eyebrow": "Configuration",
  "settings.importPage.finished": "Import terminé.",
  "settings.importPage.imported": "Ce qui a été importé",
  "settings.importPage.kind.apiKey": "Clé d'API",
  "settings.importPage.kind.category": "Catégorie",
  "settings.importPage.kind.folder": "Dossier",
  "settings.importPage.kind.rssFeed": "Flux RSS",
  "settings.importPage.kind.server": "Serveur",
  "settings.importPage.kind.speedLimit": "Limite de vitesse",
  "settings.importPage.last.noRollback":
    "Il ne peut plus être annulé, car des paramètres ont changé depuis.",
  "settings.importPage.last.sub": "Appliqué {when}.",
  "settings.importPage.last.title": "Dernier import",
  "settings.importPage.preview": "Prévisualiser l'import",
  "settings.importPage.progress": "Progression",
  "settings.importPage.reading": "Lecture…",
  "settings.importPage.rollback": "Annuler cet import",
  "settings.importPage.rollbackFailed": "Impossible d'annuler : {error}",
  "settings.importPage.step.apply": "Appliquer",
  "settings.importPage.step.mapPaths": "Faire correspondre les chemins",
  "settings.importPage.step.review": "Vérifier",
  "settings.importPage.step.upload": "Envoyer sabnzbd.ini",
  "settings.importPage.sub":
    "Rien n'est enregistré avant que vous n'appliquiez. Une copie de restauration de vos paramètres actuels est conservée.",
  "settings.importPage.title": "Importer depuis SABnzbd",
  "settings.importPage.unavailable.body":
    "L'import SABnzbd n'est pas disponible sur ce serveur.",
  "settings.importPage.unavailable.title": "L'import n'est pas disponible",
  "settings.importPage.undo":
    "Annulez à tout moment depuis Paramètres › Sauvegarde et import.",
  "settings.importPage.upload.aria": "Envoyer sabnzbd.ini",
  "settings.importPage.upload.label":
    "Fichier de configuration SABnzbd (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Reprend les serveurs, catégories, clés d'API, flux RSS avec leurs filtres, trieurs, dossiers et la limite de vitesse d'un fichier sabnzbd.ini. Votre file d'attente et votre historique ne sont pas importés et aucun script n'est exécuté.",
  "settings.importPage.upload.title": "Envoyer votre configuration",
  "settings.importPage.wrong": "Une erreur s'est produite",
  "settings.importReview.all.caption":
    "Chaque paramètre SABnzbd et ce qu'il devient",
  "settings.importReview.all.summary":
    "Tous les paramètres du fichier ({count})",
  "settings.importReview.apply":
    "Appliquer {count, plural, one {# paramètre} other {# paramètres}}",
  "settings.importReview.categories.aria": "Catégories du fichier",
  "settings.importReview.categories.title": "Catégories",
  "settings.importReview.category.changes": "Modifie {list}",
  "settings.importReview.category.changes.fallback": "la catégorie",
  "settings.importReview.category.completeFolder": "(dossier terminé)",
  "settings.importReview.category.import.aria": "Importer la catégorie {name}",
  "settings.importReview.col.action": "Action",
  "settings.importReview.col.category": "Catégorie",
  "settings.importReview.col.check": "Vérification",
  "settings.importReview.col.connections": "Connexions",
  "settings.importReview.col.detail": "Détail",
  "settings.importReview.col.feed": "Flux",
  "settings.importReview.col.folder": "Dossier",
  "settings.importReview.col.import": "Importer",
  "settings.importReview.col.key": "Clé",
  "settings.importReview.col.mapsTo": "Correspond à",
  "settings.importReview.col.result": "Résultat",
  "settings.importReview.col.rules": "Règles",
  "settings.importReview.col.sabPath": "Chemin SABnzbd",
  "settings.importReview.col.scope": "Portée",
  "settings.importReview.col.server": "Serveur",
  "settings.importReview.col.setting": "Paramètre",
  "settings.importReview.col.status": "Statut",
  "settings.importReview.conflicts.title": "À examiner avant d'appliquer",
  "settings.importReview.count.category":
    "{count, plural, one {# catégorie} other {# catégories}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# serveur en double} other {# serveurs en double}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# flux RSS} other {# flux RSS}}",
  "settings.importReview.count.key":
    "{count, plural, one {# clé} other {# clés}}",
  "settings.importReview.count.path":
    "{count, plural, one {# chemin} other {# chemins}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# chemin à faire correspondre} other {# chemins à faire correspondre}}",
  "settings.importReview.count.server":
    "{count, plural, one {# serveur} other {# serveurs}}",
  "settings.importReview.dup.addSecond": "Ajouter comme seconde entrée",
  "settings.importReview.dup.replace": "Remplacer l'actuelle",
  "settings.importReview.dup.skip": "Ignorer, garder l'actuelle",
  "settings.importReview.endNote":
    "Une sauvegarde de vos paramètres actuels est créée d'abord et listée sous Paramètres › Sauvegarde et import. Annulez-y à tout moment.",
  "settings.importReview.failed": "L'import a échoué",
  "settings.importReview.feed.alreadyHere": "Déjà présent sous le nom {name}",
  "settings.importReview.feed.alreadyHere.fallback": "un flux",
  "settings.importReview.feed.import.aria": "Importer le flux {name}",
  "settings.importReview.feed.new": "Nouveau",
  "settings.importReview.feed.newOff": "Nouveau, désactivé",
  "settings.importReview.feed.notImported": "Non importé, {reason}",
  "settings.importReview.feeds.aria": "Flux RSS du fichier",
  "settings.importReview.feeds.sub":
    "Les adresses sont masquées ici, car elles contiennent la clé de votre indexeur. Les flux gardent leur état activé ou désactivé, et ce qu'ils listent actuellement est marqué comme vu, donc rien n'est téléchargé à leur premier passage.",
  "settings.importReview.feeds.title": "Flux RSS",
  "settings.importReview.importing": "Import en cours…",
  "settings.importReview.item.changed": "modifié",
  "settings.importReview.item.supported": "pris en charge",
  "settings.importReview.key.import.aria": "Importer la clé {scope}",
  "settings.importReview.key.replaces": "Remplace la clé actuelle",
  "settings.importReview.key.same": "Identique à l'actuelle",
  "settings.importReview.keys.aria": "Clés d'API du fichier",
  "settings.importReview.keys.sub":
    "Conservées pour que les applications utilisant l'API continuent de fonctionner une fois leur hôte changé",
  "settings.importReview.keys.title": "Clés d'API",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Ces paramètres SABnzbd n'ont pas d'équivalent dans Gonzo ou sortent du périmètre",
  "settings.importReview.notImported.title": "Non importés",
  "settings.importReview.note.noTls": "sans TLS",
  "settings.importReview.note.priority": "priorité {n}",
  "settings.importReview.note.role": "rôle {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "utilisateur {name}",
  "settings.importReview.nothingSelected": "Rien de sélectionné",
  "settings.importReview.path.free": " · {size} libres",
  "settings.importReview.path.mapsTo.aria": "Correspondance pour {path}",
  "settings.importReview.path.notMapped": "Sans correspondance",
  "settings.importReview.path.placeholder": "Choisir un dossier",
  "settings.importReview.paths.aria": "Dossiers à faire correspondre",
  "settings.importReview.paths.sub":
    "Les dossiers de SABnzbd viennent d'une autre machine ou d'un autre conteneur. Associez chacun à un dossier où Gonzo peut écrire.",
  "settings.importReview.paths.title": "Chemins",
  "settings.importReview.scope.main": "Accès complet",
  "settings.importReview.scope.nzb": "Ajout uniquement",
  "settings.importReview.server.addAs": "Ajouter sous le nom {name}",
  "settings.importReview.server.addFallback":
    "Ajouter comme serveur de secours, priorité {n}",
  "settings.importReview.server.cannotBeImported": "ne peut pas être importé",
  "settings.importReview.server.cannotImport": "Import impossible",
  "settings.importReview.server.changes": "Modifie {list}",
  "settings.importReview.server.duplicate.aria":
    "Action pour le doublon {name}",
  "settings.importReview.server.import.aria": "Importer le serveur {name}",
  "settings.importReview.server.matches": "Correspond à {name}",
  "settings.importReview.server.matches.fallback": "un serveur",
  "settings.importReview.server.new": "Nouveau",
  "settings.importReview.servers.aria": "Serveurs du fichier",
  "settings.importReview.servers.sub":
    "Les mots de passe restent masqués ; ils sont importés tels quels",
  "settings.importReview.servers.title": "Serveurs",
  "settings.importReview.speed.apply": "Appliquer la limite de vitesse",
  "settings.importReview.speed.noLimit": "aucune limite",
  "settings.importReview.speed.none": "aucune",
  "settings.importReview.speed.sub": "La limite SABnzbd {raw} devient {limit}",
  "settings.importReview.speed.subCurrent":
    "La limite SABnzbd {raw} devient {limit} (actuellement {current})",
  "settings.importReview.speed.title": "Limite de vitesse",
  "settings.importReview.stat.allSupported": "Tout est pris en charge",
  "settings.importReview.stat.needsDecision": "Nécessite une décision",
  "settings.importReview.stat.notSupported": "Non pris en charge",
  "settings.importReview.stat.nothingWaits": "Rien n'attend votre décision",
  "settings.importReview.stat.settings": "paramètres",
  "settings.importReview.stat.willImport": "Sera importé",
  "settings.importReview.stillSab.body":
    "Importer les clés d'API ne les déplace pas. Après l'application, remplacez l'hôte dans chaque application par celui-ci, ou arrêtez SABnzbd et donnez son port à Gonzo.",
  "settings.importReview.stillSab.title":
    "Les applications utilisant l'API pointent toujours vers SABnzbd",
  "settings.integrationsPane.addFolder": "Ajouter un dossier supplémentaire",
  "settings.integrationsPane.addMapping":
    "Ajouter une autre correspondance de chemin",
  "settings.integrationsPane.anotherPath": "Autre chemin",
  "settings.integrationsPane.anotherPath.hint":
    "Le chemin Gonzo le plus long qui correspond l'emporte",
  "settings.integrationsPane.clientsSeen": "Clients vus",
  "settings.integrationsPane.clientsSeen.hint":
    "Outils ayant appelé l'API au cours des {hours} dernières h",
  "settings.integrationsPane.description":
    "D'autres outils joignent Gonzo via son API à {where}, avec la clé ci-dessous.",
  "settings.integrationsPane.extraFolder": "Dossier supplémentaire",
  "settings.integrationsPane.extraFolder.n": "Dossier supplémentaire {n}",
  "settings.integrationsPane.extraFolders":
    "Dossiers supplémentaires d'où l'API peut ajouter des fichiers",
  "settings.integrationsPane.extraFolders.hint":
    "En plus des dossiers surveillé, incomplet et terminé ; pour les outils qui ajoutent des fichiers NZB par chemin",
  "settings.integrationsPane.gonzoPath.n": "Chemin Gonzo {n}",
  "settings.integrationsPane.host": "hôte {host}, port {port}",
  "settings.integrationsPane.keysFailed":
    "Impossible de charger les clés d'API",
  "settings.integrationsPane.lastSeen": "Dernière activité : {list}",
  "settings.integrationsPane.noClient": "Aucun client vu pour l'instant",
  "settings.integrationsPane.noneYet": "Aucun pour l'instant",
  "settings.integrationsPane.pathSeen": "Chemin vu par l'outil",
  "settings.integrationsPane.pathSeen.hint":
    "Quand le conteneur de l'outil monte les téléchargements ailleurs",
  "settings.integrationsPane.pathSeen.n": "Chemin vu par l'outil {n}",
  "settings.integrationsPane.removeFolder":
    "Retirer le dossier supplémentaire {n}",
  "settings.integrationsPane.removeMapping":
    "Retirer la correspondance de chemin {n}",
  "settings.integrationsPane.report": "Signaler les échecs",
  "settings.integrationsPane.report.hint":
    "Les tâches échouées sont signalées comme échouées via l'API, afin que l'outil qui les a ajoutées puisse choisir une autre release",
  "settings.integrationsPane.save.aria":
    "Enregistrer les paramètres d'accès à l'API",
  "settings.integrationsPane.saved": "Paramètres d'accès à l'API enregistrés",
  "settings.integrationsPane.settingsFailed":
    "Impossible de charger ces paramètres",
  "settings.integrationsPane.title": "Accès à l'API",
  "settings.kioskDialogs.copyFailed": "Impossible de copier",
  "settings.kioskDialogs.copyFailed.body":
    "Sélectionnez le lien et copiez-le à la main.",
  "settings.kioskDialogs.copyLink": "Copier le lien",
  "settings.kioskDialogs.link.description":
    "Copiez-le maintenant. Il n'est affiché qu'une fois ; Gonzo n'en garde qu'une empreinte et ne peut plus l'afficher.",
  "settings.kioskDialogs.link.hint":
    "Ouvrez-le une fois sur l'écran. Il se connecte en tant que lecteur, puis retire le jeton de l'adresse.",
  "settings.kioskDialogs.link.hintRotated":
    "L'ancien lien ne fonctionne plus et le kiosque a été déconnecté. Ouvrez celui-ci sur l'écran.",
  "settings.kioskDialogs.link.label": "Lien de connexion",
  "settings.kioskDialogs.link.title": "Lien de connexion pour {username}",
  "settings.kioskDialogs.linkCopied": "Lien copié",
  "settings.kioskDialogs.newLink.title":
    "Nouveau lien de connexion pour {username}",
  "settings.kioskDialogs.revoke.action": "Révoquer le jeton",
  "settings.kioskDialogs.revoke.body":
    "{username} est déconnecté immédiatement et ne peut plus se connecter tant que vous n'avez pas renouvelé le jeton pour créer un nouveau lien.",
  "settings.kioskDialogs.revoke.title": "Révoquer le jeton de {username} ?",
  "settings.kioskDialogs.revoked": "Le jeton de {username} a été révoqué",
  "settings.kioskDialogs.rotate.action": "Renouveler le jeton",
  "settings.kioskDialogs.rotate.body":
    "Le lien actuel cesse de fonctionner et {username} est déconnecté immédiatement. Vous obtenez un nouveau lien à ouvrir sur l'écran.",
  "settings.kioskDialogs.rotate.title": "Renouveler le jeton de {username} ?",
  "settings.mcp.access": "Accès",
  "settings.mcp.access.hint":
    "Envoyez une clé avec la portée MCP (clés d'API par application) ou un jeton personnel (jetons d'API personnels) dans un en-tête Bearer. Rien d'autre n'est accepté, pas même dans l'adresse.",
  "settings.mcp.address": "Adresse",
  "settings.mcp.address.hint":
    "Donnez cette adresse au client MCP de l'assistant",
  "settings.mcp.claudeCode": "Claude Code : l'ajouter depuis un terminal",
  "settings.mcp.claudeConfig": "Claude Code : entrée mcpServers (.mcp.json)",
  "settings.mcp.description":
    "Permet à un assistant IA de lire la file d'attente, l'historique et la raison pour laquelle une tâche attend ou a échoué. Il ne fait que lire : rien ici ne peut modifier la file d'attente, et les secrets sont retirés de chaque réponse.",
  "settings.mcp.desktop":
    "Le fichier de configuration de Claude Desktop lance des programmes locaux et n'a pas de champ pour un en-tête ; connectez-le donc via un programme qui transmet à cette adresse. Remplacez YOUR_KEY_OR_TOKEN par la clé ou le jeton.",
  "settings.mcp.enable": "Activer le serveur MCP",
  "settings.mcp.enable.hint":
    "Désactivé par défaut. Tant qu'il l'est, l'adresse répond 404.",
  "settings.mcp.generic": "Tout client : adresse et en-tête",
  "settings.mcp.loadFailed":
    "Impossible de charger les paramètres du serveur MCP",
  "settings.mcp.off": "Le serveur MCP est désactivé",
  "settings.mcp.on": "Le serveur MCP est activé",
  "settings.mcp.saveFailed":
    "Impossible d'enregistrer les paramètres du serveur MCP",
  "settings.mcp.title": "Serveur MCP",
  "settings.mcp.tools": "Outils : {tools}",
  "settings.qbit.address": "Adresse",
  "settings.qbit.address.hint":
    "Ajoutez Gonzo comme client de téléchargement qBittorrent dans l'application avec ces valeurs",
  "settings.qbit.credentials": "Connexion",
  "settings.qbit.enable": "Activer l'API compatible qBittorrent",
  "settings.qbit.enable.hint":
    "Activée par défaut. Tant qu'elle est désactivée, l'API répond 404.",
  "settings.qbit.host": "Hôte",
  "settings.qbit.keys":
    "Nom d'utilisateur : n'importe lequel. Mot de passe : une clé d'API (principale ou par application ; sa portée limite ce que l'application peut faire).",
  "settings.qbit.loadFailed":
    "Impossible de charger les réglages de l'API qBittorrent",
  "settings.qbit.off": "L'API compatible qBittorrent est désactivée",
  "settings.qbit.on": "L'API compatible qBittorrent est activée",
  "settings.qbit.port": "Port",
  "settings.qbit.saveFailed":
    "Impossible d'enregistrer les réglages de l'API qBittorrent",
  "settings.qbit.urlBase": "Base de l'URL",
  "settings.qbit.urlBase.empty": "(vide)",
  "settings.metricsSection.description":
    "Format Prometheus sur /metrics pour Grafana ou tout autre collecteur",
  "settings.metricsSection.expose": "Exposer /metrics",
  "settings.metricsSection.expose.hint":
    "Nécessite la clé des métriques, ou aucune depuis le réseau de confiance",
  "settings.metricsSection.getDashboard": "Obtenir le JSON du tableau de bord",
  "settings.metricsSection.grafana": "Tableau de bord Grafana",
  "settings.metricsSection.grafana.aria": "Adresse de Grafana",
  "settings.metricsSection.grafana.hint": "Lien affiché dans Diagnostics",
  "settings.metricsSection.grafanaCleared": "Adresse de Grafana effacée",
  "settings.metricsSection.grafanaSaved": "Adresse de Grafana enregistrée",
  "settings.metricsSection.loadFailed":
    "Impossible de charger les paramètres des métriques",
  "settings.metricsSection.off": "/metrics est désactivé",
  "settings.metricsSection.on": "/metrics est activé",
  "settings.metricsSection.saveFailed":
    "Impossible d'enregistrer les paramètres des métriques",
  "settings.metricsSection.title": "Métriques",
  "settings.metricsSection.trusted": "Réseau de confiance",
  "settings.metricsSection.trusted.aria":
    "Le réseau de confiance n'a pas besoin de clé",
  "settings.metricsSection.trusted.hint":
    "Les adresses locales lisent /metrics sans clé. Derrière un proxy, déclarez-le d'abord comme proxy de confiance",
  "settings.model.noLimit": "Aucune limite",
  "settings.model.pp.downloadOnly": "Téléchargement uniquement",
  "settings.model.pp.repairExtract": "Réparer et extraire",
  "settings.model.pp.repairExtractDelete":
    "Réparer, extraire, supprimer les archives",
  "settings.model.pp.repairOnly": "Réparer uniquement",
  "settings.model.ppShort.downloadOnly": "Téléchargement seul",
  "settings.model.ppShort.repairExtract": "Réparer, extraire",
  "settings.model.ppShort.repairExtractDelete": "Réparer, extraire, suppr.",
  "settings.model.ppShort.repairOnly": "Réparer seul",
  "settings.model.priority.force": "Forcée",
  "settings.model.priority.high": "Haute",
  "settings.model.priority.low": "Basse",
  "settings.model.priority.normal": "Normale",
  "settings.networkPane.listen": "Adresse d'écoute",
  "settings.networkPane.listen.hint":
    "Définie avec GONZO_LISTEN ; la modifier nécessite un redémarrage",
  "settings.networkPane.news.description":
    "Un proxy SOCKS5 pour les connexions aux serveurs de news. Un serveur peut avoir son propre proxy dans ses paramètres, qui l'emporte sur celui-ci. Le TLS reste de bout en bout : le certificat du serveur est vérifié par rapport au nom du serveur de news",
  "settings.networkPane.news.footerNote":
    "Les serveurs se reconnectent immédiatement via ce proxy",
  "settings.networkPane.news.hint":
    "socks5://, avec user:password@ s'il demande une authentification. Le mot de passe est masqué ici, ce qui le cache à la vue mais n'est pas du chiffrement. Laissez vide pour aucun",
  "settings.networkPane.news.removed": "Proxy des serveurs de news retiré",
  "settings.networkPane.news.save": "Enregistrer le proxy des serveurs de news",
  "settings.networkPane.news.saved": "Proxy des serveurs de news enregistré",
  "settings.networkPane.news.title": "Proxy des serveurs de news",
  "settings.networkPane.proxyAddress": "Adresse du proxy",
  "settings.networkPane.publicUrl": "URL publique",
  "settings.networkPane.publicUrl.hint":
    "L'adresse à laquelle on joint Gonzo. Les clés d'accès (passkeys) en ont besoin derrière un proxy inverse. S'applique après un redémarrage",
  "settings.networkPane.publicUrl.locked":
    "Définie avec GONZO_PUBLIC_URL ou le fichier de configuration ; modifiez-la là",
  "settings.networkPane.restartBody":
    "Les proxys de confiance et l'URL publique sont lus au démarrage de Gonzo. Les valeurs enregistrées diffèrent de celles en cours d'utilisation.",
  "settings.verifyTls.title": "Vérification des certificats",
  "settings.verifyTls.description":
    "Chaque appel vérifie le certificat du serveur. Ne la désactivez que pour une cible à certificat auto-signé en laquelle vous avez confiance ; l’appel reste chiffré, mais tout certificat est accepté.",
  "settings.verifyTls.class.indexers": "Indexeurs",
  "settings.verifyTls.class.webhooks": "Webhooks",
  "settings.verifyTls.class.remote": "Sources distantes",
  "settings.verifyTls.hint.indexers":
    "Recherches et téléchargements auprès de vos indexeurs et de Prowlarr. Seule l’adresse propre de l’indexeur est concernée.",
  "settings.verifyTls.hint.webhooks":
    "Appels vers vos webhooks de notification. Seule l’adresse propre du webhook est concernée.",
  "settings.verifyTls.hint.remote":
    "Sources distantes FTPS, WebDAV et S3. Un certificat épinglé sur une source doit toujours correspondre.",
  "settings.verifyTls.confirm": "Je comprends le risque",
  "settings.verifyTls.confirm.hint":
    "Les appels pour {classes} accepteront n’importe quel certificat : quelqu’un sur le trajet pourrait les lire ou les modifier et voir les clés qu’ils portent.",
  "settings.verifyTls.save": "Enregistrer la vérification des certificats",
  "settings.verifyTls.saved": "Vérification des certificats enregistrée",
  "settings.verifyTls.footerNote":
    "Les services debrid, la vérification des mises à jour, l’installation de plugins et les destinations de sauvegarde vérifient toujours. Chaque changement est consigné dans le journal d’activité.",
  "settings.verifyTls.warning.title":
    "La vérification des certificats est désactivée",
  "settings.verifyTls.warning.body":
    "Les certificats ne sont pas vérifiés pour {classes}. {count, plural, other {Ces appels acceptent n’importe quel certificat tant que vous ne réactivez pas la vérification.}}",
  "settings.networkPane.restartTitle":
    "Redémarrez Gonzo pour appliquer ces paramètres",
  "settings.networkPane.reverse.description":
    "Ce que Gonzo croit du proxy placé devant lui",
  "settings.networkPane.reverse.footerNote":
    "S'applique après le redémarrage de Gonzo",
  "settings.networkPane.reverse.save":
    "Enregistrer les paramètres du proxy inverse",
  "settings.networkPane.reverse.saved":
    "Paramètres du proxy inverse enregistrés",
  "settings.networkPane.reverse.title": "Proxy inverse",
  "settings.networkPane.trusted": "Proxys de confiance",
  "settings.networkPane.trusted.hint":
    "Adresses ou plages CIDR, une par ligne, dont les X-Forwarded-For et X-Forwarded-Proto sont crus. S'applique après un redémarrage",
  "settings.networkPane.trusted.locked":
    "Définis avec GONZO_TRUSTED_PROXIES ou le fichier de configuration ; modifiez-les là",
  "settings.networkPane.web.description":
    "Un proxy pour la récupération des liens, les webhooks et la recherche de mises à jour. Les serveurs Usenet ne passent pas par lui, voir le proxy des serveurs de news ci-dessous",
  "settings.networkPane.web.footerNote": "S'applique immédiatement",
  "settings.networkPane.web.hint":
    "http://, https:// ou socks5://, avec user:password@ s'il demande une authentification. Laissez vide pour aucun",
  "settings.networkPane.web.removed": "Proxy des requêtes web retiré",
  "settings.networkPane.web.save": "Enregistrer le proxy des requêtes web",
  "settings.networkPane.web.saved": "Proxy des requêtes web enregistré",
  "settings.networkPane.web.title": "Proxy des requêtes web",
  "settings.networkPane.what": "les paramètres réseau",
  "settings.notifLog.event.backupUploadFailed":
    "Échec de l'envoi de la sauvegarde",
  "settings.notifLog.event.diskLow": "Disque presque plein",
  "settings.notifLog.event.jobAdded": "Tâche ajoutée",
  "settings.notifLog.event.jobCompleted": "Tâche terminée",
  "settings.notifLog.event.jobFailed": "Tâche échouée",
  "settings.notifLog.event.jobNotImported": "Résultat non importé",
  "settings.notifLog.event.jobHeld": "Tâche retenue",
  "settings.notifLog.event.queueFinished": "File d'attente terminée",
  "settings.notifLog.event.queuePaused": "File d'attente en pause",
  "settings.notifLog.event.queueResumed": "File d'attente reprise",
  "settings.notifLog.event.quotaLow": "Quota du serveur",
  "settings.notifLog.event.serverDown": "Serveur hors service",
  "settings.notifLog.event.test": "Test",
  "settings.notifLog.event.updateAvailable": "Mise à jour disponible",
  "settings.notifLog.method.email": "E-mail",
  "settings.notifLog.method.push": "Push web",
  "settings.notifLog.result.failed": "Échec",
  "settings.notifLog.result.ok": "Envoyée",
  "settings.notifLog.result.retrying": "Nouvelle tentative",
  "settings.notifLog.result.skipped": "Ignorée",
  "settings.notificationLog.allChannels": "Tous les canaux",
  "settings.notificationLog.allEvents": "Tous les événements",
  "settings.notificationLog.allResults": "Tous les résultats",
  "settings.notificationLog.attempt": "tentative {n}",
  "settings.notificationLog.channel": "Canal",
  "settings.notificationLog.days":
    "{count, plural, one {# jour} other {# jours}}",
  "settings.notificationLog.description":
    "Chaque événement déclenché et chaque tentative de remise, du plus récent au plus ancien",
  "settings.notificationLog.empty":
    "Rien ne s'est encore déclenché. Les événements apparaissent ici au fil de l'eau.",
  "settings.notificationLog.event": "Événement",
  "settings.notificationLog.footerNote":
    "Les secrets et les jetons des adresses de webhook ne sont jamais conservés. Les anciennes entrées sont supprimées après la durée de conservation.",
  "settings.notificationLog.keepFor": "Conserver pendant",
  "settings.notificationLog.loadMore": "Charger plus",
  "settings.notificationLog.noChannel":
    "Aucun canal n'était abonné à cet événement.",
  "settings.notificationLog.noMatch":
    "Aucun événement ne correspond à ces filtres.",
  "settings.notificationLog.queuedAgain": "Mise en file pour un nouvel envoi.",
  "settings.notificationLog.resend": "Renvoyer",
  "settings.notificationLog.resend.aria": "Renvoyer à {name}",
  "settings.notificationLog.resend.theDestination": "la destination",
  "settings.notificationLog.result": "Résultat",
  "settings.notificationLog.skipped": "Ignorée : {reason}",
  "settings.notificationLog.title": "Journal des notifications",
  "settings.notificationsSection.accessToken": "Jeton d'accès (facultatif)",
  "settings.notificationsSection.addChannel": "Ajouter un canal",
  "settings.notificationsSection.appriseUrl": "URL de l'API Apprise",
  "settings.notificationsSection.configure": "Configurer",
  "settings.notificationsSection.configure.aria": "Configurer {name}",
  "settings.notificationsSection.description":
    "Où Gonzo vous prévient des échecs, du manque d'espace disque et des serveurs hors service",
  "settings.notificationsSection.documentation": "Documentation de {type}",
  "settings.notificationsSection.editor.addTitle": "Ajouter un canal {type}",
  "settings.notificationsSection.editor.description":
    "Les notifications sont envoyées par Gonzo lui-même. Les secrets sont stockés mais ne sont plus jamais affichés.",
  "settings.notificationsSection.editor.editTitle": "Modifier le canal {type}",
  "settings.notificationsSection.editor.saveFailed":
    "Impossible d'enregistrer le canal",
  "settings.notificationsSection.empty":
    "Aucun canal pour l'instant. Ajoutez-en un pour être prévenu des échecs, du manque d'espace disque et des serveurs hors service.",
  "settings.notificationsSection.enabled.aria": "{name} activé",
  "settings.notificationsSection.failed": "Échec {time}",
  "settings.notificationsSection.footerNote":
    "Les envois sont réessayés plusieurs fois ; un échec apparaît dans le journal d'activité.",
  "settings.notificationsSection.from": "De",
  "settings.notificationsSection.optional": "{label} (facultatif)",
  "settings.notificationsSection.password": "Mot de passe",
  "settings.notificationsSection.port": "Port",
  "settings.notificationsSection.security": "Sécurité",
  "settings.notificationsSection.security.none":
    "Aucune (aucun mot de passe n'est envoyé)",
  "settings.notificationsSection.sendFor": "Envoyer pour",
  "settings.notificationsSection.sent": "Envoyé {time}",
  "settings.notificationsSection.serverUrl": "URL du serveur",
  "settings.notificationsSection.signingSecret":
    "Secret de signature (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "Hôte SMTP",
  "settings.notificationsSection.stored":
    "Enregistré. Saisissez une nouvelle valeur pour le remplacer.",
  "settings.notificationsSection.tag": "Étiquette (facultatif)",
  "settings.notificationsSection.test.aria": "Envoyer un test via {name}",
  "settings.notificationsSection.testSent":
    "Notification de test envoyée via {name}.",
  "settings.notificationsSection.title": "Notifications",
  "settings.notificationsSection.to": "À",
  "settings.notificationsSection.to.hint":
    "Séparez plusieurs adresses par des virgules.",
  "settings.notificationsSection.topic": "Sujet",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Enregistrée. Saisissez une nouvelle URL pour la remplacer.",
  "settings.notificationsSection.username": "Nom d'utilisateur",
  "settings.postProcessSection.action.download": "Télécharger quand même",
  "settings.postProcessSection.action.fail":
    "Échouer tôt et le signaler via l'API",
  "settings.postProcessSection.action.pause": "Mettre en pause et me demander",
  "settings.postProcessSection.check": "Vérifier les nouvelles tâches",
  "settings.postProcessSection.check.aria": "Contrôle de santé",
  "settings.postProcessSection.check.hint":
    "Échantillonne {percent} des articles, au moins {min}, sur chaque serveur activé",
  "settings.postProcessSection.deobfuscate": "Renommer les fichiers obfusqués",
  "settings.postProcessSection.deobfuscate.hint":
    "Donne aux fichiers aux noms de type hash leur vrai nom d'après les en-têtes de l'archive, le sujet du NZB ou le type de fichier, et nomme le plus gros fichier multimédia d'après la tâche. Chaque renommage figure dans le journal de la tâche",
  "settings.postProcessSection.directUnpack": "Extraction directe par défaut",
  "settings.postProcessSection.directUnpack.hint":
    "Extrait les archives pendant que le reste se télécharge ; termine plus tôt les grosses tâches, mais sollicite davantage le disque",
  "settings.postProcessSection.failEarly": "Seuil d'échec anticipé",
  "settings.postProcessSection.failEarly.hint":
    "Signaler l'échec via l'API immédiatement",
  "settings.postProcessSection.hardlink":
    "Créer des liens physiques des fichiers terminés pendant le téléchargement",
  "settings.postProcessSection.hardlink.hint":
    "Un fichier complet et vérifié (pas une archive ni un fichier de récupération) est lié dans le dossier de la tâche dans Terminés dès qu'il est prêt. Le résultat final conserve les liens ; si la tâche échoue, ils sont de nouveau supprimés. Nécessite que Incomplets et Terminés soient sur un même système de fichiers.",
  "settings.postProcessSection.hardlink.notPossible":
    "Impossible pour l'instant : {reason}",
  "settings.postProcessSection.health.description":
    "Demande à chaque serveur si un échantillon d'articles existe avant de dépenser de la bande passante",
  "settings.postProcessSection.health.title":
    "Contrôle de santé avant téléchargement",
  "settings.postProcessSection.healthNote":
    "Les paramètres du contrôle de santé se trouvent dans {link}.",
  "settings.postProcessSection.healthNote.link": "Stockage et catégories",
  "settings.postProcessSection.incomplete": "Quand une tâche semble incomplète",
  "settings.postProcessSection.incomplete.aria": "Action si incomplète",
  "settings.postProcessSection.incomplete.hint":
    "Sous le seuil réparable, même avec PAR2",
  "settings.postProcessSection.removeSamples": "Supprimer les fichiers sample",
  "settings.postProcessSection.removeSamples.hint":
    "Supprime les fichiers nommés sample ou proof bien plus petits que la vidéo principale, ainsi que les dossiers laissés vides. Les fichiers qui ne font pas partie de la tâche ne sont jamais touchés",
  "settings.postProcessSection.sampleRateError":
    "Saisissez une part de 0,1 % à 100 %.",
  "settings.postProcessSection.sampleSize": "Taille de l'échantillon",
  "settings.postProcessSection.sampleSize.hint":
    "Part des articles d'une tâche à interroger",
  "settings.postProcessSection.saveHealth.aria":
    "Enregistrer le contrôle de santé",
  "settings.postProcessSection.saveUnpacking.aria":
    "Enregistrer la décompression",
  "settings.postProcessSection.saved":
    "Paramètres de post-traitement enregistrés",
  "settings.postProcessSection.skipExt": "Ne pas toucher à ces extensions",
  "settings.postProcessSection.skipExt.aria": "Extensions à ne pas toucher",
  "settings.postProcessSection.skipExt.hint":
    "Les fichiers ayant ces extensions ne sont jamais renommés d'après le nom de la tâche, par exemple .iso .avi",
  "settings.postProcessSection.threshold.aria": "Seuil",
  "settings.postProcessSection.thresholdError": "Saisissez de 0 % à 100 %.",
  "settings.postProcessSection.unpacking.description":
    "Les catégories peuvent le remplacer dans le volet Stockage et catégories",
  "settings.postProcessSection.unpacking.title": "Décompression",
  "settings.postProcessSection.what": "les paramètres de post-traitement",
  "settings.push.blocked":
    "Les notifications sont bloquées pour ce site. Autorisez-les dans les paramètres de site du navigateur, puis réessayez.",
  "settings.push.needsBrowser": "Le push nécessite un navigateur.",
  "settings.push.needsHttps":
    "Le push nécessite HTTPS (ou localhost). Ouvrez Gonzo en HTTPS pour l'activer.",
  "settings.push.unsupported": "Ce navigateur ne prend pas en charge Web Push.",
  "push.action.open": "Ouvrir",
  "push.action.remove": "Retirer de l'historique",
  "push.action.resume": "Reprendre",
  "push.action.retry": "Réessayer",
  "push.result.remove":
    "{name} a été retiré de l'historique. Ses fichiers sont conservés.",
  "push.result.resume": "Téléchargements repris.",
  "push.result.resumeJob": "{name} est repris.",
  "push.result.retry": "{name} est de nouveau en file d'attente.",
  "push.result.unreachable":
    "Impossible de joindre Gonzo. Ouvrez l'application pour réessayer.",
  "settings.quotaAlerts.alertAt": "Alerter à",
  "settings.quotaAlerts.alertAt.hint":
    "Pourcentage du quota d'un serveur, séparés par des virgules (1 à 100, jusqu'à six)",
  "settings.quotaAlerts.description":
    "Me prévenir quand le quota d'un serveur s'épuise",
  "settings.quotaAlerts.enabled": "Alerter quand un quota s'épuise",
  "settings.quotaAlerts.enabled.aria": "Alertes de quota activées",
  "settings.quotaAlerts.enabled.hint":
    "Désactivez pour arrêter toutes les alertes de quota ; les pourcentages sont conservés",
  "settings.quotaAlerts.footerNote":
    "Chaque alerte n'est envoyée qu'une fois par période de quota. Chaque canal choisit s'il en est informé avec l'événement Quota du serveur.",
  "settings.quotaAlerts.off": "Les alertes de quota sont désactivées.",
  "settings.quotaAlerts.on": "Les alertes de quota sont activées.",
  "settings.quotaAlerts.percentages.aria": "Pourcentages d'alerte",
  "settings.quotaAlerts.percentages.error":
    "Saisissez des pourcentages entiers de 1 à 100",
  "settings.quotaAlerts.saved": "Pourcentages d'alerte de quota enregistrés.",
  "settings.quotaAlerts.title": "Alertes de quota",
  "settings.resetSection.clearFailed": "Impossible d'effacer l'historique",
  "settings.resetSection.clearHistory": "Effacer l'historique",
  "settings.resetSection.clearHistory.hint":
    "Retire chaque tâche terminée de l'Historique ; les fichiers téléchargés restent sur le disque",
  "settings.resetSection.clearHistory.hintCount":
    "Retire {count, plural, one {# ligne} other {# lignes}} ; les fichiers restent sur le disque",
  "settings.resetSection.clearModal.all":
    "Chaque tâche terminée est retirée de l'Historique.",
  "settings.resetSection.clearModal.count":
    "Retire {count, plural, one {# ligne} other {# lignes}} de l'Historique.",
  "settings.resetSection.clearModal.files":
    "Les fichiers du dossier des téléchargements terminés ne sont pas touchés.",
  "settings.resetSection.clearModal.title": "Effacer tout l'historique ?",
  "settings.resetSection.description": "Ces actions sont irréversibles",
  "settings.resetSection.forgetModal.body":
    "Cela vide les graphiques de Statistiques, remet à zéro les compteurs de chaque serveur et force l'optimiseur de connexions à réapprendre depuis zéro. Les tâches, l'historique, l'utilisation des quotas et les limites de connexions manuelles sont conservés. Cette action est irréversible.",
  "settings.resetSection.forgetModal.title":
    "Oublier les statistiques des serveurs ?",
  "settings.resetSection.forgetStats": "Oublier les statistiques des serveurs",
  "settings.resetSection.forgetStats.hint":
    "Réinitialise les compteurs et l'apprentissage de l'optimiseur",
  "settings.resetSection.removed":
    "{n} {count, plural, one {ligne retirée} other {lignes retirées}} de l'historique",
  "settings.resetSection.removed.body":
    "Les fichiers sur le disque n'ont pas été touchés.",
  "settings.resetSection.resetStats": "Réinitialiser les statistiques",
  "settings.resetSection.statsFailed":
    "Impossible de réinitialiser les statistiques",
  "settings.resetSection.statsReset":
    "Statistiques des serveurs réinitialisées",
  "settings.resetSection.statsReset.body":
    "Les cumuls, les compteurs des serveurs et l'apprentissage de l'optimiseur ont été effacés.",
  "settings.resetSection.title": "Réinitialisation",
  "settings.rss.action.accept": "Accepter",
  "settings.rss.action.accept.hint":
    "Ajouter l'élément s'il correspond, et s'arrêter",
  "settings.rss.action.reject": "Rejeter",
  "settings.rss.action.reject.hint":
    "Ignorer l'élément s'il correspond, et s'arrêter",
  "settings.rss.action.require": "Exiger",
  "settings.rss.action.require.hint":
    "Ignorer l'élément sauf s'il correspond ; si c'est le cas, passer à la règle suivante",
  "settings.rss.decision.accept": "Accepté · règle {rule}",
  "settings.rss.decision.ignored": "Ignoré",
  "settings.rss.decision.reject": "Rejeté",
  "settings.rss.decision.rejectRule": "Rejeté · règle {rule}",
  "settings.rss.interval.days": "{n} j",
  "settings.rss.interval.hours": "{n} h",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "La priorité de la catégorie",
  "settings.rss.priority.force": "Forcée",
  "settings.rss.priority.high": "Haute",
  "settings.rss.priority.low": "Basse",
  "settings.rss.priority.normal": "Normale",
  "settings.rss.sets.category": "catégorie {value}",
  "settings.rss.sets.paused": "ajoutée en pause",
  "settings.rss.sets.priority": "priorité {priority}",
  "settings.rss.tests.atLeast": "au moins {size}",
  "settings.rss.tests.atMost": "au plus {size}",
  "settings.rss.tests.category": "catégorie {value}",
  "settings.rss.tests.everyItem": "chaque élément",
  "settings.rss.tests.maxAge": "moins de {hours} h",
  "settings.rss.tests.sizeRange": "{min} à {max}",
  "settings.rss.tests.title": "titre {value}",
  "settings.rssFeedEditor.addTitle": "Ajouter un flux",
  "settings.rssFeedEditor.added": "Flux ajouté",
  "settings.rssFeedEditor.added.body":
    "Il sera lu dans un instant. Ce qu'il liste actuellement est marqué comme vu, donc rien n'est ajouté tant que vous n'avez pas ajouté de règles et qu'un nouvel élément n'est pas apparu.",
  "settings.rssFeedEditor.address": "Adresse",
  "settings.rssFeedEditor.address.hint":
    "Affichée sans sa clé. Laissez-la pour garder l'adresse enregistrée, ou collez-en une nouvelle",
  "settings.rssFeedEditor.address.hintNew":
    "La clé qu'elle contient est stockée comme un secret et affichée masquée",
  "settings.rssFeedEditor.address.hintRevealed":
    "Affichée avec sa clé. L'enregistrement la conserve telle quelle",
  "settings.rssFeedEditor.answers":
    "Le flux répond avec {count, plural, one {# élément} other {# éléments}}.",
  "settings.rssFeedEditor.backlog":
    "Prendre l'arriéré lors de la première récupération",
  "settings.rssFeedEditor.backlog.hint":
    "Désactivé, la première récupération marque seulement ce que le flux liste comme vu. Activé, les éléments listés sont comparés aux règles comme s'ils étaient nouveaux, jusqu'à 100 par récupération.",
  "settings.rssFeedEditor.torrent": "Prendre les torrents",
  "settings.rssFeedEditor.torrent.hint":
    "Désactivé par défaut. Activez-le pour un flux de torrents (un flux Torznab, ou tout flux avec des liens magnet ou des fichiers .torrent) : un élément qu'une règle accepte lance alors un téléchargement torrent, qui rejoint un essaim. Un flux sans ce réglage ne lance jamais de torrent.",
  "settings.rssFeedEditor.category": "Catégorie",
  "settings.rssFeedEditor.category.hint": "Une règle peut en définir une autre",
  "settings.rssFeedEditor.category.none":
    "Aucune, laisser la correspondance des catégories décider",
  "settings.rssFeedEditor.check": "Vérifier le flux",
  "settings.rssFeedEditor.checkEvery": "Vérifier toutes les",
  "settings.rssFeedEditor.deleteConfirm": "Supprimer le flux et ses règles",
  "settings.rssFeedEditor.deleted": "{name} supprimé",
  "settings.rssFeedEditor.editTitle": "Modifier le flux · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexeur, séries",
  "settings.rssFeedEditor.priority": "Priorité",
  "settings.rssFeedEditor.revealFailed": "Impossible d'afficher l'adresse",
  "settings.rssFeedEditor.saveFailed": "Impossible d'enregistrer le flux",
  "settings.rssFeedEditor.saved": "Flux enregistré",
  "settings.rssFeedEditor.showKey": "Afficher la clé",
  "settings.rssHistory.caption": "Éléments pris dans les flux",
  "settings.rssHistory.col.feed": "Flux",
  "settings.rssHistory.col.item": "Élément",
  "settings.rssHistory.col.rule": "Règle",
  "settings.rssHistory.col.when": "Quand",
  "settings.rssHistory.couldNotAdd": "Il n'a pas pu être ajouté",
  "settings.rssHistory.empty": "Rien n'a encore été ajouté depuis un flux.",
  "settings.rssHistory.notAdded": "Non ajouté",
  "settings.rssHistory.sub":
    "Chaque élément ajouté par un flux est mémorisé, afin de n'être jamais ajouté deux fois, même si le flux le liste de nouveau.",
  "settings.rssHistory.title": "Éléments pris",
  "settings.rssHistory.what": "les éléments pris",
  "settings.rssPane.addFeed": "Ajouter un flux",
  "settings.rssPane.added": "{n} ajouté(s)",
  "settings.rssPane.changeFailed": "Impossible de modifier {name}",
  "settings.rssPane.col.actions": "Actions",
  "settings.rssPane.col.every": "Toutes les",
  "settings.rssPane.col.feed": "Flux",
  "settings.rssPane.col.lastFetch": "Dernière récupération",
  "settings.rssPane.col.on": "Actif",
  "settings.rssPane.col.rules": "Règles",
  "settings.rssPane.couldNotBeRead": "n'a pas pu être lu",
  "settings.rssPane.edit.aria": "Modifier {name}",
  "settings.rssPane.empty":
    "Aucun flux pour l'instant. Ajoutez l'adresse RSS d'un indexeur, puis donnez-lui des règles sur ce qu'il faut prendre.",
  "settings.rssPane.enable.aria": "Activer {name}",
  "settings.rssPane.fetchAll": "Tout récupérer maintenant",
  "settings.rssPane.fetchFailed": "Impossible de récupérer {name}",
  "settings.rssPane.fetchNow.aria": "Récupérer {name} maintenant",
  "settings.rssPane.fetchStartFailed": "Impossible de lancer la récupération",
  "settings.rssPane.fetchingAll": "Récupération de tous les flux",
  "settings.rssPane.fetchingAll.body":
    "Les résultats s'affichent dans la liste dans un instant.",
  "settings.rssPane.noRules": "Aucune",
  "settings.rssPane.notFetched": "Pas encore récupéré",
  "settings.rssPane.read": "{name} lu",
  "settings.rssPane.readResult":
    "{items, plural, one {# élément} other {# éléments}}, {taken} ajouté(s).",
  "settings.rssPane.seeded":
    "{count, plural, one {# élément marqué} other {# éléments marqués}} comme vu. Tout nouvel élément à partir de maintenant est comparé aux règles.",
  "settings.rssPane.status.items":
    "{count, plural, one {# élément} other {# éléments}} · {time}",
  "settings.rssPane.statusError": "Erreur",
  "settings.rssPane.sub":
    "Gonzo lit chaque flux selon son intervalle et ajoute les éléments que ses règles acceptent. Un élément qu'aucune règle d'acceptation ne retient est ignoré : un flux sans règles n'ajoute donc rien. La première récupération d'un flux marque ce qu'il liste comme vu.",
  "settings.rssPane.title": "Flux RSS",
  "settings.rssPane.unavailable": "Les flux RSS ne sont pas disponibles",
  "settings.rssPane.unreadable": "{name} n'a pas pu être lu",
  "settings.rssPane.what": "les flux RSS",
  "settings.rssPreview.caption": "Éléments du flux",
  "settings.rssPreview.col.age": "Âge",
  "settings.rssPreview.col.decidedBy": "Décidé par",
  "settings.rssPreview.col.fetchNow": "Une récupération maintenant",
  "settings.rssPreview.col.item": "Élément",
  "settings.rssPreview.col.size": "Taille",
  "settings.rssPreview.empty":
    "Lancez l'aperçu pour voir les éléments du flux face aux règles enregistrées.",
  "settings.rssPreview.ignored": " · Ignorés : {count}",
  "settings.rssPreview.notAdded": "Non ajouté",
  "settings.rssPreview.remembered.failed": "N'a pas pu être ajouté",
  "settings.rssPreview.remembered.seen": "Vu avant l'exécution des règles",
  "settings.rssPreview.remembered.taken": "Déjà ajouté",
  "settings.rssPreview.rule": "Règle {n} : {count}",
  "settings.rssPreview.run": "Lancer l'aperçu",
  "settings.rssPreview.runAgain": "Relancer",
  "settings.rssPreview.sub":
    "Lit le flux maintenant et montre ce que chaque règle ferait de chaque élément. Rien n'est ajouté.",
  "settings.rssPreview.summary":
    "{total, plural, one {# élément} other {# éléments}}, {would} seraient ajoutés. ",
  "settings.rssPreview.title": "Aperçu",
  "settings.rssPreview.wouldAdd": "Serait ajouté",
  "settings.rssRules.accepted":
    "Ce que reçoit un élément accepté, à la place des paramètres du flux. Laissez un champ tel quel pour les conserver.",
  "settings.rssRules.action": "Action",
  "settings.rssRules.addPaused": "Ajouter la tâche en pause",
  "settings.rssRules.addRule": "Ajouter une règle",
  "settings.rssRules.addTitle": "Ajouter une règle à {name}",
  "settings.rssRules.added": "Règle ajoutée",
  "settings.rssRules.caption": "Règles de {name}",
  "settings.rssRules.category": "Catégorie",
  "settings.rssRules.category.feed": "La catégorie du flux",
  "settings.rssRules.categoryMatches": "La catégorie correspond à",
  "settings.rssRules.categoryMatches.hint":
    "La catégorie propre au flux, par exemple TV > HD. Même syntaxe",
  "settings.rssRules.col.action": "Action",
  "settings.rssRules.col.actions": "Actions",
  "settings.rssRules.col.drag": "Glisser",
  "settings.rssRules.col.gets": "Il reçoit",
  "settings.rssRules.col.matches": "Quand l'élément correspond",
  "settings.rssRules.default":
    "Tout élément qu'aucune règle d'acceptation n'a retenu",
  "settings.rssRules.defaultNoRules":
    "Tout élément qu'aucune règle d'acceptation n'a retenu. Ce flux n'a pas de règles, il n'ajoute donc rien",
  "settings.rssRules.delete": "Supprimer la règle {n}",
  "settings.rssRules.deleteFailed": "Impossible de supprimer la règle",
  "settings.rssRules.deleted": "Règle {n} supprimée",
  "settings.rssRules.editTitle": "Modifier la règle",
  "settings.rssRules.hoursError": "Saisissez un nombre entier d'heures.",
  "settings.rssRules.ignore": "Ignorer",
  "settings.rssRules.largest": "Taille maximale",
  "settings.rssRules.moveDown": "Descendre la règle {n}",
  "settings.rssRules.moveUp": "Monter la règle {n}",
  "settings.rssRules.name": "Nom (facultatif)",
  "settings.rssRules.name.placeholder": "Épisodes 1080p",
  "settings.rssRules.oldest": "Âge maximal, en heures",
  "settings.rssRules.oldest.hint":
    "Un élément sans date dans le flux ne passe pas",
  "settings.rssRules.priority": "Priorité",
  "settings.rssRules.priority.feed": "La priorité du flux",
  "settings.rssRules.reorderFailed": "Impossible de réordonner les règles",
  "settings.rssRules.saveFailed": "Impossible d'enregistrer la règle",
  "settings.rssRules.saveRule": "Enregistrer la règle",
  "settings.rssRules.saved": "Règle enregistrée",
  "settings.rssRules.sizeError":
    "Saisissez une taille telle que 500 MB ou 2 GB.",
  "settings.rssRules.smallest": "Taille minimale",
  "settings.rssRules.smallest.hint":
    "Un élément sans taille dans le flux ne passe pas un test de taille",
  "settings.rssRules.sub":
    "Les règles s'exécutent de haut en bas. La première règle d'acceptation ou de rejet qui correspond décide. Une règle « exiger » ignore l'élément sauf s'il correspond, sinon passe à la règle suivante. Un élément qu'aucune règle d'acceptation ne retient est ignoré. Glissez pour réordonner.",
  "settings.rssRules.syntax":
    "Un joker (* n'importe quel texte, ? un caractère) qui correspond à toute la valeur, ou re: suivi d'une expression régulière qui en correspond à une partie. La casse est ignorée",
  "settings.rssRules.title": "Règles · {name}",
  "settings.rssRules.titleMatches": "Le titre correspond à",
  "settings.rssRules.what": "les règles",
  "settings.settings.backUpNow": "Sauvegarder maintenant",
  "settings.settings.backupFailed": "La sauvegarde a échoué",
  "settings.settings.backupMade": "Sauvegarde créée",
  "settings.settings.backupMade.body":
    "{name} figure dans la liste de Sauvegarde et import.",
  "settings.settings.eyebrow": "Configuration",
  "settings.settings.importIni": "Importer sabnzbd.ini",
  "settings.settings.notBuilt": "Ce volet n'est pas encore construit.",
  "settings.settings.sub":
    "Les modifications s'appliquent à l'enregistrement ; chaque section indique ce qu'elle affecte",
  "settings.settings.title": "Paramètres",
  "settings.notifLog.event.debridPremium": "Fin prochaine du premium debrid",
  "settings.notifLog.event.seedingGoal": "Objectif de partage atteint",
  "settings.notifLog.event.killSwitch": "Coupe-circuit torrent",
  "settings.notifLog.event.sourceDown": "Source hors service ou rétablie",
} satisfies Record<keyof typeof settingsB, string>;
