// Messages of the Sorting pane (GONZBD-191) and of the Sorting part of the SABnzbd import. Keys: settings.sorting.<name>, settings.importReview.sort.<name>.
export const sorting = {
  "settings.panes.sorting": "Sorting",

  "settings.sorting.what": "the sorters",
  "settings.sorting.title": "Sorting",
  "settings.sorting.sub":
    "Place and rename finished TV and movie downloads by a format, below the category's folder. The first sorter in the list that fits a job decides. With no sorter, jobs are published in a folder of their own name, as they are.",
  "settings.sorting.add": "Add sorter",
  "settings.sorting.empty":
    "Sorting is off. Add a sorter such as {format} for a category.",
  "settings.sorting.table.aria": "Sorters, in the order tried",
  "settings.sorting.col.order": "Order",
  "settings.sorting.col.sorter": "Sorter",
  "settings.sorting.col.categories": "Categories",
  "settings.sorting.col.kinds": "Kinds",
  "settings.sorting.col.on": "On",
  "settings.sorting.col.actions": "Actions",
  "settings.sorting.alsoApi": "Also API jobs",
  "settings.sorting.renames": "Renames files of {size} and up",
  "settings.sorting.enable.aria": "Enable {name}",
  "settings.sorting.moveUp.aria": "Move {name} up",
  "settings.sorting.moveDown.aria": "Move {name} down",
  "settings.sorting.edit.aria": "Edit {name}",
  "settings.sorting.toggleFailed": "Could not change {name}",
  "settings.sorting.orderFailed": "Could not change the order",
  "settings.sorting.everyKind": "Every kind",
  "settings.sorting.everyCategory": "Every category",
  "settings.sorting.defaultCategory": "Default",

  "settings.sorting.type.tv": "TV episodes",
  "settings.sorting.type.tv.hint": "Show.S02E05 or a season",
  "settings.sorting.type.date": "Dated episodes",
  "settings.sorting.type.date.hint": "Show.2021.03.07",
  "settings.sorting.type.movie": "Movies",
  "settings.sorting.type.movie.hint": "Title.2020.1080p",
  "settings.sorting.type.unknown": "Other names",
  "settings.sorting.type.unknown.hint": "No show or movie found",

  "settings.sorting.skip.disabled": "switched off",
  "settings.sorting.skip.category": "another category",
  "settings.sorting.skip.type": "another kind of release",
  "settings.sorting.skip.api": "skips jobs added through an API",
  "settings.sorting.skip.line": "{name}: {reason}",

  "settings.sorting.format.title": "Format",
  "settings.sorting.format.sub":
    "A format is a path below the category's folder. A format that ends in .%ext or %fn renames the largest file and the files that go with it; any other only places the files in its folders. Several episodes in one job (a season) are named one by one when the file name holds %e or %0e. A name that is taken gets a number, nothing is overwritten.",
  "settings.sorting.tokens.aria": "Tokens of a format",
  "settings.sorting.col.token": "Token",
  "settings.sorting.col.meaning": "Stands for",
  "settings.sorting.token.title": "Show or movie title, title cased",
  "settings.sorting.token.titleAsWritten": "Title as written",
  "settings.sorting.token.year": "Year",
  "settings.sorting.token.decade": "Decade: 10 or 2010",
  "settings.sorting.token.season": "Season: 2 or 02",
  "settings.sorting.token.episode": "Episode: 5 or 05, several as 5-6",
  "settings.sorting.token.episodeTitle": "Episode title",
  "settings.sorting.token.airDate": "Air date month and day",
  "settings.sorting.token.resolution": "Resolution, such as 1080p",
  "settings.sorting.token.jobName": "Name of the job",
  "settings.sorting.token.fileName": "Name of the file, without its extension",
  "settings.sorting.token.extension": "Extension of the file",
  "settings.sorting.token.lower": "Lower case for the text inside",

  "settings.sorting.editor.addTitle": "Add sorter",
  "settings.sorting.editor.editTitle": "Edit sorter · {name}",
  "settings.sorting.editor.added": "Sorter added",
  "settings.sorting.editor.saved": "Sorter saved",
  "settings.sorting.editor.deleted": "{name} deleted",
  "settings.sorting.editor.deleted.body":
    "Files that were sorted stay where they are.",
  "settings.sorting.editor.saveFailed": "Could not save the sorter",
  "settings.sorting.editor.deleteConfirm": "Delete the sorter",
  "settings.sorting.editor.namePlaceholder": "TV shows",
  "settings.sorting.editor.format": "Format",
  "settings.sorting.editor.format.hint":
    "The path below the category's folder. End it in .%ext to rename the largest file; otherwise the files only move into the folders.",
  "settings.sorting.editor.minSize": "Rename files of at least (MB)",
  "settings.sorting.editor.minSize.hint":
    "Smaller files are moved, never renamed",
  "settings.sorting.editor.label": "Label for multi-part files",
  "settings.sorting.editor.label.hint":
    "Added to the name of each part, %1 is its number",
  "settings.sorting.editor.kinds": "Kinds of release",
  "settings.sorting.editor.needCategory":
    "Choose a category, or all categories",
  "settings.sorting.editor.needKind": "Choose a kind of release, or every kind",
  "settings.sorting.editor.includeApi": "Also sort jobs added through the API",
  "settings.sorting.editor.includeApi.note":
    "Off, a job that another app adds through the SABnzbd API or the native API is left as it is. A job added here, from the watched folder or from a feed is always sorted when a sorter fits.",

  "settings.sorting.preview.title": "Preview",
  "settings.sorting.preview.sub.draft":
    "Shows the format you are editing, not the saved sorters.",
  "settings.sorting.preview.sub":
    "Type the name of a job to see the sorter that takes it and the path its files get. Nothing is moved.",
  "settings.sorting.preview.jobName": "Job name",
  "settings.sorting.preview.category": "Category",
  "settings.sorting.preview.noCategory": "Default (no category)",
  "settings.sorting.preview.viaApi": "The job was added through an API",
  "settings.sorting.preview.readsAs": "The name reads as",
  "settings.sorting.preview.sorter": "Sorter",
  "settings.sorting.preview.beingEdited": "The format being edited",
  "settings.sorting.preview.noneTakes": "None takes it",
  "settings.sorting.preview.path": "Path in the category's folder",
  "settings.sorting.preview.asIs":
    "The job is published as it is, in a folder of its own name.",
  "settings.sorting.preview.renamed":
    "The largest file is renamed to this; the files that go with it follow it.",
  "settings.sorting.preview.moved":
    "The files keep their names and move into this folder.",
  "settings.sorting.read.title": "“{title}”",
  "settings.sorting.read.season": "season {season}",
  "settings.sorting.read.seasonEpisode": "season {season}, episode {episodes}",
  "settings.sorting.read.episodeTitle": "episode title “{title}”",

  "settings.importPage.kind.sorter": "Sorter",
  "settings.importReview.count.sorter":
    "{count, plural, one {# sorter} other {# sorters}}",
  "settings.importReview.sort.title": "Sorting",
  "settings.importReview.sort.sub":
    "SABnzbd sorters become sorters here, in the same order. Here a sorter leaves jobs that another app adds through an API alone, unless you turn that on for it.",
  "settings.importReview.sort.aria": "Sorters in the file",
  "settings.importReview.sort.import.aria": "Import sorter {name}",
  "settings.importReview.sort.alreadyHere.fallback": "a sorter",
} as const;
