import type { add } from "../en/add.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deAdd = {
  "add.toast.added":
    "{count, plural, one {# Download} other {# Downloads}} zur Warteschlange hinzugefügt{paused, select, yes {, pausiert} other {}}{refused, plural, =0 {} one {; # NZB in Archiven als Duplikat abgelehnt} other {; # NZBs in Archiven als Duplikate abgelehnt}}.",
  "add.priority.force": "Erzwingen",
  "add.priority.high": "Hoch",
  "add.priority.normal": "Normal",
  "add.priority.low": "Niedrig",
  "add.pp.downloadOnly": "Nur herunterladen",
  "add.pp.repairOnly": "Nur reparieren",
  "add.pp.repairExtract": "Reparieren und entpacken",
  "add.pp.repairExtractDelete": "Reparieren, entpacken und Archive löschen",
  "add.ppWords.downloadOnly": "nur herunterladen",
  "add.ppWords.repair": "reparieren",
  "add.ppWords.repairExtract": "reparieren, entpacken",
  "add.ppWords.repairExtractDelete": "reparieren, entpacken, löschen",
  "add.dup.alreadyDownloaded": "Bereits heruntergeladen {when}",
  "add.dup.alreadyQueued": "Bereits in der Warteschlange",
  "add.dup.byHash": "per NZB-Hash",
  "add.dup.byName": "nach Namen",
  "add.dup.whenToday": "heute um {time}",
  "add.dup.whenOn": "am {date}",
  "add.dup.matchesHistory":
    "{name} entspricht einem Auftrag, der {when} abgeschlossen wurde ({how}).",
  "add.dup.matchesQueue":
    "{name} entspricht {job}, der in der Warteschlange ist ({how}).",
  "add.smart.action.refuse":
    "wie üblich hinzugefügt, weil nur exakte Kopien abgelehnt werden",
  "add.smart.action.allow": "mit einem Hinweis auf das Original hinzugefügt",
  "add.smart.action.pause": "pausiert hinzugefügt, bis Sie entscheiden",
  "add.smart.action.fail":
    "nicht heruntergeladen: als fehlgeschlagen hinzugefügt",
  "add.smart.action.backup":
    "pausiert hinzugefügt; es startet, wenn das Original fehlschlägt",
  "add.smart.inHistory": "im Verlauf",
  "add.smart.inQueue": "in der Warteschlange",
  "add.smart.note":
    "Gleiches Release ({detail}) wie {job} ({where}). Es wird {action}.",
  "add.dialog.tooMany":
    "Eine Anfrage nimmt höchstens {max} Dateien und URLs an; {room} weitere passen noch hinein.",
  "add.dialog.urlEmpty":
    "Geben Sie einen Link pro Zeile ein: eine http- oder https-URL oder einen Magnet-Link",
  "add.dialog.urlBad": "Keine URL und kein Magnet-Link: {url}",
  "add.dialog.descriptionEmpty":
    "Dateien und Links für jedes Protokoll hinzufügen: Usenet, BitTorrent, Web, Remote-Dateien oder Debrid",
  "add.dialog.checking": "Es wird auf Duplikate geprüft…",
  "add.dialog.ready":
    "{count, plural, one {# Datei} other {# Dateien}} bereit · {size}",
  "add.dialog.categoryDefaultWith": "Standard der Kategorie: {level}",
  "add.dialog.categoryDefault": "Standard der Kategorie",
  "add.dialog.title": "Download hinzufügen",
  "add.kind.unsupportedNote":
    "{kinds}-Downloads werden noch nicht unterstützt. Entfernen Sie sie, um den Rest hinzuzufügen.",
  "add.kind.notSupported": "Noch nicht unterstützt",
  "add.kind.remote": "Remote-Datei",
  "add.kind.viaDebrid": "{kind} über Debrid",
  "add.row.debrid": "An einen Debrid-Dienst senden",
  "add.row.debrid.hint":
    "Ein Debrid-Dienst holt den Link, den Torrent oder den Magnet-Link ab, und Gonzo lädt das Ergebnis von dort herunter.",
  "add.row.sequential": "In Reihenfolge herunterladen",
  "add.row.sequential.hint":
    "Ruft die Teile der Reihe nach ab, sodass ein Video schon während des Downloads abgespielt werden kann. Das kann langsamer sein.",
  "add.form.debrid": "Debrid-Konto",
  "add.form.debrid.byCategory": "Wie die Kategorie vorgibt",
  "add.form.debrid.hint":
    "Das Konto, das abholt, was an Debrid gesendet wird. Torrents einer Kategorie, die sie an ein Konto sendet, gehen ohne Rückfrage dorthin.",
  "add.kind.http": "Webdatei",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Ein Link auf eine Datei, die keine NZB ist, etwa ein Archiv, ein Datenträgerabbild oder ein Video, beginnt als Webdatei. Stellen Sie ihn in der Zeile um, falls das nicht stimmt.",
  "add.row.webFile": "Als Webdatei herunterladen",
  "add.row.webFile.hint":
    "Lädt den Link unverändert herunter, ohne ihn als NZB zu lesen.",
  "add.row.checksumFor.aria": "Prüfsumme von {name}",
  "add.row.checksum.placeholder": "Prüfsumme, optional (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB per URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Pausiert hinzufügen",
  "add.dialog.addCount":
    "{count, plural, one {# Download hinzufügen} other {# Downloads hinzufügen}}",
  "add.dialog.couldNotAdd": "Die Downloads konnten nicht hinzugefügt werden",
  "add.dropzone.browse": "durchsuchen",
  "add.dropzone.files.aria": "Download-Dateien",
  "add.url.label": "URLs und Magnet-Links",
  "add.url.hint":
    "Ein Link pro Zeile: ein Web-Link, ein Magnet-Link, die Adresse einer .torrent-Datei oder ein Remote-Pfad. Ein Torrent wird mit den Aufträgen per Info-Hash abgeglichen, ein Web- oder Remote-Link nach Adresse; ein NZB-Link nur nach Namen, weil er erst beim Hinzufügen des Auftrags abgerufen wird.",
  "add.url.add": "URLs hinzufügen",
  "add.paste.name.placeholder": "eingefügt",
  "add.list.aria": "Hinzuzufügende Dateien",
  "add.row.couldNotCheck": "Prüfung nicht möglich: {error}",
  "add.row.healthErrorAdd": "{error}. Sie können sie trotzdem hinzufügen.",
  "add.row.fetchedWhenAdded": "wird beim Hinzufügen abgerufen",
  "add.row.entries":
    "{count, plural, one {# NZB, je ein Auftrag} other {# NZBs, je ein Auftrag}}",
  "add.row.checking": "wird geprüft…",
  "add.row.categoryGuess": "Kategorievorschlag: {category}",
  "add.row.noGuess": "kein Kategorievorschlag",
  "add.row.categoryFor.aria": "Kategorie für {name}",
  "add.row.categorySame": "Gleiche ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Priorität für {name}",
  "add.row.priorityDefault": "Standard",
  "add.row.entriesIn.aria": "NZBs in {name}",
  "add.row.entryDuplicate":
    "Duplikat eines Auftrags in der Warteschlange oder im Verlauf",
  "add.row.remove.aria": "Datei {name} entfernen",
  "add.badge.checking": "Wird geprüft",
  "add.badge.notNzb": "Keine NZB",
  "add.badge.addingAgain": "Wird erneut hinzugefügt",
  "add.badge.repeated": "In dieser Liste wiederholt",
  "add.badge.health": "Zustand {pct}",
  "add.badge.valid": "Gültige NZB",
  "add.dups.title": "{count, plural, one {# Duplikat} other {# Duplikate}}",
  "add.dups.addAnyway": "Trotzdem hinzufügen",
  "add.dups.twice": "{name} steht zweimal in dieser Liste.",
  "add.dups.skippedOne":
    "Es wird übersprungen, außer Sie fügen es trotzdem hinzu.",
  "add.dups.skippedMany":
    "Sie werden übersprungen, außer Sie fügen sie trotzdem hinzu.",
  "add.forced.title":
    "{count, plural, one {# Duplikat wird hinzugefügt} other {# Duplikate werden hinzugefügt}}",
  "add.forced.skip": "Überspringen",
  "add.forced.body":
    "Sie werden hinzugefügt, obwohl derselbe Download existiert.",
  "add.form.category": "Kategorie",
  "add.form.categoryAuto": "Automatisch aus dem Namen",
  "add.form.categoryHint": "„Auto“ verwendet den Vorschlag jeder Datei",
  "add.form.postProcessing": "Nachbearbeitung",
  "add.form.priority": "Priorität",
  "add.form.password": "Archivpasswort",
  "add.form.password.placeholder": "Leer: das Passwort, das eine NZB mitbringt",
  "add.form.password.hint":
    "Wird auch aus einem {tag}-Tag im Dateinamen gelesen",
  "add.advanced.title": "Erweitert",
  "add.advanced.meta": "{count, plural, one {# Option} other {# Optionen}}",
  "add.advanced.rename": "Auftrag umbenennen",
  "add.advanced.renameMany":
    "Das Umbenennen gilt, wenn ein Download hinzugefügt wird",
  "add.advanced.renameOne": "Leer lassen, um den Dateinamen zu verwenden",
  "add.advanced.outputDir": "Eigener Ausgabeordner",
  "add.advanced.outputDir.placeholder": "Der Ordner der Kategorie",
  "add.advanced.outputDirUnder": "Unter {dir}; gilt für jede Datei",
  "add.advanced.outputDirUnderComplete":
    "Unter dem Ordner für fertige Downloads; gilt für jede Datei",
  "add.advanced.startPaused": "Pausiert starten",
  "add.advanced.startPaused.hint":
    "Die Aufträge warten in der Warteschlange, bis Sie sie fortsetzen",
  "add.tabs.links": "Linkliste",
  "add.links.label": "Links",
  "add.links.hint":
    "Ein http- oder https-Link pro Zeile, bis zu {max}. Leere Zeilen und Zeilen, die mit # beginnen, werden übersprungen. Jeder Link wird ein eigener Auftrag, mit den Optionen unten für alle.",
  "add.links.file": "Eine .txt-Datei auswählen",
  "add.links.file.aria": "Textdatei mit Links",
  "add.links.fileTooLarge": "Diese Datei ist für eine Linkliste zu groß.",
  "add.links.fileUnreadable": "Die Datei konnte nicht gelesen werden.",
  "add.links.count": "{count, plural, one {# Link} other {# Links}}",
  "add.links.tooMany":
    "{count} Links; eine Liste nimmt höchstens {max} an. Teilen Sie sie in zwei.",
  "add.links.description.empty":
    "Fügen Sie Links ein oder wählen Sie eine .txt-Datei",
  "add.links.description.ready":
    "{count, plural, one {# Link} other {# Links}} bereit",
  "add.links.description.working":
    "{count, plural, one {# Link wird} other {# Links werden}} abgerufen und geprüft…",
  "add.links.description.done": "{added} hinzugefügt, {skipped} übersprungen",
  "add.links.addCount":
    "{count, plural, one {# Link hinzufügen} other {# Links hinzufügen}}",
  "add.links.adding": "Wird hinzugefügt…",
  "add.links.back": "Zurück zur Liste",
  "add.links.done": "Fertig",
  "add.links.result.aria": "Ergebnis pro Link",
  "add.links.summary":
    "{added, plural, =0 {Nichts wurde hinzugefügt} one {# Auftrag hinzugefügt} other {# Aufträge hinzugefügt}}; {skipped, plural, =0 {keine Zeile übersprungen} one {# Zeile übersprungen} other {# Zeilen übersprungen}} ({duplicates} Duplikat, {invalid} ungültig, {unsupported} noch nicht unterstützt).",
  "add.links.status.added": "Hinzugefügt",
  "add.links.status.duplicate": "Übersprungen, Duplikat",
  "add.links.status.duplicateAdded": "Hinzugefügt, Duplikat",
  "add.links.status.invalid": "Ungültig",
  "add.links.status.unsupported": "Noch nicht unterstützt",
  "add.links.unsupportedHint":
    "Magnet-Links und Torrent-Dateien brauchen den Torrent-Downloader oder ein Debrid-Konto, das sie annimmt.",
  "add.links.dup.repeat": "Derselbe Link wie in einer früheren Zeile",
  "add.links.dup.refuse": "Übersprungen: eine Kopie von {name}",
  "add.links.dup.allow": "Trotzdem hinzugefügt: eine Kopie von {name}",
  "add.links.dup.pause": "Pausiert hinzugefügt: eine Kopie von {name}",
  "add.links.dup.fail": "Als fehlgeschlagen hinzugefügt: eine Kopie von {name}",
  "add.links.dup.backup": "Als Backup von {name} hinzugefügt",
  "add.share.title": "Mit Gonzo geteilt",
  "add.share.body":
    "Es wird nichts hinzugefügt, bevor Sie es hier bestätigen. Prüfen Sie zuerst, was geteilt wurde.",
  "add.share.unsupported":
    "{count, plural, one {# geteiltes Element wurde} other {# geteilte Elemente wurden}} ausgelassen: Gonzo nimmt NZB- und Torrent-Dateien sowie http-, https- oder Magnet-Links an.",
  "add.share.empty":
    "Aus dem Geteilten konnte nichts hinzugefügt werden: Gonzo nimmt NZB- und Torrent-Dateien sowie http-, https- oder Magnet-Links an.",
  "add.files.loadingFile": "Die Dateiliste wird gelesen…",
  "add.files.loadingMagnet":
    "Warten auf die Dateiliste aus dem Schwarm. Das kann bis zu 3 Minuten dauern.",
  "add.files.descriptionWaiting": "Warten auf die Dateiliste eines Torrents…",
  "add.files.skip": "Ohne Dateiauswahl hinzufügen",
  "add.files.skipped":
    "Keine Dateiauswahl: Es werden alle Dateien übernommen, außer denen, die die Regeln für unerwünschte Endungen auslassen.",
  "add.files.held":
    "Das Torrent-Netzwerk ist ausgefallen ({reason}); die Dateiliste kann jetzt nicht abgerufen werden.",
  "add.files.timeout": "Aus dem Schwarm kam nicht rechtzeitig eine Dateiliste.",
  "add.files.failed": "Die Dateiliste konnte nicht gelesen werden: {error}",
  "add.files.fallback":
    "Beim Hinzufügen werden alle Dateien übernommen, außer denen, die die Regeln für unerwünschte Endungen auslassen.",
  "add.files.retry": "Erneut versuchen",
  "add.files.selectAll": "Alle auswählen",
  "add.files.selectNone": "Keine auswählen",
  "add.files.summary":
    "{selected} von {total, plural, one {# Datei} other {# Dateien}} ausgewählt · {selectedSize} von {totalSize}",
  "add.files.none":
    "Wähle mindestens eine Datei aus, um diesen Torrent hinzuzufügen.",
  "add.files.unwanted.block":
    "{count, plural, one {# Datei ist} other {# Dateien sind}} abgewählt, weil die Endung auf der Sperrliste steht ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# Datei ist} other {# Dateien sind}} abgewählt, weil die Endung nicht auf der Positivliste steht ({extensions}): {names}",
  "add.files.show": "{name} anzeigen",
  "add.files.hide": "{name} ausblenden",
  "add.files.select.aria": "{name} auswählen",
  "add.files.tree.aria": "Dateien von {name}",
  "add.dup.byInfoHash": "per Info-Hash",
  "add.dup.byUrl": "nach Adresse",
  "add.badge.ready": "Bereit",
  "add.zone.title": "Dateien ablegen oder irgendetwas einfügen",
  "add.zone.formats":
    ".nzb · .torrent · Magnet · http(s) · .meta4 · ftp-, sftp-, webdav- und s3-Links · bis zu {count} Einträge",
  "add.zone.placeholder":
    "Links, Magnet-Links oder eine NZB einfügen, ein Link pro Zeile",
  "add.modes.aria": "Weitere Wege zum Hinzufügen",
  "add.row.routeFor.aria": "Weg für {name}",
  "add.row.route": "Weg: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, wenn im Cache",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, auch ohne Cache",
  "add.route.refuse": "Ablehnen",
  "add.route.debrid": "Debrid",
  "add.route.http": "Web-Download",
  "add.route.remote": "Remote-Quelle",
  "add.routeCached.cached": "im Cache",
  "add.routeCached.not_cached": "nicht im Cache",
  "add.routeCached.unknown": "Cache unbekannt",
  "add.routeReason.available": "Offen",
  "add.routeReason.own_servers": "Ihre eigenen News-Server",
  "add.routeReason.direct": "Direkt abgerufen",
  "add.routeReason.torbox_fallback":
    "Wird genutzt, wenn Ihren Servern Artikel fehlen",
  "add.routeReason.torbox_always": "Für diese Kategorie immer genutzt",
  "add.routeReason.no_debrid_account": "Kein Debrid-Konto eingerichtet",
  "add.routeReason.cached": "Der Dienst hat es im Cache",
  "add.routeReason.not_cached": "Der Dienst hat es nicht im Cache",
  "add.routeReason.no_check": "Der Dienst kann seinen Cache nicht prüfen",
  "add.routeReason.no_hash": "Dem Torrent fehlt ein Info-Hash zum Prüfen",
  "add.routeReason.check_failed": "Die Cache-Prüfung hat nicht geantwortet",
  "add.routeReason.already_cached": "Beim Dienst bereits im Cache",
  "add.routeReason.torrent_path_down":
    "Der Netzwerkpfad für Torrents ist unterbrochen",
  "add.routeReason.torrent_unavailable": "Kein Torrent-Downloader eingerichtet",
  "add.routeReason.rule_direct":
    "Per Regel {rule} direkt an den Dienst gesendet",
  "add.routeReason.rule": "Von Regel {rule} gewählt",
  "add.routeReason.refuse": "Diese Liste endet mit der Ablehnung des Torrents",
  "add.routeReason.list_used_up": "Alle Schritte der Liste sind aufgebraucht",
} satisfies Record<keyof typeof add, string>;
