import type { remote } from "../en/remote.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frRemote = {
  "settings.remoteSources.title": "Sources distantes",
  "settings.remoteSources.description":
    "Serveurs depuis lesquels des fichiers et des dossiers sont téléchargés par FTP, FTPS, SFTP, WebDAV ou S3. Leurs identifiants sont affichés masqués ici, ce qui n'est pas du chiffrement, et sont scellés dans les sauvegardes.",
  "settings.remoteSources.add": "Ajouter une source",
  "settings.remoteSources.empty": "Aucune source distante pour l'instant.",
  "settings.remoteSources.what": "les sources distantes",
  "settings.remoteSources.col.source": "Source",
  "settings.remoteSources.col.type": "Type",
  "settings.remoteSources.col.actions": "Actions",
  "settings.remoteSources.edit": "Modifier {name}",
  "settings.remoteSources.remove": "Supprimer {name}",
  "settings.remoteSources.removeTitle": "Supprimer {name} ?",
  "settings.remoteSources.removeBody":
    "La source est oubliée, ainsi que ce que son dossier surveillé avait retenu. Rien n'est touché sur le serveur. Les téléchargements qui l'utilisent échouent tant qu'elle n'est pas ajoutée de nouveau.",
  "settings.remoteSources.removeButton": "Supprimer la source",
  "settings.remoteSources.removed": "Source distante supprimée",
  "settings.remoteSources.couldNotRemove":
    "La source n'a pas pu être supprimée",
  "settings.remoteSources.addTitle": "Ajouter une source distante",
  "settings.remoteSources.editTitle": "Modifier la source distante · {name}",
  "settings.remoteSources.added": "Source distante ajoutée",
  "settings.remoteSources.saved": "Source distante enregistrée",
  "settings.remoteSources.couldNotSave":
    "La source distante n'a pas pu être enregistrée",
  "settings.remoteSources.err.name": "Donnez un nom à la source.",
  "settings.remoteSources.root": "Dossier de départ",
  "settings.remoteSources.root.hint":
    "Les chemins des téléchargements partent d'ici. Vide, c'est le dossier de connexion.",
  "settings.remoteSources.prefix.hint":
    "Les chemins des téléchargements partent de ce préfixe de clé.",
  "settings.remoteSources.parallel": "Transferts en parallèle",
  "settings.remoteSources.parallel.hint":
    "Ouverts vers ce serveur en même temps, pour tous les téléchargements (1 à 8).",
  "settings.remoteSources.parallel.error":
    "Saisissez un nombre entier de 1 à 8.",
  "settings.remoteSources.watch.enable": "Surveiller un dossier",
  "settings.remoteSources.watch.enable.hint":
    "Chaque nouvel élément du dossier devient un téléchargement. Un élément est pris quand sa taille et sa date étaient identiques à deux vérifications de suite, pour qu'un fichier encore en cours d'écriture soit laissé tranquille.",
  "settings.remoteSources.watch.path": "Dossier à surveiller",
  "settings.remoteSources.watch.path.hint":
    "Relatif au dossier de départ. Vide, c'est le dossier de départ lui-même.",
  "settings.remoteSources.watch.category": "Catégorie",
  "settings.remoteSources.watch.interval": "Vérifier toutes les (secondes)",
  "settings.remoteSources.watch.interval.error":
    "Saisissez un nombre entier de 10 à 86400.",
  "settings.remoteSources.watch.delete":
    "Supprimer la copie distante une fois le téléchargement publié",
  "settings.remoteSources.watch.delete.hint":
    "Désactivé par défaut. Cela ne supprime que les fichiers de ce téléchargement sur le serveur, seulement après la publication du résultat et tant qu'ils sont inchangés. Les dossiers restent en place.",
  "settings.remoteSources.watch.error":
    "La dernière vérification a échoué : {error}",
  "settings.remoteSources.step.list": "Lister le dossier de départ",
  "settings.remoteSources.step.watch": "Lister le dossier surveillé",
  "settings.remoteSources.works": "La source est joignable.",
  "settings.remoteSources.limit.title": "Téléchargements de fichiers distants",
  "settings.remoteSources.limit.description":
    "Les fichiers des sources distantes se téléchargent avec plusieurs transferts à la fois par source. La limite de vitesse globale s'y applique aussi.",
  "settings.remoteSources.limit.save": "Enregistrer la limite de vitesse",
  "settings.remoteSources.limit.saved":
    "Limite de vitesse distante enregistrée",
  "add.tabs.remote": "Distant",
  "add.remote.source": "Source distante",
  "add.remote.path": "Chemin",
  "add.remote.path.hint":
    "Un fichier ou un dossier, relatif au dossier de départ de la source. Vide, c'est tout.",
  "add.remote.add": "Ajouter à la liste",
  "add.remote.none":
    "Aucune source distante pour l'instant. Ajoutez-en une dans Réglages, Téléchargements, puis choisissez-la ici.",
  "add.remote.loading": "Chargement des sources distantes…",
  "add.remote.loadFailed": "Les sources distantes n'ont pas pu être chargées",
  "add.remote.row": "{source} : {path}",
  "add.remote.all": "tout",
} satisfies Record<keyof typeof remote, string>;
