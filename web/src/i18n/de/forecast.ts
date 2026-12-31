import type { forecast } from "../en/forecast.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deForecast = {
  "forecast.class.likely": "Wird voraussichtlich fertig",
  "forecast.class.doubtful": "Fraglich",
  "forecast.class.unlikely": "Wird voraussichtlich nicht fertig",
  "forecast.class.unknown": "Keine Prognose",
  "forecast.classShort.likely": "Wahrscheinlich",
  "forecast.classShort.doubtful": "Fraglich",
  "forecast.classShort.unlikely": "Unwahrscheinlich",
  "forecast.classShort.unknown": "Unbekannt",
  "forecast.reason.sample_missing":
    "{missing} von {sampled} geprüften Artikeln fehlen auf allen Servern",
  "forecast.reason.sample_complete":
    "Alle {sampled} geprüften Artikel sind auf einem Server vorhanden",
  "forecast.reason.sample_unavailable":
    "Zu dieser NZB konnte im Moment kein Server befragt werden",
  "forecast.reason.not_sampled":
    "Nicht geprüft: Kein Server wurde zu dieser NZB befragt, die Prognose stützt sich auf ihr Alter, ihre PAR2-Blöcke und die Messwerte Ihrer Server",
  "forecast.reason.par2_short":
    "PAR2 deckt {coverage_pct} % ab, aber {missing_pct} % scheinen zu fehlen",
  "forecast.reason.par2_covers":
    "PAR2 deckt {coverage_pct} % ab und {missing_pct} % scheinen zu fehlen",
  "forecast.reason.par2_none": "Keine PAR2-Wiederherstellungsdaten",
  "forecast.reason.par2_unknown":
    "PAR2-Wiederherstellungsdaten sind vorhanden, ihre Größe ist aber noch nicht bekannt",
  "forecast.reason.age_rate":
    "Vor {age} gepostet; Ihre Server haben in diesem Alter {rate_pct} % Erfolg",
  "forecast.reason.age_old":
    "Vor {age} gepostet; für dieses Alter wird noch keine Erfolgsquote gemessen",
  "forecast.reason.no_evidence":
    "Es gibt noch keine Grundlage für eine Prognose",
  "forecast.age.days": "{count, plural, one {# Tag} other {# Tagen}}",
  "forecast.age.months": "{count, plural, one {# Monat} other {# Monaten}}",
  "forecast.age.years": "{count, plural, one {# Jahr} other {# Jahren}}",
  "forecast.reasons.aria": "Gründe für die Prognose von {name}",
  "forecast.note":
    "Eine Vorhersage aus einer kleinen Stichprobe von Artikeln, kein Versprechen.",
  "forecast.queue.label": "Abschlussprognose: {class}. {reason}",
  "forecast.card.title": "Abschlussprognose",
  "forecast.card.sub":
    "Beim Hinzufügen des Auftrags aus einer Stichprobe seiner Artikel erstellt.",
  "forecast.card.outcome": "Was geschah: {what}",
  "forecast.outcome.completed": "der Auftrag wurde abgeschlossen",
  "forecast.outcome.failed": "der Auftrag ist fehlgeschlagen",
  "forecast.outcome.cancelled": "der Auftrag wurde abgebrochen",
  "forecast.stats.title": "Genauigkeit der Prognosen",
  "forecast.stats.sub":
    "Wie die Abschlussprognosen mit dem tatsächlichen Ergebnis übereinstimmten, für Aufträge, die in diesem Zeitraum hinzugefügt wurden",
  "forecast.stats.col.forecast": "Prognose",
  "forecast.stats.col.completed": "Abgeschlossen",
  "forecast.stats.col.failed": "Fehlgeschlagen",
  "forecast.stats.col.cancelled": "Abgebrochen",
  "forecast.stats.col.pending": "Nicht beendet",
  "forecast.stats.likelyCompleted":
    "{pct} der als wahrscheinlich eingestuften Aufträge wurden abgeschlossen ({done} von {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} der als unwahrscheinlich eingestuften Aufträge sind fehlgeschlagen ({done} von {total}).",
  "forecast.stats.noneEnded":
    "In diesem Zeitraum wurde noch keine Prognose mit einem Ergebnis verglichen.",
  "forecast.stats.overTime": "Im Zeitverlauf",
  "forecast.stats.legend.likely":
    "Wahrscheinliche Aufträge, die abgeschlossen wurden",
  "forecast.stats.legend.unlikely":
    "Unwahrscheinliche Aufträge, die fehlgeschlagen sind",
  "forecast.stats.chartAria":
    "Anteil der wahrscheinlichen Aufträge, die abgeschlossen wurden, und der unwahrscheinlichen, die fehlgeschlagen sind, pro Tag",
  "forecast.stats.table": "Prognose und Ergebnis",
  "forecast.band.lt_1d": "<1 Tag",
  "forecast.band.lt_7d": "<1 Woche",
  "forecast.band.lt_30d": "<1 Monat",
  "forecast.band.lt_1y": "<1 Jahr",
  "forecast.band.lt_3y": "<3 Jahre",
  "forecast.band.older": "Älter",
  "forecast.providers.title": "Beitrag der Provider",
  "forecast.providers.sub":
    "Erfolg nach Alter des Artikels und die Artikel, die nur der jeweilige Server geliefert hat",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Exklusiv",
  "forecast.providers.col.backup": "Als Backup befragt",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} exklusiv",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "Fallback",
  "forecast.providers.off": "aus",
  "forecast.providers.removed": "entfernt",
  "forecast.providers.empty": "In diesem Zeitraum wurde noch nichts gemessen.",
  "forecast.providers.footnote":
    "Erfolg ist die Zahl der Artikel, die ein Server hatte, im Verhältnis zu den Artikeln, die er hatte oder nicht hatte, als er als Erster gefragt wurde; ein Timeout oder eine abgebrochene Verbindung wird ihm nicht angelastet. Exklusive Artikel sind die, die ein Server lieferte, nachdem ein anderer Server sie nicht liefern konnte; ein Server, der zuerst gefragt wird und alles hat, zeigt daher keine.",
  "forecast.providers.table":
    "Provider-Erfolg und exklusiver Beitrag nach Artikelalter",
  "forecast.providers.drop.title": "{name} trägt in diesem Zeitraum wenig bei",
  "forecast.providers.drop.body":
    "{unique} von {articles} Artikeln ({share}) kamen nur von diesem Server, und er wurde {lookups}-mal als Backup befragt. Das ist ein Vorschlag aus diesen Zahlen, kein Urteil: Er schützt vielleicht trotzdem Artikel, die in diesem Zeitraum nicht aufgetaucht sind. Wenn er Geld kostet, sollten Sie überlegen, ob Sie ihn behalten.",
  "forecast.providers.drop.rule":
    "Ein Vorschlag erscheint für einen aktivierten Server, der mindestens {lookups}-mal als Backup befragt wurde, wenn die Server zusammen mindestens {articles} Artikel geliefert haben und er allein weniger als {share} davon geliefert hat.",
  "forecast.ranking.title": "Server nach Erfolg einstufen",
  "forecast.ranking.help":
    "Ordnet Server mit gleicher Priorität und Rolle danach, wie oft sie den Artikel hatten, bezogen auf das Alter des Artikels. Ein Server wechselt nie über eine Prioritätsstufe oder eine Rolle hinweg; die eingestellte Reihenfolge entscheidet bei Gleichstand und gilt, bis genug gemessen wurde. Die Reihenfolge ist nur eine Präferenz: Ein Artikel geht an den bestplatzierten Server mit einer freien Verbindung und sofort an den nächsten, wenn der beste keine hat; so bleibt jede Verbindung in Gebrauch und die Gesamtgeschwindigkeit sinkt nicht.",
  "forecast.ranking.switch":
    "Server gleicher Priorität nach gemessenem Erfolg einstufen",
  "forecast.ranking.evidence":
    "Ein Server braucht {min} Abfragen in einer Altersgruppe, bevor er dort verglichen wird.",
  "forecast.ranking.error": "Die Einstufung konnte nicht geändert werden",
} satisfies Record<keyof typeof forecast, string>;
