import type { servers } from "../en/servers.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deServers = {
  "servers.page.sub":
    "{servers, plural, one {# Server} other {# Server}} · {conns} Verbindungen erlaubt · Tuner {tuner, select, on {an} other {aus}} · fehlende Artikel werden nach Priorität auf Fallback-Servern erneut versucht",
  "servers.page.import": "Aus SABnzbd importieren",
  "servers.page.testAll": "Alle testen",
  "servers.page.add": "Server hinzufügen",
  "servers.page.empty.title": "Noch keine Server",
  "servers.page.empty.description":
    "Fügen Sie Ihren Usenet-Provider hinzu, um mit dem Herunterladen zu beginnen.",
  "servers.page.error.delete": "{name} konnte nicht gelöscht werden: {error}",
  "servers.page.error.deleteAccount":
    "Das Konto {name} konnte nicht gelöscht werden: {error}",
  "servers.page.error.change": "{name} konnte nicht geändert werden: {error}",
  "servers.page.delete.server.title": "Diesen Server löschen?",
  "servers.page.delete.server.confirm": "Server löschen",
  "servers.page.delete.server.body":
    "wird entfernt. Bereits heruntergeladene Aufträge sind nicht betroffen.",
  "servers.page.delete.account.title": "Dieses Konto löschen?",
  "servers.page.delete.account.confirm": "Konto löschen",
  "servers.page.delete.account.bodyBefore": "Das Konto",
  "servers.page.delete.account.bodyAfter":
    "wird entfernt. Seine Server bleiben bestehen und verwenden jeweils ihr eigenes Verbindungslimit.",
  "servers.serverCard.primary": "Primär",
  "servers.serverCard.fallback": "Fallback",
  "servers.serverCard.noTls": "Kein TLS",
  "servers.serverCard.priority": "Priorität {n}",
  "servers.serverCard.required": "Erforderlich",
  "servers.serverCard.optional": "Optional",
  "servers.serverCard.group": "Gruppe {name}",
  "servers.serverCard.skipped": "Übersprungen",
  "servers.serverCard.down": "Ausgefallen",
  "servers.replies.title": "Serverantworten",
  "servers.replies.line": "Fehler: {top} ×{count} in der letzten Stunde",
  "servers.replies.lineMore":
    "Fehler: {top} ×{count} in der letzten Stunde und {more, plural, one {# weitere Antwort} other {# weitere Antworten}}",
  "servers.replies.details": "Details",
  "servers.replies.hide": "Ausblenden",
  "servers.replies.col.reply": "Antwort",
  "servers.replies.col.what": "Bedeutung",
  "servers.replies.col.hour": "Letzte Stunde",
  "servers.replies.col.total": "Seit Start",
  "servers.replies.col.last": "Zuletzt gesehen",
  "servers.replies.erroring": "Fehler",
  "servers.replies.kind.not_found": "nicht gefunden",
  "servers.replies.kind.removed": "entfernt",
  "servers.replies.kind.error": "Fehler",
  "servers.replies.kind.connection": "Verbindung",
  "servers.replies.explain.400":
    "Der Server fährt herunter oder bittet, es später zu versuchen (Dienst vorübergehend nicht verfügbar).",
  "servers.replies.explain.411":
    "Der Server hat den Artikel nicht (keine solche Newsgroup oder kein solcher Artikel).",
  "servers.replies.explain.423":
    "Der Server hat den Artikel nicht (kein Artikel mit dieser Nummer).",
  "servers.replies.explain.430":
    "Der Server hat den Artikel nicht: Er ist abgelaufen oder wurde nie empfangen.",
  "servers.replies.explain.451":
    "Aus rechtlichen Gründen entfernt: Der Provider hat den Artikel gelöscht (Takedown). Ein anderer Provider hat ihn vielleicht noch.",
  "servers.replies.explain.480":
    "Der Server verlangt eine Anmeldung, bevor er antwortet.",
  "servers.replies.explain.481":
    "Der Server hat Benutzernamen oder Passwort abgelehnt.",
  "servers.replies.explain.482":
    "Die Anmeldung wurde abgelehnt: Das Konto ist gesperrt, oder die Authentifizierung ist nicht in der richtigen Reihenfolge.",
  "servers.replies.explain.502":
    "Der Server hat die Verbindung oder die Anmeldung abgelehnt: zu viele Verbindungen für das Konto, oder das Konto ist nicht zugelassen.",
  "servers.replies.explain.503":
    "Der Server kann im Moment nicht bedienen (Programmfehler oder eine nicht unterstützte Funktion).",
  "servers.replies.explain.other":
    "Der Server antwortete mit einem Code, den Gonzo nicht kennt; sein eigener Text wird angezeigt.",
  "servers.replies.explain.timeout":
    "Der Server hat nicht rechtzeitig geantwortet (Timeout).",
  "servers.replies.explain.reset":
    "Die Verbindung wurde vom Server oder vom Netzwerk zurückgesetzt oder unterbrochen.",
  "servers.replies.explain.refused":
    "Der Server hat die Verbindung abgelehnt: Prüfen Sie Host und Port.",
  "servers.replies.explain.tls":
    "Die sichere Verbindung (TLS) ist fehlgeschlagen: Prüfen Sie das Zertifikat und die TLS-Einstellung.",
  "servers.replies.explain.dns": "Der Hostname konnte nicht aufgelöst werden.",
  "servers.replies.explain.eof":
    "Der Server hat die Verbindung mitten in einer Antwort geschlossen.",
  "servers.serverCard.healthy": "In Ordnung",
  "servers.serverCard.enable": "{name} aktivieren",
  "servers.serverCard.speed": "Geschwindigkeit",
  "servers.serverCard.latency": "Latenz p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Fehlend",
  "servers.serverCard.recovered": "Wiederhergestellt",
  "servers.serverCard.articles": "{n} Art.",
  "servers.serverCard.today": "Heute",
  "servers.serverCard.connections": "Verbindungen",
  "servers.serverCard.connections.tuner": "Verbindungen · Tuner: {word}",
  "servers.serverCard.connections.fallback":
    "Verbindungen · nur für fehlende Artikel genutzt",
  "servers.serverCard.quotaUsed": "Das Kontingent ist aufgebraucht.",
  "servers.serverCard.forecast": "{when} · noch {days} Tage bei {rate} pro Tag",
  "servers.serverCard.forecast.renews": "Wird vor dem Aufbrauchen erneuert",
  "servers.serverCard.forecast.runsOut": "Aufgebraucht {date}",
  "servers.serverCard.test.aria": "{name} testen",
  "servers.serverCard.edit.aria": "{name} bearbeiten",
  "servers.serverCard.tuningLog": "Tuning-Protokoll",
  "servers.serverCard.tuningLog.aria": "Tuning-Protokoll von {name}",
  "servers.serverCard.more": "Mehr für {name}",
  "servers.serverCard.requiredNote":
    "Er ist erforderlich: Downloads sind pausiert, bis er antwortet.",
  "servers.model.cost.block": "Blockkosten · {amount}",
  "servers.model.cost.blockFor": "Blockkosten · {amount} für {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} verbraucht",
  "servers.model.cost.monthly": "Monatliche Kosten · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB bei vollem Kontingent",
  "servers.model.tuner.starting": "startet",
  "servers.model.tuner.probing": "testet",
  "servers.model.tuner.holding": "hält",
  "servers.model.tuner.settled": "eingependelt",
  "servers.model.tuner.idle": "wartet auf Arbeit",
  "servers.model.tuner.pinned": "festgelegt",
  "servers.model.tuner.at": "{word} bei {n}",
  "servers.model.decision.start": "Start",
  "servers.model.decision.cap": "Begrenzen",
  "servers.model.decision.pin": "Festlegen",
  "servers.model.decision.auto": "Auto",
  "servers.model.decision.grow": "Erhöhen",
  "servers.model.decision.shrink": "Senken",
  "servers.model.decision.hold": "Halten",
  "servers.model.down.retryNow": "Neuer Versuch läuft.",
  "servers.model.down.retryIn": "Nächster Versuch in {time}.",
  "servers.model.down.failed": "Verbindung fehlgeschlagen",
  "servers.model.down.askedNow": "Wird jetzt erneut gefragt.",
  "servers.model.down.askedAt": "Wird um {at} erneut gefragt, in {time}.",
  "servers.model.down.skipped":
    "Optionaler Server, übersprungen seit {since} nach {failures, plural, one {# Fehler} other {# Fehlern}}. {when}",
  "servers.model.down.body":
    "Ausgefallen seit {since} nach {failures, plural, one {# Fehler} other {# Fehlern}}. {retry} Prüfen Sie Benutzername und Passwort oder den Ablauf des Kontos.",
  "servers.model.quota.block": "Blockkontingent · kein Zurücksetzen",
  "servers.model.quota": "Kontingent",
  "servers.model.quota.period":
    "{period, select, daily {Tageskontingent} weekly {Wochenkontingent} other {Monatskontingent}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Tageskontingent} weekly {Wochenkontingent} other {Monatskontingent}} · wird zurückgesetzt {reset}",
  "servers.testAlert.dns": "Server nicht gefunden",
  "servers.testAlert.tcp": "Verbindung nicht möglich",
  "servers.testAlert.proxy": "Proxy fehlgeschlagen",
  "servers.testAlert.tls": "Sichere Verbindung fehlgeschlagen",
  "servers.testAlert.auth": "Authentifizierung fehlgeschlagen",
  "servers.testAlert.failed": "Der Test ist fehlgeschlagen",
  "servers.testAlert.error": "Der Test konnte nicht ausgeführt werden",
  "servers.testAlert.testing": "Verbindung wird getestet…",
  "servers.testAlert.connected": "Verbunden",
  "servers.testAlert.connectedIn": "Verbunden in {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: unterstützt (verwendete Tiefe: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: nicht unterstützt (verwendete Tiefe: {depth}).",
  "servers.endpoints.pipeline.ok": "Pipelining-Tiefe {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining nicht unterstützt: Tiefe {depth} von {configured}. {reason}",
  "servers.testAlert.noRetention": "Der Server meldet seine Retention nicht.",
  "servers.testAlert.retention":
    "Retention: {days, plural, one {# Tag} other {# Tage}}.",
  "servers.testAlert.used":
    "{family}{address} verwendet{asSet, select, yes {, wie eingestellt} other {}}",
  "servers.testAlert.familySet": "Adressfamilie auf {family} gesetzt",
  "servers.testAlert.proxyUsed": "Über den SOCKS5-Proxy {proxy}",
  "servers.testAlert.noProxy": "Kein Proxy",
  "servers.testAlert.certExpired": "Zertifikat am {date} abgelaufen",
  "servers.testAlert.certValid": "Zertifikat gültig bis {date}",
  "servers.tunerCard.title": "Tuner-Entscheidungen · {name}",
  "servers.tunerCard.sub":
    "Alle {seconds} s mit Hysterese gemessen; Überschreibungen legen die Anzahl fest",
  "servers.tunerCard.pinned.aria": "Festgelegte Verbindungen für {name}",
  "servers.tunerCard.set": "Setzen",
  "servers.tunerCard.set.aria":
    "{name} auf diese Anzahl Verbindungen festlegen",
  "servers.tunerCard.mode.aria": "Tuning-Modus",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Festlegen",
  "servers.tunerCard.error.range":
    "Geben Sie eine ganze Zahl von 1 bis {max} ein",
  "servers.tunerCard.error.rangeNoCeiling":
    "Geben Sie eine ganze Zahl von 1 bis zur Obergrenze ein",
  "servers.tunerCard.notRunning":
    "Das adaptive Tuning läuft für diesen Server nicht.",
  "servers.tunerCard.disabled":
    "Das Tuning pausiert, solange dieser Server deaktiviert ist.",
  "servers.tunerCard.none": "Noch keine Tuning-Entscheidungen.",
  "servers.tunerCard.table.aria": "Tuning-Entscheidungen von {name}",
  "servers.tunerCard.col.time": "Zeit",
  "servers.tunerCard.col.connections": "Verbindungen",
  "servers.tunerCard.col.decision": "Entscheidung",
  "servers.tunerCard.col.reason": "Grund",
  "servers.tunerCard.col.goodput": "Goodput",
  "servers.tunerCard.fewer": "Weniger anzeigen",
  "servers.tunerCard.older": "{count} ältere anzeigen",
  "servers.accountsCard.title": "Gemeinsame Konten",
  "servers.accountsCard.sub":
    "Einträge, die sich ein Provider-Konto teilen, teilen dessen Verbindungskontingent auf",
  "servers.accountsCard.new": "Neues Konto",
  "servers.accountsCard.none":
    "Keine gemeinsamen Konten. Geben Sie zwei Einträgen eines Provider-Kontos dasselbe Kontingent, indem Sie sie einem Konto hinzufügen.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "noch keine Server",
  "servers.accountsCard.connections": "{used} / {max} Verbindungen",
  "servers.accountsCard.edit": "Konto {name} bearbeiten",
  "servers.accountsCard.error.name": "Der Kontoname ist erforderlich",
  "servers.accountsCard.error.max":
    "Ein Konto braucht ein gemeinsames Verbindungslimit von mindestens 1",
  "servers.accountsCard.name": "Kontoname",
  "servers.accountsCard.shared": "Gemeinsame Verbindungen",
  "servers.accountsCard.shared.hint": "Alle seine Einträge zusammen",
  "servers.accountsCard.members": "Server auf diesem Konto",
  "servers.accountsCard.addFirst": "Fügen Sie zuerst einen Server hinzu.",
  "servers.accountsCard.save": "Konto speichern",
  "servers.form.error.host": "Der Hostname ist erforderlich",
  "servers.form.error.port": "Der Port muss zwischen 1 und 65535 liegen",
  "servers.form.error.maxConns": "Mindestens eine Verbindung ist erforderlich",
  "servers.form.error.pipelineDepth":
    "Die Pipeline-Tiefe muss mindestens 1 betragen",
  "servers.form.error.priority": "Die Priorität muss eine ganze Zahl sein",
  "servers.form.error.retention": "Die Retention darf nicht negativ sein",
  "servers.form.error.providerGroup":
    "Der Gruppenname darf höchstens 64 Zeichen lang sein",
  "servers.form.error.proxy":
    "Verwenden Sie eine socks5://-Adresse, zum Beispiel socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Der Kontoname ist erforderlich",
  "servers.form.error.accountMax":
    "Ein Konto braucht ein gemeinsames Verbindungslimit von mindestens 1",
  "servers.form.error.costNegative": "Die Kosten dürfen nicht negativ sein",
  "servers.form.error.currency":
    "Die Währung muss ein dreibuchstabiger Code wie USD sein",
  "servers.form.error.quotaNegative": "Das Kontingent darf nicht negativ sein",
  "servers.form.error.quotaPeriod":
    "Wählen Sie für ein Kontingent täglich, wöchentlich oder monatlich",
  "servers.form.error.weekday": "Der Wochentag muss Sonntag bis Samstag sein",
  "servers.form.error.monthDay":
    "Der Tag des Monats muss zwischen 1 und 28 liegen",
  "servers.serverForm.error.save": "Der Server konnte nicht gespeichert werden",
  "servers.serverForm.edit": "{name} bearbeiten",
  "servers.serverForm.description":
    "Wird nur nach bestandenem Test gespeichert, es sei denn, Sie speichern trotzdem",
  "servers.serverForm.saveChanges": "Änderungen speichern",
  "servers.serverForm.saveServer": "Server speichern",
  "servers.serverForm.saveAnyway": "Trotzdem speichern",
  "servers.serverForm.name": "Anzeigename",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Port",
  "servers.serverForm.tls": "TLS mit Zertifikatsprüfung",
  "servers.serverForm.username": "Benutzername",
  "servers.serverForm.password": "Passwort",
  "servers.serverForm.password.stored":
    "Ein Passwort ist gespeichert. Es kann nicht erneut angezeigt werden. Geben Sie ein neues ein, um es zu ersetzen; lassen Sie das Feld unverändert, um es zu behalten.",
  "servers.serverForm.password.hint":
    "Auf diesem Server gespeichert und in der Oberfläche maskiert; Maskierung ist keine Verschlüsselung.",
  "servers.serverForm.password.show": "Anzeigen",
  "servers.serverForm.password.hide": "Ausblenden",
  "servers.serverForm.maxConns": "Max. Verbindungen",
  "servers.serverForm.maxConns.hint":
    "Eine Obergrenze; der Tuner findet die beste Anzahl",
  "servers.serverForm.pipelineDepth": "Pipeline-Tiefe",
  "servers.serverForm.ipVersion": "Adressfamilie",
  "servers.serverForm.ipVersion.hint":
    "„Automatisch“ nimmt, was das System bevorzugt. Wählen Sie eine, wenn die andere eine defekte Route hat",
  "servers.serverForm.ipVersion.auto": "Automatisch",
  "servers.serverForm.ipVersion.v4": "Nur IPv4",
  "servers.serverForm.ipVersion.v6": "Nur IPv6",
  "servers.serverForm.proxy": "SOCKS5-Proxy",
  "servers.serverForm.proxy.placeholder": "Den News-Server-Proxy verwenden",
  "servers.serverForm.proxy.hint":
    "socks5://[Benutzer:Passwort@]Host:Port. Leer verwendet den News-Server-Proxy aus den Einstellungen, falls gesetzt. TLS bleibt Ende-zu-Ende",
  "servers.serverForm.role": "Rolle",
  "servers.serverForm.account": "Provider-Konto",
  "servers.serverForm.account.hint":
    "Ein Kontingent mit anderen Einträgen desselben Kontos teilen",
  "servers.serverForm.account.own": "Eigenes Konto",
  "servers.serverForm.account.new": "Neues gemeinsames Konto…",
  "servers.serverForm.group": "Provider-Gruppe",
  "servers.serverForm.group.hint":
    "Einträge mit derselben Gruppe sind ein Provider: Ein Artikel, den einer von ihnen als fehlend meldet, wird bei den anderen nicht erfragt. Einträge auf einem gemeinsamen Konto sind bereits gruppiert.",
  "servers.serverForm.whenDown": "Wenn er nicht erreichbar ist",
  "servers.serverForm.whenDown.hint":
    "„Erforderlich“ pausiert Downloads, bis er wieder antwortet. „Optional“ überspringt ihn nach wiederholten Verbindungsfehlern für eine Wartezeit.",
  "servers.serverForm.whenDown.normal": "Umgehen",
  "servers.serverForm.whenDown.required": "Erforderlich: Downloads pausieren",
  "servers.serverForm.whenDown.optional": "Optional: eine Weile überspringen",
  "servers.serverForm.quota": "Kontingent",
  "servers.serverForm.quota.placeholder": "Kein Kontingent",
  "servers.serverForm.retention": "Retention (Tage)",
  "servers.serverForm.retention.hint":
    "Ältere Artikel werden bei diesem Server nach den anderen erfragt; 0 bedeutet unbekannt oder unbegrenzt",
  "servers.serverForm.skipRetention":
    "Artikel überspringen, die älter als die Retention sind",
  "servers.serverForm.skipRetention.hint":
    "Aus: Die Retention bestimmt nur die Reihenfolge. An: Dieser Server wird nie nach einem Artikel gefragt, der älter als seine Retention ist, sodass keine aussichtslosen Anfragen gestellt werden. Erfordert eine Retention über 0.",
  "servers.serverForm.quotaUnit": "Einheit des Kontingents",
  "servers.serverForm.quotaPeriod": "Zeitraum des Kontingents",
  "servers.serverForm.period.none": "Kein Kontingent",
  "servers.serverForm.period.block": "Block (kein Zurücksetzen)",
  "servers.serverForm.period.daily": "Täglich",
  "servers.serverForm.period.weekly": "Wöchentlich",
  "servers.serverForm.period.monthly": "Monatlich",
  "servers.serverForm.resetsOn": "Zurücksetzen am",
  "servers.serverForm.resetsDay": "Zurücksetzen am Tag des Monats",
  "servers.serverForm.resetsDay.hint": "1 bis 28",
  "servers.serverForm.priority": "Priorität",
  "servers.serverForm.priority.hint":
    "Niedrigere Zahlen werden zuerst versucht",
  "servers.serverForm.cost": "Kosten",
  "servers.serverForm.cost.placeholder": "Keine Kosten",
  "servers.serverForm.currency": "Währung",
  "servers.serverForm.costPer": "Die Kosten fallen an",
  "servers.serverForm.costPer.block": "Einmal für das Kontingent",
  "servers.serverForm.costPer.month": "Jeden Monat",
  "servers.endpoints.primaryLabel": "Bezeichnung dieser Adresse",
  "servers.endpoints.label": "Bezeichnung",
  "servers.endpoints.label.hint":
    "Zum Beispiel US oder EU. Wird in den Statistiken neben der Adresse angezeigt",
  "servers.endpoints.row": "Alternative Adresse {n}",
  "servers.endpoints.add": "Alternative Adresse hinzufügen",
  "servers.endpoints.hint":
    "Ein anderer Hostname oder Port desselben Kontos, zum Beispiel der anderen Region. Wird verwendet, wenn dieser ausfällt oder schlecht läuft, innerhalb desselben Verbindungslimits",
  "servers.endpoints.makePrimary": "Zur primären machen",
  "servers.endpoints.makePrimary.aria":
    "Zur primären machen: alternative Adresse {n}",
  "servers.endpoints.moveUp": "Alternative Adresse {n} nach oben",
  "servers.endpoints.moveDown": "Alternative Adresse {n} nach unten",
  "servers.endpoints.remove": "Alternative Adresse {n} entfernen",
  "servers.endpoints.mode": "Wie die Adressen verwendet werden",
  "servers.endpoints.mode.failover": "Failover",
  "servers.endpoints.mode.failover.hint":
    "Jede Verbindung nutzt die erste funktionierende Adresse. Fällt sie aus oder läuft deutlich schlechter, wechseln die Verbindungen zur nächsten, und zurück, sobald die erste eine Weile Testanfragen beantwortet hat",
  "servers.endpoints.mode.balance": "Lastverteilung",
  "servers.endpoints.mode.balance.hint":
    "Die Verbindungen werden nach Leistung und Fehlerhäufigkeit auf die funktionierenden Adressen verteilt. Eine gestörte Adresse bekommt keine, bis eine Testanfrage gelingt",
  "servers.endpoints.tuning": "Das Tuning die Adressen umsortieren lassen",
  "servers.endpoints.tuning.hint":
    "Ist eine Alternative stetig stabiler als die erste oder hat sie eine deutlich höhere Übertragungsgeschwindigkeit, verschiebt das Tuning sie an die erste Stelle und hält den Grund fest. Sie können das rückgängig machen, was auch die Reihenfolge so belässt",
  "servers.endpoints.spools": "Die Adressen halten unterschiedliche Artikel",
  "servers.endpoints.spools.hint":
    "Aus für Regionen eines Providers: Ein Artikel, den eine Adresse als fehlend meldet, wird bei den anderen nicht erfragt. Schalten Sie es ein, wenn es getrennte Speicher sind",
  "servers.endpoints.ceiling":
    "Das Verbindungslimit und das gemeinsame Limit des Kontos zählen alle Adressen zusammen, auch während Verbindungen zwischen ihnen wechseln",
  "servers.endpoints.state.down": "Ausgefallen",
  "servers.endpoints.state.using": "In Benutzung",
  "servers.endpoints.state.balancing": "In Rotation",
  "servers.endpoints.state.standby": "In Bereitschaft",
  "servers.endpoints.weight": "Anteil {pct}",
  "servers.endpoints.downSince":
    "Ausgefallen seit {since}: {error}. Nächster Test {next}, {ok} in Folge erfolgreich",
  "servers.endpoints.fig.connections": "Verbindungen",
  "servers.endpoints.fig.data": "Daten",
  "servers.endpoints.fig.articles": "Artikel",
  "servers.endpoints.fig.answers":
    "{ok} gefunden, {missing} fehlen, {failed} fehlgeschlagen",
  "servers.endpoints.fig.articles.title": "{pct} der Antworten fehlten",
  "servers.endpoints.fig.latency": "Latenz p95",
  "servers.endpoints.stats.aria": "Adressen von {name}",
  "servers.endpoints.stats.failover": "Adressen, Failover",
  "servers.endpoints.stats.balance": "Adressen, Lastverteilung",
  "servers.serverCard.endpoints.failover": "{n} Adressen, Failover",
  "servers.serverCard.endpoints.balance": "{n} Adressen, verteilt",
  "servers.form.error.endpointLabel":
    "Die Bezeichnung darf höchstens 32 Zeichen lang sein",
  "servers.form.error.endpointTwice": "Diese Adresse ist doppelt aufgeführt",
  "servers.replies.col.endpoint": "Adresse",
  "servers.testAlert.endpoints.allOk": "Alle {n} Adressen verbinden",
  "servers.testAlert.endpoints.failed":
    "{bad} von {n} Adressen verbinden nicht",
  "servers.testAlert.endpoints.row.ok":
    "verbunden in {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "kein TLS",
  "servers.endpointTuner.title": "Adressreihenfolge von {name}",
  "servers.endpointTuner.sub":
    "Das Tuning verschiebt eine Adresse erst nach vorn, nachdem sie über mindestens 15 Minuten (drei Messungen) stetig besser war als die erste: weniger Fehler, stabiler oder eine deutlich höhere Übertragungsgeschwindigkeit. Jede Verschiebung nennt ihre Zahlen",
  "servers.endpointTuner.none":
    "Das Tuning hat die Reihenfolge der Adressen nicht geändert",
  "servers.endpointTuner.locked":
    "Die Reihenfolge ist gesperrt: Das Tuning lässt sie unverändert",
  "servers.endpointTuner.table.aria":
    "Änderungen der Adressreihenfolge von {name}",
  "servers.endpointTuner.col.order": "Neue Reihenfolge",
  "servers.endpointTuner.figure":
    "{name}: {requests} Anfragen, {errors} Fehler, {speed} pro Verbindung, {downs}-mal ausgefallen",
  "servers.endpointTuner.undone": "Rückgängig gemacht",
  "servers.endpointTuner.undo": "Rückgängig",
  "servers.endpointTuner.undo.aria":
    "Die letzte Umsortierung der Adressen von {name} rückgängig machen",
  "servers.hours.title": "Provider-Zeiten von {name}",
  "servers.hours.sub":
    "Gonzo vergleicht jeden Wochentag und jede Stunde mit den übrigen Stunden des Servers der letzten 4 Wochen. Wochentage und Stunden gelten in der Zeitzone des Zeitplans, {zone}",
  "servers.hours.server": "Server",
  "servers.hours.mode.label": "Provider-Zeiten von {name}",
  "servers.hours.mode.off": "Aus",
  "servers.hours.mode.suggest": "Nur vorschlagen",
  "servers.hours.mode.apply": "Anwenden",
  "servers.hours.mode.hint.off":
    "Aus: Die Zeiten dieses Servers werden nicht betrachtet, und nichts wird geändert",
  "servers.hours.mode.hint.suggest":
    "Nur vorschlagen: Schlechte Stunden werden hier angezeigt, und nichts wird geändert",
  "servers.hours.mode.hint.apply":
    "Anwenden: In einer schlechten Stunde sinkt dieser Server für neue Artikel in der Priorität, und die anderen Server werden zuerst genutzt; jede Änderung wird protokolliert und lässt sich rückgängig machen",
  "servers.hours.hold": "Diesen Server in schlechten Stunden zurückhalten",
  "servers.hours.hold.hint":
    "Statt nur seine Priorität zu senken. Ein zurückgehaltener Server wird weiterhin nach Artikeln gefragt, die kein anderer Server hat, und nie zurückgehalten, wenn kein anderer Server seinen Platz einnehmen kann",
  "servers.hours.notEnough.title": "Noch nicht genug Daten",
  "servers.hours.notEnough.body":
    "Bisher {days} Tage Verlauf. Gonzo braucht etwa 3 Wochen und mindestens 6 Wochentage und Stunden mit je 3 oder mehr Beobachtungen, bevor etwas markiert wird",
  "servers.hours.now.none":
    "{day} {hour} ist für diesen Server keine schlechte Stunde",
  "servers.hours.now.lowered":
    "{day} {hour} ist eine schlechte Stunde: Dieser Server ist bis zu ihrem Ende in der Priorität gesenkt",
  "servers.hours.now.held":
    "{day} {hour} ist eine schlechte Stunde: Dieser Server wird bis zu ihrem Ende zurückgehalten",
  "servers.hours.now.wouldLower":
    "{day} {hour} ist eine schlechte Stunde. Mit „Anwenden“ würde dieser Server in der Priorität gesenkt",
  "servers.hours.now.wouldHold":
    "{day} {hour} ist eine schlechte Stunde. Mit „Anwenden“ würde dieser Server zurückgehalten",
  "servers.hours.now.blocked":
    "{day} {hour} ist eine schlechte Stunde, aber nichts wird geändert: Zu dieser Stunde könnte kein anderer Server übernehmen",
  "servers.hours.grid.region": "Karte Wochentag mal Stunde von {name}",
  "servers.hours.grid.aria":
    "Provider-Zeiten von {name}, Wochentag mal Stunde in {zone}. Pfeiltasten bewegen, Eingabe wählt eine Stunde",
  "servers.hours.corner": "Wochentag und Stunde",
  "servers.hours.legend.aria": "Was die Zellen bedeuten",
  "servers.hours.kind.none": "Keine Daten",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Langsam",
  "servers.hours.kind.failing": "Fehlerhaft",
  "servers.hours.kind.both": "Langsam und fehlerhaft",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "LF",
  "servers.hours.cell.detail":
    "{speed} gegenüber üblichen {typical}, {failed} der Artikel fehlgeschlagen, {n}-mal beobachtet",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Wählen Sie eine Stunde in der Karte, um ihre Zahlen zu sehen",
  "servers.hours.detail.title": "{day}, {from} bis {to}",
  "servers.hours.detail.noData":
    "Der Server hat in dieser Stunde in den letzten 4 Wochen zu wenig geliefert, um etwas sagen zu können",
  "servers.hours.detail.speed": "Geschwindigkeit bei der Übertragung",
  "servers.hours.detail.fail": "Fehlgeschlagene Artikel",
  "servers.hours.detail.obs": "Beobachtet",
  "servers.hours.detail.vs": "{value} (üblich {typical})",
  "servers.hours.detail.obsValue": "{n}-mal in 4 Wochen",
  "servers.hours.detail.fine":
    "Nicht markiert: Diese Stunde liegt nahe an den übrigen Stunden des Servers",
  "servers.hours.rule.button": "In eine Zeitplanregel umwandeln",
  "servers.hours.rule.aria":
    "In eine Zeitplanregel umwandeln: {day}, {from} bis {to} von {name}",
  "servers.hours.rule.hint":
    "Fügt eine Regel hinzu, die den Server am {day} von {from} bis {to} ausschaltet",
  "servers.hours.rule.added":
    "Die Zeitplanregel „{name}“ wurde hinzugefügt. Bearbeiten oder entfernen Sie sie unter Einstellungen, Zeitplan",
  "servers.hours.marked.title": "Als schlechter markierte Stunden",
  "servers.hours.marked.none":
    "Kein Wochentag und keine Stunde ist für diesen Server als deutlich schlechter markiert",
  "servers.hours.marked.aria": "Für {name} als schlechter markierte Stunden",
  "servers.hours.col.when": "Wochentag und Stunde",
  "servers.hours.col.kind": "Art",
  "servers.hours.col.change": "Änderung",
  "servers.hours.log.title": "Vom Tuning vorgenommene Änderungen",
  "servers.hours.log.none":
    "Das Tuning hat an den Zeiten dieses Servers nichts geändert",
  "servers.hours.log.aria": "Änderungen der Provider-Zeiten von {name}",
  "servers.hours.change.lower": "In der Priorität gesenkt",
  "servers.hours.change.hold": "Zurückgehalten",
  "servers.hours.change.restore": "Beendet",
  "servers.hours.undone": "Rückgängig gemacht",
  "servers.hours.undo": "Rückgängig",
  "servers.hours.undo.aria":
    "Die Änderung der Provider-Zeiten von {name} rückgängig machen; der Server wechselt zu „Nur vorschlagen“",
  "sources.add": "Quelle hinzufügen",
  "sources.add.nzb": "Usenet-Server",
  "sources.add.debrid": "Debrid-Konto",
  "sources.add.remote": "Remote-Quelle",
  "sources.add.http": "Website-Zugang",
  "sources.col.source": "Quelle",
  "sources.col.kind": "Protokoll",
  "sources.col.state": "Zustand",
  "sources.col.speed": "Geschwindigkeit",
  "sources.col.conns": "Verbindungen oder Peers",
  "sources.col.quota": "Kontingent",
  "sources.col.error": "Letzter Fehler",
  "sources.col.enabled": "An",
  "sources.detail": "Ausgewählte Quelle",
  "sources.empty.title": "Noch keine Quellen",
  "sources.empty.description":
    "Füge einen Usenet-Server, ein Debrid-Konto oder eine Remote-Quelle hinzu, damit Gonzo etwas zum Herunterladen hat.",
  "sources.empty.filtered": "Keine Quelle passt zu diesen Filtern",
  "sources.filter.all": "Alle",
  "sources.filter.kind": "Protokoll",
  "sources.filter.state": "Zustand",
  "sources.quota.bytes": "{used} von {limit}",
  "sources.quota.slots": "{used} von {limit} Plätzen",
  "sources.rename": "Umbenennen",
  "sources.rename.invalid": "Der Name ist leer oder zu lang.",
  "sources.rename.label": "Name",
  "sources.settings.title": "Protokolleinstellungen",
  "sources.settings.sub":
    "Gemeinsame Kontingente, Rangfolge und Regeln für ein ganzes Protokoll",
  "sources.stat.of": "von {total} funktionieren",
  "sources.stat.peers": "{n} Peers",
  "sources.stat.problems": "{slow} langsam · {down} ausgefallen",
  "sources.stat.remote": "Remote und Web",
  "sources.stat.servers": "{n} Server · {conns} Verbindungen",
  "sources.stat.sources": "Quellen",
  "sources.stat.working": "{n} funktionieren",
  "sources.sub": "{up} von {total} Quellen funktionieren",
  "sources.switch": "{name} ein- oder ausschalten",
  "sources.table": "Quellen",
  "sources.torrentNetwork": "Torrent-Netzwerk",
  "sources.reason.switched_off": "Ausgeschaltet",
  "sources.reason.unavailable":
    "Diese Version hat keinen Client für dieses Protokoll",
  "sources.reason.server_down":
    "Nach {failures} Fehlern ausgefallen, neuer Versuch um {time}",
  "sources.reason.erroring": "{n} Fehler in der letzten Stunde",
  "sources.reason.high_latency": "Langsame Antworten (p95 {ms} ms)",
  "sources.reason.other": "Details siehe Quelle",
  "sources.reason.path_down":
    "Der Netzwerkpfad ist unterbrochen, Torrents werden zurückgehalten",
  "sources.reason.premium_expired": "Premium ist abgelaufen",
  "sources.reason.protocol_disabled":
    "{protocol} ist in den Protokolleinstellungen ausgeschaltet",
  "sources.reason.rate_limited": "Ratenbegrenzt bis {time}",
  "sources.reason.service_down":
    "Der Dienst ist ausgefallen, neuer Versuch um {time}",
  "sources.reason.slots_full": "{used} von {limit} Plätzen belegt",
  "sources.reason.token_refused": "Der Dienst hat das Token abgelehnt",
  "sources.reason.unreachable": "Nicht erreichbar",
  "sources.error.auth_failed": "Anmeldung abgelehnt",
  "sources.error.connection_lost": "Verbindung verloren",
  "sources.error.connection_refused": "Verbindung abgelehnt",
  "sources.error.dns_failed": "Namensauflösung fehlgeschlagen",
  "sources.error.failed": "Fehlgeschlagen",
  "sources.error.path_down": "Netzwerkpfad unterbrochen",
  "sources.error.rate_limited": "Ratenbegrenzt",
  "sources.error.timeout": "Zeitüberschreitung",
  "sources.error.tls_failed": "TLS fehlgeschlagen",
} satisfies Record<keyof typeof servers, string>;
