import type { history } from "../en/history.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Probeer in plaats daarvan de download opnieuw, of voeg de link opnieuw toe.",
  "history.details.cannotRerunBody.remote":
    "{text} Probeer in plaats daarvan de download opnieuw, of voeg het bestand opnieuw toe.",
  "history.details.cannotRerunBody.torrent":
    "{text} Probeer in plaats daarvan de download opnieuw, of voeg de torrent opnieuw toe.",
  "history.details.droppedMirrors": "Uitgesloten mirrors",
  "history.details.retryHint.debrid":
    "Opnieuw proberen vraagt de bestanden opnieuw bij de dienst op en gaat verder met wat op schijf staat. ",
  "history.details.retryHint.http":
    "Opnieuw proberen downloadt het bestand opnieuw van zijn adres en gaat verder met wat op schijf staat als de server hervatten toestaat. ",
  "history.details.retryHint.remote":
    "Opnieuw proberen kopieert de bestanden opnieuw van de bron en gaat verder met wat op schijf staat. ",
  "history.details.retryHint.torrent":
    "Opnieuw proberen sluit weer aan bij de swarm en gaat verder met de stukken die op schijf nog gecontroleerd zijn. ",
  "history.details.seeding": "Seeden",
  "history.details.servedBy": "Gedownload van",
  "history.details.uploaded": "Geüpload",
  "history.failure.articles_missing": "Artikelen ontbreken op alle servers",
  "history.failure.failed.debrid": "De debrid-download is mislukt",
  "history.failure.failed.http": "De webdownload is mislukt",
  "history.failure.failed.remote": "De externe overdracht is mislukt",
  "history.failure.failed.torrent": "De torrentdownload is mislukt",
  "history.failure.fetch_failed.source": "De bron was niet bereikbaar",
  "history.failure.fetch_failed.torrent":
    "De torrent kon niet worden opgehaald",
  "history.failure.repair_insufficient": "Te weinig herstelgegevens",
  "history.failure.password_required": "Wachtwoord nodig",
  "history.failure.encrypted_no_password":
    "Geen enkel wachtwoord opent het archief",
  "history.failure.unwanted_extension": "Ongewenst bestand",
  "history.failure.no_space": "Schijfruimte op",
  "history.failure.fetch_failed": "De NZB kon niet worden opgehaald",
  "history.failure.verify_failed": "Controle mislukt",
  "history.failure.extract_failed": "Uitpakken mislukt",
  "history.failure.publish_failed": "De uitvoer kon niet worden gepubliceerd",
  "history.failure.interrupted": "Onderbroken",
  "history.failure.past_retention": "Ouder dan elke server bewaart",
  "history.failure.failed": "Mislukt",
  "history.data.loadError": "De geschiedenis kon niet worden geladen",
  "history.failure.verify_failed.http": "De controlesom komt niet overeen",
  "history.failure.verify_failed.torrent":
    "De stukken kwamen niet door de controle",
  "history.model.finished.today": "Vandaag {time}",
  "history.model.finished.yesterday": "Gisteren {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Bron bereiken",
  "history.model.stage.fetchTorrent": "Torrent ophalen",
  "history.model.stage.verifyChecksum": "Controlesom",
  "history.model.stage.verifyTorrent": "Stukken controleren",
  "history.model.took.hm": "{h} u {m} m",
  "history.model.took.ms": "{m} m {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} van {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "u",
  "history.model.stage.fetch": "NZB ophalen",
  "history.model.stage.download": "Downloaden",
  "history.model.stage.verify": "Controleren",
  "history.model.stage.repair": "Herstellen",
  "history.model.stage.extract": "Uitpakken",
  "history.model.stage.publish": "Publiceren",
  "history.model.outcome.completed": "Voltooid",
  "history.model.outcome.repaired": "Hersteld",
  "history.model.outcome.failed": "Mislukt",
  "history.model.outcome.cancelled": "Geannuleerd",
  "history.model.outputKept": "bestanden bewaard in incomplete",
  "history.retention.days": "{count, plural, one {# dag} other {# dagen}}",
  "history.retention.year": "1 jaar",
  "history.retention.forever": "Voor altijd",
  "history.retention.never": "Nooit",
  "history.retention.saved": "Bewaartermijn opgeslagen.",
  "history.retention.enterWhole": "Vul een geheel getal in, 0 of hoger.",
  "history.retention.title": "Bewaartermijn",
  "history.retention.description":
    "Regels in de geschiedenis worden verwijderd; bestanden op schijf blijven staan.",
  "history.retention.keepFor": "Geschiedenis bewaren gedurende",
  "history.retention.keepFor.hint": "Oudere regels worden 's nachts opgeruimd",
  "history.retention.keepAtMost": "Maximaal bewaren",
  "history.retention.keepAtMost.hint":
    "De grens die als eerste wordt bereikt; 0 bewaart elke regel",
  "history.retention.maxRows.aria": "Maximaal aantal regels",
  "history.retention.archiveAfter": "Archiveren na",
  "history.retention.archiveAfter.hint":
    "Afgeronde taken gaan naar het archief en verdwijnen uit de geschiedenis van de SABnzbd API",
  "history.retention.keepDeleted": "Verwijderde taken in het archief bewaren",
  "history.retention.keepDeleted.hint":
    "Aan: verwijderen via de SABnzbd API verplaatst afgeronde taken naar het archief. Uit: ze worden definitief verwijderd",
  "history.retention.keepFailed":
    "Mislukte taken bewaren tot ze zijn afgehandeld",
  "history.details.rerunStarted":
    "De nabewerking is opnieuw gestart vanaf de gedownloade bestanden. Volg het in de wachtrij.",
  "history.details.stageAttempt": "{stage} · poging {attempt} van {total}",
  "history.details.tookDownload": "{time} downloaden",
  "history.details.tookPostprocess": "{time} nabewerking",
  "history.details.jobId": "Taak-id",
  "history.details.stage": "Fase",
  "history.details.downloaded": "Gedownload",
  "history.details.keptFiles": "Bewaarde bestanden",
  "history.details.keptCount":
    "{count, plural, one {# bestand} other {# bestanden}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# bestand} other {# bestanden}} · {size} of meer",
  "history.details.size": "Grootte",
  "history.details.took": "Duur",
  "history.details.cost": "Kosten",
  "history.details.added": "Toegevoegd",
  "history.details.finished": "Afgerond",
  "history.details.archive": "Archief",
  "history.details.inArchive": "In het archief",
  "history.details.output": "Uitvoer",
  "history.details.addedBy": "Toegevoegd door",
  "history.details.addedByStatus": "{app} · status {status}",
  "history.details.failedAt": "Mislukt bij {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Bestanden verwijderen",
  "history.details.markCompleted": "Markeren als voltooid",
  "history.details.retryPostprocess": "Nabewerking opnieuw proberen",
  "history.details.retryDownload": "Download opnieuw proberen",
  "history.details.removeFromHistory": "Uit geschiedenis verwijderen",
  "history.details.noExplanation": "Voor deze taak is geen uitleg vastgelegd.",
  "history.details.shortBlocks":
    "Er ontbreken nog {count, plural, one {# par2-blok} other {# par2-blokken}}.",
  "history.details.markedTitle": "Handmatig als voltooid gemarkeerd",
  "history.details.markedBody":
    "Deze taak is mislukt en als voltooid gemarkeerd. De bestanden zijn blijven staan waar ze stonden en er is geen voltooiing gemeld.",
  "history.details.notImportedTitle": "Niet geïmporteerd",
  "history.details.notImportedBody":
    "Deze download is klaar en de map staat er nog: geen app heeft hem opgepikt. Controleer of de app die hem heeft toegevoegd {path} kan lezen. Heb je de bestanden niet nodig, gebruik dan hieronder Bestanden verwijderen; Gonzo verwijdert ze nooit uit zichzelf.",
  "history.details.cannotRerun": "Nabewerking kan niet opnieuw draaien",
  "history.details.cannotRerunBody":
    "{text} Probeer in plaats daarvan de download opnieuw, of voeg de NZB opnieuw toe.",
  "history.details.missingByServer": "Ontbrekend per server",
  "history.details.missingPercent": "{percent}% ontbreekt",
  "history.details.whatNext": "Wat er nu gebeurt",
  "history.details.appSeesFailure":
    "{app} ziet de mislukking bij de volgende peiling en kan op zoek naar een andere release. ",
  "history.details.retryReuses":
    "Opnieuw proberen hier gebruikt de al gedownloade {size} opnieuw.",
  "history.details.retryQueues":
    "Opnieuw proberen zet de taak opnieuw in de wachtrij; bewaarde bestanden van de mislukte poging worden opnieuw gebruikt.",
  "history.details.stageLogs": "Logboeken per fase",
  "history.details.noPostprocess":
    "Voor deze taak is geen nabewerking uitgevoerd.",
  "history.details.stageSummary": "{stage}, poging {attempt}: {result}",
  "history.details.stageOk": "geslaagd",
  "history.details.stageFailed": "mislukt",
  "history.details.stageUnfinished": "niet afgerond",
  "history.details.stageOutcome": "Uitkomst: {outcome}",
  "history.details.logAria": "Logboek van {stage}, poging {attempt}",
  "history.details.noOutput": "(geen uitvoer)",
  "history.details.stateChanges": "Statuswijzigingen",
  "history.details.start": "start",
  "history.page.tab.all": "Alles",
  "history.page.col.outcome": "Uitkomst",
  "history.page.col.size": "Grootte",
  "history.page.col.finished": "Afgerond",
  "history.page.col.took": "Duur",
  "history.page.col.output": "Uitvoer",
  "history.page.col.actions": "Acties",
  "history.page.retryPartial":
    "{failed} van {total} {total, plural, one {taak is} other {taken zijn}} niet opnieuw geprobeerd",
  "history.page.retried":
    "{count, plural, one {# taak} other {# taken}} opnieuw in de wachtrij gezet",
  "history.page.retriedBody": "Volg ze in de wachtrij.",
  "history.page.retryError": "Opnieuw proberen is niet gelukt",
  "history.page.markPartial":
    "{failed} van {total} {total, plural, one {taak is} other {taken zijn}} niet gemarkeerd",
  "history.page.marked":
    "{count, plural, one {# taak} other {# taken}} als voltooid gemarkeerd",
  "history.page.markedBody":
    "De bestanden zijn blijven staan waar ze stonden. Er is geen voltooiing gemeld.",
  "history.page.markError": "Markeren als voltooid is niet gelukt",
  "history.page.movePartial":
    "{failed} van {total} {total, plural, one {taak is} other {taken zijn}} niet verplaatst",
  "history.page.movedToArchive":
    "{count, plural, one {# taak} other {# taken}} naar het archief verplaatst",
  "history.page.movedBack":
    "{count, plural, one {# taak} other {# taken}} terug naar de geschiedenis verplaatst",
  "history.page.moveError": "Verplaatsen is niet gelukt",
  "history.page.removed":
    "{count, plural, one {# taak} other {# taken}} verwijderd uit {source, select, archive {het archief} other {de geschiedenis}}",
  "history.page.removeKept":
    "{count} bewaard omdat de bestanden niet verwijderd konden worden: {error}",
  "history.page.removeFilesDeleted":
    "Bestanden van {count, plural, one {# taak} other {# taken}} verwijderd.",
  "history.page.removeFilesKept": "Bestanden op schijf zijn ongemoeid gelaten.",
  "history.page.removeError": "Verwijderen is niet gelukt",
  "history.page.askRemoveOne":
    "Deze taak verwijderen uit {source, select, archive {het archief} other {de geschiedenis}}?",
  "history.page.askRemoveMany":
    "{count} taken verwijderen uit {source, select, archive {het archief} other {de geschiedenis}}?",
  "history.page.askRemoveManyText":
    "{count} taken worden verwijderd uit {source, select, archive {het archief} other {de geschiedenis}}.",
  "history.page.clearFailedTitle":
    "{count, plural, one {# mislukte taak} other {# mislukte taken}} uit de geschiedenis verwijderen?",
  "history.page.clearFailedText":
    "Elke mislukte taak in {range} wordt uit de geschiedenis verwijderd.",
  "history.page.clearFailedTextFiltered":
    "Elke mislukte taak in {range} die bij de zoekopdracht en categorie past, wordt uit de geschiedenis verwijderd.",
  "history.page.clearFailedTextProtocol":
    "Elke mislukte taak in {range} met het gekozen protocol, die bij een eventuele zoekopdracht en categorie past, wordt uit de geschiedenis verwijderd.",
  "history.page.pathCopied": "Uitvoerpad gekopieerd",
  "history.page.pathCopyFailed": "Het pad kon niet worden gekopieerd",
  "history.page.menu.openDetails": "Details openen",
  "history.page.menu.retryDownload": "Download opnieuw proberen",
  "history.page.menu.markCompleted": "Markeren als voltooid…",
  "history.page.menu.moveBack": "Terug naar geschiedenis verplaatsen",
  "history.page.menu.moveToArchive": "Naar archief verplaatsen",
  "history.page.menu.copyPath": "Uitvoerpad kopiëren",
  "history.page.menu.removeFromHistory": "Uit geschiedenis verwijderen…",
  "history.page.menu.deleteAndRemove": "Bestanden verwijderen en wissen…",
  "history.page.allCategories": "Alle categorieën",
  "history.page.import.aria": "Importstatus",
  "history.page.import.any": "Alle uitvoer",
  "history.page.import.notImported": "Niet geïmporteerd",
  "history.page.notImportedBadge": "Niet geïmporteerd · {size}",
  "history.page.notImportedHint":
    "Geen app heeft deze download opgepikt; de uitvoer staat nog in {path}",
  "history.page.anyReason": "Elke foutreden",
  "history.page.eyebrow": "Downloadclient",
  "history.page.title": "Geschiedenis",
  "history.page.subArchive":
    "{count, plural, one {# gearchiveerde taak} other {# gearchiveerde taken}} · niet in de geschiedenis van de SABnzbd API · uitvoer blijft op schijf staan",
  "history.page.subHistory":
    "{count, plural, one {# taak} other {# taken}} in {range} · uitvoer blijft op schijf staan als de geschiedenis wordt verwijderd",
  "history.page.loading": "Geschiedenis laden…",
  "history.page.view.aria": "Weergave",
  "history.page.view.archive": "Archief",
  "history.page.exportCsv": "CSV exporteren",
  "history.page.clearFailed": "Mislukte taken wissen",
  "history.page.archiveOffTitle": "Verwijderde taken worden niet gearchiveerd",
  "history.page.archiveOffBody":
    "Verwijderen via de SABnzbd API haalt taken definitief weg.",
  "history.page.archiveOffNoAge":
    " Er is ook geen archiefleeftijd ingesteld, dus alleen taken die je zelf hierheen verplaatst worden gearchiveerd.",
  "history.page.archiveOffAge":
    " Alleen taken die ouder zijn dan {days, plural, one {# dag} other {# dagen}}, of die je zelf hierheen verplaatst, komen in het archief.",
  "history.page.loadError": "De geschiedenis kon niet worden geladen",
  "history.page.success": "{rate}% geslaagd",
  "history.page.noFinished": "nog geen afgeronde downloads",
  "history.page.vsPrevious":
    "t.o.v. de vorige {days, plural, one {dag} other {# dagen}}",
  "history.page.inRange": "in deze periode",
  "history.page.median": "Mediane tijd tot klaar",
  "history.page.medianSub": "downloaden {download} · nabewerking {post}",
  "history.page.noCompleted": "geen voltooide taken",
  "history.page.delivered": "Geleverde data",
  "history.page.perDay": "{size} per dag",
  "history.page.completedJobs": "voltooide taken",
  "history.page.emptyArchiveTitle": "Het archief is leeg",
  "history.page.emptyTitle": "Er is nog niets afgerond",
  "history.page.emptyArchiveBody":
    "Afgeronde taken die ouder zijn dan de archiefleeftijd komen hier terecht. Stel de leeftijd in onder Archiveren na, of verplaats zelf een taak.",
  "history.page.emptyBody":
    "Afgeronde downloads, mislukkingen en annuleringen verschijnen hier.",
  "history.page.archivedJobs": "Gearchiveerde taken",
  "history.page.finishedJobs": "Afgeronde taken",
  "history.page.searchArchive": "Archief doorzoeken",
  "history.page.searchHistory": "Geschiedenis doorzoeken",
  "history.page.category.aria": "Categorie",
  "history.page.failureReason.aria": "Foutreden",
  "history.page.bulk.aria": "Acties voor de geselecteerde taken",
  "history.page.selected": "{count} geselecteerd",
  "history.page.onlyFailedRetry":
    "Alleen mislukte taken kunnen opnieuw worden geprobeerd",
  "history.page.retryCount": "{count} opnieuw proberen",
  "history.page.onlyFailedMark":
    "Alleen mislukte taken kunnen als voltooid worden gemarkeerd",
  "history.page.markCount": "{count} als voltooid markeren",
  "history.page.mark": "Als voltooid markeren",
  "history.page.removeFromArchive": "Uit archief verwijderen",
  "history.page.removeFromHistory": "Uit geschiedenis verwijderen",
  "history.page.deleteFiles": "Bestanden verwijderen",
  "history.page.noMatch": "Geen afgeronde taken voldoen aan deze filters.",
  "history.page.nothingArchived": "Er is niets gearchiveerd.",
  "history.page.nothingInRange": "In deze periode is niets afgerond.",
  "history.page.selectAll": "Alles op deze pagina selecteren",
  "history.page.select": "{name} selecteren",
  "history.page.markedByHand": "handmatig als voltooid gemarkeerd",
  "history.page.notified": "{app} op de hoogte gesteld",
  "history.page.retryRow": "{name} opnieuw proberen",
  "history.page.copyPathRow": "Uitvoerpad van {name} kopiëren",
  "history.page.moreActions": "Meer acties voor {name}",
  "history.page.keep": "Behouden",
  "history.page.deleteAndRemove": "Bestanden verwijderen en wissen",
  "history.page.alsoDelete": "Ook de bestanden op schijf verwijderen",
  "history.page.alsoDelete.hint":
    "De gepubliceerde uitvoer van de taak en de map met onvolledige bestanden. Verder wordt niets aangeraakt.",
  "history.page.markTitleOne": "Deze mislukte taak als voltooid markeren?",
  "history.page.markTitleMany": "{count} mislukte taken als voltooid markeren?",
  "history.page.keepFailed": "Als mislukt laten staan",
  "history.page.markJobs": "{count} taken",
  "history.page.markBody":
    "De taak wordt als voltooid gemeld aan de app die hem heeft toegevoegd. De bestanden blijven staan waar ze staan en er wordt niets verplaatst of verwijderd. Er wordt geen voltooiingsmelding verstuurd en er draait geen integratieactie, want de download is niet afgerond. De wijziging wordt vastgelegd in het auditlogboek.",
  "history.page.range.today": "vandaag",
  "history.page.range.lastDays": "de afgelopen {days} dagen",
  "history.page.range.span": "{from} tot {to}",
} satisfies Record<keyof typeof history, string>;
