import type { sorting } from "../en/sorting.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSorting = {
  "settings.panes.sorting": "Ordenación",
  "settings.sorting.what": "los clasificadores",
  "settings.sorting.title": "Ordenación",
  "settings.sorting.sub":
    "Coloque y renombre las descargas terminadas de series y películas según un formato, dentro de la carpeta de la categoría. Decide el primer clasificador de la lista que encaje con una tarea. Sin ningún clasificador, las tareas se publican en una carpeta con su propio nombre, tal cual.",
  "settings.sorting.add": "Añadir clasificador",
  "settings.sorting.empty":
    "La ordenación está desactivada. Añada un clasificador como {format} para una categoría.",
  "settings.sorting.table.aria": "Ordenadores, en el orden en que se prueban",
  "settings.sorting.col.order": "Orden",
  "settings.sorting.col.sorter": "Ordenador",
  "settings.sorting.col.categories": "Categorías",
  "settings.sorting.col.kinds": "Tipos",
  "settings.sorting.col.on": "Activo",
  "settings.sorting.col.actions": "Acciones",
  "settings.sorting.alsoApi": "También tareas de la API",
  "settings.sorting.renames": "Renombra archivos de {size} o más",
  "settings.sorting.enable.aria": "Activar {name}",
  "settings.sorting.moveUp.aria": "Subir {name}",
  "settings.sorting.moveDown.aria": "Bajar {name}",
  "settings.sorting.edit.aria": "Editar {name}",
  "settings.sorting.toggleFailed": "No se pudo cambiar {name}",
  "settings.sorting.orderFailed": "No se pudo cambiar el orden",
  "settings.sorting.everyKind": "Todos los tipos",
  "settings.sorting.everyCategory": "Todas las categorías",
  "settings.sorting.defaultCategory": "Predeterminada",
  "settings.sorting.type.tv": "Episodios de series",
  "settings.sorting.type.tv.hint": "Show.S02E05 o una temporada",
  "settings.sorting.type.date": "Episodios con fecha",
  "settings.sorting.type.date.hint": "Show.2021.03.07",
  "settings.sorting.type.movie": "Películas",
  "settings.sorting.type.movie.hint": "Title.2020.1080p",
  "settings.sorting.type.unknown": "Otros nombres",
  "settings.sorting.type.unknown.hint": "No se encontró serie ni película",
  "settings.sorting.skip.disabled": "desactivado",
  "settings.sorting.skip.category": "otra categoría",
  "settings.sorting.skip.type": "otro tipo de lanzamiento",
  "settings.sorting.skip.api": "omite las tareas añadidas mediante una API",
  "settings.sorting.skip.line": "{name}: {reason}",
  "settings.sorting.format.title": "Formato",
  "settings.sorting.format.sub":
    "Un formato es una ruta dentro de la carpeta de la categoría. Un formato que termina en .%ext o %fn renombra el archivo más grande y los archivos que lo acompañan; cualquier otro solo coloca los archivos en sus carpetas. Varios episodios en una tarea (una temporada) se nombran uno a uno cuando el nombre de archivo contiene %e o %0e. Si un nombre ya existe, recibe un número; nunca se sobrescribe nada.",
  "settings.sorting.tokens.aria": "Marcadores de un formato",
  "settings.sorting.col.token": "Marcador",
  "settings.sorting.col.meaning": "Significa",
  "settings.sorting.token.title":
    "Título de la serie o película, en formato de título",
  "settings.sorting.token.titleAsWritten": "Título tal como está escrito",
  "settings.sorting.token.year": "Año",
  "settings.sorting.token.decade": "Década: 10 o 2010",
  "settings.sorting.token.season": "Temporada: 2 o 02",
  "settings.sorting.token.episode": "Episodio: 5 o 05, varios como 5-6",
  "settings.sorting.token.episodeTitle": "Título del episodio",
  "settings.sorting.token.airDate": "Mes y día de emisión",
  "settings.sorting.token.resolution": "Resolución, como 1080p",
  "settings.sorting.token.jobName": "Nombre de la tarea",
  "settings.sorting.token.fileName": "Nombre del archivo, sin su extensión",
  "settings.sorting.token.extension": "Extensión del archivo",
  "settings.sorting.token.lower": "Minúsculas para el texto interior",
  "settings.sorting.editor.addTitle": "Añadir clasificador",
  "settings.sorting.editor.editTitle": "Editar clasificador · {name}",
  "settings.sorting.editor.added": "Ordenador añadido",
  "settings.sorting.editor.saved": "Ordenador guardado",
  "settings.sorting.editor.deleted": "{name} eliminado",
  "settings.sorting.editor.deleted.body":
    "Los archivos que ya se ordenaron se quedan donde están.",
  "settings.sorting.editor.saveFailed": "No se pudo guardar el clasificador",
  "settings.sorting.editor.deleteConfirm": "Eliminar el clasificador",
  "settings.sorting.editor.namePlaceholder": "Series de TV",
  "settings.sorting.editor.format": "Formato",
  "settings.sorting.editor.format.hint":
    "La ruta dentro de la carpeta de la categoría. Termínela en .%ext para renombrar el archivo más grande; de lo contrario, los archivos solo se mueven a las carpetas.",
  "settings.sorting.editor.minSize": "Renombrar archivos de al menos (MB)",
  "settings.sorting.editor.minSize.hint":
    "Los archivos más pequeños se mueven, nunca se renombran",
  "settings.sorting.editor.label": "Etiqueta para archivos de varias partes",
  "settings.sorting.editor.label.hint":
    "Se añade al nombre de cada parte; %1 es su número",
  "settings.sorting.editor.kinds": "Tipos de lanzamiento",
  "settings.sorting.editor.needCategory":
    "Elija una categoría o todas las categorías",
  "settings.sorting.editor.needKind":
    "Elija un tipo de lanzamiento o todos los tipos",
  "settings.sorting.editor.includeApi":
    "Ordenar también las tareas añadidas mediante la API",
  "settings.sorting.editor.includeApi.note":
    "Desactivado, una tarea que otra aplicación añade mediante la API de SABnzbd o la API nativa se deja tal cual. Una tarea añadida aquí, desde la carpeta vigilada o desde un feed, siempre se ordena cuando encaja un clasificador.",
  "settings.sorting.preview.title": "Vista previa",
  "settings.sorting.preview.sub.draft":
    "Muestra el formato que está editando, no los clasificadores guardados.",
  "settings.sorting.preview.sub":
    "Escriba el nombre de una tarea para ver qué clasificador la procesa y la ruta que recibirán sus archivos. No se mueve nada.",
  "settings.sorting.preview.jobName": "Nombre de la tarea",
  "settings.sorting.preview.category": "Categoría",
  "settings.sorting.preview.noCategory": "Predeterminada (sin categoría)",
  "settings.sorting.preview.viaApi": "La tarea se añadió mediante una API",
  "settings.sorting.preview.readsAs": "El nombre se interpreta como",
  "settings.sorting.preview.sorter": "Ordenador",
  "settings.sorting.preview.beingEdited": "El formato que se está editando",
  "settings.sorting.preview.noneTakes": "Ninguno la procesa",
  "settings.sorting.preview.path": "Ruta en la carpeta de la categoría",
  "settings.sorting.preview.asIs":
    "La tarea se publica tal cual, en una carpeta con su propio nombre.",
  "settings.sorting.preview.renamed":
    "El archivo más grande se renombra así; los archivos que lo acompañan lo siguen.",
  "settings.sorting.preview.moved":
    "Los archivos conservan sus nombres y se mueven a esta carpeta.",
  "settings.sorting.read.title": "«{title}»",
  "settings.sorting.read.season": "temporada {season}",
  "settings.sorting.read.seasonEpisode":
    "temporada {season}, episodio {episodes}",
  "settings.sorting.read.episodeTitle": "título del episodio «{title}»",
  "settings.importPage.kind.sorter": "Ordenador",
  "settings.importReview.count.sorter":
    "{count, plural, one {# clasificador} other {# clasificadores}}",
  "settings.importReview.sort.title": "Ordenación",
  "settings.importReview.sort.sub":
    "Los clasificadores de SABnzbd se convierten aquí en clasificadores, en el mismo orden. Aquí un clasificador no toca las tareas que otra aplicación añade mediante una API, a menos que lo active para él.",
  "settings.importReview.sort.aria": "Ordenadores del archivo",
  "settings.importReview.sort.import.aria": "Importar clasificador {name}",
  "settings.importReview.sort.alreadyHere.fallback": "un clasificador",
} satisfies Record<keyof typeof sorting, string>;
