import type { sorting } from "../en/sorting.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deSorting = {
  "settings.panes.sorting": "Sortierung",
  "settings.sorting.what": "die Sortierer",
  "settings.sorting.title": "Sortierung",
  "settings.sorting.sub":
    "Fertige TV- und Film-Downloads nach einem Format unterhalb des Kategorieordners ablegen und umbenennen. Der erste Sortierer in der Liste, der zu einem Auftrag passt, entscheidet. Ohne Sortierer werden Aufträge unverändert in einem Ordner mit ihrem eigenen Namen veröffentlicht.",
  "settings.sorting.add": "Sortierer hinzufügen",
  "settings.sorting.empty":
    "Die Sortierung ist aus. Fügen Sie einen Sortierer wie {format} für eine Kategorie hinzu.",
  "settings.sorting.table.aria":
    "Sortierer, in der Reihenfolge, in der sie versucht werden",
  "settings.sorting.col.order": "Reihenfolge",
  "settings.sorting.col.sorter": "Sortierer",
  "settings.sorting.col.categories": "Kategorien",
  "settings.sorting.col.kinds": "Arten",
  "settings.sorting.col.on": "An",
  "settings.sorting.col.actions": "Aktionen",
  "settings.sorting.alsoApi": "Auch API-Aufträge",
  "settings.sorting.renames": "Benennt Dateien ab {size} um",
  "settings.sorting.enable.aria": "{name} aktivieren",
  "settings.sorting.moveUp.aria": "{name} nach oben",
  "settings.sorting.moveDown.aria": "{name} nach unten",
  "settings.sorting.edit.aria": "{name} bearbeiten",
  "settings.sorting.toggleFailed": "{name} konnte nicht geändert werden",
  "settings.sorting.orderFailed":
    "Die Reihenfolge konnte nicht geändert werden",
  "settings.sorting.everyKind": "Jede Art",
  "settings.sorting.everyCategory": "Jede Kategorie",
  "settings.sorting.defaultCategory": "Standard",
  "settings.sorting.type.tv": "TV-Folgen",
  "settings.sorting.type.tv.hint": "Show.S02E05 oder eine Staffel",
  "settings.sorting.type.date": "Folgen mit Datum",
  "settings.sorting.type.date.hint": "Show.2021.03.07",
  "settings.sorting.type.movie": "Filme",
  "settings.sorting.type.movie.hint": "Title.2020.1080p",
  "settings.sorting.type.unknown": "Andere Namen",
  "settings.sorting.type.unknown.hint": "Keine Serie und kein Film gefunden",
  "settings.sorting.skip.disabled": "ausgeschaltet",
  "settings.sorting.skip.category": "eine andere Kategorie",
  "settings.sorting.skip.type": "eine andere Art von Release",
  "settings.sorting.skip.api":
    "überspringt über eine API hinzugefügte Aufträge",
  "settings.sorting.skip.line": "{name}: {reason}",
  "settings.sorting.format.title": "Format",
  "settings.sorting.format.sub":
    "Ein Format ist ein Pfad unterhalb des Kategorieordners. Ein Format, das auf .%ext oder %fn endet, benennt die größte Datei und die dazugehörigen Dateien um; jedes andere legt die Dateien nur in seinen Ordnern ab. Mehrere Folgen in einem Auftrag (eine Staffel) werden einzeln benannt, wenn der Dateiname %e oder %0e enthält. Ein bereits vergebener Name erhält eine Nummer, nichts wird überschrieben.",
  "settings.sorting.tokens.aria": "Platzhalter eines Formats",
  "settings.sorting.col.token": "Platzhalter",
  "settings.sorting.col.meaning": "Steht für",
  "settings.sorting.token.title":
    "Titel der Serie oder des Films, in Titelschreibweise",
  "settings.sorting.token.titleAsWritten": "Titel wie geschrieben",
  "settings.sorting.token.year": "Jahr",
  "settings.sorting.token.decade": "Jahrzehnt: 10 oder 2010",
  "settings.sorting.token.season": "Staffel: 2 oder 02",
  "settings.sorting.token.episode": "Folge: 5 oder 05, mehrere als 5-6",
  "settings.sorting.token.episodeTitle": "Folgentitel",
  "settings.sorting.token.airDate": "Ausstrahlungsdatum, Monat und Tag",
  "settings.sorting.token.resolution": "Auflösung, etwa 1080p",
  "settings.sorting.token.jobName": "Name des Auftrags",
  "settings.sorting.token.fileName": "Name der Datei, ohne Endung",
  "settings.sorting.token.extension": "Endung der Datei",
  "settings.sorting.token.lower": "Kleinschreibung für den Text darin",
  "settings.sorting.editor.addTitle": "Sortierer hinzufügen",
  "settings.sorting.editor.editTitle": "Sortierer bearbeiten · {name}",
  "settings.sorting.editor.added": "Sortierer hinzugefügt",
  "settings.sorting.editor.saved": "Sortierer gespeichert",
  "settings.sorting.editor.deleted": "{name} gelöscht",
  "settings.sorting.editor.deleted.body":
    "Bereits sortierte Dateien bleiben, wo sie sind.",
  "settings.sorting.editor.saveFailed":
    "Der Sortierer konnte nicht gespeichert werden",
  "settings.sorting.editor.deleteConfirm": "Den Sortierer löschen",
  "settings.sorting.editor.namePlaceholder": "TV-Serien",
  "settings.sorting.editor.format": "Format",
  "settings.sorting.editor.format.hint":
    "Der Pfad unterhalb des Kategorieordners. Enden Sie mit .%ext, um die größte Datei umzubenennen; sonst werden die Dateien nur in die Ordner verschoben.",
  "settings.sorting.editor.minSize": "Dateien umbenennen ab mindestens (MB)",
  "settings.sorting.editor.minSize.hint":
    "Kleinere Dateien werden verschoben, nie umbenannt",
  "settings.sorting.editor.label": "Bezeichnung für mehrteilige Dateien",
  "settings.sorting.editor.label.hint":
    "Wird dem Namen jedes Teils hinzugefügt, %1 ist seine Nummer",
  "settings.sorting.editor.kinds": "Arten von Releases",
  "settings.sorting.editor.needCategory":
    "Wählen Sie eine Kategorie oder alle Kategorien",
  "settings.sorting.editor.needKind":
    "Wählen Sie eine Art von Release oder jede Art",
  "settings.sorting.editor.includeApi":
    "Auch über die API hinzugefügte Aufträge sortieren",
  "settings.sorting.editor.includeApi.note":
    "Aus: Ein Auftrag, den eine andere App über die SABnzbd-API oder die native API hinzufügt, bleibt unverändert. Ein hier, aus dem überwachten Ordner oder aus einem Feed hinzugefügter Auftrag wird immer sortiert, wenn ein Sortierer passt.",
  "settings.sorting.preview.title": "Vorschau",
  "settings.sorting.preview.sub.draft":
    "Zeigt das Format, das Sie gerade bearbeiten, nicht die gespeicherten Sortierer.",
  "settings.sorting.preview.sub":
    "Geben Sie den Namen eines Auftrags ein, um den Sortierer zu sehen, der ihn übernimmt, und den Pfad, den seine Dateien erhalten. Es wird nichts verschoben.",
  "settings.sorting.preview.jobName": "Auftragsname",
  "settings.sorting.preview.category": "Kategorie",
  "settings.sorting.preview.noCategory": "Standard (keine Kategorie)",
  "settings.sorting.preview.viaApi":
    "Der Auftrag wurde über eine API hinzugefügt",
  "settings.sorting.preview.readsAs": "Der Name wird gelesen als",
  "settings.sorting.preview.sorter": "Sortierer",
  "settings.sorting.preview.beingEdited": "Das Format, das bearbeitet wird",
  "settings.sorting.preview.noneTakes": "Keiner übernimmt ihn",
  "settings.sorting.preview.path": "Pfad im Kategorieordner",
  "settings.sorting.preview.asIs":
    "Der Auftrag wird unverändert in einem Ordner mit seinem eigenen Namen veröffentlicht.",
  "settings.sorting.preview.renamed":
    "Die größte Datei wird so umbenannt; die dazugehörigen Dateien folgen ihr.",
  "settings.sorting.preview.moved":
    "Die Dateien behalten ihre Namen und werden in diesen Ordner verschoben.",
  "settings.sorting.read.title": "„{title}“",
  "settings.sorting.read.season": "Staffel {season}",
  "settings.sorting.read.seasonEpisode": "Staffel {season}, Folge {episodes}",
  "settings.sorting.read.episodeTitle": "Folgentitel „{title}“",
  "settings.importPage.kind.sorter": "Sortierer",
  "settings.importReview.count.sorter":
    "{count, plural, one {# Sortierer} other {# Sortierer}}",
  "settings.importReview.sort.title": "Sortierung",
  "settings.importReview.sort.sub":
    "SABnzbd-Sortierer werden hier zu Sortierern, in derselben Reihenfolge. Ein Sortierer lässt hier Aufträge in Ruhe, die eine andere App über eine API hinzufügt, es sei denn, Sie schalten das für ihn ein.",
  "settings.importReview.sort.aria": "Sortierer in der Datei",
  "settings.importReview.sort.import.aria": "Sortierer {name} importieren",
  "settings.importReview.sort.alreadyHere.fallback": "ein Sortierer",
} satisfies Record<keyof typeof sorting, string>;
