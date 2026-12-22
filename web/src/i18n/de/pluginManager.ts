import type { pluginManager } from "../en/pluginManager.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const dePluginManager = {
  "settings.panes.plugins": "Plugins",
  "settings.pluginMgr.what": "die Plugins",
  "settings.pluginMgr.title": "Plugins",
  "settings.pluginMgr.sub":
    "Kleine Programme, die gonzbd an festen Punkten im Leben eines Auftrags aufruft. Ein Plugin tut nichts, bis Sie es aktivieren, und dann nur das, was Sie genehmigt haben.",
  "settings.pluginMgr.install": "Plugin installieren",
  "settings.pluginMgr.keys": "Vertrauenswürdige Schlüssel",
  "settings.pluginMgr.rescan": "Ordner neu einlesen",
  "settings.pluginMgr.empty":
    "Noch keine Plugins. Installieren Sie eines aus einer Datei, einem Katalog oder über die Adresse eines Remote-Plugins.",
  "settings.pluginMgr.col.plugin": "Plugin",
  "settings.pluginMgr.col.kind": "Art",
  "settings.pluginMgr.col.state": "Zustand",
  "settings.pluginMgr.col.source": "Quelle",
  "settings.pluginMgr.col.on": "An",
  "settings.pluginMgr.col.actions": "Aktionen",
  "settings.pluginMgr.details.aria": "Details zu {name}",
  "settings.pluginMgr.enable.aria": "{name} aktivieren",
  "settings.pluginMgr.failed": "{name} konnte nicht geändert werden",
  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Remote",
  "settings.pluginMgr.state.enabled": "Läuft",
  "settings.pluginMgr.state.disabled": "Aus",
  "settings.pluginMgr.state.unusable": "Unbrauchbar",
  "settings.pluginMgr.state.switchedOff": "Ausgeschaltet",
  "settings.pluginMgr.state.needsApproval": "Benötigt Genehmigung",
  "settings.pluginMgr.source.manual": "Von Hand hinzugefügt",
  "settings.pluginMgr.source.file": "Datei",
  "settings.pluginMgr.source.catalogue": "Katalog",
  "settings.pluginMgr.source.url": "Adresse",
  "settings.pluginMgr.sig.valid": "Signiert von {signer}",
  "settings.pluginMgr.sig.validAnon": "Signiert",
  "settings.pluginMgr.sig.unsigned": "Nicht signiert",
  "settings.pluginMgr.sig.unknown_key": "Unbekannter Schlüssel",
  "settings.pluginMgr.sig.manual": "Nicht geprüft",
  "settings.pluginMgr.cap.events": "Ereignisse empfangen",
  "settings.pluginMgr.cap.events.hint":
    "Wird benachrichtigt, wenn die abonnierten Hooks eintreten.",
  "settings.pluginMgr.cap.job.read": "Aufträge lesen",
  "settings.pluginMgr.cap.job.read.hint":
    "Sieht Name, Kategorie, Status, Priorität und Größe eines Auftrags. Nie die NZB, das Passwort oder die vollständige Adresse, von der sie stammt: nur den Host, von dem sie abgerufen wurde, und auf Anfrage die Meta-Tags der NZB, ohne Passwörter.",
  "settings.pluginMgr.cap.job.write": "Aufträge ändern",
  "settings.pluginMgr.cap.job.write.hint":
    "Kann einen Auftrag umbenennen, in eine andere Kategorie verschieben, seine Priorität ändern, ihn zurückhalten oder fehlschlagen lassen.",
  "settings.pluginMgr.cap.http": "Andere Server erreichen",
  "settings.pluginMgr.cap.http.hint":
    "Sendet Webanfragen an die unten aufgeführten Hosts, und nur an diese. Es kann Name und Kategorie eines Auftrags an sie senden.",
  "settings.pluginMgr.cap.kv": "Eigene Daten speichern",
  "settings.pluginMgr.cap.kv.hint":
    "Ein kleiner eigener Speicher: höchstens 256 Schlüssel und 1 MiB.",
  "settings.pluginMgr.cap.files":
    "Dateien der Ausgabe eines Auftrags auflisten und entfernen",
  "settings.pluginMgr.cap.files.hint":
    "Sieht kurz vor der Veröffentlichung der Ausgabe eines Auftrags die enthaltenen Dateien und kann einige davon entfernen. Nur im eigenen Ausgabeordner dieses Auftrags, nie die heruntergeladenen Dateien und nie etwas außerhalb davon.",
  "settings.pluginMgr.cap.log": "In sein Protokoll schreiben",
  "settings.pluginMgr.cap.log.hint":
    "Zeilen, die auf seiner Seite angezeigt werden, höchstens 200.",
  "settings.pluginMgr.detail.about": "Über {name}",
  "settings.pluginMgr.detail.asks": "Was es darf",
  "settings.pluginMgr.detail.source": "Woher es stammt",
  "settings.pluginMgr.detail.usage": "Ressourcenverbrauch",
  "settings.pluginMgr.detail.log": "Protokoll",
  "settings.pluginMgr.detail.noDescription": "Keine Beschreibung.",
  "settings.pluginMgr.detail.id": "ID",
  "settings.pluginMgr.detail.version": "Version",
  "settings.pluginMgr.detail.kind": "Art",
  "settings.pluginMgr.detail.entry": "Ereignisse gehen an",
  "settings.pluginMgr.detail.limits": "Limits pro Aufruf",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Letzter Aufruf",
  "settings.pluginMgr.detail.never": "Nie",
  "settings.pluginMgr.detail.reason": "Warum es aus ist",
  "settings.pluginMgr.detail.error": "Warum es nicht verwendet werden kann",
  "settings.pluginMgr.detail.lastError": "Letzter Fehler",
  "settings.pluginMgr.detail.key": "Zugangsdaten",
  "settings.pluginMgr.detail.key.value": "Schlüssel {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "Noch keine: Sie werden beim Aktivieren erstellt.",
  "settings.pluginMgr.detail.installedFrom":
    "Installiert aus {source}, Version {version}",
  "settings.pluginMgr.detail.signature": "Signatur",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "Dieses Plugin wurde von Hand in den Plugin-Ordner gelegt. gonzbd weiß nicht, woher es stammt, und hat keine Signatur geprüft.",
  "settings.pluginMgr.detail.moreAsked":
    "Seine Dateien verlangen jetzt mehr, als Sie genehmigt haben: {what}. Genehmigen Sie es beim Aktivieren des Plugins.",
  "settings.pluginMgr.close": "Schließen",
  "settings.pluginMgr.stats.calls": "Aufrufe",
  "settings.pluginMgr.stats.failures": "Fehlgeschlagen",
  "settings.pluginMgr.stats.time": "Verbrauchte Zeit",
  "settings.pluginMgr.stats.longest": "Längster Aufruf",
  "settings.pluginMgr.stats.memory": "Speicher, Höchstwert",
  "settings.pluginMgr.stats.memoryRemote":
    "Nicht gemessen: Es läuft in einem eigenen Prozess",
  "settings.pluginMgr.stats.storage": "Speicherplatz",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} im Speicher, {files} in Dateien)",
  "settings.pluginMgr.stats.ms": "{n} ms",
  "settings.pluginMgr.log.refresh": "Aktualisieren",
  "settings.pluginMgr.log.empty": "Noch nichts protokolliert.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "Plugin",
  "settings.pluginMgr.action.enable": "Aktivieren",
  "settings.pluginMgr.action.disable": "Deaktivieren",
  "settings.pluginMgr.action.update": "Aktualisieren",
  "settings.pluginMgr.action.remove": "Entfernen",
  "settings.pluginMgr.action.newKey": "Neue Zugangsdaten",
  "settings.pluginMgr.enabled": "{name} läuft",
  "settings.pluginMgr.disabled": "{name} ist aus",
  "settings.pluginMgr.removed": "{name} wurde entfernt",
  "settings.pluginMgr.installed": "{name} {version} wurde installiert",
  "settings.pluginMgr.installedNotEnabled":
    "{name} wurde installiert, konnte aber nicht eingeschaltet werden: {why}",
  "settings.pluginMgr.upToDate": "{name} ist aktuell",
  "settings.pluginMgr.updateFailed": "{name} konnte nicht aktualisiert werden",
  "settings.pluginMgr.remove.title": "{name} entfernen?",
  "settings.pluginMgr.remove.body":
    "Dies löscht die Dateien des Plugins und alles, was gonzbd dafür gespeichert hat: Daten, Status und Zugangsdaten. Es gibt kein Zurück. Aufträge bleiben unberührt.",
  "settings.pluginMgr.remove.confirm": "Plugin und Daten entfernen",
  "settings.pluginMgr.install.title": "Ein Plugin installieren",
  "settings.pluginMgr.install.sub":
    "Es wird noch nichts installiert: Sie sehen zuerst, was das Plugin verlangt.",
  "settings.pluginMgr.install.tab.file": "Aus einer Datei",
  "settings.pluginMgr.install.tab.catalogue": "Aus einem Katalog",
  "settings.pluginMgr.install.tab.url": "Remote-Plugin",
  "settings.pluginMgr.install.file": "Plugin-Paket",
  "settings.pluginMgr.install.file.hint":
    "Eine .zip- oder .tar.gz-Datei von höchstens 32 MiB.",
  "settings.pluginMgr.install.sigFile": "Signaturdatei (optional)",
  "settings.pluginMgr.install.sigFile.hint":
    "Die .sig-Datei des Pakets, falls der Autor Ihnen eine gegeben hat.",
  "settings.pluginMgr.install.chooseFile": "Wählen Sie zuerst ein Paket aus.",
  "settings.pluginMgr.install.check": "Paket prüfen",
  "settings.pluginMgr.install.checking": "Wird geprüft…",
  "settings.pluginMgr.install.catalogueUrl": "Katalogadresse",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "Die Adresse eines JSON-Katalogs mit Plugins.",
  "settings.pluginMgr.install.load": "Katalog laden",
  "settings.pluginMgr.install.catalogue.empty":
    "Der Katalog enthält keine Plugins.",
  "settings.pluginMgr.install.catalogue.signed": "Signiert",
  "settings.pluginMgr.install.catalogue.unsigned": "Nicht signiert",
  "settings.pluginMgr.install.catalogue.installed": "Installiert: {version}",
  "settings.pluginMgr.install.catalogue.update": "Auf {version} aktualisieren",
  "settings.pluginMgr.install.catalogue.pick": "{version} installieren",
  "settings.pluginMgr.install.catalogue.aria": "Plugins im Katalog",
  "settings.pluginMgr.install.url": "Adresse des Manifests",
  "settings.pluginMgr.install.url.hint":
    "Ein Remote-Plugin läuft auf einem anderen Rechner; dies ist die Adresse seiner gonzbd-plugin.json. Es kann nicht signiert werden.",
  "settings.pluginMgr.install.fetch": "Manifest lesen",
  "settings.pluginMgr.install.needUrl": "Geben Sie zuerst eine Adresse ein.",
  "settings.pluginMgr.approve.title.install": "{name} {version} installieren?",
  "settings.pluginMgr.approve.title.update":
    "{name} von {from} auf {version} aktualisieren?",
  "settings.pluginMgr.approve.title.enable": "{name} aktivieren?",
  "settings.pluginMgr.approve.asks": "Es verlangt",
  "settings.pluginMgr.approve.new": "Neu",
  "settings.pluginMgr.approve.newIntro":
    "Diese Version verlangt mehr, als Sie zuvor genehmigt haben: {what}.",
  "settings.pluginMgr.approve.nothing": "Es verlangt keine Fähigkeiten.",
  "settings.pluginMgr.approve.hosts": "Es darf diese Hosts erreichen",
  "settings.pluginMgr.approve.hooks": "Es wird benachrichtigt über",
  "settings.pluginMgr.approve.ui": "Es ergänzt die Oberfläche",
  "settings.pluginMgr.approve.entry": "Ereignisse werden an {entry} gesendet.",
  "settings.pluginMgr.approve.check":
    "Ich genehmige, was dieses Plugin verlangt.",
  "settings.pluginMgr.approve.checkMore":
    "Ich genehmige, was diese Version verlangt, einschließlich der neuen Punkte.",
  "settings.pluginMgr.approve.enableAfter": "Nach der Installation einschalten",
  "settings.pluginMgr.approve.confirmInstall": "Installieren",
  "settings.pluginMgr.approve.confirmUpdate": "Aktualisieren",
  "settings.pluginMgr.approve.confirmEnable": "Aktivieren",
  "settings.pluginMgr.approve.wasRunning":
    "Es läuft derzeit und behält seine Daten. Startet die neue Version nicht, wird die alte wiederhergestellt.",
  "settings.pluginMgr.sigBox.valid":
    "Die Signatur ist gültig: Dieses Paket wurde von {signer} (Schlüssel {id}) signiert und nicht verändert.",
  "settings.pluginMgr.sigBox.unsigned.title": "Dieses Paket ist nicht signiert",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd kann nicht feststellen, wer es erstellt hat oder ob es unterwegs verändert wurde. Installieren Sie es nur, wenn Sie der Quelle vertrauen.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Mit einem Schlüssel signiert, dem Sie nicht vertrauen",
  "settings.pluginMgr.sigBox.unknown":
    "Das Paket trägt eine Signatur des Schlüssels {id}, der weder der Schlüssel des Erstanbieters noch einer ist, den Sie hinzugefügt haben. gonzbd kann sie nicht prüfen. Fügen Sie den Schlüssel unter „Vertrauenswürdige Schlüssel“ hinzu, um sie beim nächsten Mal zu verifizieren.",
  "settings.pluginMgr.sigBox.accept":
    "Ich verstehe das und möchte es ohne verifizierte Signatur installieren.",
  "settings.pluginMgr.sigBox.remote":
    "Ein Remote-Plugin läuft auf einem anderen Rechner und ist nicht signiert. Es erhält die Ereignisse, für die Sie es abonnieren, und der API-Schlüssel, den es bekommt, erreicht nur, was seine Fähigkeiten erlauben.",
  "settings.pluginMgr.creds.title": "Zugangsdaten von {name}",
  "settings.pluginMgr.creds.body":
    "Kopieren Sie sie jetzt: Sie werden nur einmal angezeigt. Vom Schlüssel wird nur ein Hash gespeichert; das Signaturgeheimnis wird gebraucht, um die von gonzbd gesendeten Ereignisse zu prüfen.",
  "settings.pluginMgr.creds.key": "API-Schlüssel",
  "settings.pluginMgr.creds.secret": "Signaturgeheimnis",
  "settings.pluginMgr.keys.title": "Vertrauenswürdige Schlüssel",
  "settings.pluginMgr.keys.sub":
    "Plugin-Signaturen werden anhand dieser öffentlichen Schlüssel geprüft. Der Schlüssel des Erstanbieters ist Teil von gonzbd; fügen Sie den Schlüssel eines Autors Ihres Vertrauens hinzu, um auch dessen Plugins zu verifizieren.",
  "settings.pluginMgr.keys.firstParty": "Erstanbieter",
  "settings.pluginMgr.keys.id": "Schlüssel {id}",
  "settings.pluginMgr.keys.add": "Schlüssel hinzufügen",
  "settings.pluginMgr.keys.public": "Öffentlicher Schlüssel",
  "settings.pluginMgr.keys.public.hint":
    "Der Base64-Text des 32-Byte-Schlüssels, wie ihn `gonzbd plugin keygen` ausgibt.",
  "settings.pluginMgr.keys.label": "Bezeichnung",
  "settings.pluginMgr.keys.label.placeholder": "Wem er gehört",
  "settings.pluginMgr.keys.added": "Der Schlüssel wurde hinzugefügt",
  "settings.pluginMgr.keys.removed": "Der Schlüssel wurde entfernt",
  "settings.pluginMgr.keys.remove.aria": "{label} nicht mehr vertrauen",
  "settings.pluginMgr.keys.noLabel": "Unbenannter Schlüssel",
} satisfies Record<keyof typeof pluginManager, string>;
