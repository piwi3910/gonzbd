import type { remote } from "../en/remote.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deRemote = {
  "settings.remoteSources.title": "Remote-Quellen",
  "settings.remoteSources.description":
    "Server, von denen Dateien und Ordner per FTP, FTPS, SFTP, WebDAV oder S3 heruntergeladen werden. Ihre Zugangsdaten werden hier maskiert angezeigt, was keine Verschlüsselung ist, und in Backups versiegelt.",
  "settings.remoteSources.add": "Quelle hinzufügen",
  "settings.remoteSources.empty": "Noch keine Remote-Quelle.",
  "settings.remoteSources.what": "die Remote-Quellen",
  "settings.remoteSources.col.source": "Quelle",
  "settings.remoteSources.col.type": "Typ",
  "settings.remoteSources.col.actions": "Aktionen",
  "settings.remoteSources.edit": "{name} bearbeiten",
  "settings.remoteSources.remove": "{name} entfernen",
  "settings.remoteSources.removeTitle": "{name} entfernen?",
  "settings.remoteSources.removeBody":
    "Die Quelle wird vergessen, ebenso was ihr überwachter Ordner sich gemerkt hat. Auf dem Server wird nichts angetastet. Downloads, die sie nutzen, schlagen fehl, bis sie wieder hinzugefügt ist.",
  "settings.remoteSources.removeButton": "Quelle entfernen",
  "settings.remoteSources.removed": "Remote-Quelle entfernt",
  "settings.remoteSources.couldNotRemove":
    "Die Quelle konnte nicht entfernt werden",
  "settings.remoteSources.addTitle": "Remote-Quelle hinzufügen",
  "settings.remoteSources.editTitle": "Remote-Quelle bearbeiten · {name}",
  "settings.remoteSources.added": "Remote-Quelle hinzugefügt",
  "settings.remoteSources.saved": "Remote-Quelle gespeichert",
  "settings.remoteSources.couldNotSave":
    "Die Remote-Quelle konnte nicht gespeichert werden",
  "settings.remoteSources.err.name": "Geben Sie der Quelle einen Namen.",
  "settings.remoteSources.root": "Startordner",
  "settings.remoteSources.root.hint":
    "Pfade von Downloads beginnen hier. Leer ist der Anmeldeordner.",
  "settings.remoteSources.prefix.hint":
    "Pfade von Downloads beginnen unter diesem Schlüsselpräfix.",
  "settings.remoteSources.parallel": "Parallele Übertragungen",
  "settings.remoteSources.parallel.hint":
    "Gleichzeitig zu diesem Server geöffnet, über alle Downloads hinweg (1 bis 8).",
  "settings.remoteSources.parallel.error":
    "Geben Sie eine ganze Zahl von 1 bis 8 ein.",
  "settings.remoteSources.watch.enable": "Einen Ordner überwachen",
  "settings.remoteSources.watch.enable.hint":
    "Jeder neue Eintrag im Ordner wird ein Download. Ein Eintrag wird übernommen, wenn Größe und Zeit bei zwei Prüfungen hintereinander gleich waren, damit eine Datei, die noch geschrieben wird, in Ruhe gelassen wird.",
  "settings.remoteSources.watch.path": "Zu überwachender Ordner",
  "settings.remoteSources.watch.path.hint":
    "Relativ zum Startordner. Leer ist der Startordner selbst.",
  "settings.remoteSources.watch.category": "Kategorie",
  "settings.remoteSources.watch.interval": "Prüfen alle (Sekunden)",
  "settings.remoteSources.watch.interval.error":
    "Geben Sie eine ganze Zahl von 10 bis 86400 ein.",
  "settings.remoteSources.watch.delete":
    "Die Remote-Kopie löschen, sobald der Download veröffentlicht ist",
  "settings.remoteSources.watch.delete.hint":
    "Standardmäßig aus. Es löscht nur die Dateien dieses Downloads auf dem Server, erst nachdem die Ausgabe veröffentlicht ist und nur solange sie unverändert sind. Ordner bleiben bestehen.",
  "settings.remoteSources.watch.error":
    "Die letzte Prüfung ist fehlgeschlagen: {error}",
  "settings.remoteSources.step.list": "Startordner auflisten",
  "settings.remoteSources.step.watch": "Überwachten Ordner auflisten",
  "settings.remoteSources.works": "Die Quelle ist erreichbar.",
  "settings.remoteSources.limit.title": "Downloads von Remote-Dateien",
  "settings.remoteSources.limit.description":
    "Dateien aus Remote-Quellen werden pro Quelle mit mehreren Übertragungen gleichzeitig heruntergeladen. Das globale Geschwindigkeitslimit gilt auch für sie.",
  "settings.remoteSources.limit.save": "Geschwindigkeitslimit speichern",
  "settings.remoteSources.limit.saved": "Limit für Remote-Dateien gespeichert",
  "add.tabs.remote": "Remote",
  "add.remote.source": "Remote-Quelle",
  "add.remote.path": "Pfad",
  "add.remote.path.hint":
    "Eine Datei oder ein Ordner, relativ zum Startordner der Quelle. Leer ist alles.",
  "add.remote.add": "Zur Liste hinzufügen",
  "add.remote.none":
    "Noch keine Remote-Quelle. Fügen Sie unter Einstellungen, Downloads eine hinzu und wählen Sie sie dann hier aus.",
  "add.remote.loading": "Remote-Quellen werden geladen…",
  "add.remote.loadFailed": "Die Remote-Quellen konnten nicht geladen werden",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "alles",
} satisfies Record<keyof typeof remote, string>;
