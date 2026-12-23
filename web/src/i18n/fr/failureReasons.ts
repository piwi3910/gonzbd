import type { failureReasons } from "../en/failureReasons.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frFailureReasons = {
  "history.reason.intake.fetch_failed":
    "Impossible de récupérer le NZB depuis son URL.",
  "history.reason.intake.nzb_invalid":
    "Le NZB n'est pas valide ou utilise un élément que gonzbd ne prend pas en charge.",
  "history.reason.intake.nzb_empty": "Le NZB ne liste aucun fichier.",
  "history.reason.intake.nzb_too_large": "Le NZB dépasse la taille maximale.",
  "history.reason.intake.duplicate":
    "Un téléchargement de même contenu ou de même nom existe déjà : {original}.",
  "history.reason.download.articles_missing":
    "{missing} articles sur {total} manquent sur tous les serveurs et aucune donnée de récupération ne les couvre.",
  "history.reason.download.health_check":
    "La vérification de santé avant le téléchargement n'a trouvé qu'environ {percent} % des articles sur les serveurs.",
  "history.reason.download.cannot_complete":
    "{missing} articles sur {total} manquent sur tous les serveurs : la tâche ne peut pas aboutir et a été arrêtée plus tôt.",
  "history.reason.download.nzb_gaps":
    "Il manque des articles dans le NZB, ou des fichiers sont plus courts que déclaré : le résultat aurait des trous.",
  "history.reason.download.past_retention":
    "La publication est plus ancienne que la rétention de tous les serveurs.",
  "history.reason.download.server_auth":
    "Un serveur a refusé la connexion, les articles n'ont donc pas pu être récupérés : {servers}.",
  "history.reason.download.servers_unavailable":
    "Des serveurs étaient injoignables, les articles n'ont donc pas pu être récupérés : {servers}.",
  "history.reason.download.disk_full":
    "Le disque est plein ou inaccessible en écriture pendant le téléchargement.",
  "history.reason.download.failed":
    "Le téléchargement s'est arrêté sur une erreur.",
  "history.reason.download.checksum_mismatch":
    "Le fichier téléchargé ne correspond pas à sa somme de contrôle, rien n’a donc été publié.",
  "history.reason.verify.failed":
    "La vérification des fichiers téléchargés a échoué.",
  "history.reason.repair.insufficient":
    "{bad} blocs sont endommagés ou manquants, mais il n'existe que {available} blocs de récupération.",
  "history.reason.repair.failed": "La réparation PAR2 a échoué.",
  "history.reason.repair.par2_invalid":
    "Les fichiers PAR2 ne sont pas valides : les fichiers ne peuvent être ni vérifiés ni réparés.",
  "history.reason.unpack.password_wrong":
    "Le mot de passe de l'archive est incorrect.",
  "history.reason.unpack.password_missing":
    "L'archive nécessite un mot de passe.",
  "history.reason.unpack.encrypted":
    "L'archive est chiffrée et aucun mot de passe connu ne l'ouvre.",
  "history.reason.unpack.crc":
    "L'archive est endommagée (erreur de somme de contrôle).",
  "history.reason.unpack.volume_missing":
    "Un volume de l'archive est manquant : {name}.",
  "history.reason.unpack.unsupported":
    "Le format ou la méthode de l'archive n'est pas pris en charge.",
  "history.reason.unpack.limit":
    "L'archive dépasse les limites d'extraction autorisées.",
  "history.reason.unpack.no_files":
    "Les archives ne contiennent aucun fichier.",
  "history.reason.unpack.disk_full":
    "Le disque est plein ou inaccessible en écriture pendant l'extraction.",
  "history.reason.unpack.unwanted_extension":
    "Un fichier avec une extension indésirable a été trouvé.",
  "history.reason.unpack.failed": "L'extraction a échoué.",
  "history.reason.publish.nothing": "Il n'y a rien à publier.",
  "history.reason.publish.plugin_refused":
    "Un plugin a refusé la tâche avant sa publication.",
  "history.reason.publish.plugin_emptied":
    "Un plugin a retiré tous les fichiers : il ne reste rien à publier.",
  "history.reason.publish.sorter_failed":
    "Un tri n'a pas pu placer le résultat.",
  "history.reason.publish.disk_full":
    "Le disque est plein ou inaccessible en écriture pendant la publication.",
  "history.reason.publish.failed": "Le résultat n'a pas pu être publié.",
  "history.reason.plugin.job_failed": "Un plugin a fait échouer la tâche.",
  "history.reason.system.interrupted":
    "gonzbd s'est arrêté ou a redémarré pendant l'exécution de la tâche.",
  "history.reason.system.unknown": "La tâche a échoué.",
  "history.reason.user.cancelled": "Annulée par l'utilisateur.",
} satisfies Record<keyof typeof failureReasons, string>;
