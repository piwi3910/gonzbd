import type { settingsA } from "../en/settingsA.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSettingsA = {
  "settings.general.title": "Allgemein",
  "settings.general.description":
    "Wie sich diese Installation nennt und wie sie die Uhrzeit bestimmt",
  "settings.general.what": "die allgemeinen Einstellungen",
  "settings.general.save": "Allgemeine Einstellungen speichern",
  "settings.general.saved": "Allgemeine Einstellungen gespeichert",
  "settings.general.baseUrlRestart":
    "Die Basis-URL gilt nach einem Neustart von Gonzo",
  "settings.general.restartTitle":
    "Gonzo neu starten, um die Basis-URL anzuwenden",
  "settings.general.restartBody":
    "Gonzo wird jetzt unter {running} ausgeliefert; die gespeicherte Basis-URL ist {saved}.",
  "settings.general.instanceName": "Name der Instanz",
  "settings.general.instanceName.hint":
    "Wird im Titel des Browser-Tabs angezeigt",
  "settings.general.timeZone": "Zeitzone",
  "settings.general.timeZone.hint":
    "Die Zeitzone des Zeitplaners: Zeitplanregeln, Urlaube und die nächtliche Sicherung verwenden sie ebenfalls. Gilt sofort",
  "settings.general.timeZone.now": "Aktuelle Uhrzeit in der Zeitzone",
  "settings.general.useHost": "Zeitzone des Container-Hosts verwenden",
  "settings.general.useHost.hint":
    "Der Zone des Hosts oder Containers folgen (die Variable TZ, sonst /etc/localtime), statt eine auszuwählen. Sie ist jetzt {zone}",
  "settings.general.startPaused": "Neue Downloads pausiert starten",
  "settings.general.startPaused.hint":
    "Downloads aus der Web-App, der Browser-Erweiterung oder der nativen API warten in der Warteschlange, bis du sie fortsetzt, sofern die Anfrage nichts anderes angibt. Downloads über die SABnzbd- und qBittorrent-kompatiblen APIs, RSS-Feeds und der überwachte Ordner starten weiterhin sofort",
  "settings.general.allowUnsignedPlugins": "Nicht signierte Plugins erlauben",
  "settings.general.allowUnsignedPlugins.hint":
    "Aus: Ein Plugin lässt sich nur aus einem Paket installieren oder aktualisieren, das mit einem vertrauenswürdigen Schlüssel signiert ist. Bereits installierte Plugins laufen weiter",
  "settings.general.baseUrl": "Basis-URL",
  "settings.general.baseUrl.provisioned":
    "Mit GONZO_BASE_URL oder in der Konfigurationsdatei gesetzt; ändern Sie sie dort",
  "settings.general.baseUrl.hint":
    "Der Pfad, unter dem Gonzo ausgeliefert wird, etwa /gonzo. Leer liefert im Stamm aus. Gilt nach einem Neustart",
  "settings.general.speedUnits": "Geschwindigkeitseinheiten",
  "settings.general.speedUnits.hint":
    "Jede Geschwindigkeit wird in Bytes (KiB/s, MiB/s, GiB/s) oder in Bits (Kbit/s, Mbit/s, Gbit/s) angezeigt und eingegeben, je nachdem, wie Ihre Leitung verkauft wird. 1 Mbit/s sind 1.000.000 Bits pro Sekunde. Ihre eigene Wahl, gespeichert, sobald Sie sie treffen",
  "settings.general.speedUnits.bytes": "Bytes (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Geschwindigkeitseinheiten gespeichert",
  "settings.general.language": "Sprache",
  "settings.general.language.hint":
    "Die Sprache der Oberfläche. „Automatisch“ folgt Ihrem Browser. Ihre eigene Wahl, gespeichert, sobald Sie sie treffen. Meldungen, die der Server schreibt, etwa der genaue Grund eines Auftragsfehlers, bleiben auf Englisch",
  "settings.general.language.auto": "Automatisch (Browser)",
  "settings.general.language.saved": "Sprache gespeichert",
  "settings.panes.general": "Allgemein",
  "settings.panes.downloads": "Downloads",
  "settings.panes.storage": "Speicher und Kategorien",
  "settings.panes.pp": "Nachbearbeitung",
  "settings.panes.integrations": "API-Zugriff",
  "settings.panes.notifications": "Benachrichtigungen",
  "settings.panes.webhooks": "Drittanbieter-Integrationen",
  "settings.panes.app": "Smartphone- und Desktop-App",
  "settings.panes.metrics": "Metriken",
  "settings.panes.watch": "Überwachter Ordner",
  "settings.panes.rss": "RSS-Feeds",
  "settings.panes.users": "Benutzer",
  "settings.panes.network": "Netzwerk und Proxy",
  "settings.panes.backup": "Sicherung und Import",
  "settings.panes.appearance": "Darstellung",
  "settings.panes.about": "Info und Updates",
  "settings.panes.settings": "Einstellungen",
  "settings.panes.group.core": "Kern",
  "settings.panes.group.connect": "Verbinden",
  "settings.panes.group.security": "Sicherheit",
  "settings.panes.group.system": "System",
  "settings.common.loadingWhat": "{what} werden geladen",
  "settings.common.couldNotLoad": "{what} konnten nicht geladen werden",
  "settings.common.notAvailableYet": "{title} ist noch nicht verfügbar",
  "settings.aboutPane.checkOff": "Die Prüfung ist aus",
  "settings.aboutPane.notChecked": "Noch nicht geprüft",
  "settings.aboutPane.firstCheck": "Die erste Prüfung läuft in Kürze",
  "settings.aboutPane.available": "Version {latest} ist verfügbar",
  "settings.aboutPane.upToDate": "Sie sind auf dem neuesten Stand ({version})",
  "settings.aboutPane.noInfo": "Noch keine Release-Informationen",
  "settings.aboutPane.releaseNotes": "Release-Notes",
  "settings.aboutPane.lastChecked": "Zuletzt geprüft {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Zuletzt geprüft {when}; der Release-Server war nicht erreichbar",
  "settings.aboutPane.what": "die Versionsdetails",
  "settings.aboutPane.checkOn": "Update-Prüfung eingeschaltet",
  "settings.aboutPane.checkTurnedOff": "Update-Prüfung ausgeschaltet",
  "settings.aboutPane.alertTitle": "Gonzo {latest} ist verfügbar",
  "settings.aboutPane.alertBody": "Sie verwenden {version}.",
  "settings.aboutPane.backUpNow": "Jetzt sichern",
  "settings.aboutPane.backUpPassphrase": "Mit Passphrase sichern",
  "settings.aboutPane.installsNothing":
    "Gonzo installiert selbst nichts. Sichern Sie zuerst und stellen Sie dann das neue Image selbst bereit.",
  "settings.aboutPane.version.title": "Version",
  "settings.aboutPane.version.description": "Der aktuell laufende Build",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Build-Datum",
  "settings.aboutPane.goVersion": "Go-Version",
  "settings.aboutPane.platform": "Plattform",
  "settings.aboutPane.data.title": "Datenquellen",
  "settings.aboutPane.data.description":
    "Daten, die mit Gonzo ausgeliefert werden, mit der Namensnennung, die ihre Lizenz verlangt.",
  "settings.aboutPane.geoCredit": "IP-Geolokalisierung von {source}",
  "settings.aboutPane.geo": "IP zu Land",
  "settings.aboutPane.geo.hint":
    "Ordnet Torrent-Peers einem Land zu, ohne einen externen Dienst zu fragen. Lizenz: CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Datenbank von {month}",
  "settings.aboutPane.geoMissing": "In diesem Build nicht enthalten",
  "settings.aboutPane.updates.title": "Updates",
  "settings.aboutPane.updates.description":
    "Erfahren Sie, wenn ein neues Release veröffentlicht wird",
  "settings.aboutPane.check": "Nach neuen Releases suchen",
  "settings.aboutPane.check.hint":
    "Standardmäßig aus. Wenn an, fragt Gonzo einmal täglich die GitHub-Releases des Projekts ab, über den ausgehenden Proxy, falls einer gesetzt ist. Die Anfrage enthält nur gonzo/<version>; nichts über Sie oder diese Installation. Schalten Sie unter Benachrichtigungen das Ereignis „Update verfügbar“ ein, um informiert zu werden",
  "settings.aboutPane.latest": "Neuestes Release",
  "settings.appearancePane.theme.system": "System",
  "settings.appearancePane.theme.light": "Hell",
  "settings.appearancePane.theme.dark": "Dunkel",
  "settings.appearancePane.density.comfortable": "Großzügig",
  "settings.appearancePane.density.compact": "Kompakt",
  "settings.appearancePane.saved": "Darstellung gespeichert",
  "settings.appearancePane.title": "Darstellung",
  "settings.appearancePane.description":
    "Wie Gonzo für Sie aussieht. Jeder Benutzer behält seine eigene",
  "settings.appearancePane.save": "Darstellung speichern",
  "settings.appearancePane.footerNote": "Mit Ihrem Konto gespeichert",
  "settings.appearancePane.theme": "Design",
  "settings.appearancePane.theme.hint":
    "„System“ folgt der Hell-/Dunkel-Einstellung dieses Geräts",
  "settings.appearancePane.density": "Dichte",
  "settings.appearancePane.density.hint":
    "Kompakt zeigt mehr Zeilen auf einem Bildschirm",
  "settings.appearancePane.showResources":
    "CPU und Speicher in der oberen Leiste anzeigen",
  "settings.appearancePane.showResources.hint":
    "Neben der Download-Geschwindigkeit, auf breiten Bildschirmen; öffnet die Diagnose",
  "settings.appearancePane.showTorrentFiles":
    "Dateien beim Hinzufügen eines Torrents auswählen",
  "settings.appearancePane.showTorrentFiles.hint":
    "Der Dialog „Download hinzufügen“ zeigt die Dateien eines Torrents oder eines Magnet-Links, sobald dessen Metadaten da sind. Aus: Es werden alle Dateien hinzugefügt, außer denen, die die Regeln für unerwünschte Endungen auslassen, wie beim Hinzufügen über die API.",
  "settings.appSection.qrTooLong": "Die Adresse ist für einen QR-Code zu lang.",
  "settings.appSection.loadFailed":
    "Die Push-Einstellungen konnten nicht geladen werden",
  "settings.appSection.pushOn": "Push ist für dieses Gerät an",
  "settings.appSection.pushOnBody": "{device} erhält Benachrichtigungen.",
  "settings.appSection.pushOff": "Push ist für dieses Gerät aus",
  "settings.appSection.turnOnFailed": "Push konnte nicht eingeschaltet werden",
  "settings.appSection.turnOffFailed": "Push konnte nicht ausgeschaltet werden",
  "settings.appSection.testSent":
    "Test an {count, plural, one {# Gerät} other {# Geräte}} gesendet",
  "settings.appSection.testPartial":
    "Der Test erreichte {sent} von {total} Geräten",
  "settings.appSection.testPartialBody":
    "Ein Gerät, das unerreichbar bleibt, wird entfernt, sobald sein Push-Dienst meldet, dass es abgelaufen ist.",
  "settings.appSection.testFailed": "Der Test-Push ist fehlgeschlagen",
  "settings.appSection.removed": "{device} entfernt",
  "settings.appSection.removeFailed": "{device} konnte nicht entfernt werden",
  "settings.appSection.quietSaved": "Ruhezeiten gespeichert",
  "settings.appSection.quietOff": "Ruhezeiten ausgeschaltet",
  "settings.appSection.noDevice":
    "Kein Gerät ist angemeldet. Schalten Sie es ein, um hier Benachrichtigungen zu erhalten.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# Gerät} other {# Geräte}} angemeldet · {names}",
  "settings.appSection.title": "Smartphone- und Desktop-App",
  "settings.appSection.description":
    "Gonzo über den Browser installieren; kein App Store",
  "settings.appSection.install": "Als App installieren",
  "settings.appSection.install.hint":
    "Öffnen Sie diese Seite auf Ihrem Smartphone und wählen Sie „Zum Home-Bildschirm“",
  "settings.appSection.showQr": "QR-Code anzeigen",
  "settings.appSection.push": "Push-Benachrichtigungen",
  "settings.appSection.sendTest": "Test senden",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Ruhezeiten",
  "settings.appSection.quiet.hint":
    "Kein Push zwischen diesen Zeiten, außer bei Fehlern",
  "settings.appSection.thisDevice": "{device} (dieses Gerät)",
  "settings.appSection.lastPush": "letzter Push {time}",
  "settings.appSection.lastPushFailed": "letzter Push fehlgeschlagen: {error}",
  "settings.appSection.noAnswer": "keine Antwort",
  "settings.appSection.noPushYet": "noch kein Push gesendet",
  "settings.appSection.removeDevice": "{device} entfernen",
  "settings.appSection.qr.description":
    "Scannen Sie dies mit der Kamera Ihres Smartphones und wählen Sie dann „Zum Home-Bildschirm“.",
  "settings.appSection.qr.aria": "QR-Code für {address}",
  "settings.appSection.notHttps":
    "Diese Adresse ist nicht HTTPS, daher installiert ein Smartphone sie als Lesezeichen und kann keinen Push empfangen. Öffnen Sie Gonzo über HTTPS für die volle App.",
  "settings.backupKeyCard.copied": "Sicherungsschlüssel kopiert",
  "settings.backupKeyCard.couldNotCopy": "Kopieren nicht möglich",
  "settings.backupKeyCard.couldNotShow":
    "Der Sicherungsschlüssel konnte nicht angezeigt werden",
  "settings.backupKeyCard.copyByHand":
    "Markieren Sie den Schlüssel und kopieren Sie ihn von Hand.",
  "settings.backupKeyCard.title": "Sicherungsschlüssel",
  "settings.backupKeyCard.keyId": "Schlüssel-ID {id}",
  "settings.backupKeyCard.download": "Herunterladen",
  "settings.backupKeyCard.keepCopy":
    "Bewahren Sie eine Kopie an anderer Stelle auf",
  "settings.backupKeyCard.keepCopy.body":
    "Speichern Sie diesen Schlüssel außerhalb dieses Servers, zum Beispiel in einem Passwortmanager. Damit versiegelte Sicherungen lassen sich ohne ihn nicht auf einem anderen Rechner oder nach Verlust des Statusordners wiederherstellen.",
  "settings.backupKeyCard.sub":
    "Jede Sicherung enthält die Geheimnisse, verschlüsselt mit dem Sicherungsschlüssel dieser Instanz",
  "settings.backupKeyCard.showButton": "Sicherungsschlüssel anzeigen",
  "settings.backupKeyCard.keyIdNote": "Schlüssel-ID",
  "settings.backupKeyCard.note":
    "Bewahren Sie eine Kopie des Schlüssels an einem anderen Ort als diesem Server auf. Ohne ihn lassen sich die Geheimnisse einer Sicherung nicht auf einem anderen Rechner oder nach Verlust des Statusordners wiederherstellen. Eine mit einer Passphrase versiegelte Sicherung braucht stattdessen diese Passphrase.",
  "settings.backup.kind.manual": "Manuell",
  "settings.backup.kind.nightly": "Nächtlich",
  "settings.backup.kind.before_upgrade": "Vor Upgrade",
  "settings.backup.kind.before_import": "Vor Import",
  "settings.backup.kind.before_restore": "Vor Wiederherstellung",
  "settings.backup.today": "Heute {time}",
  "settings.backup.yesterday": "Gestern {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} und {count} weitere",
  "settings.backup.cmp.counts": "{backup} in der Sicherung · {now} jetzt",
  "settings.backup.cmp.wouldBeRemoved": "{names} würden entfernt",
  "settings.backup.cmp.wouldComeBack": "{names} kämen zurück",
  "settings.backup.cmp.keysChanged":
    "{backup} in der Sicherung · {now} jetzt: {changed} würden sich ändern",
  "settings.backup.cmp.catsChanged":
    "{backup} in der Sicherung · {now} jetzt, {changed} geändert",
  "settings.backup.cmp.history":
    "{backup} Zeilen in der Sicherung · {now} jetzt",
  "settings.backup.cmp.servers": "Server",
  "settings.backup.cmp.categories": "Kategorien",
  "settings.backup.cmp.apiKeys": "API-Schlüssel",
  "settings.backup.cmp.historyLabel": "Verlauf",
  "settings.backupPane.step.check": "Datei prüfen",
  "settings.backupPane.step.compare": "Vergleichen",
  "settings.backupPane.step.restore": "Wiederherstellen",
  "settings.backupPane.step.recheck": "Warteschlange neu prüfen",
  "settings.backupPane.passphrase.tooShort":
    "Verwenden Sie mindestens {min} Zeichen.",
  "settings.backupPane.passphrase.mismatch":
    "Die beiden Passphrasen stimmen nicht überein.",
  "settings.backupPane.passphrase.title": "Mit einer Passphrase versiegeln",
  "settings.backupPane.passphrase.confirm": "Mit Passphrase sichern",
  "settings.backupPane.passphrase.note":
    "Serverpasswörter und API-Schlüssel in dieser Sicherung werden mit einem aus dieser Passphrase erzeugten Schlüssel verschlüsselt, anstelle des Sicherungsschlüssels dieser Instanz, damit sich die Sicherung auf einem anderen Rechner wiederherstellen lässt. Gonzo speichert sie nicht: Ohne sie lassen sich diese Geheimnisse nicht wiederherstellen. Alles andere in der Sicherung ist nicht verschlüsselt.",
  "settings.backupPane.passphrase": "Passphrase",
  "settings.backupPane.passphrase.repeat": "Passphrase wiederholen",
  "settings.backupPane.made": "Sicherung erstellt",
  "settings.backupPane.madeSealed":
    "{name} (Geheimnisse mit Ihrer Passphrase versiegelt)",
  "settings.backupPane.failed": "Die Sicherung ist fehlgeschlagen",
  "settings.backupPane.couldNotDownload": "Herunterladen nicht möglich",
  "settings.backupPane.deleted": "Sicherung gelöscht",
  "settings.backupPane.couldNotDelete": "Löschen nicht möglich",
  "settings.backupPane.restored": "Sicherung wiederhergestellt",
  "settings.backupPane.title": "Sicherungen",
  "settings.backupPane.sub":
    "Einstellungen, Server, Schlüssel, Kategorien, Zeitpläne und Verlauf, mit den Geheimnissen verschlüsselt durch den Sicherungsschlüssel dieser Instanz. Nie die Downloads selbst.",
  "settings.backupPane.sealInstead":
    "Stattdessen mit einer Passphrase versiegeln",
  "settings.backupPane.backUpNow": "Jetzt sichern",
  "settings.backupPane.what": "die Sicherungen",
  "settings.backupPane.empty":
    "Noch keine Sicherungen. „Jetzt sichern“ erstellt die erste.",
  "settings.backupPane.newestFirst": "Sicherungen, neueste zuerst",
  "settings.backupPane.col.file": "Datei",
  "settings.backupPane.col.made": "Erstellt",
  "settings.backupPane.col.size": "Größe",
  "settings.backupPane.col.kind": "Art",
  "settings.backupPane.col.actions": "Aktionen",
  "settings.backupPane.downloadFile": "{name} herunterladen",
  "settings.backupPane.restoreFile": "{name} wiederherstellen",
  "settings.backupPane.deleteFile": "{name} löschen",
  "settings.backupPane.restoreTitle": "{name} wiederherstellen?",
  "settings.backupPane.restoreMeta": "Erstellt {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Wiederherstellen",
  "settings.backupPane.checking": "Die Datei wird geprüft…",
  "settings.backupPane.cannotRestore":
    "Diese Sicherung kann nicht wiederhergestellt werden",
  "settings.backupPane.pauseTitle":
    "Downloads pausieren während der Wiederherstellung",
  "settings.backupPane.pauseBody":
    "Etwa {seconds} Sekunden. Aufträge, die jetzt in der Warteschlange sind, bleiben erhalten und werden danach neu geprüft; Dateien auf dem Datenträger werden nicht angetastet. Zuvor wird eine Sicherung des aktuellen Zustands erstellt.",
  "settings.backupPane.plainTitle": "Diese Sicherung enthält Geheimnisse",
  "settings.backupPane.plainBody":
    "Serverpasswörter und API-Schlüssel liegen im Klartext in der Datei, nicht verschlüsselt. Sie wurde von einem älteren Gonzo erstellt. Die Wiederherstellung ersetzt die derzeit verwendeten.",
  "settings.backupPane.secretsBackTitle": "Die Geheimnisse kommen auch zurück",
  "settings.backupPane.secretsBackBody":
    "Sie sind mit dem Sicherungsschlüssel dieser Instanz verschlüsselt, daher werden Serverpasswörter und API-Schlüssel ohne Rückfrage wiederhergestellt.",
  "settings.backupPane.keyForSecrets": "Sicherungsschlüssel für Geheimnisse",
  "settings.backupPane.keyForSecrets.placeholder":
    "Fügen Sie den Sicherungsschlüssel ein oder lassen Sie das Feld leer, um alles außer den Geheimnissen wiederherzustellen",
  "settings.backupPane.passForSecrets": "Passphrase für Geheimnisse",
  "settings.backupPane.passForSecrets.placeholder":
    "Leer lassen, um alles außer den Geheimnissen wiederherzustellen",
  "settings.backupPane.restoring":
    "Wird wiederhergestellt. Downloads sind pausiert, bis es fertig ist.",
  "settings.backupPane.doneTitle": "Wiederhergestellt",
  "settings.backupPane.doneBody":
    "Eine Sicherung des vorherigen Zustands ist {previous}. {count, plural, one {# Auftrag in der Warteschlange wurde} other {# Aufträge in der Warteschlange wurden}} neu geprüft{pause, select, paused {; Downloads bleiben pausiert, wie sie waren.} resumed {; Downloads wurden fortgesetzt.} other {.}}{secrets, select, restored { Die Serverpasswörter und API-Schlüssel wurden aus der Sicherung wiederhergestellt.} kept { Die zuvor verwendeten Serverpasswörter und API-Schlüssel wurden beibehalten.} other {}}",
  "settings.backupPane.keptWord": "erhalten",
  "settings.backupPane.deleteTitle": "{name} löschen?",
  "settings.backupPane.deleteButton": "Sicherung löschen",
  "settings.backupPane.deleteBody":
    "Das Archiv wird von diesem Server entfernt. Heruntergeladene Dateien sind nicht betroffen.",
  "settings.backupPane.auto.what":
    "die Einstellungen der automatischen Sicherung",
  "settings.backupPane.auto.timeError":
    "Verwenden Sie HH:MM im 24-Stunden-Format, zum Beispiel 12:00.",
  "settings.backupPane.auto.daysError":
    "Geben Sie eine ganze Zahl von Tagen ein, 1 oder mehr.",
  "settings.backupPane.auto.folderError":
    "Verwenden Sie einen absoluten Pfad, der mit / beginnt.",
  "settings.backupPane.auto.saved": "Automatische Sicherungen gespeichert",
  "settings.backupPane.auto.title": "Automatische Sicherungen",
  "settings.backupPane.auto.saveAria": "Automatische Sicherungen speichern",
  "settings.backupPane.auto.nightly": "Nächtlich um",
  "settings.backupPane.auto.nightly.hint":
    "Leer lassen für keine nächtliche Sicherung. Wird auch vor jedem Import und jeder Wiederherstellung erstellt",
  "settings.backupPane.auto.timeAria": "Zeit der Sicherung",
  "settings.backupPane.auto.keep": "Aufbewahren für",
  "settings.backupPane.auto.keep.hint":
    "Tage, die eine nächtliche Sicherung aufbewahrt wird; manuelle Sicherungen bleiben, bis Sie sie löschen",
  "settings.backupPane.auto.daysAria": "Aufbewahrungstage",
  "settings.backupPane.auto.folder": "Ordner",
  "settings.backupPane.auto.folder.hint":
    "Auf dem Statusvolume, sofern Sie keinen anderen wählen",
  "settings.backupPane.auto.folderAria": "Sicherungsordner",
  "settings.backupPane.import.none": "Noch kein Import.",
  "settings.backupPane.import.rolledBack": "zurückgesetzt",
  "settings.backupPane.import.rollbackKept": "Rollback-Kopie aufbewahrt",
  "settings.backupPane.import.noRollback":
    "kann nicht mehr zurückgesetzt werden",
  "settings.backupPane.import.last":
    "Letzter Import {when} · {servers} Server, {keys} Schlüssel, {categories} Kategorien · {state}",
  "settings.backupPane.import.loadFailed":
    "Der letzte Import konnte nicht geladen werden.",
  "settings.backupPane.import.title": "Aus SABnzbd importieren",
  "settings.backupPane.import.sub":
    "Server, Schlüssel, Kategorien und Pfade; nie die Warteschlange oder der Verlauf",
  "settings.backupPane.import.open": "Import öffnen",
  "settings.categoriesCard.noCap": "Kein Limit",
  "settings.categoriesCard.custom": "Benutzerdefiniert…",
  "settings.categoriesCard.aliases.tooMany":
    "Eine Kategorie nimmt höchstens 50 Aliasse an.",
  "settings.categoriesCard.aliases.tooLong":
    "„{alias}…“ ist länger als 100 Zeichen.",
  "settings.categoriesCard.aliases.twice": "„{alias}“ ist doppelt aufgeführt.",
  "settings.categoriesCard.couldNotReorder": "Umsortieren nicht möglich",
  "settings.categoriesCard.nameRequired":
    "Geben Sie einen Namen für die Kategorie ein, etwa tv oder movies.",
  "settings.categoriesCard.nameExists":
    "Eine Kategorie mit diesem Namen existiert. Bearbeiten Sie sie in der Liste.",
  "settings.categoriesCard.capError":
    "Geben Sie eine Geschwindigkeit in {unit} ein, etwa {example}.",
  "settings.categoriesCard.saved": "Kategorie {name} gespeichert",
  "settings.categoriesCard.deleted": "Kategorie {name} gelöscht",
  "settings.categoriesCard.moved":
    "{count, plural, one {# Auftrag} other {# Aufträge}} nach {target} verschoben.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# Auftrag} other {# Aufträge}} in die Standardkategorie verschoben.",
  "settings.categoriesCard.couldNotDelete":
    "{name} konnte nicht gelöscht werden",
  "settings.categoriesCard.what": "die Kategorien",
  "settings.categoriesCard.title": "Kategorien",
  "settings.categoriesCard.sub":
    "Die Reihenfolge bestimmt den Vorrang, wenn ein Auftrag zu mehreren passt; zum Umsortieren ziehen. Apps, die die API nutzen, wählen eine Kategorie über den Namen.",
  "settings.categoriesCard.add": "Kategorie hinzufügen",
  "settings.categoriesCard.byPrecedence":
    "Kategorien in der Reihenfolge ihres Vorrangs",
  "settings.categoriesCard.col.order": "Reihenfolge",
  "settings.categoriesCard.col.category": "Kategorie",
  "settings.categoriesCard.col.folder": "Ordner",
  "settings.categoriesCard.col.priority": "Priorität",
  "settings.categoriesCard.col.pp": "Nachbearbeitung",
  "settings.categoriesCard.col.cap": "Tempolimit",
  "settings.categoriesCard.col.unpack": "Entpacken",
  "settings.categoriesCard.col.actions": "Aktionen",
  "settings.categoriesCard.defaultChip": "* Standard",
  "settings.categoriesCard.completeFolder": "(Ordner für fertige Downloads)",
  "settings.categoriesCard.directUnpack": "Direktes Entpacken",
  "settings.categoriesCard.editCategory": "Kategorie {name} bearbeiten",
  "settings.categoriesCard.deleteCategory": "Kategorie {name} löschen",
  "settings.categoriesCard.newCategory": "Neue Kategorie",
  "settings.categoriesCard.editTitle": "Kategorie bearbeiten · {name}",
  "settings.categoriesCard.defaultWord": "Standard",
  "settings.categoriesCard.editor.description":
    "Gilt für neue Aufträge; laufende Aufträge behalten ihre Einstellungen",
  "settings.categoriesCard.moveUp": "Nach oben",
  "settings.categoriesCard.moveDown": "Nach unten",
  "settings.categoriesCard.saveAria": "Kategorie speichern",
  "settings.categoriesCard.name": "Name",
  "settings.categoriesCard.name.defaultHint":
    "Die Standardkategorie kann nicht umbenannt oder gelöscht werden",
  "settings.categoriesCard.name.hint":
    "Eine Kategorie kann nicht umbenannt werden; löschen Sie sie und fügen Sie eine neue hinzu",
  "settings.categoriesCard.outputFolder": "Ausgabeordner",
  "settings.categoriesCard.outputFolder.hint":
    "Innerhalb des Ordners für fertige Downloads",
  "settings.categoriesCard.defaultPriority": "Standardpriorität",
  "settings.categoriesCard.capLabel": "Tempolimit für diese Kategorie",
  "settings.categoriesCard.capHint": "Das globale Limit gilt weiterhin",
  "settings.categoriesCard.customCap":
    "Benutzerdefiniertes Tempolimit ({unit})",
  "settings.categoriesCard.pp": "Nachbearbeitung",
  "settings.categoriesCard.encrypted": "Verschlüsselte Archive",
  "settings.categoriesCard.duplicates": "Duplikate",
  "settings.categoriesCard.followDefault": "Dem Standard folgen ({value})",
  "settings.categoriesCard.debrid": "Torrents an Debrid senden",
  "settings.categoriesCard.debrid.none": "Debrid nicht verwenden",
  "settings.categoriesCard.debrid.hint":
    "Torrents und Magnet-Links dieser Kategorie gehen an dieses Debrid-Konto, statt abgelehnt zu werden.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Sendet die NZB und ihren Namen an TorBox, das sie abruft und die Dateien über HTTPS bereitstellt. Der Fallback tut das nur, wenn die eigenen Server den Auftrag nicht abschließen können oder keiner eingerichtet ist.",
  "settings.categoriesCard.torbox.off": "Aus",
  "settings.categoriesCard.torbox.fallback": "Fallback",
  "settings.categoriesCard.torbox.always": "Immer",
  "settings.categoriesCard.torboxAccount": "TorBox-Konto",
  "settings.categoriesCard.torboxAccount.auto": "Automatisch",
  "settings.categoriesCard.debridUncached": "Wenn es nicht im Cache liegt",
  "settings.categoriesCard.debridUncached.hint":
    "Was mit einem Torrent dieser Kategorie geschieht, wenn der Debrid-Dienst ihn nicht im Cache hat.",
  "settings.categoriesCard.debridUnknown":
    "Wenn der Dienst es nicht sagen kann",
  "settings.categoriesCard.debridUnknown.hint":
    "Dasselbe, wenn der Dienst keine Cache-Abfrage hat (Real-Debrid, AllDebrid), die Abfrage fehlschlägt oder der Torrent keinen Info-Hash hat. Der Download wird dadurch nie aufgehalten.",
  "settings.categoriesCard.debridPolicy.debrid": "Trotzdem an Debrid senden",
  "settings.categoriesCard.debridPolicy.torrent":
    "Mit dem BitTorrent-Client laden",
  "settings.categoriesCard.debridPolicy.refuse": "Ablehnen",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Wie nicht im Cache behandeln",
  "settings.categoriesCard.debridPolicy.custom":
    "Eigene Reihenfolge (über die API gesetzt)",
  "settings.categoriesCard.matchNames": "Namen abgleichen",
  "settings.categoriesCard.matchNames.hint":
    "Wird verwendet, wenn ein Auftrag ohne Kategorie eintrifft",
  "settings.categoriesCard.aliasesLabel": "Aliasse",
  "settings.categoriesCard.aliases.hint":
    "Andere Namen für diese Kategorie, etwa die Kategorie oder Nummer eines Indexers. Verwenden Sie * für beliebigen Text und ? für ein Zeichen; die Groß-/Kleinschreibung wird ignoriert. Der genaue Kategoriename gewinnt, dann die erste Kategorie in der Liste mit passendem Alias.",
  "settings.categoriesCard.direct": "Direktes Entpacken",
  "settings.categoriesCard.direct.hint":
    "Archive entpacken, während der Rest heruntergeladen wird; bei großen Aufträgen früher fertig, belastet den Datenträger stärker",
  "settings.categoriesCard.direct.followHint":
    "Folgt dem Standard im Bereich Nachbearbeitung. Archive entpacken, während der Rest heruntergeladen wird; bei großen Aufträgen früher fertig, belastet den Datenträger stärker",
  "settings.categoriesCard.deobfuscate": "Verschleierte Dateien umbenennen",
  "settings.categoriesCard.deobfuscate.hint":
    "Stellt die echten Namen aus Archiv-Headern, dem NZB-Betreff und dem Dateityp wieder her",
  "settings.categoriesCard.deobfuscate.followHint":
    "Folgt dem Standard im Bereich Nachbearbeitung. Stellt die echten Namen aus Archiv-Headern, dem NZB-Betreff und dem Dateityp wieder her",
  "settings.categoriesCard.samples": "Sample-Dateien entfernen",
  "settings.categoriesCard.samples.hint":
    "Löscht Sample- und Proof-Dateien, die weit kleiner als das Hauptvideo sind",
  "settings.categoriesCard.samples.followHint":
    "Folgt dem Standard im Bereich Nachbearbeitung. Löscht Sample- und Proof-Dateien, die weit kleiner als das Hauptvideo sind",
  "settings.categoriesCard.hardlink":
    "Fertige Dateien schon während des Downloads per Hardlink verknüpfen",
  "settings.categoriesCard.hardlink.notPossible":
    "Derzeit nicht möglich: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Verknüpft geprüfte Dateien, die keine Archive sind, in den Ordner des Auftrags unter „Fertig“, während der Rest heruntergeladen wird; wird wieder entfernt, wenn der Auftrag fehlschlägt",
  "settings.categoriesCard.hardlink.followHint":
    "Folgt dem Standard im Bereich Nachbearbeitung. Verknüpft geprüfte Dateien, die keine Archive sind, in den Ordner des Auftrags unter „Fertig“, während der Rest heruntergeladen wird; wird wieder entfernt, wenn der Auftrag fehlschlägt",
  "settings.categoriesCard.sbl":
    "Immer vor Kategorien mit niedrigerer Priorität starten",
  "settings.categoriesCard.deleteTitle": "Kategorie {name} löschen?",
  "settings.categoriesCard.deleteButton": "Kategorie löschen",
  "settings.categoriesCard.deleteBody":
    "Bereits abgeschlossene Downloads werden nicht angetastet. Wartende oder aktive Downloads dieser Kategorie wechseln in:",
  "settings.categoriesCard.moveTo": "Wartende Downloads verschieben nach",
  "settings.categoriesCard.defaultCategory": "Standardkategorie",
  "settings.clientKeysBox.couldNotCopy": "Kopieren nicht möglich",
  "settings.clientKeysBox.copied": "Schlüssel kopiert",
  "settings.clientKeysBox.copyByHand":
    "Markieren Sie den Schlüssel und kopieren Sie ihn von Hand.",
  "settings.clientKeysBox.newKeyFor": "Neuer Schlüssel für {name}",
  "settings.clientKeysBox.keyFor": "Schlüssel für {name}",
  "settings.clientKeysBox.shownOnce":
    "Kopieren Sie ihn jetzt. Er wird nur einmal angezeigt; Gonzo behält nur einen Hash und kann ihn nicht erneut anzeigen.",
  "settings.clientKeysBox.copyKey": "Schlüssel kopieren",
  "settings.clientKeysBox.apiKey": "API-Schlüssel",
  "settings.clientKeysBox.rotatedHint":
    "Der alte Schlüssel funktioniert nicht mehr. Geben Sie diesen der App.",
  "settings.clientKeysBox.newHint":
    "Geben Sie diesen Schlüssel der App als ihren API-Schlüssel.",
  "settings.clientKeysBox.nameRequired":
    "Benennen Sie die App, die diesen Schlüssel verwenden wird",
  "settings.clientKeysBox.new.title": "Neuer Schlüssel",
  "settings.clientKeysBox.new.description":
    "Ein Schlüssel pro App, damit jeder einzeln ausgeschaltet oder rotiert werden kann.",
  "settings.clientKeysBox.create": "Schlüssel erstellen",
  "settings.clientKeysBox.app": "App",
  "settings.clientKeysBox.app.placeholder": "Tool oder App",
  "settings.clientKeysBox.can": "Darf",
  "settings.clientKeysBox.couldNotEnable":
    "{name} konnte nicht aktiviert werden",
  "settings.clientKeysBox.couldNotDisable":
    "{name} konnte nicht deaktiviert werden",
  "settings.clientKeysBox.revokedToast":
    "Der Schlüssel für {name} wurde widerrufen",
  "settings.clientKeysBox.title": "API-Schlüssel pro App",
  "settings.clientKeysBox.sub":
    "Ein Schlüssel pro Client, damit eine App nie entfernen kann, was eine andere hinzugefügt hat. Jeder Schlüssel sieht und ändert nur seine eigenen Aufträge, sofern er keinen Vollzugriff hat.",
  "settings.clientKeysBox.newKey": "Neuer Schlüssel",
  "settings.clientKeysBox.what": "die API-Schlüssel",
  "settings.clientKeysBox.empty":
    "Noch keine Schlüssel pro App. „Neuer Schlüssel“ erstellt den ersten.",
  "settings.clientKeysBox.col.app": "App",
  "settings.clientKeysBox.col.key": "Schlüssel",
  "settings.clientKeysBox.col.can": "Darf",
  "settings.clientKeysBox.col.lastUsed": "Zuletzt verwendet",
  "settings.clientKeysBox.col.on": "An",
  "settings.clientKeysBox.col.actions": "Aktionen",
  "settings.clientKeysBox.neverUsed": "nie verwendet",
  "settings.clientKeysBox.enable": "{name} aktivieren",
  "settings.clientKeysBox.rotate": "{name} rotieren",
  "settings.clientKeysBox.revoke": "{name} widerrufen",
  "settings.clientKeysBox.rotateTitle": "Den Schlüssel für {name} rotieren?",
  "settings.clientKeysBox.rotateButton": "Schlüssel rotieren",
  "settings.clientKeysBox.rotateBody":
    "Der aktuelle Schlüssel funktioniert sofort nicht mehr. {name} muss den neuen erhalten.",
  "settings.clientKeysBox.revokeTitle": "Den Schlüssel für {name} widerrufen?",
  "settings.clientKeysBox.revokeButton": "Schlüssel widerrufen",
  "settings.clientKeysBox.revokeBody":
    "Der Schlüssel funktioniert sofort nicht mehr und kann nicht wiederhergestellt werden; erstellen Sie einen neuen, wenn {name} wieder Zugriff braucht.",
  "settings.apiTokensBox.copied": "{what} kopiert",
  "settings.apiTokensBox.couldNotCopy": "Kopieren nicht möglich",
  "settings.apiTokensBox.copyByHand":
    "Markieren Sie {what} und kopieren Sie es von Hand.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "den Token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Kopieren Sie ihn jetzt. Er wird nur einmal angezeigt; Gonzo behält nur einen Hash und kann ihn nicht erneut anzeigen.",
  "settings.apiTokensBox.copyToken": "Token kopieren",
  "settings.apiTokensBox.apiToken": "API-Token",
  "settings.apiTokensBox.bearerHint":
    "Senden Sie ihn als Authorization: Bearer, nie in der Adresse.",
  "settings.apiTokensBox.tryIt": "Ausprobieren",
  "settings.apiTokensBox.nameRequired":
    "Benennen Sie, was diesen Token verwenden wird",
  "settings.apiTokensBox.new.title": "Neuer Token",
  "settings.apiTokensBox.new.description":
    "Ein Token handelt als Sie und darf nie mehr, als Ihre Rolle erlaubt.",
  "settings.apiTokensBox.create": "Token erstellen",
  "settings.apiTokensBox.name": "Name",
  "settings.apiTokensBox.name.placeholder": "Skript oder Tool",
  "settings.apiTokensBox.can": "Darf",
  "settings.apiTokensBox.viewerHint":
    "Ein Betrachter kann nur Lese-Tokens erstellen.",
  "settings.apiTokensBox.expires": "Läuft ab",
  "settings.apiTokensBox.revokedToast": "Der Token {name} wurde widerrufen",
  "settings.apiTokensBox.title": "Persönliche API-Tokens",
  "settings.apiTokensBox.sub":
    "Für Skripte und Tools, die die native API in Ihrem Namen aufrufen. Jeder Token hat einen Geltungsbereich und kann einzeln widerrufen werden.",
  "settings.apiTokensBox.everyone": "Tokens aller",
  "settings.apiTokensBox.newToken": "Neuer Token",
  "settings.apiTokensBox.what": "die API-Tokens",
  "settings.apiTokensBox.emptyEveryone":
    "Noch hat niemand einen Token erstellt. „Neuer Token“ erstellt den ersten.",
  "settings.apiTokensBox.emptyMine":
    "Sie haben noch keine Tokens. „Neuer Token“ erstellt den ersten.",
  "settings.apiTokensBox.col.name": "Name",
  "settings.apiTokensBox.col.user": "Benutzer",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Darf",
  "settings.apiTokensBox.col.lastUsed": "Zuletzt verwendet",
  "settings.apiTokensBox.col.expires": "Läuft ab",
  "settings.apiTokensBox.col.actions": "Aktionen",
  "settings.apiTokensBox.limitedTo": "beschränkt auf {scope}",
  "settings.apiTokensBox.neverUsed": "nie verwendet",
  "settings.apiTokensBox.expired": "abgelaufen",
  "settings.apiTokensBox.revoke": "{name} widerrufen",
  "settings.apiTokensBox.revokeTitle": "{name} widerrufen?",
  "settings.apiTokensBox.revokeButton": "Token widerrufen",
  "settings.apiTokensBox.revokeBody":
    "Der Token funktioniert sofort nicht mehr, ebenso jeder von ihm geöffnete Ereignisstrom. Er kann nicht wiederhergestellt werden; erstellen Sie einen neuen Token, wenn noch etwas Zugriff braucht.",
  "settings.destinations.kind.folder": "Ordner oder Mount",
  "settings.destinations.kind.folder.hint":
    "Ein Ordner, in den Gonzo schreiben kann: ein lokaler Datenträger oder eine in den Container eingebundene NFS- oder SMB-Freigabe",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "SSH-Dateiübertragung, Host-Schlüssel angeheftet",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "Einfaches FTP oder FTP über TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Eine Windows- oder Samba-Freigabe, SMB 2 und 3",
  "settings.destinations.kind.s3": "S3-Speicher",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 und andere S3-kompatible Speicher",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Eine WebDAV-Sammlung über http oder https",
  "settings.destinations.err.name": "Geben Sie dem Ziel einen Namen.",
  "settings.destinations.err.number":
    "Geben Sie eine ganze Zahl ein oder lassen Sie das Feld leer für kein Limit.",
  "settings.destinations.err.path":
    "Verwenden Sie einen absoluten Pfad, der mit / beginnt.",
  "settings.destinations.err.bucket": "Geben Sie den Bucket-Namen ein.",
  "settings.destinations.err.accessKey": "Geben Sie den Zugriffsschlüssel ein.",
  "settings.destinations.err.secretKey":
    "Geben Sie den geheimen Schlüssel ein.",
  "settings.destinations.err.url":
    "Geben Sie die Adresse ein, zum Beispiel https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Geben Sie den Hostnamen oder die Adresse des Servers ein.",
  "settings.destinations.err.port": "Der Port liegt zwischen 1 und 65535.",
  "settings.destinations.err.share": "Geben Sie den Namen der Freigabe ein.",
  "settings.destinations.err.username": "Geben Sie den Benutzernamen ein.",
  "settings.destinations.err.password":
    "Geben Sie das Passwort ein oder verwenden Sie einen privaten Schlüssel.",
  "settings.destinations.err.privateKey":
    "Fügen Sie den privaten Schlüssel ein.",
  "settings.destinations.keepsBoth":
    "Behält die neuesten {count} oder die jünger als {days} Tage",
  "settings.destinations.keepsCount": "Behält die neuesten {count}",
  "settings.destinations.keepsDays": "Behält die jünger als {days} Tage",
  "settings.destinations.keepsAll": "Behält alles",
  "settings.destinations.notUploaded": "Noch nicht hochgeladen",
  "settings.destinations.uploaded": "Hochgeladen",
  "settings.destinations.failed": "Fehlgeschlagen",
  "settings.destinationsCard.fetched": "Sicherung heruntergeladen",
  "settings.destinationsCard.fetchedBody":
    "{name} steht in der Sicherungsliste; prüfen Sie sie und stellen Sie sie wieder her.",
  "settings.destinationsCard.couldNotDownload": "Herunterladen nicht möglich",
  "settings.destinationsCard.remote.title": "Sicherungen auf {name}",
  "settings.destinationsCard.remote.description":
    "Laden Sie eine in die Sicherungsliste herunter und stellen Sie sie dann wie gewohnt wieder her.",
  "settings.destinationsCard.couldNotList":
    "Die Sicherungen dort konnten nicht aufgelistet werden",
  "settings.destinationsCard.connecting":
    "Verbindung zu {name} wird hergestellt…",
  "settings.destinationsCard.noneStored":
    "Auf diesem Ziel sind noch keine Gonzo-Sicherungen gespeichert.",
  "settings.destinationsCard.remote.newestFirst":
    "Sicherungen auf {name}, neueste zuerst",
  "settings.destinationsCard.col.file": "Datei",
  "settings.destinationsCard.col.made": "Erstellt",
  "settings.destinationsCard.col.size": "Größe",
  "settings.destinationsCard.col.kind": "Art",
  "settings.destinationsCard.col.actions": "Aktionen",
  "settings.destinationsCard.restore": "Wiederherstellen",
  "settings.destinationsCard.download": "Herunterladen",
  "settings.destinationsCard.restoreFile": "{name} wiederherstellen",
  "settings.destinationsCard.downloadFile": "{name} herunterladen",
  "settings.destinationsCard.uploadStarted": "Upload gestartet",
  "settings.destinationsCard.uploadStartedBody":
    "Die neueste Sicherung wird nach {name} kopiert.",
  "settings.destinationsCard.couldNotUpload": "Hochladen nicht möglich",
  "settings.destinationsCard.removed": "Ziel entfernt",
  "settings.destinationsCard.couldNotRemove": "Entfernen nicht möglich",
  "settings.destinationsCard.title": "Entfernte Ziele",
  "settings.destinationsCard.sub":
    "Jede Sicherung wird nach dem Schreiben hierher kopiert, damit ein verlorener Datenträger die Sicherungen nicht mitnimmt.",
  "settings.destinationsCard.add": "Ziel hinzufügen",
  "settings.destinationsCard.what": "die Ziele",
  "settings.destinationsCard.empty":
    "Keine entfernten Ziele. Fügen Sie ein SFTP-, FTP-, SMB-, S3-, WebDAV- oder eingebundenes Ordnerziel hinzu, um Kopien außerhalb dieses Servers aufzubewahren.",
  "settings.destinationsCard.col.destination": "Ziel",
  "settings.destinationsCard.col.type": "Typ",
  "settings.destinationsCard.col.lastUpload": "Letzter Upload",
  "settings.destinationsCard.off": "Aus",
  "settings.destinationsCard.uploadNewest":
    "Die neueste Sicherung nach {name} hochladen",
  "settings.destinationsCard.backupsOn": "Sicherungen auf {name}",
  "settings.destinationsCard.edit": "{name} bearbeiten",
  "settings.destinationsCard.remove": "{name} entfernen",
  "settings.destinationsCard.removeTitle": "{name} entfernen?",
  "settings.destinationsCard.removeButton": "Ziel entfernen",
  "settings.destinationsCard.removeBody":
    "Gonzo hört auf, Sicherungen dorthin zu kopieren. Die bereits auf dem Ziel gespeicherten Sicherungen werden nicht gelöscht.",
  "settings.destinationEditor.step.connect": "Verbinden und anmelden",
  "settings.destinationEditor.step.write": "Eine Testdatei schreiben",
  "settings.destinationEditor.step.read": "Sie zurücklesen",
  "settings.destinationEditor.step.delete": "Sie löschen",
  "settings.destinationEditor.hostKeyFirst":
    "Testen Sie zuerst die Verbindung: Der dabei angezeigte Host-Schlüssel wird angeheftet.",
  "settings.destinationEditor.added": "Ziel hinzugefügt",
  "settings.destinationEditor.savedToast": "Ziel gespeichert",
  "settings.destinationEditor.addTitle": "Ziel hinzufügen",
  "settings.destinationEditor.editTitle": "Ziel bearbeiten · {name}",
  "settings.destinationEditor.couldNotSave":
    "Das Ziel konnte nicht gespeichert werden",
  "settings.destinationEditor.name": "Name",
  "settings.destinationEditor.name.placeholder": "NAS, externer Bucket",
  "settings.destinationEditor.type": "Typ",
  "settings.destinationEditor.folder": "Ordner",
  "settings.destinationEditor.folder.hint":
    "Binden Sie bei NFS den Export in den Container ein (ein Docker-Volume oder ein Kubernetes-Volume) und wählen Sie hier den Mount",
  "settings.destinationEditor.host": "Host",
  "settings.destinationEditor.port": "Port",
  "settings.destinationEditor.share": "Freigabe",
  "settings.destinationEditor.domain": "Domäne",
  "settings.destinationEditor.optional": "Optional",
  "settings.destinationEditor.userName": "Benutzername",
  "settings.destinationEditor.userName.ftpHint":
    "Leer für eine anonyme Anmeldung",
  "settings.destinationEditor.dirInShare": "Verzeichnis in der Freigabe",
  "settings.destinationEditor.dir": "Verzeichnis",
  "settings.destinationEditor.dir.hint":
    "Wird erstellt, falls es nicht existiert",
  "settings.destinationEditor.signInWith": "Anmelden mit",
  "settings.destinationEditor.auth.password": "Passwort",
  "settings.destinationEditor.auth.key": "Privater Schlüssel",
  "settings.destinationEditor.password": "Passwort",
  "settings.destinationEditor.password.stored":
    "Gespeichert; geben Sie ein neues ein, um es zu ersetzen",
  "settings.destinationEditor.keyPassphrase": "Passphrase des Schlüssels",
  "settings.destinationEditor.keyPassphrase.hint":
    "Nur wenn der Schlüssel verschlüsselt ist",
  "settings.destinationEditor.privateKey": "Privater Schlüssel",
  "settings.destinationEditor.privateKey.stored":
    "Gespeichert; fügen Sie einen neuen Schlüssel ein, um ihn zu ersetzen",
  "settings.destinationEditor.privateKey.hint":
    "Als Geheimnis gespeichert und nie wieder angezeigt",
  "settings.destinationEditor.pinned": "Angehefteter Host-Schlüssel",
  "settings.destinationEditor.forget": "Vergessen",
  "settings.destinationEditor.notPinned":
    "Noch nicht angeheftet. Testen Sie die Verbindung: Der vom Server angezeigte Schlüssel wird angeheftet, und ein anderer Schlüssel wird von da an abgelehnt.",
  "settings.destinationEditor.security": "Sicherheit",
  "settings.destinationEditor.tls.none": "Keine (einfaches FTP)",
  "settings.destinationEditor.tls.explicit": "Explizites TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "Implizites TLS (FTPS, Port 990)",
  "settings.destinationEditor.tls.plainHint":
    "Einfaches FTP sendet das Passwort unverschlüsselt",
  "settings.destinationEditor.tls.checkedHint":
    "Das Zertifikat wird gegen die Systemstammzertifikate geprüft",
  "settings.destinationEditor.endpoint": "Endpunkt",
  "settings.destinationEditor.endpoint.hint":
    "Leer für AWS. MinIO, Backblaze B2, Wasabi und Cloudflare R2 haben eigene",
  "settings.destinationEditor.region": "Region",
  "settings.destinationEditor.region.hint": "auto für Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Präfix",
  "settings.destinationEditor.prefix.hint":
    "Sicherungen liegen unter diesem Schlüsselpräfix",
  "settings.destinationEditor.accessKey": "Zugriffsschlüssel",
  "settings.destinationEditor.secretKey": "Geheimer Schlüssel",
  "settings.destinationEditor.pathStyle": "Adressierung im Pfadstil",
  "settings.destinationEditor.address": "Adresse",
  "settings.destinationEditor.address.hint":
    "Die Sammlung, in der die Sicherungen liegen; wird erstellt, falls sie fehlt",
  "settings.destinationEditor.certPin": "Zertifikat-Pin",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 des Serverzertifikats",
  "settings.destinationEditor.certPin.hint":
    "Optional: nur diesem Zertifikat vertrauen, für einen Server mit selbstsigniertem Zertifikat",
  "settings.destinationEditor.skipVerify": "Das Zertifikat nicht prüfen",
  "settings.destinationEditor.skipVerify.hint":
    "Dann kann jeder im Netzwerk den Datenverkehr lesen",
  "settings.destinationEditor.keepNewest": "Die neuesten behalten",
  "settings.destinationEditor.noLimit": "Kein Limit",
  "settings.destinationEditor.keepNewest.hint": "Sicherungen",
  "settings.destinationEditor.keepFor": "Aufbewahren für",
  "settings.destinationEditor.keepFor.hint":
    "Tage. Sind beide gesetzt, bleibt eine Sicherung erhalten, wenn eines von beiden sie behält",
  "settings.destinationEditor.retention.proxy":
    "Die Aufbewahrung löscht dort nur die eigenen Sicherungsdateien von Gonzo, nie die neueste und nie die vor einem Upgrade erstellte. Dieses Ziel läuft über den ausgehenden Proxy.",
  "settings.destinationEditor.retention.folder":
    "Die Aufbewahrung löscht dort nur die eigenen Sicherungsdateien von Gonzo, nie die neueste und nie die vor einem Upgrade erstellte. In einen Ordner wird direkt geschrieben.",
  "settings.destinationEditor.retention.direct":
    "Die Aufbewahrung löscht dort nur die eigenen Sicherungsdateien von Gonzo, nie die neueste und nie die vor einem Upgrade erstellte. Dieses Ziel verbindet direkt; der ausgehende Proxy gilt nicht.",
  "settings.destinationEditor.enabled": "Aktiviert",
  "settings.destinationEditor.beforeUpgrade":
    "Auch die vor einem Upgrade erstellte Sicherung hochladen",
  "settings.destinationEditor.testing": "Wird getestet…",
  "settings.destinationEditor.testConnection": "Verbindung testen",
  "settings.destinationEditor.testResult": "Ergebnis des Verbindungstests",
  "settings.destinationEditor.works":
    "Das Ziel funktioniert: Eine Testdatei wurde geschrieben, zurückgelesen und gelöscht.",
  "settings.destinationEditor.hostKeyPinned":
    "Host-Schlüssel {key} ist angeheftet.",
  "settings.destinationEditor.hostKeyShown": "Host-Schlüssel {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "Der Host-Schlüssel des Servers hat sich geändert",
  "settings.destinationEditor.hostKeyChanged.body":
    "Er hat einen anderen Schlüssel als den angehefteten vorgelegt. Wenn Sie den Server neu installiert haben, heften Sie den neuen Schlüssel an; andernfalls fängt womöglich jemand die Verbindung ab.",
  "settings.destinationEditor.pinNewKey": "Neuen Schlüssel anheften",
  "settings.destinationEditor.certNotTrusted":
    "Zertifikat nicht vertrauenswürdig",
  "settings.destinationEditor.certNotTrusted.body":
    "Das Zertifikat des Servers hat den SHA-256 {fingerprint}. Wenn das das erwartete ist, heften Sie es an, um ihm zu vertrauen.",
  "settings.destinationEditor.pinCert": "Dieses Zertifikat anheften",
  "settings.downloadsPane.couldNotLoad": "Laden nicht möglich",
  "settings.downloadsPane.couldNotLoadLimit":
    "Das Limit konnte nicht geladen werden",
  "settings.downloadsPane.limitError":
    "Geben Sie eine Zahl ein, 0 oder mehr. 0 bedeutet kein Limit.",
  "settings.downloadsPane.limitRemoved": "Bandbreitenlimit entfernt",
  "settings.downloadsPane.limitSaved": "Bandbreitenlimit gespeichert",
  "settings.downloadsPane.bandwidth.title": "Bandbreitenlimit",
  "settings.downloadsPane.bandwidth.description":
    "Das Maximum, das alle Downloads zusammen nutzen dürfen. Eine Zeitplanregel oder die Pause-Schaltfläche ändert dies für eine Weile; der Zeitplan übernimmt zu seiner nächsten Zeit wieder.",
  "settings.downloadsPane.bandwidth.save": "Bandbreitenlimit speichern",
  "settings.speedLimits.title": "Limits pro Protokoll",
  "settings.speedLimits.description":
    "Jedes Protokoll kann ein Limit unter dem globalen Limit oben haben, das für alle zusammen gilt: Ein höheres Limit wird auf dessen Wert gesenkt, und ein Protokoll ohne Limit wird davon begrenzt. Der BitTorrent-Upload ist kein Download, daher begrenzt ihn das globale Limit nicht. 0 bedeutet kein Limit.",
  "settings.speedLimits.alt": "{name}, alternativ",
  "settings.speedLimits.altGlobal": "Globales Limit, alternativ",
  "settings.speedLimits.altOn": "Alternative Geschwindigkeiten",
  "settings.speedLimits.altOn.hint":
    "Solange sie aktiv sind, ersetzen die alternativen Werte die normalen, wo sie gesetzt sind (über 0). Eine Zeitplanregel kann sie für eine Tageszeit einschalten.",
  "settings.speedLimits.hint": "Gilt für jeden Wert oben.",
  "settings.speedLimits.save": "Limits pro Protokoll speichern",
  "settings.speedLimits.saved": "Limits pro Protokoll gespeichert",
  "settings.speedLimits.couldNotLoad":
    "Die Limits pro Protokoll konnten nicht geladen werden",
  "settings.downloadsPane.limit": "Limit",
  "settings.downloadsPane.limit.hint": "0 bedeutet kein Limit.",
  "settings.downloadsPane.unit": "Einheit",
  "settings.downloadsPane.cancelSaved": "Abbruchverhalten gespeichert",
  "settings.downloadsPane.cancel.title": "Wenn ein Download abgebrochen wird",
  "settings.downloadsPane.cancel.save": "Abbruchverhalten speichern",
  "settings.downloadsPane.files": "Heruntergeladene Dateien",
  "settings.downloadsPane.files.hint":
    "Gilt, wenn die Abbruchanfrage nichts auswählt. Abgeschlossene Downloads werden nie angetastet.",
  "settings.downloadsPane.files.retain":
    "Die bereits heruntergeladenen Dateien behalten",
  "settings.downloadsPane.files.delete":
    "Die bereits heruntergeladenen Dateien löschen",
  "settings.downloadsPane.delayError":
    "Geben Sie eine ganze Zahl von Minuten ein, 0 bis 1440.",
  "settings.downloadsPane.delayOff":
    "Sehr neue Posts werden nicht mehr zurückgehalten",
  "settings.downloadsPane.delaySaved": "Verbreitungsverzögerung gespeichert",
  "settings.downloadsPane.delay.title": "Sehr neue Posts zurückhalten",
  "settings.downloadsPane.delay.description":
    "Ein Auftrag, dessen neuester Artikel vor weniger als dieser Zeit gepostet wurde, wartet in der Warteschlange, damit jeder Server ihn hat, bevor der Download beginnt. Die Warteschlange zeigt, wann er startet. Die Priorität „Erzwingen“ und „Start erzwingen“ überspringen das Warten.",
  "settings.downloadsPane.delay.save": "Verbreitungsverzögerung speichern",
  "settings.downloadsPane.delay": "Verbreitungsverzögerung (Minuten)",
  "settings.downloadsPane.delay.hint": "0 hält nichts zurück",
  "settings.downloadsPane.jobsError":
    "Geben Sie eine ganze Zahl von 1 bis 8 ein.",
  "settings.downloadsPane.jobsSaved":
    "Gleichzeitig heruntergeladene Aufträge gespeichert",
  "settings.downloadsPane.jobs.title": "Gleichzeitig heruntergeladene Aufträge",
  "settings.downloadsPane.jobs.description":
    "Wie viele Aufträge gleichzeitig heruntergeladen werden, in Reihenfolge der Warteschlange. Es zählen nur Aufträge, die Verbindungen nutzen: Ein Auftrag, der seit einigen Sekunden keine Daten geholt hat, gilt als festgefahren und zählt nicht mehr, bis er es wieder tut, sodass stets bis zu so viele produktive Aufträge laufen. Unabhängig von der Zahl startet der nächste Auftrag auch von selbst, wenn die Verbindungen eines Servers einige Sekunden brachliegen, weil die laufenden Aufträge nichts mehr von ihm holen können; ein langsamer oder festgefahrener Auftrag blockiert die Warteschlange also nie. Die Verbindungslimits der Server gelten für alle Aufträge zusammen, und der Auftrag weiter vorn in der Warteschlange bekommt zuerst Verbindungen.",
  "settings.downloadsPane.jobs.save": "Gleichzeitige Aufträge speichern",
  "settings.downloadsPane.jobs": "Gleichzeitig heruntergeladene Aufträge",
  "settings.downloadsPane.jobs.hint": "1 bis 8; 1 ist der Standard",
  "settings.downloadsPane.hopelessSaved": "Gespeichert",
  "settings.downloadsPane.hopeless.title":
    "Aufträge, die nicht abgeschlossen werden können",
  "settings.downloadsPane.hopeless.description":
    "Fehlen auf jedem Server mehr Artikel, als die Wiederherstellungsdaten des Auftrags reparieren können, wird der Auftrag gestoppt und schlägt sofort fehl, statt den Rest herunterzuladen. Die bisher heruntergeladenen Dateien werden für eine Wiederholung aufbewahrt.",
  "settings.downloadsPane.hopeless":
    "Aufträge fehlschlagen lassen, die nicht abgeschlossen werden können",
  "settings.downloadsPane.hopeless.hint":
    "Standardmäßig an, wie fail_hopeless_jobs von SABnzbd. Bis zu 5 fehlende Artikel stoppen nie einen Auftrag.",
  "settings.downloadsPane.wholeError":
    "Geben Sie eine ganze Zahl ein, 0 oder mehr.",
  "settings.downloadsPane.retentionSaved": "Verlaufsaufbewahrung gespeichert",
  "settings.downloadsPane.retention.title": "Verlaufsaufbewahrung",
  "settings.downloadsPane.retention.description":
    "Alte Einträge werden automatisch aus dem Verlauf entfernt. Heruntergeladene Dateien in Ihrem Ordner für fertige Downloads werden nie gelöscht. 0 behält alles.",
  "settings.downloadsPane.retention.save": "Verlaufsaufbewahrung speichern",
  "settings.downloadsPane.keepDays": "Einträge aufbewahren (Tage)",
  "settings.downloadsPane.keepDays.hint": "Ältere Einträge werden entfernt",
  "settings.downloadsPane.keepCount": "Höchstens behalten (Einträge)",
  "settings.downloadsPane.keepCount.hint":
    "Die ältesten Einträge werden zuerst entfernt",
  "settings.downloadsPane.web.title": "Webdatei-Downloads",
  "settings.downloadsPane.web.description":
    "Links, die als Webdatei hinzugefügt wurden, werden über HTTP oder HTTPS heruntergeladen, in mehreren Teilen gleichzeitig, wenn der Server das erlaubt. Das Bandbreitenlimit oben gilt auch für sie.",
  "settings.downloadsPane.web.save": "Webdatei-Einstellungen speichern",
  "settings.downloadsPane.web.saved": "Webdatei-Einstellungen gespeichert",
  "settings.downloadsPane.web.conns": "Verbindungen pro Host",
  "settings.downloadsPane.web.conns.hint":
    "Gleichzeitig zu einem Host geöffnet, über alle Aufträge hinweg.",
  "settings.downloadsPane.web.connsError":
    "Geben Sie eine ganze Zahl von 1 bis 16 ein.",
  "settings.downloadsPane.sites.title": "Anmeldungen für Webdatei-Sites",
  "settings.downloadsPane.sites.description":
    "Header und ein Cookie, die an eine Site gesendet werden, wenn von ihr eine Webdatei heruntergeladen wird, zum Beispiel ein Authorization-Header. Sie gehen nur an diese Site. Hier werden sie maskiert angezeigt; Maskierung ist keine Verschlüsselung.",
  "settings.downloadsPane.sites.none": "Keine Site hat eine Anmeldung.",
  "settings.downloadsPane.sites.summary":
    "Header: {headers} · Cookie: {cookie, select, yes {gesetzt} other {keiner}}",
  "settings.downloadsPane.sites.remove": "Entfernen",
  "settings.downloadsPane.sites.removeAria": "Anmeldung für {host} entfernen",
  "settings.downloadsPane.sites.removed": "Anmeldung entfernt",
  "settings.downloadsPane.sites.saved": "Anmeldung gespeichert",
  "settings.downloadsPane.sites.host": "Site",
  "settings.downloadsPane.sites.host.hint":
    "Ein Hostname wie files.example.org, mit Port, wenn er nicht der Standard ist. Wird eine Site erneut gespeichert, ersetzt das ihre Anmeldung.",
  "settings.downloadsPane.sites.hostError":
    "Geben Sie den Hostnamen der Site ein.",
  "settings.downloadsPane.sites.headers": "Header",
  "settings.downloadsPane.sites.headers.hint":
    "Einer pro Zeile, als Name: Wert",
  "settings.downloadsPane.sites.headerError":
    "Schreiben Sie jeden Header als Name: Wert.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Zum Beispiel session=abc123",
  "settings.downloadsPane.sites.save": "Anmeldung speichern",
  "settings.debridRules.title": "Routing-Regeln",
  "settings.debridRules.description":
    "Regeln bestimmen der Reihe nach, wohin ein Download geht. Die erste passende Regel gilt; ein Download, auf den keine Regel passt, folgt der Einstellung seiner Kategorie.",
  "settings.debridRules.none":
    "Noch keine Regeln. Jeder Download folgt der Einstellung seiner Kategorie.",
  "settings.debridRules.matchesAll": "Passt auf jeden Download",
  "settings.debridRules.off": "aus",
  "settings.debridRules.up": "Nach oben",
  "settings.debridRules.down": "Nach unten",
  "settings.debridRules.edit": "Bearbeiten",
  "settings.debridRules.remove": "Entfernen",
  "settings.debridRules.upAria": "Regel {name} nach oben verschieben",
  "settings.debridRules.downAria": "Regel {name} nach unten verschieben",
  "settings.debridRules.editAria": "Regel {name} bearbeiten",
  "settings.debridRules.removeAria": "Regel {name} entfernen",
  "settings.debridRules.add": "Regel hinzufügen",
  "settings.debridRules.formAria": "Routing-Regel",
  "settings.debridRules.name": "Name",
  "settings.debridRules.nameError": "Gib der Regel einen Namen.",
  "settings.debridRules.numberError":
    "Größen und Wartezeiten sind Zahlen ab 0.",
  "settings.debridRules.enabled": "Die Regel ist aktiv",
  "settings.debridRules.categories": "Kategorien",
  "settings.debridRules.list.hint":
    "Durch Kommas getrennt. Leer passt auf alles.",
  "settings.debridRules.minSize": "Kleinste Größe (GiB)",
  "settings.debridRules.maxSize": "Größte Größe (GiB)",
  "settings.debridRules.size.hint":
    "Leer oder 0 bedeutet keine Grenze. Ein Download mit unbekannter Größe passt nicht auf eine Größengrenze.",
  "settings.debridRules.indexers": "Indexer oder Feeds",
  "settings.debridRules.trackers": "Tracker",
  "settings.debridRules.trackers.hint":
    "Hostnamen durch Kommas getrennt; eine Subdomain passt ebenfalls.",
  "settings.debridRules.kinds": "Art des Downloads",
  "settings.debridRules.kind.torrent_file": ".torrent-Datei",
  "settings.debridRules.kind.magnet": "Magnet-Link",
  "settings.debridRules.kind.hoster_link": "Link zu einem Filehoster",
  "settings.debridRules.send": "Senden an",
  "settings.debridRules.send.follow": "Das Konto der Kategorie",
  "settings.debridRules.send.accounts": "Diese Debrid-Konten",
  "settings.debridRules.send.direct": "Kein Debrid-Konto (direkt)",
  "settings.debridRules.account": "Konto {n}",
  "settings.debridRules.noAccount": "Keines",
  "settings.debridRules.onlyCached": "Nur wenn im Cache",
  "settings.debridRules.onlyCached.hint":
    "Das Konto nur für das verwenden, was der Dienst im Cache hat; alles andere folgt den Schritten unten oder dem BitTorrent-Client.",
  "settings.debridRules.routes": "Schritte",
  "settings.debridRules.routes.follow": "Die Schritte der Kategorie",
  "settings.debridRules.wait":
    "Längste Wartezeit für ein Element, das nicht im Cache ist (Minuten)",
  "settings.debridRules.wait.hint":
    "Danach geht der Job zum nächsten Schritt oder schlägt fehl, wenn keiner mehr übrig ist. Bei 0 gilt der Standard unten.",
  "settings.debridRules.saveRule": "Regel speichern",
  "settings.debridRules.cancel": "Abbrechen",
  "settings.debridRules.saved": "Routing-Regeln gespeichert",
  "settings.debridRules.defaultWait":
    "Standard für die längste Wartezeit (Minuten)",
  "settings.debridRules.defaultWait.hint":
    "Für ein Element, das der Dienst selbst erst laden muss. Bei 0 wird so lange gewartet, wie der Dienst braucht.",
  "settings.debridRules.saveWait": "Standardwartezeit speichern",
  "settings.debridRules.testTitle": "Beispiel-Download testen",
  "settings.debridRules.sample.category": "Beispielkategorie",
  "settings.debridRules.sample.size": "Beispielgröße (GiB)",
  "settings.debridRules.sample.indexer": "Beispiel-Indexer",
  "settings.debridRules.sample.tracker": "Beispiel-Tracker",
  "settings.debridRules.test": "Regeln testen",
  "settings.debridRules.testBad": "Die Regeln konnten nicht getestet werden",
  "settings.debridRules.result.rule": "Regel {position}: {name}",
  "settings.debridRules.result.category":
    "Keine Regel passt: Es gilt die Einstellung der Kategorie.",
  "settings.debridRules.result.none":
    "Keine Regel passt und kein Debrid-Konto gilt.",
  "settings.debridRules.result.accounts": "Konten: {list}",
  "settings.debridRules.result.wait": "wartet höchstens {minutes} Min.",
  "settings.debridRules.cache.any": "Beliebig",
  "settings.debridRules.cache.cached": "Im Cache",
  "settings.debridRules.cache.not_cached": "Nicht im Cache",
  "settings.debridRules.cache.unknown": "Nicht feststellbar",
  "settings.debridRules.route.debrid": "an den Debrid-Dienst gesendet",
  "settings.debridRules.route.torrent": "BitTorrent-Client",
  "settings.debridRules.route.refuse": "abgelehnt",
  "settings.debrid.title": "Debrid-Konten",
  "settings.debrid.description":
    "Ein Debrid-Dienst holt einen Torrent, Magnet-Link oder Hoster-Link auf seiner Seite ab und gibt Gonzo HTTPS-Links zum Herunterladen. Es ist kein eingehender Port nötig, und Peers sehen nie Ihre Adresse. Was Sie herunterladen, liegt in Ihrer Verantwortung und unterliegt den Bedingungen des jeweiligen Dienstes.",
  "settings.debrid.none": "Noch keine Debrid-Konten.",
  "settings.debrid.name": "Name",
  "settings.debrid.service": "Dienst",
  "settings.debrid.token": "API-Token",
  "settings.debrid.token.hint":
    "Kopieren Sie es von der Kontoseite des Dienstes. Es wird als Geheimnis gespeichert: maskiert angezeigt, aus Logs und Diagnose herausgehalten und in einem Backup nur im versiegelten Eintrag enthalten.",
  "settings.debrid.nameError": "Geben Sie dem Konto einen Namen.",
  "settings.debrid.tokenError": "Geben Sie das API-Token ein.",
  "settings.debrid.save": "Konto hinzufügen",
  "settings.debrid.saved": "Debrid-Konto hinzugefügt",
  "settings.debrid.removed": "Debrid-Konto entfernt",
  "settings.debrid.remove": "Entfernen",
  "settings.debrid.removeAria": "Das Debrid-Konto {name} entfernen",
  "settings.debrid.test": "Testen",
  "settings.debrid.testAria": "Das Debrid-Konto {name} testen",
  "settings.debrid.testToken": "Token testen",
  "settings.debrid.testOk": "{service} hat das Token akzeptiert",
  "settings.debrid.testBody": "Konto {user}. {plan}",
  "settings.debrid.testPremium": "Premium bis {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Kein aktives Premium-Abonnement.",
  "settings.debrid.testBad": "Das Token wurde nicht akzeptiert",
  "settings.clientKeysBox.owner": "Gehört zu",
  "settings.clientKeysBox.owner.none": "Niemand: ein globaler Schlüssel",
  "settings.clientKeysBox.owner.hint":
    "Die Aufträge, die dieser Schlüssel hinzufügt, gehören ihnen, und er sieht nur deren Aufträge.",
  "settings.clientKeysBox.owner.noneHint":
    "Ein globaler Schlüssel sieht jeden Auftrag und fügt Aufträge des Systems hinzu.",
  "settings.clientKeysBox.ownedBy": "Gehört zu {name}",
  "settings.torrentNet.title": "Torrent-Netzwerk",
  "settings.torrentNet.description":
    "Von wo der Torrent-Verkehr ausgeht. Peers und Tracker sehen die Adresse, von der er kommt. Binde ihn an eine VPN-Schnittstelle oder einen SOCKS5-Proxy, damit deine eigene Adresse nicht im Schwarm erscheint; fällt dieser Pfad aus, stoppen Torrents sofort (Kill-Switch).",
  "settings.torrentNet.mode": "Route",
  "settings.torrentNet.mode.direct": "Standardroute (Adresse sichtbar)",
  "settings.torrentNet.mode.interface": "Netzwerkschnittstelle (VPN)",
  "settings.torrentNet.mode.socks5": "SOCKS5-Proxy",
  "settings.torrentNet.directWarning":
    "Der Torrent-Verkehr nutzt die Standardroute dieses Rechners und macht seine Adresse für jeden Peer und Tracker sichtbar. Wähle eine Schnittstelle oder einen Proxy oder betreibe Gonzo hinter einem VPN-Container.",
  "settings.torrentNet.interface": "Schnittstelle",
  "settings.torrentNet.interface.choose": "Schnittstelle wählen",
  "settings.torrentNet.interface.up": "aktiv",
  "settings.torrentNet.interface.down": "inaktiv",
  "settings.torrentNet.interface.saved": "{name} (hier nicht gefunden)",
  "settings.torrentNet.interface.hint":
    "Sockets, Peer-Verbindungen, DHT und Tracker werden an die Adresse dieser Schnittstelle gebunden. Fällt sie aus oder verliert ihre Adresse, stoppen Torrents.",
  "settings.torrentNet.proxy": "SOCKS5-Adresse",
  "settings.torrentNet.proxy.hint":
    "Peers und HTTP-Tracker laufen über den Proxy. DHT, uTP und UDP-Tracker sind aus, und in diesem Modus lauscht nichts auf eingehende Verbindungen. Das Passwort wird als Geheimnis gespeichert und maskiert angezeigt.",
  "settings.torrentNet.status.direct":
    "Der Torrent-Verkehr nutzt die Standardroute (Adresse sichtbar).",
  "settings.torrentNet.status.up": "Gebunden an {route}.",
  "settings.torrentNet.status.down":
    "Kill-Switch aktiv: Torrents sind pausiert. {reason}. Sie laufen von selbst weiter, sobald der Pfad wieder da ist.",
  "settings.torrentNet.port": "Lauschport",
  "settings.torrentNet.port.hint":
    "TCP und UDP, 1024 bis 65535. Leite ihn selbst am Router oder VPN weiter oder aktiviere unten die automatische Portzuordnung.",
  "settings.torrentNet.port.provisioned":
    "Von GONZO_TORRENT_PORT im Container gesetzt. Veröffentlichen Sie diesen Port auf beiden Seiten der Zuordnung, TCP und UDP (zum Beispiel 51413:51413 und 51413:51413/udp); ändern Sie ihn dort.",
  "settings.torrentNet.portMapping": "Port per UPnP und NAT-PMP zuordnen",
  "settings.torrentNet.portMapping.hint":
    "Standardmäßig aus. Nur für die Standardroute; mit Schnittstelle oder Proxy ohne Wirkung.",
  "settings.torrentNet.checkPort": "Port prüfen",
  "settings.torrentNet.check.listening":
    "Port {port} ist auf diesem Rechner offen: Der Torrent-Client lauscht darauf.",
  "settings.torrentNet.check.free":
    "Port {port} ist frei und kann belegt werden. Der Client startet mit dem ersten Torrent.",
  "settings.torrentNet.check.in_use":
    "Port {port} wird von einem anderen Programm belegt.",
  "settings.torrentNet.check.no_listener":
    "Im SOCKS5-Modus lauscht nichts, also gibt es keinen Port zu prüfen.",
  "settings.torrentNet.check.path_down":
    "Der Netzwerkpfad ist aus, daher ist nichts gebunden.",
  "settings.torrentNet.check.cannot_bind":
    "Port {port} kann hier nicht gebunden werden.",
  "settings.torrentNet.check.external":
    "Diese Prüfung ruft keinen externen Dienst auf und kann daher nicht sagen, ob der Port aus dem Internet offen ist. Dafür gibt es den Test aus dem Internet.",
  "settings.torrentNet.check.inbound":
    "{count} eingehende Peer-Verbindungen wurden gesehen.",
  "settings.torrentNet.external": "Aus dem Internet testen",
  "settings.torrentNet.external.hint":
    "Bittet einen externen Dienst, sich mit Ihrem Port zu verbinden. Es wird nichts gesendet, bevor Sie die Schaltfläche drücken.",
  "settings.torrentNet.external.socks5":
    "Im SOCKS5-Modus nicht verfügbar: Nichts lauscht.",
  "settings.torrentNet.external.service": "Dienst für den Porttest",
  "settings.torrentNet.external.service.hint":
    "Adresse eines externen Dienstes, der sich mit Ihrem Port verbindet. {placeholder} steht für den Port. Leer verwendet den Standard.",
  "settings.torrentNet.external.confirm.title": "Port aus dem Internet testen?",
  "settings.torrentNet.external.confirm.body":
    "Für den Test bittet Gonzo {host}, einen externen Dienst, sich mit Ihrer öffentlichen Adresse auf Port {port} zu verbinden. {host} erfährt Ihre öffentliche Adresse und diesen Port. Die Anfrage verlässt das Gerät auf dem Weg des Torrent-Verkehrs. Ohne Ihre Bestätigung wird nichts gesendet; ändert sich der Dienst, werden Sie erneut gefragt.",
  "settings.torrentNet.external.confirm.ok": "Mit {host} testen",
  "settings.torrentNet.external.open":
    "Port {port} ist aus dem Internet offen. Getestete Adresse: {address}.",
  "settings.torrentNet.external.closed":
    "Port {port} ist aus dem Internet geschlossen. Getestete Adresse: {address}. Prüfen Sie die Portweiterleitung an Ihrem Router oder VPN.",
  "settings.torrentNet.external.notTested": "Nicht testbar: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "Im SOCKS5-Modus lauscht nichts.",
  "settings.torrentNet.external.reason.path_down":
    "der Netzwerkpfad ist aus ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "Es läuft kein Torrent, daher belegt nichts den Port. Starten Sie einen Torrent und testen Sie erneut.",
  "settings.torrentNet.external.reason.bad_url":
    "die Adresse des Dienstes ist nicht verwendbar.",
  "settings.torrentNet.external.reason.unreached":
    "{host} war nicht erreichbar.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} hat eine Antwort gegeben, die Gonzo nicht versteht.",
  "settings.torrentNet.save": "Torrent-Netzwerk speichern",
  "settings.torrentNet.saved": "Torrent-Netzwerk gespeichert",
  "settings.categoriesCard.seedRatio": "Ratio-Limit für das Seeding",
  "settings.categoriesCard.seedRatio.hint":
    "Fertige Torrents dieser Kategorie hören bei dieser Ratio (hochgeladen / Größe) auf zu seeden, und ihre Seeding-Kopie wird entfernt. 0 bedeutet kein Limit; leer folgt der Einstellung unter Downloads.",
  "settings.categoriesCard.seedRatio.error":
    "Gib eine Ratio von 0 bis 1000 ein oder lass das Feld leer",
  "settings.categoriesCard.seedMinutes": "Seed-Zeit-Limit (Minuten)",
  "settings.categoriesCard.seedMinutes.hint":
    "Fertige Torrents dieser Kategorie hören so lange nach der Veröffentlichung auf zu seeden. 0 bedeutet kein Limit; leer folgt der Einstellung unter Downloads.",
  "settings.categoriesCard.seedMinutes.error":
    "Gib ganze Minuten ein oder lass das Feld leer",
  "settings.categoriesCard.seedFollow": "Einstellung unter Downloads",
  "settings.downloadsPane.seeding.title": "Torrents seeden",
  "settings.downloadsPane.seeding.description":
    "Ein fertiger Torrent wird wie jeder Download veröffentlicht und lädt weiter aus seinen eigenen Dateien hoch, bis ein Limit erreicht ist; danach werden diese Dateien entfernt. Die veröffentlichte Kopie wird nie angetastet. Eine Kategorie kann eigene Limits setzen.",
  "settings.downloadsPane.seeding.enabled": "Fertige Torrents weiter seeden",
  "settings.downloadsPane.seeding.enabled.hint":
    "Aus: Ein fertiger Torrent wird veröffentlicht und gestoppt.",
  "settings.downloadsPane.seeding.ratio": "Ratio-Limit",
  "settings.downloadsPane.seeding.ratio.hint":
    "Bei dieser Ratio stoppen (hochgeladen / Größe). 0 bedeutet kein Limit.",
  "settings.downloadsPane.seeding.minutes": "Seed-Zeit-Limit (Minuten)",
  "settings.downloadsPane.seeding.minutes.hint":
    "So lange nach der Veröffentlichung stoppen. 0 bedeutet kein Limit.",
  "settings.downloadsPane.seeding.save": "Seeding-Einstellungen speichern",
  "settings.downloadsPane.seeding.saved": "Seeding-Einstellungen gespeichert",
  "settings.downloadsPane.seeding.ratioError":
    "Gib eine Ratio von 0 bis 1000 ein",
  "settings.downloadsPane.seeding.minutesError": "Gib ganze Minuten ein",
  "settings.debrid.state.ok": "Funktioniert",
  "settings.debrid.state.unknown": "Noch nicht geprüft",
  "settings.debrid.state.refused": "Token abgelehnt",
  "settings.debrid.state.expired": "Kein Premium",
  "settings.debrid.state.down": "Dienst fehlerhaft",
  "settings.debrid.state.rateLimited": "Ratenbegrenzt",
  "settings.debrid.state.full": "Alle Slots belegt",
  "settings.debrid.premiumUntil":
    "Premium bis {date}: noch {days, plural, one {# Tag} other {# Tage}}.",
  "settings.debrid.premiumEnded": "Premium endete am {date}.",
  "settings.debrid.premiumNone": "Kein aktives Premium.",
  "settings.debrid.premiumSoon": "Premium endet bald",
  "settings.debrid.slotsUsed": "{used} von {slots} Slots belegt",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# Auftrag läuft} other {# Aufträge laufen}} auf diesem Konto",
  "settings.debrid.backoff": "Gonzo versucht dieses Konto um {time} erneut.",
  "settings.debrid.errors": "Letzte Fehler",
  "settings.debrid.slots": "Slots",
  "settings.debrid.slots.hint":
    "Wie viele Aufträge gleichzeitig auf diesem Konto laufen dürfen; 0 setzt kein Limit von Gonzo. Ein volles Konto wird übersprungen, wenn eine Kategorie mit mehreren Konten eines auswählt.",
  "settings.debrid.slotsAria": "Slots des Debrid-Kontos {name}",
  "settings.debrid.slotsError": "Gib eine ganze Zahl von 0 bis 1000 ein.",
  "settings.categoriesCard.debrid.fallback": "Ausweichkonto {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Ein Auftrag geht an das erste Konto, das funktioniert und einen freien Slot hat. Fällt ein Konto aus, bevor der Download beginnt, wechselt der Auftrag zum nächsten.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Dieses Ausweichkonto entfernen",
  "settings.categoriesCard.debrid.fallback.add": "Ausweichkonto hinzufügen",
  "settings.categoriesCard.debrid.fallback.pick": "Konto wählen",
  "settings.debrid.premiumUnknown":
    "Der Dienst gibt nicht an, wann das Premium endet.",
  "settings.panes.protocols": "Protokolle",
  "settings.panes.arr": "Sonarr und Radarr",
  "settings.panes.notify": "Benachrichtigungen und Webhooks",
} satisfies Record<keyof typeof settingsA, string>;
