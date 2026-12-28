import type { setup } from "../en/setup.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frSetup = {
  "setup.pill.account": "Compte",
  "setup.pill.storage": "Stockage",
  "setup.pill.apps": "Applications",
  "setup.pill.done": "Terminé",
  "setup.loadFailed": "Impossible de charger l'assistant de configuration",
  "setup.continue": "Continuer",
  "setup.skipForNow": "Passer pour l'instant",
  "setup.server.import.title": "Vous venez de SABnzbd ?",
  "setup.server.import.body":
    "Importez sabnzbd.ini pour reprendre chaque serveur avec ses identifiants. Un aperçu s'affiche avant tout enregistrement.",
  "setup.server.import.upload": "Importer sabnzbd.ini",
  "setup.server.host": "Hôte",
  "setup.server.port": "Port",
  "setup.server.username": "Nom d'utilisateur",
  "setup.server.password": "Mot de passe",
  "setup.server.maxConns": "Connexions max.",
  "setup.server.maxConns.hint":
    "La limite de votre abonnement ; l'optimiseur trouve le meilleur nombre",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Valider le certificat",
  "setup.server.added": "Un serveur est ajouté et testé",
  "setup.server.addedHint":
    "Vous pouvez ajouter d'autres serveurs, des serveurs de secours et des comptes de blocs sur l'écran Serveurs.",
  "setup.server.testing": "Test en cours…",
  "setup.server.testContinue": "Tester et continuer",
  "setup.storage.categoryNameRequired": "Donnez un nom à la catégorie.",
  "setup.storage.incomplete": "Dossier des téléchargements en cours",
  "setup.storage.complete": "Dossier des téléchargements terminés",
  "setup.storage.lead":
    "Gonzo vérifie qu'il peut écrire dans les deux dossiers et l'espace dont ils disposent. La vérification ne crée ni n'écrit rien.",
  "setup.storage.checkFailed": "Impossible de vérifier les dossiers",
  "setup.storage.categories": "Catégories",
  "setup.storage.categoriesLead":
    "Une catégorie range les téléchargements terminés dans son propre dossier. L'application qui ajoute vos téléchargements envoie la sienne : ajoutez celles que vous utilisez, par exemple tv et movies.",
  "setup.storage.noCategory": "Aucune catégorie pour l'instant.",
  "setup.storage.category": "Catégorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Dossier",
  "setup.apps.lead":
    "D'autres outils joignent Gonzo via son API. Dans l'outil, ajoutez un client de téléchargement avec les valeurs ci-dessous. Cette page repère seule le premier appel.",
  "setup.apps.hostPort": "Hôte et port",
  "setup.apps.apiKey": "Clé d'API",
  "setup.apps.showKey": "Afficher la clé d'API",
  "setup.apps.connected": "Un client est connecté",
  "setup.apps.connectedBody":
    "{client} a appelé l'API avec la clé d'API complète.",
  "setup.apps.waiting":
    "En attente du premier appel à l'API. Cette page le détecte toute seule.",
  "setup.done.ready":
    "Vous êtes prêt à télécharger. Tout ceci peut être modifié plus tard dans les paramètres.",
  "setup.done.readyNamed":
    "{username}, vous êtes prêt à télécharger. Tout ceci peut être modifié plus tard dans les paramètres.",
  "setup.done.stepDone": "Terminé",
  "setup.done.stepSkipped": "Passé",
  "setup.done.stepNotDone": "Non fait",
  "setup.done.open": "Ouvrir le tableau de bord",
  "setup.account.exists": "Le compte administrateur existe",
  "setup.account.signedInAs": "Vous êtes connecté en tant que {username}.",
  "setup.account.body": "Les clés se gèrent dans Paramètres, Utilisateurs.",
  "setup.title.account": "Votre compte administrateur",
  "setup.title.server": "Ajoutez votre premier serveur Usenet",
  "setup.title.storage": "Vérifiez les dossiers et ajoutez des catégories",
  "setup.title.apps": "Connectez une application",
  "setup.title.done": "Tout est prêt",
  "setup.main.free": "{size} libres",
  "setup.main.firstRun": "Premier lancement",
  "setup.main.heading": "Configurez Gonzo en deux minutes environ",
  "setup.main.intro":
    "Choisissez les protocoles que vous utiliserez et Gonzo vous guide dans chacun. Apportez une configuration SABnzbd et serveurs, clés, catégories et chemins se remplissent seuls. Les files d'attente et l'historique ne sont pas importés.",
  "setup.main.stateFolder": "Dossier d'état",
  "setup.main.step": "Étape {step} sur {total}",
  "setup.main.skipSetup": "Passer la configuration",
  "setup.main.loading": "Chargement de la configuration…",
  "setup.pill.protocols": "Protocoles",
  "setup.apps.sab.title": "API SABnzbd",
  "setup.apps.sab.lead":
    "Pour les téléchargements Usenet. Choisissez SABnzbd comme type de client de téléchargement et utilisez votre clé d'API complète (elle se trouve dans le volet Accès à l'API des paramètres).",
  "setup.apps.copy": "Copier {what}",
  "setup.apps.copied": "Copié",
  "setup.apps.copyFailed": "Copie impossible",
  "setup.apps.qbit.title": "API qBittorrent",
  "setup.apps.qbit.lead":
    "Pour les torrents. Dans l'autre outil, choisissez qBittorrent comme type de client de téléchargement et saisissez ces valeurs.",
  "setup.apps.qbit.off": "L'API compatible qBittorrent est désactivée.",
  "setup.apps.qbit.open": "L'activer dans Intégrations",
  "setup.apps.qbit.password":
    "Mot de passe : une clé d'API (principale ou par application), ou le mot de passe défini dans Intégrations. Avec une clé, le nom d'utilisateur est ignoré.",
  "setup.title.protocols": "Choisissez ce que vous allez télécharger",
  "setup.title.torrent": "Configurer BitTorrent",
  "setup.title.debrid": "Ajouter un compte debrid",
  "setup.title.remote": "Ajouter une source distante",
  "setup.title.web": "Configurer les sites web",
  "setup.protocols.lead":
    "Choisissez chaque protocole que vous utiliserez. Chacun a sa propre étape et les autres restent à l'écart. Vous pourrez en configurer un autre plus tard depuis sa page.",
  "setup.protocols.legend": "Protocoles",
  "setup.protocols.none":
    "Choisissez au moins un protocole, ou passez cette étape.",
  "setup.protocols.hint.nzb":
    "Fichiers NZB, téléchargés depuis votre fournisseur Usenet.",
  "setup.protocols.hint.torrent":
    "Fichiers torrent et liens magnet, avec un VPN ou un proxy en option.",
  "setup.protocols.hint.debrid":
    "Un service debrid récupère pour vous les torrents et les liens d'hébergeurs.",
  "setup.protocols.hint.remote":
    "Fichiers sur des serveurs FTP, SFTP, WebDAV ou S3.",
  "setup.protocols.hint.http": "Liens vers des fichiers sur le web.",
  "setup.protocol.ready": "Cette étape est terminée",
  "setup.protocol.lead.torrent":
    "Choisissez par où sort le trafic des torrents. En direct, votre propre adresse est visible des pairs ; une interface VPN ou un proxy SOCKS5 la masque. Les indexeurs et le partage sont sur la page BitTorrent. Continuer garde ce qui est affiché ici.",
  "setup.protocol.lead.debrid":
    "Ajoutez le jeton d'API d'un service debrid. Il est stocké comme un secret et vous pouvez le tester avant de continuer.",
  "setup.protocol.lead.remote":
    "Ajoutez un emplacement FTP, SFTP, WebDAV ou S3. Gonzo en liste les fichiers et les télécharge.",
  "setup.protocol.lead.web":
    "Les fichiers web se téléchargent sans configuration. N'ajoutez un site que s'il exige un cookie de connexion ou un en-tête, ou continuez.",
} satisfies Record<keyof typeof setup, string>;
