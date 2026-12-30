import type { statistics } from "../en/statistics.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deStatistics = {
  "statistics.model.days": "{count, plural, one {# Tag} other {# Tage}}",
  "statistics.model.overHours": ">{n} Std.",
  "statistics.model.hoursRange": "{from}–{to} Std.",
  "statistics.model.other": "Sonstige",
  "statistics.reason.missing_articles": "Zu viele fehlende Artikel",
  "statistics.reason.password": "Archivpasswort falsch oder fehlt",
  "statistics.reason.nzb_fetch": "NZB-Abruf fehlgeschlagen",
  "statistics.reason.no_space": "Kein Speicherplatz mehr",
  "statistics.reason.repair_failed": "Reparatur fehlgeschlagen",
  "statistics.reason.extract_failed": "Entpacken fehlgeschlagen",
  "statistics.reason.interrupted": "Durch einen Neustart unterbrochen",
  "statistics.reason.cancelled": "Abgebrochen",
  "statistics.reason.other": "Sonstige Gründe",
  "statistics.hooks.loadError": "Die Statistiken konnten nicht geladen werden",
  "statistics.page.eyebrow": "Einblicke",
  "statistics.page.title": "Statistiken",
  "statistics.page.sub":
    "Was Gonzo für Sie getan hat, gemessen aus Auftragsdaten und Serverzählern",
  "statistics.page.range.aria": "Zeitraum",
  "statistics.page.range.all": "Alle",
  "statistics.page.export": "Exportieren",
  "statistics.page.loadError": "Die Statistiken konnten nicht geladen werden",
  "statistics.page.loading": "Statistiken werden geladen…",
  "statistics.cards.downloaded": "Heruntergeladen",
  "statistics.cards.fromCounters": "aus den Zählern der Server",
  "statistics.cards.vsPrevious": "ggü. {span} davor",
  "statistics.cards.jobsFinished": "Abgeschlossene Aufträge",
  "statistics.cards.noneInRange": "keine in diesem Zeitraum",
  "statistics.cards.succeeded": "{rate} erfolgreich",
  "statistics.cards.succeededRecovered":
    "{rate} erfolgreich, {recovered} in einem anderen Protokoll wiederhergestellt",
  "statistics.cards.avgSpeed": "Durchschnittsgeschwindigkeit",
  "statistics.cards.noSamples": "noch keine Downloads gemessen",
  "statistics.cards.whileDownloading": "während des Herunterladens",
  "statistics.cards.savedByRepair": "Durch Reparatur gerettet",
  "statistics.cards.jobsUnit": "Aufträge",
  "statistics.cards.wouldHaveFailed": "wären ohne par2 fehlgeschlagen",
  "statistics.cards.fallbackUsed": "Fallback genutzt",
  "statistics.cards.noArticles": "noch keine Artikel gezählt",
  "statistics.cards.fallbackShare": "der Artikel, {size} von Fallback-Servern",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (Woche): {size}",
  "statistics.volume.title": "Tägliches Volumen",
  "statistics.volume.sub":
    "Volumen pro {per, select, day {Tag} week {Woche} other {Monat}}, nach {by, select, server {Server} protocol {Protokoll} other {Kategorie}}",
  "statistics.volume.server": "Server",
  "statistics.volume.category": "Kategorie",
  "statistics.volume.protocol": "Protokoll",
  "statistics.volume.splitAria": "Volumen aufteilen nach",
  "statistics.volume.loadingSplit": "Die Aufteilung wird geladen…",
  "statistics.volume.empty": "In diesem Zeitraum wurde nichts heruntergeladen.",
  "statistics.volume.aria":
    "Volumen pro {per, select, day {Tag} week {Woche} other {Monat}} nach {by, select, server {Server} protocol {Protokoll} other {Kategorie}}, {series}",
  "statistics.missing.title": "Fehlende Artikel nach Server",
  "statistics.missing.sub": "% der angefragten Artikel, täglich",
  "statistics.missing.aria":
    "Anteil der angefragten Artikel, die als fehlend gemeldet wurden, nach Server",
  "statistics.missing.empty":
    "In diesem Zeitraum wurden noch keine Artikelergebnisse gezählt.",
  "statistics.protocol.col.protocol": "Protokoll",
  "statistics.protocol.title": "Nach Protokoll",
  "statistics.protocol.name.nzb": "Usenet",
  "statistics.protocol.name.http": "HTTP",
  "statistics.protocol.name.torrent": "BitTorrent",
  "statistics.protocol.name.remote": "Remote-Dateien",
  "statistics.protocol.name.debrid": "Debrid",
  "statistics.category.title": "Nach Kategorie",
  "statistics.category.col.category": "Kategorie",
  "statistics.category.col.share": "Anteil der Bytes",
  "statistics.category.col.volume": "Volumen",
  "statistics.category.col.jobs": "Aufträge",
  "statistics.category.col.success": "Erfolg",
  "statistics.category.empty":
    "In diesem Zeitraum wurde kein Auftrag abgeschlossen.",
  "statistics.heat.title": "Wann Downloads laufen",
  "statistics.heat.sub":
    "Durchschnittsgeschwindigkeit nach Tageszeit und Wochentag",
  "statistics.heat.empty":
    "Keine Geschwindigkeitsmessungen in diesem Zeitraum. Sie werden erfasst, solange Downloads laufen.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "inaktiv",
  "statistics.heat.aria":
    "Durchschnittsgeschwindigkeit nach Wochentag und Stunde",
  "statistics.heat.ariaOverall":
    "Durchschnittsgeschwindigkeit nach Wochentag und Stunde, insgesamt {speed}",
  "statistics.duration.title": "Zeit bis zur Fertigstellung",
  "statistics.duration.sub":
    "Aufträge nach Gesamtminuten von der Warteschlange bis zur Ausgabe",
  "statistics.duration.empty":
    "In diesem Zeitraum wurde kein Auftrag abgeschlossen.",
  "statistics.duration.aria":
    "Abgeschlossene Aufträge nach Minuten von der Warteschlange bis zur Ausgabe",
  "statistics.failure.title": "Warum Aufträge fehlgeschlagen sind",
  "statistics.failure.sub":
    "{count, plural, one {# Fehlschlag} other {# Fehlschläge}} im Zeitraum",
  "statistics.failure.empty":
    "In diesem Zeitraum ist kein Auftrag fehlgeschlagen oder abgebrochen worden.",
  "statistics.quota.title": "Kontingentprognose",
  "statistics.quota.sub": "{name} bei seiner Rate der letzten 7 Tage",
  "statistics.quota.subNone": "Server mit einem Kontingent",
  "statistics.quota.empty":
    "Kein Server hat ein Kontingent. Legen Sie bei einem Server eines fest, um zu sehen, wann es aufgebraucht ist.",
  "statistics.quota.used": "{used} von {total} verbraucht",
  "statistics.quota.noTraffic":
    "Kein Datenverkehr in den letzten 7 Tagen, daher gibt es nichts zu prognostizieren.",
  "statistics.quota.lasts":
    "Bei {rate} pro Tag reicht das Kontingent etwa {days}, bis ungefähr {date}.",
  "statistics.quota.days": "{count, plural, one {# Tag} other {# Tage}}",
  "statistics.quota.priced": "Fallback-Kosten in diesem Monat: {amount}.",
  "statistics.quota.pricedTop":
    "Fallback-Kosten in diesem Monat: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "teuerster Auftrag",
  "statistics.quota.blockTip": "Geringerer Blockverbrauch",
  "statistics.quota.noCost": "Noch keine Kosten",
  "statistics.quota.noCostBody":
    "Gonzo zeichnet täglich die von jedem Server gelieferten Bytes auf, daher erscheinen die Kosten hier, sobald ein Server einen Preis hat.",
  "statistics.users.title": "Nutzung pro Benutzer",
  "statistics.users.col.user": "Benutzer",
  "statistics.users.col.bytes": "Heruntergeladen",
  "statistics.users.col.allowance": "Kontingent",
  "statistics.users.col.completed": "Abgeschlossen",
  "statistics.users.col.failed": "Fehlgeschlagen",
  "statistics.users.system": "System",
  "statistics.users.none": "Keine",
  "statistics.users.empty": "Keine Downloads in diesem Zeitraum",
} satisfies Record<keyof typeof statistics, string>;
