import type { health } from "../en/health.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frHealth = {
  "shell.update.title": "Mise à jour disponible",
  "shell.update.reload": "Recharger",
  "shell.update.body":
    "Une nouvelle version de Gonzo est prête. Rechargez pour l'utiliser ; les téléchargements continuent.",
  "settings.appSection.install.installed":
    "Gonzo est installé sur cet appareil",
  "settings.appSection.install.ios":
    "Touchez Partager dans Safari, puis choisissez Sur l'écran d'accueil",
  "settings.appSection.install.prompt":
    "Ajoute Gonzo aux applications de cet appareil, dans sa propre fenêtre",
  "settings.appSection.installButton": "Installer l'application",
  "settings.appSection.install.started": "Gonzo est en cours d'installation",
  "settings.appSection.install.failed": "Impossible d'installer l'application",
  "diagnostics.health.title": "État du système",
  "diagnostics.health.sub":
    "Paramètres en conflit, qui exposent des données ou qui freinent les téléchargements",
  "diagnostics.health.attention": "{count} à examiner",
  "diagnostics.health.ok": "Aucun problème",
  "diagnostics.health.checked": "Disque et horloge vérifiés {ago}",
  "diagnostics.health.recheck": "Revérifier",
  "diagnostics.health.checking": "Vérification…",
  "diagnostics.health.findings.aria": "Constats",
  "diagnostics.health.nothing": "Rien à corriger. Examiné : {checks}.",
  "diagnostics.health.fine": "Correct : {checks}.",
  "diagnostics.health.pending":
    "Les vérifications du disque et de l'horloge n'ont pas encore été exécutées. Elles se terminent quelques secondes après le démarrage.",
  "diagnostics.health.badge":
    "{count, plural, one {# problème d'état} other {# problèmes d'état}}",
  "diagnostics.health.badge.title":
    "Ouvrir les vérifications de l'état du système dans Diagnostics",
  "diagnostics.health.severity.info": "Remarque",
  "diagnostics.health.severity.warning": "Avertissement",
  "diagnostics.health.severity.error": "Erreur",
  "diagnostics.health.check.servers": "serveurs",
  "diagnostics.health.check.servers_tls": "chiffrement des serveurs",
  "diagnostics.health.check.servers_setup": "paramètres des serveurs",
  "diagnostics.health.check.folders_writable": "écriture dans les dossiers",
  "diagnostics.health.check.folders_distinct": "dossiers sans chevauchement",
  "diagnostics.health.check.disk_speed": "débit d'écriture du disque",
  "diagnostics.health.check.folders_filesystem":
    "un seul système de fichiers pour la publication",
  "diagnostics.health.check.hardlinks_filesystem": "liens physiques",
  "diagnostics.health.check.connections_for_line": "connexions pour la ligne",
  "diagnostics.health.check.clock": "horloge",
  "diagnostics.health.check.tls_verify": "vérification des certificats",
  "diagnostics.health.check.destinations_tls":
    "vérification des certificats des sauvegardes",
  "diagnostics.health.fix.servers": "Ouvrir Serveurs",
  "diagnostics.health.fix.storage": "Ouvrir les paramètres de stockage",
  "diagnostics.health.fix.pp": "Ouvrir les paramètres de post-traitement",
  "diagnostics.health.fix.backup": "Ouvrir les destinations de sauvegarde",
  "diagnostics.health.fix.general": "Ouvrir les paramètres généraux",
  "diagnostics.health.fix.network": "Ouvrir les paramètres réseau",
  "diagnostics.health.fix.speed": "Lancer un test de vitesse du serveur",
  "diagnostics.health.folder.incomplete":
    "dossier des téléchargements incomplets",
  "diagnostics.health.folder.complete": "dossier des téléchargements terminés",
  "diagnostics.health.folder.temp": "dossier temporaire",
  "diagnostics.health.folderAt": "le {folder} ({path})",
  "diagnostics.health.folderPair": "{a} et {b}",
  "diagnostics.health.folderError": "{folder} : {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# connexion} other {# connexions}}",
  "diagnostics.health.servers_none.title": "Aucun serveur n'est configuré",
  "diagnostics.health.servers_none.detail":
    "Sans serveur de news, rien ne peut être téléchargé. Ajoutez le serveur de votre fournisseur Usenet.",
  "diagnostics.health.servers_all_off.title": "Aucun serveur n'est activé",
  "diagnostics.health.servers_all_off.detail":
    "Chaque serveur est désactivé ou n'a aucune connexion, les tâches en file d'attente ne peuvent donc pas être téléchargées.",
  "diagnostics.health.servers_only_fallback.title":
    "Seuls des serveurs de secours sont activés",
  "diagnostics.health.servers_only_fallback.detail":
    "Les serveurs de secours ne sont interrogés que pour les articles que les serveurs principaux n'ont pas pu fournir. Activez ou ajoutez un serveur principal.",
  "diagnostics.health.servers_no_tls.title":
    "Tous les serveurs n'utilisent pas TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {se connecte} other {se connectent}} sans TLS : le nom d'utilisateur, le mot de passe et chaque article circulent donc en clair sur le réseau. Activez TLS et utilisez le port TLS du fournisseur, souvent 563.",
  "diagnostics.health.server_no_username.title":
    "Un serveur n'a pas de nom d'utilisateur",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {n'a} other {n'ont}} pas de nom d'utilisateur. La plupart des fournisseurs en exigent un ; sans lui, la connexion échoue généralement.",
  "diagnostics.health.server_few_connections.title":
    "Un serveur autorise peu de connexions",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {autorise} other {autorisent}} moins de {limit} connexions. C'est normal pour un petit forfait ; avec un forfait plus large, augmentez la limite pour exploiter pleinement la ligne. Le plafond n'est pas un objectif : Gonzo décide du nombre à utiliser.",
  "diagnostics.health.server_low_retention.title":
    "Un serveur a une faible rétention",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {est réglé} other {sont réglés}} à moins de {days} jours de rétention. Sauf si l'ignorance est activée, ce chiffre ne fait qu'ordonner les serveurs, mais les messages plus anciens ont moins de chances d'être présents.",
  "diagnostics.health.backup_no_verify.title":
    "Une destination de sauvegarde ne vérifie pas son certificat",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {accepte} other {acceptent}} n'importe quel certificat : quiconque se trouve sur le trajet pourrait lire ou remplacer les sauvegardes qui y sont envoyées. Épinglez l'empreinte du certificat ou utilisez un certificat approuvé par le système, puis réactivez la vérification.",
  "diagnostics.health.tls_verify_off.title":
    "La vérification des certificats est désactivée",
  "diagnostics.health.tls_verify_off.detail":
    "Les certificats ne sont pas vérifiés pour {names} (Réglages, Réseau). Quelqu’un sur le trajet pourrait lire ou remplacer ces appels. Épinglez le certificat de la cible ou installez-en un de confiance, puis réactivez la vérification.",
  "diagnostics.health.folders_overlap.title": "Des dossiers se chevauchent",
  "diagnostics.health.folders_overlap.detail":
    "{pairs} : le même dossier, ou l'un est dans l'autre. Le nettoyage de l'un peut alors atteindre les fichiers de l'autre ; donnez à chacun son propre dossier.",
  "diagnostics.health.folder_unwritable.title":
    "Un dossier n'est pas accessible en écriture",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Les tâches ne peuvent pas y être téléchargées ni publiées. Vérifiez qu'il existe et que l'utilisateur de Gonzo peut y écrire.",
  "diagnostics.health.folder_very_slow.title":
    "Le {folder} écrit très lentement",
  "diagnostics.health.folder_very_slow.detail":
    "Une courte écriture synchronisée vers {path} a atteint {rate}. Les téléchargements ne peuvent pas être écrits plus vite. Placez le dossier sur un disque local ou un SSD ; un partage réseau ou une carte SD en est la cause habituelle.",
  "diagnostics.health.folder_slow.title": "Le {folder} écrit lentement",
  "diagnostics.health.folder_slow.detail":
    "Une courte écriture synchronisée vers {path} a atteint {rate}. Si les téléchargements restent sous la vitesse de votre ligne, lancez le test de disque dans la page Diagnostics.",
  "diagnostics.health.folder_slow.detailLine":
    "Une courte écriture synchronisée vers {path} a atteint {rate} alors que la vitesse de ligne mesurée est de {line}. Si les téléchargements restent sous la vitesse de votre ligne, lancez le test de disque dans la page Diagnostics.",
  "diagnostics.health.folders_split_filesystem.title":
    "Les dossiers des téléchargements incomplets et terminés sont sur des systèmes de fichiers différents",
  "diagnostics.health.folders_split_filesystem.detail":
    "Les tâches terminées ne peuvent pas être mises en place par un simple renommage. Gonzo les copie, vérifie la copie puis la publie, ce qui demande du temps en plus et environ l'espace libre d'une tâche supplémentaire. Placez les deux dossiers sur un même système de fichiers pour publier par renommage.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Les liens physiques sont activés, mais les dossiers sont sur des systèmes de fichiers différents",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Créer des liens physiques des fichiers vérifiés vers le dossier de sortie exige que les deux dossiers soient sur le même système de fichiers ; le paramètre est donc sans effet ici ({error}). Placez les dossiers sur un même système de fichiers ou désactivez les liens physiques.",
  "diagnostics.health.connections_too_few.title":
    "Trop peu de connexions pour la vitesse de la ligne",
  "diagnostics.health.connections_too_few.detail":
    "La vitesse de ligne mesurée est de {line}. Avec {total} autorisées et {basis}, il en faut environ {need} pour la saturer. Augmentez le quota si le fournisseur vous en accorde davantage, ou acceptez que les téléchargements restent sous la ligne.",
  "diagnostics.health.connections_too_few.assumed":
    "en supposant qu'une connexion transporte environ {rate} (une hypothèse ; un test de vitesse du serveur la mesure)",
  "diagnostics.health.connections_too_few.measured":
    "un test du serveur a mesuré environ {rate} par connexion",
  "diagnostics.health.clock_unknown.title":
    "L'horloge n'a pas pu être comparée",
  "diagnostics.health.clock_unknown.detail":
    "Aucun serveur ni adresse web n'a répondu avec son heure ({error}) ; l'horloge n'a donc pas été vérifiée.",
  "diagnostics.health.clock_off.title": "L'horloge est décalée",
  "diagnostics.health.clock_far_off.title": "L'horloge est très décalée",
  "diagnostics.health.clock.detailAhead":
    "L'horloge de cette machine a {offset} d'avance sur {source}. Les certificats, les plannings et les dates des éléments RSS en dépendent ; configurez la synchronisation de l'heure (NTP) sur l'hôte.",
  "diagnostics.health.clock.detailBehind":
    "L'horloge de cette machine a {offset} de retard sur {source}. Les certificats, les plannings et les dates des éléments RSS en dépendent ; configurez la synchronisation de l'heure (NTP) sur l'hôte.",
  "diagnostics.speed.title": "Tests de vitesse",
  "diagnostics.speed.sub":
    "Mesurez un serveur, les disques et le réseau à la demande. Un seul test à la fois, chacun limité en durée et en octets, et chacun peut être annulé.",
  "diagnostics.speed.running": "En cours",
  "diagnostics.speed.idle": "Inactif",
  "diagnostics.speed.cancel": "Annuler le test",
  "diagnostics.speed.pause":
    "Mettre les téléchargements en pause pendant le test",
  "diagnostics.speed.pause.hint":
    "Les téléchargements reprennent à la fin. Désactivé, rien n'est mis en pause et les chiffres incluent ce qu'utilisent les téléchargements en cours.",
  "diagnostics.speed.running.server":
    "Téléchargement d'articles depuis le serveur…",
  "diagnostics.speed.running.disk": "Écriture dans les dossiers…",
  "diagnostics.speed.running.network": "Téléchargement du fichier de test…",
  "diagnostics.speed.running.serverPaused":
    "Téléchargement d'articles depuis le serveur (téléchargements en pause)…",
  "diagnostics.speed.running.diskPaused":
    "Écriture dans les dossiers (téléchargements en pause)…",
  "diagnostics.speed.running.networkPaused":
    "Téléchargement du fichier de test (téléchargements en pause)…",
  "diagnostics.speed.server.title": "Serveur de news",
  "diagnostics.speed.server.note":
    "Se connecte comme le test de connexion, puis télécharge jusqu'à 40 articles d'une tâche récente sur 4 connexions au plus, pendant 10 secondes au maximum.",
  "diagnostics.speed.server.pick": "Serveur",
  "diagnostics.speed.server.off": "{name} (désactivé)",
  "diagnostics.speed.server.test": "Tester le serveur",
  "diagnostics.speed.disk.title": "Disques",
  "diagnostics.speed.disk.note":
    "Écrit et synchronise jusqu'à 32 MB dans un fichier temporaire du dossier des téléchargements incomplets et du dossier des téléchargements terminés, puis le supprime.",
  "diagnostics.speed.disk.test": "Tester les disques",
  "diagnostics.speed.network.title": "Réseau",
  "diagnostics.speed.network.note":
    "Télécharge un fichier de test public via le proxy sortant, 64 MB au plus. Laissez l'adresse vide pour ignorer ce test.",
  "diagnostics.speed.network.url": "Adresse du fichier de test",
  "diagnostics.speed.network.url.none":
    "Aucune adresse n'est définie : le test réseau est ignoré.",
  "diagnostics.speed.network.test": "Tester le réseau",
  "diagnostics.speed.network.skipped":
    "Aucune adresse de fichier de test n'est définie, le test réseau a donc été ignoré. Saisissez l'adresse d'un fichier à télécharger, ou omettez le test.",
  "diagnostics.speed.state.done": "Terminé",
  "diagnostics.speed.state.failed": "Échec",
  "diagnostics.speed.state.cancelled": "Annulé",
  "diagnostics.speed.state.skipped": "Ignoré",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused":
    "{state}, les téléchargements étaient en pause",
  "diagnostics.speed.kv.download": "Téléchargement",
  "diagnostics.speed.kv.perConnection": "Par connexion ({count})",
  "diagnostics.speed.kv.articles": "Articles",
  "diagnostics.speed.kv.articlesValue": "{articles} en {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} en {seconds}, {size}, {missing} manquants",
  "diagnostics.speed.kv.connect": "Connexion et identification",
  "diagnostics.speed.kv.write": "Écriture, {folder}",
  "diagnostics.speed.kv.writeError": "écriture impossible : {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, synchro {ms} ms",
  "diagnostics.speed.kv.firstByte": "Premier octet",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, via {proxy}",
  "diagnostics.speed.kv.transferred": "Transféré",
  "diagnostics.speed.kv.transferredValue": "{size} en {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} en {seconds} (arrêté à la limite)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Récupération de l'adresse…",
  "diagnostics.speed.running.httpPaused":
    "Récupération de l'adresse (téléchargements en pause)…",
  "diagnostics.speed.running.remote": "Lecture depuis la source distante…",
  "diagnostics.speed.running.remotePaused":
    "Lecture depuis la source distante (téléchargements en pause)…",
  "diagnostics.speed.http.title": "Adresse web",
  "diagnostics.speed.http.note":
    "Récupère l'adresse saisie comme le fait un téléchargement web : via son proxy, ses règles d'adresses et les identifiants enregistrés. Elle lit 64 MB au plus en 15 secondes, n'écrit rien et n'est pas comptée dans les statistiques. Aucune adresse n'est choisie à votre place.",
  "diagnostics.speed.http.url": "Adresse à récupérer",
  "diagnostics.speed.http.test": "Tester l'adresse",
  "diagnostics.speed.remote.title": "Source distante",
  "diagnostics.speed.remote.note":
    "Lit le plus gros fichier du dossier de la source, 64 MB au plus en 15 secondes, avec l'un des transferts de la source. Rien n'est écrit et rien n'est compté dans les statistiques.",
  "diagnostics.speed.remote.none": "Aucune source distante n'est configurée.",
  "diagnostics.speed.remote.pick": "Source distante",
  "diagnostics.speed.remote.test": "Tester la source",
  "diagnostics.speed.unsupported":
    "Les services debrid et BitTorrent n'ont pas de test de débit : un chiffre honnête exige un fichier ou un essaim que vous choisissez vous-même.",
  "diagnostics.speed.kv.target": "Testé",
  "diagnostics.speed.note.no_articles":
    "Aucun article à télécharger n'était disponible ; seule la connexion a été chronométrée.",
  "diagnostics.speed.note.no_job":
    "Aucun travail avec des articles n'est encore dans l'historique : seule la connexion a été chronométrée. Ajoutez un travail et relancez le test.",
  "diagnostics.speed.code.not_supported":
    "Il n'y a pas de test de débit pour {protocol}.",
  "diagnostics.speed.code.target_required": "Choisissez ce qu'il faut tester.",
  "diagnostics.speed.code.target_invalid":
    "L'adresse doit être une adresse http ou https.",
  "diagnostics.speed.code.no_such_target":
    "Ce serveur ou cette source n'existe plus.",
  "diagnostics.speed.code.invalid": "La demande ne peut pas être exécutée.",
  "diagnostics.speed.code.busy":
    "Un test de débit est déjà en cours. Attendez qu'il se termine ou annulez-le.",
  "diagnostics.speed.code.slots_busy":
    "Les téléchargements utilisent toutes les connexions que ce protocole autorise : le test n'a pas été lancé. Réessayez quand ils seront terminés.",
  "diagnostics.speed.code.unavailable": "Ce test n'est pas disponible.",
  "diagnostics.speed.code.connect_failed": "Connexion impossible : {reason}.",
  "diagnostics.speed.code.no_articles":
    "Aucun article n'a pu être téléchargé : {reason}.",
  "diagnostics.speed.code.fetch_failed": "La récupération a échoué : {reason}.",
  "diagnostics.speed.code.http_status": "Le serveur a répondu {status}.",
  "diagnostics.speed.code.empty": "Rien n'a été reçu.",
  "diagnostics.speed.code.no_file":
    "La source distante ne contient aucun fichier à lire.",
  "diagnostics.speed.code.failed": "Le test a échoué.",
  "diagnostics.speed.reason.timeout": "la connexion a expiré",
  "diagnostics.speed.reason.dns_failed": "le nom d'hôte est introuvable",
  "diagnostics.speed.reason.connection_refused": "la connexion a été refusée",
  "diagnostics.speed.reason.tls_failed": "la connexion sécurisée a échoué",
  "diagnostics.speed.reason.connection_lost": "la connexion a été perdue",
  "diagnostics.speed.reason.auth_failed":
    "la connexion au compte a été refusée",
  "diagnostics.speed.reason.blocked_address":
    "les adresses privées sont bloquées (voir les réglages des téléchargements web)",
  "diagnostics.speed.reason.articles_missing":
    "le serveur n'a plus les articles",
  "diagnostics.speed.reason.failed": "une erreur s'est produite",
} satisfies Record<keyof typeof health, string>;
