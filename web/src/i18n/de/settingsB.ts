import type { settingsB } from "../en/settingsB.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSettingsB = {
  "settings.import.neverMigrated": "Wird absichtlich nie übernommen",
  "settings.import.queueAndHistory": "Warteschlange und Verlauf",
  "settings.import.summaryMore": "{list}, {count} weitere",
  "settings.importPage.backupMade":
    "Zuvor wurde eine Sicherung namens {name} erstellt. ",
  "settings.importPage.cancel": "Import abbrechen",
  "settings.importPage.changeHost":
    "Ändern Sie in den Apps, die die API nutzen, den Host auf diesen, damit sie Gonzo verwenden.",
  "settings.importPage.check.connected": "Verbunden.",
  "settings.importPage.check.failed": "Fehlgeschlagen.",
  "settings.importPage.check.ok": "In Ordnung.",
  "settings.importPage.check.problem": "Problem.",
  "settings.importPage.check.skipped": "Übersprungen.",
  "settings.importPage.checks.folders": "Ordnerprüfungen",
  "settings.importPage.checks.servers": "Prüfungen der Serververbindungen",
  "settings.importPage.chooseFile":
    "Wählen Sie zuerst Ihre Datei sabnzbd.ini aus.",
  "settings.importPage.col.item": "Element",
  "settings.importPage.col.outcome": "Ergebnis",
  "settings.importPage.eyebrow": "Konfiguration",
  "settings.importPage.finished": "Import abgeschlossen.",
  "settings.importPage.imported": "Was importiert wurde",
  "settings.importPage.kind.apiKey": "API-Schlüssel",
  "settings.importPage.kind.category": "Kategorie",
  "settings.importPage.kind.folder": "Ordner",
  "settings.importPage.kind.rssFeed": "RSS-Feed",
  "settings.importPage.kind.server": "Server",
  "settings.importPage.kind.speedLimit": "Geschwindigkeitslimit",
  "settings.importPage.last.noRollback":
    "Er kann nicht mehr zurückgesetzt werden, weil sich danach Einstellungen geändert haben.",
  "settings.importPage.last.sub": "Angewendet {when}.",
  "settings.importPage.last.title": "Letzter Import",
  "settings.importPage.preview": "Import in der Vorschau anzeigen",
  "settings.importPage.progress": "Fortschritt",
  "settings.importPage.reading": "Wird gelesen…",
  "settings.importPage.rollback": "Diesen Import zurücksetzen",
  "settings.importPage.rollbackFailed": "Zurücksetzen nicht möglich: {error}",
  "settings.importPage.step.apply": "Anwenden",
  "settings.importPage.step.mapPaths": "Pfade zuordnen",
  "settings.importPage.step.review": "Prüfen",
  "settings.importPage.step.upload": "sabnzbd.ini hochladen",
  "settings.importPage.sub":
    "Es wird nichts gespeichert, bis Sie anwenden. Eine Rollback-Kopie Ihrer aktuellen Einstellungen wird aufbewahrt.",
  "settings.importPage.title": "Aus SABnzbd importieren",
  "settings.importPage.unavailable.body":
    "Der SABnzbd-Import ist auf diesem Server nicht verfügbar.",
  "settings.importPage.unavailable.title": "Import ist nicht verfügbar",
  "settings.importPage.undo":
    "Jederzeit unter Einstellungen › Sicherung und Import rückgängig machen.",
  "settings.importPage.upload.aria": "sabnzbd.ini hochladen",
  "settings.importPage.upload.label":
    "SABnzbd-Konfigurationsdatei (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Übernimmt Server, Kategorien, API-Schlüssel, RSS-Feeds samt Filtern, Sortierer, Ordner und das Geschwindigkeitslimit aus einer sabnzbd.ini. Ihre Warteschlange und Ihr Verlauf werden nicht importiert, und es werden keine Skripte ausgeführt.",
  "settings.importPage.upload.title": "Konfiguration hochladen",
  "settings.importPage.wrong": "Etwas ist schiefgelaufen",
  "settings.importReview.all.caption":
    "Jede SABnzbd-Einstellung und was damit geschieht",
  "settings.importReview.all.summary":
    "Alle Einstellungen in der Datei ({count})",
  "settings.importReview.apply":
    "{count, plural, one {# Einstellung} other {# Einstellungen}} anwenden",
  "settings.importReview.categories.aria": "Kategorien in der Datei",
  "settings.importReview.categories.title": "Kategorien",
  "settings.importReview.category.changes": "Ändert {list}",
  "settings.importReview.category.changes.fallback": "die Kategorie",
  "settings.importReview.category.completeFolder":
    "(Ordner für fertige Downloads)",
  "settings.importReview.category.import.aria": "Kategorie {name} importieren",
  "settings.importReview.col.action": "Aktion",
  "settings.importReview.col.category": "Kategorie",
  "settings.importReview.col.check": "Prüfung",
  "settings.importReview.col.connections": "Verbindungen",
  "settings.importReview.col.detail": "Detail",
  "settings.importReview.col.feed": "Feed",
  "settings.importReview.col.folder": "Ordner",
  "settings.importReview.col.import": "Import",
  "settings.importReview.col.key": "Schlüssel",
  "settings.importReview.col.mapsTo": "Zugeordnet zu",
  "settings.importReview.col.result": "Ergebnis",
  "settings.importReview.col.rules": "Regeln",
  "settings.importReview.col.sabPath": "SABnzbd-Pfad",
  "settings.importReview.col.scope": "Geltungsbereich",
  "settings.importReview.col.server": "Server",
  "settings.importReview.col.setting": "Einstellung",
  "settings.importReview.col.status": "Status",
  "settings.importReview.conflicts.title":
    "Schauen Sie sich diese vor dem Anwenden an",
  "settings.importReview.count.category":
    "{count, plural, one {# Kategorie} other {# Kategorien}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# doppelter Server} other {# doppelte Server}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# RSS-Feed} other {# RSS-Feeds}}",
  "settings.importReview.count.key":
    "{count, plural, one {# Schlüssel} other {# Schlüssel}}",
  "settings.importReview.count.path":
    "{count, plural, one {# Pfad} other {# Pfade}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# Pfad zuzuordnen} other {# Pfade zuzuordnen}}",
  "settings.importReview.count.server":
    "{count, plural, one {# Server} other {# Server}}",
  "settings.importReview.dup.addSecond": "Als zweiten Eintrag hinzufügen",
  "settings.importReview.dup.replace": "Aktuellen ersetzen",
  "settings.importReview.dup.skip": "Überspringen, aktuellen behalten",
  "settings.importReview.endNote":
    "Zuvor wird eine Sicherung Ihrer aktuellen Einstellungen erstellt und unter Einstellungen › Sicherung und Import aufgeführt. Von dort jederzeit rückgängig machen.",
  "settings.importReview.failed": "Der Import ist fehlgeschlagen",
  "settings.importReview.feed.alreadyHere": "Bereits vorhanden als {name}",
  "settings.importReview.feed.alreadyHere.fallback": "ein Feed",
  "settings.importReview.feed.import.aria": "Feed {name} importieren",
  "settings.importReview.feed.new": "Neu",
  "settings.importReview.feed.newOff": "Neu, ausgeschaltet",
  "settings.importReview.feed.notImported": "Nicht importiert, {reason}",
  "settings.importReview.feeds.aria": "RSS-Feeds in der Datei",
  "settings.importReview.feeds.sub":
    "Adressen sind hier verborgen, weil sie Ihren Indexer-Schlüssel enthalten. Feeds behalten ihren Ein- oder Aus-Zustand, und was sie jetzt auflisten, gilt als gesehen, sodass beim ersten Lauf nichts heruntergeladen wird.",
  "settings.importReview.feeds.title": "RSS-Feeds",
  "settings.importReview.importing": "Wird importiert…",
  "settings.importReview.item.changed": "geändert",
  "settings.importReview.item.supported": "unterstützt",
  "settings.importReview.key.import.aria": "Schlüssel „{scope}“ importieren",
  "settings.importReview.key.replaces": "Ersetzt den aktuellen Schlüssel",
  "settings.importReview.key.same": "Wie der aktuelle",
  "settings.importReview.keys.aria": "API-Schlüssel in der Datei",
  "settings.importReview.keys.sub":
    "Werden übernommen, damit Apps, die die API nutzen, weiterlaufen, sobald Sie ihren Host ändern",
  "settings.importReview.keys.title": "API-Schlüssel",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Diese SABnzbd-Einstellungen haben in Gonzo keine Entsprechung oder liegen außerhalb des Umfangs",
  "settings.importReview.notImported.title": "Nicht importiert",
  "settings.importReview.note.noTls": "kein TLS",
  "settings.importReview.note.priority": "Priorität {n}",
  "settings.importReview.note.role": "Rolle {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "Benutzer {name}",
  "settings.importReview.nothingSelected": "Nichts ausgewählt",
  "settings.importReview.path.free": " · {size} frei",
  "settings.importReview.path.mapsTo.aria": "Zuordnung für {path}",
  "settings.importReview.path.notMapped": "Nicht zugeordnet",
  "settings.importReview.path.placeholder": "Ordner auswählen",
  "settings.importReview.paths.aria": "Zuzuordnende Ordner",
  "settings.importReview.paths.sub":
    "Die Ordner von SABnzbd stammen von einem anderen Rechner oder Container. Ordnen Sie jeden einem Ordner zu, in den Gonzo schreiben kann.",
  "settings.importReview.paths.title": "Pfade",
  "settings.importReview.scope.main": "Vollzugriff",
  "settings.importReview.scope.nzb": "Nur hinzufügen",
  "settings.importReview.server.addAs": "Als {name} hinzufügen",
  "settings.importReview.server.addFallback":
    "Als Fallback hinzufügen, Priorität {n}",
  "settings.importReview.server.cannotBeImported":
    "kann nicht importiert werden",
  "settings.importReview.server.cannotImport": "Import nicht möglich",
  "settings.importReview.server.changes": "Ändert {list}",
  "settings.importReview.server.duplicate.aria":
    "Aktion bei Duplikat für {name}",
  "settings.importReview.server.import.aria": "Server {name} importieren",
  "settings.importReview.server.matches": "Entspricht {name}",
  "settings.importReview.server.matches.fallback": "einem Server",
  "settings.importReview.server.new": "Neu",
  "settings.importReview.servers.aria": "Server in der Datei",
  "settings.importReview.servers.sub":
    "Passwörter bleiben maskiert; sie werden unverändert importiert",
  "settings.importReview.servers.title": "Server",
  "settings.importReview.speed.apply": "Das Geschwindigkeitslimit anwenden",
  "settings.importReview.speed.noLimit": "kein Limit",
  "settings.importReview.speed.none": "keines",
  "settings.importReview.speed.sub": "Das SABnzbd-Limit {raw} wird zu {limit}",
  "settings.importReview.speed.subCurrent":
    "Das SABnzbd-Limit {raw} wird zu {limit} (derzeit {current})",
  "settings.importReview.speed.title": "Geschwindigkeitslimit",
  "settings.importReview.stat.allSupported": "Alles wird unterstützt",
  "settings.importReview.stat.needsDecision": "Braucht eine Entscheidung",
  "settings.importReview.stat.notSupported": "Nicht unterstützt",
  "settings.importReview.stat.nothingWaits": "Nichts wartet auf Sie",
  "settings.importReview.stat.settings": "Einstellungen",
  "settings.importReview.stat.willImport": "Wird importiert",
  "settings.importReview.stillSab.body":
    "Der Import der API-Schlüssel verschiebt sie nicht. Ändern Sie nach dem Anwenden in jeder App den Host auf diesen, oder stoppen Sie SABnzbd und geben Sie Gonzo dessen Port.",
  "settings.importReview.stillSab.title":
    "Apps, die die API nutzen, zeigen noch auf SABnzbd",
  "settings.integrationsPane.addFolder": "Einen zusätzlichen Ordner hinzufügen",
  "settings.integrationsPane.addMapping":
    "Eine weitere Pfadzuordnung hinzufügen",
  "settings.integrationsPane.anotherPath": "Weiterer Pfad",
  "settings.integrationsPane.anotherPath.hint":
    "Der am längsten passende Gonzo-Pfad gewinnt",
  "settings.integrationsPane.clientsSeen": "Gesehene Clients",
  "settings.integrationsPane.clientsSeen.hint":
    "Tools, die die API in den letzten {hours} Std. aufgerufen haben",
  "settings.integrationsPane.description":
    "Andere Tools erreichen Gonzo über seine API unter {where}, mit dem unten stehenden Schlüssel.",
  "settings.integrationsPane.extraFolder": "Zusätzlicher Ordner",
  "settings.integrationsPane.extraFolder.n": "Zusätzlicher Ordner {n}",
  "settings.integrationsPane.extraFolders":
    "Zusätzliche Ordner, aus denen die API Dateien hinzufügen darf",
  "settings.integrationsPane.extraFolders.hint":
    "Neben dem überwachten Ordner sowie den Ordnern für unvollständige und fertige Downloads; für Tools, die NZB-Dateien per Pfad hinzufügen",
  "settings.integrationsPane.gonzoPath.n": "Gonzo-Pfad {n}",
  "settings.integrationsPane.host": "Host {host}, Port {port}",
  "settings.integrationsPane.keysFailed":
    "Die API-Schlüssel konnten nicht geladen werden",
  "settings.integrationsPane.lastSeen": "Zuletzt gesehen: {list}",
  "settings.integrationsPane.noClient": "Noch kein Client gesehen",
  "settings.integrationsPane.noneYet": "Noch keine",
  "settings.integrationsPane.pathSeen": "Vom Tool gesehener Pfad",
  "settings.integrationsPane.pathSeen.hint":
    "Wenn der Container des Tools Downloads an anderer Stelle einbindet",
  "settings.integrationsPane.pathSeen.n": "Vom Tool gesehener Pfad {n}",
  "settings.integrationsPane.removeFolder": "Zusätzlichen Ordner {n} entfernen",
  "settings.integrationsPane.removeMapping": "Pfadzuordnung {n} entfernen",
  "settings.integrationsPane.report": "Fehler melden",
  "settings.integrationsPane.report.hint":
    "Fehlgeschlagene Aufträge werden über die API als fehlgeschlagen gemeldet, damit das Tool, das sie hinzugefügt hat, ein anderes Release wählen kann",
  "settings.integrationsPane.save.aria":
    "Einstellungen für den API-Zugriff speichern",
  "settings.integrationsPane.saved":
    "Einstellungen für den API-Zugriff gespeichert",
  "settings.integrationsPane.settingsFailed":
    "Diese Einstellungen konnten nicht geladen werden",
  "settings.integrationsPane.title": "API-Zugriff",
  "settings.kioskDialogs.copyFailed": "Kopieren nicht möglich",
  "settings.kioskDialogs.copyFailed.body":
    "Markieren Sie den Link und kopieren Sie ihn von Hand.",
  "settings.kioskDialogs.copyLink": "Link kopieren",
  "settings.kioskDialogs.link.description":
    "Kopieren Sie ihn jetzt. Er wird nur einmal angezeigt; Gonzo behält nur einen Hash und kann ihn nicht erneut anzeigen.",
  "settings.kioskDialogs.link.hint":
    "Öffnen Sie ihn einmal auf dem Display. Er meldet sich als Betrachter an und entfernt dann den Token aus der Adresse.",
  "settings.kioskDialogs.link.hintRotated":
    "Der alte Link funktioniert nicht mehr, und der Kiosk wurde abgemeldet. Öffnen Sie diesen auf dem Display.",
  "settings.kioskDialogs.link.label": "Anmelde-Link",
  "settings.kioskDialogs.link.title": "Anmelde-Link für {username}",
  "settings.kioskDialogs.linkCopied": "Link kopiert",
  "settings.kioskDialogs.newLink.title": "Neuer Anmelde-Link für {username}",
  "settings.kioskDialogs.revoke.action": "Token widerrufen",
  "settings.kioskDialogs.revoke.body":
    "{username} wird sofort abgemeldet und kann sich nicht mehr anmelden, bis Sie den Token rotieren, um einen neuen Link zu erstellen.",
  "settings.kioskDialogs.revoke.title": "Den Token von {username} widerrufen?",
  "settings.kioskDialogs.revoked": "Der Token von {username} wurde widerrufen",
  "settings.kioskDialogs.rotate.action": "Token rotieren",
  "settings.kioskDialogs.rotate.body":
    "Der aktuelle Link funktioniert nicht mehr, und {username} wird sofort abgemeldet. Sie erhalten einen neuen Link, den Sie auf dem Display öffnen.",
  "settings.kioskDialogs.rotate.title": "Den Token von {username} rotieren?",
  "settings.mcp.access": "Zugriff",
  "settings.mcp.access.hint":
    "Senden Sie einen Schlüssel mit dem MCP-Geltungsbereich (API-Schlüssel pro App) oder einen persönlichen Token (Persönliche API-Tokens) als Bearer-Header. Nichts anderes wird akzeptiert, auch nicht in der Adresse.",
  "settings.mcp.address": "Adresse",
  "settings.mcp.address.hint":
    "Geben Sie diese Adresse dem MCP-Client des Assistenten",
  "settings.mcp.claudeCode": "Claude Code: von einem Terminal aus hinzufügen",
  "settings.mcp.claudeConfig": "Claude Code: mcpServers-Eintrag (.mcp.json)",
  "settings.mcp.description":
    "Lässt einen KI-Assistenten die Warteschlange, den Verlauf und den Grund lesen, warum ein Auftrag wartet oder fehlgeschlagen ist. Er liest nur: Nichts hier kann die Warteschlange ändern, und Geheimnisse werden aus jeder Antwort entfernt.",
  "settings.mcp.desktop":
    "Die Konfigurationsdatei von Claude Desktop startet lokale Programme und hat kein Feld für einen Header; verbinden Sie es daher über ein Programm, das an diese Adresse weiterleitet. Ersetzen Sie YOUR_KEY_OR_TOKEN durch den Schlüssel oder Token.",
  "settings.mcp.enable": "Den MCP-Server aktivieren",
  "settings.mcp.enable.hint":
    "Standardmäßig aus. Solange er aus ist, antwortet die Adresse mit 404.",
  "settings.mcp.generic": "Beliebiger Client: Adresse und Header",
  "settings.mcp.loadFailed":
    "Die MCP-Server-Einstellungen konnten nicht geladen werden",
  "settings.mcp.off": "Der MCP-Server ist aus",
  "settings.mcp.on": "Der MCP-Server ist an",
  "settings.mcp.saveFailed":
    "Die MCP-Server-Einstellungen konnten nicht gespeichert werden",
  "settings.mcp.title": "MCP-Server",
  "settings.mcp.tools": "Tools: {tools}",
  "settings.qbit.address": "Adresse",
  "settings.qbit.address.hint":
    "Trage Gonzo mit diesen Werten als qBittorrent-Download-Client in der App ein",
  "settings.qbit.credentials": "Anmeldung",
  "settings.qbit.enable": "Die qBittorrent-kompatible API aktivieren",
  "settings.qbit.enable.hint":
    "Standardmäßig an. Solange sie aus ist, antwortet die API mit 404.",
  "settings.qbit.host": "Host",
  "settings.qbit.keys":
    "Benutzername: beliebig. Passwort: ein API-Schlüssel (Hauptschlüssel oder pro App; sein Umfang begrenzt, was die App darf).",
  "settings.qbit.loadFailed":
    "Die Einstellungen der qBittorrent-API konnten nicht geladen werden",
  "settings.qbit.off": "Die qBittorrent-kompatible API ist aus",
  "settings.qbit.on": "Die qBittorrent-kompatible API ist an",
  "settings.qbit.port": "Port",
  "settings.qbit.saveFailed":
    "Die Einstellungen der qBittorrent-API konnten nicht gespeichert werden",
  "settings.qbit.urlBase": "URL-Basis",
  "settings.qbit.urlBase.empty": "(leer)",
  "settings.metricsSection.description":
    "Prometheus-Format unter /metrics für Grafana oder einen beliebigen Scraper",
  "settings.metricsSection.expose": "/metrics bereitstellen",
  "settings.metricsSection.expose.hint":
    "Braucht den Metrik-Schlüssel, oder keinen aus dem vertrauenswürdigen Netzwerk",
  "settings.metricsSection.getDashboard": "Dashboard-JSON holen",
  "settings.metricsSection.grafana": "Grafana-Dashboard",
  "settings.metricsSection.grafana.aria": "Grafana-Adresse",
  "settings.metricsSection.grafana.hint":
    "Link, der in der Diagnose angezeigt wird",
  "settings.metricsSection.grafanaCleared": "Grafana-Adresse gelöscht",
  "settings.metricsSection.grafanaSaved": "Grafana-Adresse gespeichert",
  "settings.metricsSection.loadFailed":
    "Die Metrik-Einstellungen konnten nicht geladen werden",
  "settings.metricsSection.off": "/metrics ist aus",
  "settings.metricsSection.on": "/metrics ist an",
  "settings.metricsSection.saveFailed":
    "Die Metrik-Einstellungen konnten nicht gespeichert werden",
  "settings.metricsSection.title": "Metriken",
  "settings.metricsSection.trusted": "Vertrauenswürdiges Netzwerk",
  "settings.metricsSection.trusted.aria":
    "Vertrauenswürdiges Netzwerk braucht keinen Schlüssel",
  "settings.metricsSection.trusted.hint":
    "Lokale Adressen lesen /metrics ohne Schlüssel. Führen Sie hinter einem Proxy diesen zuerst als vertrauenswürdigen Proxy auf",
  "settings.model.noLimit": "Kein Limit",
  "settings.model.pp.downloadOnly": "Nur herunterladen",
  "settings.model.pp.repairExtract": "Reparieren und entpacken",
  "settings.model.pp.repairExtractDelete":
    "Reparieren, entpacken, Archive löschen",
  "settings.model.pp.repairOnly": "Nur reparieren",
  "settings.model.ppShort.downloadOnly": "Nur herunterladen",
  "settings.model.ppShort.repairExtract": "Reparieren, entpacken",
  "settings.model.ppShort.repairExtractDelete":
    "Reparieren, entpacken, löschen",
  "settings.model.ppShort.repairOnly": "Nur reparieren",
  "settings.model.priority.force": "Erzwingen",
  "settings.model.priority.high": "Hoch",
  "settings.model.priority.low": "Niedrig",
  "settings.model.priority.normal": "Normal",
  "settings.networkPane.listen": "Abhöradresse",
  "settings.networkPane.listen.hint":
    "Mit GONZO_LISTEN gesetzt; eine Änderung erfordert einen Neustart",
  "settings.networkPane.news.description":
    "Ein SOCKS5-Proxy für Verbindungen zu News-Servern. Ein Server kann in seinen Einstellungen einen eigenen Proxy haben, der Vorrang vor diesem hat. TLS bleibt Ende-zu-Ende: Das Serverzertifikat wird gegen den Namen des News-Servers geprüft",
  "settings.networkPane.news.footerNote":
    "Server verbinden sich sofort darüber neu",
  "settings.networkPane.news.hint":
    "socks5://, mit Benutzer:Passwort@, wenn eine Anmeldung verlangt wird. Das Passwort wird hier maskiert, was es nur dem Blick entzieht und keine Verschlüsselung ist. Leer lassen für keinen",
  "settings.networkPane.news.removed": "News-Server-Proxy entfernt",
  "settings.networkPane.news.save": "News-Server-Proxy speichern",
  "settings.networkPane.news.saved": "News-Server-Proxy gespeichert",
  "settings.networkPane.news.title": "News-Server-Proxy",
  "settings.networkPane.proxyAddress": "Proxy-Adresse",
  "settings.networkPane.publicUrl": "Öffentliche URL",
  "settings.networkPane.publicUrl.hint":
    "Die Adresse, unter der man Gonzo erreicht. Passkeys brauchen sie hinter einem Reverse-Proxy. Gilt nach einem Neustart",
  "settings.networkPane.publicUrl.locked":
    "Mit GONZO_PUBLIC_URL oder in der Konfigurationsdatei gesetzt; ändern Sie sie dort",
  "settings.networkPane.restartBody":
    "Die vertrauenswürdigen Proxys und die öffentliche URL werden beim Start von Gonzo gelesen. Die gespeicherten Werte weichen von den verwendeten ab.",
  "settings.verifyTls.title": "Zertifikatsprüfung",
  "settings.verifyTls.description":
    "Jeder Aufruf prüft das Zertifikat des Servers. Schalte das nur für ein Ziel mit selbstsigniertem Zertifikat ab, dem du vertraust; der Aufruf bleibt verschlüsselt, akzeptiert aber jedes Zertifikat.",
  "settings.verifyTls.class.indexers": "Indexer",
  "settings.verifyTls.class.webhooks": "Webhooks",
  "settings.verifyTls.class.remote": "Remote-Quellen",
  "settings.verifyTls.hint.indexers":
    "Suchen und Downloads bei deinen Indexern und Prowlarr. Betroffen ist nur die eigene Adresse des Indexers.",
  "settings.verifyTls.hint.webhooks":
    "Aufrufe deiner Benachrichtigungs-Webhooks. Betroffen ist nur die eigene Adresse des Webhooks.",
  "settings.verifyTls.hint.remote":
    "Remote-Quellen über FTPS, WebDAV und S3. Ein an einer Quelle angeheftetes Zertifikat muss weiterhin passen.",
  "settings.verifyTls.confirm": "Ich kenne das Risiko",
  "settings.verifyTls.confirm.hint":
    "Aufrufe für {classes} akzeptieren jedes Zertifikat. Jemand auf dem Weg könnte sie lesen oder ändern und die darin enthaltenen Schlüssel sehen.",
  "settings.verifyTls.save": "Zertifikatsprüfung speichern",
  "settings.verifyTls.saved": "Zertifikatsprüfung gespeichert",
  "settings.verifyTls.footerNote":
    "Debrid-Dienste, die Update-Prüfung, Plugin-Installationen und Sicherungsziele prüfen immer. Jede Änderung steht im Aktivitätsprotokoll.",
  "settings.verifyTls.warning.title": "Die Zertifikatsprüfung ist aus",
  "settings.verifyTls.warning.body":
    "Zertifikate werden für {classes} nicht geprüft. {count, plural, other {Diese Aufrufe akzeptieren jedes Zertifikat, bis du die Prüfung wieder einschaltest.}}",
  "settings.networkPane.restartTitle":
    "Gonzo neu starten, um diese Einstellungen anzuwenden",
  "settings.networkPane.reverse.description":
    "Was Gonzo über den vorgeschalteten Proxy annimmt",
  "settings.networkPane.reverse.footerNote":
    "Gilt nach einem Neustart von Gonzo",
  "settings.networkPane.reverse.save": "Reverse-Proxy-Einstellungen speichern",
  "settings.networkPane.reverse.saved":
    "Reverse-Proxy-Einstellungen gespeichert",
  "settings.networkPane.reverse.title": "Reverse-Proxy",
  "settings.networkPane.trusted": "Vertrauenswürdige Proxys",
  "settings.networkPane.trusted.hint":
    "Adressen oder CIDR-Bereiche, einer pro Zeile, deren X-Forwarded-For und X-Forwarded-Proto geglaubt wird. Gilt nach einem Neustart",
  "settings.networkPane.trusted.locked":
    "Mit GONZO_TRUSTED_PROXIES oder in der Konfigurationsdatei gesetzt; ändern Sie sie dort",
  "settings.networkPane.web.description":
    "Ein Proxy für das Abrufen von Links, Webhooks und die Update-Prüfung. Usenet-Server werden nicht darüber erreicht, siehe den News-Server-Proxy unten",
  "settings.networkPane.web.footerNote": "Gilt sofort",
  "settings.networkPane.web.hint":
    "http://, https:// oder socks5://, mit Benutzer:Passwort@, wenn eine Anmeldung verlangt wird. Leer lassen für keinen",
  "settings.networkPane.web.removed": "Proxy für Webanfragen entfernt",
  "settings.networkPane.web.save": "Proxy für Webanfragen speichern",
  "settings.networkPane.web.saved": "Proxy für Webanfragen gespeichert",
  "settings.networkPane.web.title": "Proxy für Webanfragen",
  "settings.networkPane.what": "die Netzwerkeinstellungen",
  "settings.notifLog.event.backupUploadFailed":
    "Upload der Sicherung fehlgeschlagen",
  "settings.notifLog.event.diskLow": "Wenig Speicherplatz",
  "settings.notifLog.event.jobAdded": "Auftrag hinzugefügt",
  "settings.notifLog.event.jobCompleted": "Auftrag abgeschlossen",
  "settings.notifLog.event.jobFailed": "Auftrag fehlgeschlagen",
  "settings.notifLog.event.jobNotImported": "Ergebnis nicht importiert",
  "settings.notifLog.event.jobHeld": "Auftrag angehalten",
  "settings.notifLog.event.queueFinished": "Warteschlange abgearbeitet",
  "settings.notifLog.event.queuePaused": "Warteschlange pausiert",
  "settings.notifLog.event.queueResumed": "Warteschlange fortgesetzt",
  "settings.notifLog.event.quotaLow": "Server-Kontingent",
  "settings.notifLog.event.serverDown": "Server nicht erreichbar",
  "settings.notifLog.event.test": "Test",
  "settings.notifLog.event.updateAvailable": "Update verfügbar",
  "settings.notifLog.method.email": "E-Mail",
  "settings.notifLog.method.push": "Web-Push",
  "settings.notifLog.result.failed": "Fehlgeschlagen",
  "settings.notifLog.result.ok": "Gesendet",
  "settings.notifLog.result.retrying": "Neuer Versuch",
  "settings.notifLog.result.skipped": "Übersprungen",
  "settings.notificationLog.allChannels": "Alle Kanäle",
  "settings.notificationLog.allEvents": "Alle Ereignisse",
  "settings.notificationLog.allResults": "Alle Ergebnisse",
  "settings.notificationLog.attempt": "Versuch {n}",
  "settings.notificationLog.channel": "Kanal",
  "settings.notificationLog.days":
    "{count, plural, one {# Tag} other {# Tage}}",
  "settings.notificationLog.description":
    "Jedes ausgelöste Ereignis und jeder Zustellversuch, neueste zuerst",
  "settings.notificationLog.empty":
    "Es wurde noch nichts ausgelöst. Ereignisse erscheinen hier, sobald sie eintreten.",
  "settings.notificationLog.event": "Ereignis",
  "settings.notificationLog.footerNote":
    "Geheimnisse und die Tokens in Webhook-Adressen werden nie aufbewahrt. Alte Einträge werden nach der Aufbewahrungsdauer entfernt.",
  "settings.notificationLog.keepFor": "Aufbewahren für",
  "settings.notificationLog.loadMore": "Mehr laden",
  "settings.notificationLog.noChannel":
    "Für dieses Ereignis war kein Kanal abonniert.",
  "settings.notificationLog.noMatch":
    "Kein Ereignis entspricht diesen Filtern.",
  "settings.notificationLog.queuedAgain": "Zum erneuten Senden eingereiht.",
  "settings.notificationLog.resend": "Erneut senden",
  "settings.notificationLog.resend.aria": "Erneut an {name} senden",
  "settings.notificationLog.resend.theDestination": "das Ziel",
  "settings.notificationLog.result": "Ergebnis",
  "settings.notificationLog.skipped": "Übersprungen: {reason}",
  "settings.notificationLog.title": "Benachrichtigungsprotokoll",
  "settings.notificationsSection.accessToken": "Zugriffstoken (optional)",
  "settings.notificationsSection.addChannel": "Kanal hinzufügen",
  "settings.notificationsSection.appriseUrl": "Apprise-API-URL",
  "settings.notificationsSection.configure": "Konfigurieren",
  "settings.notificationsSection.configure.aria": "{name} konfigurieren",
  "settings.notificationsSection.description":
    "Wo Gonzo Sie über Fehler, knappen Speicherplatz und ausgefallene Server informiert",
  "settings.notificationsSection.documentation": "Dokumentation zu {type}",
  "settings.notificationsSection.editor.addTitle": "Kanal {type} hinzufügen",
  "settings.notificationsSection.editor.description":
    "Benachrichtigungen werden von Gonzo selbst gesendet. Geheimnisse werden gespeichert, aber nie wieder angezeigt.",
  "settings.notificationsSection.editor.editTitle": "Kanal {type} bearbeiten",
  "settings.notificationsSection.editor.saveFailed":
    "Der Kanal konnte nicht gespeichert werden",
  "settings.notificationsSection.empty":
    "Noch keine Kanäle. Fügen Sie einen hinzu, um über Fehler, knappen Speicherplatz und ausgefallene Server informiert zu werden.",
  "settings.notificationsSection.enabled.aria": "{name} aktiviert",
  "settings.notificationsSection.failed": "Fehlgeschlagen {time}",
  "settings.notificationsSection.footerNote":
    "Zustellungen werden einige Male wiederholt; ein Fehler erscheint im Aktivitätsprotokoll.",
  "settings.notificationsSection.from": "Von",
  "settings.notificationsSection.optional": "{label} (optional)",
  "settings.notificationsSection.password": "Passwort",
  "settings.notificationsSection.port": "Port",
  "settings.notificationsSection.security": "Sicherheit",
  "settings.notificationsSection.security.none":
    "Keine (es wird kein Passwort gesendet)",
  "settings.notificationsSection.sendFor": "Senden bei",
  "settings.notificationsSection.sent": "Gesendet {time}",
  "settings.notificationsSection.serverUrl": "Server-URL",
  "settings.notificationsSection.signingSecret":
    "Signaturgeheimnis (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "SMTP-Host",
  "settings.notificationsSection.stored":
    "Gespeichert. Geben Sie einen neuen Wert ein, um ihn zu ersetzen.",
  "settings.notificationsSection.tag": "Tag (optional)",
  "settings.notificationsSection.test.aria": "Einen Test über {name} senden",
  "settings.notificationsSection.testSent":
    "Testbenachrichtigung über {name} gesendet.",
  "settings.notificationsSection.title": "Benachrichtigungen",
  "settings.notificationsSection.to": "An",
  "settings.notificationsSection.to.hint":
    "Trennen Sie mehrere Adressen mit Kommas.",
  "settings.notificationsSection.topic": "Topic",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Gespeichert. Geben Sie eine neue URL ein, um sie zu ersetzen.",
  "settings.notificationsSection.username": "Benutzername",
  "settings.postProcessSection.action.download": "Trotzdem herunterladen",
  "settings.postProcessSection.action.fail":
    "Früh fehlschlagen lassen und über die API melden",
  "settings.postProcessSection.action.pause": "Pausieren und mich fragen",
  "settings.postProcessSection.check": "Neue Aufträge prüfen",
  "settings.postProcessSection.check.aria": "Zustandsprüfung",
  "settings.postProcessSection.check.hint":
    "Prüft {percent} der Artikel, mindestens {min}, auf jedem aktivierten Server",
  "settings.postProcessSection.deobfuscate": "Verschleierte Dateien umbenennen",
  "settings.postProcessSection.deobfuscate.hint":
    "Gibt Dateien mit hashartigen Namen anhand der Archiv-Header, des NZB-Betreffs oder des Dateityps ihren echten Namen und benennt die größte Mediendatei nach dem Auftrag. Jede Umbenennung steht im Protokoll des Auftrags",
  "settings.postProcessSection.directUnpack": "Direktes Entpacken als Standard",
  "settings.postProcessSection.directUnpack.hint":
    "Archive entpacken, während der Rest heruntergeladen wird; bei großen Aufträgen früher fertig, belastet den Datenträger stärker",
  "settings.postProcessSection.failEarly": "Schwelle für frühes Fehlschlagen",
  "settings.postProcessSection.failEarly.hint":
    "Den Fehler sofort über die API melden",
  "settings.postProcessSection.hardlink":
    "Fertige Dateien schon während des Downloads per Hardlink verknüpfen",
  "settings.postProcessSection.hardlink.hint":
    "Eine vollständige und geprüfte Datei (kein Archiv und keine Wiederherstellungsdatei) wird, sobald sie fertig ist, in den Ordner des Auftrags unter „Fertig“ verknüpft. Die endgültige Ausgabe behält die Links; schlägt der Auftrag fehl, werden sie wieder entfernt. Erfordert „Unvollständig“ und „Fertig“ auf einem Dateisystem.",
  "settings.postProcessSection.hardlink.notPossible":
    "Derzeit nicht möglich: {reason}",
  "settings.postProcessSection.health.description":
    "Fragt jeden Server, ob eine Stichprobe von Artikeln existiert, bevor Bandbreite verbraucht wird",
  "settings.postProcessSection.health.title":
    "Zustandsprüfung vor dem Download",
  "settings.postProcessSection.healthNote":
    "Die Einstellungen der Zustandsprüfung finden Sie unter {link}.",
  "settings.postProcessSection.healthNote.link": "Speicher und Kategorien",
  "settings.postProcessSection.incomplete":
    "Wenn ein Auftrag unvollständig aussieht",
  "settings.postProcessSection.incomplete.aria": "Aktion bei Unvollständigkeit",
  "settings.postProcessSection.incomplete.hint":
    "Unter der Reparierbarkeitsschwelle, selbst mit par2",
  "settings.postProcessSection.removeSamples": "Sample-Dateien entfernen",
  "settings.postProcessSection.removeSamples.hint":
    "Löscht Dateien namens sample oder proof, die weit kleiner als das Hauptvideo sind, und die dadurch leeren Ordner. Dateien, die nicht zum Auftrag gehören, werden nie angetastet",
  "settings.postProcessSection.sampleRateError":
    "Geben Sie einen Anteil von 0,1 % bis 100 % ein.",
  "settings.postProcessSection.sampleSize": "Stichprobengröße",
  "settings.postProcessSection.sampleSize.hint":
    "Anteil der Artikel eines Auftrags, nach denen gefragt wird",
  "settings.postProcessSection.saveHealth.aria": "Zustandsprüfung speichern",
  "settings.postProcessSection.saveUnpacking.aria": "Entpacken speichern",
  "settings.postProcessSection.saved":
    "Einstellungen der Nachbearbeitung gespeichert",
  "settings.postProcessSection.skipExt": "Diese Endungen in Ruhe lassen",
  "settings.postProcessSection.skipExt.aria":
    "Endungen, die in Ruhe gelassen werden",
  "settings.postProcessSection.skipExt.hint":
    "Dateien mit diesen Endungen werden nie in den Auftragsnamen umbenannt, zum Beispiel .iso .avi",
  "settings.postProcessSection.threshold.aria": "Schwelle",
  "settings.postProcessSection.thresholdError": "Geben Sie 0 % bis 100 % ein.",
  "settings.postProcessSection.unpacking.description":
    "Kategorien können dies im Bereich „Speicher und Kategorien“ überschreiben",
  "settings.postProcessSection.unpacking.title": "Entpacken",
  "settings.postProcessSection.what": "Einstellungen der Nachbearbeitung",
  "settings.push.blocked":
    "Benachrichtigungen sind für diese Website blockiert. Erlauben Sie sie in den Website-Einstellungen des Browsers und versuchen Sie es dann erneut.",
  "settings.push.needsBrowser": "Push braucht einen Browser.",
  "settings.push.needsHttps":
    "Push braucht HTTPS (oder localhost). Öffnen Sie Gonzo über HTTPS, um es einzuschalten.",
  "settings.push.unsupported": "Dieser Browser unterstützt Web-Push nicht.",
  "push.action.open": "Öffnen",
  "push.action.remove": "Aus dem Verlauf entfernen",
  "push.action.resume": "Fortsetzen",
  "push.action.retry": "Wiederholen",
  "push.result.remove":
    "{name} wurde aus dem Verlauf entfernt. Seine Dateien bleiben erhalten.",
  "push.result.resume": "Downloads fortgesetzt.",
  "push.result.resumeJob": "{name} wurde fortgesetzt.",
  "push.result.retry": "{name} wurde erneut eingereiht.",
  "push.result.unreachable":
    "Gonzo war nicht erreichbar. Öffnen Sie die App, um es erneut zu versuchen.",
  "settings.quotaAlerts.alertAt": "Warnen bei",
  "settings.quotaAlerts.alertAt.hint":
    "Prozent des Kontingents eines Servers, durch Kommas getrennt (1 bis 100, bis zu sechs)",
  "settings.quotaAlerts.description":
    "Benachrichtigen, wenn das Kontingent eines Servers zur Neige geht",
  "settings.quotaAlerts.enabled": "Warnen, wenn ein Kontingent zur Neige geht",
  "settings.quotaAlerts.enabled.aria": "Kontingentwarnungen aktiviert",
  "settings.quotaAlerts.enabled.hint":
    "Ausschalten, um jede Kontingentwarnung zu beenden; die Prozentwerte bleiben erhalten",
  "settings.quotaAlerts.footerNote":
    "Jede Warnung wird einmal pro Kontingentzeitraum gesendet. Kanäle wählen mit dem Ereignis „Server-Kontingent“, ob sie davon erfahren.",
  "settings.quotaAlerts.off": "Kontingentwarnungen sind aus.",
  "settings.quotaAlerts.on": "Kontingentwarnungen sind an.",
  "settings.quotaAlerts.percentages.aria": "Warnprozente",
  "settings.quotaAlerts.percentages.error":
    "Geben Sie ganze Prozentwerte von 1 bis 100 ein",
  "settings.quotaAlerts.saved":
    "Prozentwerte der Kontingentwarnung gespeichert.",
  "settings.quotaAlerts.title": "Kontingentwarnungen",
  "settings.resetSection.clearFailed":
    "Der Verlauf konnte nicht geleert werden",
  "settings.resetSection.clearHistory": "Verlauf leeren",
  "settings.resetSection.clearHistory.hint":
    "Entfernt jeden abgeschlossenen Auftrag aus dem Verlauf; heruntergeladene Dateien bleiben auf dem Datenträger",
  "settings.resetSection.clearHistory.hintCount":
    "Entfernt {count, plural, one {# Zeile} other {# Zeilen}}; Dateien bleiben auf dem Datenträger",
  "settings.resetSection.clearModal.all":
    "Jeder abgeschlossene Auftrag wird aus dem Verlauf entfernt.",
  "settings.resetSection.clearModal.count":
    "Entfernt {count, plural, one {# Zeile} other {# Zeilen}} aus dem Verlauf.",
  "settings.resetSection.clearModal.files":
    "Dateien im Ordner für fertige Downloads werden nicht angetastet.",
  "settings.resetSection.clearModal.title": "Den gesamten Verlauf leeren?",
  "settings.resetSection.description":
    "Dies kann nicht rückgängig gemacht werden",
  "settings.resetSection.forgetModal.body":
    "Dies leert die Diagramme der Statistiken, setzt die Zähler jedes Servers auf null und lässt den Verbindungs-Tuner von vorn lernen. Aufträge, Verlauf, Kontingentverbrauch und manuelle Verbindungslimits bleiben. Es kann nicht rückgängig gemacht werden.",
  "settings.resetSection.forgetModal.title": "Die Serverstatistiken vergessen?",
  "settings.resetSection.forgetStats": "Serverstatistiken vergessen",
  "settings.resetSection.forgetStats.hint":
    "Setzt Zähler und das Lernen des Tuners zurück",
  "settings.resetSection.removed":
    "{n} {count, plural, one {Zeile} other {Zeilen}} aus dem Verlauf entfernt",
  "settings.resetSection.removed.body":
    "Dateien auf dem Datenträger wurden nicht angetastet.",
  "settings.resetSection.resetStats": "Statistiken zurücksetzen",
  "settings.resetSection.statsFailed":
    "Die Statistiken konnten nicht zurückgesetzt werden",
  "settings.resetSection.statsReset": "Serverstatistiken zurückgesetzt",
  "settings.resetSection.statsReset.body":
    "Zusammenfassungen, Serverzähler und das Lernen des Tuners wurden gelöscht.",
  "settings.resetSection.title": "Zurücksetzen",
  "settings.rss.action.accept": "Akzeptieren",
  "settings.rss.action.accept.hint":
    "Das Element hinzufügen, wenn es passt, und stoppen",
  "settings.rss.action.reject": "Ablehnen",
  "settings.rss.action.reject.hint":
    "Das Element überspringen, wenn es passt, und stoppen",
  "settings.rss.action.require": "Verlangen",
  "settings.rss.action.require.hint":
    "Das Element überspringen, sofern es nicht passt; wenn es passt, zur nächsten Regel weitergehen",
  "settings.rss.decision.accept": "Akzeptiert · Regel {rule}",
  "settings.rss.decision.ignored": "Ignoriert",
  "settings.rss.decision.reject": "Abgelehnt",
  "settings.rss.decision.rejectRule": "Abgelehnt · Regel {rule}",
  "settings.rss.interval.days": "{n} T.",
  "settings.rss.interval.hours": "{n} Std.",
  "settings.rss.interval.minutes": "{n} Min.",
  "settings.rss.priority.category": "Die Priorität der Kategorie",
  "settings.rss.priority.force": "Erzwingen",
  "settings.rss.priority.high": "Hoch",
  "settings.rss.priority.low": "Niedrig",
  "settings.rss.priority.normal": "Normal",
  "settings.rss.sets.category": "Kategorie {value}",
  "settings.rss.sets.paused": "pausiert hinzugefügt",
  "settings.rss.sets.priority": "Priorität: {priority}",
  "settings.rss.tests.atLeast": "mindestens {size}",
  "settings.rss.tests.atMost": "höchstens {size}",
  "settings.rss.tests.category": "Kategorie {value}",
  "settings.rss.tests.everyItem": "jedes Element",
  "settings.rss.tests.maxAge": "jünger als {hours} Std.",
  "settings.rss.tests.sizeRange": "{min} bis {max}",
  "settings.rss.tests.title": "Titel {value}",
  "settings.rssFeedEditor.addTitle": "Feed hinzufügen",
  "settings.rssFeedEditor.added": "Feed hinzugefügt",
  "settings.rssFeedEditor.added.body":
    "Er wird gleich gelesen. Was er jetzt auflistet, gilt als gesehen, sodass nichts hinzugefügt wird, bis Sie Regeln hinzufügen und ein neues Element erscheint.",
  "settings.rssFeedEditor.address": "Adresse",
  "settings.rssFeedEditor.address.hint":
    "Ohne ihren Schlüssel angezeigt. Lassen Sie sie unverändert, um die gespeicherte Adresse zu behalten, oder fügen Sie eine neue ein",
  "settings.rssFeedEditor.address.hintNew":
    "Der darin enthaltene Schlüssel wird als Geheimnis gespeichert und geschwärzt angezeigt",
  "settings.rssFeedEditor.address.hintRevealed":
    "Mit ihrem Schlüssel angezeigt. Beim Speichern bleibt sie unverändert",
  "settings.rssFeedEditor.answers":
    "Der Feed antwortet mit {count, plural, one {# Element} other {# Elementen}}.",
  "settings.rssFeedEditor.backlog":
    "Beim ersten Abruf den Rückstand übernehmen",
  "settings.rssFeedEditor.backlog.hint":
    "Aus markiert der erste Abruf nur, was der Feed auflistet, als gesehen. An werden die aufgelisteten Elemente gegen die Regeln geprüft, als wären sie neu, bis zu 100 pro Abruf.",
  "settings.rssFeedEditor.torrent": "Torrents annehmen",
  "settings.rssFeedEditor.torrent.hint":
    "Standardmäßig aus. Schalte es für einen Feed mit Torrents ein (einen Torznab-Feed oder jeden Feed mit Magnet-Links oder .torrent-Dateien): Ein Eintrag, den eine Regel akzeptiert, startet dann einen Torrent-Download, der einem Schwarm beitritt. Ein Feed ohne diese Einstellung startet nie einen Torrent.",
  "settings.rssFeedEditor.category": "Kategorie",
  "settings.rssFeedEditor.category.hint": "Eine Regel kann eine andere setzen",
  "settings.rssFeedEditor.category.none":
    "Keine, die Kategorie-Zuordnung entscheiden lassen",
  "settings.rssFeedEditor.check": "Den Feed prüfen",
  "settings.rssFeedEditor.checkEvery": "Prüfen alle",
  "settings.rssFeedEditor.deleteConfirm": "Den Feed und seine Regeln löschen",
  "settings.rssFeedEditor.deleted": "{name} gelöscht",
  "settings.rssFeedEditor.editTitle": "Feed bearbeiten · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexer, TV",
  "settings.rssFeedEditor.priority": "Priorität",
  "settings.rssFeedEditor.revealFailed":
    "Die Adresse konnte nicht angezeigt werden",
  "settings.rssFeedEditor.saveFailed":
    "Der Feed konnte nicht gespeichert werden",
  "settings.rssFeedEditor.saved": "Feed gespeichert",
  "settings.rssFeedEditor.showKey": "Den Schlüssel anzeigen",
  "settings.rssHistory.caption": "Aus Feeds übernommene Elemente",
  "settings.rssHistory.col.feed": "Feed",
  "settings.rssHistory.col.item": "Element",
  "settings.rssHistory.col.rule": "Regel",
  "settings.rssHistory.col.when": "Wann",
  "settings.rssHistory.couldNotAdd": "Es konnte nicht hinzugefügt werden",
  "settings.rssHistory.empty": "Aus einem Feed wurde noch nichts hinzugefügt.",
  "settings.rssHistory.notAdded": "Nicht hinzugefügt",
  "settings.rssHistory.sub":
    "Jedes von einem Feed hinzugefügte Element wird gemerkt, damit es nie zweimal hinzugefügt wird, auch wenn der Feed es erneut auflistet.",
  "settings.rssHistory.title": "Übernommene Elemente",
  "settings.rssHistory.what": "die übernommenen Elemente",
  "settings.rssPane.addFeed": "Feed hinzufügen",
  "settings.rssPane.added": "{n} hinzugefügt",
  "settings.rssPane.changeFailed": "{name} konnte nicht geändert werden",
  "settings.rssPane.col.actions": "Aktionen",
  "settings.rssPane.col.every": "Alle",
  "settings.rssPane.col.feed": "Feed",
  "settings.rssPane.col.lastFetch": "Letzter Abruf",
  "settings.rssPane.col.on": "An",
  "settings.rssPane.col.rules": "Regeln",
  "settings.rssPane.couldNotBeRead": "konnte nicht gelesen werden",
  "settings.rssPane.edit.aria": "{name} bearbeiten",
  "settings.rssPane.empty":
    "Noch keine Feeds. Fügen Sie die RSS-Adresse eines Indexers hinzu und geben Sie ihm dann Regeln, was übernommen werden soll.",
  "settings.rssPane.enable.aria": "{name} aktivieren",
  "settings.rssPane.fetchAll": "Alle jetzt abrufen",
  "settings.rssPane.fetchFailed": "{name} konnte nicht abgerufen werden",
  "settings.rssPane.fetchNow.aria": "{name} jetzt abrufen",
  "settings.rssPane.fetchStartFailed":
    "Der Abruf konnte nicht gestartet werden",
  "settings.rssPane.fetchingAll": "Alle Feeds werden abgerufen",
  "settings.rssPane.fetchingAll.body":
    "Die Ergebnisse erscheinen gleich in der Liste.",
  "settings.rssPane.noRules": "Keine",
  "settings.rssPane.notFetched": "Noch nicht abgerufen",
  "settings.rssPane.read": "{name} gelesen",
  "settings.rssPane.readResult":
    "{items, plural, one {# Element} other {# Elemente}}, {taken} hinzugefügt.",
  "settings.rssPane.seeded":
    "{count, plural, one {# Element} other {# Elemente}} als gesehen markiert. Alles Neue wird ab jetzt gegen die Regeln geprüft.",
  "settings.rssPane.status.items":
    "{count, plural, one {# Element} other {# Elemente}} · {time}",
  "settings.rssPane.statusError": "Fehler",
  "settings.rssPane.sub":
    "Gonzo liest jeden Feed in seinem Intervall und fügt die Elemente hinzu, die seine Regeln akzeptieren. Ein Element, das keine Akzeptieren-Regel übernimmt, wird ignoriert, ein Feed ohne Regeln fügt also nichts hinzu. Beim ersten Abruf eines Feeds gilt als gesehen, was er auflistet.",
  "settings.rssPane.title": "RSS-Feeds",
  "settings.rssPane.unavailable": "RSS-Feeds sind nicht verfügbar",
  "settings.rssPane.unreadable": "{name} konnte nicht gelesen werden",
  "settings.rssPane.what": "die RSS-Feeds",
  "settings.rssPreview.caption": "Elemente im Feed",
  "settings.rssPreview.col.age": "Alter",
  "settings.rssPreview.col.decidedBy": "Entschieden durch",
  "settings.rssPreview.col.fetchNow": "Ein Abruf jetzt",
  "settings.rssPreview.col.item": "Element",
  "settings.rssPreview.col.size": "Größe",
  "settings.rssPreview.empty":
    "Starten Sie die Vorschau, um die Elemente des Feeds gegen die gespeicherten Regeln zu sehen.",
  "settings.rssPreview.ignored": " · Ignoriert: {count}",
  "settings.rssPreview.notAdded": "Nicht hinzugefügt",
  "settings.rssPreview.remembered.failed": "Konnte nicht hinzugefügt werden",
  "settings.rssPreview.remembered.seen": "Vor dem Lauf der Regeln gesehen",
  "settings.rssPreview.remembered.taken": "Bereits hinzugefügt",
  "settings.rssPreview.rule": "Regel {n}: {count}",
  "settings.rssPreview.run": "Vorschau starten",
  "settings.rssPreview.runAgain": "Erneut starten",
  "settings.rssPreview.sub":
    "Liest den Feed jetzt und zeigt, was jede Regel mit jedem Element tun würde. Es wird nichts hinzugefügt.",
  "settings.rssPreview.summary":
    "{total, plural, one {# Element} other {# Elemente}}, {would} würden hinzugefügt. ",
  "settings.rssPreview.title": "Vorschau",
  "settings.rssPreview.wouldAdd": "Würde hinzugefügt",
  "settings.rssRules.accepted":
    "Was ein akzeptiertes Element erhält, anstelle der eigenen Einstellungen des Feeds. Lassen Sie ein Feld unverändert, um sie zu behalten.",
  "settings.rssRules.action": "Aktion",
  "settings.rssRules.addPaused": "Den Auftrag pausiert hinzufügen",
  "settings.rssRules.addRule": "Regel hinzufügen",
  "settings.rssRules.addTitle": "Eine Regel zu {name} hinzufügen",
  "settings.rssRules.added": "Regel hinzugefügt",
  "settings.rssRules.caption": "Regeln von {name}",
  "settings.rssRules.category": "Kategorie",
  "settings.rssRules.category.feed": "Die Kategorie des Feeds",
  "settings.rssRules.categoryMatches": "Kategorie entspricht",
  "settings.rssRules.categoryMatches.hint":
    "Die eigene Kategorie des Feeds, etwa TV > HD. Gleiche Syntax",
  "settings.rssRules.col.action": "Aktion",
  "settings.rssRules.col.actions": "Aktionen",
  "settings.rssRules.col.drag": "Ziehen",
  "settings.rssRules.col.gets": "Es erhält",
  "settings.rssRules.col.matches": "Wenn das Element passt",
  "settings.rssRules.default":
    "Jedes Element, das keine Akzeptieren-Regel übernommen hat",
  "settings.rssRules.defaultNoRules":
    "Jedes Element, das keine Akzeptieren-Regel übernommen hat. Dieser Feed hat keine Regeln, fügt also nichts hinzu",
  "settings.rssRules.delete": "Regel {n} löschen",
  "settings.rssRules.deleteFailed": "Die Regel konnte nicht gelöscht werden",
  "settings.rssRules.deleted": "Regel {n} gelöscht",
  "settings.rssRules.editTitle": "Regel bearbeiten",
  "settings.rssRules.hoursError": "Geben Sie ganze Stunden ein.",
  "settings.rssRules.ignore": "Ignorieren",
  "settings.rssRules.largest": "Größte Größe",
  "settings.rssRules.moveDown": "Regel {n} nach unten",
  "settings.rssRules.moveUp": "Regel {n} nach oben",
  "settings.rssRules.name": "Name (optional)",
  "settings.rssRules.name.placeholder": "1080p-Folgen",
  "settings.rssRules.oldest": "Ältestens, in Stunden",
  "settings.rssRules.oldest.hint":
    "Ein Element ohne Datum im Feed besteht nicht",
  "settings.rssRules.priority": "Priorität",
  "settings.rssRules.priority.feed": "Die Priorität des Feeds",
  "settings.rssRules.reorderFailed":
    "Die Regeln konnten nicht umsortiert werden",
  "settings.rssRules.saveFailed": "Die Regel konnte nicht gespeichert werden",
  "settings.rssRules.saveRule": "Regel speichern",
  "settings.rssRules.saved": "Regel gespeichert",
  "settings.rssRules.sizeError":
    "Geben Sie eine Größe wie 500 MB oder 2 GB ein.",
  "settings.rssRules.smallest": "Kleinste Größe",
  "settings.rssRules.smallest.hint":
    "Ein Element ohne Größe im Feed besteht keinen Größentest",
  "settings.rssRules.sub":
    "Regeln laufen von oben nach unten. Die erste passende Akzeptieren- oder Ablehnen-Regel entscheidet. Eine Verlangen-Regel überspringt das Element, sofern es nicht passt, und geht sonst zur nächsten Regel weiter. Ein Element, das keine Akzeptieren-Regel übernimmt, wird ignoriert. Zum Umsortieren ziehen.",
  "settings.rssRules.syntax":
    "Ein Platzhalter (* beliebiger Text, ? ein Zeichen), der auf den gesamten Wert passt, oder re: und ein regulärer Ausdruck, der auf einen Teil passt. Die Groß-/Kleinschreibung wird ignoriert",
  "settings.rssRules.title": "Regeln · {name}",
  "settings.rssRules.titleMatches": "Titel entspricht",
  "settings.rssRules.what": "die Regeln",
  "settings.settings.backUpNow": "Jetzt sichern",
  "settings.settings.backupFailed": "Die Sicherung ist fehlgeschlagen",
  "settings.settings.backupMade": "Sicherung erstellt",
  "settings.settings.backupMade.body":
    "{name} steht in der Liste unter „Sicherung und Import“.",
  "settings.settings.eyebrow": "Konfiguration",
  "settings.settings.importIni": "sabnzbd.ini importieren",
  "settings.settings.notBuilt": "Dieser Bereich ist noch nicht gebaut.",
  "settings.settings.sub":
    "Änderungen gelten beim Speichern; jeder Abschnitt zeigt, was er betrifft",
  "settings.settings.title": "Einstellungen",
  "settings.notifLog.event.debridPremium": "Debrid-Premium läuft aus",
  "settings.notifLog.event.seedingGoal": "Seeding-Ziel erreicht",
  "settings.notifLog.event.killSwitch": "Torrent-Kill-Switch",
  "settings.notifLog.event.sourceDown": "Quelle ausgefallen oder wieder da",
} satisfies Record<keyof typeof settingsB, string>;
