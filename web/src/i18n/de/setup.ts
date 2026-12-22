import type { setup } from "../en/setup.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.server": "Server",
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
    "gonzbd prüft, ob es in beide Ordner schreiben kann und wie viel Platz sie haben. Die Prüfung legt nichts an und schreibt nichts.",
  "setup.storage.checkFailed": "Die Ordner konnten nicht geprüft werden",
  "setup.storage.categories": "Kategorien",
  "setup.storage.categoriesLead":
    "Eine Kategorie legt fertige Downloads in einem eigenen Ordner ab. Die App, die Ihre Downloads hinzufügt, sendet ihre eigene, also fügen Sie die hinzu, die Sie verwenden, zum Beispiel tv und movies.",
  "setup.storage.noCategory": "Noch keine Kategorie.",
  "setup.storage.category": "Kategorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Ordner",
  "setup.apps.lead":
    "Andere Tools erreichen gonzbd über seine API. Fügen Sie im Tool einen Download-Client mit dieser Adresse und Ihrem vollen API-Schlüssel hinzu (er steht im Bereich „API-Zugriff“ der Einstellungen). Wählen Sie im anderen Tool SABnzbd als Download-Client-Typ.",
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
  "setup.main.heading": "gonzbd in etwa zwei Minuten einrichten",
  "setup.main.intro":
    "Bringen Sie eine SABnzbd-Konfiguration mit, und das meiste füllt sich von selbst: Server, Schlüssel, Kategorien und Pfade. Warteschlangen und Verlauf werden nicht importiert.",
  "setup.main.stateFolder": "Statusordner",
  "setup.main.step": "Schritt {step} von {total}",
  "setup.main.skipSetup": "Einrichtung überspringen",
  "setup.main.loading": "Die Einrichtung wird geladen…",
} satisfies Record<keyof typeof setup, string>;
