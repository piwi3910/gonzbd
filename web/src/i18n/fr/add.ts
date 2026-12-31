import type { add } from "../en/add.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frAdd = {
  "add.toast.added":
    "{count, plural, one {# téléchargement ajouté} other {# téléchargements ajoutés}} à la file d’attente{paused, select, yes {, en pause} other {}}{refused, plural, =0 {} one {; # NZB contenu dans des archives refusé comme doublon} other {; # NZB contenus dans des archives refusés comme doublons}}.",
  "add.priority.force": "Forcée",
  "add.priority.high": "Haute",
  "add.priority.normal": "Normale",
  "add.priority.low": "Basse",
  "add.pp.downloadOnly": "Télécharger seulement",
  "add.pp.repairOnly": "Réparer seulement",
  "add.pp.repairExtract": "Réparer et extraire",
  "add.pp.repairExtractDelete": "Réparer, extraire et supprimer les archives",
  "add.ppWords.downloadOnly": "téléchargement seul",
  "add.ppWords.repair": "réparation",
  "add.ppWords.repairExtract": "réparation, extraction",
  "add.ppWords.repairExtractDelete": "réparation, extraction, suppression",
  "add.dup.alreadyDownloaded": "Déjà téléchargé {when}",
  "add.dup.alreadyQueued": "Déjà dans la file d’attente",
  "add.dup.byHash": "d’après le hash du NZB",
  "add.dup.byName": "d’après le nom",
  "add.dup.whenToday": "aujourd’hui à {time}",
  "add.dup.whenOn": "le {date}",
  "add.dup.matchesHistory":
    "{name} correspond à une tâche terminée {when} {how}.",
  "add.dup.matchesQueue":
    "{name} correspond à {job}, qui est dans la file d’attente ({how}).",
  "add.smart.action.refuse":
    "ajouté normalement, car seules les copies exactes sont refusées",
  "add.smart.action.allow": "ajouté, avec une note citant l’original",
  "add.smart.action.pause": "ajouté en pause jusqu’à votre décision",
  "add.smart.action.fail": "non téléchargé : ajouté comme échoué",
  "add.smart.action.backup":
    "ajouté en pause ; il démarre si l’original échoue",
  "add.smart.inHistory": "dans l’historique",
  "add.smart.inQueue": "dans la file d’attente",
  "add.smart.note":
    "Même version ({detail}) que {job} ({where}). Il sera {action}.",
  "add.dialog.tooMany":
    "Une requête accepte au plus {max} fichiers et URL ; il reste de la place pour {room} de plus.",
  "add.dialog.urlEmpty":
    "Saisissez un lien par ligne : une URL http ou https ou un lien magnet",
  "add.dialog.urlBad": "Ni une URL ni un lien magnet : {url}",
  "add.dialog.descriptionEmpty":
    "Ajoutez des fichiers et des liens de tout protocole : Usenet, BitTorrent, web, fichiers distants ou debrid",
  "add.dialog.checking": "Recherche de doublons…",
  "add.dialog.ready":
    "{count, plural, one {# fichier prêt} other {# fichiers prêts}} · {size}",
  "add.dialog.categoryDefaultWith": "Catégorie par défaut : {level}",
  "add.dialog.categoryDefault": "Catégorie par défaut",
  "add.dialog.title": "Ajouter un téléchargement",
  "add.kind.unsupportedNote":
    "Les téléchargements {kinds} ne sont pas encore pris en charge. Retirez-les pour ajouter le reste.",
  "add.kind.notSupported": "Pas encore pris en charge",
  "add.kind.remote": "Fichier distant",
  "add.kind.viaDebrid": "{kind} via debrid",
  "add.row.debrid": "Envoyer à un service debrid",
  "add.row.debrid.hint":
    "Un service debrid récupère le lien, le torrent ou le lien magnet de son côté, et Gonzo télécharge le résultat depuis ce service.",
  "add.row.sequential": "Télécharger dans l'ordre",
  "add.row.sequential.hint":
    "Récupère les morceaux dans l'ordre, pour pouvoir lire une vidéo pendant le téléchargement. Cela peut être plus lent.",
  "add.form.debrid": "Compte debrid",
  "add.form.debrid.byCategory": "Selon la catégorie",
  "add.form.debrid.hint":
    "Le compte qui récupère ce qui est envoyé à debrid. Les torrents d'une catégorie qui les envoie à un compte y vont sans demander.",
  "add.kind.http": "Fichier web",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Un lien vers un fichier qui n’est pas un NZB, comme une archive, une image disque ou une vidéo, démarre comme fichier web. Changez-le dans sa ligne si ce n’est pas le cas.",
  "add.row.webFile": "Télécharger comme fichier web",
  "add.row.webFile.hint":
    "Télécharge le lien tel quel, sans le lire comme un NZB.",
  "add.row.checksumFor.aria": "Somme de contrôle de {name}",
  "add.row.checksum.placeholder": "Somme de contrôle, facultative (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB depuis une URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Ajouter en pause",
  "add.dialog.addCount":
    "{count, plural, one {Ajouter # téléchargement} other {Ajouter # téléchargements}}",
  "add.dialog.couldNotAdd": "Impossible d’ajouter les téléchargements",
  "add.dropzone.browse": "parcourir",
  "add.dropzone.files.aria": "Fichiers à télécharger",
  "add.url.label": "URL et liens magnet",
  "add.url.hint":
    "Un lien par ligne : un lien web, un lien magnet, l’adresse d’un fichier .torrent ou un chemin distant. Un torrent est comparé à vos tâches d’après son hash d’info, un lien web ou distant d’après son adresse ; un lien NZB seulement d’après le nom, car il n’est récupéré qu’à l’ajout de la tâche.",
  "add.url.add": "Ajouter les URL",
  "add.paste.name.placeholder": "collé",
  "add.list.aria": "Fichiers à ajouter",
  "add.row.couldNotCheck": "Vérification impossible : {error}",
  "add.row.healthErrorAdd": "{error}. Vous pouvez quand même l’ajouter.",
  "add.row.fetchedWhenAdded": "récupéré à l’ajout",
  "add.row.entries":
    "{count, plural, one {# NZB, une tâche chacun} other {# NZB, une tâche chacun}}",
  "add.row.checking": "vérification…",
  "add.row.categoryGuess": "catégorie supposée : {category}",
  "add.row.noGuess": "aucune catégorie supposée",
  "add.row.categoryFor.aria": "Catégorie de {name}",
  "add.row.categorySame": "Identique ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Priorité de {name}",
  "add.row.priorityDefault": "Par défaut",
  "add.row.entriesIn.aria": "NZB dans {name}",
  "add.row.entryDuplicate":
    "doublon d’une tâche de la file d’attente ou de l’historique",
  "add.row.remove.aria": "Retirer le fichier {name}",
  "add.badge.checking": "Vérification",
  "add.badge.notNzb": "Pas un NZB",
  "add.badge.addingAgain": "Nouvel ajout",
  "add.badge.repeated": "Répété dans cette liste",
  "add.badge.health": "Santé {pct}",
  "add.badge.valid": "NZB valide",
  "add.dups.title": "{count, plural, one {# doublon} other {# doublons}}",
  "add.dups.addAnyway": "Ajouter quand même",
  "add.dups.twice": "{name} figure deux fois dans cette liste.",
  "add.dups.skippedOne": "Il sera ignoré, sauf si vous l’ajoutez quand même.",
  "add.dups.skippedMany":
    "Ils seront ignorés, sauf si vous les ajoutez quand même.",
  "add.forced.title":
    "{count, plural, one {# doublon sera ajouté} other {# doublons seront ajoutés}}",
  "add.forced.skip": "Ignorer",
  "add.forced.body": "Ils sont ajoutés bien que le même téléchargement existe.",
  "add.form.category": "Catégorie",
  "add.form.categoryAuto": "Auto d’après le nom",
  "add.form.categoryHint": "Auto utilise la supposition de chaque fichier",
  "add.form.postProcessing": "Post-traitement",
  "add.form.priority": "Priorité",
  "add.form.password": "Mot de passe de l’archive",
  "add.form.password.placeholder": "Vide : le mot de passe que porte le NZB",
  "add.form.password.hint":
    "Lu aussi depuis une balise {tag} dans le nom du fichier",
  "add.advanced.title": "Avancé",
  "add.advanced.meta": "{count, plural, one {# option} other {# options}}",
  "add.advanced.rename": "Renommer la tâche",
  "add.advanced.renameMany":
    "Le renommage s’applique quand un seul téléchargement est ajouté",
  "add.advanced.renameOne": "Laissez vide pour utiliser le nom du fichier",
  "add.advanced.outputDir": "Dossier de sortie personnalisé",
  "add.advanced.outputDir.placeholder": "Le dossier de la catégorie",
  "add.advanced.outputDirUnder": "Sous {dir} ; s’applique à chaque fichier",
  "add.advanced.outputDirUnderComplete":
    "Sous le dossier des téléchargements terminés ; s’applique à chaque fichier",
  "add.advanced.startPaused": "Démarrer en pause",
  "add.advanced.startPaused.hint":
    "Les tâches attendent dans la file d’attente que vous les repreniez",
  "add.tabs.links": "Liste de liens",
  "add.links.label": "Liens",
  "add.links.hint":
    "Un lien http ou https par ligne, {max} au maximum. Les lignes vides et celles qui commencent par # sont ignorées. Chaque lien devient une tâche distincte, avec les options ci-dessous pour toutes.",
  "add.links.file": "Choisir un fichier .txt",
  "add.links.file.aria": "Fichier texte contenant des liens",
  "add.links.fileTooLarge":
    "Ce fichier est trop volumineux pour une liste de liens.",
  "add.links.fileUnreadable": "Le fichier n’a pas pu être lu.",
  "add.links.count": "{count, plural, one {# lien} other {# liens}}",
  "add.links.tooMany":
    "{count} liens ; une liste en accepte au plus {max}. Scindez-la en deux.",
  "add.links.description.empty":
    "Collez des liens ou choisissez un fichier .txt",
  "add.links.description.ready":
    "{count, plural, one {# lien prêt} other {# liens prêts}}",
  "add.links.description.working":
    "Récupération et vérification de {count, plural, one {# lien} other {# liens}}…",
  "add.links.description.done": "{added} ajoutés, {skipped} ignorés",
  "add.links.addCount":
    "{count, plural, one {Ajouter # lien} other {Ajouter # liens}}",
  "add.links.adding": "Ajout…",
  "add.links.back": "Retour à la liste",
  "add.links.done": "Terminé",
  "add.links.result.aria": "Résultat par lien",
  "add.links.summary":
    "{added, plural, =0 {Rien n’a été ajouté} one {# tâche ajoutée} other {# tâches ajoutées}} ; {skipped, plural, =0 {aucune ligne ignorée} one {# ligne ignorée} other {# lignes ignorées}} ({duplicates} doublon, {invalid} non valide, {unsupported} pas encore pris en charge).",
  "add.links.status.added": "Ajouté",
  "add.links.status.duplicate": "Ignoré, doublon",
  "add.links.status.duplicateAdded": "Ajouté, doublon",
  "add.links.status.invalid": "Non valide",
  "add.links.status.unsupported": "Pas encore pris en charge",
  "add.links.unsupportedHint":
    "Les liens magnet et les fichiers torrent demandent le téléchargeur de torrents ou un compte debrid qui les accepte.",
  "add.links.dup.repeat": "Le même lien qu’une ligne précédente",
  "add.links.dup.refuse": "Ignoré : copie de {name}",
  "add.links.dup.allow": "Ajouté quand même : copie de {name}",
  "add.links.dup.pause": "Ajouté en pause : copie de {name}",
  "add.links.dup.fail": "Ajouté comme échoué : copie de {name}",
  "add.links.dup.backup": "Ajouté comme secours de {name}",
  "add.share.title": "Partagé vers Gonzo",
  "add.share.body":
    "Rien n’est ajouté tant que vous ne l’avez pas confirmé ici. Vérifiez d’abord ce qui a été partagé.",
  "add.share.unsupported":
    "{count, plural, one {# élément partagé a été écarté} other {# éléments partagés ont été écartés}} : Gonzo accepte les fichiers NZB et torrent et les liens http, https ou magnet.",
  "add.share.empty":
    "Rien dans le partage n’a pu être ajouté : Gonzo accepte les fichiers NZB et torrent et les liens http, https ou magnet.",
  "add.files.loadingFile": "Lecture de la liste des fichiers…",
  "add.files.loadingMagnet":
    "En attente de la liste des fichiers de l'essaim. Cela peut prendre jusqu'à 3 minutes.",
  "add.files.descriptionWaiting":
    "En attente de la liste des fichiers d'un torrent…",
  "add.files.skip": "Ajouter sans choisir les fichiers",
  "add.files.skipped":
    "Aucun choix de fichiers : tous les fichiers sont pris, sauf ceux que les règles d'extensions indésirables écartent.",
  "add.files.held":
    "Le réseau des torrents est coupé ({reason}) : la liste des fichiers ne peut pas être récupérée maintenant.",
  "add.files.timeout":
    "Aucune liste de fichiers n'est arrivée de l'essaim à temps.",
  "add.files.failed": "La liste des fichiers n'a pas pu être lue : {error}",
  "add.files.fallback":
    "L'ajout prend tous les fichiers, sauf ceux que les règles d'extensions indésirables écartent.",
  "add.files.retry": "Réessayer",
  "add.files.selectAll": "Tout sélectionner",
  "add.files.selectNone": "Ne rien sélectionner",
  "add.files.summary":
    "{selected} sur {total, plural, one {# fichier} other {# fichiers}} sélectionné(s) · {selectedSize} sur {totalSize}",
  "add.files.none": "Sélectionnez au moins un fichier pour ajouter ce torrent.",
  "add.files.unwanted.block":
    "{count, plural, one {# fichier est désélectionné} other {# fichiers sont désélectionnés}} car l'extension figure sur la liste de blocage ({extensions}) : {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# fichier est désélectionné} other {# fichiers sont désélectionnés}} car l'extension ne figure pas sur la liste d'autorisation ({extensions}) : {names}",
  "add.files.show": "Afficher {name}",
  "add.files.hide": "Masquer {name}",
  "add.files.select.aria": "Sélectionner {name}",
  "add.files.tree.aria": "Fichiers de {name}",
  "add.dup.byInfoHash": "d’après le hash d’info",
  "add.dup.byUrl": "d’après l’adresse",
  "add.badge.ready": "Prêt",
  "add.zone.title": "Déposez des fichiers ou collez n’importe quoi",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · liens ftp, sftp, webdav et s3 · jusqu’à {count} éléments",
  "add.zone.placeholder":
    "Collez des liens, des magnets ou un NZB, un lien par ligne",
  "add.modes.aria": "Autres façons d’ajouter",
  "add.row.routeFor.aria": "Route de {name}",
  "add.row.route": "Route : {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, si en cache",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, même hors cache",
  "add.route.refuse": "Refuser",
  "add.route.debrid": "Debrid",
  "add.route.http": "Téléchargement web",
  "add.route.remote": "Source distante",
  "add.routeCached.cached": "en cache",
  "add.routeCached.not_cached": "pas en cache",
  "add.routeCached.unknown": "cache inconnu",
  "add.routeReason.available": "Ouverte",
  "add.routeReason.own_servers": "Vos propres serveurs de news",
  "add.routeReason.direct": "Récupéré directement",
  "add.routeReason.torbox_fallback":
    "Utilisée quand vos serveurs n’ont pas tous les articles",
  "add.routeReason.torbox_always": "Toujours utilisée pour cette catégorie",
  "add.routeReason.no_debrid_account": "Aucun compte debrid configuré",
  "add.routeReason.cached": "Le service l’a en cache",
  "add.routeReason.not_cached": "Le service ne l’a pas en cache",
  "add.routeReason.no_check": "Le service ne peut pas vérifier son cache",
  "add.routeReason.no_hash": "Le torrent n’a pas de hash d’info à vérifier",
  "add.routeReason.check_failed": "La vérification du cache n’a pas répondu",
  "add.routeReason.already_cached": "Déjà en cache chez le service",
  "add.routeReason.torrent_path_down":
    "Le chemin réseau des torrents est coupé",
  "add.routeReason.torrent_unavailable":
    "Aucun téléchargeur de torrents n’est configuré",
  "add.routeReason.rule_direct":
    "Envoyé directement au service par la règle {rule}",
  "add.routeReason.rule": "Choisie par la règle {rule}",
  "add.routeReason.refuse": "Cette liste se termine par un refus du torrent",
  "add.routeReason.list_used_up": "Toutes les étapes de la liste sont épuisées",
} satisfies Record<keyof typeof add, string>;
