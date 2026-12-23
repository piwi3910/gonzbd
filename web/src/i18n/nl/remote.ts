import type { remote } from "../en/remote.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlRemote = {
  "settings.remoteSources.title": "Externe bronnen",
  "settings.remoteSources.description":
    "Servers waarvan bestanden en mappen via FTP, FTPS, SFTP, WebDAV of S3 worden gedownload. De inloggegevens worden hier gemaskeerd getoond, wat geen versleuteling is, en worden verzegeld in back-ups.",
  "settings.remoteSources.add": "Bron toevoegen",
  "settings.remoteSources.empty": "Nog geen externe bron.",
  "settings.remoteSources.what": "de externe bronnen",
  "settings.remoteSources.col.source": "Bron",
  "settings.remoteSources.col.type": "Type",
  "settings.remoteSources.col.actions": "Acties",
  "settings.remoteSources.edit": "{name} bewerken",
  "settings.remoteSources.remove": "{name} verwijderen",
  "settings.remoteSources.removeTitle": "{name} verwijderen?",
  "settings.remoteSources.removeBody":
    "De bron wordt vergeten, samen met wat de bewaakte map onthield. Op de server wordt niets aangeraakt. Downloads die de bron gebruiken mislukken tot hij opnieuw is toegevoegd.",
  "settings.remoteSources.removeButton": "Bron verwijderen",
  "settings.remoteSources.removed": "Externe bron verwijderd",
  "settings.remoteSources.couldNotRemove": "De bron kon niet worden verwijderd",
  "settings.remoteSources.addTitle": "Externe bron toevoegen",
  "settings.remoteSources.editTitle": "Externe bron bewerken · {name}",
  "settings.remoteSources.added": "Externe bron toegevoegd",
  "settings.remoteSources.saved": "Externe bron opgeslagen",
  "settings.remoteSources.couldNotSave":
    "De externe bron kon niet worden opgeslagen",
  "settings.remoteSources.err.name": "Geef de bron een naam.",
  "settings.remoteSources.root": "Beginmap",
  "settings.remoteSources.root.hint":
    "Paden van downloads beginnen hier. Leeg is de inlogmap.",
  "settings.remoteSources.prefix.hint":
    "Paden van downloads beginnen onder dit sleutelvoorvoegsel.",
  "settings.remoteSources.parallel": "Parallelle overdrachten",
  "settings.remoteSources.parallel.hint":
    "Tegelijk open naar deze server, voor alle downloads samen (1 tot 8).",
  "settings.remoteSources.parallel.error":
    "Voer een geheel getal van 1 tot 8 in.",
  "settings.remoteSources.watch.enable": "Een map bewaken",
  "settings.remoteSources.watch.enable.hint":
    "Elk nieuw item in de map wordt een download. Een item wordt genomen als zijn grootte en tijd bij twee controles achter elkaar gelijk waren, zodat een bestand dat nog wordt geschreven met rust wordt gelaten.",
  "settings.remoteSources.watch.path": "Te bewaken map",
  "settings.remoteSources.watch.path.hint":
    "Relatief aan de beginmap. Leeg is de beginmap zelf.",
  "settings.remoteSources.watch.category": "Categorie",
  "settings.remoteSources.watch.interval": "Controleer elke (seconden)",
  "settings.remoteSources.watch.interval.error":
    "Voer een geheel getal van 10 tot 86400 in.",
  "settings.remoteSources.watch.delete":
    "De externe kopie verwijderen zodra de download is gepubliceerd",
  "settings.remoteSources.watch.delete.hint":
    "Standaard uit. Het verwijdert alleen de bestanden van die download op de server, pas nadat de uitvoer is gepubliceerd en alleen zolang ze ongewijzigd zijn. Mappen blijven staan.",
  "settings.remoteSources.watch.error":
    "De laatste controle is mislukt: {error}",
  "settings.remoteSources.step.list": "De beginmap weergeven",
  "settings.remoteSources.step.watch": "De bewaakte map weergeven",
  "settings.remoteSources.works": "De bron is bereikbaar.",
  "settings.remoteSources.limit.title": "Downloads van externe bestanden",
  "settings.remoteSources.limit.description":
    "Bestanden van externe bronnen worden per bron met meerdere overdrachten tegelijk gedownload. De algemene snelheidslimiet geldt ook voor deze downloads.",
  "settings.remoteSources.limit.save": "Snelheidslimiet opslaan",
  "settings.remoteSources.limit.saved":
    "Snelheidslimiet voor externe bestanden opgeslagen",
  "add.tabs.remote": "Extern",
  "add.remote.source": "Externe bron",
  "add.remote.path": "Pad",
  "add.remote.path.hint":
    "Een bestand of een map, relatief aan de beginmap van de bron. Leeg is alles.",
  "add.remote.add": "Aan lijst toevoegen",
  "add.remote.none":
    "Nog geen externe bron. Voeg er een toe bij Instellingen, Downloads en kies hem dan hier.",
  "add.remote.loading": "De externe bronnen worden geladen…",
  "add.remote.loadFailed": "De externe bronnen konden niet worden geladen",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "alles",
} satisfies Record<keyof typeof remote, string>;
