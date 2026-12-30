import type { history } from "../en/history.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Riprovare invece il download, oppure aggiungere di nuovo il link.",
  "history.details.cannotRerunBody.remote":
    "{text} Riprovare invece il download, oppure aggiungere di nuovo il file.",
  "history.details.cannotRerunBody.torrent":
    "{text} Riprovare invece il download, oppure aggiungere di nuovo il torrent.",
  "history.details.droppedMirrors": "Mirror scartati",
  "history.details.retryHint.debrid":
    "Riprovando i file vengono richiesti di nuovo al servizio e si riparte da ciò che c’è su disco. ",
  "history.details.retryHint.http":
    "Riprovando il file viene scaricato di nuovo dal suo indirizzo e si riparte da ciò che c’è su disco se il server consente la ripresa. ",
  "history.details.retryHint.remote":
    "Riprovando i file vengono copiati di nuovo dall’origine e si riparte da ciò che c’è su disco. ",
  "history.details.retryHint.torrent":
    "Riprovando ci si ricollega allo swarm e si riparte dai pezzi ancora verificati su disco. ",
  "history.details.seeding": "Seeding",
  "history.details.servedBy": "Scaricato da",
  "history.details.uploaded": "Caricato",
  "history.failure.articles_missing": "Articoli mancanti su ogni server",
  "history.failure.failed.debrid": "Download debrid non riuscito",
  "history.failure.failed.http": "Download dal web non riuscito",
  "history.failure.failed.remote": "Trasferimento remoto non riuscito",
  "history.failure.failed.torrent": "Download del torrent non riuscito",
  "history.failure.fetch_failed.source": "Impossibile raggiungere l’origine",
  "history.failure.fetch_failed.torrent": "Impossibile scaricare il torrent",
  "history.failure.repair_insufficient": "Dati di riparazione insufficienti",
  "history.failure.password_required": "Password necessaria",
  "history.failure.encrypted_no_password": "Nessuna password apre l’archivio",
  "history.failure.unwanted_extension": "File indesiderato",
  "history.failure.no_space": "Spazio su disco esaurito",
  "history.failure.fetch_failed": "Impossibile scaricare l’NZB",
  "history.failure.verify_failed": "Verifica non riuscita",
  "history.failure.extract_failed": "Estrazione non riuscita",
  "history.failure.publish_failed": "Impossibile pubblicare l’output",
  "history.failure.interrupted": "Interrotto",
  "history.failure.past_retention":
    "Più vecchio di quanto conserva ogni server",
  "history.failure.failed": "Non riuscito",
  "history.data.loadError": "Impossibile caricare la cronologia",
  "history.failure.verify_failed.http": "Il checksum non corrisponde",
  "history.failure.verify_failed.torrent":
    "I pezzi non hanno superato il controllo",
  "history.model.finished.today": "Oggi {time}",
  "history.model.finished.yesterday": "Ieri {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Raggiungere l’origine",
  "history.model.stage.fetchTorrent": "Scarica torrent",
  "history.model.stage.verifyChecksum": "Checksum",
  "history.model.stage.verifyTorrent": "Controllo dei pezzi",
  "history.model.took.hm": "{h} h {m} m",
  "history.model.took.ms": "{m} m {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} di {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Scarica NZB",
  "history.model.stage.download": "Download",
  "history.model.stage.verify": "Verifica",
  "history.model.stage.repair": "Riparazione",
  "history.model.stage.extract": "Estrazione",
  "history.model.stage.publish": "Pubblicazione",
  "history.model.outcome.completed": "Completato",
  "history.model.outcome.repaired": "Riparato",
  "history.model.outcome.failed": "Non riuscito",
  "history.model.outcome.cancelled": "Annullato",
  "history.model.outputKept": "file conservati tra gli incompleti",
  "history.retention.days": "{count, plural, one {# giorno} other {# giorni}}",
  "history.retention.year": "1 anno",
  "history.retention.forever": "Per sempre",
  "history.retention.never": "Mai",
  "history.retention.saved": "Conservazione salvata.",
  "history.retention.enterWhole": "Inserire un numero intero, 0 o più.",
  "history.retention.title": "Conservazione",
  "history.retention.description":
    "Le righe della cronologia vengono rimosse; i file su disco no.",
  "history.retention.keepFor": "Conserva la cronologia per",
  "history.retention.keepFor.hint":
    "Le righe più vecchie vengono eliminate ogni notte",
  "history.retention.keepAtMost": "Conserva al massimo",
  "history.retention.keepAtMost.hint":
    "Vale il limite raggiunto per primo; 0 conserva ogni riga",
  "history.retention.maxRows.aria": "Righe massime",
  "history.retention.archiveAfter": "Archivia dopo",
  "history.retention.archiveAfter.hint":
    "I job terminati passano alla vista Archivio ed escono dalla cronologia dell’API SABnzbd",
  "history.retention.keepDeleted": "Mantieni i job eliminati nell’archivio",
  "history.retention.keepDeleted.hint":
    "On: un’eliminazione tramite l’API SABnzbd sposta i job terminati nell’archivio. Off: li rimuove definitivamente",
  "history.retention.keepFailed":
    "Mantieni i job non riusciti finché non gestiti",
  "history.details.rerunStarted":
    "La post-elaborazione è ripartita dai file scaricati. Seguirla in Download.",
  "history.details.stageAttempt": "{stage} · tentativo {attempt} di {total}",
  "history.details.tookDownload": "{time} di download",
  "history.details.tookPostprocess": "{time} di post-elaborazione",
  "history.details.jobId": "ID del job",
  "history.details.stage": "Fase",
  "history.details.downloaded": "Scaricato",
  "history.details.keptFiles": "File conservati",
  "history.details.keptCount":
    "{count, plural, one {# file} other {# file}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# file} other {# file}} · {size} o più",
  "history.details.size": "Dimensione",
  "history.details.took": "Durata",
  "history.details.cost": "Costo",
  "history.details.added": "Aggiunto",
  "history.details.finished": "Terminato",
  "history.details.archive": "Archivio",
  "history.details.inArchive": "Nell’archivio",
  "history.details.output": "Output",
  "history.details.addedBy": "Aggiunto da",
  "history.details.addedByStatus": "{app} · stato {status}",
  "history.details.failedAt": "Non riuscito in {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Elimina i file",
  "history.details.markCompleted": "Segna come completato",
  "history.details.retryPostprocess": "Riprova la post-elaborazione",
  "history.details.retryDownload": "Riprova il download",
  "history.details.removeFromHistory": "Rimuovi dalla cronologia",
  "history.details.noExplanation":
    "Per questo job non è stata registrata alcuna spiegazione.",
  "history.details.shortBlocks":
    "A par2 mancano ancora {count, plural, one {# blocco} other {# blocchi}}.",
  "history.details.markedTitle": "Segnato come completato a mano",
  "history.details.markedBody":
    "Questo job non era riuscito ed è stato segnato come completato. I suoi file sono rimasti dove sono e non è stato annunciato alcun completamento.",
  "history.details.notImportedTitle": "Non importato",
  "history.details.notImportedBody":
    "Questo download è terminato e la sua cartella è ancora al suo posto: nessuna app l’ha prelevato. Verificare che l’app che l’ha aggiunto possa leggere {path}. Se i file non servono, usare Elimina i file qui sotto; Gonzo non li rimuove mai da solo.",
  "history.details.cannotRerun": "Impossibile rieseguire la post-elaborazione",
  "history.details.cannotRerunBody":
    "{text} Riprovare invece il download, oppure aggiungere di nuovo l’NZB.",
  "history.details.missingByServer": "Mancanti per server",
  "history.details.missingPercent": "{percent}% mancanti",
  "history.details.whatNext": "Cosa succede dopo",
  "history.details.appSeesFailure":
    "{app} vede l’errore al prossimo controllo e può cercare un’altra release. ",
  "history.details.retryReuses":
    "Riprovare da qui riutilizza i {size} già scaricati.",
  "history.details.retryQueues":
    "Riprovare da qui rimette in coda il job; i file conservati dall’esecuzione non riuscita vengono riutilizzati.",
  "history.details.stageLogs": "Log delle fasi",
  "history.details.noPostprocess":
    "Per questo job non è stata eseguita alcuna post-elaborazione.",
  "history.details.stageSummary": "{stage}, tentativo {attempt}: {result}",
  "history.details.stageOk": "riuscita",
  "history.details.stageFailed": "non riuscita",
  "history.details.stageUnfinished": "non terminata",
  "history.details.stageOutcome": "Esito: {outcome}",
  "history.details.logAria": "Log di {stage}, tentativo {attempt}",
  "history.details.noOutput": "(nessun output)",
  "history.details.stateChanges": "Cambi di stato",
  "history.details.start": "inizio",
  "history.page.tab.all": "Tutti",
  "history.page.col.outcome": "Esito",
  "history.page.col.size": "Dimensione",
  "history.page.col.finished": "Terminato",
  "history.page.col.took": "Durata",
  "history.page.col.output": "Output",
  "history.page.col.actions": "Azioni",
  "history.page.retryPartial":
    "{failed} su {total} {total, plural, one {job non è stato riprovato} other {job non sono stati riprovati}}",
  "history.page.retried":
    "{count, plural, one {# job rimesso in coda} other {# job rimessi in coda}}",
  "history.page.retriedBody": "Seguirli in Download.",
  "history.page.retryError": "Impossibile riprovare",
  "history.page.markPartial":
    "{failed} su {total} {total, plural, one {job non è stato segnato} other {job non sono stati segnati}}",
  "history.page.marked":
    "{count, plural, one {# job segnato come completato} other {# job segnati come completati}}",
  "history.page.markedBody":
    "I file sono rimasti dove sono. Non è stato annunciato alcun completamento.",
  "history.page.markError": "Impossibile segnare come completato",
  "history.page.movePartial":
    "{failed} su {total} {total, plural, one {job non è stato spostato} other {job non sono stati spostati}}",
  "history.page.movedToArchive":
    "{count, plural, one {# job spostato nell’archivio} other {# job spostati nell’archivio}}",
  "history.page.movedBack":
    "{count, plural, one {# job riportato nella cronologia} other {# job riportati nella cronologia}}",
  "history.page.moveError": "Impossibile spostare",
  "history.page.removed":
    "{count, plural, one {Rimosso # job} other {Rimossi # job}} {source, select, archive {dall’archivio} other {dalla cronologia}}",
  "history.page.removeKept":
    "{count} mantenuti perché non è stato possibile eliminarne i file: {error}",
  "history.page.removeFilesDeleted":
    "File eliminati di {count, plural, one {# job} other {# job}}.",
  "history.page.removeFilesKept": "I file su disco non sono stati toccati.",
  "history.page.removeError": "Impossibile rimuovere",
  "history.page.askRemoveOne":
    "Rimuovere questo job {source, select, archive {dall’archivio} other {dalla cronologia}}?",
  "history.page.askRemoveMany":
    "Rimuovere {count} job {source, select, archive {dall’archivio} other {dalla cronologia}}?",
  "history.page.askRemoveManyText":
    "{count} job verranno rimossi {source, select, archive {dall’archivio} other {dalla cronologia}}.",
  "history.page.clearFailedTitle":
    "Rimuovere dalla cronologia {count, plural, one {# job non riuscito} other {# job non riusciti}}?",
  "history.page.clearFailedText":
    "Ogni job non riuscito in {range} viene rimosso dalla cronologia.",
  "history.page.clearFailedTextFiltered":
    "Ogni job non riuscito in {range} che corrisponde alla ricerca e alla categoria viene rimosso dalla cronologia.",
  "history.page.clearFailedTextProtocol":
    "Ogni job non riuscito in {range} del protocollo scelto, e corrispondente all'eventuale ricerca e categoria, viene rimosso dalla cronologia.",
  "history.page.pathCopied": "Percorso di output copiato",
  "history.page.pathCopyFailed": "Impossibile copiare il percorso",
  "history.page.menu.openDetails": "Apri i dettagli",
  "history.page.menu.retryDownload": "Riprova il download",
  "history.page.menu.markCompleted": "Segna come completato…",
  "history.page.menu.moveBack": "Riporta nella cronologia",
  "history.page.menu.moveToArchive": "Sposta nell’archivio",
  "history.page.menu.copyPath": "Copia il percorso di output",
  "history.page.menu.removeFromHistory": "Rimuovi dalla cronologia…",
  "history.page.menu.deleteAndRemove": "Elimina i file e rimuovi…",
  "history.page.allCategories": "Tutte le categorie",
  "history.page.import.aria": "Stato di importazione",
  "history.page.import.any": "Qualsiasi output",
  "history.page.import.notImported": "Non importato",
  "history.page.notImportedBadge": "Non importato · {size}",
  "history.page.notImportedHint":
    "Nessuna app ha prelevato questo download; il suo output è ancora in {path}",
  "history.page.anyReason": "Qualsiasi motivo di errore",
  "history.page.eyebrow": "Client di download",
  "history.page.title": "Cronologia",
  "history.page.subArchive":
    "{count, plural, one {# job archiviato} other {# job archiviati}} · esclusi dalla cronologia dell’API SABnzbd · gli output restano su disco",
  "history.page.subHistory":
    "{count, plural, one {# job} other {# job}} in {range} · gli output restano su disco quando la cronologia viene rimossa",
  "history.page.loading": "Caricamento della cronologia…",
  "history.page.view.aria": "Vista",
  "history.page.view.archive": "Archivio",
  "history.page.exportCsv": "Esporta CSV",
  "history.page.clearFailed": "Cancella i non riusciti",
  "history.page.archiveOffTitle":
    "L’archiviazione dei job eliminati è disattivata",
  "history.page.archiveOffBody":
    "Un’eliminazione tramite l’API SABnzbd rimuove i job definitivamente.",
  "history.page.archiveOffNoAge":
    " Non è impostata nemmeno un’età di archiviazione, quindi vengono archiviati solo i job spostati qui a mano.",
  "history.page.archiveOffAge":
    " Arrivano nell’archivio solo i job più vecchi di {days, plural, one {# giorno} other {# giorni}}, o spostati qui a mano.",
  "history.page.loadError": "Impossibile caricare la cronologia",
  "history.page.success": "{rate}% di successo",
  "history.page.noFinished": "ancora nessun download terminato",
  "history.page.vsPrevious":
    "rispetto {days, plural, one {al giorno precedente} other {ai # giorni precedenti}}",
  "history.page.inRange": "in questo intervallo",
  "history.page.median": "Tempo mediano al completamento",
  "history.page.medianSub": "download {download} · post-elaborazione {post}",
  "history.page.noCompleted": "nessun job completato",
  "history.page.delivered": "Dati consegnati",
  "history.page.perDay": "{size} al giorno",
  "history.page.completedJobs": "job completati",
  "history.page.emptyArchiveTitle": "L’archivio è vuoto",
  "history.page.emptyTitle": "Non è ancora terminato nulla",
  "history.page.emptyArchiveBody":
    "I job terminati più vecchi dell’età di archiviazione passano qui. Impostare l’età in Archivia dopo, oppure spostare un job a mano.",
  "history.page.emptyBody":
    "Qui compaiono i download terminati, i fallimenti e gli annullamenti.",
  "history.page.archivedJobs": "Job archiviati",
  "history.page.finishedJobs": "Job terminati",
  "history.page.searchArchive": "Cerca nell’archivio",
  "history.page.searchHistory": "Cerca nella cronologia",
  "history.page.category.aria": "Categoria",
  "history.page.failureReason.aria": "Motivo dell’errore",
  "history.page.bulk.aria": "Azioni per i job selezionati",
  "history.page.selected": "{count} selezionati",
  "history.page.onlyFailedRetry":
    "Solo i job non riusciti possono essere riprovati",
  "history.page.retryCount": "Riprova {count}",
  "history.page.onlyFailedMark":
    "Solo i job non riusciti possono essere segnati come completati",
  "history.page.markCount": "Segna completati {count}",
  "history.page.mark": "Segna come completato",
  "history.page.removeFromArchive": "Rimuovi dall’archivio",
  "history.page.removeFromHistory": "Rimuovi dalla cronologia",
  "history.page.deleteFiles": "Elimina i file",
  "history.page.noMatch": "Nessun job terminato corrisponde a questi filtri.",
  "history.page.nothingArchived": "Nulla è archiviato.",
  "history.page.nothingInRange":
    "Nulla è terminato in questo intervallo di date.",
  "history.page.selectAll": "Seleziona tutti i mostrati",
  "history.page.select": "Seleziona {name}",
  "history.page.markedByHand": "segnato come completato a mano",
  "history.page.notified": "{app} notificato",
  "history.page.retryRow": "Riprova {name}",
  "history.page.copyPathRow": "Copia il percorso di output di {name}",
  "history.page.moreActions": "Altre azioni per {name}",
  "history.page.keep": "Mantieni",
  "history.page.deleteAndRemove": "Elimina i file e rimuovi",
  "history.page.alsoDelete": "Elimina anche i file su disco",
  "history.page.alsoDelete.hint":
    "L’output pubblicato del job e la sua cartella dei file incompleti. Nient’altro viene toccato.",
  "history.page.markTitleOne":
    "Segnare questo job non riuscito come completato?",
  "history.page.markTitleMany":
    "Segnare {count} job non riusciti come completati?",
  "history.page.keepFailed": "Mantieni come non riuscito",
  "history.page.markJobs": "{count} job",
  "history.page.markBody":
    "Il job viene segnalato come completato all’app che l’ha aggiunto. I suoi file restano dove sono e nulla viene spostato o eliminato. Non viene eseguita alcuna notifica di completamento né azione di integrazione, perché il download non è terminato. La modifica è registrata nel registro di audit.",
  "history.page.range.today": "oggi",
  "history.page.range.lastDays": "gli ultimi {days} giorni",
  "history.page.range.span": "da {from} a {to}",
} satisfies Record<keyof typeof history, string>;
