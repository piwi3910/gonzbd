import type { history } from "../en/history.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Reintente la descarga o añada el enlace de nuevo.",
  "history.details.cannotRerunBody.remote":
    "{text} Reintente la descarga o añada el archivo de nuevo.",
  "history.details.cannotRerunBody.torrent":
    "{text} Reintente la descarga o añada el torrent de nuevo.",
  "history.details.droppedMirrors": "Réplicas descartadas",
  "history.details.retryHint.debrid":
    "Al reintentar se vuelven a pedir los archivos al servicio y se continúa con lo que hay en el disco. ",
  "history.details.retryHint.http":
    "Al reintentar se vuelve a descargar el archivo desde su dirección y se continúa con lo que hay en el disco si el servidor permite reanudar. ",
  "history.details.retryHint.remote":
    "Al reintentar se vuelven a copiar los archivos desde el origen y se continúa con lo que hay en el disco. ",
  "history.details.retryHint.torrent":
    "Al reintentar se vuelve a unir al enjambre y continúa con las piezas que siguen verificadas en el disco. ",
  "history.details.seeding": "Siembra",
  "history.details.servedBy": "Descargado de",
  "history.details.uploaded": "Subido",
  "history.failure.articles_missing":
    "Faltan artículos en todos los servidores",
  "history.failure.failed.debrid": "Falló la descarga por debrid",
  "history.failure.failed.http": "Falló la descarga web",
  "history.failure.failed.remote": "Falló la transferencia remota",
  "history.failure.failed.torrent": "Falló la descarga del torrent",
  "history.failure.fetch_failed.source": "No se pudo conectar con el origen",
  "history.failure.fetch_failed.torrent": "No se pudo obtener el torrent",
  "history.failure.repair_insufficient": "Datos de reparación insuficientes",
  "history.failure.password_required": "Se necesita contraseña",
  "history.failure.encrypted_no_password": "Ninguna contraseña abre el archivo",
  "history.failure.unwanted_extension": "Archivo no deseado",
  "history.failure.no_space": "Sin espacio en disco",
  "history.failure.fetch_failed": "No se pudo obtener el NZB",
  "history.failure.verify_failed": "Falló la verificación",
  "history.failure.extract_failed": "Falló la extracción",
  "history.failure.publish_failed": "No se pudo publicar el resultado",
  "history.failure.interrupted": "Interrumpida",
  "history.failure.past_retention":
    "Más antigua de lo que conserva cualquier servidor",
  "history.failure.failed": "Fallida",
  "history.data.loadError": "No se pudo cargar el historial",
  "history.failure.verify_failed.http": "La suma de verificación no coincide",
  "history.failure.verify_failed.torrent":
    "Las piezas no pasaron la comprobación",
  "history.model.finished.today": "Hoy {time}",
  "history.model.finished.yesterday": "Ayer {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Conectar con el origen",
  "history.model.stage.fetchTorrent": "Obtener torrent",
  "history.model.stage.verifyChecksum": "Suma de verificación",
  "history.model.stage.verifyTorrent": "Comprobar piezas",
  "history.model.took.hm": "{h} h {m} min",
  "history.model.took.ms": "{m} min {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} de {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Obtener NZB",
  "history.model.stage.download": "Descarga",
  "history.model.stage.verify": "Verificar",
  "history.model.stage.repair": "Reparar",
  "history.model.stage.extract": "Extraer",
  "history.model.stage.publish": "Publicar",
  "history.model.outcome.completed": "Completada",
  "history.model.outcome.repaired": "Reparada",
  "history.model.outcome.failed": "Fallida",
  "history.model.outcome.cancelled": "Cancelada",
  "history.model.outputKept": "archivos conservados en incompletos",
  "history.retention.days": "{count, plural, one {# día} other {# días}}",
  "history.retention.year": "1 año",
  "history.retention.forever": "Para siempre",
  "history.retention.never": "Nunca",
  "history.retention.saved": "Retención guardada.",
  "history.retention.enterWhole": "Introduzca un número entero, 0 o más.",
  "history.retention.title": "Retención",
  "history.retention.description":
    "Se eliminan las filas del historial; los archivos en disco no.",
  "history.retention.keepFor": "Conservar el historial durante",
  "history.retention.keepFor.hint":
    "Las filas más antiguas se depuran cada noche",
  "history.retention.keepAtMost": "Conservar como máximo",
  "history.retention.keepAtMost.hint":
    "Se aplica el primer límite que se alcance; 0 conserva todas las filas",
  "history.retention.maxRows.aria": "Máximo de filas",
  "history.retention.archiveAfter": "Archivar después de",
  "history.retention.archiveAfter.hint":
    "Las tareas terminadas pasan a la vista de archivo y salen del historial de la API de SABnzbd",
  "history.retention.keepDeleted":
    "Conservar en el archivo las tareas eliminadas",
  "history.retention.keepDeleted.hint":
    "Activado: una eliminación mediante la API de SABnzbd mueve las tareas terminadas al archivo. Desactivado: las elimina definitivamente",
  "history.retention.keepFailed":
    "Conservar las tareas fallidas hasta que se gestionen",
  "history.details.rerunStarted":
    "El posprocesamiento se ha iniciado de nuevo con los archivos descargados. Siga su avance en Descargas.",
  "history.details.stageAttempt": "{stage} · intento {attempt} de {total}",
  "history.details.tookDownload": "{time} de descarga",
  "history.details.tookPostprocess": "{time} de posprocesamiento",
  "history.details.jobId": "ID de la tarea",
  "history.details.stage": "Fase",
  "history.details.downloaded": "Descargado",
  "history.details.keptFiles": "Archivos conservados",
  "history.details.keptCount":
    "{count, plural, one {# archivo} other {# archivos}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# archivo} other {# archivos}} · {size} o más",
  "history.details.size": "Tamaño",
  "history.details.took": "Duración",
  "history.details.cost": "Coste",
  "history.details.added": "Añadida",
  "history.details.finished": "Terminada",
  "history.details.archive": "Archivo",
  "history.details.inArchive": "En el archivo",
  "history.details.output": "Resultado",
  "history.details.addedBy": "Añadida por",
  "history.details.addedByStatus": "{app} · estado {status}",
  "history.details.failedAt": "Falló en {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Eliminar archivos",
  "history.details.markCompleted": "Marcar como completada",
  "history.details.retryPostprocess": "Reintentar posprocesamiento",
  "history.details.retryDownload": "Reintentar descarga",
  "history.details.removeFromHistory": "Quitar del historial",
  "history.details.noExplanation":
    "No se registró ninguna explicación para esta tarea.",
  "history.details.shortBlocks":
    "A par2 aún le faltan {count, plural, one {# bloque} other {# bloques}}.",
  "history.details.markedTitle": "Marcada como completada manualmente",
  "history.details.markedBody":
    "Esta tarea falló y se marcó como completada. Sus archivos se dejaron donde están y no se anunció ninguna finalización.",
  "history.details.notImportedTitle": "No importada",
  "history.details.notImportedBody":
    "Esta descarga terminó y su carpeta sigue en su sitio: ninguna aplicación la recogió. Compruebe que la aplicación que la añadió puede leer {path}. Si no necesita los archivos, use Eliminar archivos más abajo; Gonzo nunca los elimina por sí mismo.",
  "history.details.cannotRerun":
    "No se puede ejecutar de nuevo el posprocesamiento",
  "history.details.cannotRerunBody":
    "{text} Reintente la descarga o añada el NZB de nuevo.",
  "history.details.missingByServer": "Faltantes por servidor",
  "history.details.missingPercent": "{percent} % faltante",
  "history.details.whatNext": "Qué ocurre a continuación",
  "history.details.appSeesFailure":
    "{app} ve el fallo en su próxima consulta y puede buscar otra versión. ",
  "history.details.retryReuses":
    "Al reintentar aquí se reutilizan los {size} ya descargados.",
  "history.details.retryQueues":
    "Al reintentar aquí la tarea vuelve a la cola; se reutilizan los archivos conservados de la ejecución fallida.",
  "history.details.stageLogs": "Registros de las fases",
  "history.details.noPostprocess":
    "No se ejecutó posprocesamiento para esta tarea.",
  "history.details.stageSummary": "{stage}, intento {attempt}: {result}",
  "history.details.stageOk": "correcto",
  "history.details.stageFailed": "fallido",
  "history.details.stageUnfinished": "sin terminar",
  "history.details.stageOutcome": "Resultado: {outcome}",
  "history.details.logAria": "Registro de {stage}, intento {attempt}",
  "history.details.noOutput": "(sin salida)",
  "history.details.stateChanges": "Cambios de estado",
  "history.details.start": "inicio",
  "history.page.tab.all": "Todas",
  "history.page.col.outcome": "Resultado",
  "history.page.col.size": "Tamaño",
  "history.page.col.finished": "Terminada",
  "history.page.col.took": "Duración",
  "history.page.col.output": "Salida",
  "history.page.col.actions": "Acciones",
  "history.page.retryPartial":
    "{failed} de {total} {total, plural, one {tarea no se reintentó} other {tareas no se reintentaron}}",
  "history.page.retried":
    "{count, plural, one {# tarea} other {# tareas}} de nuevo en la cola",
  "history.page.retriedBody": "Siga su avance en Descargas.",
  "history.page.retryError": "No se pudo reintentar",
  "history.page.markPartial":
    "{failed} de {total} {total, plural, one {tarea no se marcó} other {tareas no se marcaron}}",
  "history.page.marked":
    "{count, plural, one {# tarea marcada} other {# tareas marcadas}} como completadas",
  "history.page.markedBody":
    "Los archivos se dejaron donde están. No se anunció ninguna finalización.",
  "history.page.markError": "No se pudo marcar como completada",
  "history.page.movePartial":
    "{failed} de {total} {total, plural, one {tarea no se movió} other {tareas no se movieron}}",
  "history.page.movedToArchive":
    "{count, plural, one {# tarea movida} other {# tareas movidas}} al archivo",
  "history.page.movedBack":
    "{count, plural, one {# tarea devuelta} other {# tareas devueltas}} al historial",
  "history.page.moveError": "No se pudo mover",
  "history.page.removed":
    "{count, plural, one {# tarea quitada} other {# tareas quitadas}} {source, select, archive {del archivo} other {del historial}}",
  "history.page.removeKept":
    "{count} conservadas porque no se pudieron eliminar sus archivos: {error}",
  "history.page.removeFilesDeleted":
    "Archivos eliminados de {count, plural, one {# tarea} other {# tareas}}.",
  "history.page.removeFilesKept": "Los archivos en disco no se tocaron.",
  "history.page.removeError": "No se pudo quitar",
  "history.page.askRemoveOne":
    "¿Quitar esta tarea {source, select, archive {del archivo} other {del historial}}?",
  "history.page.askRemoveMany":
    "¿Quitar {count} tareas {source, select, archive {del archivo} other {del historial}}?",
  "history.page.askRemoveManyText":
    "Se quitarán {count} tareas {source, select, archive {del archivo} other {del historial}}.",
  "history.page.clearFailedTitle":
    "¿Quitar del historial {count, plural, one {# tarea fallida} other {# tareas fallidas}}?",
  "history.page.clearFailedText":
    "Se quitan del historial todas las tareas fallidas de {range}.",
  "history.page.clearFailedTextFiltered":
    "Se quitan del historial todas las tareas fallidas de {range} que coinciden con la búsqueda y la categoría.",
  "history.page.clearFailedTextProtocol":
    "Se quitan del historial todas las tareas fallidas de {range} del protocolo elegido que coinciden con la búsqueda y la categoría, si las hay.",
  "history.page.pathCopied": "Ruta de salida copiada",
  "history.page.pathCopyFailed": "No se pudo copiar la ruta",
  "history.page.menu.openDetails": "Abrir detalles",
  "history.page.menu.retryDownload": "Reintentar descarga",
  "history.page.menu.markCompleted": "Marcar como completada…",
  "history.page.menu.moveBack": "Devolver al historial",
  "history.page.menu.moveToArchive": "Mover al archivo",
  "history.page.menu.copyPath": "Copiar ruta de salida",
  "history.page.menu.removeFromHistory": "Quitar del historial…",
  "history.page.menu.deleteAndRemove": "Eliminar archivos y quitar…",
  "history.page.allCategories": "Todas las categorías",
  "history.page.import.aria": "Estado de importación",
  "history.page.import.any": "Cualquier salida",
  "history.page.import.notImported": "No importada",
  "history.page.notImportedBadge": "No importada · {size}",
  "history.page.notImportedHint":
    "Ninguna aplicación recogió esta descarga; su salida sigue en {path}",
  "history.page.anyReason": "Cualquier motivo de fallo",
  "history.page.eyebrow": "Cliente de descargas",
  "history.page.title": "Historial",
  "history.page.subArchive":
    "{count, plural, one {# tarea archivada} other {# tareas archivadas}} · fuera del historial de la API de SABnzbd · las salidas permanecen en disco",
  "history.page.subHistory":
    "{count, plural, one {# tarea} other {# tareas}} en {range} · las salidas permanecen en disco al quitar el historial",
  "history.page.loading": "Cargando el historial…",
  "history.page.view.aria": "Vista",
  "history.page.view.archive": "Archivo",
  "history.page.exportCsv": "Exportar CSV",
  "history.page.clearFailed": "Borrar fallidas",
  "history.page.archiveOffTitle":
    "El archivado de tareas eliminadas está desactivado",
  "history.page.archiveOffBody":
    "Una eliminación mediante la API de SABnzbd quita las tareas definitivamente.",
  "history.page.archiveOffNoAge":
    " Tampoco hay una antigüedad de archivo definida, así que solo se archivan las tareas que mueva aquí manualmente.",
  "history.page.archiveOffAge":
    " Solo llegan al archivo las tareas con más de {days, plural, one {# día} other {# días}} o movidas aquí manualmente.",
  "history.page.loadError": "No se pudo cargar el historial",
  "history.page.success": "{rate} % de éxito",
  "history.page.noFinished": "aún no hay descargas terminadas",
  "history.page.vsPrevious":
    "frente a {days, plural, one {# día} other {# días}} anteriores",
  "history.page.inRange": "en este intervalo",
  "history.page.median": "Mediana hasta terminar",
  "history.page.medianSub": "descarga {download} · posprocesamiento {post}",
  "history.page.noCompleted": "sin tareas completadas",
  "history.page.delivered": "Datos entregados",
  "history.page.perDay": "{size} al día",
  "history.page.completedJobs": "tareas completadas",
  "history.page.emptyArchiveTitle": "El archivo está vacío",
  "history.page.emptyTitle": "Aún no ha terminado nada",
  "history.page.emptyArchiveBody":
    "Las tareas terminadas más antiguas que la antigüedad de archivo pasan aquí. Defina la antigüedad en Archivar después de, o mueva una tarea manualmente.",
  "history.page.emptyBody":
    "Las descargas terminadas, los fallos y las cancelaciones aparecen aquí.",
  "history.page.archivedJobs": "Tareas archivadas",
  "history.page.finishedJobs": "Tareas terminadas",
  "history.page.searchArchive": "Buscar en el archivo",
  "history.page.searchHistory": "Buscar en el historial",
  "history.page.category.aria": "Categoría",
  "history.page.failureReason.aria": "Motivo del fallo",
  "history.page.bulk.aria": "Acciones para las tareas seleccionadas",
  "history.page.selected": "{count} seleccionadas",
  "history.page.onlyFailedRetry":
    "Solo se pueden reintentar las tareas fallidas",
  "history.page.retryCount": "Reintentar {count}",
  "history.page.onlyFailedMark":
    "Solo se pueden marcar como completadas las tareas fallidas",
  "history.page.markCount": "Marcar completadas {count}",
  "history.page.mark": "Marcar completadas",
  "history.page.removeFromArchive": "Quitar del archivo",
  "history.page.removeFromHistory": "Quitar del historial",
  "history.page.deleteFiles": "Eliminar archivos",
  "history.page.noMatch": "Ninguna tarea terminada coincide con estos filtros.",
  "history.page.nothingArchived": "No hay nada archivado.",
  "history.page.nothingInRange": "No terminó nada en este intervalo de fechas.",
  "history.page.selectAll": "Seleccionar todas las mostradas",
  "history.page.select": "Seleccionar {name}",
  "history.page.markedByHand": "marcada como completada manualmente",
  "history.page.notified": "{app} notificada",
  "history.page.retryRow": "Reintentar {name}",
  "history.page.copyPathRow": "Copiar ruta de salida de {name}",
  "history.page.moreActions": "Más acciones para {name}",
  "history.page.keep": "Conservar",
  "history.page.deleteAndRemove": "Eliminar archivos y quitar",
  "history.page.alsoDelete": "Eliminar también los archivos en disco",
  "history.page.alsoDelete.hint":
    "La salida publicada de la tarea y su carpeta de incompletos. No se toca nada más.",
  "history.page.markTitleOne": "¿Marcar esta tarea fallida como completada?",
  "history.page.markTitleMany":
    "¿Marcar {count} tareas fallidas como completadas?",
  "history.page.keepFailed": "Conservar como fallida",
  "history.page.markJobs": "{count} tareas",
  "history.page.markBody":
    "La tarea se informa como completada a la aplicación que la añadió. Sus archivos se quedan donde están y no se mueve ni se elimina nada. No se ejecuta ninguna notificación de finalización ni acción de integración, porque la descarga no terminó. El cambio queda registrado en el registro de auditoría.",
  "history.page.range.today": "hoy",
  "history.page.range.lastDays": "los últimos {days} días",
  "history.page.range.span": "{from} a {to}",
} satisfies Record<keyof typeof history, string>;
