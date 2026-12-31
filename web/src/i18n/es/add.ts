import type { add } from "../en/add.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esAdd = {
  "add.toast.added":
    "{count, plural, one {Se añadió # descarga} other {Se añadieron # descargas}} a la cola{paused, select, yes {, en pausa} other {}}{refused, plural, =0 {} one {; se rechazó # NZB dentro de archivos por estar duplicado} other {; se rechazaron # NZB dentro de archivos por estar duplicados}}.",
  "add.priority.force": "Forzar",
  "add.priority.high": "Alta",
  "add.priority.normal": "Normal",
  "add.priority.low": "Baja",
  "add.pp.downloadOnly": "Solo descargar",
  "add.pp.repairOnly": "Solo reparar",
  "add.pp.repairExtract": "Reparar y extraer",
  "add.pp.repairExtractDelete":
    "Reparar, extraer y eliminar archivos comprimidos",
  "add.ppWords.downloadOnly": "solo descargar",
  "add.ppWords.repair": "reparar",
  "add.ppWords.repairExtract": "reparar, extraer",
  "add.ppWords.repairExtractDelete": "reparar, extraer, eliminar",
  "add.dup.alreadyDownloaded": "Ya descargado {when}",
  "add.dup.alreadyQueued": "Ya está en la cola",
  "add.dup.byHash": "por hash del NZB",
  "add.dup.byName": "por nombre",
  "add.dup.whenToday": "hoy a las {time}",
  "add.dup.whenOn": "el {date}",
  "add.dup.matchesHistory":
    "{name} coincide con una tarea completada {when} {how}.",
  "add.dup.matchesQueue":
    "{name} coincide con {job}, que está en la cola ({how}).",
  "add.smart.action.refuse":
    "añadido como de costumbre, porque solo se rechazan las copias exactas",
  "add.smart.action.allow": "añadido, con una nota que nombra el original",
  "add.smart.action.pause": "añadido en pausa hasta que usted decida",
  "add.smart.action.fail": "no se descarga: añadido como fallido",
  "add.smart.action.backup": "añadido en pausa; se inicia si el original falla",
  "add.smart.inHistory": "en el historial",
  "add.smart.inQueue": "en la cola",
  "add.smart.note":
    "Mismo lanzamiento ({detail}) que {job} ({where}). Será {action}.",
  "add.dialog.tooMany":
    "Una solicitud admite como máximo {max} archivos y URL; caben {room} más.",
  "add.dialog.urlEmpty":
    "Introduzca un enlace por línea: una URL http o https o un enlace magnet",
  "add.dialog.urlBad": "No es una URL ni un enlace magnet: {url}",
  "add.dialog.descriptionEmpty":
    "Añada archivos y enlaces de cualquier protocolo: Usenet, BitTorrent, web, archivos remotos o debrid",
  "add.dialog.checking": "Buscando duplicados…",
  "add.dialog.ready":
    "{count, plural, one {# archivo} other {# archivos}} listos · {size}",
  "add.dialog.categoryDefaultWith": "Predeterminado de la categoría: {level}",
  "add.dialog.categoryDefault": "Predeterminado de la categoría",
  "add.dialog.title": "Añadir descarga",
  "add.kind.unsupportedNote":
    "Las descargas de {kinds} aún no se admiten. Quítelas para añadir el resto.",
  "add.kind.notSupported": "Aún no admitido",
  "add.kind.remote": "Archivo remoto",
  "add.kind.viaDebrid": "{kind} mediante debrid",
  "add.row.debrid": "Enviar a un servicio debrid",
  "add.row.debrid.hint":
    "Un servicio debrid obtiene el enlace, el torrent o el enlace magnet por su lado, y Gonzo descarga el resultado desde allí.",
  "add.row.sequential": "Descargar en orden",
  "add.row.sequential.hint":
    "Obtiene las piezas en orden, para poder reproducir un vídeo mientras se descarga. Puede ser más lento.",
  "add.form.debrid": "Cuenta debrid",
  "add.form.debrid.byCategory": "Según la categoría",
  "add.form.debrid.hint":
    "La cuenta que obtiene lo que se envía a debrid. Los torrents de una categoría que los envía a una cuenta van allí sin preguntar.",
  "add.kind.http": "Archivo web",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Un enlace a un archivo que no es un NZB, como un archivo comprimido, una imagen de disco o un vídeo, empieza como archivo web. Cámbialo en su fila si no es correcto.",
  "add.row.webFile": "Descargar como archivo web",
  "add.row.webFile.hint": "Descarga el enlace tal cual, sin leerlo como NZB.",
  "add.row.checksumFor.aria": "Suma de comprobación de {name}",
  "add.row.checksum.placeholder": "Suma de comprobación, opcional (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB desde URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Añadir en pausa",
  "add.dialog.addCount":
    "{count, plural, one {Añadir # descarga} other {Añadir # descargas}}",
  "add.dialog.couldNotAdd": "No se pudieron añadir las descargas",
  "add.dropzone.browse": "examinar",
  "add.dropzone.files.aria": "Archivos de descarga",
  "add.url.label": "URL y enlaces magnet",
  "add.url.hint":
    "Un enlace por línea: un enlace web, un enlace magnet, la dirección de un archivo .torrent o una ruta remota. Un torrent se compara con sus trabajos por info hash y un enlace web o remoto por dirección; un enlace NZB solo por nombre, porque se obtiene al añadir el trabajo.",
  "add.url.add": "Añadir URL",
  "add.paste.name.placeholder": "pegado",
  "add.list.aria": "Archivos por añadir",
  "add.row.couldNotCheck": "No se pudo comprobar: {error}",
  "add.row.healthErrorAdd": "{error}. Aun así puede añadirlo.",
  "add.row.fetchedWhenAdded": "se descarga al añadir",
  "add.row.entries":
    "{count, plural, one {# NZB, una tarea cada uno} other {# NZB, una tarea cada uno}}",
  "add.row.checking": "comprobando…",
  "add.row.categoryGuess": "categoría estimada: {category}",
  "add.row.noGuess": "sin categoría estimada",
  "add.row.categoryFor.aria": "Categoría de {name}",
  "add.row.categorySame": "La misma ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Prioridad de {name}",
  "add.row.priorityDefault": "Predeterminada",
  "add.row.entriesIn.aria": "NZB en {name}",
  "add.row.entryDuplicate": "duplicado de una tarea de la cola o del historial",
  "add.row.remove.aria": "Quitar el archivo {name}",
  "add.badge.checking": "Comprobando",
  "add.badge.notNzb": "No es un NZB",
  "add.badge.addingAgain": "Se añade de nuevo",
  "add.badge.repeated": "Repetido en esta lista",
  "add.badge.health": "Estado {pct}",
  "add.badge.valid": "NZB válido",
  "add.dups.title": "{count, plural, one {# duplicado} other {# duplicados}}",
  "add.dups.addAnyway": "Añadir de todos modos",
  "add.dups.twice": "{name} está dos veces en esta lista.",
  "add.dups.skippedOne": "Se omitirá a menos que lo añada de todos modos.",
  "add.dups.skippedMany": "Se omitirán a menos que los añada de todos modos.",
  "add.forced.title":
    "{count, plural, one {Se añadirá # duplicado} other {Se añadirán # duplicados}}",
  "add.forced.skip": "Omitir",
  "add.forced.body": "Se añaden aunque ya exista la misma descarga.",
  "add.form.category": "Categoría",
  "add.form.categoryAuto": "Automática según el nombre",
  "add.form.categoryHint": "Auto usa la estimación de cada archivo",
  "add.form.postProcessing": "Posprocesamiento",
  "add.form.priority": "Prioridad",
  "add.form.password": "Contraseña del archivo comprimido",
  "add.form.password.placeholder": "Vacío usa la contraseña que lleve el NZB",
  "add.form.password.hint":
    "También se lee de una etiqueta {tag} en el nombre del archivo",
  "add.advanced.title": "Avanzado",
  "add.advanced.meta": "{count, plural, one {# opción} other {# opciones}}",
  "add.advanced.rename": "Renombrar tarea",
  "add.advanced.renameMany":
    "El cambio de nombre se aplica cuando se añade una sola descarga",
  "add.advanced.renameOne": "Déjelo vacío para usar el nombre del archivo",
  "add.advanced.outputDir": "Carpeta de salida personalizada",
  "add.advanced.outputDir.placeholder": "La carpeta de la categoría",
  "add.advanced.outputDirUnder":
    "Dentro de {dir}; se aplica a todos los archivos",
  "add.advanced.outputDirUnderComplete":
    "Dentro de la carpeta de completados; se aplica a todos los archivos",
  "add.advanced.startPaused": "Iniciar en pausa",
  "add.advanced.startPaused.hint":
    "Las tareas esperan en la cola hasta que las reanude",
  "add.tabs.links": "Lista de enlaces",
  "add.links.label": "Enlaces",
  "add.links.hint":
    "Un enlace http o https por línea, hasta {max}. Se omiten las líneas en blanco y las que empiezan por #. Cada enlace se convierte en su propia tarea, con las opciones de abajo para todas.",
  "add.links.file": "Elegir un archivo .txt",
  "add.links.file.aria": "Archivo de texto con enlaces",
  "add.links.fileTooLarge":
    "Ese archivo es demasiado grande para una lista de enlaces.",
  "add.links.fileUnreadable": "No se pudo leer el archivo.",
  "add.links.count": "{count, plural, one {# enlace} other {# enlaces}}",
  "add.links.tooMany":
    "{count} enlaces; una lista admite como máximo {max}. Divídala en dos.",
  "add.links.description.empty": "Pegue enlaces o elija un archivo .txt",
  "add.links.description.ready":
    "{count, plural, one {# enlace listo} other {# enlaces listos}}",
  "add.links.description.working":
    "Descargando y comprobando {count, plural, one {# enlace} other {# enlaces}}…",
  "add.links.description.done": "{added} añadidos, {skipped} omitidos",
  "add.links.addCount":
    "{count, plural, one {Añadir # enlace} other {Añadir # enlaces}}",
  "add.links.adding": "Añadiendo…",
  "add.links.back": "Volver a la lista",
  "add.links.done": "Listo",
  "add.links.result.aria": "Resultado por enlace",
  "add.links.summary":
    "{added, plural, =0 {No se añadió nada} one {Se añadió # tarea} other {Se añadieron # tareas}}; {skipped, plural, =0 {ninguna línea omitida} one {# línea omitida} other {# líneas omitidas}} ({duplicates} duplicadas, {invalid} no válidas, {unsupported} aún no admitidas).",
  "add.links.status.added": "Añadido",
  "add.links.status.duplicate": "Omitido, duplicado",
  "add.links.status.duplicateAdded": "Añadido, duplicado",
  "add.links.status.invalid": "No válido",
  "add.links.status.unsupported": "Aún no admitido",
  "add.links.unsupportedHint":
    "Los enlaces magnet y los archivos torrent necesitan el descargador de torrents o una cuenta debrid que los acepte.",
  "add.links.dup.repeat": "El mismo enlace que una línea anterior",
  "add.links.dup.refuse": "Omitido: copia de {name}",
  "add.links.dup.allow": "Añadido de todos modos: copia de {name}",
  "add.links.dup.pause": "Añadido en pausa: copia de {name}",
  "add.links.dup.fail": "Añadido como fallido: copia de {name}",
  "add.links.dup.backup": "Añadido como copia de respaldo de {name}",
  "add.share.title": "Compartido con Gonzo",
  "add.share.body":
    "No se añade nada hasta que lo confirme aquí. Compruebe primero lo que se compartió.",
  "add.share.unsupported":
    "{count, plural, one {Se omitió # elemento compartido} other {Se omitieron # elementos compartidos}}: Gonzo acepta archivos NZB y torrent y enlaces http, https o magnet.",
  "add.share.empty":
    "No se pudo añadir nada de lo compartido: Gonzo acepta archivos NZB y torrent y enlaces http, https o magnet.",
  "add.files.loadingFile": "Leyendo la lista de archivos…",
  "add.files.loadingMagnet":
    "Esperando la lista de archivos del enjambre. Puede tardar hasta 3 minutos.",
  "add.files.descriptionWaiting":
    "Esperando la lista de archivos de un torrent…",
  "add.files.skip": "Añadir sin elegir archivos",
  "add.files.skipped":
    "Sin elección de archivos: se toman todos, salvo los que dejan fuera las reglas de extensiones no deseadas.",
  "add.files.held":
    "La red de torrents está caída ({reason}), así que la lista de archivos no se puede obtener ahora.",
  "add.files.timeout":
    "No llegó a tiempo ninguna lista de archivos del enjambre.",
  "add.files.failed": "No se pudo leer la lista de archivos: {error}",
  "add.files.fallback":
    "Al añadir se toman todos los archivos, salvo los que dejan fuera las reglas de extensiones no deseadas.",
  "add.files.retry": "Reintentar",
  "add.files.selectAll": "Seleccionar todo",
  "add.files.selectNone": "No seleccionar nada",
  "add.files.summary":
    "{selected} de {total, plural, one {# archivo} other {# archivos}} seleccionados · {selectedSize} de {totalSize}",
  "add.files.none": "Selecciona al menos un archivo para añadir este torrent.",
  "add.files.unwanted.block":
    "{count, plural, one {# archivo está deseleccionado} other {# archivos están deseleccionados}} porque la extensión está en la lista de bloqueo ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# archivo está deseleccionado} other {# archivos están deseleccionados}} porque la extensión no está en la lista de permitidos ({extensions}): {names}",
  "add.files.show": "Mostrar {name}",
  "add.files.hide": "Ocultar {name}",
  "add.files.select.aria": "Seleccionar {name}",
  "add.files.tree.aria": "Archivos de {name}",
  "add.dup.byInfoHash": "por info hash",
  "add.dup.byUrl": "por dirección",
  "add.badge.ready": "Listo",
  "add.zone.title": "Suelta archivos o pega lo que sea",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · enlaces ftp, sftp, webdav y s3 · hasta {count} elementos",
  "add.zone.placeholder": "Pega enlaces, magnets o un NZB, un enlace por línea",
  "add.modes.aria": "Otras formas de añadir",
  "add.row.routeFor.aria": "Ruta de {name}",
  "add.row.route": "Ruta: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, si está en caché",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, aunque no esté en caché",
  "add.route.refuse": "Rechazar",
  "add.route.debrid": "Debrid",
  "add.route.http": "Descarga web",
  "add.route.remote": "Origen remoto",
  "add.routeCached.cached": "en caché",
  "add.routeCached.not_cached": "no está en caché",
  "add.routeCached.unknown": "caché desconocida",
  "add.routeReason.available": "Abierta",
  "add.routeReason.own_servers": "Tus propios servidores de noticias",
  "add.routeReason.direct": "Se descarga directamente",
  "add.routeReason.torbox_fallback":
    "Se usa cuando a tus servidores les faltan artículos",
  "add.routeReason.torbox_always": "Siempre se usa para esta categoría",
  "add.routeReason.no_debrid_account":
    "No hay ninguna cuenta debrid configurada",
  "add.routeReason.cached": "El servicio lo tiene en caché",
  "add.routeReason.not_cached": "El servicio no lo tiene en caché",
  "add.routeReason.no_check": "El servicio no puede comprobar su caché",
  "add.routeReason.no_hash":
    "El torrent no tiene hash de información para comprobar",
  "add.routeReason.check_failed": "La comprobación de la caché no respondió",
  "add.routeReason.already_cached": "Ya está en caché en el servicio",
  "add.routeReason.torrent_path_down":
    "La ruta de red de los torrents está caída",
  "add.routeReason.torrent_unavailable":
    "No hay ningún descargador de torrents configurado",
  "add.routeReason.rule_direct":
    "Enviado directamente al servicio por la regla {rule}",
  "add.routeReason.rule": "Elegida por la regla {rule}",
  "add.routeReason.refuse": "Esta lista termina rechazando el torrent",
  "add.routeReason.list_used_up": "Se agotaron todos los pasos de la lista",
} satisfies Record<keyof typeof add, string>;
