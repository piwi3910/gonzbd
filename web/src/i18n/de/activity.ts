import type { activity } from "../en/activity.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deActivity = {
  "activity.hooks.loadFailed":
    "Das Aktivitätsprotokoll konnte nicht geladen werden",
  "activity.hooks.markFailed":
    "Die Einträge konnten nicht als gelesen markiert werden",
  "activity.hooks.logFailed": "Das Protokoll konnte nicht geladen werden",
  "activity.hooks.levelFailed":
    "Die Protokollstufe konnte nicht geändert werden",
  "activity.retry.added":
    "{name} ist fehlgeschlagen; ein anderes Release wurde als {to} hinzugefügt",
  "activity.retry.none":
    "{name} ist fehlgeschlagen; es wurde kein anderes Release hinzugefügt",
  "activity.retry.openNew": "Den neuen Auftrag öffnen",
  "activity.retry.reason.no_indexers":
    "Es ist kein Indexer zum Suchen eingerichtet",
  "activity.retry.reason.indexers_failed": "Kein Indexer hat geantwortet",
  "activity.retry.reason.no_results": "Die Indexer haben nichts gefunden",
  "activity.retry.reason.no_match": "Kein Ergebnis war dasselbe Release",
  "activity.retry.reason.search_failed": "Die Suche ist fehlgeschlagen",
  "activity.retry.reason.result_expired":
    "Das Ergebnis ist abgelaufen, bevor es hinzugefügt werden konnte",
  "activity.retry.reason.torrents_off": "BitTorrent ist hier nicht aktiviert",
  "activity.retry.reason.fetch_failed":
    "Der Torrent konnte nicht abgerufen werden",
  "activity.retry.reason.duplicate": "Dieses Release ist bereits ein Auftrag",
  "activity.retry.reason.route_refused":
    "Die Weiterleitung der Kategorie hat den Torrent abgelehnt",
  "activity.retry.reason.add_refused":
    "Gonzo hat das Hinzufügen des Releases abgelehnt",
  "activity.retry.reason.add_failed":
    "Das Hinzufügen des Releases ist fehlgeschlagen",
  "activity.retry.reason.interrupted": "Gonzo wurde während der Suche beendet",
  "activity.retry.reason.shutting_down": "Gonzo wurde heruntergefahren",
  "activity.retry.reason.protocol_tried":
    "Dieses Release wurde in diesem Protokoll bereits versucht",
  "activity.source.all": "Alle Quellen",
  "activity.source.job": "Auftrag",
  "activity.source.server": "Server",
  "activity.source.storage": "Speicher",
  "activity.source.scheduler": "Zeitplaner",
  "activity.source.settings": "Einstellungen",
  "activity.source.audit": "Audit",
  "activity.source.notification": "Benachrichtigung",
  "activity.source.queue": "Warteschlange",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Sicherung",
  "activity.source.plugin": "Plugin",
  "activity.day.today": "Heute · {date}",
  "activity.day.yesterday": "Gestern · {date}",
  "activity.event.jobAdded": "Auftrag hinzugefügt",
  "activity.event.jobFailed": "Auftrag fehlgeschlagen",
  "activity.event.jobNotImported": "Ergebnis nicht importiert",
  "activity.event.jobHeld": "Auftrag angehalten",
  "activity.event.jobCompleted": "Auftrag abgeschlossen",
  "activity.event.diskLow": "Speicherplatz unter dem Grenzwert",
  "activity.event.serverDown": "Server nicht erreichbar",
  "activity.event.quotaLow": "Server-Kontingent",
  "activity.event.queueFinished": "Warteschlange abgearbeitet",
  "activity.event.queuePaused": "Warteschlange pausiert",
  "activity.event.queueResumed": "Warteschlange fortgesetzt",
  "activity.event.updateAvailable": "Update verfügbar",
  "activity.event.backupUploadFailed": "Upload der Sicherung fehlgeschlagen",
  "activity.group.chat": "Chat",
  "activity.group.push": "Push",
  "activity.group.email": "E-Mail",
  "activity.group.homeMedia": "Smart Home und Medien",
  "activity.group.other": "Sonstige",
  "activity.channel.email": "E-Mail (SMTP)",
  "activity.channel.ntfy": "Topic {topic} auf {host}",
  "activity.channel.webhookSigned":
    "JSON per POST an eine beliebige URL, signiert mit HMAC-SHA256",
  "activity.channel.webhook": "JSON per POST an eine beliebige URL",
  "activity.channel.email.summary": "SMTP über {host}, an {to}",
  "activity.channel.apprise": "POST an einen Apprise-API-Endpunkt",
  "activity.row.markRead.aria": "Als gelesen markieren: {title}",
  "activity.tabs.all": "Alle",
  "activity.tabs.unread": "Ungelesen",
  "activity.tabs.warnings": "Warnungen",
  "activity.tabs.errors": "Fehler",
  "activity.tabs.audit": "Audit",
  "activity.page.eyebrow": "System",
  "activity.page.title": "Aktivitätsprotokoll",
  "activity.page.sub":
    "Alles, was Gonzo getan hat und was mit Gonzo getan wurde, neueste zuerst. Geheimnisse sind geschwärzt",
  "activity.page.follow": "Live verfolgen",
  "activity.page.markAllRead": "Alle als gelesen markieren",
  "activity.page.export": "Exportieren",
  "activity.list.aria": "Aktivität",
  "activity.list.loading": "Das Aktivitätsprotokoll wird geladen",
  "activity.list.loadEarlier": "Frühere Ereignisse laden",
  "activity.filters.search": "Ereignisse durchsuchen",
  "activity.filters.source": "Quelle",
  "activity.empty.title": "Es ist noch nichts passiert",
  "activity.empty.noMatch": "Keine passenden Einträge",
  "activity.empty.body":
    "Abgeschlossene Aufträge, ausgefallene Server, Einstellungsänderungen und Anmeldungen erscheinen hier.",
  "activity.empty.noMatchBody":
    "Ändern Sie den Tab, die Quelle oder die Suche, um mehr zu sehen.",
  "activity.logs.title": "Rohprotokolle",
  "activity.logs.sub": "Strukturiertes JSON, geschwärzt",
  "activity.logs.level": "Stufe",
  "activity.logs.empty": "Noch keine Protokollzeilen auf dieser Stufe.",
  "activity.logs.debugHint":
    "Debug-Zeilen werden nur gespeichert, solange die Debug-Protokollierung läuft.",
  "activity.logs.download": "Protokolle herunterladen",
  "activity.logs.debugUntil": "Debug bis {time} · Stopp",
  "activity.logs.debug15": "Debug für 15 Min.",
  "activity.bell.label": "Benachrichtigungen",
  "activity.bell.labelUnread": "Benachrichtigungen, {count} ungelesen",
  "activity.bell.panel.aria": "Letzte Aktivität",
  "activity.bell.empty": "Noch nichts.",
  "activity.bell.list.aria": "Letzte Einträge",
  "activity.bell.open": "Aktivitätsprotokoll öffnen",
  "activity.bell.view": "Aktivität anzeigen",
  "activity.event.debridPremium": "Debrid-Premium läuft aus",
  "activity.event.seedingGoal": "Seeding-Ziel erreicht",
  "activity.event.killSwitch": "Torrent-Kill-Switch",
  "activity.coded.seedingGoal.title": "{name} hat sein Seeding-Ziel erreicht",
  "activity.coded.seedingGoal.ratio": "Verhältnis {ratio} erreicht.",
  "activity.coded.seedingGoal.time": "{minutes} Min. geseedet.",
  "activity.coded.killSwitch.down":
    "Torrent-Netzwerk ausgefallen: Torrents sind pausiert",
  "activity.coded.killSwitch.up":
    "Torrent-Netzwerk ist wieder da: Torrents laufen weiter",
  "activity.coded.killSwitch.reason.noInterface":
    "Es ist keine Netzwerkschnittstelle gewählt.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "Die Netzwerkschnittstellen können nicht aufgelistet werden.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "Schnittstelle {interface} ist ausgefallen.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "Schnittstelle {interface} hat keine Adresse.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "Schnittstelle {interface} existiert nicht.",
  "activity.coded.killSwitch.reason.noProxy":
    "Es ist kein SOCKS5-Proxy gesetzt.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "Die Adresse des SOCKS5-Proxys ist ungültig.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "Der SOCKS5-Proxy antwortet nicht.",
  "activity.coded.killSwitch.reason.unknown":
    "Der Netzwerkpfad ist nicht nutzbar.",
  "activity.coded.debridPremium.ending":
    "{name}: Das Premium endet in {days, plural, one {# Tag} other {# Tagen}}",
  "activity.coded.debridPremium.today": "{name}: Das Premium endet heute",
  "activity.coded.debridPremium.ended": "{name}: Das Premium ist abgelaufen",
  "activity.coded.debridPremium.detail":
    "{service}-Konto {name}, Premium bis {date}. Verlängern Sie es, damit Downloads weiter über dieses Konto laufen.",
  "activity.coded.source.down":
    "{kind, select, debrid {Debrid-Konto} remote {Remote-Quelle} http {Website} other {Quelle}} {name} ist ausgefallen",
  "activity.coded.source.up":
    "{kind, select, debrid {Debrid-Konto} remote {Remote-Quelle} http {Website} other {Quelle}} {name} funktioniert wieder",
  "activity.coded.source.reason.tokenRefused":
    "Der Dienst hat den API-Token abgelehnt.",
  "activity.coded.source.reason.premiumExpired": "Das Premium ist abgelaufen.",
  "activity.coded.source.reason.serviceDown": "Der Dienst fällt aus.",
  "activity.coded.source.reason.unreachable":
    "Die Quelle ist nicht erreichbar.",
  "activity.coded.source.reason.unknown": "Sie funktioniert nicht.",
  "activity.event.sourceDown": "Quelle ausgefallen oder wieder da",
} satisfies Record<keyof typeof activity, string>;
