import type { settingsC } from "../en/settingsC.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frSettingsC = {
  "settings.signInBox.idle.1d": "1 jour",
  "settings.signInBox.idle.7d": "7 jours",
  "settings.signInBox.idle.30d": "30 jours",
  "settings.signInBox.idle.never": "Jamais",
  "settings.signInBox.idleSaved": "Délai d'inactivité enregistré",
  "settings.signInBox.idleFailed":
    "Impossible d'enregistrer le délai d'inactivité",
  "settings.signInBox.signedOut": "{device} déconnecté",
  "settings.signInBox.signOutFailed": "Impossible de déconnecter cette session",
  "settings.signInBox.title": "Votre connexion",
  "settings.signInBox.description":
    "Les clés d'accès fonctionnent avec Touch ID, Windows Hello et les téléphones",
  "settings.signInBox.passkeys": "Clés d'accès",
  "settings.signInBox.noPasskeys": "Aucune clé d'accès pour l'instant",
  "settings.signInBox.needPublicUrl":
    "Définissez GONZO_PUBLIC_URL pour activer les clés d'accès",
  "settings.signInBox.removePasskey": "Supprimer la clé d'accès {name}",
  "settings.signInBox.addPasskey": "Ajouter une clé d'accès",
  "settings.signInBox.password": "Mot de passe",
  "settings.signInBox.passwordHint":
    "{changed} ; nécessaire seulement sans clé d'accès",
  "settings.signInBox.change": "Modifier",
  "settings.signInBox.twoFactor": "Code à deux facteurs",
  "settings.signInBox.twoFactorHint":
    "Demandé après un mot de passe, jamais après une clé d'accès",
  "settings.signInBox.twoFactor.aria": "Double authentification",
  "settings.signInBox.idleLabel": "Déconnecter les sessions inactives après",
  "settings.signInBox.idle.aria": "Délai d'inactivité",
  "settings.signInBox.activeSessions": "Sessions actives",
  "settings.signInBox.thisSession": "Cette session",
  "settings.signInBox.current": "Actuelle",
  "settings.signInBox.signOutAria": "Déconnecter {device}",
  "settings.signInBox.signOut": "Se déconnecter",
  "settings.signInBox.passkeyAdded": "La clé d'accès {name} a été ajoutée",
  "settings.signInBox.passkeyRemoved": "La clé d'accès {name} a été supprimée",
  "settings.signInBox.passwordChanged": "Votre mot de passe a été modifié",
  "settings.signInBox.twoFactorOff":
    "La double authentification est désactivée",
  "settings.users.scope.full.label": "Accès complet",
  "settings.users.scope.full.can":
    "Complet : ajout, file, historique, suppression",
  "settings.users.scope.addOnly.label": "Ajout seulement",
  "settings.users.scope.addOnly.can": "Ajout seulement",
  "settings.users.scope.readOnly.label": "Lecture seule",
  "settings.users.scope.readOnly.can": "Lecture seule",
  "settings.users.scope.ownJobs.label": "Ajouter et lire ses propres tâches",
  "settings.users.scope.ownJobs.can": "Ajout et lecture seulement",
  "settings.users.scope.metrics.label": "Métriques seulement (Prometheus)",
  "settings.users.scope.metrics.can": "Lit /metrics seulement",
  "settings.users.scope.mcp.label": "MCP (lecture seule)",
  "settings.users.scope.mcp.can": "Lit uniquement via le serveur MCP",
  "settings.users.scope.stream.label": "Lecture de médias seulement",
  "settings.users.scope.stream.can":
    "Lit les fichiers multimédias des tâches, rien d'autre",
  "settings.users.scope.widget.label": "Widget du tableau de bord",
  "settings.users.scope.widget.can":
    "Lit le résumé du widget et les listes de la file et de l'historique, rien d'autre",
  "settings.users.ago.never": "jamais",
  "settings.users.ago.now": "à l'instant",
  "settings.users.ago.minutes": "il y a {n} min",
  "settings.users.ago.yesterday": "hier",
  "settings.users.ago.days": "il y a {n} j",
  "settings.users.signIn.tokenOnly": "Jeton seulement",
  "settings.users.signIn.passkey":
    "Clé d'accès · {count, plural, one {# appareil} other {# appareils}}",
  "settings.users.signIn.passwordTotp": "Mot de passe + TOTP",
  "settings.users.signIn.password": "Mot de passe",
  "settings.users.changed.never": "Jamais modifié",
  "settings.users.changed.today": "Modifié aujourd'hui",
  "settings.users.changed.days":
    "Modifié il y a {count, plural, one {# jour} other {# jours}}",
  "settings.signInDialogs.currentPassword": "Mot de passe actuel",
  "settings.signInDialogs.twoFactorCode": "Code à deux facteurs",
  "settings.signInDialogs.addPasskey.title": "Ajouter une clé d'accès",
  "settings.signInDialogs.addPasskey.description":
    "Votre appareil demande Touch ID, Windows Hello, un code PIN ou une clé de sécurité.",
  "settings.signInDialogs.createPasskey": "Créer la clé d'accès",
  "settings.signInDialogs.name": "Nom",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Pour distinguer vos clés d'accès. Facultatif.",
  "settings.signInDialogs.removePasskey.title":
    "Supprimer la clé d'accès {name} ?",
  "settings.signInDialogs.removePasskey.description":
    "Saisissez votre mot de passe pour confirmer. Vous ne pourrez plus vous connecter avec elle.",
  "settings.signInDialogs.removePasskey": "Supprimer la clé d'accès",
  "settings.signInDialogs.password.tooShort":
    "Le nouveau mot de passe doit comporter au moins 8 caractères",
  "settings.signInDialogs.password.mismatch":
    "Les nouveaux mots de passe ne correspondent pas",
  "settings.signInDialogs.changePassword": "Modifier le mot de passe",
  "settings.signInDialogs.newPassword": "Nouveau mot de passe",
  "settings.signInDialogs.confirmPassword": "Confirmer le nouveau mot de passe",
  "settings.signInDialogs.codesCopied": "Codes de récupération copiés",
  "settings.signInDialogs.codesCopyFailed":
    "Impossible de copier les codes de récupération",
  "settings.signInDialogs.recovery.title":
    "Enregistrez vos codes de récupération",
  "settings.signInDialogs.recovery.description":
    "Chaque code vous connecte une seule fois si vous perdez votre application d'authentification. Ils ne sont affichés que maintenant.",
  "settings.signInDialogs.recovery.copy": "Copier les codes",
  "settings.signInDialogs.recovery.saved": "Je les ai enregistrés",
  "settings.signInDialogs.recovery.aria": "Codes de récupération",
  "settings.signInDialogs.enrol.title": "Activer la double authentification",
  "settings.signInDialogs.enrol.description":
    "Ajoutez ce compte à une application d'authentification, puis saisissez le code qu'elle affiche.",
  "settings.signInDialogs.enrol.confirm": "Confirmer le code",
  "settings.signInDialogs.enrol.start": "Démarrer",
  "settings.signInDialogs.enrol.secret": "Secret",
  "settings.signInDialogs.enrol.secret.hint":
    "Saisissez-le dans votre application d'authentification si vous ne pouvez pas ouvrir le lien ci-dessous.",
  "settings.signInDialogs.enrol.link": "Lien de configuration (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Code de l'application",
  "settings.signInDialogs.enrol.note":
    "Après un mot de passe, la connexion demande un code à 6 chiffres. Une clé d'accès n'en demande jamais.",
  "settings.signInDialogs.disable.title":
    "Désactiver la double authentification ?",
  "settings.signInDialogs.disable.description":
    "Saisissez votre mot de passe pour confirmer. Vos codes de récupération cessent de fonctionner.",
  "settings.signInDialogs.disable.button": "Désactiver",
  "settings.signInDialogs.password": "Mot de passe",
  "settings.usersBox.signIn.password": "Mot de passe",
  "settings.usersBox.signIn.token":
    "Jeton seulement : un lien pour un écran mural",
  "settings.usersBox.role.admin": "Administrateur : modifie tout",
  "settings.usersBox.role.viewer": "Lecteur : voit, ne modifie rien",
  "settings.usersBox.enterUsername": "Saisissez un nom d'utilisateur",
  "settings.usersBox.passwordTooShort":
    "Le mot de passe doit comporter au moins 8 caractères",
  "settings.usersBox.invite.title": "Inviter un utilisateur",
  "settings.usersBox.invite.descriptionToken":
    "Un lecteur qui se connecte avec un lien, sans mot de passe : pour un écran mural. Vous obtenez le lien une seule fois, après sa création.",
  "settings.usersBox.invite.descriptionPassword":
    "La personne se connecte avec ce mot de passe, puis peut ajouter sa propre clé d'accès.",
  "settings.usersBox.invite.createKiosk": "Créer le kiosque",
  "settings.usersBox.invite.createUser": "Créer l'utilisateur",
  "settings.usersBox.username": "Nom d'utilisateur",
  "settings.usersBox.email": "E-mail",
  "settings.usersBox.email.optional": "Facultatif",
  "settings.usersBox.signInField": "Connexion",
  "settings.usersBox.role": "Rôle",
  "settings.usersBox.role.tokenHint":
    "Un compte à jeton seulement est toujours un lecteur",
  "settings.usersBox.initialPassword": "Mot de passe initial",
  "settings.usersBox.updated": "{name} a été mis à jour",
  "settings.usersBox.edit.title": "Modifier {name}",
  "settings.usersBox.resetPassword": "Réinitialiser le mot de passe",
  "settings.usersBox.resetPassword.hint":
    "Laissez vide pour conserver le mot de passe actuel. Toutes ses sessions prennent fin.",
  "settings.usersBox.resetTotp": "Réinitialiser la double authentification",
  "settings.usersBox.resetTotp.hint":
    "Supprime l'application d'authentification et les codes de récupération ; la personne peut s'inscrire à nouveau.",
  "settings.usersBox.deleted": "{name} a été supprimé",
  "settings.usersBox.title": "Utilisateurs",
  "settings.usersBox.sub":
    "Les lecteurs voient tout et ne modifient rien : ni pause, ni ajout, ni suppression",
  "settings.usersBox.inviteButton": "Inviter un utilisateur",
  "settings.usersBox.what": "les utilisateurs",
  "settings.usersBox.col.user": "Utilisateur",
  "settings.usersBox.col.role": "Rôle",
  "settings.usersBox.col.signIn": "Connexion",
  "settings.usersBox.col.lastActive": "Dernière activité",
  "settings.usersBox.col.actions": "Actions",
  "settings.usersBox.badge.admin": "Administrateur",
  "settings.usersBox.badge.viewer": "Lecteur",
  "settings.usersBox.revoked": " · révoqué",
  "settings.usersBox.now": "à l'instant",
  "settings.usersBox.editAria": "Modifier {name}",
  "settings.usersBox.moreAria": "Plus pour {name}",
  "settings.usersBox.rotateToken": "Renouveler le jeton",
  "settings.usersBox.revokeToken": "Révoquer le jeton",
  "settings.usersBox.deleteUser": "Supprimer l'utilisateur",
  "settings.usersBox.invited": "{name} a été invité",
  "settings.usersBox.delete.title": "Supprimer {name} ?",
  "settings.usersBox.delete.body":
    "La personne ne peut plus se connecter et ses sessions et clés d'accès prennent fin immédiatement.",
  "settings.storageSection.check.checking": "Vérification",
  "settings.storageSection.check.missing": "Introuvable",
  "settings.storageSection.check.notFolder": "Pas un dossier",
  "settings.storageSection.check.notWritable": "Non inscriptible",
  "settings.storageSection.check.writable": "Inscriptible",
  "settings.storageSection.hint.free": "{size} libres",
  "settings.storageSection.hint.sameAsComplete":
    "même disque que celui des terminés",
  "settings.storageSection.hint.differentFromComplete":
    "disque différent de celui des terminés",
  "settings.storageSection.hint.sameAsIncomplete":
    "même disque que celui des en cours",
  "settings.storageSection.hint.differentFromIncomplete":
    "disque différent de celui des en cours",
  "settings.storageSection.thresholdRule":
    "Saisissez une part comme 8 % ou une taille comme 20 GB, ou Désactivé.",
  "settings.storageSection.factorRule":
    "Saisissez un facteur de 1 à 10, par exemple 1.1.",
  "settings.storageSection.saved": "Paramètres de stockage enregistrés",
  "settings.storageSection.savedWithNote": "Enregistré, avec une remarque",
  "settings.storageSection.what": "les paramètres de stockage",
  "settings.storageSection.sameDisk":
    "Même disque : les tâches terminées sont déplacées en place",
  "settings.storageSection.differentDisk":
    "Disque différent : les tâches terminées sont copiées, vérifiées, puis publiées",
  "settings.storageSection.runningKeep":
    "Les tâches en cours conservent {dirs} jusqu'à leur fin",
  "settings.storageSection.belowMinimum":
    "Sous le minimum : les téléchargements en cours attendent de l'espace.",
  "settings.storageSection.lastScanFound":
    " Le dernier balayage a trouvé {count, plural, one {# élément} other {# éléments}}, {size}.",
  "settings.storageSection.lastScanNothing":
    " Le dernier balayage n'a rien trouvé.",
  "settings.storageSection.title": "Stockage",
  "settings.storageSection.description":
    "Chaque dossier est vérifié (droits et espace libre) à l'enregistrement",
  "settings.storageSection.save.aria": "Enregistrer le stockage",
  "settings.storageSection.incomplete": "Dossier des téléchargements en cours",
  "settings.storageSection.incomplete.hint":
    "Téléchargements partiels et travail de réparation",
  "settings.storageSection.complete": "Dossier des téléchargements terminés",
  "settings.storageSection.complete.hint": "Téléchargements terminés",
  "settings.storageSection.pause": "Suspendre la prise en charge sous",
  "settings.storageSection.pause.hint":
    "Sur le dossier des téléchargements en cours ; les tâches attendent au lieu d'échouer",
  "settings.storageSection.pause.aria": "Seuil de pause",
  "settings.storageSection.reserve": "Réserve pour l'extraction",
  "settings.storageSection.reserve.hint":
    "Estimée d'après la taille des archives ; les tailles inconnues comptent pour {factor}×",
  "settings.storageSection.reserve.aria": "Réserve d'extraction",
  "settings.storageSection.orphans": "Nettoyer les fichiers orphelins",
  "settings.storageSection.orphans.hint":
    "Fichiers qu'aucune tâche ne possède, vérifiés chaque semaine ; affichés avant suppression",
  "settings.storageSection.orphans.auto":
    "Supprimer sans demander ce que le balayage trouve",
  "settings.storageSection.unimported": "Avertir en cas de sortie non importée",
  "settings.storageSection.unimported.hint":
    "Minutes pendant lesquelles un téléchargement terminé peut rester dans son dossier avant d'être marqué Non importée et de vous être signalé ; 0 désactive. Seuls les téléchargements ajoutés par une autre application comptent.",
  "settings.storageSection.unimported.aria":
    "Minutes avant qu'une sortie soit considérée comme non importée",
  "settings.storageSection.unimported.rule":
    "Utilisez un nombre entier de minutes de 0 à 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# téléchargement} other {# téléchargements}} ({size}) non importé(s).",
  "settings.storageSection.unimported.show": "Afficher dans l'historique",
  "settings.storageSection.owner": "Propriété des fichiers",
  "settings.storageSection.owner.hint":
    "Propriétaire et mode des fichiers publiés",
  "settings.storageSection.owner.cannotChange":
    "Ce processus ne peut pas changer le propriétaire ; seul le mode est appliqué.",
  "settings.storageSection.owner.aria": "Propriétaire des fichiers",
  "settings.storageSection.mode.aria": "Mode des fichiers",
  "settings.storageSettings.off": "Désactivé",
  "settings.storageSettings.offWord": "désactivé",
  "settings.watchSection.lastScan.never": "Pas encore balayé",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# fichier ajouté} other {# fichiers ajoutés}} à {time}",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# fichier ajouté} other {# fichiers ajoutés}} à {time}, {failed, plural, one {# fichier rejeté} other {# fichiers rejetés}}",
  "settings.watchSection.what": "le dossier surveillé",
  "settings.watchSection.intervalRule":
    "Saisissez un nombre entier de secondes de 1 à 3600.",
  "settings.watchSection.saved": "Dossier surveillé enregistré",
  "settings.watchSection.turnedOff": "Dossier surveillé désactivé",
  "settings.watchSection.scan.added":
    "{count, plural, one {# fichier ajouté} other {# fichiers ajoutés}}",
  "settings.watchSection.scan.failed":
    "{count, plural, one {# fichier n'a pas pu être ajouté} other {# fichiers n'ont pas pu être ajoutés}}.",
  "settings.watchSection.scan.error": "Le balayage a échoué",
  "settings.watchSection.title": "Dossier surveillé",
  "settings.watchSection.description":
    "Ce dossier prend les fichiers NZB (y compris compressés ou zippés), les fichiers torrent, les fichiers .magnet, les Metalinks et les fichiers de liens (.url ou .txt, une adresse par ligne) : ils sont ajoutés puis déplacés vers processed/. Un fichier qui ne peut pas être ajouté est déplacé vers failed/ avec le motif. Les autres fichiers sont laissés en place",
  "settings.watchSection.save.aria": "Enregistrer le dossier surveillé",
  "settings.watchSection.fromConfig":
    "Le dossier vient de la configuration du conteneur jusqu'à ce que vous en enregistriez un ici",
  "settings.watchSection.folder": "Dossier",
  "settings.watchSection.folder.hint":
    "Balayé toutes les {seconds} s. Laissez vide pour désactiver la surveillance",
  "settings.watchSection.folder.aria": "Dossier surveillé",
  "settings.watchSection.interval": "Intervalle de balayage",
  "settings.watchSection.interval.hint":
    "Secondes entre deux balayages, de 1 à 3600",
  "settings.watchSection.interval.aria": "Intervalle de balayage en secondes",
  "settings.watchSection.sub": "Catégorie d'après le sous-dossier",
  "settings.watchSection.sub.hint":
    "/watch/tv/x.torrent va dans la catégorie tv",
  "settings.watchSection.lastScan": "Dernier balayage",
  "settings.watchSection.scanNow": "Balayer maintenant",
  "settings.timeZoneField.currentTime": "Heure actuelle",
  "settings.timeZoneField.label": "Fuseau horaire",
  "settings.timeZoneField.choices": "Choix de {label}",
  "settings.timeZoneField.none": "Aucun fuseau ne correspond",
  "settings.tokens.scope.stream.label": "Lecture de médias",
  "settings.tokens.scope.stream.can":
    "Lit les fichiers multimédias des tâches, rien d'autre",
  "settings.tokens.scope.read.label": "Lecture",
  "settings.tokens.scope.read.can": "Lecture seule",
  "settings.tokens.scope.write.label": "Lecture et pilotage",
  "settings.tokens.scope.write.can": "Lit, ajoute et pilote les tâches",
  "settings.tokens.scope.admin.label": "Tout ce que je peux faire",
  "settings.tokens.scope.admin.can": "Tout ce que vous pouvez faire",
  "settings.tokens.expiry.never": "Jamais",
  "settings.tokens.expiry.30": "Dans 30 jours",
  "settings.tokens.expiry.90": "Dans 90 jours",
  "settings.tokens.expiry.365": "Dans un an",
  "settings.unpackingPolicy.enc.fail": "Faire échouer la tâche",
  "settings.unpackingPolicy.enc.pause": "Mettre en pause et me demander",
  "settings.unpackingPolicy.enc.continue":
    "Continuer, publier l'archive telle quelle",
  "settings.unpackingPolicy.dup.refuse":
    "Refuser une copie exacte, ajouter une publication similaire",
  "settings.unpackingPolicy.dup.allow": "L'ajouter avec une remarque",
  "settings.unpackingPolicy.dup.pause": "L'ajouter en pause et me demander",
  "settings.unpackingPolicy.dup.fail": "L'ajouter comme échouée",
  "settings.unpackingPolicy.dup.backup": "La garder en secours",
  "settings.unpackingPolicy.mode.off": "Désactivé",
  "settings.unpackingPolicy.mode.block": "Bloquer les extensions listées",
  "settings.unpackingPolicy.mode.allow":
    "Autoriser uniquement les extensions listées",
  "settings.unpackingPolicy.what": "les paramètres d'extraction",
  "settings.unpackingPolicy.revealFailed": "Impossible d'afficher la liste",
  "settings.unpackingPolicy.attemptsRule": "Saisissez un nombre de 1 à 100.",
  "settings.unpackingPolicy.saved.passwords":
    "Paramètres des mots de passe enregistrés",
  "settings.unpackingPolicy.saved.duplicates":
    "Gestion des doublons enregistrée",
  "settings.unpackingPolicy.saved.unwanted":
    "Paramètres des fichiers indésirables enregistrés",
  "settings.unpackingPolicy.save.aria": "Enregistrer {what}",
  "settings.unpackingPolicy.section.passwords":
    "les paramètres des archives chiffrées",
  "settings.unpackingPolicy.section.unwanted":
    "les paramètres des fichiers indésirables",
  "settings.unpackingPolicy.section.duplicates": "la gestion des doublons",
  "settings.unpackingPolicy.enc.title": "Archives chiffrées",
  "settings.unpackingPolicy.enc.description":
    "Les mots de passe de la tâche, puis ceux de votre liste, sont essayés dans l'ordre ; celui qui fonctionne est conservé sur la tâche",
  "settings.unpackingPolicy.list": "Liste de mots de passe",
  "settings.unpackingPolicy.list.none":
    "Aucun mot de passe enregistré. Un par ligne ; stockés comme un secret et scellés dans les sauvegardes",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# mot de passe enregistré} other {# mots de passe enregistrés}} comme un secret et scellés dans les sauvegardes ; l'affichage de la liste est consigné dans le journal d'audit",
  "settings.unpackingPolicy.list.show": "Afficher et modifier",
  "settings.unpackingPolicy.list.label": "Mots de passe, un par ligne",
  "settings.unpackingPolicy.list.aria": "Mots de passe",
  "settings.unpackingPolicy.tries": "Mots de passe essayés par archive",
  "settings.unpackingPolicy.tries.hint":
    "S'arrête après ce nombre pris dans votre liste et dans les listes abonnées réunies, qui y sont comptées ; le mot de passe propre à la tâche n'est pas compté",
  "settings.passwordSources.what": "les sources de listes de mots de passe",
  "settings.passwordSources.title": "Sources de listes de mots de passe",
  "settings.passwordSources.sub":
    "Listes de mots de passe d'archives que Gonzo récupère pour vous et essaie après votre propre liste. Texte brut, un mot de passe par ligne, # pour les commentaires, jusqu'à {entries} mots de passe. Elles comptent dans les mots de passe essayés par archive",
  "settings.passwordSources.viewer":
    "Seuls les administrateurs peuvent voir ou modifier les sources de listes de mots de passe.",
  "settings.passwordSources.empty":
    "Aucune source. Gonzo ne fournit aucune liste ; ajoutez une adresse https ou un fichier du dossier de configuration",
  "settings.passwordSources.add": "Ajouter une source",
  "settings.passwordSources.refreshAll": "Tout actualiser",
  "settings.passwordSources.refreshedAll":
    "Listes de mots de passe actualisées",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# source actualisée} other {# sources actualisées}}, {failed} en échec, {added, plural, one {# nouveau mot de passe} other {# nouveaux mots de passe}}",
  "settings.passwordSources.refreshAllFailed":
    "Impossible d'actualiser les listes de mots de passe",
  "settings.passwordSources.col.source": "Source",
  "settings.passwordSources.col.interval": "Actualisation",
  "settings.passwordSources.col.passwords": "Mots de passe",
  "settings.passwordSources.col.lastFetch": "Dernière récupération",
  "settings.passwordSources.col.on": "Actif",
  "settings.passwordSources.col.actions": "Actions",
  "settings.passwordSources.kind": "Type de source",
  "settings.passwordSources.kind.url": "Adresse web",
  "settings.passwordSources.kind.file": "Fichier du dossier de configuration",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "fichier",
  "settings.passwordSources.interval": "Actualisation",
  "settings.passwordSources.interval.hourly": "Toutes les heures",
  "settings.passwordSources.interval.6h": "Toutes les 6 heures",
  "settings.passwordSources.interval.daily": "Tous les jours",
  "settings.passwordSources.interval.weekly": "Toutes les semaines",
  "settings.passwordSources.entries":
    "{count, plural, one {# mot de passe} other {# mots de passe}}",
  "settings.passwordSources.never": "Pas encore récupérée",
  "settings.passwordSources.failed": "Échec",
  "settings.passwordSources.enable.aria": "Utiliser {name}",
  "settings.passwordSources.refreshNow.aria": "Actualiser {name} maintenant",
  "settings.passwordSources.edit.aria": "Modifier {name}",
  "settings.passwordSources.refreshed": "{name} actualisée",
  "settings.passwordSources.refreshFailed": "{name} n'a pas été actualisée",
  "settings.passwordSources.changeFailed": "Impossible de modifier {name}",
  "settings.passwordSources.retry":
    "Réessayer les tâches échouées quand une actualisation ajoute des mots de passe",
  "settings.passwordSources.retry.hint":
    "Désactivé par défaut. Après une actualisation qui a ajouté des mots de passe, les tâches échouées au cours des 7 derniers jours parce qu'une archive demandait un mot de passe, et qui ont encore leurs fichiers, sont réessayées une fois",
  "settings.passwordSources.addTitle":
    "Ajouter une source de liste de mots de passe",
  "settings.passwordSources.editTitle": "Modifier {name}",
  "settings.passwordSources.name.placeholder": "Ma liste de mots de passe",
  "settings.passwordSources.address": "Adresse",
  "settings.passwordSources.address.hint":
    "https uniquement. La chaîne de requête est conservée comme un secret et jamais journalisée",
  "settings.passwordSources.address.hintStored":
    "L'adresse enregistrée est masquée. Saisissez l'adresse complète, avec sa chaîne de requête, pour la modifier",
  "settings.passwordSources.headerName": "Nom de l'en-tête",
  "settings.passwordSources.headerName.hint":
    "Facultatif, par exemple Authorization ou X-Token",
  "settings.passwordSources.headerValue": "Valeur de l'en-tête",
  "settings.passwordSources.headerValue.hint":
    "Stockée comme un secret et scellée dans les sauvegardes. Le masquage ici n'est pas du chiffrement",
  "settings.passwordSources.headerValue.hintStored":
    "Une valeur est enregistrée. Saisissez-en une nouvelle pour la remplacer",
  "settings.passwordSources.file": "Fichier",
  "settings.passwordSources.file.hint":
    "Relatif au dossier de configuration ({dir}), ou chemin absolu à l'intérieur. Parcourir choisit un dossier ; ajoutez le nom du fichier",
  "settings.passwordSources.added": "Source ajoutée",
  "settings.passwordSources.saved": "Source enregistrée",
  "settings.passwordSources.deleted": "{name} retirée",
  "settings.passwordSources.deleteConfirm":
    "Retirer et oublier ses mots de passe",
  "settings.passwordSources.saveFailed": "Impossible d'enregistrer la source",
  "settings.unpackingPolicy.enc.when":
    "Quand aucun mot de passe n'ouvre une archive",
  "settings.unpackingPolicy.enc.when.hint":
    "Les catégories peuvent choisir leur propre réglage dans le volet Stockage et catégories. Les tâches échouées reçoivent la raison encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Action pour les archives chiffrées",
  "settings.unpackingPolicy.unw.title": "Fichiers indésirables",
  "settings.unpackingPolicy.unw.description":
    "Vérifiés d'après les noms de fichiers d'un NZB à l'ajout de la tâche, puis à nouveau d'après tout ce qui est extrait de ses archives",
  "settings.unpackingPolicy.unw.list": "Liste d'extensions",
  "settings.unpackingPolicy.unw.list.hint":
    "Bloquer refuse les fichiers dont l'extension figure dans la liste ; autoriser refuse tout fichier qui n'en a pas",
  "settings.unpackingPolicy.unw.mode.aria": "Mode des extensions indésirables",
  "settings.unpackingPolicy.unw.extensions": "Extensions",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Sans le point, sans distinction de casse ; * et ? sont des jokers, comme exe, scr ou r??. Les fichiers de récupération ne sont jamais vérifiés",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Quand un fichier est indésirable",
  "settings.unpackingPolicy.unw.when.off":
    "Sans effet tant que la liste est désactivée",
  "settings.unpackingPolicy.unw.when.on":
    "La raison s'affiche sur la tâche. Reprendre une tâche en pause accepte le fichier",
  "settings.unpackingPolicy.unw.action.aria":
    "Action pour les fichiers indésirables",
  "settings.unpackingPolicy.dup.title": "Doublons",
  "settings.unpackingPolicy.dup.description":
    "Une tâche est un doublon d’une tâche non échouée ni annulée quand il s’agit du même téléchargement (le même NZB, le même torrent d’après son hash d’info, ou la même adresse web ou distante) ou du même nom et de la même taille et, sauf refus, du même film (titre et année) ou du même épisode (série, saison et épisode, ou date de diffusion). Un PROPER ou REPACK passe une fois",
  "settings.unpackingPolicy.dup.when": "Quand une tâche est un doublon",
  "settings.unpackingPolicy.dup.when.hint":
    "Les catégories peuvent choisir leur propre réglage dans le volet Stockage et catégories. La raison et l'original s'affichent sur la tâche. Une copie de secours démarre quand l'original échoue. Les applications qui ajoutent des tâches via l'API SABnzbd reçoivent le même traitement",
  "settings.unpackingPolicy.dup.aria": "Action pour les doublons",
  "settings.qr.tooLong":
    "Le texte est trop long pour un code QR ({max} octets).",
  "settings.webhooks.event.jobAdded": "Tâche ajoutée",
  "settings.webhooks.event.jobCompleted": "Tâche terminée",
  "settings.webhooks.event.jobFailed": "Tâche échouée",
  "settings.webhooks.event.jobNotImported": "Sortie non importée",
  "settings.webhooks.event.jobHeld": "Tâche retenue",
  "settings.webhooks.event.diskLow": "Disque presque plein",
  "settings.webhooks.event.serverDown": "Serveur hors service",
  "settings.webhooks.event.quotaLow": "Quota du serveur",
  "settings.webhooks.event.queueFinished": "File d'attente terminée",
  "settings.webhooks.event.queuePaused": "File d'attente en pause",
  "settings.webhooks.event.queueResumed": "File d'attente reprise",
  "settings.webhooks.event.updateAvailable": "Mise à jour disponible",
  "settings.webhooks.event.backupUploadFailed":
    "Échec de l'envoi de la sauvegarde",
  "settings.webhooks.noEvents": "Aucun événement",
  "settings.webhooks.notAHeader":
    "« {line} » n'est pas un en-tête ; écrivez-le sous la forme Nom: valeur.",
  "settings.webhooks.quietRule":
    "Utilisez des heures au format 24 h, comme 23:00–07:00.",
  "settings.webhooks.device.browser": "Navigateur",
  "settings.webhooks.device.on": "{browser} sur {os}",
  "settings.thirdParty.group.mediaServers": "Serveurs multimédias",
  "settings.thirdParty.group.arr": "Applications *arr",
  "settings.thirdParty.group.homeAutomation": "Domotique",
  "settings.thirdParty.group.custom": "Personnalisé",
  "settings.thirdParty.trigger.test": "Test",
  "settings.thirdParty.noTriggers": "Aucun déclencheur",
  "settings.mqtt.summary":
    "Publie l'état sur un broker MQTT, avec la découverte Home Assistant, et accepte les commandes pause, reprise et limite de vitesse",
  "settings.mqtt.does": "Publie l'état, accepte des commandes",
  "settings.mqtt.connectedAt": "Connecté {at}",
  "settings.mqtt.lostAt": "Non connecté {at}",
  "settings.mqtt.editor.hint":
    "Gonzo garde une connexion au broker et publie l'état à l'intervalle choisi, et aussitôt qu'il passe entre téléchargement, pause et inactivité. Les commandes arrivent sur les sujets de commande du sujet de base ; l'historique les liste une à une.",
  "settings.mqtt.test.hint":
    "Se connecte au broker avec un ID client propre et ne publie rien.",
  "settings.mqtt.trigger.connection": "Connexion",
  "settings.mqtt.trigger.command": "Commande",
  "settings.mqtt.action.connected": "Connecté",
  "settings.mqtt.action.disconnected": "Non connecté",
  "settings.mqtt.action.pause": "Pause (bouton)",
  "settings.mqtt.action.resume": "Reprise (bouton)",
  "settings.mqtt.action.downloads": "Interrupteur des téléchargements",
  "settings.mqtt.action.limit": "Limite de vitesse (KiB/s)",
  "settings.mqtt.action.limitPercent": "Limite de vitesse (part de la ligne)",
  "settings.mqtt.field.url.label": "Adresse du broker",
  "settings.mqtt.field.url.help":
    "Le schéma est mqtt, mqtts (TLS), ws ou wss. Le port par défaut est 1883 pour mqtt, 8883 pour mqtts, 80 pour ws et 443 pour wss.",
  "settings.mqtt.field.username.label": "Nom d'utilisateur",
  "settings.mqtt.field.password.label": "Mot de passe",
  "settings.mqtt.field.password.help":
    "Stocké scellé ; il n'est plus jamais affiché.",
  "settings.mqtt.field.clientId.label": "ID client",
  "settings.mqtt.field.clientId.help": "Doit être unique sur le broker.",
  "settings.mqtt.field.baseTopic.label": "Sujet de base",
  "settings.mqtt.field.baseTopic.help":
    "L'état va vers <base>/state, les commandes vers <base>/command/..., la disponibilité vers <base>/availability.",
  "settings.mqtt.field.discovery.label": "Messages de découverte",
  "settings.mqtt.field.discovery.help":
    "Publie des configurations d'entités retenues au format de découverte MQTT, pour qu'un système domotique trouve seul les capteurs, l'interrupteur et la limite de vitesse.",
  "settings.mqtt.field.discoveryPrefix.label": "Préfixe de découverte",
  "settings.mqtt.field.discoveryPrefix.help":
    "Le préfixe de découverte de votre système domotique.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Conserver les messages d'état",
  "settings.mqtt.field.retain.help":
    "Garde le dernier état sur le broker pour qu'un nouvel abonné le voie aussitôt.",
  "settings.mqtt.field.interval.label": "Publier toutes les",
  "settings.mqtt.field.interval.help":
    "L'état est aussi publié aussitôt qu'il passe entre téléchargement, pause et inactivité.",
  "settings.mqtt.field.tlsVerify.label": "Vérification du certificat TLS",
  "settings.mqtt.field.tlsVerify.help": "S'applique à mqtts:// et wss://.",
  "settings.mqtt.field.tlsCaFile.label": "Fichier du certificat de l'AC",
  "settings.mqtt.field.tlsCaFile.help":
    "Uniquement pour un broker dont le certificat est signé par une autorité privée : un fichier PEM avec le certificat de cette autorité.",
  "settings.mqtt.option.yes": "Oui",
  "settings.mqtt.option.no": "Non",
  "settings.mqtt.option.qos0": "0, au plus une fois",
  "settings.mqtt.option.qos1": "1, au moins une fois",
  "settings.mqtt.option.qos2": "2, exactement une fois",
  "settings.mqtt.option.interval5": "5 secondes",
  "settings.mqtt.option.interval10": "10 secondes",
  "settings.mqtt.option.interval30": "30 secondes",
  "settings.mqtt.option.interval60": "60 secondes",
  "settings.mqtt.option.verify": "Vérifier le certificat et le nom d'hôte",
  "settings.mqtt.option.insecure": "Ne pas vérifier (déconseillé)",
  "settings.thirdParty.rule": "{action} quand {trigger}",
  "settings.thirdPartyCard.never": "Jamais",
  "settings.thirdPartyCard.error": "erreur",
  "settings.thirdPartyCard.retrying": "{code} · nouvel essai {at}",
  "settings.thirdPartyCard.failed": "{code} · échec {at}",
  "settings.thirdPartyCard.add.title": "Ajouter une intégration",
  "settings.thirdPartyCard.add.description":
    "Choisissez l'application avec laquelle Gonzo doit communiquer.",
  "settings.thirdPartyCard.toggleFailed": "Impossible de modifier {name}",
  "settings.thirdPartyCard.test.reachable": "{name} est joignable",
  "settings.thirdPartyCard.test.reachableInfo": "{name} est joignable : {info}",
  "settings.thirdPartyCard.test.sent": "Événement de test envoyé à {name}",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. Il figure dans l'historique des exécutions.",
  "settings.thirdPartyCard.test.failed": "Le test de {name} a échoué",
  "settings.thirdPartyCard.test.noAnswer": "Pas de réponse.",
  "settings.thirdPartyCard.test.error": "Impossible de tester {name}",
  "settings.thirdPartyCard.what": "les intégrations",
  "settings.thirdPartyCard.title": "Intégrations tierces",
  "settings.thirdPartyCard.sub":
    "Connectez les applications autour de Gonzo : il les prévient quand un téléchargement est prêt, ou appelle n'importe quelle URL. Gonzo appelle leur API ; il n'exécute jamais de code.",
  "settings.thirdPartyCard.add": "Ajouter une intégration",
  "settings.thirdPartyCard.empty":
    "Aucune intégration pour l'instant. Ajoutez Sonarr, Plex, Jellyfin, Home Assistant ou un webhook personnalisé pour qu'une application agisse à la fin d'une tâche.",
  "settings.thirdPartyCard.caption": "Intégrations",
  "settings.thirdPartyCard.col.name": "Nom",
  "settings.thirdPartyCard.col.does": "Ce qu'elle fait",
  "settings.thirdPartyCard.col.last": "Dernière exécution",
  "settings.thirdPartyCard.col.on": "Actif",
  "settings.thirdPartyCard.col.actions": "Actions",
  "settings.thirdPartyCard.enableAria": "Activer {name}",
  "settings.thirdPartyCard.testAria": "Tester {name}",
  "settings.thirdPartyCard.editAria": "Modifier {name}",
  "settings.thirdPartyRuns.queued": "Mise en file pour une nouvelle exécution.",
  "settings.thirdPartyRuns.connectionTest": "Test de connexion",
  "settings.thirdPartyRuns.title": "Historique des envois",
  "settings.thirdPartyRuns.description":
    "Chaque exécution d'une action, une ligne par tentative, la plus récente d'abord",
  "settings.thirdPartyRuns.footerNote":
    "Les adresses n'affichent que l'hôte et le chemin ; les jetons, paramètres de requête et secrets ne sont jamais conservés.",
  "settings.thirdPartyRuns.filter.integration": "Intégration",
  "settings.thirdPartyRuns.filter.allIntegrations": "Toutes les intégrations",
  "settings.thirdPartyRuns.filter.trigger": "Déclencheur",
  "settings.thirdPartyRuns.filter.allTriggers": "Tous les déclencheurs",
  "settings.thirdPartyRuns.filter.result": "Résultat",
  "settings.thirdPartyRuns.filter.allResults": "Tous les résultats",
  "settings.thirdPartyRuns.empty.filtered":
    "Aucune exécution ne correspond à ces filtres.",
  "settings.thirdPartyRuns.empty.none":
    "Aucune intégration ne s'est encore exécutée.",
  "settings.thirdPartyRuns.caption": "Exécutions des intégrations",
  "settings.thirdPartyRuns.col.when": "Quand",
  "settings.thirdPartyRuns.col.app": "Application",
  "settings.thirdPartyRuns.col.trigger": "Déclencheur",
  "settings.thirdPartyRuns.col.action": "Action",
  "settings.thirdPartyRuns.col.request": "Requête",
  "settings.thirdPartyRuns.col.result": "Résultat",
  "settings.thirdPartyRuns.col.took": "Durée",
  "settings.thirdPartyRuns.col.attempt": "Tentative",
  "settings.thirdPartyRuns.col.actions": "Actions",
  "settings.thirdPartyRuns.signed": "signée",
  "settings.thirdPartyRuns.detailsAria": "Détails de l'exécution de {time}",
  "settings.thirdPartyRuns.details": "Détails",
  "settings.thirdPartyRuns.rerunAria": "Relancer pour {name}",
  "settings.thirdPartyRuns.rerun": "Relancer",
  "settings.thirdPartyRuns.requestBody": "Corps de la requête",
  "settings.thirdPartyRuns.response": "Réponse",
  "settings.thirdPartyRuns.none": "(aucun)",
  "settings.thirdPartyRuns.loadMore": "Charger plus",
  "settings.keys.main.label": "Clé d'API complète",
  "settings.keys.main.what":
    "Accès complet : file, historique, ajout, suppression",
  "settings.keys.main.aria": "Clé d'API",
  "settings.keys.nzb.label": "Clé NZB",
  "settings.keys.nzb.what":
    "Ajout seulement ; sûre pour les indexeurs et les extensions de navigateur",
  "settings.keys.nzb.aria": "Clé NZB",
  "settings.keys.showFailed": "Impossible d'afficher la clé {scope}",
  "settings.keys.copied": "Clé copiée",
  "settings.keys.copyFailed": "Impossible de copier",
  "settings.keys.copyFailed.body": "Affichez la clé et copiez-la à la main.",
  "settings.keys.regenerated": "{label} régénérée",
  "settings.keys.regenerated.body":
    "Mettez à jour chaque outil qui utilisait l'ancienne.",
  "settings.keys.regenerateFailed": "Impossible de régénérer la clé",
  "settings.keys.regenerate.title": "Régénérer {label} ?",
  "settings.keys.regenerate.button": "Régénérer la clé",
  "settings.keys.regenerate.body":
    "La clé actuelle cesse de fonctionner immédiatement. Chaque outil qui l'utilise doit recevoir la nouvelle clé.",
  "settings.keys.unknownLabel": "Clé {scope}",
  "settings.keys.reveal": "Afficher {name}",
  "settings.keys.hide": "Masquer {name}",
  "settings.keys.copy": "Copier {name}",
  "settings.keys.regenerate": "Régénérer {name}",
  "settings.thirdPartyEditor.secret.stored": "Secret {name} enregistré",
  "settings.thirdPartyEditor.secret.stored.body":
    "Référencez-le dans un en-tête avec {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "Impossible de supprimer {name}",
  "settings.thirdPartyEditor.secret.legend": "Secrets pour les en-têtes",
  "settings.thirdPartyEditor.secret.hint":
    "Référencez-en un dans un en-tête avec {ref}. Les valeurs sont stockées et plus jamais affichées.",
  "settings.thirdPartyEditor.secret.usedHere": "utilisé par ce webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "utilisé par {count, plural, one {# webhook} other {# webhooks}}",
  "settings.thirdPartyEditor.secret.unused": "inutilisé",
  "settings.thirdPartyEditor.secret.deleteAria": "Supprimer le secret {name}",
  "settings.thirdPartyEditor.secret.name": "Nom du secret",
  "settings.thirdPartyEditor.secret.value": "Valeur du secret",
  "settings.thirdPartyEditor.secret.store": "Enregistrer le secret",
  "settings.thirdPartyEditor.field.stored":
    "Enregistré. Saisissez une nouvelle valeur pour le remplacer.",
  "settings.thirdPartyEditor.field.optional": "Facultatif.",
  "settings.thirdPartyEditor.title.add": "Ajouter {app}",
  "settings.thirdPartyEditor.title.edit": "Modifier {app} · {name}",
  "settings.thirdPartyEditor.added": "Intégration ajoutée",
  "settings.thirdPartyEditor.saved": "Intégration enregistrée",
  "settings.thirdPartyEditor.deleted": "{name} supprimée",
  "settings.thirdPartyEditor.saveFailed":
    "Impossible d'enregistrer l'intégration",
  "settings.thirdPartyEditor.name": "Nom",
  "settings.thirdPartyEditor.method": "Méthode",
  "settings.thirdPartyEditor.method.get":
    "Envoie les champs de la charge utile comme paramètres de requête",
  "settings.thirdPartyEditor.signing": "Secret de signature (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Envoyé sous la forme X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Uniquement ces catégories",
  "settings.thirdPartyEditor.categories.hint":
    "Laissez vide pour toutes les catégories.",
  "settings.thirdPartyEditor.triggers": "Déclencheurs",
  "settings.thirdPartyEditor.rules.legend": "Quand ceci se produit, faire cela",
  "settings.thirdPartyEditor.rules.none":
    "Aucun déclencheur. Ajoutez-en un pour que {app} fasse quelque chose.",
  "settings.thirdPartyEditor.rules.action": "Action {n}",
  "settings.thirdPartyEditor.rules.trigger": "Déclencheur {n}",
  "settings.thirdPartyEditor.rules.remove": "Retirer la règle {n}",
  "settings.thirdPartyEditor.rules.calls": "Appelle",
  "settings.thirdPartyEditor.rules.add": "Ajouter un déclencheur",
  "settings.thirdPartyEditor.headers": "En-têtes",
  "settings.thirdPartyEditor.headers.hint":
    "Un par ligne, Nom: valeur. Une valeur peut être {ref}.",
  "settings.thirdPartyEditor.payload": "Modèle de charge utile (facultatif)",
  "settings.thirdPartyEditor.payload.hint":
    "Laissez vide pour envoyer le JSON par défaut affiché ci-dessous.",
  "settings.thirdPartyEditor.payload.title": "charge utile · {event}",
  "settings.thirdPartyEditor.testConnection": "Tester la connexion",
  "settings.thirdPartyEditor.test.custom": "Envoie un événement d'exemple.",
  "settings.thirdPartyEditor.test.reads": "Lit {call} ; ne change rien.",
  "settings.thirdPartyEditor.docs": "Documentation de l'API de {app}",
  "settings.thirdPartyEditor.result.connected": "Connecté",
  "settings.thirdPartyEditor.result.connectedInfo": "Connecté · {info}",
  "settings.thirdPartyEditor.result.sent": "Envoyé",
  "settings.thirdPartyEditor.result.failed": "Le test a échoué",
  "settings.thirdPartyEditor.result.works":
    "L'adresse et les identifiants fonctionnent.",
  "settings.thirdPartyEditor.result.eventSent":
    "Un événement de test a été envoyé.",
  "settings.usersBox.role.user":
    "Utilisateur : ajoute et gère ses propres téléchargements",
  "settings.usersBox.badge.user": "Utilisateur",
  "settings.usersBox.categories": "Catégories qu'il peut utiliser",
  "settings.usersBox.categories.hint":
    "Les téléchargements vont dans le dossier de leur catégorie : vous décidez donc où atterrissent les fichiers d'un utilisateur.",
  "settings.usersBox.categories.default": "Aucune catégorie (par défaut)",
  "settings.usersBox.categories.none":
    "Si rien n'est coché, cet utilisateur ne peut pas ajouter de téléchargement.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Aucune catégorie} one {# catégorie} other {# catégories}}",
  "settings.quota.title": "Quota de téléchargement",
  "settings.quota.sub":
    "Octets qu'un utilisateur peut télécharger par jour, semaine ou mois, comptés dans {zone}. Une tâche qui ne tiendrait pas reste en file et est retenue avec la raison ; elle démarre au renouvellement du quota ou quand vous levez la retenue. Le poids fixe la part de tours d'un utilisateur quand l'ordre de la file se fait par utilisateur.",
  "settings.quota.what": "les quotas de téléchargement",
  "settings.quota.mine": "Votre quota de téléchargement",
  "settings.quota.mineSub":
    "Ce que vous avez téléchargé sur cette période. Vos tâches sont retenues une fois le quota épuisé.",
  "settings.quota.mineFigures":
    "Poids de priorité {weight}, tâches simultanées : {jobs}.",
  "settings.quota.daysAria": "Octets téléchargés chacun des 30 derniers jours",
  "settings.quota.period": "Se renouvelle chaque",
  "settings.quota.period.day": "Jour",
  "settings.quota.period.week": "Semaine",
  "settings.quota.period.month": "Mois",
  "settings.quota.per.day": "par jour",
  "settings.quota.per.week": "par semaine",
  "settings.quota.per.month": "par mois",
  "settings.quota.allowanceGb": "Quota (GB)",
  "settings.quota.jobsAtOnce": "Tâches simultanées",
  "settings.quota.weight": "Poids de priorité (1 à 100)",
  "settings.quota.none": "Aucun",
  "settings.quota.noLimit": "Sans limite",
  "settings.quota.noAllowance":
    "Aucun quota : les téléchargements ne sont pas limités.",
  "settings.quota.usedOf": "{used} sur {total} {per}",
  "settings.quota.renews": "Se renouvelle {when}.",
  "settings.quota.held": "Retenue",
  "settings.quota.lifted": "Retenue levée",
  "settings.quota.badAllowance":
    "Saisissez le quota en nombre de gigaoctets, ou laissez vide pour aucun.",
  "settings.quota.badJobs": "Saisissez un nombre de tâches de 0 à 1000.",
  "settings.quota.badWeight": "Saisissez un poids de 1 à 100.",
  "settings.quota.saved": "Quota de {name} enregistré",
  "settings.quota.liftedToast": "Retenue de {name} levée pour cette période",
  "settings.quota.restoredToast": "Retenue de {name} rétablie",
  "settings.quota.groupFor": "Quota de téléchargement de {name}",
  "settings.quota.save": "Enregistrer {name}",
  "settings.quota.lift": "Lever la retenue de {name}",
  "settings.quota.restore": "Rétablir la retenue de {name}",
  "settings.quota.remove": "Retirer les limites de {name}",
  "settings.webhooks.event.debridPremium": "Fin prochaine du premium debrid",
  "settings.webhooks.event.seedingGoal": "Objectif de partage atteint",
  "settings.webhooks.event.killSwitch": "Coupe-circuit torrent",
  "settings.webhooks.event.sourceDown": "Source hors service ou rétablie",
} satisfies Record<keyof typeof settingsC, string>;
