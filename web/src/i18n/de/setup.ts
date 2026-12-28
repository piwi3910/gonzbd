import type { setup } from "../en/setup.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.storage": "Speicher",
  "setup.pill.apps": "Apps",
  "setup.pill.done": "Fertig",
  "setup.loadFailed": "Die Einrichtung konnte nicht geladen werden",
  "setup.continue": "Weiter",
  "setup.skipForNow": "Vorerst überspringen",
  "setup.server.import.title": "Sie kommen von SABnzbd?",
  "setup.server.import.body":
    "Laden Sie sabnzbd.ini hoch, um jeden Server mit seinen Zugangsdaten zu importieren. Sie sehen eine Vorschau, bevor etwas gespeichert wird.",
  "setup.server.import.upload": "sabnzbd.ini hochladen",
  "setup.server.host": "Host",
  "setup.server.port": "Port",
  "setup.server.username": "Benutzername",
  "setup.server.password": "Passwort",
  "setup.server.maxConns": "Max. Verbindungen",
  "setup.server.maxConns.hint":
    "Das Limit Ihres Tarifs; der Tuner findet die beste Anzahl",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Zertifikat prüfen",
  "setup.server.added": "Ein Server wurde hinzugefügt und getestet",
  "setup.server.addedHint":
    "Weitere Server, Fallbacks und Block-Konten können Sie auf der Seite „Server“ hinzufügen.",
  "setup.server.testing": "Wird getestet…",
  "setup.server.testContinue": "Testen und weiter",
  "setup.storage.categoryNameRequired": "Geben Sie der Kategorie einen Namen.",
  "setup.storage.incomplete": "Ordner für unvollständige Downloads",
  "setup.storage.complete": "Ordner für fertige Downloads",
  "setup.storage.lead":
    "Gonzo prüft, ob es in beide Ordner schreiben kann und wie viel Platz sie haben. Die Prüfung legt nichts an und schreibt nichts.",
  "setup.storage.checkFailed": "Die Ordner konnten nicht geprüft werden",
  "setup.storage.categories": "Kategorien",
  "setup.storage.categoriesLead":
    "Eine Kategorie legt fertige Downloads in einem eigenen Ordner ab. Die App, die Ihre Downloads hinzufügt, sendet ihre eigene, also fügen Sie die hinzu, die Sie verwenden, zum Beispiel tv und movies.",
  "setup.storage.noCategory": "Noch keine Kategorie.",
  "setup.storage.category": "Kategorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Ordner",
  "setup.apps.lead":
    "Andere Tools erreichen Gonzo über seine API. Fügen Sie im Tool einen Download-Client mit den folgenden Werten hinzu. Diese Seite bemerkt den ersten Aufruf von selbst.",
  "setup.apps.hostPort": "Host und Port",
  "setup.apps.apiKey": "API-Schlüssel",
  "setup.apps.showKey": "Den API-Schlüssel anzeigen",
  "setup.apps.connected": "Ein Client ist verbunden",
  "setup.apps.connectedBody":
    "{client} hat die API mit dem vollen API-Schlüssel aufgerufen.",
  "setup.apps.waiting":
    "Warte auf den ersten Aufruf der API. Diese Seite bemerkt ihn von selbst.",
  "setup.done.ready":
    "Sie sind bereit zum Herunterladen. Alles hier lässt sich später in den Einstellungen ändern.",
  "setup.done.readyNamed":
    "{username}, Sie sind bereit zum Herunterladen. Alles hier lässt sich später in den Einstellungen ändern.",
  "setup.done.stepDone": "Fertig",
  "setup.done.stepSkipped": "Übersprungen",
  "setup.done.stepNotDone": "Nicht erledigt",
  "setup.done.open": "Das Dashboard öffnen",
  "setup.account.exists": "Das Administratorkonto existiert",
  "setup.account.signedInAs": "Sie sind als {username} angemeldet.",
  "setup.account.body":
    "Schlüssel werden unter Einstellungen, Benutzer verwaltet.",
  "setup.title.account": "Ihr Administratorkonto",
  "setup.title.server": "Fügen Sie Ihren ersten Usenet-Server hinzu",
  "setup.title.storage": "Ordner prüfen und Kategorien hinzufügen",
  "setup.title.apps": "Eine App verbinden",
  "setup.title.done": "Alles bereit",
  "setup.main.free": "{size} frei",
  "setup.main.firstRun": "Erster Start",
  "setup.main.heading": "Gonzo in etwa zwei Minuten einrichten",
  "setup.main.intro":
    "Wählen Sie die Protokolle, die Sie nutzen, und Gonzo führt Sie durch jedes einzelne. Bringen Sie eine SABnzbd-Konfiguration mit, und Server, Schlüssel, Kategorien und Pfade füllen sich von selbst. Warteschlangen und Verlauf werden nicht importiert.",
  "setup.main.stateFolder": "Statusordner",
  "setup.main.step": "Schritt {step} von {total}",
  "setup.main.skipSetup": "Einrichtung überspringen",
  "setup.main.loading": "Die Einrichtung wird geladen…",
  "setup.pill.protocols": "Protokolle",
  "setup.apps.sab.title": "SABnzbd-API",
  "setup.apps.sab.lead":
    "Für Usenet-Downloads. Wählen Sie SABnzbd als Download-Client-Typ und verwenden Sie Ihren vollen API-Schlüssel (er steht im Bereich „API-Zugriff“ der Einstellungen).",
  "setup.apps.copy": "{what} kopieren",
  "setup.apps.copied": "Kopiert",
  "setup.apps.copyFailed": "Kopieren nicht möglich",
  "setup.apps.qbit.title": "qBittorrent-API",
  "setup.apps.qbit.lead":
    "Für Torrents. Wählen Sie im anderen Tool qBittorrent als Download-Client-Typ und geben Sie diese Werte ein.",
  "setup.apps.qbit.off": "Die qBittorrent-kompatible API ist aus.",
  "setup.apps.qbit.open": "Unter Integrationen einschalten",
  "setup.apps.qbit.password":
    "Passwort: ein API-Schlüssel (Hauptschlüssel oder Schlüssel pro App) oder das unter Integrationen gesetzte Passwort. Bei einem Schlüssel wird der Benutzername ignoriert.",
  "setup.title.protocols": "Wählen Sie, was Sie herunterladen",
  "setup.title.torrent": "BitTorrent einrichten",
  "setup.title.debrid": "Ein Debrid-Konto hinzufügen",
  "setup.title.remote": "Eine Remote-Quelle hinzufügen",
  "setup.title.web": "Webseiten einrichten",
  "setup.protocols.lead":
    "Wählen Sie jedes Protokoll, das Sie nutzen. Jedes bekommt einen eigenen Schritt, die anderen stören nicht. Ein weiteres können Sie später auf seiner Seite einrichten.",
  "setup.protocols.legend": "Protokolle",
  "setup.protocols.none":
    "Wählen Sie mindestens ein Protokoll oder überspringen Sie diesen Schritt.",
  "setup.protocols.hint.nzb": "NZB-Dateien, geladen von Ihrem Usenet-Anbieter.",
  "setup.protocols.hint.torrent":
    "Torrent-Dateien und Magnet-Links, optional mit VPN oder Proxy.",
  "setup.protocols.hint.debrid":
    "Ein Debrid-Dienst holt Torrents und Hoster-Links für Sie ab.",
  "setup.protocols.hint.remote":
    "Dateien auf FTP-, SFTP-, WebDAV- oder S3-Servern.",
  "setup.protocols.hint.http": "Links zu Dateien im Web.",
  "setup.protocol.ready": "Dieser Schritt ist erledigt",
  "setup.protocol.lead.torrent":
    "Wählen Sie, wo der Torrent-Verkehr herausgeht. Direkt zeigt Ihre eigene Adresse den Peers; eine VPN-Schnittstelle oder ein SOCKS5-Proxy verbirgt sie. Indexer und Seeding finden Sie auf der Seite BitTorrent. „Weiter“ behält, was hier steht.",
  "setup.protocol.lead.debrid":
    "Fügen Sie den API-Token eines Debrid-Dienstes hinzu. Er wird als Geheimnis gespeichert und kann getestet werden, bevor Sie fortfahren.",
  "setup.protocol.lead.remote":
    "Fügen Sie einen FTP-, SFTP-, WebDAV- oder S3-Speicherort hinzu. Gonzo listet seine Dateien auf und lädt sie herunter.",
  "setup.protocol.lead.web":
    "Web-Dateien werden ohne Einrichtung geladen. Fügen Sie eine Seite nur hinzu, wenn sie einen Login-Cookie oder einen Header braucht, oder fahren Sie fort.",
} satisfies Record<keyof typeof setup, string>;
