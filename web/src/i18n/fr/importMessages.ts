import type { importMessages } from "../en/importMessages.ts";

// fr. Typed against the English keys: a key missing here fails tsc.
export const frImportMessages = {
  "importMsg.already_rolled_back": "Cet import a déjà été annulé.",
  "importMsg.backup_failed":
    "La sauvegarde faite avant l'import a échoué, donc rien n'a été importé.",
  "importMsg.bad_choice": "Ce choix n'est pas valide.",
  "importMsg.bad_json": "La requête n'est pas du JSON valide.",
  "importMsg.category_differs":
    "Une catégorie {existing} existe déjà ici avec des réglages différents ({fields}) ; l'import les remplace.",
  "importMsg.category_dir_dropped":
    "Le dossier de la catégorie {name} se trouve en dehors du dossier des téléchargements terminés ; la catégorie est donc importée sans dossier.",
  "importMsg.folder_differs":
    "Le dossier « {role} » est ici {current} ; l'import le modifie.",
  "importMsg.folder_nested":
    "Le dossier « {role} » n'a pas été modifié : le dossier des téléchargements en cours et celui des téléchargements terminés ne peuvent pas être imbriqués.",
  "importMsg.folder_unusable":
    "Le dossier « {role} » {path} n'existe pas ici ou n'est pas accessible en écriture ; il n'est donc pas importé.",
  "importMsg.folders_unavailable":
    "Les dossiers ne peuvent pas être importés ici ; le dossier « {role} » reste inchangé.",
  "importMsg.history_not_imported": "L'historique n'est pas importé.",
  "importMsg.item_invalid":
    "Cet élément ({kind}) ne peut pas être importé : la valeur de {field} n'est pas valide.",
  "importMsg.item_unsupported": "Cet élément ne peut pas être importé.",
  "importMsg.key_differs":
    "Une autre clé d'API pour {scope} est utilisée ici ; l'import la remplace.",
  "importMsg.no_import": "Il n'y a aucun import à annuler.",
  "importMsg.no_snapshot":
    "La copie de retour arrière de cet import n'est plus disponible.",
  "importMsg.not_latest": "Seul l'import le plus récent peut être annulé.",
  "importMsg.not_recognised": "Cela ne ressemble pas à un fichier {client}.",
  "importMsg.not_selected": "Non sélectionné.",
  "importMsg.not_settings":
    "Un {kind} n'est pas un réglage. Seuls les réglages sont importés.",
  "importMsg.partial_not_imported":
    "Les téléchargements partiels ne sont pas importés.",
  "importMsg.queue_not_imported": "La file d'attente n'est pas importée.",
  "importMsg.reload_failed":
    "Les serveurs importés ont été enregistrés mais n'ont pas encore pu être chargés.",
  "importMsg.same_as_existing": "Déjà identique ici ({existing}).",
  "importMsg.script_never_run":
    "Les scripts ne sont jamais importés ni exécutés.",
  "importMsg.server_differs":
    "Un serveur {existing} avec cette adresse et cet utilisateur diffère par {fields} ; l'import remplace ces réglages.",
  "importMsg.setting_not_supported":
    "{name} n'a pas d'équivalent ici et n'est pas importé.",
  "importMsg.new_key_needed":
    "Le mot de passe de la connexion web de {user} ne peut pas être importé. Créez ici une nouvelle clé d'API pour les applications qui l'utilisaient.",
  "importMsg.port_fixed":
    "Le port d'écoute est fixé par l'environnement de ce serveur ; il n'est donc pas modifié.",
  "importMsg.setting_differs":
    "Une autre valeur ({current}) est utilisée ici ; l'import la remplace.",
  "importMsg.too_many_items": "Le fichier contient plus de {limit} réglages.",
  "importMsg.torrents_not_imported":
    "Les torrents, avec ou sans données de reprise, ne sont pas importés.",
  "importMsg.encrypted_not_imported":
    "JDownloader le stocke chiffré. Il n'est jamais déchiffré : saisissez-le ici à la main.",
  "importMsg.value_clamped":
    "La valeur {from} de {name} dépasse ce qui est autorisé ici ; {to} est utilisé.",
  "importMsg.unknown_client":
    "Les réglages de ce client ne peuvent pas être importés.",
  "importMsg.unknown_item": "Cet élément ne figure pas dans l'aperçu.",
  "importMsg.unknown_token":
    "L'aperçu a expiré ou est inconnu. Téléversez de nouveau le fichier.",
  "importMsg.upload_format":
    "Téléversez le fichier de réglages en données de formulaire multipart dans le champ « file ».",
  "importMsg.upload_invalid":
    "Le téléversement n'est pas un formulaire valide.",
  "importMsg.upload_no_file": "Le téléversement ne contient aucun fichier.",
  "importMsg.upload_unreadable":
    "Le téléversement n'a pas pu être lu. Les fichiers de plus de {limit} sont refusés.",
} satisfies Record<keyof typeof importMessages, string>;
