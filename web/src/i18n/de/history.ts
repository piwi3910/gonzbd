import type { history } from "../en/history.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Wiederholen Sie stattdessen den Download oder fügen Sie den Link erneut hinzu.",
  "history.details.cannotRerunBody.remote":
    "{text} Wiederholen Sie stattdessen den Download oder fügen Sie die Datei erneut hinzu.",
  "history.details.cannotRerunBody.torrent":
    "{text} Wiederholen Sie stattdessen den Download oder fügen Sie den Torrent erneut hinzu.",
  "history.details.droppedMirrors": "Ausgeschiedene Spiegelserver",
  "history.details.retryHint.debrid":
    "Beim Wiederholen werden die Dateien erneut beim Dienst angefragt und dort fortgesetzt, wo die Platte steht. ",
  "history.details.retryHint.http":
    "Beim Wiederholen wird die Datei erneut von ihrer Adresse geladen und, wenn der Server das Fortsetzen erlaubt, dort weitergemacht, wo die Platte steht. ",
  "history.details.retryHint.remote":
    "Beim Wiederholen werden die Dateien erneut von der Quelle kopiert und dort fortgesetzt, wo die Platte steht. ",
  "history.details.retryHint.torrent":
    "Beim Wiederholen schließt sich der Download dem Schwarm erneut an und macht mit den Teilen weiter, die auf der Platte noch geprüft sind. ",
  "history.details.seeding": "Seeding",
  "history.details.servedBy": "Heruntergeladen von",
  "history.details.uploaded": "Hochgeladen",
  "history.failure.articles_missing": "Artikel fehlen auf jedem Server",
  "history.failure.failed.debrid": "Der Debrid-Download ist fehlgeschlagen",
  "history.failure.failed.http": "Der Web-Download ist fehlgeschlagen",
  "history.failure.failed.remote": "Die Remote-Übertragung ist fehlgeschlagen",
  "history.failure.failed.torrent": "Der Torrent-Download ist fehlgeschlagen",
  "history.failure.fetch_failed.source": "Die Quelle war nicht erreichbar",
  "history.failure.fetch_failed.torrent":
    "Der Torrent konnte nicht abgerufen werden",
  "history.failure.repair_insufficient": "Nicht genug Reparaturdaten",
  "history.failure.password_required": "Passwort erforderlich",
  "history.failure.encrypted_no_password": "Kein Passwort öffnet das Archiv",
  "history.failure.unwanted_extension": "Unerwünschte Datei",
  "history.failure.no_space": "Kein Speicherplatz mehr",
  "history.failure.fetch_failed": "Die NZB konnte nicht abgerufen werden",
  "history.failure.verify_failed": "Prüfung fehlgeschlagen",
  "history.failure.extract_failed": "Entpacken fehlgeschlagen",
  "history.failure.publish_failed":
    "Das Ergebnis konnte nicht veröffentlicht werden",
  "history.failure.interrupted": "Unterbrochen",
  "history.failure.past_retention": "Älter, als jeder Server speichert",
  "history.failure.failed": "Fehlgeschlagen",
  "history.data.loadError": "Der Verlauf konnte nicht geladen werden",
  "history.failure.verify_failed.http": "Die Prüfsumme stimmt nicht überein",
  "history.failure.verify_failed.torrent":
    "Die Teile haben die Prüfung nicht bestanden",
  "history.model.finished.today": "Heute {time}",
  "history.model.finished.yesterday": "Gestern {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Quelle erreichen",
  "history.model.stage.fetchTorrent": "Torrent abrufen",
  "history.model.stage.verifyChecksum": "Prüfsumme",
  "history.model.stage.verifyTorrent": "Teile prüfen",
  "history.model.took.hm": "{h} Std. {m} Min.",
  "history.model.took.ms": "{m} Min. {s} Sek.",
  "history.model.took.s": "{s} Sek.",
  "history.model.downloadedOf": "{done} von {total}",
  "history.model.unit.s": "Sek.",
  "history.model.unit.min": "Min.",
  "history.model.unit.h": "Std.",
  "history.model.stage.fetch": "NZB abrufen",
  "history.model.stage.download": "Download",
  "history.model.stage.verify": "Prüfen",
  "history.model.stage.repair": "Reparieren",
  "history.model.stage.extract": "Entpacken",
  "history.model.stage.publish": "Veröffentlichen",
  "history.model.outcome.completed": "Abgeschlossen",
  "history.model.outcome.repaired": "Repariert",
  "history.model.outcome.failed": "Fehlgeschlagen",
  "history.model.outcome.cancelled": "Abgebrochen",
  "history.model.outputKept": "Dateien in „Unvollständig“ behalten",
  "history.retention.days": "{count, plural, one {# Tag} other {# Tage}}",
  "history.retention.year": "1 Jahr",
  "history.retention.forever": "Für immer",
  "history.retention.never": "Nie",
  "history.retention.saved": "Aufbewahrung gespeichert.",
  "history.retention.enterWhole": "Geben Sie eine ganze Zahl ein, 0 oder mehr.",
  "history.retention.title": "Aufbewahrung",
  "history.retention.description":
    "Verlaufseinträge werden entfernt; Dateien auf dem Datenträger nicht.",
  "history.retention.keepFor": "Verlauf aufbewahren für",
  "history.retention.keepFor.hint": "Ältere Einträge werden nachts gelöscht",
  "history.retention.keepAtMost": "Höchstens behalten",
  "history.retention.keepAtMost.hint":
    "Es gilt das Limit, das zuerst erreicht wird; 0 behält jeden Eintrag",
  "history.retention.maxRows.aria": "Maximale Anzahl Einträge",
  "history.retention.archiveAfter": "Archivieren nach",
  "history.retention.archiveAfter.hint":
    "Abgeschlossene Aufträge wandern in die Archivansicht und aus dem Verlauf der SABnzbd-API",
  "history.retention.keepDeleted": "Gelöschte Aufträge im Archiv behalten",
  "history.retention.keepDeleted.hint":
    "An: Ein Löschen über die SABnzbd-API verschiebt abgeschlossene Aufträge ins Archiv. Aus: Es entfernt sie endgültig",
  "history.retention.keepFailed":
    "Fehlgeschlagene Aufträge behalten, bis sie bearbeitet sind",
  "history.details.rerunStarted":
    "Die Nachbearbeitung wurde mit den heruntergeladenen Dateien neu gestartet. Verfolgen Sie sie in der Warteschlange.",
  "history.details.stageAttempt": "{stage} · Versuch {attempt} von {total}",
  "history.details.tookDownload": "{time} Download",
  "history.details.tookPostprocess": "{time} Nachbearbeitung",
  "history.details.jobId": "Auftrags-ID",
  "history.details.stage": "Stufe",
  "history.details.downloaded": "Heruntergeladen",
  "history.details.keptFiles": "Behaltene Dateien",
  "history.details.keptCount":
    "{count, plural, one {# Datei} other {# Dateien}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# Datei} other {# Dateien}} · {size} oder mehr",
  "history.details.size": "Größe",
  "history.details.took": "Dauer",
  "history.details.cost": "Kosten",
  "history.details.added": "Hinzugefügt",
  "history.details.finished": "Beendet",
  "history.details.archive": "Archiv",
  "history.details.inArchive": "Im Archiv",
  "history.details.output": "Ausgabe",
  "history.details.addedBy": "Hinzugefügt von",
  "history.details.addedByStatus": "{app} · Status {status}",
  "history.details.failedAt": "Fehlgeschlagen bei {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Dateien löschen",
  "history.details.markCompleted": "Als abgeschlossen markieren",
  "history.details.retryPostprocess": "Nachbearbeitung wiederholen",
  "history.details.retryDownload": "Download wiederholen",
  "history.details.removeFromHistory": "Aus dem Verlauf entfernen",
  "history.details.noExplanation":
    "Für diesen Auftrag wurde keine Erklärung aufgezeichnet.",
  "history.details.shortBlocks":
    "Bei par2 {count, plural, one {fehlt noch # Block} other {fehlen noch # Blöcke}}.",
  "history.details.markedTitle": "Von Hand als abgeschlossen markiert",
  "history.details.markedBody":
    "Dieser Auftrag ist fehlgeschlagen und wurde als abgeschlossen markiert. Seine Dateien blieben, wo sie sind, und es wurde kein Abschluss gemeldet.",
  "history.details.notImportedTitle": "Nicht importiert",
  "history.details.notImportedBody":
    "Dieser Download ist fertig und sein Ordner ist noch vorhanden: Keine App hat ihn übernommen. Prüfen Sie, ob die App, die ihn hinzugefügt hat, {path} lesen kann. Wenn Sie die Dateien nicht brauchen, verwenden Sie unten „Dateien löschen“; Gonzo entfernt sie nie von selbst.",
  "history.details.cannotRerun":
    "Die Nachbearbeitung kann nicht erneut ausgeführt werden",
  "history.details.cannotRerunBody":
    "{text} Wiederholen Sie stattdessen den Download oder fügen Sie die NZB erneut hinzu.",
  "history.details.missingByServer": "Fehlend nach Server",
  "history.details.missingPercent": "{percent} % fehlen",
  "history.details.whatNext": "Wie es weitergeht",
  "history.details.appSeesFailure":
    "{app} sieht den Fehler bei der nächsten Abfrage und kann nach einem anderen Release suchen. ",
  "history.details.retryReuses":
    "Ein Wiederholen hier verwendet die bereits heruntergeladenen {size} erneut.",
  "history.details.retryQueues":
    "Ein Wiederholen hier stellt den Auftrag erneut in die Warteschlange; Dateien des fehlgeschlagenen Laufs werden weiterverwendet.",
  "history.details.stageLogs": "Stufenprotokolle",
  "history.details.noPostprocess":
    "Für diesen Auftrag lief keine Nachbearbeitung.",
  "history.details.stageSummary": "{stage}, Versuch {attempt}: {result}",
  "history.details.stageOk": "erfolgreich",
  "history.details.stageFailed": "fehlgeschlagen",
  "history.details.stageUnfinished": "nicht beendet",
  "history.details.stageOutcome": "Ergebnis: {outcome}",
  "history.details.logAria": "Protokoll von {stage}, Versuch {attempt}",
  "history.details.noOutput": "(keine Ausgabe)",
  "history.details.stateChanges": "Statusänderungen",
  "history.details.start": "Start",
  "history.page.tab.all": "Alle",
  "history.page.col.outcome": "Ergebnis",
  "history.page.col.size": "Größe",
  "history.page.col.finished": "Beendet",
  "history.page.col.took": "Dauer",
  "history.page.col.output": "Ausgabe",
  "history.page.col.actions": "Aktionen",
  "history.page.retryPartial":
    "{failed} von {total} {total, plural, one {Auftrag wurde} other {Aufträgen wurden}} nicht wiederholt",
  "history.page.retried":
    "{count, plural, one {# Auftrag} other {# Aufträge}} erneut eingereiht",
  "history.page.retriedBody": "Verfolgen Sie sie in der Warteschlange.",
  "history.page.retryError": "Wiederholen nicht möglich",
  "history.page.markPartial":
    "{failed} von {total} {total, plural, one {Auftrag wurde} other {Aufträgen wurden}} nicht markiert",
  "history.page.marked":
    "{count, plural, one {# Auftrag} other {# Aufträge}} als abgeschlossen markiert",
  "history.page.markedBody":
    "Die Dateien blieben, wo sie sind. Es wurde kein Abschluss gemeldet.",
  "history.page.markError": "Markieren als abgeschlossen nicht möglich",
  "history.page.movePartial":
    "{failed} von {total} {total, plural, one {Auftrag wurde} other {Aufträgen wurden}} nicht verschoben",
  "history.page.movedToArchive":
    "{count, plural, one {# Auftrag} other {# Aufträge}} ins Archiv verschoben",
  "history.page.movedBack":
    "{count, plural, one {# Auftrag} other {# Aufträge}} zurück in den Verlauf verschoben",
  "history.page.moveError": "Verschieben nicht möglich",
  "history.page.removed":
    "{count, plural, one {# Auftrag} other {# Aufträge}} aus {source, select, archive {dem Archiv} other {dem Verlauf}} entfernt",
  "history.page.removeKept":
    "{count} behalten, weil ihre Dateien nicht gelöscht werden konnten: {error}",
  "history.page.removeFilesDeleted":
    "Dateien von {count, plural, one {# Auftrag} other {# Aufträgen}} gelöscht.",
  "history.page.removeFilesKept":
    "Dateien auf dem Datenträger wurden nicht angetastet.",
  "history.page.removeError": "Entfernen nicht möglich",
  "history.page.askRemoveOne":
    "Diesen Auftrag aus {source, select, archive {dem Archiv} other {dem Verlauf}} entfernen?",
  "history.page.askRemoveMany":
    "{count} Aufträge aus {source, select, archive {dem Archiv} other {dem Verlauf}} entfernen?",
  "history.page.askRemoveManyText":
    "{count} Aufträge werden aus {source, select, archive {dem Archiv} other {dem Verlauf}} entfernt.",
  "history.page.clearFailedTitle":
    "{count, plural, one {# fehlgeschlagenen Auftrag} other {# fehlgeschlagene Aufträge}} aus dem Verlauf entfernen?",
  "history.page.clearFailedText":
    "Jeder fehlgeschlagene Auftrag von {range} wird aus dem Verlauf entfernt.",
  "history.page.clearFailedTextFiltered":
    "Jeder fehlgeschlagene Auftrag von {range}, der zu Suche und Kategorie passt, wird aus dem Verlauf entfernt.",
  "history.page.clearFailedTextProtocol":
    "Jeder fehlgeschlagene Auftrag von {range} mit dem gewählten Protokoll, der zu Suche und Kategorie passt (falls gesetzt), wird aus dem Verlauf entfernt.",
  "history.page.pathCopied": "Ausgabepfad kopiert",
  "history.page.pathCopyFailed": "Der Pfad konnte nicht kopiert werden",
  "history.page.menu.openDetails": "Details öffnen",
  "history.page.menu.retryDownload": "Download wiederholen",
  "history.page.menu.markCompleted": "Als abgeschlossen markieren…",
  "history.page.menu.moveBack": "Zurück in den Verlauf verschieben",
  "history.page.menu.moveToArchive": "Ins Archiv verschieben",
  "history.page.menu.copyPath": "Ausgabepfad kopieren",
  "history.page.menu.removeFromHistory": "Aus dem Verlauf entfernen…",
  "history.page.menu.deleteAndRemove": "Dateien löschen und entfernen…",
  "history.page.allCategories": "Alle Kategorien",
  "history.page.import.aria": "Importstatus",
  "history.page.import.any": "Jede Ausgabe",
  "history.page.import.notImported": "Nicht importiert",
  "history.page.notImportedBadge": "Nicht importiert · {size}",
  "history.page.notImportedHint":
    "Keine App hat diesen Download übernommen; seine Ausgabe liegt noch in {path}",
  "history.page.anyReason": "Jeder Fehlergrund",
  "history.page.eyebrow": "Download-Client",
  "history.page.title": "Verlauf",
  "history.page.subArchive":
    "{count, plural, one {# archivierter Auftrag} other {# archivierte Aufträge}} · nicht im Verlauf der SABnzbd-API · Ausgaben bleiben auf dem Datenträger",
  "history.page.subHistory":
    "{count, plural, one {# Auftrag} other {# Aufträge}} von {range} · Ausgaben bleiben auf dem Datenträger, wenn der Verlauf entfernt wird",
  "history.page.loading": "Der Verlauf wird geladen…",
  "history.page.view.aria": "Ansicht",
  "history.page.view.archive": "Archiv",
  "history.page.exportCsv": "CSV exportieren",
  "history.page.clearFailed": "Fehlgeschlagene entfernen",
  "history.page.archiveOffTitle":
    "Die Archivierung gelöschter Aufträge ist aus",
  "history.page.archiveOffBody":
    "Ein Löschen über die SABnzbd-API entfernt Aufträge endgültig.",
  "history.page.archiveOffNoAge":
    " Es ist auch kein Archivalter festgelegt, daher werden nur Aufträge archiviert, die Sie von Hand hierher verschieben.",
  "history.page.archiveOffAge":
    " Nur Aufträge, die älter als {days, plural, one {# Tag} other {# Tage}} sind oder von Hand hierher verschoben wurden, gelangen ins Archiv.",
  "history.page.loadError": "Der Verlauf konnte nicht geladen werden",
  "history.page.success": "{rate} % erfolgreich",
  "history.page.noFinished": "noch keine abgeschlossenen Downloads",
  "history.page.vsPrevious":
    "ggü. {days, plural, one {dem vorherigen Tag} other {den vorherigen # Tagen}}",
  "history.page.inRange": "in diesem Zeitraum",
  "history.page.median": "Mediane Zeit bis fertig",
  "history.page.medianSub": "Download {download} · Nachbearbeitung {post}",
  "history.page.noCompleted": "keine abgeschlossenen Aufträge",
  "history.page.delivered": "Gelieferte Daten",
  "history.page.perDay": "{size} pro Tag",
  "history.page.completedJobs": "abgeschlossene Aufträge",
  "history.page.emptyArchiveTitle": "Das Archiv ist leer",
  "history.page.emptyTitle": "Noch ist nichts abgeschlossen",
  "history.page.emptyArchiveBody":
    "Abgeschlossene Aufträge, die älter als das Archivalter sind, wandern hierher. Legen Sie das Alter unter „Archivieren nach“ fest oder verschieben Sie einen Auftrag von Hand.",
  "history.page.emptyBody":
    "Abgeschlossene Downloads, Fehler und Abbrüche erscheinen hier.",
  "history.page.archivedJobs": "Archivierte Aufträge",
  "history.page.finishedJobs": "Abgeschlossene Aufträge",
  "history.page.searchArchive": "Archiv durchsuchen",
  "history.page.searchHistory": "Verlauf durchsuchen",
  "history.page.category.aria": "Kategorie",
  "history.page.failureReason.aria": "Fehlergrund",
  "history.page.bulk.aria": "Aktionen für die ausgewählten Aufträge",
  "history.page.selected": "{count} ausgewählt",
  "history.page.onlyFailedRetry":
    "Nur fehlgeschlagene Aufträge können wiederholt werden",
  "history.page.retryCount": "{count} wiederholen",
  "history.page.onlyFailedMark":
    "Nur fehlgeschlagene Aufträge können als abgeschlossen markiert werden",
  "history.page.markCount": "{count} als abgeschlossen markieren",
  "history.page.mark": "Als abgeschlossen markieren",
  "history.page.removeFromArchive": "Aus dem Archiv entfernen",
  "history.page.removeFromHistory": "Aus dem Verlauf entfernen",
  "history.page.deleteFiles": "Dateien löschen",
  "history.page.noMatch":
    "Keine abgeschlossenen Aufträge entsprechen diesen Filtern.",
  "history.page.nothingArchived": "Nichts ist archiviert.",
  "history.page.nothingInRange":
    "In diesem Zeitraum wurde nichts abgeschlossen.",
  "history.page.selectAll": "Alle angezeigten auswählen",
  "history.page.select": "{name} auswählen",
  "history.page.markedByHand": "von Hand als abgeschlossen markiert",
  "history.page.notified": "{app} benachrichtigt",
  "history.page.retryRow": "{name} wiederholen",
  "history.page.copyPathRow": "Ausgabepfad von {name} kopieren",
  "history.page.moreActions": "Weitere Aktionen für {name}",
  "history.page.keep": "Behalten",
  "history.page.deleteAndRemove": "Dateien löschen und entfernen",
  "history.page.alsoDelete": "Auch die Dateien auf dem Datenträger löschen",
  "history.page.alsoDelete.hint":
    "Die veröffentlichte Ausgabe des Auftrags und sein Ordner für unvollständige Downloads. Sonst wird nichts angetastet.",
  "history.page.markTitleOne":
    "Diesen fehlgeschlagenen Auftrag als abgeschlossen markieren?",
  "history.page.markTitleMany":
    "{count} fehlgeschlagene Aufträge als abgeschlossen markieren?",
  "history.page.keepFailed": "Als fehlgeschlagen belassen",
  "history.page.markJobs": "{count} Aufträge",
  "history.page.markBody":
    "Der Auftrag wird der App, die ihn hinzugefügt hat, als abgeschlossen gemeldet. Seine Dateien bleiben, wo sie sind, und nichts wird verschoben oder gelöscht. Es läuft keine Abschlussbenachrichtigung und keine Integrationsaktion, da der Download nicht fertig wurde. Die Änderung wird im Audit-Protokoll festgehalten.",
  "history.page.range.today": "heute",
  "history.page.range.lastDays": "den letzten {days} Tagen",
  "history.page.range.span": "{from} bis {to}",
} satisfies Record<keyof typeof history, string>;
