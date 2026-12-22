import type { setup } from "../en/setup.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frSetup = {
  "setup.pill.account": "Compte",
  "setup.pill.server": "Serveur",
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
    "gonzbd vérifie qu'il peut écrire dans les deux dossiers et l'espace dont ils disposent. La vérification ne crée ni n'écrit rien.",
  "setup.storage.checkFailed": "Impossible de vérifier les dossiers",
  "setup.storage.categories": "Catégories",
  "setup.storage.categoriesLead":
    "Une catégorie range les téléchargements terminés dans son propre dossier. L'application qui ajoute vos téléchargements envoie la sienne : ajoutez celles que vous utilisez, par exemple tv et movies.",
  "setup.storage.noCategory": "Aucune catégorie pour l'instant.",
  "setup.storage.category": "Catégorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Dossier",
  "setup.apps.lead":
    "D'autres outils joignent gonzbd via son API. Dans l'outil, ajoutez un client de téléchargement avec cette adresse et votre clé d'API complète (elle se trouve dans le volet Accès à l'API des paramètres). Choisissez SABnzbd comme type de client de téléchargement dans l'autre outil.",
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
  "setup.main.heading": "Configurez gonzbd en deux minutes environ",
  "setup.main.intro":
    "Apportez une configuration SABnzbd et la plupart des champs se remplissent seuls : serveurs, clés, catégories et chemins. Les files d'attente et l'historique ne sont pas importés.",
  "setup.main.stateFolder": "Dossier d'état",
  "setup.main.step": "Étape {step} sur {total}",
  "setup.main.skipSetup": "Passer la configuration",
  "setup.main.loading": "Chargement de la configuration…",
} satisfies Record<keyof typeof setup, string>;
