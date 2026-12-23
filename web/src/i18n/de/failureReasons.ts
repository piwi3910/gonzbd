import type { failureReasons } from "../en/failureReasons.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deFailureReasons = {
  "history.reason.intake.fetch_failed":
    "Die NZB konnte nicht von ihrer URL abgerufen werden.",
  "history.reason.intake.nzb_invalid":
    "Die NZB ist ungültig oder verwendet etwas, das gonzbd nicht unterstützt.",
  "history.reason.intake.nzb_empty": "Die NZB enthält keine Dateien.",
  "history.reason.intake.nzb_too_large":
    "Die NZB ist größer als das Größenlimit.",
  "history.reason.intake.duplicate":
    "Ein Download mit demselben Inhalt oder Namen existiert bereits: {original}.",
  "history.reason.download.articles_missing":
    "{missing} von {total} Artikeln fehlen auf jedem Server, und keine Wiederherstellungsdaten decken sie ab.",
  "history.reason.download.health_check":
    "Die Zustandsprüfung vor dem Download fand nur etwa {percent} % der Artikel auf den Servern.",
  "history.reason.download.cannot_complete":
    "{missing} von {total} Artikeln fehlen auf jedem Server, daher kann der Auftrag nicht abgeschlossen werden und wurde vorzeitig gestoppt.",
  "history.reason.download.nzb_gaps":
    "In der NZB fehlen Artikel oder Dateien sind kürzer als angegeben, die Ausgabe hätte also Lücken.",
  "history.reason.download.past_retention":
    "Der Release ist älter als die Retention jedes Servers.",
  "history.reason.download.server_auth":
    "Ein Server hat die Anmeldung abgelehnt, daher konnten Artikel nicht abgerufen werden: {servers}.",
  "history.reason.download.servers_unavailable":
    "Server waren nicht erreichbar, daher konnten Artikel nicht abgerufen werden: {servers}.",
  "history.reason.download.disk_full":
    "Der Datenträger ist voll oder beim Herunterladen nicht beschreibbar.",
  "history.reason.download.failed":
    "Der Download wurde mit einem Fehler beendet.",
  "history.reason.download.checksum_mismatch":
    "Die heruntergeladene Datei stimmt nicht mit ihrer Prüfsumme überein, daher wurde nichts veröffentlicht.",
  "history.reason.verify.failed":
    "Das Prüfen der heruntergeladenen Dateien ist fehlgeschlagen.",
  "history.reason.repair.insufficient":
    "{bad} Blöcke sind beschädigt oder fehlen, aber es gibt nur {available} Wiederherstellungsblöcke.",
  "history.reason.repair.failed": "Die PAR2-Reparatur ist fehlgeschlagen.",
  "history.reason.repair.par2_invalid":
    "Die PAR2-Dateien sind ungültig, daher können die Dateien nicht geprüft oder repariert werden.",
  "history.reason.unpack.password_wrong": "Das Archivpasswort ist falsch.",
  "history.reason.unpack.password_missing": "Das Archiv benötigt ein Passwort.",
  "history.reason.unpack.encrypted":
    "Das Archiv ist verschlüsselt und kein bekanntes Passwort öffnet es.",
  "history.reason.unpack.crc": "Das Archiv ist beschädigt (Prüfsummenfehler).",
  "history.reason.unpack.volume_missing": "Ein Teil des Archivs fehlt: {name}.",
  "history.reason.unpack.unsupported":
    "Das Archivformat oder die Methode wird nicht unterstützt.",
  "history.reason.unpack.limit":
    "Das Archiv ist größer, als die Entpack-Limits erlauben.",
  "history.reason.unpack.no_files": "Die Archive enthalten keine Dateien.",
  "history.reason.unpack.disk_full":
    "Der Datenträger ist voll oder beim Entpacken nicht beschreibbar.",
  "history.reason.unpack.unwanted_extension":
    "Es wurde eine Datei mit unerwünschter Endung gefunden.",
  "history.reason.unpack.failed": "Das Entpacken ist fehlgeschlagen.",
  "history.reason.publish.nothing": "Es gibt nichts zu veröffentlichen.",
  "history.reason.publish.plugin_refused":
    "Ein Plugin hat den Auftrag vor der Veröffentlichung abgelehnt.",
  "history.reason.publish.plugin_emptied":
    "Ein Plugin hat alle Dateien entfernt, daher bleibt nichts zu veröffentlichen.",
  "history.reason.publish.sorter_failed":
    "Ein Sortierer konnte das Ergebnis nicht einsortieren.",
  "history.reason.publish.disk_full":
    "Der Datenträger ist voll oder beim Veröffentlichen nicht beschreibbar.",
  "history.reason.publish.failed":
    "Das Ergebnis konnte nicht veröffentlicht werden.",
  "history.reason.plugin.job_failed":
    "Ein Plugin hat den Auftrag fehlschlagen lassen.",
  "history.reason.system.interrupted":
    "gonzbd wurde beendet oder neu gestartet, während der Auftrag lief.",
  "history.reason.system.unknown": "Der Auftrag ist fehlgeschlagen.",
  "history.reason.user.cancelled": "Vom Benutzer abgebrochen.",
} satisfies Record<keyof typeof failureReasons, string>;
