import type { settingsC } from "../en/settingsC.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSettingsC = {
  "settings.signInBox.idle.1d": "1 Tag",
  "settings.signInBox.idle.7d": "7 Tage",
  "settings.signInBox.idle.30d": "30 Tage",
  "settings.signInBox.idle.never": "Nie",
  "settings.signInBox.idleSaved": "Inaktivitäts-Timeout gespeichert",
  "settings.signInBox.idleFailed":
    "Der Inaktivitäts-Timeout konnte nicht gespeichert werden",
  "settings.signInBox.signedOut": "{device} abgemeldet",
  "settings.signInBox.signOutFailed":
    "Diese Sitzung konnte nicht abgemeldet werden",
  "settings.signInBox.title": "Ihre Anmeldung",
  "settings.signInBox.description":
    "Passkeys funktionieren mit Touch ID, Windows Hello und Smartphones",
  "settings.signInBox.passkeys": "Passkeys",
  "settings.signInBox.noPasskeys": "Noch keine Passkeys",
  "settings.signInBox.needPublicUrl":
    "Setzen Sie GONZO_PUBLIC_URL, um Passkeys einzuschalten",
  "settings.signInBox.removePasskey": "Passkey {name} entfernen",
  "settings.signInBox.addPasskey": "Passkey hinzufügen",
  "settings.signInBox.password": "Passwort",
  "settings.signInBox.passwordHint": "{changed}; nur ohne Passkey nötig",
  "settings.signInBox.change": "Ändern",
  "settings.signInBox.twoFactor": "Zwei-Faktor-Code",
  "settings.signInBox.twoFactorHint":
    "Wird nach einem Passwort abgefragt, nie nach einem Passkey",
  "settings.signInBox.twoFactor.aria": "Zwei-Faktor",
  "settings.signInBox.idleLabel": "Inaktive Sitzungen abmelden nach",
  "settings.signInBox.idle.aria": "Inaktivitäts-Timeout",
  "settings.signInBox.activeSessions": "Aktive Sitzungen",
  "settings.signInBox.thisSession": "Diese Sitzung",
  "settings.signInBox.current": "Aktuell",
  "settings.signInBox.signOutAria": "{device} abmelden",
  "settings.signInBox.signOut": "Abmelden",
  "settings.signInBox.passkeyAdded": "Der Passkey {name} wurde hinzugefügt",
  "settings.signInBox.passkeyRemoved": "Der Passkey {name} wurde entfernt",
  "settings.signInBox.passwordChanged": "Ihr Passwort wurde geändert",
  "settings.signInBox.twoFactorOff": "Zwei-Faktor ist aus",
  "settings.users.scope.full.label": "Vollzugriff",
  "settings.users.scope.full.can":
    "Voll: hinzufügen, Warteschlange, Verlauf, entfernen",
  "settings.users.scope.addOnly.label": "Nur hinzufügen",
  "settings.users.scope.addOnly.can": "Nur hinzufügen",
  "settings.users.scope.readOnly.label": "Nur lesen",
  "settings.users.scope.readOnly.can": "Nur lesen",
  "settings.users.scope.ownJobs.label": "Eigene Aufträge hinzufügen und lesen",
  "settings.users.scope.ownJobs.can": "Nur hinzufügen und lesen",
  "settings.users.scope.metrics.label": "Nur Metriken (Prometheus)",
  "settings.users.scope.metrics.can": "Liest nur /metrics",
  "settings.users.scope.mcp.label": "MCP (nur lesen)",
  "settings.users.scope.mcp.can": "Liest nur über den MCP-Server",
  "settings.users.scope.stream.label": "Nur Medien abspielen",
  "settings.users.scope.stream.can":
    "Spielt die Mediendateien von Aufträgen ab, sonst nichts",
  "settings.users.scope.widget.label": "Dashboard-Widget",
  "settings.users.scope.widget.can":
    "Liest die Widget-Zusammenfassung und die Listen von Warteschlange und Verlauf, sonst nichts",
  "settings.users.ago.never": "nie",
  "settings.users.ago.now": "jetzt",
  "settings.users.ago.minutes": "vor {n} Min.",
  "settings.users.ago.yesterday": "gestern",
  "settings.users.ago.days": "vor {n} T.",
  "settings.users.signIn.tokenOnly": "Nur Token",
  "settings.users.signIn.passkey":
    "Passkey · {count, plural, one {# Gerät} other {# Geräte}}",
  "settings.users.signIn.passwordTotp": "Passwort + TOTP",
  "settings.users.signIn.password": "Passwort",
  "settings.users.changed.never": "Nie geändert",
  "settings.users.changed.today": "Heute geändert",
  "settings.users.changed.days":
    "Geändert vor {count, plural, one {# Tag} other {# Tagen}}",
  "settings.signInDialogs.currentPassword": "Aktuelles Passwort",
  "settings.signInDialogs.twoFactorCode": "Zwei-Faktor-Code",
  "settings.signInDialogs.addPasskey.title": "Einen Passkey hinzufügen",
  "settings.signInDialogs.addPasskey.description":
    "Ihr Gerät fragt nach Touch ID, Windows Hello, einer PIN oder einem Sicherheitsschlüssel.",
  "settings.signInDialogs.createPasskey": "Passkey erstellen",
  "settings.signInDialogs.name": "Name",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Damit Sie Ihre Passkeys unterscheiden können. Optional.",
  "settings.signInDialogs.removePasskey.title": "Den Passkey {name} entfernen?",
  "settings.signInDialogs.removePasskey.description":
    "Geben Sie zur Bestätigung Ihr Passwort ein. Sie können sich damit nicht mehr anmelden.",
  "settings.signInDialogs.removePasskey": "Passkey entfernen",
  "settings.signInDialogs.password.tooShort":
    "Das neue Passwort muss mindestens 8 Zeichen lang sein",
  "settings.signInDialogs.password.mismatch":
    "Die neuen Passwörter stimmen nicht überein",
  "settings.signInDialogs.changePassword": "Passwort ändern",
  "settings.signInDialogs.newPassword": "Neues Passwort",
  "settings.signInDialogs.confirmPassword": "Neues Passwort bestätigen",
  "settings.signInDialogs.codesCopied": "Wiederherstellungscodes kopiert",
  "settings.signInDialogs.codesCopyFailed":
    "Die Wiederherstellungscodes konnten nicht kopiert werden",
  "settings.signInDialogs.recovery.title":
    "Speichern Sie Ihre Wiederherstellungscodes",
  "settings.signInDialogs.recovery.description":
    "Jeder Code meldet Sie einmal an, falls Sie Ihren Authenticator verlieren. Sie werden nur jetzt angezeigt.",
  "settings.signInDialogs.recovery.copy": "Codes kopieren",
  "settings.signInDialogs.recovery.saved": "Ich habe sie gespeichert",
  "settings.signInDialogs.recovery.aria": "Wiederherstellungscodes",
  "settings.signInDialogs.enrol.title": "Zwei-Faktor einschalten",
  "settings.signInDialogs.enrol.description":
    "Fügen Sie dieses Konto einer Authenticator-App hinzu und geben Sie dann den angezeigten Code ein.",
  "settings.signInDialogs.enrol.confirm": "Code bestätigen",
  "settings.signInDialogs.enrol.start": "Starten",
  "settings.signInDialogs.enrol.secret": "Geheimnis",
  "settings.signInDialogs.enrol.secret.hint":
    "Geben Sie es in Ihre Authenticator-App ein, wenn Sie den Link unten nicht öffnen können.",
  "settings.signInDialogs.enrol.link": "Einrichtungslink (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Code aus der App",
  "settings.signInDialogs.enrol.note":
    "Nach einem Passwort verlangt die Anmeldung einen 6-stelligen Code. Ein Passkey nie.",
  "settings.signInDialogs.disable.title": "Zwei-Faktor ausschalten?",
  "settings.signInDialogs.disable.description":
    "Geben Sie zur Bestätigung Ihr Passwort ein. Ihre Wiederherstellungscodes funktionieren dann nicht mehr.",
  "settings.signInDialogs.disable.button": "Ausschalten",
  "settings.signInDialogs.password": "Passwort",
  "settings.usersBox.signIn.password": "Passwort",
  "settings.usersBox.signIn.token": "Nur Token: ein Link für ein Wanddisplay",
  "settings.usersBox.role.admin": "Admin: ändert alles",
  "settings.usersBox.role.viewer": "Betrachter: sieht, kann nichts ändern",
  "settings.usersBox.enterUsername": "Geben Sie einen Benutzernamen ein",
  "settings.usersBox.passwordTooShort":
    "Das Passwort muss mindestens 8 Zeichen lang sein",
  "settings.usersBox.invite.title": "Benutzer einladen",
  "settings.usersBox.invite.descriptionToken":
    "Ein Betrachter, der sich mit einem Link statt mit einem Passwort anmeldet: für ein Wanddisplay. Sie erhalten den Link einmal, nachdem Sie ihn erstellt haben.",
  "settings.usersBox.invite.descriptionPassword":
    "Der Benutzer meldet sich mit diesem Passwort an und kann dann einen eigenen Passkey hinzufügen.",
  "settings.usersBox.invite.createKiosk": "Kiosk erstellen",
  "settings.usersBox.invite.createUser": "Benutzer erstellen",
  "settings.usersBox.username": "Benutzername",
  "settings.usersBox.email": "E-Mail",
  "settings.usersBox.email.optional": "Optional",
  "settings.usersBox.signInField": "Anmeldung",
  "settings.usersBox.role": "Rolle",
  "settings.usersBox.role.tokenHint":
    "Ein Konto nur mit Token ist immer ein Betrachter",
  "settings.usersBox.initialPassword": "Anfangspasswort",
  "settings.usersBox.updated": "{name} wurde aktualisiert",
  "settings.usersBox.edit.title": "{name} bearbeiten",
  "settings.usersBox.resetPassword": "Passwort zurücksetzen",
  "settings.usersBox.resetPassword.hint":
    "Leer lassen, um das aktuelle Passwort zu behalten. Alle seine Sitzungen enden.",
  "settings.usersBox.resetTotp": "Zwei-Faktor zurücksetzen",
  "settings.usersBox.resetTotp.hint":
    "Entfernt den Authenticator und die Wiederherstellungscodes; der Benutzer kann sich erneut registrieren.",
  "settings.usersBox.deleted": "{name} wurde gelöscht",
  "settings.usersBox.title": "Benutzer",
  "settings.usersBox.sub":
    "Betrachter sehen alles und ändern nichts: kein Pausieren, Hinzufügen oder Löschen",
  "settings.usersBox.inviteButton": "Benutzer einladen",
  "settings.usersBox.what": "die Benutzer",
  "settings.usersBox.col.user": "Benutzer",
  "settings.usersBox.col.role": "Rolle",
  "settings.usersBox.col.signIn": "Anmeldung",
  "settings.usersBox.col.lastActive": "Zuletzt aktiv",
  "settings.usersBox.col.actions": "Aktionen",
  "settings.usersBox.badge.admin": "Admin",
  "settings.usersBox.badge.viewer": "Betrachter",
  "settings.usersBox.revoked": " · widerrufen",
  "settings.usersBox.now": "jetzt",
  "settings.usersBox.editAria": "{name} bearbeiten",
  "settings.usersBox.moreAria": "Mehr für {name}",
  "settings.usersBox.rotateToken": "Token rotieren",
  "settings.usersBox.revokeToken": "Token widerrufen",
  "settings.usersBox.deleteUser": "Benutzer löschen",
  "settings.usersBox.invited": "{name} wurde eingeladen",
  "settings.usersBox.delete.title": "{name} löschen?",
  "settings.usersBox.delete.body":
    "Der Benutzer kann sich nicht mehr anmelden, und seine Sitzungen und Passkeys enden sofort.",
  "settings.storageSection.check.checking": "Wird geprüft",
  "settings.storageSection.check.missing": "Fehlt",
  "settings.storageSection.check.notFolder": "Kein Ordner",
  "settings.storageSection.check.notWritable": "Nicht beschreibbar",
  "settings.storageSection.check.writable": "Beschreibbar",
  "settings.storageSection.hint.free": "{size} frei",
  "settings.storageSection.hint.sameAsComplete":
    "gleicher Datenträger wie „Fertig“",
  "settings.storageSection.hint.differentFromComplete":
    "anderer Datenträger als „Fertig“",
  "settings.storageSection.hint.sameAsIncomplete":
    "gleicher Datenträger wie „Unvollständig“",
  "settings.storageSection.hint.differentFromIncomplete":
    "anderer Datenträger als „Unvollständig“",
  "settings.storageSection.thresholdRule":
    "Geben Sie einen Anteil wie 8 % oder eine Größe wie 20 GB ein, oder „Aus“.",
  "settings.storageSection.factorRule":
    "Geben Sie einen Faktor von 1 bis 10 ein, zum Beispiel 1,1.",
  "settings.storageSection.saved": "Speichereinstellungen gespeichert",
  "settings.storageSection.savedWithNote": "Gespeichert, mit einem Hinweis",
  "settings.storageSection.what": "die Speichereinstellungen",
  "settings.storageSection.sameDisk":
    "Gleicher Datenträger: Fertige Aufträge werden an ihren Platz verschoben",
  "settings.storageSection.differentDisk":
    "Anderer Datenträger: Fertige Aufträge werden kopiert, geprüft und dann veröffentlicht",
  "settings.storageSection.runningKeep":
    "Laufende Aufträge behalten {dirs}, bis sie fertig sind",
  "settings.storageSection.belowMinimum":
    "Unter dem Minimum: Laufende Downloads warten auf Platz.",
  "settings.storageSection.lastScanFound":
    " Der letzte Scan fand {count, plural, one {# Element} other {# Elemente}}, {size}.",
  "settings.storageSection.lastScanNothing": " Der letzte Scan fand nichts.",
  "settings.storageSection.title": "Speicher",
  "settings.storageSection.description":
    "Jeder Ordner wird beim Speichern auf Berechtigungen und freien Platz geprüft",
  "settings.storageSection.save.aria": "Speicher speichern",
  "settings.storageSection.incomplete": "Ordner für unvollständige Downloads",
  "settings.storageSection.incomplete.hint":
    "Teil-Downloads und Reparaturarbeit",
  "settings.storageSection.complete": "Ordner für fertige Downloads",
  "settings.storageSection.complete.hint": "Fertige Downloads",
  "settings.storageSection.pause": "Annahme pausieren unter",
  "settings.storageSection.pause.hint":
    "Beim Ordner für unvollständige Downloads; Aufträge warten, statt fehlzuschlagen",
  "settings.storageSection.pause.aria": "Pausen-Schwelle",
  "settings.storageSection.reserve": "Reserve fürs Entpacken",
  "settings.storageSection.reserve.hint":
    "Aus den Archivgrößen geschätzt; unbekannte Größen zählen {factor}×",
  "settings.storageSection.reserve.aria": "Entpack-Reserve",
  "settings.storageSection.orphans": "Verwaiste Dateien bereinigen",
  "settings.storageSection.orphans.hint":
    "Dateien, die keinem Auftrag gehören, wöchentlich geprüft; vor dem Entfernen angezeigt",
  "settings.storageSection.orphans.auto":
    "Entfernen, was der Scan findet, ohne zu fragen",
  "settings.storageSection.unimported": "Vor nicht importierter Ausgabe warnen",
  "settings.storageSection.unimported.hint":
    "Minuten, die ein fertiger Download in seinem Ordner bleiben darf, bevor er als „Nicht importiert“ markiert wird und Sie benachrichtigt werden; 0 ist aus. Es zählen nur Downloads, die eine andere App hinzugefügt hat.",
  "settings.storageSection.unimported.aria":
    "Minuten, bevor eine Ausgabe als nicht importiert gilt",
  "settings.storageSection.unimported.rule":
    "Verwenden Sie eine ganze Zahl von Minuten von 0 bis 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# Download} other {# Downloads}} ({size}) nicht importiert.",
  "settings.storageSection.unimported.show": "Im Verlauf anzeigen",
  "settings.storageSection.owner": "Dateibesitz",
  "settings.storageSection.owner.hint":
    "Besitzer und Modus für veröffentlichte Dateien",
  "settings.storageSection.owner.cannotChange":
    "Der Besitzer kann von diesem Prozess nicht geändert werden; nur der Modus wird angewendet.",
  "settings.storageSection.owner.aria": "Dateibesitzer",
  "settings.storageSection.mode.aria": "Dateimodus",
  "settings.storageSettings.off": "Aus",
  "settings.storageSettings.offWord": "aus",
  "settings.watchSection.lastScan.never": "Noch nicht gescannt",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# Datei} other {# Dateien}} um {time} hinzugefügt",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# Datei} other {# Dateien}} um {time} hinzugefügt, {failed, plural, one {# Datei} other {# Dateien}} abgelehnt",
  "settings.watchSection.what": "der überwachte Ordner",
  "settings.watchSection.intervalRule":
    "Geben Sie ganze Sekunden von 1 bis 3600 ein.",
  "settings.watchSection.saved": "Überwachter Ordner gespeichert",
  "settings.watchSection.turnedOff": "Überwachter Ordner ausgeschaltet",
  "settings.watchSection.scan.added":
    "{count, plural, one {# Datei} other {# Dateien}} hinzugefügt",
  "settings.watchSection.scan.failed":
    "{count, plural, one {# Datei konnte} other {# Dateien konnten}} nicht hinzugefügt werden.",
  "settings.watchSection.scan.error": "Der Scan ist fehlgeschlagen",
  "settings.watchSection.title": "Überwachter Ordner",
  "settings.watchSection.description":
    "Aus diesem Ordner werden NZB-Dateien (auch gepackte oder komprimierte), Torrent-Dateien, .magnet-Dateien, Metalinks und Linkdateien (.url oder .txt, eine Adresse pro Zeile) übernommen: Sie werden hinzugefügt und dann nach processed/ verschoben. Eine Datei, die sich nicht hinzufügen lässt, wird mit der Begründung nach failed/ verschoben. Andere Dateien bleiben unberührt",
  "settings.watchSection.save.aria": "Überwachten Ordner speichern",
  "settings.watchSection.fromConfig":
    "Der Ordner stammt aus der Container-Konfiguration, bis Sie hier einen speichern",
  "settings.watchSection.folder": "Ordner",
  "settings.watchSection.folder.hint":
    "Alle {seconds} s gescannt. Leer lassen, um die Überwachung auszuschalten",
  "settings.watchSection.folder.aria": "Überwachter Ordner",
  "settings.watchSection.interval": "Scan-Intervall",
  "settings.watchSection.interval.hint": "Sekunden zwischen Scans, 1 bis 3600",
  "settings.watchSection.interval.aria": "Scan-Intervall in Sekunden",
  "settings.watchSection.sub": "Kategorie aus Unterordner",
  "settings.watchSection.sub.hint":
    "/watch/tv/x.torrent landet in der Kategorie tv",
  "settings.watchSection.lastScan": "Letzter Scan",
  "settings.watchSection.scanNow": "Jetzt scannen",
  "settings.timeZoneField.currentTime": "Aktuelle Uhrzeit",
  "settings.timeZoneField.label": "Zeitzone",
  "settings.timeZoneField.choices": "{label} Auswahl",
  "settings.timeZoneField.none": "Keine Zone passt",
  "settings.tokens.scope.stream.label": "Medien abspielen",
  "settings.tokens.scope.stream.can":
    "Spielt die Mediendateien von Aufträgen ab, sonst nichts",
  "settings.tokens.scope.read.label": "Lesen",
  "settings.tokens.scope.read.can": "Nur lesen",
  "settings.tokens.scope.write.label": "Lesen und bedienen",
  "settings.tokens.scope.write.can": "Aufträge lesen, hinzufügen und steuern",
  "settings.tokens.scope.admin.label": "Alles, was ich darf",
  "settings.tokens.scope.admin.can": "Alles, was Sie dürfen",
  "settings.tokens.expiry.never": "Nie",
  "settings.tokens.expiry.30": "In 30 Tagen",
  "settings.tokens.expiry.90": "In 90 Tagen",
  "settings.tokens.expiry.365": "In einem Jahr",
  "settings.unpackingPolicy.enc.fail": "Den Auftrag fehlschlagen lassen",
  "settings.unpackingPolicy.enc.pause": "Pausieren und mich fragen",
  "settings.unpackingPolicy.enc.continue":
    "Fortfahren, das Archiv unverändert veröffentlichen",
  "settings.unpackingPolicy.dup.refuse":
    "Eine exakte Kopie ablehnen, ein ähnliches Release hinzufügen",
  "settings.unpackingPolicy.dup.allow": "Mit einem Hinweis hinzufügen",
  "settings.unpackingPolicy.dup.pause": "Pausiert hinzufügen und mich fragen",
  "settings.unpackingPolicy.dup.fail": "Als fehlgeschlagen hinzufügen",
  "settings.unpackingPolicy.dup.backup": "Als Backup behalten",
  "settings.unpackingPolicy.mode.off": "Aus",
  "settings.unpackingPolicy.mode.block":
    "Die aufgelisteten Endungen blockieren",
  "settings.unpackingPolicy.mode.allow":
    "Nur die aufgelisteten Endungen erlauben",
  "settings.unpackingPolicy.what": "Entpack-Einstellungen",
  "settings.unpackingPolicy.revealFailed":
    "Die Liste konnte nicht angezeigt werden",
  "settings.unpackingPolicy.attemptsRule":
    "Geben Sie eine Zahl von 1 bis 100 ein.",
  "settings.unpackingPolicy.saved.passwords":
    "Passworteinstellungen gespeichert",
  "settings.unpackingPolicy.saved.duplicates":
    "Umgang mit Duplikaten gespeichert",
  "settings.unpackingPolicy.saved.unwanted":
    "Einstellungen für unerwünschte Dateien gespeichert",
  "settings.unpackingPolicy.save.aria": "{what} speichern",
  "settings.unpackingPolicy.section.passwords":
    "Einstellungen für verschlüsselte Archive",
  "settings.unpackingPolicy.section.unwanted":
    "Einstellungen für unerwünschte Dateien",
  "settings.unpackingPolicy.section.duplicates": "Umgang mit Duplikaten",
  "settings.unpackingPolicy.enc.title": "Verschlüsselte Archive",
  "settings.unpackingPolicy.enc.description":
    "Passwörter des Auftrags, dann aus Ihrer Liste, werden der Reihe nach probiert; das, das funktioniert, bleibt am Auftrag",
  "settings.unpackingPolicy.list": "Passwortliste",
  "settings.unpackingPolicy.list.none":
    "Keine Passwörter gespeichert. Eines pro Zeile; als Geheimnis gespeichert und in Sicherungen versiegelt",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# Passwort} other {# Passwörter}} als Geheimnis gespeichert und in Sicherungen versiegelt; das Anzeigen der Liste wird im Audit-Protokoll festgehalten",
  "settings.unpackingPolicy.list.show": "Anzeigen und bearbeiten",
  "settings.unpackingPolicy.list.label": "Passwörter, eines pro Zeile",
  "settings.unpackingPolicy.list.aria": "Passwörter",
  "settings.unpackingPolicy.tries": "Probierte Passwörter pro Archiv",
  "settings.unpackingPolicy.tries.hint":
    "Hört nach so vielen aus Ihrer Liste und den abonnierten Listen zusammen auf, die darauf angerechnet werden; das eigene Passwort des Auftrags zählt nicht",
  "settings.passwordSources.what": "die Quellen der Passwortlisten",
  "settings.passwordSources.title": "Quellen von Passwortlisten",
  "settings.passwordSources.sub":
    "Listen von Archivpasswörtern, die Gonzo für Sie abruft und nach Ihrer eigenen Liste probiert. Klartext, ein Passwort pro Zeile, # für Kommentare, bis zu {entries} Passwörter. Sie zählen auf die pro Archiv probierten Passwörter",
  "settings.passwordSources.viewer":
    "Nur Administratoren können die Quellen der Passwortlisten sehen oder ändern.",
  "settings.passwordSources.empty":
    "Keine Quellen. Gonzo liefert keine Liste mit; fügen Sie eine https-Adresse oder eine Datei im Konfigurationsordner hinzu",
  "settings.passwordSources.add": "Quelle hinzufügen",
  "settings.passwordSources.refreshAll": "Alle aktualisieren",
  "settings.passwordSources.refreshedAll": "Passwortlisten aktualisiert",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# Quelle} other {# Quellen}} aktualisiert, {failed} fehlgeschlagen, {added, plural, one {# neues Passwort} other {# neue Passwörter}}",
  "settings.passwordSources.refreshAllFailed":
    "Die Passwortlisten konnten nicht aktualisiert werden",
  "settings.passwordSources.col.source": "Quelle",
  "settings.passwordSources.col.interval": "Aktualisierung",
  "settings.passwordSources.col.passwords": "Passwörter",
  "settings.passwordSources.col.lastFetch": "Letzter Abruf",
  "settings.passwordSources.col.on": "An",
  "settings.passwordSources.col.actions": "Aktionen",
  "settings.passwordSources.kind": "Art der Quelle",
  "settings.passwordSources.kind.url": "Webadresse",
  "settings.passwordSources.kind.file": "Datei im Konfigurationsordner",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "Datei",
  "settings.passwordSources.interval": "Aktualisierung",
  "settings.passwordSources.interval.hourly": "Stündlich",
  "settings.passwordSources.interval.6h": "Alle 6 Stunden",
  "settings.passwordSources.interval.daily": "Täglich",
  "settings.passwordSources.interval.weekly": "Wöchentlich",
  "settings.passwordSources.entries":
    "{count, plural, one {# Passwort} other {# Passwörter}}",
  "settings.passwordSources.never": "Noch nicht abgerufen",
  "settings.passwordSources.failed": "Fehlgeschlagen",
  "settings.passwordSources.enable.aria": "{name} verwenden",
  "settings.passwordSources.refreshNow.aria": "{name} jetzt aktualisieren",
  "settings.passwordSources.edit.aria": "{name} bearbeiten",
  "settings.passwordSources.refreshed": "{name} aktualisiert",
  "settings.passwordSources.refreshFailed": "{name} wurde nicht aktualisiert",
  "settings.passwordSources.changeFailed":
    "{name} konnte nicht geändert werden",
  "settings.passwordSources.retry":
    "Fehlgeschlagene Aufträge wiederholen, wenn eine Aktualisierung Passwörter hinzufügt",
  "settings.passwordSources.retry.hint":
    "Standardmäßig aus. Nach einer Aktualisierung, die Passwörter hinzugefügt hat, werden Aufträge, die in den letzten 7 Tagen fehlgeschlagen sind, weil ein Archiv ein Passwort brauchte, und noch ihre Dateien haben, einmal wiederholt",
  "settings.passwordSources.addTitle":
    "Eine Quelle für Passwortlisten hinzufügen",
  "settings.passwordSources.editTitle": "{name} bearbeiten",
  "settings.passwordSources.name.placeholder": "Meine Passwortliste",
  "settings.passwordSources.address": "Adresse",
  "settings.passwordSources.address.hint":
    "Nur https. Der Query-String wird als Geheimnis gespeichert und nie protokolliert",
  "settings.passwordSources.address.hintStored":
    "Die gespeicherte Adresse ist verborgen. Geben Sie die vollständige Adresse samt Query-String ein, um sie zu ändern",
  "settings.passwordSources.headerName": "Header-Name",
  "settings.passwordSources.headerName.hint":
    "Optional, zum Beispiel Authorization oder X-Token",
  "settings.passwordSources.headerValue": "Header-Wert",
  "settings.passwordSources.headerValue.hint":
    "Als Geheimnis gespeichert und in Sicherungen versiegelt. Maskierung ist hier keine Verschlüsselung",
  "settings.passwordSources.headerValue.hintStored":
    "Ein Wert ist gespeichert. Geben Sie einen neuen ein, um ihn zu ersetzen",
  "settings.passwordSources.file": "Datei",
  "settings.passwordSources.file.hint":
    "Relativ zum Konfigurationsordner ({dir}) oder ein absoluter Pfad darin. „Durchsuchen“ wählt einen Ordner; ergänzen Sie den Dateinamen",
  "settings.passwordSources.added": "Quelle hinzugefügt",
  "settings.passwordSources.saved": "Quelle gespeichert",
  "settings.passwordSources.deleted": "{name} entfernt",
  "settings.passwordSources.deleteConfirm":
    "Entfernen und ihre Passwörter vergessen",
  "settings.passwordSources.saveFailed":
    "Die Quelle konnte nicht gespeichert werden",
  "settings.unpackingPolicy.enc.when": "Wenn kein Passwort ein Archiv öffnet",
  "settings.unpackingPolicy.enc.when.hint":
    "Kategorien können im Bereich „Speicher und Kategorien“ eine eigene wählen. Fehlgeschlagene Aufträge erhalten den Grund encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Aktion bei verschlüsseltem Archiv",
  "settings.unpackingPolicy.unw.title": "Unerwünschte Dateien",
  "settings.unpackingPolicy.unw.description":
    "Wird beim Hinzufügen des Auftrags gegen die Dateinamen einer NZB geprüft und erneut gegen alles, was aus ihren Archiven entpackt wird",
  "settings.unpackingPolicy.unw.list": "Endungsliste",
  "settings.unpackingPolicy.unw.list.hint":
    "„Blockieren“ lehnt Dateien mit einer aufgelisteten Endung ab; „Erlauben“ lehnt jede Datei ohne eine ab",
  "settings.unpackingPolicy.unw.mode.aria": "Modus für unerwünschte Endungen",
  "settings.unpackingPolicy.unw.extensions": "Endungen",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Ohne Punkt, Groß-/Kleinschreibung egal; * und ? sind Platzhalter, etwa exe, scr oder r??. Wiederherstellungsdateien werden nie geprüft",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Wenn eine Datei unerwünscht ist",
  "settings.unpackingPolicy.unw.when.off":
    "Hat keine Wirkung, solange die Liste aus ist",
  "settings.unpackingPolicy.unw.when.on":
    "Der Grund wird am Auftrag angezeigt. Das Fortsetzen eines pausierten Auftrags akzeptiert die Datei",
  "settings.unpackingPolicy.unw.action.aria": "Aktion bei unerwünschter Datei",
  "settings.unpackingPolicy.dup.title": "Duplikate",
  "settings.unpackingPolicy.dup.description":
    "Ein Auftrag ist ein Duplikat eines nicht fehlgeschlagenen oder abgebrochenen, wenn es derselbe Download ist (dieselbe NZB, derselbe Torrent per Info-Hash oder dieselbe Web- oder Remote-Adresse) oder derselbe Name und dieselbe Größe und, sofern nicht abgelehnt, wenn es derselbe Film (Titel und Jahr) oder dieselbe Folge (Serie, Staffel und Folge oder Ausstrahlungsdatum) ist. Ein PROPER oder REPACK kommt einmal durch",
  "settings.unpackingPolicy.dup.when": "Wenn ein Auftrag ein Duplikat ist",
  "settings.unpackingPolicy.dup.when.hint":
    "Kategorien können im Bereich „Speicher und Kategorien“ eine eigene wählen. Der Grund und das Original werden am Auftrag angezeigt. Ein Backup startet, wenn das Original fehlschlägt. Apps, die Aufträge über die SABnzbd-API hinzufügen, werden genauso behandelt",
  "settings.unpackingPolicy.dup.aria": "Aktion bei Duplikat",
  "settings.qr.tooLong":
    "Der Text ist für einen QR-Code zu lang ({max} Bytes).",
  "settings.webhooks.event.jobAdded": "Auftrag hinzugefügt",
  "settings.webhooks.event.jobCompleted": "Auftrag abgeschlossen",
  "settings.webhooks.event.jobFailed": "Auftrag fehlgeschlagen",
  "settings.webhooks.event.jobNotImported": "Ergebnis nicht importiert",
  "settings.webhooks.event.jobHeld": "Auftrag angehalten",
  "settings.webhooks.event.diskLow": "Wenig Speicherplatz",
  "settings.webhooks.event.serverDown": "Server nicht erreichbar",
  "settings.webhooks.event.quotaLow": "Server-Kontingent",
  "settings.webhooks.event.queueFinished": "Warteschlange abgearbeitet",
  "settings.webhooks.event.queuePaused": "Warteschlange pausiert",
  "settings.webhooks.event.queueResumed": "Warteschlange fortgesetzt",
  "settings.webhooks.event.updateAvailable": "Update verfügbar",
  "settings.webhooks.event.backupUploadFailed":
    "Upload der Sicherung fehlgeschlagen",
  "settings.webhooks.noEvents": "Keine Ereignisse",
  "settings.webhooks.notAHeader":
    "„{line}“ ist kein Header; schreiben Sie ihn als Name: Wert.",
  "settings.webhooks.quietRule":
    "Verwenden Sie 24-Stunden-Zeiten, wie 23:00–07:00.",
  "settings.webhooks.device.browser": "Browser",
  "settings.webhooks.device.on": "{browser} auf {os}",
  "settings.thirdParty.group.mediaServers": "Medienserver",
  "settings.thirdParty.group.arr": "*arr-Apps",
  "settings.thirdParty.group.homeAutomation": "Hausautomation",
  "settings.thirdParty.group.custom": "Benutzerdefiniert",
  "settings.thirdParty.trigger.test": "Test",
  "settings.thirdParty.noTriggers": "Keine Auslöser",
  "settings.mqtt.summary":
    "Veröffentlicht den Status an einem MQTT-Broker, mit Home-Assistant-Discovery, und nimmt Befehle zum Pausieren, Fortsetzen und für das Geschwindigkeitslimit entgegen",
  "settings.mqtt.does": "Veröffentlicht den Status, nimmt Befehle entgegen",
  "settings.mqtt.connectedAt": "Verbunden {at}",
  "settings.mqtt.lostAt": "Nicht verbunden {at}",
  "settings.mqtt.editor.hint":
    "Gonzo hält eine Verbindung zum Broker und veröffentlicht den Status im eingestellten Intervall und sofort, wenn er zwischen Herunterladen, Pausiert und Leerlauf wechselt. Befehle kommen auf den Befehls-Topics des Basis-Topics an; der Verlauf listet jeden auf.",
  "settings.mqtt.test.hint":
    "Verbindet sich mit dem Broker mit einer eigenen Client-ID und veröffentlicht nichts.",
  "settings.mqtt.trigger.connection": "Verbindung",
  "settings.mqtt.trigger.command": "Befehl",
  "settings.mqtt.action.connected": "Verbunden",
  "settings.mqtt.action.disconnected": "Nicht verbunden",
  "settings.mqtt.action.pause": "Pausieren (Taste)",
  "settings.mqtt.action.resume": "Fortsetzen (Taste)",
  "settings.mqtt.action.downloads": "Schalter für Downloads",
  "settings.mqtt.action.limit": "Geschwindigkeitslimit (KiB/s)",
  "settings.mqtt.action.limitPercent":
    "Geschwindigkeitslimit (Anteil der Leitung)",
  "settings.mqtt.field.url.label": "Broker-Adresse",
  "settings.mqtt.field.url.help":
    "Das Schema ist mqtt, mqtts (TLS), ws oder wss. Der Port ist standardmäßig 1883 für mqtt, 8883 für mqtts, 80 für ws und 443 für wss.",
  "settings.mqtt.field.username.label": "Benutzername",
  "settings.mqtt.field.password.label": "Passwort",
  "settings.mqtt.field.password.help":
    "Versiegelt gespeichert; wird nie wieder angezeigt.",
  "settings.mqtt.field.clientId.label": "Client-ID",
  "settings.mqtt.field.clientId.help": "Muss auf dem Broker eindeutig sein.",
  "settings.mqtt.field.baseTopic.label": "Basis-Topic",
  "settings.mqtt.field.baseTopic.help":
    "Der Status geht an <base>/state, Befehle an <base>/command/..., die Verfügbarkeit an <base>/availability.",
  "settings.mqtt.field.discovery.label": "Discovery-Nachrichten",
  "settings.mqtt.field.discovery.help":
    "Veröffentlicht persistente Entitätskonfigurationen im MQTT-Discovery-Format, damit ein Hausautomationssystem die Sensoren, den Schalter und das Geschwindigkeitslimit selbst findet.",
  "settings.mqtt.field.discoveryPrefix.label": "Discovery-Präfix",
  "settings.mqtt.field.discoveryPrefix.help":
    "Das Discovery-Präfix Ihres Hausautomationssystems.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Statusnachrichten beibehalten (Retain)",
  "settings.mqtt.field.retain.help":
    "Behält den letzten Status auf dem Broker, damit ein neuer Abonnent ihn sofort sieht.",
  "settings.mqtt.field.interval.label": "Veröffentlichen alle",
  "settings.mqtt.field.interval.help":
    "Der Status wird auch sofort veröffentlicht, wenn er zwischen Herunterladen, Pausiert und Leerlauf wechselt.",
  "settings.mqtt.field.tlsVerify.label": "Prüfung des TLS-Zertifikats",
  "settings.mqtt.field.tlsVerify.help": "Gilt für mqtts:// und wss://.",
  "settings.mqtt.field.tlsCaFile.label": "CA-Zertifikatsdatei",
  "settings.mqtt.field.tlsCaFile.help":
    "Nur für einen Broker, dessen Zertifikat eine private Zertifizierungsstelle signiert hat: eine PEM-Datei mit dem Zertifikat dieser Stelle.",
  "settings.mqtt.option.yes": "Ja",
  "settings.mqtt.option.no": "Nein",
  "settings.mqtt.option.qos0": "0, höchstens einmal",
  "settings.mqtt.option.qos1": "1, mindestens einmal",
  "settings.mqtt.option.qos2": "2, genau einmal",
  "settings.mqtt.option.interval5": "5 Sekunden",
  "settings.mqtt.option.interval10": "10 Sekunden",
  "settings.mqtt.option.interval30": "30 Sekunden",
  "settings.mqtt.option.interval60": "60 Sekunden",
  "settings.mqtt.option.verify": "Das Zertifikat und den Hostnamen prüfen",
  "settings.mqtt.option.insecure": "Nicht prüfen (nicht empfohlen)",
  "settings.thirdParty.rule": "{action}, wenn {trigger}",
  "settings.thirdPartyCard.never": "Nie",
  "settings.thirdPartyCard.error": "Fehler",
  "settings.thirdPartyCard.retrying": "{code} · neuer Versuch {at}",
  "settings.thirdPartyCard.failed": "{code} · fehlgeschlagen {at}",
  "settings.thirdPartyCard.add.title": "Eine Integration hinzufügen",
  "settings.thirdPartyCard.add.description":
    "Wählen Sie die App, mit der Gonzo sprechen soll.",
  "settings.thirdPartyCard.toggleFailed": "{name} konnte nicht geändert werden",
  "settings.thirdPartyCard.test.reachable": "{name} ist erreichbar",
  "settings.thirdPartyCard.test.reachableInfo": "{name} ist erreichbar: {info}",
  "settings.thirdPartyCard.test.sent": "Testereignis an {name} gesendet",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. Es steht im Ausführungsverlauf.",
  "settings.thirdPartyCard.test.failed": "Test von {name} fehlgeschlagen",
  "settings.thirdPartyCard.test.noAnswer": "Keine Antwort.",
  "settings.thirdPartyCard.test.error": "{name} konnte nicht getestet werden",
  "settings.thirdPartyCard.what": "die Integrationen",
  "settings.thirdPartyCard.title": "Drittanbieter-Integrationen",
  "settings.thirdPartyCard.sub":
    "Verbinden Sie die Apps rund um Gonzo: Es meldet ihnen, wenn ein Download fertig ist, oder ruft eine beliebige URL auf. Gonzo ruft deren API auf; es führt nie Code aus.",
  "settings.thirdPartyCard.add": "Integration hinzufügen",
  "settings.thirdPartyCard.empty":
    "Noch keine Integrationen. Fügen Sie Sonarr, Plex, Jellyfin, Home Assistant oder einen benutzerdefinierten Webhook hinzu, damit eine App reagiert, wenn ein Auftrag fertig ist.",
  "settings.thirdPartyCard.caption": "Integrationen",
  "settings.thirdPartyCard.col.name": "Name",
  "settings.thirdPartyCard.col.does": "Was sie tut",
  "settings.thirdPartyCard.col.last": "Letzte Ausführung",
  "settings.thirdPartyCard.col.on": "An",
  "settings.thirdPartyCard.col.actions": "Aktionen",
  "settings.thirdPartyCard.enableAria": "{name} aktivieren",
  "settings.thirdPartyCard.testAria": "{name} testen",
  "settings.thirdPartyCard.editAria": "{name} bearbeiten",
  "settings.thirdPartyRuns.queued": "Zur erneuten Ausführung eingereiht.",
  "settings.thirdPartyRuns.connectionTest": "Verbindungstest",
  "settings.thirdPartyRuns.title": "Zustellverlauf",
  "settings.thirdPartyRuns.description":
    "Jede Ausführung einer Aktion, eine Zeile pro Versuch, neueste zuerst",
  "settings.thirdPartyRuns.footerNote":
    "Adressen zeigen nur Host und Pfad; Tokens, Query-Parameter und Geheimnisse werden nie aufbewahrt.",
  "settings.thirdPartyRuns.filter.integration": "Integration",
  "settings.thirdPartyRuns.filter.allIntegrations": "Alle Integrationen",
  "settings.thirdPartyRuns.filter.trigger": "Auslöser",
  "settings.thirdPartyRuns.filter.allTriggers": "Alle Auslöser",
  "settings.thirdPartyRuns.filter.result": "Ergebnis",
  "settings.thirdPartyRuns.filter.allResults": "Alle Ergebnisse",
  "settings.thirdPartyRuns.empty.filtered":
    "Keine Ausführung entspricht diesen Filtern.",
  "settings.thirdPartyRuns.empty.none":
    "Noch keine Integration wurde ausgeführt.",
  "settings.thirdPartyRuns.caption": "Ausführungen von Integrationen",
  "settings.thirdPartyRuns.col.when": "Wann",
  "settings.thirdPartyRuns.col.app": "App",
  "settings.thirdPartyRuns.col.trigger": "Auslöser",
  "settings.thirdPartyRuns.col.action": "Aktion",
  "settings.thirdPartyRuns.col.request": "Anfrage",
  "settings.thirdPartyRuns.col.result": "Ergebnis",
  "settings.thirdPartyRuns.col.took": "Dauer",
  "settings.thirdPartyRuns.col.attempt": "Versuch",
  "settings.thirdPartyRuns.col.actions": "Aktionen",
  "settings.thirdPartyRuns.signed": "signiert",
  "settings.thirdPartyRuns.detailsAria": "Details der Ausführung um {time}",
  "settings.thirdPartyRuns.details": "Details",
  "settings.thirdPartyRuns.rerunAria": "Erneut ausführen für {name}",
  "settings.thirdPartyRuns.rerun": "Erneut ausführen",
  "settings.thirdPartyRuns.requestBody": "Anfragetext",
  "settings.thirdPartyRuns.response": "Antwort",
  "settings.thirdPartyRuns.none": "(keine)",
  "settings.thirdPartyRuns.loadMore": "Mehr laden",
  "settings.keys.main.label": "Voller API-Schlüssel",
  "settings.keys.main.what":
    "Vollzugriff: Warteschlange, Verlauf, hinzufügen, entfernen",
  "settings.keys.main.aria": "API-Schlüssel",
  "settings.keys.nzb.label": "NZB-Schlüssel",
  "settings.keys.nzb.what":
    "Nur hinzufügen; sicher für Indexer und Browser-Erweiterungen",
  "settings.keys.nzb.aria": "NZB-Schlüssel",
  "settings.keys.showFailed":
    "Der Schlüssel „{scope}“ konnte nicht angezeigt werden",
  "settings.keys.copied": "Schlüssel kopiert",
  "settings.keys.copyFailed": "Kopieren nicht möglich",
  "settings.keys.copyFailed.body":
    "Zeigen Sie den Schlüssel an und kopieren Sie ihn von Hand.",
  "settings.keys.regenerated": "{label} wurde neu erzeugt",
  "settings.keys.regenerated.body":
    "Aktualisieren Sie jedes Tool, das den alten verwendet hat.",
  "settings.keys.regenerateFailed":
    "Der Schlüssel konnte nicht neu erzeugt werden",
  "settings.keys.regenerate.title": "{label} neu erzeugen?",
  "settings.keys.regenerate.button": "Schlüssel neu erzeugen",
  "settings.keys.regenerate.body":
    "Der aktuelle Schlüssel funktioniert sofort nicht mehr. Jedes Tool, das ihn verwendet, muss den neuen Schlüssel erhalten.",
  "settings.keys.unknownLabel": "Schlüssel „{scope}“",
  "settings.keys.reveal": "{name} anzeigen",
  "settings.keys.hide": "{name} ausblenden",
  "settings.keys.copy": "{name} kopieren",
  "settings.keys.regenerate": "{name} neu erzeugen",
  "settings.thirdPartyEditor.secret.stored": "Geheimnis {name} gespeichert",
  "settings.thirdPartyEditor.secret.stored.body":
    "Verweisen Sie in einem Header darauf als {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "{name} konnte nicht gelöscht werden",
  "settings.thirdPartyEditor.secret.legend": "Geheimnisse für Header",
  "settings.thirdPartyEditor.secret.hint":
    "Verweisen Sie in einem Header darauf als {ref}. Werte werden gespeichert und nie wieder angezeigt.",
  "settings.thirdPartyEditor.secret.usedHere": "von diesem Webhook verwendet",
  "settings.thirdPartyEditor.secret.usedBy":
    "von {count, plural, one {# Webhook} other {# Webhooks}} verwendet",
  "settings.thirdPartyEditor.secret.unused": "nicht verwendet",
  "settings.thirdPartyEditor.secret.deleteAria": "Geheimnis {name} löschen",
  "settings.thirdPartyEditor.secret.name": "Name des Geheimnisses",
  "settings.thirdPartyEditor.secret.value": "Wert des Geheimnisses",
  "settings.thirdPartyEditor.secret.store": "Geheimnis speichern",
  "settings.thirdPartyEditor.field.stored":
    "Gespeichert. Geben Sie einen neuen Wert ein, um ihn zu ersetzen.",
  "settings.thirdPartyEditor.field.optional": "Optional.",
  "settings.thirdPartyEditor.title.add": "{app} hinzufügen",
  "settings.thirdPartyEditor.title.edit": "{app} bearbeiten · {name}",
  "settings.thirdPartyEditor.added": "Integration hinzugefügt",
  "settings.thirdPartyEditor.saved": "Integration gespeichert",
  "settings.thirdPartyEditor.deleted": "{name} gelöscht",
  "settings.thirdPartyEditor.saveFailed":
    "Die Integration konnte nicht gespeichert werden",
  "settings.thirdPartyEditor.name": "Name",
  "settings.thirdPartyEditor.method": "Methode",
  "settings.thirdPartyEditor.method.get":
    "Sendet die Nutzdatenfelder als Query-Parameter",
  "settings.thirdPartyEditor.signing": "Signaturgeheimnis (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Gesendet als X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Nur diese Kategorien",
  "settings.thirdPartyEditor.categories.hint":
    "Leer lassen für jede Kategorie.",
  "settings.thirdPartyEditor.triggers": "Auslöser",
  "settings.thirdPartyEditor.rules.legend": "Wenn dies passiert, tue dies",
  "settings.thirdPartyEditor.rules.none":
    "Keine Auslöser. Fügen Sie einen hinzu, damit {app} etwas tut.",
  "settings.thirdPartyEditor.rules.action": "Aktion {n}",
  "settings.thirdPartyEditor.rules.trigger": "Auslöser {n}",
  "settings.thirdPartyEditor.rules.remove": "Regel {n} entfernen",
  "settings.thirdPartyEditor.rules.calls": "Ruft auf",
  "settings.thirdPartyEditor.rules.add": "Einen Auslöser hinzufügen",
  "settings.thirdPartyEditor.headers": "Header",
  "settings.thirdPartyEditor.headers.hint":
    "Einer pro Zeile, Name: Wert. Ein Wert darf {ref} sein.",
  "settings.thirdPartyEditor.payload": "Nutzdaten-Vorlage (optional)",
  "settings.thirdPartyEditor.payload.hint":
    "Leer lassen, um das unten gezeigte Standard-JSON zu senden.",
  "settings.thirdPartyEditor.payload.title": "Nutzdaten · {event}",
  "settings.thirdPartyEditor.testConnection": "Verbindung testen",
  "settings.thirdPartyEditor.test.custom": "Sendet ein Beispielereignis.",
  "settings.thirdPartyEditor.test.reads": "Liest {call}; ändert nichts.",
  "settings.thirdPartyEditor.docs": "API-Dokumentation von {app}",
  "settings.thirdPartyEditor.result.connected": "Verbunden",
  "settings.thirdPartyEditor.result.connectedInfo": "Verbunden · {info}",
  "settings.thirdPartyEditor.result.sent": "Gesendet",
  "settings.thirdPartyEditor.result.failed": "Der Test ist fehlgeschlagen",
  "settings.thirdPartyEditor.result.works":
    "Die Adresse und die Zugangsdaten funktionieren.",
  "settings.thirdPartyEditor.result.eventSent":
    "Ein Testereignis wurde gesendet.",
  "settings.usersBox.role.user":
    "Benutzer: fügt eigene Downloads hinzu und verwaltet sie",
  "settings.usersBox.badge.user": "Benutzer",
  "settings.usersBox.categories": "Kategorien, die er verwenden darf",
  "settings.usersBox.categories.hint":
    "Downloads landen im Ordner ihrer Kategorie, sodass Sie bestimmen, wo die Dateien eines Benutzers landen.",
  "settings.usersBox.categories.default": "Keine Kategorie (der Standard)",
  "settings.usersBox.categories.none":
    "Ist keine angekreuzt, kann dieser Benutzer keinen Download hinzufügen.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Keine Kategorien} one {# Kategorie} other {# Kategorien}}",
  "settings.quota.title": "Download-Kontingent",
  "settings.quota.sub":
    "Bytes, die ein Benutzer pro Tag, Woche oder Monat herunterladen darf, gezählt in {zone}. Ein Auftrag, der nicht mehr passt, bleibt in der Warteschlange und wird mit dem Grund zurückgehalten; er startet, wenn sich das Kontingent erneuert oder Sie die Sperre aufheben. Das Gewicht bestimmt den Anteil eines Benutzers an den Durchläufen, wenn die Warteschlange nach Benutzern geordnet ist.",
  "settings.quota.what": "die Download-Kontingente",
  "settings.quota.mine": "Ihr Download-Kontingent",
  "settings.quota.mineSub":
    "Was Sie in diesem Zeitraum heruntergeladen haben. Ihre Aufträge werden zurückgehalten, wenn es aufgebraucht ist.",
  "settings.quota.mineFigures":
    "Prioritätsgewicht {weight}, gleichzeitige Aufträge: {jobs}.",
  "settings.quota.daysAria":
    "An jedem der letzten 30 Tage heruntergeladene Bytes",
  "settings.quota.period": "Erneuert sich alle",
  "settings.quota.period.day": "Tag",
  "settings.quota.period.week": "Woche",
  "settings.quota.period.month": "Monat",
  "settings.quota.per.day": "pro Tag",
  "settings.quota.per.week": "pro Woche",
  "settings.quota.per.month": "pro Monat",
  "settings.quota.allowanceGb": "Kontingent (GB)",
  "settings.quota.jobsAtOnce": "Gleichzeitige Aufträge",
  "settings.quota.weight": "Prioritätsgewicht (1 bis 100)",
  "settings.quota.none": "Keines",
  "settings.quota.noLimit": "Kein Limit",
  "settings.quota.noAllowance":
    "Kein Kontingent: Downloads sind nicht begrenzt.",
  "settings.quota.usedOf": "{used} von {total} {per}",
  "settings.quota.renews": "Erneuert sich {when}.",
  "settings.quota.held": "Gesperrt",
  "settings.quota.lifted": "Sperre aufgehoben",
  "settings.quota.badAllowance":
    "Geben Sie das Kontingent als Anzahl Gigabyte ein oder lassen Sie das Feld leer für keines.",
  "settings.quota.badJobs":
    "Geben Sie eine Anzahl Aufträge von 0 bis 1000 ein.",
  "settings.quota.badWeight": "Geben Sie ein Gewicht von 1 bis 100 ein.",
  "settings.quota.saved": "Kontingent von {name} gespeichert",
  "settings.quota.liftedToast":
    "Sperre von {name} für diesen Zeitraum aufgehoben",
  "settings.quota.restoredToast": "Sperre von {name} wiederhergestellt",
  "settings.quota.groupFor": "Download-Kontingent von {name}",
  "settings.quota.save": "{name} speichern",
  "settings.quota.lift": "Sperre von {name} aufheben",
  "settings.quota.restore": "Sperre von {name} wiederherstellen",
  "settings.quota.remove": "Limits von {name} entfernen",
  "settings.webhooks.event.debridPremium": "Debrid-Premium läuft aus",
  "settings.webhooks.event.seedingGoal": "Seeding-Ziel erreicht",
  "settings.webhooks.event.killSwitch": "Torrent-Kill-Switch",
  "settings.webhooks.event.sourceDown": "Quelle ausgefallen oder wieder da",
} satisfies Record<keyof typeof settingsC, string>;
