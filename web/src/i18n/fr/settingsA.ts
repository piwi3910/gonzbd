import type { settingsA } from "../en/settingsA.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frSettingsA = {
  "settings.general.title": "Général",
  "settings.general.description":
    "Comment cette installation se nomme et comment elle compte le temps",
  "settings.general.what": "les paramètres généraux",
  "settings.general.save": "Enregistrer les paramètres généraux",
  "settings.general.saved": "Paramètres généraux enregistrés",
  "settings.general.baseUrlRestart":
    "L'URL de base s'applique après le redémarrage de Gonzo",
  "settings.general.restartTitle":
    "Redémarrez Gonzo pour appliquer l'URL de base",
  "settings.general.restartBody":
    "Gonzo est actuellement servi sous {running} ; l'URL de base enregistrée est {saved}.",
  "settings.general.instanceName": "Nom de l'instance",
  "settings.general.instanceName.hint":
    "Affiché dans le titre de l'onglet du navigateur",
  "settings.general.timeZone": "Fuseau horaire",
  "settings.general.timeZone.hint":
    "Le fuseau horaire du planificateur : les règles du planning, les vacances et la sauvegarde nocturne l'utilisent aussi. S'applique immédiatement",
  "settings.general.timeZone.now": "Heure actuelle dans le fuseau horaire",
  "settings.general.useHost":
    "Utiliser le fuseau horaire de l'hôte du conteneur",
  "settings.general.useHost.hint":
    "Suit le fuseau de l'hôte ou du conteneur (la variable TZ, sinon /etc/localtime) au lieu d'en choisir un. Actuellement : {zone}",
  "settings.general.startPaused":
    "Démarrer les nouveaux téléchargements en pause",
  "settings.general.startPaused.hint":
    "Les téléchargements ajoutés depuis l'application web, l'extension de navigateur ou l'API native attendent dans la file jusqu'à ce que vous les repreniez, sauf si la requête en décide autrement. Les téléchargements ajoutés via les API compatibles SABnzbd et qBittorrent, les flux RSS et le dossier surveillé démarrent toujours immédiatement",
  "settings.general.allowUnsignedPlugins": "Autoriser les plugins non signés",
  "settings.general.allowUnsignedPlugins.hint":
    "Désactivé : un plugin ne peut être installé ou mis à jour qu'à partir d'un paquet signé par une clé de confiance. Les plugins déjà installés continuent de fonctionner",
  "settings.general.baseUrl": "URL de base",
  "settings.general.baseUrl.provisioned":
    "Définie par GONZO_BASE_URL ou le fichier de configuration ; modifiez-la là",
  "settings.general.baseUrl.hint":
    "Le chemin sous lequel Gonzo est servi, par exemple /gonzo. Vide : servi à la racine. S'applique après un redémarrage",
  "settings.general.speedUnits": "Unités de vitesse",
  "settings.general.speedUnits.hint":
    "Chaque vitesse est affichée et saisie en octets (KiB/s, MiB/s, GiB/s) ou en bits (Kbit/s, Mbit/s, Gbit/s), selon l'unité de votre abonnement. 1 Mbit/s correspond à 1 000 000 de bits par seconde. Votre choix personnel, enregistré dès que vous le faites",
  "settings.general.speedUnits.bytes": "Octets (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Unités de vitesse enregistrées",
  "settings.general.language": "Langue",
  "settings.general.language.hint":
    "La langue de l'interface. Automatique suit votre navigateur. Votre choix personnel, enregistré dès que vous le faites. Les messages écrits par le serveur, comme le motif détaillé de l'échec d'une tâche, restent en anglais",
  "settings.general.language.auto": "Automatique (navigateur)",
  "settings.general.language.saved": "Langue enregistrée",
  "settings.panes.general": "Général",
  "settings.panes.downloads": "Téléchargements",
  "settings.panes.storage": "Stockage et catégories",
  "settings.panes.pp": "Post-traitement",
  "settings.panes.integrations": "Accès à l'API",
  "settings.panes.notifications": "Notifications",
  "settings.panes.webhooks": "Intégrations tierces",
  "settings.panes.app": "Application mobile et de bureau",
  "settings.panes.metrics": "Métriques",
  "settings.panes.watch": "Dossier surveillé",
  "settings.panes.rss": "Flux RSS",
  "settings.panes.users": "Utilisateurs",
  "settings.panes.network": "Réseau et proxy",
  "settings.panes.backup": "Sauvegarde et import",
  "settings.panes.appearance": "Apparence",
  "settings.panes.about": "À propos et mises à jour",
  "settings.panes.settings": "Paramètres",
  "settings.panes.group.core": "Essentiel",
  "settings.panes.group.connect": "Connexions",
  "settings.panes.group.security": "Sécurité",
  "settings.panes.group.system": "Système",
  "settings.common.loadingWhat": "Chargement de {what}",
  "settings.common.couldNotLoad": "Impossible de charger {what}",
  "settings.common.notAvailableYet": "{title} n'est pas encore disponible",
  "settings.aboutPane.checkOff": "La vérification est désactivée",
  "settings.aboutPane.notChecked": "Pas encore vérifié",
  "settings.aboutPane.firstCheck":
    "La première vérification aura lieu sous peu",
  "settings.aboutPane.available": "La version {latest} est disponible",
  "settings.aboutPane.upToDate": "Vous êtes à jour ({version})",
  "settings.aboutPane.noInfo": "Aucune information de version pour l'instant",
  "settings.aboutPane.releaseNotes": "Notes de version",
  "settings.aboutPane.lastChecked": "Dernière vérification {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Dernière vérification {when} ; le serveur de versions n'a pas pu être joint",
  "settings.aboutPane.what": "les détails de la version",
  "settings.aboutPane.checkOn": "Vérification des mises à jour activée",
  "settings.aboutPane.checkTurnedOff":
    "Vérification des mises à jour désactivée",
  "settings.aboutPane.alertTitle": "Gonzo {latest} est disponible",
  "settings.aboutPane.alertBody": "Vous utilisez la version {version}.",
  "settings.aboutPane.backUpNow": "Sauvegarder maintenant",
  "settings.aboutPane.backUpPassphrase": "Sauvegarder avec une phrase secrète",
  "settings.aboutPane.installsNothing":
    "Gonzo n'installe rien lui-même. Sauvegardez d'abord, puis redéployez vous-même la nouvelle image.",
  "settings.aboutPane.version.title": "Version",
  "settings.aboutPane.version.description": "La version en cours d'exécution",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Date de compilation",
  "settings.aboutPane.goVersion": "Version de Go",
  "settings.aboutPane.platform": "Plateforme",
  "settings.aboutPane.data.title": "Crédits des données",
  "settings.aboutPane.data.description":
    "Données fournies avec Gonzo, avec l'attribution que leur licence demande.",
  "settings.aboutPane.geoCredit": "Géolocalisation IP par {source}",
  "settings.aboutPane.geo": "IP vers pays",
  "settings.aboutPane.geo.hint":
    "Place les pairs torrent dans un pays sans interroger de service externe. Licence CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Base de {month}",
  "settings.aboutPane.geoMissing": "Absente de cette version",
  "settings.aboutPane.updates.title": "Mises à jour",
  "settings.aboutPane.updates.description":
    "Savoir quand une nouvelle version est publiée",
  "settings.aboutPane.check": "Rechercher de nouvelles versions",
  "settings.aboutPane.check.hint":
    "Désactivé par défaut. Une fois activé, Gonzo interroge les versions GitHub du projet une fois par jour, via le proxy sortant s'il y en a un. La requête ne contient que gonzo/<version> ; rien sur vous ni sur cette installation. Activez l'événement Mise à jour disponible dans Notifications pour être prévenu",
  "settings.aboutPane.latest": "Dernière version",
  "settings.appearancePane.theme.system": "Système",
  "settings.appearancePane.theme.light": "Clair",
  "settings.appearancePane.theme.dark": "Sombre",
  "settings.appearancePane.density.comfortable": "Confortable",
  "settings.appearancePane.density.compact": "Compacte",
  "settings.appearancePane.saved": "Apparence enregistrée",
  "settings.appearancePane.title": "Apparence",
  "settings.appearancePane.description":
    "L'aspect de Gonzo pour vous. Chaque utilisateur garde le sien",
  "settings.appearancePane.save": "Enregistrer l'apparence",
  "settings.appearancePane.footerNote": "Enregistré avec votre compte",
  "settings.appearancePane.theme": "Thème",
  "settings.appearancePane.theme.hint":
    "Système suit le réglage clair ou sombre de cet appareil",
  "settings.appearancePane.density": "Densité",
  "settings.appearancePane.density.hint":
    "Compacte affiche plus de lignes par écran",
  "settings.appearancePane.showResources":
    "Afficher le CPU et la mémoire dans la barre supérieure",
  "settings.appearancePane.showResources.hint":
    "À côté de la vitesse de téléchargement, sur les grands écrans ; ouvre Diagnostics",
  "settings.appearancePane.showTorrentFiles":
    "Choisir les fichiers à l'ajout d'un torrent",
  "settings.appearancePane.showTorrentFiles.hint":
    "La fenêtre Ajouter un téléchargement montre les fichiers d'un torrent, ou d'un lien magnet dès que ses métadonnées arrivent. Désactivé, tous les fichiers sont ajoutés, sauf ceux que les règles d'extensions indésirables écartent, comme le fait un ajout par l'API.",
  "settings.appSection.qrTooLong": "L'adresse est trop longue pour un code QR.",
  "settings.appSection.loadFailed":
    "Impossible de charger les paramètres des notifications push",
  "settings.appSection.pushOn":
    "Les notifications push sont activées sur cet appareil",
  "settings.appSection.pushOnBody": "{device} recevra des notifications.",
  "settings.appSection.pushOff":
    "Les notifications push sont désactivées sur cet appareil",
  "settings.appSection.turnOnFailed":
    "Impossible d'activer les notifications push",
  "settings.appSection.turnOffFailed":
    "Impossible de désactiver les notifications push",
  "settings.appSection.testSent":
    "Test envoyé à {count, plural, one {# appareil} other {# appareils}}",
  "settings.appSection.testPartial":
    "Le test a atteint {sent} appareils sur {total}",
  "settings.appSection.testPartialBody":
    "Un appareil qui reste injoignable est retiré dès que son service push indique que l'abonnement a expiré.",
  "settings.appSection.testFailed": "Le test de notification push a échoué",
  "settings.appSection.removed": "{device} retiré",
  "settings.appSection.removeFailed": "Impossible de retirer {device}",
  "settings.appSection.quietSaved": "Heures calmes enregistrées",
  "settings.appSection.quietOff": "Heures calmes désactivées",
  "settings.appSection.noDevice":
    "Aucun appareil n'est abonné. Activez-les pour recevoir des notifications ici.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# appareil abonné} other {# appareils abonnés}} · {names}",
  "settings.appSection.title": "Application mobile et de bureau",
  "settings.appSection.description":
    "Installez Gonzo depuis le navigateur ; pas de boutique d'applications",
  "settings.appSection.install": "Installer comme application",
  "settings.appSection.install.hint":
    "Ouvrez cette page sur votre téléphone et choisissez Ajouter à l'écran d'accueil",
  "settings.appSection.showQr": "Afficher le code QR",
  "settings.appSection.push": "Notifications push",
  "settings.appSection.sendTest": "Envoyer un test",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Heures calmes",
  "settings.appSection.quiet.hint":
    "Pas de notification push entre ces heures, sauf les échecs",
  "settings.appSection.thisDevice": "{device} (cet appareil)",
  "settings.appSection.lastPush": "dernier push {time}",
  "settings.appSection.lastPushFailed": "dernier push échoué : {error}",
  "settings.appSection.noAnswer": "pas de réponse",
  "settings.appSection.noPushYet": "aucun push envoyé pour l'instant",
  "settings.appSection.removeDevice": "Retirer {device}",
  "settings.appSection.qr.description":
    "Scannez ce code avec l'appareil photo de votre téléphone, puis choisissez Ajouter à l'écran d'accueil.",
  "settings.appSection.qr.aria": "Code QR pour {address}",
  "settings.appSection.notHttps":
    "Cette adresse n'est pas en HTTPS : un téléphone l'installe comme un simple favori et ne peut pas recevoir de notifications push. Ouvrez Gonzo en HTTPS pour l'application complète.",
  "settings.backupKeyCard.copied": "Clé de sauvegarde copiée",
  "settings.backupKeyCard.couldNotCopy": "Copie impossible",
  "settings.backupKeyCard.couldNotShow":
    "Impossible d’afficher la clé de sauvegarde",
  "settings.backupKeyCard.copyByHand":
    "Sélectionnez la clé et copiez-la manuellement.",
  "settings.backupKeyCard.title": "Clé de sauvegarde",
  "settings.backupKeyCard.keyId": "ID de clé {id}",
  "settings.backupKeyCard.download": "Télécharger",
  "settings.backupKeyCard.keepCopy": "Gardez une copie ailleurs",
  "settings.backupKeyCard.keepCopy.body":
    "Conservez cette clé en dehors de ce serveur, dans un gestionnaire de mots de passe par exemple. Sans elle, les sauvegardes chiffrées avec cette clé ne peuvent pas être restaurées sur une autre machine, ni après la perte du dossier d'état.",
  "settings.backupKeyCard.sub":
    "Chaque sauvegarde contient les secrets, chiffrés avec la clé de sauvegarde de cette instance",
  "settings.backupKeyCard.showButton": "Afficher la clé de sauvegarde",
  "settings.backupKeyCard.keyIdNote": "ID de clé",
  "settings.backupKeyCard.note":
    "Gardez une copie de la clé ailleurs que sur ce serveur. Sans elle, les secrets d'une sauvegarde ne peuvent pas être restaurés sur une autre machine, ni après la perte du dossier d'état. Une sauvegarde chiffrée avec une phrase secrète a besoin de cette phrase à la place.",
  "settings.backup.kind.manual": "Manuelle",
  "settings.backup.kind.nightly": "Nocturne",
  "settings.backup.kind.before_upgrade": "Avant mise à niveau",
  "settings.backup.kind.before_import": "Avant import",
  "settings.backup.kind.before_restore": "Avant restauration",
  "settings.backup.today": "Aujourd'hui {time}",
  "settings.backup.yesterday": "Hier {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} et {count} de plus",
  "settings.backup.cmp.counts":
    "{backup} dans la sauvegarde · {now} actuellement",
  "settings.backup.cmp.wouldBeRemoved": "{names} serait retiré",
  "settings.backup.cmp.wouldComeBack": "{names} reviendrait",
  "settings.backup.cmp.keysChanged":
    "{backup} dans la sauvegarde · {now} actuellement : {changed} changeraient",
  "settings.backup.cmp.catsChanged":
    "{backup} dans la sauvegarde · {now} actuellement, {changed} modifiées",
  "settings.backup.cmp.history":
    "{backup} lignes dans la sauvegarde · {now} actuellement",
  "settings.backup.cmp.servers": "Serveurs",
  "settings.backup.cmp.categories": "Catégories",
  "settings.backup.cmp.apiKeys": "Clés d'API",
  "settings.backup.cmp.historyLabel": "Historique",
  "settings.backupPane.step.check": "Vérifier le fichier",
  "settings.backupPane.step.compare": "Comparer",
  "settings.backupPane.step.restore": "Restaurer",
  "settings.backupPane.step.recheck": "Revérifier la file d'attente",
  "settings.backupPane.passphrase.tooShort":
    "Utilisez au moins {min} caractères.",
  "settings.backupPane.passphrase.mismatch":
    "Les deux phrases secrètes sont différentes.",
  "settings.backupPane.passphrase.title": "Chiffrer avec une phrase secrète",
  "settings.backupPane.passphrase.confirm":
    "Sauvegarder avec une phrase secrète",
  "settings.backupPane.passphrase.note":
    "Les mots de passe des serveurs et les clés d'API de cette sauvegarde sont chiffrés avec une clé dérivée de cette phrase secrète, à la place de la clé de sauvegarde de cette instance, afin que la sauvegarde puisse être restaurée sur une autre machine. Gonzo ne la stocke pas : sans elle, ces secrets sont irrécupérables. Tout le reste de la sauvegarde n'est pas chiffré.",
  "settings.backupPane.passphrase": "Phrase secrète",
  "settings.backupPane.passphrase.repeat": "Répéter la phrase secrète",
  "settings.backupPane.made": "Sauvegarde effectuée",
  "settings.backupPane.madeSealed":
    "{name} (secrets chiffrés avec votre phrase secrète)",
  "settings.backupPane.failed": "La sauvegarde a échoué",
  "settings.backupPane.couldNotDownload": "Téléchargement impossible",
  "settings.backupPane.deleted": "Sauvegarde supprimée",
  "settings.backupPane.couldNotDelete": "Suppression impossible",
  "settings.backupPane.restored": "Sauvegarde restaurée",
  "settings.backupPane.title": "Sauvegardes",
  "settings.backupPane.sub":
    "Paramètres, serveurs, clés, catégories, plannings et historique, avec les secrets chiffrés par la clé de sauvegarde de cette instance. Jamais les téléchargements eux-mêmes.",
  "settings.backupPane.sealInstead": "Chiffrer plutôt avec une phrase secrète",
  "settings.backupPane.backUpNow": "Sauvegarder maintenant",
  "settings.backupPane.what": "les sauvegardes",
  "settings.backupPane.empty":
    "Aucune sauvegarde pour l'instant. Sauvegarder maintenant crée la première.",
  "settings.backupPane.newestFirst": "Sauvegardes, les plus récentes d'abord",
  "settings.backupPane.col.file": "Fichier",
  "settings.backupPane.col.made": "Créée",
  "settings.backupPane.col.size": "Taille",
  "settings.backupPane.col.kind": "Type",
  "settings.backupPane.col.actions": "Actions",
  "settings.backupPane.downloadFile": "Télécharger {name}",
  "settings.backupPane.restoreFile": "Restaurer {name}",
  "settings.backupPane.deleteFile": "Supprimer {name}",
  "settings.backupPane.restoreTitle": "Restaurer {name} ?",
  "settings.backupPane.restoreMeta": "Créée {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Restaurer",
  "settings.backupPane.checking": "Vérification du fichier…",
  "settings.backupPane.cannotRestore":
    "Cette sauvegarde ne peut pas être restaurée",
  "settings.backupPane.pauseTitle":
    "Les téléchargements sont en pause pendant la restauration",
  "settings.backupPane.pauseBody":
    "Environ {seconds} secondes. Les tâches actuellement dans la file d'attente sont conservées et revérifiées ensuite ; les fichiers sur le disque ne sont pas touchés. Une sauvegarde de l'état actuel est d'abord effectuée.",
  "settings.backupPane.plainTitle": "Cette sauvegarde contient des secrets",
  "settings.backupPane.plainBody":
    "Les mots de passe des serveurs et les clés d'API sont dans le fichier en clair, non chiffrés. Elle a été créée par une ancienne version de Gonzo. La restauration remplace ceux actuellement utilisés.",
  "settings.backupPane.secretsBackTitle": "Les secrets sont aussi restaurés",
  "settings.backupPane.secretsBackBody":
    "Ils sont chiffrés avec la clé de sauvegarde de cette instance : les mots de passe des serveurs et les clés d'API sont donc restaurés sans demande.",
  "settings.backupPane.keyForSecrets": "Clé de sauvegarde pour les secrets",
  "settings.backupPane.keyForSecrets.placeholder":
    "Collez la clé de sauvegarde, ou laissez vide pour tout restaurer sauf les secrets",
  "settings.backupPane.passForSecrets": "Phrase secrète pour les secrets",
  "settings.backupPane.passForSecrets.placeholder":
    "Laissez vide pour tout restaurer sauf les secrets",
  "settings.backupPane.restoring":
    "Restauration en cours. Les téléchargements sont en pause jusqu'à la fin.",
  "settings.backupPane.doneTitle": "Restaurée",
  "settings.backupPane.doneBody":
    "Une sauvegarde de l'état précédent est {previous}. {count, plural, one {# tâche en file d'attente a été revérifiée} other {# tâches en file d'attente ont été revérifiées}}{pause, select, paused {; les téléchargements restent en pause comme avant.} resumed {; les téléchargements ont repris.} other {.}}{secrets, select, restored { Les mots de passe des serveurs et les clés d'API ont été restaurés depuis la sauvegarde.} kept { Les mots de passe des serveurs et les clés d'API utilisés auparavant ont été conservés.} other {}}",
  "settings.backupPane.keptWord": "conservée",
  "settings.backupPane.deleteTitle": "Supprimer {name} ?",
  "settings.backupPane.deleteButton": "Supprimer la sauvegarde",
  "settings.backupPane.deleteBody":
    "L'archive est supprimée de ce serveur. Les fichiers téléchargés ne sont pas affectés.",
  "settings.backupPane.auto.what": "les paramètres de sauvegarde automatique",
  "settings.backupPane.auto.timeError":
    "Utilisez le format 24 h HH:MM, par exemple 12:00.",
  "settings.backupPane.auto.daysError":
    "Saisissez un nombre entier de jours, 1 ou plus.",
  "settings.backupPane.auto.folderError":
    "Utilisez un chemin absolu, commençant par /.",
  "settings.backupPane.auto.saved": "Sauvegardes automatiques enregistrées",
  "settings.backupPane.auto.title": "Sauvegardes automatiques",
  "settings.backupPane.auto.saveAria":
    "Enregistrer les sauvegardes automatiques",
  "settings.backupPane.auto.nightly": "Chaque nuit à",
  "settings.backupPane.auto.nightly.hint":
    "Laissez vide pour aucune sauvegarde nocturne. Une sauvegarde est aussi faite avant chaque import et chaque restauration",
  "settings.backupPane.auto.timeAria": "Heure de sauvegarde",
  "settings.backupPane.auto.keep": "Conserver pendant",
  "settings.backupPane.auto.keep.hint":
    "Nombre de jours de conservation d'une sauvegarde nocturne ; les sauvegardes manuelles restent jusqu'à ce que vous les supprimiez",
  "settings.backupPane.auto.daysAria": "Jours de conservation",
  "settings.backupPane.auto.folder": "Dossier",
  "settings.backupPane.auto.folder.hint":
    "Sur le volume d'état, sauf si vous en choisissez un autre",
  "settings.backupPane.auto.folderAria": "Dossier de sauvegarde",
  "settings.backupPane.import.none": "Aucun import pour l'instant.",
  "settings.backupPane.import.rolledBack": "annulé",
  "settings.backupPane.import.rollbackKept":
    "copie de retour arrière conservée",
  "settings.backupPane.import.noRollback": "ne peut plus être annulé",
  "settings.backupPane.import.last":
    "Dernier import {when} · {servers} serveurs, {keys} clés, {categories} catégories · {state}",
  "settings.backupPane.import.loadFailed":
    "Impossible de charger le dernier import.",
  "settings.backupPane.import.title": "Importer depuis SABnzbd",
  "settings.backupPane.import.sub":
    "Serveurs, clés, catégories et chemins ; jamais la file d'attente ni l'historique",
  "settings.backupPane.import.open": "Ouvrir l'import",
  "settings.categoriesCard.noCap": "Aucune limite",
  "settings.categoriesCard.custom": "Personnalisée…",
  "settings.categoriesCard.aliases.tooMany":
    "Une catégorie accepte 50 alias au maximum.",
  "settings.categoriesCard.aliases.tooLong":
    "« {alias}… » dépasse 100 caractères.",
  "settings.categoriesCard.aliases.twice": "« {alias} » apparaît deux fois.",
  "settings.categoriesCard.couldNotReorder": "Réorganisation impossible",
  "settings.categoriesCard.nameRequired":
    "Saisissez un nom pour la catégorie, comme tv ou movies.",
  "settings.categoriesCard.nameExists":
    "Une catégorie portant ce nom existe. Modifiez-la depuis la liste.",
  "settings.categoriesCard.capError":
    "Saisissez une vitesse en {unit}, par exemple {example}.",
  "settings.categoriesCard.saved": "Catégorie {name} enregistrée",
  "settings.categoriesCard.deleted": "Catégorie {name} supprimée",
  "settings.categoriesCard.moved":
    "{count, plural, one {# tâche déplacée} other {# tâches déplacées}} vers {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# tâche déplacée} other {# tâches déplacées}} vers la catégorie par défaut.",
  "settings.categoriesCard.couldNotDelete": "Impossible de supprimer {name}",
  "settings.categoriesCard.what": "les catégories",
  "settings.categoriesCard.title": "Catégories",
  "settings.categoriesCard.sub":
    "L'ordre détermine la priorité lorsqu'une tâche correspond à plusieurs catégories ; faites glisser pour réorganiser. Les applications qui utilisent l'API choisissent une catégorie par son nom.",
  "settings.categoriesCard.add": "Ajouter une catégorie",
  "settings.categoriesCard.byPrecedence": "Catégories par ordre de priorité",
  "settings.categoriesCard.col.order": "Ordre",
  "settings.categoriesCard.col.category": "Catégorie",
  "settings.categoriesCard.col.folder": "Dossier",
  "settings.categoriesCard.col.priority": "Priorité",
  "settings.categoriesCard.col.pp": "Post-traitement",
  "settings.categoriesCard.col.cap": "Limite de vitesse",
  "settings.categoriesCard.col.unpack": "Extraction",
  "settings.categoriesCard.col.actions": "Actions",
  "settings.categoriesCard.defaultChip": "* par défaut",
  "settings.categoriesCard.completeFolder": "(dossier des terminés)",
  "settings.categoriesCard.directUnpack": "Extraction directe",
  "settings.categoriesCard.editCategory": "Modifier la catégorie {name}",
  "settings.categoriesCard.deleteCategory": "Supprimer la catégorie {name}",
  "settings.categoriesCard.newCategory": "Nouvelle catégorie",
  "settings.categoriesCard.editTitle": "Modifier la catégorie · {name}",
  "settings.categoriesCard.defaultWord": "par défaut",
  "settings.categoriesCard.editor.description":
    "S'applique aux nouvelles tâches ; les tâches en cours gardent leurs paramètres",
  "settings.categoriesCard.moveUp": "Monter",
  "settings.categoriesCard.moveDown": "Descendre",
  "settings.categoriesCard.saveAria": "Enregistrer la catégorie",
  "settings.categoriesCard.name": "Nom",
  "settings.categoriesCard.name.defaultHint":
    "La catégorie par défaut ne peut être ni renommée ni supprimée",
  "settings.categoriesCard.name.hint":
    "Une catégorie ne peut pas être renommée ; supprimez-la et ajoutez-en une nouvelle",
  "settings.categoriesCard.outputFolder": "Dossier de sortie",
  "settings.categoriesCard.outputFolder.hint":
    "À l'intérieur du dossier des terminés",
  "settings.categoriesCard.defaultPriority": "Priorité par défaut",
  "settings.categoriesCard.capLabel": "Limite de vitesse pour cette catégorie",
  "settings.categoriesCard.capHint": "La limite globale s'applique toujours",
  "settings.categoriesCard.customCap":
    "Limite de vitesse personnalisée ({unit})",
  "settings.categoriesCard.pp": "Post-traitement",
  "settings.categoriesCard.encrypted": "Archives chiffrées",
  "settings.categoriesCard.duplicates": "Doublons",
  "settings.categoriesCard.followDefault": "Suivre le défaut ({value})",
  "settings.categoriesCard.debrid": "Envoyer les torrents à debrid",
  "settings.categoriesCard.debrid.none": "Ne pas utiliser debrid",
  "settings.categoriesCard.debrid.hint":
    "Les torrents et liens magnet de cette catégorie vont à ce compte debrid au lieu d'être refusés.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Envoie le NZB et son nom à TorBox, qui le récupère et met les fichiers à disposition en HTTPS. Le repli ne le fait que lorsque vos serveurs ne peuvent pas terminer la tâche, ou qu'aucun n'est configuré.",
  "settings.categoriesCard.torbox.off": "Désactivé",
  "settings.categoriesCard.torbox.fallback": "Repli",
  "settings.categoriesCard.torbox.always": "Toujours",
  "settings.categoriesCard.torboxAccount": "Compte TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automatique",
  "settings.categoriesCard.debridUncached": "S'il n'est pas en cache",
  "settings.categoriesCard.debridUncached.hint":
    "Ce qui arrive à un torrent de cette catégorie quand le service debrid ne l'a pas en cache.",
  "settings.categoriesCard.debridUnknown": "Si le service ne peut pas le dire",
  "settings.categoriesCard.debridUnknown.hint":
    "Idem quand le service n'a pas de vérification du cache (Real-Debrid, AllDebrid), que la vérification échoue ou que le torrent n'a pas de hash d'information. Le téléchargement n'est jamais retenu.",
  "settings.categoriesCard.debridPolicy.debrid": "Envoyer à debrid quand même",
  "settings.categoriesCard.debridPolicy.torrent":
    "Télécharger avec le client BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Refuser",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Traiter comme non mis en cache",
  "settings.categoriesCard.debridPolicy.custom":
    "Ordre personnalisé (défini par l'API)",
  "settings.categoriesCard.matchNames": "Noms correspondants",
  "settings.categoriesCard.matchNames.hint":
    "Utilisés lorsqu'une tâche arrive sans catégorie",
  "settings.categoriesCard.aliasesLabel": "Alias",
  "settings.categoriesCard.aliases.hint":
    "Autres noms de cette catégorie, comme la catégorie ou le numéro d'un indexeur. Utilisez * pour n'importe quel texte et ? pour un caractère ; la casse est ignorée. Le nom exact de la catégorie l'emporte, puis la première catégorie de la liste dont un alias correspond.",
  "settings.categoriesCard.direct": "Extraction directe",
  "settings.categoriesCard.direct.hint":
    "Extrait les archives pendant que le reste se télécharge ; termine plus tôt sur les grosses tâches, mais sollicite davantage le disque",
  "settings.categoriesCard.direct.followHint":
    "Suit le défaut du volet Post-traitement. Extrait les archives pendant que le reste se télécharge ; termine plus tôt sur les grosses tâches, mais sollicite davantage le disque",
  "settings.categoriesCard.deobfuscate": "Renommer les fichiers obfusqués",
  "settings.categoriesCard.deobfuscate.hint":
    "Rétablit les vrais noms à partir des en-têtes d'archive, de l'objet du NZB et du type de fichier",
  "settings.categoriesCard.deobfuscate.followHint":
    "Suit le défaut du volet Post-traitement. Rétablit les vrais noms à partir des en-têtes d'archive, de l'objet du NZB et du type de fichier",
  "settings.categoriesCard.samples": "Supprimer les fichiers d'échantillon",
  "settings.categoriesCard.samples.hint":
    "Supprime les fichiers sample et proof bien plus petits que la vidéo principale",
  "settings.categoriesCard.samples.followHint":
    "Suit le défaut du volet Post-traitement. Supprime les fichiers sample et proof bien plus petits que la vidéo principale",
  "settings.categoriesCard.hardlink":
    "Créer des liens physiques vers les fichiers terminés pendant le téléchargement",
  "settings.categoriesCard.hardlink.notPossible":
    "Impossible actuellement : {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Lie les fichiers vérifiés qui ne sont pas des archives dans le dossier de la tâche sous Terminés pendant que le reste se télécharge ; retirés si la tâche échoue",
  "settings.categoriesCard.hardlink.followHint":
    "Suit le défaut du volet Post-traitement. Lie les fichiers vérifiés qui ne sont pas des archives dans le dossier de la tâche sous Terminés pendant que le reste se télécharge ; retirés si la tâche échoue",
  "settings.categoriesCard.sbl":
    "Toujours démarrer avant les catégories de priorité inférieure",
  "settings.categoriesCard.deleteTitle": "Supprimer la catégorie {name} ?",
  "settings.categoriesCard.deleteButton": "Supprimer la catégorie",
  "settings.categoriesCard.deleteBody":
    "Les téléchargements déjà terminés ne sont pas touchés. Les téléchargements en attente ou actifs de cette catégorie sont déplacés vers :",
  "settings.categoriesCard.moveTo":
    "Déplacer les téléchargements en attente vers",
  "settings.categoriesCard.defaultCategory": "Catégorie par défaut",
  "settings.clientKeysBox.couldNotCopy": "Copie impossible",
  "settings.clientKeysBox.copied": "Clé copiée",
  "settings.clientKeysBox.copyByHand":
    "Sélectionnez la clé et copiez-la manuellement.",
  "settings.clientKeysBox.newKeyFor": "Nouvelle clé pour {name}",
  "settings.clientKeysBox.keyFor": "Clé pour {name}",
  "settings.clientKeysBox.shownOnce":
    "Copiez-la maintenant. Elle n'est affichée qu'une seule fois ; Gonzo n'en conserve qu'un hash et ne peut pas la réafficher.",
  "settings.clientKeysBox.copyKey": "Copier la clé",
  "settings.clientKeysBox.apiKey": "Clé d'API",
  "settings.clientKeysBox.rotatedHint":
    "L'ancienne clé ne fonctionne plus. Donnez celle-ci à l'application.",
  "settings.clientKeysBox.newHint":
    "Donnez cette clé à l'application comme clé d'API.",
  "settings.clientKeysBox.nameRequired":
    "Nommez l'application qui utilisera cette clé",
  "settings.clientKeysBox.new.title": "Nouvelle clé",
  "settings.clientKeysBox.new.description":
    "Une clé par application, pour pouvoir désactiver ou renouveler chacune séparément.",
  "settings.clientKeysBox.create": "Créer la clé",
  "settings.clientKeysBox.app": "Application",
  "settings.clientKeysBox.app.placeholder": "Outil ou application",
  "settings.clientKeysBox.can": "Peut",
  "settings.clientKeysBox.couldNotEnable": "Impossible d'activer {name}",
  "settings.clientKeysBox.couldNotDisable": "Impossible de désactiver {name}",
  "settings.clientKeysBox.revokedToast": "La clé de {name} a été révoquée",
  "settings.clientKeysBox.title": "Clés d'API par application",
  "settings.clientKeysBox.sub":
    "Une clé par client, pour qu'une application ne puisse jamais retirer ce qu'une autre a ajouté. Chaque clé ne voit et ne modifie que ses propres tâches, sauf accès complet.",
  "settings.clientKeysBox.newKey": "Nouvelle clé",
  "settings.clientKeysBox.what": "les clés d'API",
  "settings.clientKeysBox.empty":
    "Aucune clé par application pour l'instant. Nouvelle clé crée la première.",
  "settings.clientKeysBox.col.app": "Application",
  "settings.clientKeysBox.col.key": "Clé",
  "settings.clientKeysBox.col.can": "Peut",
  "settings.clientKeysBox.col.lastUsed": "Dernière utilisation",
  "settings.clientKeysBox.col.on": "Active",
  "settings.clientKeysBox.col.actions": "Actions",
  "settings.clientKeysBox.neverUsed": "jamais utilisée",
  "settings.clientKeysBox.enable": "Activer {name}",
  "settings.clientKeysBox.rotate": "Renouveler {name}",
  "settings.clientKeysBox.revoke": "Révoquer {name}",
  "settings.clientKeysBox.rotateTitle": "Renouveler la clé de {name} ?",
  "settings.clientKeysBox.rotateButton": "Renouveler la clé",
  "settings.clientKeysBox.rotateBody":
    "La clé actuelle cesse de fonctionner immédiatement. Il faut donner la nouvelle à {name}.",
  "settings.clientKeysBox.revokeTitle": "Révoquer la clé de {name} ?",
  "settings.clientKeysBox.revokeButton": "Révoquer la clé",
  "settings.clientKeysBox.revokeBody":
    "La clé cesse de fonctionner immédiatement et ne peut pas être rétablie ; créez une nouvelle clé si {name} a de nouveau besoin d'accès.",
  "settings.apiTokensBox.copied": "{what} copié",
  "settings.apiTokensBox.couldNotCopy": "Copie impossible",
  "settings.apiTokensBox.copyByHand":
    "Sélectionnez le {what} et copiez-le manuellement.",
  "settings.apiTokensBox.whatToken": "Jeton",
  "settings.apiTokensBox.whatTokenLower": "jeton",
  "settings.apiTokensBox.tokenTitle": "Jeton {name}",
  "settings.apiTokensBox.shownOnce":
    "Copiez-le maintenant. Il n'est affiché qu'une seule fois ; Gonzo n'en conserve qu'un hash et ne peut pas le réafficher.",
  "settings.apiTokensBox.copyToken": "Copier le jeton",
  "settings.apiTokensBox.apiToken": "Jeton d'API",
  "settings.apiTokensBox.bearerHint":
    "Envoyez-le sous la forme Authorization: Bearer, jamais dans l'adresse.",
  "settings.apiTokensBox.tryIt": "Essayer",
  "settings.apiTokensBox.nameRequired": "Nommez ce qui utilisera ce jeton",
  "settings.apiTokensBox.new.title": "Nouveau jeton",
  "settings.apiTokensBox.new.description":
    "Un jeton agit en votre nom et ne fait jamais plus que ce que votre rôle permet.",
  "settings.apiTokensBox.create": "Créer le jeton",
  "settings.apiTokensBox.name": "Nom",
  "settings.apiTokensBox.name.placeholder": "Script ou outil",
  "settings.apiTokensBox.can": "Peut",
  "settings.apiTokensBox.viewerHint":
    "Un lecteur ne peut créer que des jetons en lecture.",
  "settings.apiTokensBox.expires": "Expire",
  "settings.apiTokensBox.revokedToast": "Le jeton {name} a été révoqué",
  "settings.apiTokensBox.title": "Jetons d'API personnels",
  "settings.apiTokensBox.sub":
    "Pour les scripts et outils qui appellent l'API native en votre nom. Chaque jeton a une portée et peut être révoqué séparément.",
  "settings.apiTokensBox.everyone": "Jetons de tout le monde",
  "settings.apiTokensBox.newToken": "Nouveau jeton",
  "settings.apiTokensBox.what": "les jetons d'API",
  "settings.apiTokensBox.emptyEveryone":
    "Personne n'a encore créé de jeton. Nouveau jeton crée le premier.",
  "settings.apiTokensBox.emptyMine":
    "Vous n'avez pas encore de jeton. Nouveau jeton crée le premier.",
  "settings.apiTokensBox.col.name": "Nom",
  "settings.apiTokensBox.col.user": "Utilisateur",
  "settings.apiTokensBox.col.token": "Jeton",
  "settings.apiTokensBox.col.can": "Peut",
  "settings.apiTokensBox.col.lastUsed": "Dernière utilisation",
  "settings.apiTokensBox.col.expires": "Expire",
  "settings.apiTokensBox.col.actions": "Actions",
  "settings.apiTokensBox.limitedTo": "limité à {scope}",
  "settings.apiTokensBox.neverUsed": "jamais utilisé",
  "settings.apiTokensBox.expired": "expiré",
  "settings.apiTokensBox.revoke": "Révoquer {name}",
  "settings.apiTokensBox.revokeTitle": "Révoquer {name} ?",
  "settings.apiTokensBox.revokeButton": "Révoquer le jeton",
  "settings.apiTokensBox.revokeBody":
    "Le jeton cesse de fonctionner immédiatement, ainsi que tout flux d'événements qu'il a ouvert. Il ne peut pas être rétabli ; créez un nouveau jeton si quelque chose a encore besoin d'accès.",
  "settings.destinations.kind.folder": "Dossier ou montage",
  "settings.destinations.kind.folder.hint":
    "Un dossier dans lequel Gonzo peut écrire : un disque local, ou un partage NFS ou SMB monté dans le conteneur",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Transfert de fichiers SSH, clé d'hôte épinglée",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "FTP simple, ou FTP sur TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Un partage Windows ou Samba, SMB 2 et 3",
  "settings.destinations.kind.s3": "Stockage S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 et autres stockages compatibles S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Une collection WebDAV en http ou https",
  "settings.destinations.err.name": "Donnez un nom à la destination.",
  "settings.destinations.err.number":
    "Saisissez un nombre entier, ou laissez vide pour aucune limite.",
  "settings.destinations.err.path":
    "Utilisez un chemin absolu, commençant par /.",
  "settings.destinations.err.bucket": "Saisissez le nom du bucket.",
  "settings.destinations.err.accessKey": "Saisissez la clé d'accès.",
  "settings.destinations.err.secretKey": "Saisissez la clé secrète.",
  "settings.destinations.err.url":
    "Saisissez l'adresse, par exemple https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Saisissez le nom d'hôte ou l'adresse du serveur.",
  "settings.destinations.err.port": "Le port est compris entre 1 et 65535.",
  "settings.destinations.err.share": "Saisissez le nom du partage.",
  "settings.destinations.err.username": "Saisissez le nom d'utilisateur.",
  "settings.destinations.err.password":
    "Saisissez le mot de passe, ou utilisez une clé privée.",
  "settings.destinations.err.privateKey": "Collez la clé privée.",
  "settings.destinations.keepsBoth":
    "Conserve les {count} plus récentes ou celles de moins de {days} jours",
  "settings.destinations.keepsCount": "Conserve les {count} plus récentes",
  "settings.destinations.keepsDays": "Conserve celles de moins de {days} jours",
  "settings.destinations.keepsAll": "Conserve tout",
  "settings.destinations.notUploaded": "Pas encore envoyée",
  "settings.destinations.uploaded": "Envoyée",
  "settings.destinations.failed": "Échec",
  "settings.destinationsCard.fetched": "Sauvegarde téléchargée",
  "settings.destinationsCard.fetchedBody":
    "{name} figure dans la liste des sauvegardes ; vérifiez-la et restaurez-la.",
  "settings.destinationsCard.couldNotDownload": "Téléchargement impossible",
  "settings.destinationsCard.remote.title": "Sauvegardes sur {name}",
  "settings.destinationsCard.remote.description":
    "Téléchargez-en une dans la liste des sauvegardes, puis restaurez-la comme d'habitude.",
  "settings.destinationsCard.couldNotList":
    "Impossible de lister les sauvegardes à cet endroit",
  "settings.destinationsCard.connecting": "Connexion à {name}…",
  "settings.destinationsCard.noneStored":
    "Aucune sauvegarde Gonzo n'est encore stockée sur cette destination.",
  "settings.destinationsCard.remote.newestFirst":
    "Sauvegardes sur {name}, les plus récentes d'abord",
  "settings.destinationsCard.col.file": "Fichier",
  "settings.destinationsCard.col.made": "Créée",
  "settings.destinationsCard.col.size": "Taille",
  "settings.destinationsCard.col.kind": "Type",
  "settings.destinationsCard.col.actions": "Actions",
  "settings.destinationsCard.restore": "Restaurer",
  "settings.destinationsCard.download": "Télécharger",
  "settings.destinationsCard.restoreFile": "Restaurer {name}",
  "settings.destinationsCard.downloadFile": "Télécharger {name}",
  "settings.destinationsCard.uploadStarted": "Envoi démarré",
  "settings.destinationsCard.uploadStartedBody":
    "La sauvegarde la plus récente est copiée vers {name}.",
  "settings.destinationsCard.couldNotUpload": "Envoi impossible",
  "settings.destinationsCard.removed": "Destination retirée",
  "settings.destinationsCard.couldNotRemove": "Impossible de retirer",
  "settings.destinationsCard.title": "Destinations distantes",
  "settings.destinationsCard.sub":
    "Chaque sauvegarde est copiée ici après son écriture, pour qu'un disque perdu n'emporte pas les sauvegardes avec lui.",
  "settings.destinationsCard.add": "Ajouter une destination",
  "settings.destinationsCard.what": "les destinations",
  "settings.destinationsCard.empty":
    "Aucune destination distante. Ajoutez une destination SFTP, FTP, SMB, S3, WebDAV ou un dossier monté pour conserver des copies hors de ce serveur.",
  "settings.destinationsCard.col.destination": "Destination",
  "settings.destinationsCard.col.type": "Type",
  "settings.destinationsCard.col.lastUpload": "Dernier envoi",
  "settings.destinationsCard.off": "Désactivée",
  "settings.destinationsCard.uploadNewest":
    "Envoyer la sauvegarde la plus récente vers {name}",
  "settings.destinationsCard.backupsOn": "Sauvegardes sur {name}",
  "settings.destinationsCard.edit": "Modifier {name}",
  "settings.destinationsCard.remove": "Retirer {name}",
  "settings.destinationsCard.removeTitle": "Retirer {name} ?",
  "settings.destinationsCard.removeButton": "Retirer la destination",
  "settings.destinationsCard.removeBody":
    "Gonzo cesse d'y copier les sauvegardes. Les sauvegardes déjà stockées sur la destination ne sont pas supprimées.",
  "settings.destinationEditor.step.connect": "Se connecter et s'authentifier",
  "settings.destinationEditor.step.write": "Écrire un fichier de test",
  "settings.destinationEditor.step.read": "Le relire",
  "settings.destinationEditor.step.delete": "Le supprimer",
  "settings.destinationEditor.hostKeyFirst":
    "Testez d'abord la connexion : la clé d'hôte qu'elle affiche est épinglée.",
  "settings.destinationEditor.added": "Destination ajoutée",
  "settings.destinationEditor.savedToast": "Destination enregistrée",
  "settings.destinationEditor.addTitle": "Ajouter une destination",
  "settings.destinationEditor.editTitle": "Modifier la destination · {name}",
  "settings.destinationEditor.couldNotSave":
    "Impossible d'enregistrer la destination",
  "settings.destinationEditor.name": "Nom",
  "settings.destinationEditor.name.placeholder": "NAS, bucket externe",
  "settings.destinationEditor.type": "Type",
  "settings.destinationEditor.folder": "Dossier",
  "settings.destinationEditor.folder.hint":
    "Pour NFS, montez l'export dans le conteneur (un volume Docker ou un volume Kubernetes) et choisissez ici le point de montage",
  "settings.destinationEditor.host": "Hôte",
  "settings.destinationEditor.port": "Port",
  "settings.destinationEditor.share": "Partage",
  "settings.destinationEditor.domain": "Domaine",
  "settings.destinationEditor.optional": "Facultatif",
  "settings.destinationEditor.userName": "Nom d'utilisateur",
  "settings.destinationEditor.userName.ftpHint":
    "Vide pour une connexion anonyme",
  "settings.destinationEditor.dirInShare": "Répertoire dans le partage",
  "settings.destinationEditor.dir": "Répertoire",
  "settings.destinationEditor.dir.hint": "Créé s'il n'existe pas",
  "settings.destinationEditor.signInWith": "Se connecter avec",
  "settings.destinationEditor.auth.password": "Mot de passe",
  "settings.destinationEditor.auth.key": "Clé privée",
  "settings.destinationEditor.password": "Mot de passe",
  "settings.destinationEditor.password.stored":
    "Enregistré ; saisissez-en un nouveau pour le remplacer",
  "settings.destinationEditor.keyPassphrase": "Phrase secrète de la clé",
  "settings.destinationEditor.keyPassphrase.hint":
    "Seulement si la clé est chiffrée",
  "settings.destinationEditor.privateKey": "Clé privée",
  "settings.destinationEditor.privateKey.stored":
    "Enregistrée ; collez une nouvelle clé pour la remplacer",
  "settings.destinationEditor.privateKey.hint":
    "Enregistrée comme secret et jamais réaffichée",
  "settings.destinationEditor.pinned": "Clé d'hôte épinglée",
  "settings.destinationEditor.forget": "Oublier",
  "settings.destinationEditor.notPinned":
    "Pas encore épinglée. Testez la connexion : la clé présentée par le serveur est épinglée, et une clé différente est refusée à partir de là.",
  "settings.destinationEditor.security": "Sécurité",
  "settings.destinationEditor.tls.none": "Aucune (FTP simple)",
  "settings.destinationEditor.tls.explicit": "TLS explicite (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "TLS implicite (FTPS, port 990)",
  "settings.destinationEditor.tls.plainHint":
    "Le FTP simple envoie le mot de passe en clair",
  "settings.destinationEditor.tls.checkedHint":
    "Le certificat est vérifié par rapport aux racines du système",
  "settings.destinationEditor.endpoint": "Point de terminaison",
  "settings.destinationEditor.endpoint.hint":
    "Vide pour AWS. MinIO, Backblaze B2, Wasabi et Cloudflare R2 ont le leur",
  "settings.destinationEditor.region": "Région",
  "settings.destinationEditor.region.hint": "auto pour Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Préfixe",
  "settings.destinationEditor.prefix.hint":
    "Les sauvegardes sont placées sous ce préfixe de clé",
  "settings.destinationEditor.accessKey": "Clé d'accès",
  "settings.destinationEditor.secretKey": "Clé secrète",
  "settings.destinationEditor.pathStyle": "Adressage par chemin",
  "settings.destinationEditor.address": "Adresse",
  "settings.destinationEditor.address.hint":
    "La collection où les sauvegardes sont conservées ; créée si elle manque",
  "settings.destinationEditor.certPin": "Épinglage du certificat",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 du certificat du serveur",
  "settings.destinationEditor.certPin.hint":
    "Facultatif : ne faire confiance qu'à ce certificat, pour un serveur à certificat auto-signé",
  "settings.destinationEditor.skipVerify": "Ne pas vérifier le certificat",
  "settings.destinationEditor.skipVerify.hint":
    "Tout le monde sur le réseau peut alors lire le trafic",
  "settings.destinationEditor.keepNewest": "Conserver les plus récentes",
  "settings.destinationEditor.noLimit": "Aucune limite",
  "settings.destinationEditor.keepNewest.hint": "Sauvegardes",
  "settings.destinationEditor.keepFor": "Conserver pendant",
  "settings.destinationEditor.keepFor.hint":
    "Jours. Si les deux sont définis, une sauvegarde est conservée dès que l'un des deux la garde",
  "settings.destinationEditor.retention.proxy":
    "La rétention ne supprime là-bas que les fichiers de sauvegarde propres à Gonzo, jamais la plus récente ni celle faite avant une mise à niveau. Cette destination passe par le proxy sortant.",
  "settings.destinationEditor.retention.folder":
    "La rétention ne supprime là-bas que les fichiers de sauvegarde propres à Gonzo, jamais la plus récente ni celle faite avant une mise à niveau. Un dossier est écrit directement.",
  "settings.destinationEditor.retention.direct":
    "La rétention ne supprime là-bas que les fichiers de sauvegarde propres à Gonzo, jamais la plus récente ni celle faite avant une mise à niveau. Cette destination se connecte directement ; le proxy sortant ne s'applique pas.",
  "settings.destinationEditor.enabled": "Activée",
  "settings.destinationEditor.beforeUpgrade":
    "Envoyer aussi la sauvegarde faite avant une mise à niveau",
  "settings.destinationEditor.testing": "Test en cours…",
  "settings.destinationEditor.testConnection": "Tester la connexion",
  "settings.destinationEditor.testResult": "Résultat du test de connexion",
  "settings.destinationEditor.works":
    "La destination fonctionne : un fichier de test a été écrit, relu et supprimé.",
  "settings.destinationEditor.hostKeyPinned":
    "La clé d'hôte {key} est épinglée.",
  "settings.destinationEditor.hostKeyShown": "Clé d'hôte {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "La clé d'hôte du serveur a changé",
  "settings.destinationEditor.hostKeyChanged.body":
    "Il a présenté une clé différente de celle épinglée. Si vous avez réinstallé le serveur, épinglez la nouvelle clé ; sinon, quelqu'un intercepte peut-être la connexion.",
  "settings.destinationEditor.pinNewKey": "Épingler la nouvelle clé",
  "settings.destinationEditor.certNotTrusted": "Certificat non approuvé",
  "settings.destinationEditor.certNotTrusted.body":
    "Le certificat du serveur a pour SHA-256 {fingerprint}. S'il s'agit bien de celui attendu, épinglez-le pour lui faire confiance.",
  "settings.destinationEditor.pinCert": "Épingler ce certificat",
  "settings.downloadsPane.couldNotLoad": "Chargement impossible",
  "settings.downloadsPane.couldNotLoadLimit": "Impossible de charger la limite",
  "settings.downloadsPane.limitError":
    "Saisissez un nombre, 0 ou plus. 0 signifie aucune limite.",
  "settings.downloadsPane.limitRemoved": "Limite de bande passante supprimée",
  "settings.downloadsPane.limitSaved": "Limite de bande passante enregistrée",
  "settings.downloadsPane.bandwidth.title": "Limite de bande passante",
  "settings.downloadsPane.bandwidth.description":
    "Le maximum que tous les téléchargements ensemble peuvent utiliser. Une règle du planning ou le bouton pause la modifie pour un temps ; le planning reprend la main à son heure suivante.",
  "settings.downloadsPane.bandwidth.save":
    "Enregistrer la limite de bande passante",
  "settings.speedLimits.title": "Limites par protocole",
  "settings.speedLimits.description":
    "Chaque protocole peut avoir une limite sous la limite globale ci-dessus, qui s'applique à tous ensemble : une limite supérieure est ramenée à celle-ci, et un protocole sans limite est retenu par elle. L'envoi BitTorrent n'est pas un téléchargement, la limite globale ne le plafonne donc pas. 0 signifie aucune limite.",
  "settings.speedLimits.alt": "{name}, alternative",
  "settings.speedLimits.altGlobal": "Limite globale, alternative",
  "settings.speedLimits.altOn": "Vitesses alternatives",
  "settings.speedLimits.altOn.hint":
    "Quand elles sont activées, les valeurs alternatives remplacent les valeurs normales là où elles sont définies (supérieures à 0). Une règle du planning peut les activer pour une plage horaire.",
  "settings.speedLimits.hint": "S'applique à chaque valeur ci-dessus.",
  "settings.speedLimits.save": "Enregistrer les limites par protocole",
  "settings.speedLimits.saved": "Limites par protocole enregistrées",
  "settings.speedLimits.couldNotLoad":
    "Impossible de charger les limites par protocole",
  "settings.downloadsPane.limit": "Limite",
  "settings.downloadsPane.limit.hint": "0 signifie aucune limite.",
  "settings.downloadsPane.unit": "Unité",
  "settings.downloadsPane.cancelSaved": "Comportement d'annulation enregistré",
  "settings.downloadsPane.cancel.title": "Lorsqu'un téléchargement est annulé",
  "settings.downloadsPane.cancel.save":
    "Enregistrer le comportement d'annulation",
  "settings.downloadsPane.files": "Fichiers téléchargés",
  "settings.downloadsPane.files.hint":
    "S'applique lorsque la demande d'annulation ne précise rien. Les téléchargements terminés ne sont jamais touchés.",
  "settings.downloadsPane.files.retain":
    "Conserver les fichiers déjà téléchargés",
  "settings.downloadsPane.files.delete":
    "Supprimer les fichiers déjà téléchargés",
  "settings.downloadsPane.delayError":
    "Saisissez un nombre entier de minutes, de 0 à 1440.",
  "settings.downloadsPane.delayOff":
    "Les publications très récentes ne sont plus retenues",
  "settings.downloadsPane.delaySaved": "Délai de propagation enregistré",
  "settings.downloadsPane.delay.title":
    "Retenir les publications très récentes",
  "settings.downloadsPane.delay.description":
    "Une tâche dont l'article le plus récent a été publié il y a moins que ce délai attend dans la file d'attente, pour que chaque serveur l'ait avant le début du téléchargement. La file d'attente indique quand elle démarre. La priorité forcée et le démarrage forcé ignorent l'attente.",
  "settings.downloadsPane.delay.save": "Enregistrer le délai de propagation",
  "settings.downloadsPane.delay": "Délai de propagation (minutes)",
  "settings.downloadsPane.delay.hint": "0 ne retient rien",
  "settings.downloadsPane.jobsError": "Saisissez un nombre entier de 1 à 8.",
  "settings.downloadsPane.jobsSaved":
    "Nombre de tâches téléchargées simultanément enregistré",
  "settings.downloadsPane.jobs.title": "Tâches téléchargées simultanément",
  "settings.downloadsPane.jobs.description":
    "Combien de tâches se téléchargent en même temps, dans l'ordre de la file d'attente. Seules comptent les tâches qui utilisent des connexions : une tâche qui n'a reçu aucune donnée depuis quelques secondes est bloquée et ne compte plus jusqu'à ce qu'elle reparte, de sorte qu'il y a toujours jusqu'à ce nombre de tâches productives. Quel que soit ce nombre, la tâche suivante démarre aussi d'elle-même lorsque les connexions d'un serveur restent inactives pendant quelques secondes parce que les tâches en cours n'ont plus rien à y récupérer ; une tâche lente ou bloquée ne bloque donc jamais la file d'attente. Les limites de connexions des serveurs valent pour toutes les tâches ensemble, et la tâche en tête de la file obtient les connexions en premier.",
  "settings.downloadsPane.jobs.save": "Enregistrer les tâches simultanées",
  "settings.downloadsPane.jobs": "Tâches téléchargées simultanément",
  "settings.downloadsPane.jobs.hint": "De 1 à 8 ; 1 par défaut",
  "settings.downloadsPane.hopelessSaved": "Enregistré",
  "settings.downloadsPane.hopeless.title": "Tâches qui ne peuvent pas aboutir",
  "settings.downloadsPane.hopeless.description":
    "Lorsque plus d'articles manquent sur tous les serveurs que les données de récupération de la tâche ne peuvent en réparer, la tâche est arrêtée et échoue aussitôt au lieu de télécharger le reste. Les fichiers téléchargés jusque-là sont conservés pour une nouvelle tentative.",
  "settings.downloadsPane.hopeless":
    "Faire échouer les tâches qui ne peuvent pas aboutir",
  "settings.downloadsPane.hopeless.hint":
    "Activé par défaut, comme fail_hopeless_jobs de SABnzbd. Jusqu'à 5 articles manquants n'arrêtent jamais une tâche.",
  "settings.downloadsPane.wholeError": "Saisissez un nombre entier, 0 ou plus.",
  "settings.downloadsPane.retentionSaved":
    "Rétention de l'historique enregistrée",
  "settings.downloadsPane.retention.title": "Rétention de l'historique",
  "settings.downloadsPane.retention.description":
    "Les anciennes entrées sont retirées automatiquement de l'Historique. Les fichiers téléchargés dans votre dossier des terminés ne sont jamais supprimés. 0 conserve tout.",
  "settings.downloadsPane.retention.save":
    "Enregistrer la rétention de l'historique",
  "settings.downloadsPane.keepDays": "Conserver les entrées pendant (jours)",
  "settings.downloadsPane.keepDays.hint": "Les plus anciennes sont retirées",
  "settings.downloadsPane.keepCount": "Conserver au plus (entrées)",
  "settings.downloadsPane.keepCount.hint":
    "Les plus anciennes entrées partent en premier",
  "settings.downloadsPane.web.title": "Téléchargements de fichiers web",
  "settings.downloadsPane.web.description":
    "Les liens ajoutés comme fichiers web sont téléchargés en HTTP ou HTTPS, en plusieurs parties à la fois lorsque le serveur le permet. La limite de bande passante ci-dessus s’y applique aussi.",
  "settings.downloadsPane.web.save":
    "Enregistrer les réglages des fichiers web",
  "settings.downloadsPane.web.saved": "Réglages des fichiers web enregistrés",
  "settings.downloadsPane.web.conns": "Connexions par hôte",
  "settings.downloadsPane.web.conns.hint":
    "Ouvertes en même temps vers un hôte, pour toutes les tâches.",
  "settings.downloadsPane.web.connsError":
    "Saisissez un nombre entier de 1 à 16.",
  "settings.downloadsPane.sites.title":
    "Identifiants des sites de fichiers web",
  "settings.downloadsPane.sites.description":
    "En-têtes et cookie envoyés à un site lorsqu’un fichier web en est téléchargé, par exemple un en-tête Authorization. Ils ne vont qu’à ce site. Ils sont affichés masqués ici ; le masquage n’est pas du chiffrement.",
  "settings.downloadsPane.sites.none": "Aucun site n’a d’identifiants.",
  "settings.downloadsPane.sites.summary":
    "En-têtes : {headers} · Cookie : {cookie, select, yes {défini} other {aucun}}",
  "settings.downloadsPane.sites.remove": "Supprimer",
  "settings.downloadsPane.sites.removeAria":
    "Supprimer les identifiants de {host}",
  "settings.downloadsPane.sites.removed": "Identifiants supprimés",
  "settings.downloadsPane.sites.saved": "Identifiants enregistrés",
  "settings.downloadsPane.sites.host": "Site",
  "settings.downloadsPane.sites.host.hint":
    "Un nom d’hôte tel que files.example.org, avec le port s’il n’est pas celui par défaut. Enregistrer à nouveau un site remplace ses identifiants.",
  "settings.downloadsPane.sites.hostError": "Saisissez le nom d’hôte du site.",
  "settings.downloadsPane.sites.headers": "En-têtes",
  "settings.downloadsPane.sites.headers.hint":
    "Un par ligne, sous la forme Nom: valeur",
  "settings.downloadsPane.sites.headerError":
    "Écrivez chaque en-tête sous la forme Nom: valeur.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Par exemple session=abc123",
  "settings.downloadsPane.sites.save": "Enregistrer les identifiants",
  "settings.debridRules.title": "Règles de routage",
  "settings.debridRules.description":
    "Les règles décident, dans l'ordre, où va un téléchargement. La première règle qui correspond l'emporte ; un téléchargement qu'aucune règle ne concerne suit le réglage de sa catégorie.",
  "settings.debridRules.none":
    "Aucune règle pour l'instant. Chaque téléchargement suit le réglage de sa catégorie.",
  "settings.debridRules.matchesAll": "Correspond à tous les téléchargements",
  "settings.debridRules.off": "inactive",
  "settings.debridRules.up": "Haut",
  "settings.debridRules.down": "Bas",
  "settings.debridRules.edit": "Modifier",
  "settings.debridRules.remove": "Supprimer",
  "settings.debridRules.upAria": "Monter la règle {name}",
  "settings.debridRules.downAria": "Descendre la règle {name}",
  "settings.debridRules.editAria": "Modifier la règle {name}",
  "settings.debridRules.removeAria": "Supprimer la règle {name}",
  "settings.debridRules.add": "Ajouter une règle",
  "settings.debridRules.formAria": "Règle de routage",
  "settings.debridRules.name": "Nom",
  "settings.debridRules.nameError": "Donnez un nom à la règle.",
  "settings.debridRules.numberError":
    "Les tailles et les attentes sont des nombres supérieurs ou égaux à 0.",
  "settings.debridRules.enabled": "La règle est active",
  "settings.debridRules.categories": "Catégories",
  "settings.debridRules.list.hint":
    "Séparés par des virgules. Vide correspond à tout.",
  "settings.debridRules.minSize": "Taille minimale (Gio)",
  "settings.debridRules.maxSize": "Taille maximale (Gio)",
  "settings.debridRules.size.hint":
    "Vide ou 0 signifie aucune limite. Un téléchargement de taille inconnue ne correspond à aucune limite de taille.",
  "settings.debridRules.indexers": "Indexeurs ou flux",
  "settings.debridRules.trackers": "Trackers",
  "settings.debridRules.trackers.hint":
    "Noms d'hôte séparés par des virgules ; un sous-domaine correspond aussi.",
  "settings.debridRules.kinds": "Type de téléchargement",
  "settings.debridRules.kind.torrent_file": "Fichier .torrent",
  "settings.debridRules.kind.magnet": "Lien magnet",
  "settings.debridRules.kind.hoster_link": "Lien vers un hébergeur de fichiers",
  "settings.debridRules.send": "Envoyer à",
  "settings.debridRules.send.follow": "Le compte de la catégorie",
  "settings.debridRules.send.accounts": "Ces comptes debrid",
  "settings.debridRules.send.direct": "Aucun compte debrid (direct)",
  "settings.debridRules.account": "Compte {n}",
  "settings.debridRules.noAccount": "Aucun",
  "settings.debridRules.onlyCached": "Seulement si en cache",
  "settings.debridRules.onlyCached.hint":
    "N'utiliser le compte que pour ce que le service a en cache ; le reste suit les étapes ci-dessous, ou le client BitTorrent.",
  "settings.debridRules.routes": "Étapes",
  "settings.debridRules.routes.follow": "Les étapes de la catégorie",
  "settings.debridRules.wait":
    "Attente maximale pour un élément pas en cache (minutes)",
  "settings.debridRules.wait.hint":
    "Ensuite la tâche passe à l'étape suivante, ou échoue s'il n'en reste aucune. 0 suit le réglage par défaut ci-dessous.",
  "settings.debridRules.saveRule": "Enregistrer la règle",
  "settings.debridRules.cancel": "Annuler",
  "settings.debridRules.saved": "Règles de routage enregistrées",
  "settings.debridRules.defaultWait": "Attente maximale par défaut (minutes)",
  "settings.debridRules.defaultWait.hint":
    "Pour un élément que le service doit d'abord récupérer lui-même. 0 attend aussi longtemps que le service le demande.",
  "settings.debridRules.saveWait": "Enregistrer l'attente par défaut",
  "settings.debridRules.testTitle": "Tester un téléchargement d'exemple",
  "settings.debridRules.sample.category": "Catégorie d'exemple",
  "settings.debridRules.sample.size": "Taille d'exemple (Gio)",
  "settings.debridRules.sample.indexer": "Indexeur d'exemple",
  "settings.debridRules.sample.tracker": "Tracker d'exemple",
  "settings.debridRules.test": "Tester les règles",
  "settings.debridRules.testBad": "Impossible de tester les règles",
  "settings.debridRules.result.rule": "Règle {position} : {name}",
  "settings.debridRules.result.category":
    "Aucune règle ne correspond : le réglage de la catégorie s'applique.",
  "settings.debridRules.result.none":
    "Aucune règle ne correspond et aucun compte debrid ne s'applique.",
  "settings.debridRules.result.accounts": "Comptes : {list}",
  "settings.debridRules.result.wait": "attend {minutes} min au plus",
  "settings.debridRules.cache.any": "Tous",
  "settings.debridRules.cache.cached": "En cache",
  "settings.debridRules.cache.not_cached": "Pas en cache",
  "settings.debridRules.cache.unknown": "Indéterminé",
  "settings.debridRules.route.debrid": "envoyé au service debrid",
  "settings.debridRules.route.torrent": "Client BitTorrent",
  "settings.debridRules.route.refuse": "refusé",
  "settings.debrid.title": "Comptes debrid",
  "settings.debrid.description":
    "Un service debrid récupère un torrent, un lien magnet ou un lien d'hébergeur de son côté et donne à Gonzo des liens HTTPS à télécharger. Aucun port entrant n'est nécessaire et les pairs ne voient jamais votre adresse. Ce que vous téléchargez relève de votre responsabilité et des conditions de chaque service.",
  "settings.debrid.none": "Aucun compte debrid pour l'instant.",
  "settings.debrid.name": "Nom",
  "settings.debrid.service": "Service",
  "settings.debrid.token": "Jeton d'API",
  "settings.debrid.token.hint":
    "Copiez-le depuis la page de compte du service. Il est conservé comme un secret : affiché masqué, tenu hors des journaux et des diagnostics, et inclus dans une sauvegarde uniquement dans son entrée scellée.",
  "settings.debrid.nameError": "Donnez un nom au compte.",
  "settings.debrid.tokenError": "Saisissez le jeton d'API.",
  "settings.debrid.save": "Ajouter le compte",
  "settings.debrid.saved": "Compte debrid ajouté",
  "settings.debrid.removed": "Compte debrid supprimé",
  "settings.debrid.remove": "Supprimer",
  "settings.debrid.removeAria": "Supprimer le compte debrid {name}",
  "settings.debrid.test": "Tester",
  "settings.debrid.testAria": "Tester le compte debrid {name}",
  "settings.debrid.testToken": "Tester le jeton",
  "settings.debrid.testOk": "{service} a accepté le jeton",
  "settings.debrid.testBody": "Compte {user}. {plan}",
  "settings.debrid.testPremium": "Premium jusqu'au {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Aucun abonnement premium actif.",
  "settings.debrid.testBad": "Le jeton n'a pas été accepté",
  "settings.clientKeysBox.owner": "Appartient à",
  "settings.clientKeysBox.owner.none": "Personne : une clé globale",
  "settings.clientKeysBox.owner.hint":
    "Les tâches que cette clé ajoute sont les siennes, et elle ne voit que ses tâches.",
  "settings.clientKeysBox.owner.noneHint":
    "Une clé globale voit toutes les tâches et ajoute des tâches du système.",
  "settings.clientKeysBox.ownedBy": "Appartient à {name}",
  "settings.torrentNet.title": "Réseau des torrents",
  "settings.torrentNet.description":
    "D'où part le trafic des torrents. Les pairs et les trackers voient l'adresse d'où il vient. Liez-le à une interface VPN ou à un proxy SOCKS5 pour garder votre adresse hors de l'essaim ; si ce chemin tombe, les torrents s'arrêtent aussitôt (kill switch).",
  "settings.torrentNet.mode": "Route",
  "settings.torrentNet.mode.direct": "Route par défaut (adresse exposée)",
  "settings.torrentNet.mode.interface": "Interface réseau (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "Le trafic des torrents utilise la route par défaut de cette machine et expose son adresse à chaque pair et tracker. Choisissez une interface ou un proxy, ou exécutez Gonzo derrière un conteneur VPN.",
  "settings.torrentNet.interface": "Interface",
  "settings.torrentNet.interface.choose": "Choisir une interface",
  "settings.torrentNet.interface.up": "active",
  "settings.torrentNet.interface.down": "inactive",
  "settings.torrentNet.interface.saved": "{name} (introuvable ici)",
  "settings.torrentNet.interface.hint":
    "Les sockets, connexions aux pairs, DHT et trackers sont liés à l'adresse de cette interface. Si elle tombe ou perd son adresse, les torrents s'arrêtent.",
  "settings.torrentNet.proxy": "Adresse SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Les pairs et les trackers HTTP passent par le proxy. DHT, uTP et trackers UDP sont désactivés et rien n'écoute les connexions entrantes dans ce mode. Le mot de passe est stocké comme un secret et affiché masqué.",
  "settings.torrentNet.status.direct":
    "Le trafic des torrents utilise la route par défaut (adresse exposée).",
  "settings.torrentNet.status.up": "Lié à {route}.",
  "settings.torrentNet.status.down":
    "Kill switch actif : les torrents sont en pause. {reason}. Ils reprennent d'eux-mêmes quand le chemin revient.",
  "settings.torrentNet.port": "Port d'écoute",
  "settings.torrentNet.port.hint":
    "TCP et UDP, de 1024 à 65535. Redirigez-le vous-même sur votre routeur ou VPN, ou activez la redirection automatique ci-dessous.",
  "settings.torrentNet.port.provisioned":
    "Défini par GONZO_TORRENT_PORT dans le conteneur. Publiez ce port des deux côtés de la redirection, en TCP et en UDP (par exemple 51413:51413 et 51413:51413/udp) ; modifiez-le là.",
  "settings.torrentNet.portMapping": "Rediriger le port avec UPnP et NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Désactivé par défaut. Uniquement pour la route par défaut ; sans effet avec une interface ou un proxy.",
  "settings.torrentNet.checkPort": "Vérifier le port",
  "settings.torrentNet.check.listening":
    "Le port {port} est ouvert sur cette machine : le client torrent y écoute.",
  "settings.torrentNet.check.free":
    "Le port {port} est libre et peut être utilisé. Le client démarre avec le premier torrent.",
  "settings.torrentNet.check.in_use":
    "Le port {port} est utilisé par un autre programme.",
  "settings.torrentNet.check.no_listener":
    "En mode SOCKS5 rien n'écoute, il n'y a donc pas de port à vérifier.",
  "settings.torrentNet.check.path_down":
    "Le chemin réseau est tombé, rien n'est donc lié.",
  "settings.torrentNet.check.cannot_bind":
    "Le port {port} ne peut pas être lié ici.",
  "settings.torrentNet.check.external":
    "Cette vérification n'appelle aucun service externe et ne peut donc pas dire si le port est ouvert depuis Internet. Utilisez pour cela le test depuis Internet.",
  "settings.torrentNet.check.inbound":
    "{count} connexions entrantes de pairs ont été vues.",
  "settings.torrentNet.external": "Tester depuis Internet",
  "settings.torrentNet.external.hint":
    "Demande à un service externe de se connecter à votre port. Rien n'est envoyé tant que vous n'appuyez pas sur le bouton.",
  "settings.torrentNet.external.socks5":
    "Indisponible en mode SOCKS5 : rien n'écoute.",
  "settings.torrentNet.external.service": "Service de test du port",
  "settings.torrentNet.external.service.hint":
    "Adresse d'un service externe qui se connecte à votre port. {placeholder} indique où va le port. Vide : valeur par défaut.",
  "settings.torrentNet.external.confirm.title":
    "Tester le port depuis Internet ?",
  "settings.torrentNet.external.confirm.body":
    "Pour tester le port, Gonzo demande à {host}, un service externe, de se connecter à votre adresse publique sur le port {port}. {host} apprend votre adresse publique et ce port. La requête part par le chemin du trafic torrent. Rien n'est envoyé avant votre confirmation, et la question revient si le service change.",
  "settings.torrentNet.external.confirm.ok": "Tester avec {host}",
  "settings.torrentNet.external.open":
    "Le port {port} est ouvert depuis Internet. Adresse testée : {address}.",
  "settings.torrentNet.external.closed":
    "Le port {port} est fermé depuis Internet. Adresse testée : {address}. Vérifiez la redirection de port de votre routeur ou VPN.",
  "settings.torrentNet.external.notTested": "Test impossible : {reason}",
  "settings.torrentNet.external.reason.socks5": "rien n'écoute en mode SOCKS5.",
  "settings.torrentNet.external.reason.path_down":
    "le chemin réseau est tombé ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "aucun torrent n'est en cours, donc rien ne tient le port. Lancez un torrent et réessayez.",
  "settings.torrentNet.external.reason.bad_url":
    "l'adresse du service n'est pas utilisable.",
  "settings.torrentNet.external.reason.unreached": "{host} est injoignable.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} a donné une réponse que Gonzo ne comprend pas.",
  "settings.torrentNet.save": "Enregistrer le réseau des torrents",
  "settings.torrentNet.saved": "Réseau des torrents enregistré",
  "settings.categoriesCard.seedRatio": "Limite de ratio de partage",
  "settings.categoriesCard.seedRatio.hint":
    "Les torrents terminés de cette catégorie arrêtent le partage à ce ratio (envoyé / taille) et leur copie de partage est supprimée. 0 signifie aucune limite ; vide suit le réglage de Téléchargements.",
  "settings.categoriesCard.seedRatio.error":
    "Saisissez un ratio de 0 à 1000, ou laissez vide",
  "settings.categoriesCard.seedMinutes": "Limite de durée de partage (minutes)",
  "settings.categoriesCard.seedMinutes.hint":
    "Les torrents terminés de cette catégorie arrêtent le partage ce temps après leur publication. 0 signifie aucune limite ; vide suit le réglage de Téléchargements.",
  "settings.categoriesCard.seedMinutes.error":
    "Saisissez un nombre entier de minutes, ou laissez vide",
  "settings.categoriesCard.seedFollow": "Réglage de Téléchargements",
  "settings.downloadsPane.seeding.title": "Partage des torrents",
  "settings.downloadsPane.seeding.description":
    "Un torrent terminé est publié comme n'importe quel téléchargement et continue d'envoyer depuis ses propres fichiers jusqu'à une limite ; ces fichiers sont alors supprimés. La copie publiée n'est jamais touchée. Une catégorie peut définir ses propres limites.",
  "settings.downloadsPane.seeding.enabled":
    "Continuer à partager les torrents terminés",
  "settings.downloadsPane.seeding.enabled.hint":
    "Désactivé : un torrent terminé est publié puis arrêté.",
  "settings.downloadsPane.seeding.ratio": "Limite de ratio",
  "settings.downloadsPane.seeding.ratio.hint":
    "S'arrêter à ce ratio (envoyé / taille). 0 signifie aucune limite.",
  "settings.downloadsPane.seeding.minutes":
    "Limite de durée de partage (minutes)",
  "settings.downloadsPane.seeding.minutes.hint":
    "S'arrêter ce temps après la publication. 0 signifie aucune limite.",
  "settings.downloadsPane.seeding.save": "Enregistrer les réglages de partage",
  "settings.downloadsPane.seeding.saved": "Réglages de partage enregistrés",
  "settings.downloadsPane.seeding.ratioError": "Saisissez un ratio de 0 à 1000",
  "settings.downloadsPane.seeding.minutesError":
    "Saisissez un nombre entier de minutes",
  "settings.debrid.state.ok": "Fonctionne",
  "settings.debrid.state.unknown": "Pas encore vérifié",
  "settings.debrid.state.refused": "Jeton refusé",
  "settings.debrid.state.expired": "Pas de premium",
  "settings.debrid.state.down": "Service en échec",
  "settings.debrid.state.rateLimited": "Limite de débit atteinte",
  "settings.debrid.state.full": "Tous les emplacements utilisés",
  "settings.debrid.premiumUntil":
    "Premium jusqu'au {date} : {days, plural, one {# jour restant} other {# jours restants}}.",
  "settings.debrid.premiumEnded": "Premium terminé le {date}.",
  "settings.debrid.premiumNone": "Aucun premium actif.",
  "settings.debrid.premiumSoon": "Le premium se termine bientôt",
  "settings.debrid.slotsUsed": "{used} emplacements sur {slots} utilisés",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# tâche en cours} other {# tâches en cours}} sur ce compte",
  "settings.debrid.backoff": "Gonzo réessaiera ce compte à {time}.",
  "settings.debrid.errors": "Erreurs récentes",
  "settings.debrid.slots": "Emplacements",
  "settings.debrid.slots.hint":
    "Nombre de tâches pouvant s'exécuter en même temps sur ce compte ; 0 ne fixe aucune limite côté Gonzo. Un compte plein est ignoré quand une catégorie à plusieurs comptes en choisit un.",
  "settings.debrid.slotsAria": "Emplacements du compte debrid {name}",
  "settings.debrid.slotsError": "Saisissez un nombre entier de 0 à 1000.",
  "settings.categoriesCard.debrid.fallback": "Compte de secours {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Une tâche va au premier compte qui fonctionne et dispose d'un emplacement libre. Si un compte échoue avant le début du téléchargement, la tâche passe au suivant.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Retirer ce compte de secours",
  "settings.categoriesCard.debrid.fallback.add": "Ajouter un compte de secours",
  "settings.categoriesCard.debrid.fallback.pick": "Choisir un compte",
  "settings.debrid.premiumUnknown":
    "Le service n'indique pas la fin du premium.",
  "settings.panes.protocols": "Protocoles",
  "settings.panes.arr": "Sonarr et Radarr",
  "settings.panes.notify": "Notifications et webhooks",
} satisfies Record<keyof typeof settingsA, string>;
