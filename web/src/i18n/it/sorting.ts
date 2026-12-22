import type { sorting } from "../en/sorting.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itSorting = {
  "settings.panes.sorting": "Ordinamento",
  "settings.sorting.what": "i sorter",
  "settings.sorting.title": "Ordinamento",
  "settings.sorting.sub":
    "Colloca e rinomina i download terminati di serie TV e film secondo un formato, sotto la cartella della categoria. Decide il primo sorter dell’elenco adatto a un job. Senza sorter, i job vengono pubblicati così come sono, in una cartella con il proprio nome.",
  "settings.sorting.add": "Aggiungi sorter",
  "settings.sorting.empty":
    "L’ordinamento è disattivato. Aggiungere un sorter come {format} per una categoria.",
  "settings.sorting.table.aria": "Sorter, nell’ordine in cui vengono provati",
  "settings.sorting.col.order": "Ordine",
  "settings.sorting.col.sorter": "Sorter",
  "settings.sorting.col.categories": "Categorie",
  "settings.sorting.col.kinds": "Tipi",
  "settings.sorting.col.on": "Attivo",
  "settings.sorting.col.actions": "Azioni",
  "settings.sorting.alsoApi": "Anche i job via API",
  "settings.sorting.renames": "Rinomina i file da {size} in su",
  "settings.sorting.enable.aria": "Attiva {name}",
  "settings.sorting.moveUp.aria": "Sposta su {name}",
  "settings.sorting.moveDown.aria": "Sposta giù {name}",
  "settings.sorting.edit.aria": "Modifica {name}",
  "settings.sorting.toggleFailed": "Impossibile modificare {name}",
  "settings.sorting.orderFailed": "Impossibile cambiare l’ordine",
  "settings.sorting.everyKind": "Ogni tipo",
  "settings.sorting.everyCategory": "Ogni categoria",
  "settings.sorting.defaultCategory": "Predefinita",
  "settings.sorting.type.tv": "Episodi TV",
  "settings.sorting.type.tv.hint": "Show.S02E05 o una stagione",
  "settings.sorting.type.date": "Episodi con data",
  "settings.sorting.type.date.hint": "Show.2021.03.07",
  "settings.sorting.type.movie": "Film",
  "settings.sorting.type.movie.hint": "Title.2020.1080p",
  "settings.sorting.type.unknown": "Altri nomi",
  "settings.sorting.type.unknown.hint": "Nessuna serie o film trovato",
  "settings.sorting.skip.disabled": "disattivato",
  "settings.sorting.skip.category": "un’altra categoria",
  "settings.sorting.skip.type": "un altro tipo di release",
  "settings.sorting.skip.api": "salta i job aggiunti tramite un’API",
  "settings.sorting.skip.line": "{name}: {reason}",
  "settings.sorting.format.title": "Formato",
  "settings.sorting.format.sub":
    "Un formato è un percorso sotto la cartella della categoria. Un formato che termina con .%ext o %fn rinomina il file più grande e i file che lo accompagnano; ogni altro colloca solo i file nelle sue cartelle. Più episodi in un job (una stagione) vengono nominati uno per uno quando il nome del file contiene %e o %0e. Un nome già usato riceve un numero, nulla viene sovrascritto.",
  "settings.sorting.tokens.aria": "Token di un formato",
  "settings.sorting.col.token": "Token",
  "settings.sorting.col.meaning": "Significa",
  "settings.sorting.token.title":
    "Titolo della serie o del film, con iniziali maiuscole",
  "settings.sorting.token.titleAsWritten": "Titolo come scritto",
  "settings.sorting.token.year": "Anno",
  "settings.sorting.token.decade": "Decennio: 10 o 2010",
  "settings.sorting.token.season": "Stagione: 2 o 02",
  "settings.sorting.token.episode": "Episodio: 5 o 05, più episodi come 5-6",
  "settings.sorting.token.episodeTitle": "Titolo dell’episodio",
  "settings.sorting.token.airDate": "Mese e giorno di messa in onda",
  "settings.sorting.token.resolution": "Risoluzione, ad esempio 1080p",
  "settings.sorting.token.jobName": "Nome del job",
  "settings.sorting.token.fileName": "Nome del file, senza estensione",
  "settings.sorting.token.extension": "Estensione del file",
  "settings.sorting.token.lower": "Minuscolo per il testo al suo interno",
  "settings.sorting.editor.addTitle": "Aggiungi sorter",
  "settings.sorting.editor.editTitle": "Modifica sorter · {name}",
  "settings.sorting.editor.added": "Sorter aggiunto",
  "settings.sorting.editor.saved": "Sorter salvato",
  "settings.sorting.editor.deleted": "{name} eliminato",
  "settings.sorting.editor.deleted.body":
    "I file già ordinati restano dove sono.",
  "settings.sorting.editor.saveFailed": "Impossibile salvare il sorter",
  "settings.sorting.editor.deleteConfirm": "Elimina il sorter",
  "settings.sorting.editor.namePlaceholder": "Serie TV",
  "settings.sorting.editor.format": "Formato",
  "settings.sorting.editor.format.hint":
    "Il percorso sotto la cartella della categoria. Terminarlo con .%ext per rinominare il file più grande; altrimenti i file vengono solo spostati nelle cartelle.",
  "settings.sorting.editor.minSize": "Rinomina i file di almeno (MB)",
  "settings.sorting.editor.minSize.hint":
    "I file più piccoli vengono spostati, mai rinominati",
  "settings.sorting.editor.label": "Etichetta per i file in più parti",
  "settings.sorting.editor.label.hint":
    "Aggiunta al nome di ogni parte, %1 è il suo numero",
  "settings.sorting.editor.kinds": "Tipi di release",
  "settings.sorting.editor.needCategory":
    "Scegliere una categoria, oppure tutte le categorie",
  "settings.sorting.editor.needKind":
    "Scegliere un tipo di release, oppure ogni tipo",
  "settings.sorting.editor.includeApi":
    "Ordina anche i job aggiunti tramite l’API",
  "settings.sorting.editor.includeApi.note":
    "Se disattivato, un job che un’altra app aggiunge tramite l’API SABnzbd o l’API nativa resta com’è. Un job aggiunto qui, dalla cartella monitorata o da un feed viene sempre ordinato quando un sorter è adatto.",
  "settings.sorting.preview.title": "Anteprima",
  "settings.sorting.preview.sub.draft":
    "Mostra il formato in modifica, non i sorter salvati.",
  "settings.sorting.preview.sub":
    "Digitare il nome di un job per vedere il sorter che lo prende e il percorso che ottengono i suoi file. Nulla viene spostato.",
  "settings.sorting.preview.jobName": "Nome del job",
  "settings.sorting.preview.category": "Categoria",
  "settings.sorting.preview.noCategory": "Predefinita (nessuna categoria)",
  "settings.sorting.preview.viaApi": "Il job è stato aggiunto tramite un’API",
  "settings.sorting.preview.readsAs": "Il nome si legge come",
  "settings.sorting.preview.sorter": "Sorter",
  "settings.sorting.preview.beingEdited": "Il formato in modifica",
  "settings.sorting.preview.noneTakes": "Nessuno lo prende",
  "settings.sorting.preview.path": "Percorso nella cartella della categoria",
  "settings.sorting.preview.asIs":
    "Il job viene pubblicato così com’è, in una cartella con il proprio nome.",
  "settings.sorting.preview.renamed":
    "Il file più grande viene rinominato così; i file che lo accompagnano lo seguono.",
  "settings.sorting.preview.moved":
    "I file mantengono i loro nomi e vengono spostati in questa cartella.",
  "settings.sorting.read.title": "“{title}”",
  "settings.sorting.read.season": "stagione {season}",
  "settings.sorting.read.seasonEpisode":
    "stagione {season}, episodio {episodes}",
  "settings.sorting.read.episodeTitle": "titolo dell’episodio “{title}”",
  "settings.importPage.kind.sorter": "Sorter",
  "settings.importReview.count.sorter":
    "{count, plural, one {# sorter} other {# sorter}}",
  "settings.importReview.sort.title": "Ordinamento",
  "settings.importReview.sort.sub":
    "I sorter di SABnzbd diventano sorter qui, nello stesso ordine. Qui un sorter lascia stare i job che un’altra app aggiunge tramite un’API, a meno che non lo si attivi per esso.",
  "settings.importReview.sort.aria": "Sorter nel file",
  "settings.importReview.sort.import.aria": "Importa il sorter {name}",
  "settings.importReview.sort.alreadyHere.fallback": "un sorter",
} satisfies Record<keyof typeof sorting, string>;
