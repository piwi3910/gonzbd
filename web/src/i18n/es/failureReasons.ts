import type { failureReasons } from "../en/failureReasons.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esFailureReasons = {
  "history.reason.intake.fetch_failed":
    "No se pudo obtener el NZB desde su URL.",
  "history.reason.intake.nzb_invalid":
    "El NZB no es válido o usa algo que gonzbd no admite.",
  "history.reason.intake.nzb_empty": "El NZB no lista ningún archivo.",
  "history.reason.intake.nzb_too_large": "El NZB supera el límite de tamaño.",
  "history.reason.intake.duplicate":
    "Ya existe una descarga con el mismo contenido o nombre: {original}.",
  "history.reason.download.articles_missing":
    "Faltan {missing} de {total} artículos en todos los servidores y ningún dato de recuperación los cubre.",
  "history.reason.download.health_check":
    "La comprobación del estado previa a la descarga encontró solo cerca del {percent} % de los artículos en los servidores.",
  "history.reason.download.cannot_complete":
    "Faltan {missing} de {total} artículos en todos los servidores, por lo que la tarea no puede completarse y se detuvo antes de tiempo.",
  "history.reason.download.nzb_gaps":
    "Al NZB le faltan artículos o hay archivos más cortos de lo declarado, así que el resultado tendría huecos.",
  "history.reason.download.past_retention":
    "La versión es más antigua que la retención de cualquier servidor.",
  "history.reason.download.server_auth":
    "Un servidor rechazó el inicio de sesión y no se pudieron obtener artículos: {servers}.",
  "history.reason.download.servers_unavailable":
    "Algunos servidores eran inaccesibles y no se pudieron obtener artículos: {servers}.",
  "history.reason.download.disk_full":
    "El disco está lleno o no se puede escribir durante la descarga.",
  "history.reason.download.failed": "La descarga se detuvo con un error.",
  "history.reason.download.checksum_mismatch":
    "El archivo descargado no coincide con su suma de comprobación, así que no se publicó nada.",
  "history.reason.verify.failed":
    "Falló la verificación de los archivos descargados.",
  "history.reason.repair.insufficient":
    "{bad} bloques están dañados o faltan, pero solo existen {available} bloques de recuperación.",
  "history.reason.repair.failed": "Falló la reparación con PAR2.",
  "history.reason.repair.par2_invalid":
    "Los archivos PAR2 no son válidos, por lo que no se pueden verificar ni reparar los archivos.",
  "history.reason.unpack.password_wrong":
    "La contraseña del archivo comprimido es incorrecta.",
  "history.reason.unpack.password_missing":
    "El archivo comprimido necesita una contraseña.",
  "history.reason.unpack.encrypted":
    "El archivo comprimido está cifrado y ninguna contraseña conocida lo abre.",
  "history.reason.unpack.crc":
    "El archivo comprimido está dañado (error de suma de comprobación).",
  "history.reason.unpack.volume_missing":
    "Falta un volumen del archivo comprimido: {name}.",
  "history.reason.unpack.unsupported":
    "El formato o método del archivo comprimido no es compatible.",
  "history.reason.unpack.limit":
    "El archivo comprimido supera los límites de extracción permitidos.",
  "history.reason.unpack.no_files":
    "Los archivos comprimidos no contienen ningún archivo.",
  "history.reason.unpack.disk_full":
    "El disco está lleno o no se puede escribir durante la extracción.",
  "history.reason.unpack.unwanted_extension":
    "Se encontró un archivo con una extensión no deseada.",
  "history.reason.unpack.failed": "Falló la extracción.",
  "history.reason.publish.nothing": "No hay nada que publicar.",
  "history.reason.publish.plugin_refused":
    "Un plugin rechazó la tarea antes de publicarla.",
  "history.reason.publish.plugin_emptied":
    "Un plugin eliminó todos los archivos, así que no queda nada que publicar.",
  "history.reason.publish.sorter_failed":
    "Un clasificador no pudo colocar la salida.",
  "history.reason.publish.disk_full":
    "El disco está lleno o no se puede escribir durante la publicación.",
  "history.reason.publish.failed": "No se pudo publicar la salida.",
  "history.reason.plugin.job_failed": "Un plugin hizo fallar la tarea.",
  "history.reason.system.interrupted":
    "gonzbd se detuvo o se reinició mientras la tarea estaba en ejecución.",
  "history.reason.system.unknown": "La tarea falló.",
  "history.reason.user.cancelled": "Cancelada por el usuario.",
} satisfies Record<keyof typeof failureReasons, string>;
