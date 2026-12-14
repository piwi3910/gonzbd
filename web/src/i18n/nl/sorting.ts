import type { sorting } from "../en/sorting.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSorting = {
  "settings.panes.sorting": "Sorteren",

  "settings.sorting.what": "de sorteerregels",
  "settings.sorting.title": "Sorteren",
  "settings.sorting.sub":
    "Plaats en hernoem voltooide tv- en filmdownloads volgens een indeling, onder de map van de categorie. De eerste sorteerregel in de lijst die bij een taak past, beslist. Zonder sorteerregel worden taken in een map met hun eigen naam gepubliceerd, zoals ze zijn.",
  "settings.sorting.add": "Sorteerregel toevoegen",
  "settings.sorting.empty":
    "Sorteren staat uit. Voeg voor een categorie een sorteerregel toe, zoals {format}.",
  "settings.sorting.table.aria":
    "Sorteerregels, in de volgorde waarin ze worden geprobeerd",
  "settings.sorting.col.order": "Volgorde",
  "settings.sorting.col.sorter": "Sorteerregel",
  "settings.sorting.col.categories": "Categorieën",
  "settings.sorting.col.kinds": "Soorten",
  "settings.sorting.col.on": "Aan",
  "settings.sorting.col.actions": "Acties",
  "settings.sorting.alsoApi": "Ook taken via de API",
  "settings.sorting.renames": "Hernoemt bestanden vanaf {size}",
  "settings.sorting.enable.aria": "{name} inschakelen",
  "settings.sorting.moveUp.aria": "{name} omhoog verplaatsen",
  "settings.sorting.moveDown.aria": "{name} omlaag verplaatsen",
  "settings.sorting.edit.aria": "{name} bewerken",
  "settings.sorting.toggleFailed": "{name} kon niet worden gewijzigd",
  "settings.sorting.orderFailed": "De volgorde kon niet worden gewijzigd",
  "settings.sorting.everyKind": "Elke soort",
  "settings.sorting.everyCategory": "Elke categorie",
  "settings.sorting.defaultCategory": "Standaard",

  "settings.sorting.type.tv": "Tv-afleveringen",
  "settings.sorting.type.tv.hint": "Serie.S02E05 of een heel seizoen",
  "settings.sorting.type.date": "Afleveringen met datum",
  "settings.sorting.type.date.hint": "Serie.2021.03.07",
  "settings.sorting.type.movie": "Films",
  "settings.sorting.type.movie.hint": "Titel.2020.1080p",
  "settings.sorting.type.unknown": "Overige namen",
  "settings.sorting.type.unknown.hint": "Geen serie of film herkend",

  "settings.sorting.skip.disabled": "staat uit",
  "settings.sorting.skip.category": "andere categorie",
  "settings.sorting.skip.type": "andere soort release",
  "settings.sorting.skip.api":
    "slaat taken over die via een API zijn toegevoegd",
  "settings.sorting.skip.line": "{name}: {reason}",

  "settings.sorting.format.title": "Indeling",
  "settings.sorting.format.sub":
    "Een indeling is een pad onder de map van de categorie. Een indeling die eindigt op .%ext of %fn hernoemt het grootste bestand en de bestanden die erbij horen; elke andere indeling plaatst de bestanden alleen in de mappen. Meerdere afleveringen in één taak (een seizoen) krijgen elk een eigen naam als de bestandsnaam %e of %0e bevat. Een naam die al bestaat krijgt een nummer; er wordt niets overschreven.",
  "settings.sorting.tokens.aria": "Tokens van een indeling",
  "settings.sorting.col.token": "Token",
  "settings.sorting.col.meaning": "Betekent",
  "settings.sorting.token.title":
    "Titel van de serie of film, met hoofdletters",
  "settings.sorting.token.titleAsWritten": "Titel zoals geschreven",
  "settings.sorting.token.year": "Jaar",
  "settings.sorting.token.decade": "Decennium: 10 of 2010",
  "settings.sorting.token.season": "Seizoen: 2 of 02",
  "settings.sorting.token.episode": "Aflevering: 5 of 05, meerdere als 5-6",
  "settings.sorting.token.episodeTitle": "Titel van de aflevering",
  "settings.sorting.token.airDate": "Maand en dag van uitzending",
  "settings.sorting.token.resolution": "Resolutie, zoals 1080p",
  "settings.sorting.token.jobName": "Naam van de taak",
  "settings.sorting.token.fileName": "Naam van het bestand, zonder extensie",
  "settings.sorting.token.extension": "Extensie van het bestand",
  "settings.sorting.token.lower": "Kleine letters voor de tekst erbinnen",

  "settings.sorting.editor.addTitle": "Sorteerregel toevoegen",
  "settings.sorting.editor.editTitle": "Sorteerregel bewerken · {name}",
  "settings.sorting.editor.added": "Sorteerregel toegevoegd",
  "settings.sorting.editor.saved": "Sorteerregel opgeslagen",
  "settings.sorting.editor.deleted": "{name} verwijderd",
  "settings.sorting.editor.deleted.body":
    "Bestanden die al zijn gesorteerd blijven waar ze staan.",
  "settings.sorting.editor.saveFailed":
    "De sorteerregel kon niet worden opgeslagen",
  "settings.sorting.editor.deleteConfirm": "Sorteerregel verwijderen",
  "settings.sorting.editor.namePlaceholder": "Tv-series",
  "settings.sorting.editor.format": "Indeling",
  "settings.sorting.editor.format.hint":
    "Het pad onder de map van de categorie. Laat het eindigen op .%ext om het grootste bestand te hernoemen; anders worden de bestanden alleen naar de mappen verplaatst.",
  "settings.sorting.editor.minSize": "Bestanden hernoemen vanaf (MB)",
  "settings.sorting.editor.minSize.hint":
    "Kleinere bestanden worden verplaatst, nooit hernoemd",
  "settings.sorting.editor.label": "Label voor bestanden in meerdere delen",
  "settings.sorting.editor.label.hint":
    "Wordt aan de naam van elk deel toegevoegd; %1 is het nummer",
  "settings.sorting.editor.kinds": "Soorten release",
  "settings.sorting.editor.needCategory":
    "Kies een categorie, of alle categorieën",
  "settings.sorting.editor.needKind": "Kies een soort release, of elke soort",
  "settings.sorting.editor.includeApi":
    "Ook taken sorteren die via de API zijn toegevoegd",
  "settings.sorting.editor.includeApi.note":
    "Uit: een taak die een andere app via de SABnzbd API of de eigen API toevoegt, blijft zoals hij is. Een taak die hier, vanuit de bewaakte map of vanuit een feed is toegevoegd, wordt altijd gesorteerd als er een sorteerregel bij past.",

  "settings.sorting.preview.title": "Voorvertoning",
  "settings.sorting.preview.sub.draft":
    "Toont de indeling die je nu bewerkt, niet de opgeslagen sorteerregels.",
  "settings.sorting.preview.sub":
    "Typ de naam van een taak om te zien welke sorteerregel erop past en welk pad de bestanden krijgen. Er wordt niets verplaatst.",
  "settings.sorting.preview.jobName": "Taaknaam",
  "settings.sorting.preview.category": "Categorie",
  "settings.sorting.preview.noCategory": "Standaard (geen categorie)",
  "settings.sorting.preview.viaApi": "De taak is via een API toegevoegd",
  "settings.sorting.preview.readsAs": "De naam wordt gelezen als",
  "settings.sorting.preview.sorter": "Sorteerregel",
  "settings.sorting.preview.beingEdited": "De indeling die je bewerkt",
  "settings.sorting.preview.noneTakes": "Geen enkele past",
  "settings.sorting.preview.path": "Pad in de map van de categorie",
  "settings.sorting.preview.asIs":
    "De taak wordt gepubliceerd zoals hij is, in een map met zijn eigen naam.",
  "settings.sorting.preview.renamed":
    "Het grootste bestand krijgt deze naam; de bestanden die erbij horen volgen.",
  "settings.sorting.preview.moved":
    "De bestanden houden hun naam en gaan naar deze map.",
  "settings.sorting.read.title": "„{title}”",
  "settings.sorting.read.season": "seizoen {season}",
  "settings.sorting.read.seasonEpisode":
    "seizoen {season}, aflevering {episodes}",
  "settings.sorting.read.episodeTitle": "afleveringstitel „{title}”",

  "settings.importPage.kind.sorter": "Sorteerregel",
  "settings.importReview.count.sorter":
    "{count, plural, one {# sorteerregel} other {# sorteerregels}}",
  "settings.importReview.sort.title": "Sorteren",
  "settings.importReview.sort.sub":
    "SABnzbd-sorteerregels worden hier sorteerregels, in dezelfde volgorde. Een sorteerregel laat taken met rust die een andere app via een API toevoegt, tenzij je dat voor die regel inschakelt.",
  "settings.importReview.sort.aria": "Sorteerregels in het bestand",
  "settings.importReview.sort.import.aria": "Sorteerregel {name} importeren",
  "settings.importReview.sort.alreadyHere.fallback": "een sorteerregel",
} satisfies Record<keyof typeof sorting, string>;
