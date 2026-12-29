import type { health } from "../en/health.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deHealth = {
  "shell.update.title": "Update verfügbar",
  "shell.update.reload": "Neu laden",
  "shell.update.body":
    "Eine neue Version von Gonzo ist bereit. Laden Sie neu, um sie zu verwenden; Downloads laufen weiter.",
  "settings.appSection.install.installed":
    "Gonzo ist auf diesem Gerät installiert",
  "settings.appSection.install.ios":
    "Tippen Sie in Safari auf Teilen und wählen Sie dann „Zum Home-Bildschirm“",
  "settings.appSection.install.prompt":
    "Fügt Gonzo den Apps dieses Geräts hinzu, mit eigenem Fenster",
  "settings.appSection.installButton": "App installieren",
  "settings.appSection.install.started": "Gonzo wird installiert",
  "settings.appSection.install.failed":
    "Die App konnte nicht installiert werden",
  "diagnostics.health.title": "Systemzustand",
  "diagnostics.health.sub":
    "Einstellungen, die sich widersprechen, Daten preisgeben oder die Downloads ausbremsen",
  "diagnostics.health.attention": "{count} zu prüfen",
  "diagnostics.health.ok": "Keine Probleme",
  "diagnostics.health.checked": "Datenträger und Uhr geprüft {ago}",
  "diagnostics.health.recheck": "Erneut prüfen",
  "diagnostics.health.checking": "Wird geprüft…",
  "diagnostics.health.findings.aria": "Befunde",
  "diagnostics.health.nothing": "Nichts zu beheben. Geprüft: {checks}.",
  "diagnostics.health.fine": "In Ordnung: {checks}.",
  "diagnostics.health.pending":
    "Die Prüfungen von Datenträger und Uhr sind noch nicht gelaufen. Sie sind wenige Sekunden nach dem Start fertig.",
  "diagnostics.health.badge":
    "{count, plural, one {# Zustandsproblem} other {# Zustandsprobleme}}",
  "diagnostics.health.badge.title":
    "Die Systemzustandsprüfungen unter Diagnose öffnen",
  "diagnostics.health.severity.info": "Hinweis",
  "diagnostics.health.severity.warning": "Warnung",
  "diagnostics.health.severity.error": "Fehler",
  "diagnostics.health.check.servers": "Server",
  "diagnostics.health.check.servers_tls": "Server-Verschlüsselung",
  "diagnostics.health.check.servers_setup": "Server-Einstellungen",
  "diagnostics.health.check.folders_writable": "Ordner sind beschreibbar",
  "diagnostics.health.check.folders_distinct": "Ordner überlappen sich nicht",
  "diagnostics.health.check.disk_speed": "Schreibrate des Datenträgers",
  "diagnostics.health.check.folders_filesystem":
    "ein Dateisystem für das Veröffentlichen",
  "diagnostics.health.check.hardlinks_filesystem": "Hardlinks",
  "diagnostics.health.check.connections_for_line":
    "Verbindungen für die Leitung",
  "diagnostics.health.check.clock": "Uhr",
  "diagnostics.health.check.tls_verify": "Zertifikatsprüfung",
  "diagnostics.health.check.destinations_tls":
    "Zertifikatsprüfungen der Sicherung",
  "diagnostics.health.fix.servers": "Server öffnen",
  "diagnostics.health.fix.storage": "Speichereinstellungen öffnen",
  "diagnostics.health.fix.pp": "Einstellungen der Nachbearbeitung öffnen",
  "diagnostics.health.fix.backup": "Sicherungsziele öffnen",
  "diagnostics.health.fix.general": "Allgemeine Einstellungen öffnen",
  "diagnostics.health.fix.network": "Netzwerkeinstellungen öffnen",
  "diagnostics.health.fix.speed": "Server-Geschwindigkeitstest starten",
  "diagnostics.health.folder.incomplete": "Ordner für unvollständige Downloads",
  "diagnostics.health.folder.complete": "Ordner für fertige Downloads",
  "diagnostics.health.folder.temp": "temporärer Ordner",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} und {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# Verbindung} other {# Verbindungen}}",
  "diagnostics.health.servers_none.title": "Es sind keine Server eingerichtet",
  "diagnostics.health.servers_none.detail":
    "Ohne News-Server kann nichts heruntergeladen werden. Fügen Sie den Server Ihres Usenet-Providers hinzu.",
  "diagnostics.health.servers_all_off.title": "Kein Server ist eingeschaltet",
  "diagnostics.health.servers_all_off.detail":
    "Jeder Server ist deaktiviert oder hat keine Verbindungen, daher können wartende Aufträge nicht heruntergeladen werden.",
  "diagnostics.health.servers_only_fallback.title":
    "Nur Fallback-Server sind eingeschaltet",
  "diagnostics.health.servers_only_fallback.detail":
    "Fallback-Server werden nur für Artikel befragt, die die primären Server nicht liefern konnten. Schalten Sie einen primären Server ein oder fügen Sie einen hinzu.",
  "diagnostics.health.servers_no_tls.title": "Nicht jeder Server verwendet TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {verbindet} other {verbinden}} sich ohne TLS, daher laufen Benutzername, Passwort und jeder Artikel unverschlüsselt durchs Netz. Schalten Sie TLS ein und verwenden Sie den TLS-Port des Providers, oft 563.",
  "diagnostics.health.server_no_username.title":
    "Ein Server hat keinen Benutzernamen",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {hat} other {haben}} keinen Benutzernamen. Die meisten Provider verlangen einen; ohne ihn schlägt die Verbindung meist fehl.",
  "diagnostics.health.server_few_connections.title":
    "Ein Server erlaubt wenige Verbindungen",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {erlaubt} other {erlauben}} weniger als {limit} Verbindungen. Bei einem kleinen Kontingent ist das richtig; bei einem größeren erhöhen Sie den Wert, damit die Leitung voll genutzt werden kann. Die Obergrenze ist kein Ziel: Gonzo entscheidet, wie viele genutzt werden.",
  "diagnostics.health.server_low_retention.title":
    "Ein Server hat eine niedrige Retention",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {ist} other {sind}} auf weniger als {days} Tage Retention eingestellt. Solange das Überspringen nicht eingeschaltet ist, ordnet der Wert die Server nur; ältere Posts sind aber weniger wahrscheinlich noch vorhanden.",
  "diagnostics.health.backup_no_verify.title":
    "Ein Sicherungsziel prüft sein Zertifikat nicht",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {akzeptiert} other {akzeptieren}} jedes Zertifikat, daher könnte jeder auf dem Weg die dorthin gesendeten Sicherungen lesen oder austauschen. Pinnen Sie den Fingerabdruck des Zertifikats oder verwenden Sie ein vom System als vertrauenswürdig eingestuftes Zertifikat und schalten Sie dann die Prüfung wieder ein.",
  "diagnostics.health.tls_verify_off.title":
    "Die Zertifikatsprüfung ist abgeschaltet",
  "diagnostics.health.tls_verify_off.detail":
    "Zertifikate werden für {names} nicht geprüft (Einstellungen, Netzwerk). Jemand auf dem Weg könnte diese Aufrufe lesen oder ersetzen. Hefte das Zertifikat am Ziel an oder installiere ein vertrauenswürdiges und schalte die Prüfung wieder ein.",
  "diagnostics.health.folders_overlap.title": "Ordner überlappen sich",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: derselbe Ordner, oder einer liegt im anderen. Das Aufräumen des einen kann dann die Dateien des anderen erreichen; geben Sie jedem einen eigenen Ordner.",
  "diagnostics.health.folder_unwritable.title":
    "Ein Ordner ist nicht beschreibbar",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Aufträge können dort nicht herunterladen oder veröffentlichen. Prüfen Sie, ob er existiert und ob der Benutzer von Gonzo dort schreiben darf.",
  "diagnostics.health.folder_very_slow.title":
    "{folder}: sehr langsames Schreiben",
  "diagnostics.health.folder_very_slow.detail":
    "Ein kurzer synchronisierter Schreibvorgang nach {path} lief mit {rate}. Schneller können Downloads nicht geschrieben werden. Legen Sie den Ordner auf einen lokalen Datenträger oder eine SSD; meist liegt es an einer Netzwerkfreigabe oder einer SD-Karte.",
  "diagnostics.health.folder_slow.title": "{folder}: langsames Schreiben",
  "diagnostics.health.folder_slow.detail":
    "Ein kurzer synchronisierter Schreibvorgang nach {path} lief mit {rate}. Wenn die Downloads unter Ihrer Leitungsgeschwindigkeit bleiben, führen Sie den Datenträgertest auf der Seite Diagnose aus.",
  "diagnostics.health.folder_slow.detailLine":
    "Ein kurzer synchronisierter Schreibvorgang nach {path} lief mit {rate}, während die gemessene Leitungsgeschwindigkeit {line} beträgt. Wenn die Downloads unter Ihrer Leitungsgeschwindigkeit bleiben, führen Sie den Datenträgertest auf der Seite Diagnose aus.",
  "diagnostics.health.folders_split_filesystem.title":
    "Ordner für unvollständige und fertige Downloads liegen auf verschiedenen Dateisystemen",
  "diagnostics.health.folders_split_filesystem.detail":
    "Fertige Aufträge können nicht per Umbenennen an ihren Platz verschoben werden. Gonzo kopiert sie, prüft die Kopie und veröffentlicht sie dann; das dauert länger und braucht etwa den Platz eines weiteren Auftrags. Legen Sie beide Ordner auf ein Dateisystem, um per Umbenennen zu veröffentlichen.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Hardlinks sind aktiv, aber die Ordner liegen auf verschiedenen Dateisystemen",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Um geprüfte Dateien per Hardlink in den Ausgabeordner zu legen, müssen beide Ordner auf einem Dateisystem liegen; die Einstellung bewirkt hier daher nichts ({error}). Legen Sie die Ordner auf ein Dateisystem oder schalten Sie Hardlinks aus.",
  "diagnostics.health.connections_too_few.title":
    "Zu wenige Verbindungen für die Leitungsgeschwindigkeit",
  "diagnostics.health.connections_too_few.detail":
    "Die gemessene Leitungsgeschwindigkeit beträgt {line}. Bei {total} erlaubten Verbindungen und {basis} werden etwa {need} gebraucht, um sie auszulasten. Erhöhen Sie das Kontingent, wenn der Provider mehr zulässt, oder nehmen Sie in Kauf, dass die Downloads unter der Leitung bleiben.",
  "diagnostics.health.connections_too_few.assumed":
    "wenn man annimmt, dass eine Verbindung etwa {rate} trägt (eine Annahme; ein Server-Geschwindigkeitstest misst es)",
  "diagnostics.health.connections_too_few.measured":
    "ein Servertest hat etwa {rate} pro Verbindung gemessen",
  "diagnostics.health.clock_unknown.title":
    "Die Uhr konnte nicht verglichen werden",
  "diagnostics.health.clock_unknown.detail":
    "Kein Server und keine Webadresse hat mit seiner Uhrzeit geantwortet ({error}), daher wurde die Uhr nicht geprüft.",
  "diagnostics.health.clock_off.title": "Die Uhr geht falsch",
  "diagnostics.health.clock_far_off.title": "Die Uhr geht stark falsch",
  "diagnostics.health.clock.detailAhead":
    "Die Uhr dieses Rechners geht {offset} vor gegenüber {source}. Zertifikate, Zeitpläne und die Daten von RSS-Einträgen hängen davon ab; richten Sie auf dem Host die Zeitsynchronisierung (NTP) ein.",
  "diagnostics.health.clock.detailBehind":
    "Die Uhr dieses Rechners geht {offset} nach gegenüber {source}. Zertifikate, Zeitpläne und die Daten von RSS-Einträgen hängen davon ab; richten Sie auf dem Host die Zeitsynchronisierung (NTP) ein.",
  "diagnostics.speed.title": "Geschwindigkeitstests",
  "diagnostics.speed.sub":
    "Messen Sie auf Anforderung einen Server, die Datenträger und das Netzwerk. Es läuft immer nur ein Test, jeder ist in Zeit und Bytes begrenzt, und jeder lässt sich abbrechen.",
  "diagnostics.speed.running": "Läuft",
  "diagnostics.speed.idle": "Inaktiv",
  "diagnostics.speed.cancel": "Test abbrechen",
  "diagnostics.speed.pause": "Downloads während des Tests pausieren",
  "diagnostics.speed.pause.hint":
    "Die Downloads werden danach fortgesetzt. Ist die Option aus, wird nichts pausiert, und die Werte enthalten, was laufende Downloads verbrauchen.",
  "diagnostics.speed.running.server":
    "Artikel werden vom Server heruntergeladen…",
  "diagnostics.speed.running.disk": "Es wird in die Ordner geschrieben…",
  "diagnostics.speed.running.network": "Die Testdatei wird heruntergeladen…",
  "diagnostics.speed.running.serverPaused":
    "Artikel werden vom Server heruntergeladen (Downloads pausiert)…",
  "diagnostics.speed.running.diskPaused":
    "Es wird in die Ordner geschrieben (Downloads pausiert)…",
  "diagnostics.speed.running.networkPaused":
    "Die Testdatei wird heruntergeladen (Downloads pausiert)…",
  "diagnostics.speed.server.title": "News-Server",
  "diagnostics.speed.server.note":
    "Verbindet sich wie der Verbindungstest und lädt dann bis zu 40 Artikel eines aktuellen Auftrags über bis zu 4 Verbindungen herunter, höchstens 10 Sekunden lang.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (aus)",
  "diagnostics.speed.server.test": "Server testen",
  "diagnostics.speed.disk.title": "Datenträger",
  "diagnostics.speed.disk.note":
    "Schreibt und synchronisiert bis zu 32 MB in eine temporäre Datei im Ordner für unvollständige und im Ordner für fertige Downloads und löscht sie danach.",
  "diagnostics.speed.disk.test": "Datenträger testen",
  "diagnostics.speed.network.title": "Netzwerk",
  "diagnostics.speed.network.note":
    "Lädt eine öffentliche Testdatei über den ausgehenden Proxy herunter, höchstens 64 MB. Lassen Sie die Adresse leer, um diesen Test zu überspringen.",
  "diagnostics.speed.network.url": "Adresse der Testdatei",
  "diagnostics.speed.network.url.none":
    "Es ist keine Adresse festgelegt: Der Netzwerktest wird übersprungen.",
  "diagnostics.speed.network.test": "Netzwerk testen",
  "diagnostics.speed.network.skipped":
    "Es ist keine Adresse für die Testdatei festgelegt, daher wurde der Netzwerktest übersprungen. Geben Sie die Adresse einer Datei zum Herunterladen ein oder lassen Sie den Test weg.",
  "diagnostics.speed.state.done": "Fertig",
  "diagnostics.speed.state.failed": "Fehlgeschlagen",
  "diagnostics.speed.state.cancelled": "Abgebrochen",
  "diagnostics.speed.state.skipped": "Übersprungen",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, Downloads waren pausiert",
  "diagnostics.speed.kv.download": "Download",
  "diagnostics.speed.kv.perConnection": "Pro Verbindung ({count})",
  "diagnostics.speed.kv.articles": "Artikel",
  "diagnostics.speed.kv.articlesValue": "{articles} in {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} in {seconds}, {size}, {missing} fehlen",
  "diagnostics.speed.kv.connect": "Verbinden und anmelden",
  "diagnostics.speed.kv.write": "Schreiben, {folder}",
  "diagnostics.speed.kv.writeError": "nicht beschreibbar: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, Sync {ms} ms",
  "diagnostics.speed.kv.firstByte": "Erstes Byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, über {proxy}",
  "diagnostics.speed.kv.transferred": "Übertragen",
  "diagnostics.speed.kv.transferredValue": "{size} in {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} in {seconds} (am Limit gestoppt)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Die Adresse wird abgerufen…",
  "diagnostics.speed.running.httpPaused":
    "Die Adresse wird abgerufen (Downloads pausiert)…",
  "diagnostics.speed.running.remote": "Es wird von der Remote-Quelle gelesen…",
  "diagnostics.speed.running.remotePaused":
    "Es wird von der Remote-Quelle gelesen (Downloads pausiert)…",
  "diagnostics.speed.http.title": "Webadresse",
  "diagnostics.speed.http.note":
    "Ruft die eingegebene Adresse wie ein Web-Download ab: über dessen Proxy, Adressregeln und gespeicherte Anmeldungen. Es werden höchstens 64 MB in 15 Sekunden gelesen, nichts geschrieben und nichts in der Statistik gezählt. Eine Adresse wird nicht für Sie gewählt.",
  "diagnostics.speed.http.url": "Abzurufende Adresse",
  "diagnostics.speed.http.test": "Adresse testen",
  "diagnostics.speed.remote.title": "Remote-Quelle",
  "diagnostics.speed.remote.note":
    "Liest die größte Datei im Ordner der Quelle, höchstens 64 MB in 15 Sekunden, über eine der Übertragungen der Quelle. Es wird nichts geschrieben und nichts in der Statistik gezählt.",
  "diagnostics.speed.remote.none": "Es ist keine Remote-Quelle eingerichtet.",
  "diagnostics.speed.remote.pick": "Remote-Quelle",
  "diagnostics.speed.remote.test": "Quelle testen",
  "diagnostics.speed.unsupported":
    "Für Debrid-Dienste und BitTorrent gibt es keinen Geschwindigkeitstest: Ein ehrlicher Wert braucht eine Datei oder einen Schwarm, die Sie selbst wählen.",
  "diagnostics.speed.kv.target": "Getestet",
  "diagnostics.speed.note.no_articles":
    "Es standen keine Artikel zum Herunterladen bereit; nur die Verbindung wurde gemessen.",
  "diagnostics.speed.note.no_job":
    "Im Verlauf gibt es noch keinen Auftrag mit Artikeln, daher wurde nur die Verbindung gemessen. Fügen Sie einen Auftrag hinzu und wiederholen Sie den Test.",
  "diagnostics.speed.code.not_supported":
    "Für {protocol} gibt es keinen Geschwindigkeitstest.",
  "diagnostics.speed.code.target_required":
    "Wählen Sie aus, was getestet werden soll.",
  "diagnostics.speed.code.target_invalid":
    "Die Adresse muss eine http- oder https-Adresse sein.",
  "diagnostics.speed.code.no_such_target":
    "Diesen Server oder diese Quelle gibt es nicht mehr.",
  "diagnostics.speed.code.invalid": "Die Anfrage kann nicht ausgeführt werden.",
  "diagnostics.speed.code.busy":
    "Ein Geschwindigkeitstest läuft bereits. Warten Sie, bis er endet, oder brechen Sie ihn ab.",
  "diagnostics.speed.code.slots_busy":
    "Downloads belegen alle Verbindungen, die dieses Protokoll erlaubt, daher lief der Test nicht. Versuchen Sie es erneut, wenn sie fertig sind.",
  "diagnostics.speed.code.unavailable": "Dieser Test ist nicht verfügbar.",
  "diagnostics.speed.code.connect_failed":
    "Verbindung nicht möglich: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Es konnte kein Artikel heruntergeladen werden: {reason}.",
  "diagnostics.speed.code.fetch_failed":
    "Der Abruf ist fehlgeschlagen: {reason}.",
  "diagnostics.speed.code.http_status": "Der Server antwortete mit {status}.",
  "diagnostics.speed.code.empty": "Es wurde nichts empfangen.",
  "diagnostics.speed.code.no_file":
    "Die Remote-Quelle enthält keine lesbare Datei.",
  "diagnostics.speed.code.failed": "Der Test ist fehlgeschlagen.",
  "diagnostics.speed.reason.timeout":
    "die Verbindung hat das Zeitlimit überschritten",
  "diagnostics.speed.reason.dns_failed": "der Hostname wurde nicht gefunden",
  "diagnostics.speed.reason.connection_refused":
    "die Verbindung wurde abgelehnt",
  "diagnostics.speed.reason.tls_failed":
    "die gesicherte Verbindung ist fehlgeschlagen",
  "diagnostics.speed.reason.connection_lost":
    "die Verbindung wurde unterbrochen",
  "diagnostics.speed.reason.auth_failed": "die Anmeldung wurde abgelehnt",
  "diagnostics.speed.reason.blocked_address":
    "private Adressen sind gesperrt (siehe Einstellungen für Web-Downloads)",
  "diagnostics.speed.reason.articles_missing":
    "der Server hat die Artikel nicht mehr",
  "diagnostics.speed.reason.failed": "ein Fehler ist aufgetreten",
} satisfies Record<keyof typeof health, string>;
