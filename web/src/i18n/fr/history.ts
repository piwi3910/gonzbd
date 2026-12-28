import type { history } from "../en/history.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Réessayez plutôt le téléchargement, ou ajoutez à nouveau le lien.",
  "history.details.cannotRerunBody.remote":
    "{text} Réessayez plutôt le téléchargement, ou ajoutez à nouveau le fichier.",
  "history.details.cannotRerunBody.torrent":
    "{text} Réessayez plutôt le téléchargement, ou ajoutez à nouveau le torrent.",
  "history.details.droppedMirrors": "Miroirs écartés",
  "history.details.retryHint.debrid":
    "Un nouvel essai redemande les fichiers au service et reprend là où le disque en est. ",
  "history.details.retryHint.http":
    "Un nouvel essai retélécharge le fichier depuis son adresse et reprend là où le disque en est si le serveur autorise la reprise. ",
  "history.details.retryHint.remote":
    "Un nouvel essai recopie les fichiers depuis la source et reprend là où le disque en est. ",
  "history.details.retryHint.torrent":
    "Un nouvel essai rejoint de nouveau l'essaim et reprend avec les pièces encore vérifiées sur le disque. ",
  "history.details.seeding": "Partage",
  "history.details.servedBy": "Téléchargé depuis",
  "history.details.uploaded": "Envoyé",
  "history.failure.articles_missing":
    "Articles manquants sur tous les serveurs",
  "history.failure.failed.debrid": "Échec du téléchargement debrid",
  "history.failure.failed.http": "Échec du téléchargement web",
  "history.failure.failed.remote": "Échec du transfert distant",
  "history.failure.failed.torrent": "Échec du téléchargement du torrent",
  "history.failure.fetch_failed.source": "Impossible de joindre la source",
  "history.failure.fetch_failed.torrent": "Impossible de récupérer le torrent",
  "history.failure.repair_insufficient": "Données de réparation insuffisantes",
  "history.failure.password_required": "Mot de passe requis",
  "history.failure.encrypted_no_password":
    "Aucun mot de passe n'ouvre l'archive",
  "history.failure.unwanted_extension": "Fichier indésirable",
  "history.failure.no_space": "Espace disque insuffisant",
  "history.failure.fetch_failed": "Impossible de récupérer le NZB",
  "history.failure.verify_failed": "Échec de la vérification",
  "history.failure.extract_failed": "Échec de l'extraction",
  "history.failure.publish_failed": "Le résultat n'a pas pu être publié",
  "history.failure.interrupted": "Interrompue",
  "history.failure.past_retention":
    "Plus ancienne que la rétention de tous les serveurs",
  "history.failure.failed": "Échec",
  "history.data.loadError": "Impossible de charger l'historique",
  "history.failure.verify_failed.http":
    "La somme de contrôle ne correspond pas",
  "history.failure.verify_failed.torrent":
    "Les pièces n'ont pas passé le contrôle",
  "history.model.finished.today": "Aujourd'hui {time}",
  "history.model.finished.yesterday": "Hier {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Joindre la source",
  "history.model.stage.fetchTorrent": "Récupération du torrent",
  "history.model.stage.verifyChecksum": "Somme de contrôle",
  "history.model.stage.verifyTorrent": "Contrôle des pièces",
  "history.model.took.hm": "{h} h {m} min",
  "history.model.took.ms": "{m} min {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} sur {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Récupération du NZB",
  "history.model.stage.download": "Téléchargement",
  "history.model.stage.verify": "Vérification",
  "history.model.stage.repair": "Réparation",
  "history.model.stage.extract": "Extraction",
  "history.model.stage.publish": "Publication",
  "history.model.outcome.completed": "Terminée",
  "history.model.outcome.repaired": "Réparée",
  "history.model.outcome.failed": "Échec",
  "history.model.outcome.cancelled": "Annulée",
  "history.model.outputKept": "fichiers conservés dans le dossier en cours",
  "history.retention.days": "{count, plural, one {# jour} other {# jours}}",
  "history.retention.year": "1 an",
  "history.retention.forever": "Pour toujours",
  "history.retention.never": "Jamais",
  "history.retention.saved": "Rétention enregistrée.",
  "history.retention.enterWhole": "Saisissez un nombre entier, 0 ou plus.",
  "history.retention.title": "Rétention",
  "history.retention.description":
    "Les lignes de l'historique sont supprimées ; les fichiers sur le disque ne le sont pas.",
  "history.retention.keepFor": "Conserver l'historique pendant",
  "history.retention.keepFor.hint":
    "Les lignes plus anciennes sont purgées chaque nuit",
  "history.retention.keepAtMost": "Conserver au plus",
  "history.retention.keepAtMost.hint":
    "La première limite atteinte s'applique ; 0 conserve toutes les lignes",
  "history.retention.maxRows.aria": "Nombre maximal de lignes",
  "history.retention.archiveAfter": "Archiver après",
  "history.retention.archiveAfter.hint":
    "Les tâches terminées passent dans la vue archive et sortent de l'historique de l'API SABnzbd",
  "history.retention.keepDeleted":
    "Conserver les tâches supprimées dans l'archive",
  "history.retention.keepDeleted.hint":
    "Activé : une suppression via l'API SABnzbd déplace les tâches terminées vers l'archive. Désactivé : elle les supprime définitivement",
  "history.retention.keepFailed":
    "Conserver les tâches échouées jusqu'à traitement",
  "history.details.rerunStarted":
    "Le post-traitement a redémarré à partir des fichiers téléchargés. Suivez-le dans la file d'attente.",
  "history.details.stageAttempt": "{stage} · tentative {attempt} sur {total}",
  "history.details.tookDownload": "{time} de téléchargement",
  "history.details.tookPostprocess": "{time} de post-traitement",
  "history.details.jobId": "ID de la tâche",
  "history.details.stage": "Étape",
  "history.details.downloaded": "Téléchargé",
  "history.details.keptFiles": "Fichiers conservés",
  "history.details.keptCount":
    "{count, plural, one {# fichier} other {# fichiers}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# fichier} other {# fichiers}} · {size} ou plus",
  "history.details.size": "Taille",
  "history.details.took": "Durée",
  "history.details.cost": "Coût",
  "history.details.added": "Ajoutée",
  "history.details.finished": "Terminée",
  "history.details.archive": "Archive",
  "history.details.inArchive": "Dans l'archive",
  "history.details.output": "Sortie",
  "history.details.addedBy": "Ajoutée par",
  "history.details.addedByStatus": "{app} · statut {status}",
  "history.details.failedAt": "Échec à l'étape {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Supprimer les fichiers",
  "history.details.markCompleted": "Marquer comme terminée",
  "history.details.retryPostprocess": "Réessayer le post-traitement",
  "history.details.retryDownload": "Réessayer le téléchargement",
  "history.details.removeFromHistory": "Retirer de l'historique",
  "history.details.noExplanation":
    "Aucune explication n'a été enregistrée pour cette tâche.",
  "history.details.shortBlocks":
    "Il manque encore {count, plural, one {# bloc} other {# blocs}} à par2.",
  "history.details.markedTitle": "Marquée comme terminée à la main",
  "history.details.markedBody":
    "Cette tâche a échoué et a été marquée comme terminée. Ses fichiers sont restés où ils sont et aucune fin n'a été annoncée.",
  "history.details.notImportedTitle": "Non importée",
  "history.details.notImportedBody":
    "Ce téléchargement est terminé et son dossier est toujours en place : aucune application ne l'a pris en charge. Vérifiez que l'application qui l'a ajouté peut lire {path}. Si vous n'avez pas besoin des fichiers, utilisez Supprimer les fichiers ci-dessous ; Gonzo ne les supprime jamais de lui-même.",
  "history.details.cannotRerun": "Impossible de relancer le post-traitement",
  "history.details.cannotRerunBody":
    "{text} Réessayez plutôt le téléchargement, ou ajoutez à nouveau le NZB.",
  "history.details.missingByServer": "Manquants par serveur",
  "history.details.missingPercent": "{percent} % manquants",
  "history.details.whatNext": "Et ensuite",
  "history.details.appSeesFailure":
    "{app} constate l'échec à sa prochaine interrogation et peut chercher une autre publication. ",
  "history.details.retryReuses":
    "Réessayer ici réutilise les {size} déjà téléchargés.",
  "history.details.retryQueues":
    "Réessayer ici remet la tâche en file ; les fichiers conservés de l'exécution échouée sont réutilisés.",
  "history.details.stageLogs": "Journaux des étapes",
  "history.details.noPostprocess":
    "Aucun post-traitement n'a été exécuté pour cette tâche.",
  "history.details.stageSummary": "{stage}, tentative {attempt} : {result}",
  "history.details.stageOk": "réussie",
  "history.details.stageFailed": "échouée",
  "history.details.stageUnfinished": "non terminée",
  "history.details.stageOutcome": "Résultat : {outcome}",
  "history.details.logAria": "Journal de {stage}, tentative {attempt}",
  "history.details.noOutput": "(aucune sortie)",
  "history.details.stateChanges": "Changements d'état",
  "history.details.start": "début",
  "history.page.tab.all": "Toutes",
  "history.page.col.outcome": "Résultat",
  "history.page.col.size": "Taille",
  "history.page.col.finished": "Terminée",
  "history.page.col.took": "Durée",
  "history.page.col.output": "Sortie",
  "history.page.col.actions": "Actions",
  "history.page.retryPartial":
    "{failed} sur {total} {total, plural, one {tâche n'a pas été relancée} other {tâches n'ont pas été relancées}}",
  "history.page.retried":
    "{count, plural, one {# tâche remise} other {# tâches remises}} en file",
  "history.page.retriedBody": "Suivez-les dans la file d'attente.",
  "history.page.retryError": "Impossible de réessayer",
  "history.page.markPartial":
    "{failed} sur {total} {total, plural, one {tâche n'a pas été marquée} other {tâches n'ont pas été marquées}}",
  "history.page.marked":
    "{count, plural, one {# tâche marquée} other {# tâches marquées}} comme terminée(s)",
  "history.page.markedBody":
    "Les fichiers sont restés où ils sont. Aucune fin n'a été annoncée.",
  "history.page.markError": "Impossible de marquer comme terminée",
  "history.page.movePartial":
    "{failed} sur {total} {total, plural, one {tâche n'a pas été déplacée} other {tâches n'ont pas été déplacées}}",
  "history.page.movedToArchive":
    "{count, plural, one {# tâche déplacée} other {# tâches déplacées}} vers l'archive",
  "history.page.movedBack":
    "{count, plural, one {# tâche remise} other {# tâches remises}} dans l'historique",
  "history.page.moveError": "Impossible de déplacer",
  "history.page.removed":
    "{count, plural, one {# tâche retirée} other {# tâches retirées}} de {source, select, archive {l'archive} other {l'historique}}",
  "history.page.removeKept":
    "{count} conservées car leurs fichiers n'ont pas pu être supprimés : {error}",
  "history.page.removeFilesDeleted":
    "Fichiers supprimés pour {count, plural, one {# tâche} other {# tâches}}.",
  "history.page.removeFilesKept":
    "Les fichiers sur le disque n'ont pas été touchés.",
  "history.page.removeError": "Impossible de retirer",
  "history.page.askRemoveOne":
    "Retirer cette tâche de {source, select, archive {l'archive} other {l'historique}} ?",
  "history.page.askRemoveMany":
    "Retirer {count} tâches de {source, select, archive {l'archive} other {l'historique}} ?",
  "history.page.askRemoveManyText":
    "{count} tâches seront retirées de {source, select, archive {l'archive} other {l'historique}}.",
  "history.page.clearFailedTitle":
    "Retirer {count, plural, one {# tâche échouée} other {# tâches échouées}} de l'historique ?",
  "history.page.clearFailedText":
    "Toutes les tâches échouées de {range} sont retirées de l'historique.",
  "history.page.clearFailedTextFiltered":
    "Toutes les tâches échouées de {range} correspondant à la recherche et à la catégorie sont retirées de l'historique.",
  "history.page.clearFailedTextProtocol":
    "Toutes les tâches échouées de {range} utilisant le protocole choisi, et correspondant à la recherche et à la catégorie éventuelles, sont retirées de l'historique.",
  "history.page.pathCopied": "Chemin de sortie copié",
  "history.page.pathCopyFailed": "Impossible de copier le chemin",
  "history.page.menu.openDetails": "Ouvrir les détails",
  "history.page.menu.retryDownload": "Réessayer le téléchargement",
  "history.page.menu.markCompleted": "Marquer comme terminée…",
  "history.page.menu.moveBack": "Remettre dans l'historique",
  "history.page.menu.moveToArchive": "Déplacer vers l'archive",
  "history.page.menu.copyPath": "Copier le chemin de sortie",
  "history.page.menu.removeFromHistory": "Retirer de l'historique…",
  "history.page.menu.deleteAndRemove": "Supprimer les fichiers et retirer…",
  "history.page.allCategories": "Toutes les catégories",
  "history.page.import.aria": "État d'importation",
  "history.page.import.any": "Toute sortie",
  "history.page.import.notImported": "Non importée",
  "history.page.notImportedBadge": "Non importée · {size}",
  "history.page.notImportedHint":
    "Aucune application n'a pris en charge ce téléchargement ; sa sortie se trouve toujours dans {path}",
  "history.page.anyReason": "Toute cause d'échec",
  "history.page.eyebrow": "Client de téléchargement",
  "history.page.title": "Historique",
  "history.page.subArchive":
    "{count, plural, one {# tâche archivée} other {# tâches archivées}} · exclues de l'historique de l'API SABnzbd · les sorties restent sur le disque",
  "history.page.subHistory":
    "{count, plural, one {# tâche} other {# tâches}} sur {range} · les sorties restent sur le disque quand l'historique est supprimé",
  "history.page.loading": "Chargement de l'historique…",
  "history.page.view.aria": "Vue",
  "history.page.view.archive": "Archive",
  "history.page.exportCsv": "Exporter en CSV",
  "history.page.clearFailed": "Effacer les échecs",
  "history.page.archiveOffTitle":
    "L'archivage des tâches supprimées est désactivé",
  "history.page.archiveOffBody":
    "Une suppression via l'API SABnzbd retire les tâches définitivement.",
  "history.page.archiveOffNoAge":
    " Aucun âge d'archivage n'est défini non plus : seules les tâches que vous déplacez ici à la main sont archivées.",
  "history.page.archiveOffAge":
    " Seules les tâches de plus de {days, plural, one {# jour} other {# jours}}, ou déplacées ici à la main, arrivent dans l'archive.",
  "history.page.loadError": "Impossible de charger l'historique",
  "history.page.success": "{rate} % de réussite",
  "history.page.noFinished": "aucun téléchargement terminé pour l'instant",
  "history.page.vsPrevious":
    "par rapport aux {days, plural, one {# jour} other {# jours}} précédents",
  "history.page.inRange": "sur cette période",
  "history.page.median": "Durée médiane jusqu'à la fin",
  "history.page.medianSub":
    "téléchargement {download} · post-traitement {post}",
  "history.page.noCompleted": "aucune tâche terminée",
  "history.page.delivered": "Données livrées",
  "history.page.perDay": "{size} par jour",
  "history.page.completedJobs": "tâches terminées",
  "history.page.emptyArchiveTitle": "L'archive est vide",
  "history.page.emptyTitle": "Rien n'est encore terminé",
  "history.page.emptyArchiveBody":
    "Les tâches terminées plus anciennes que l'âge d'archivage arrivent ici. Définissez l'âge sous Archiver après, ou déplacez une tâche à la main.",
  "history.page.emptyBody":
    "Les téléchargements terminés, les échecs et les annulations apparaissent ici.",
  "history.page.archivedJobs": "Tâches archivées",
  "history.page.finishedJobs": "Tâches terminées",
  "history.page.searchArchive": "Rechercher dans l'archive",
  "history.page.searchHistory": "Rechercher dans l'historique",
  "history.page.category.aria": "Catégorie",
  "history.page.failureReason.aria": "Cause d'échec",
  "history.page.bulk.aria": "Actions pour les tâches sélectionnées",
  "history.page.selected": "{count} sélectionnées",
  "history.page.onlyFailedRetry":
    "Seules les tâches échouées peuvent être relancées",
  "history.page.retryCount": "Réessayer {count}",
  "history.page.onlyFailedMark":
    "Seules les tâches échouées peuvent être marquées comme terminées",
  "history.page.markCount": "Marquer {count} comme terminées",
  "history.page.mark": "Marquer comme terminée",
  "history.page.removeFromArchive": "Retirer de l'archive",
  "history.page.removeFromHistory": "Retirer de l'historique",
  "history.page.deleteFiles": "Supprimer les fichiers",
  "history.page.noMatch": "Aucune tâche terminée ne correspond à ces filtres.",
  "history.page.nothingArchived": "Rien n'est archivé.",
  "history.page.nothingInRange": "Rien n'a été terminé sur cette période.",
  "history.page.selectAll": "Sélectionner tout ce qui est affiché",
  "history.page.select": "Sélectionner {name}",
  "history.page.markedByHand": "marquée comme terminée à la main",
  "history.page.notified": "{app} prévenue",
  "history.page.retryRow": "Réessayer {name}",
  "history.page.copyPathRow": "Copier le chemin de sortie de {name}",
  "history.page.moreActions": "Plus d'actions pour {name}",
  "history.page.keep": "Conserver",
  "history.page.deleteAndRemove": "Supprimer les fichiers et retirer",
  "history.page.alsoDelete": "Supprimer aussi les fichiers sur le disque",
  "history.page.alsoDelete.hint":
    "La sortie publiée de la tâche et son dossier en cours. Rien d'autre n'est touché.",
  "history.page.markTitleOne": "Marquer cette tâche échouée comme terminée ?",
  "history.page.markTitleMany":
    "Marquer {count} tâches échouées comme terminées ?",
  "history.page.keepFailed": "Conserver comme échouée",
  "history.page.markJobs": "{count} tâches",
  "history.page.markBody":
    "La tâche est signalée comme terminée à l'application qui l'a ajoutée. Ses fichiers restent où ils sont et rien n'est déplacé ni supprimé. Aucune notification de fin ni action d'intégration n'est exécutée, puisque le téléchargement n'a pas abouti. La modification est consignée dans le journal d'audit.",
  "history.page.range.today": "aujourd'hui",
  "history.page.range.lastDays": "les {days} derniers jours",
  "history.page.range.span": "du {from} au {to}",
} satisfies Record<keyof typeof history, string>;
