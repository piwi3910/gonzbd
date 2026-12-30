import type { health } from "../en/health.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esHealth = {
  "shell.update.title": "Actualización disponible",
  "shell.update.reload": "Recargar",
  "shell.update.body":
    "Hay una nueva versión de Gonzo lista. Recargue para usarla; las descargas siguen en marcha.",
  "settings.appSection.install.installed":
    "Gonzo está instalado en este dispositivo",
  "settings.appSection.install.ios":
    "Toque Compartir en Safari y elija Añadir a pantalla de inicio",
  "settings.appSection.install.prompt":
    "Añade Gonzo a las aplicaciones de este dispositivo, con su propia ventana",
  "settings.appSection.installButton": "Instalar aplicación",
  "settings.appSection.install.started": "Se está instalando Gonzo",
  "settings.appSection.install.failed": "No se pudo instalar la aplicación",
  "diagnostics.health.title": "Estado del sistema",
  "diagnostics.health.sub":
    "Ajustes que entran en conflicto, exponen datos o frenan las descargas",
  "diagnostics.health.attention": "{count} por revisar",
  "diagnostics.health.ok": "Sin problemas",
  "diagnostics.health.checked": "Disco y reloj comprobados {ago}",
  "diagnostics.health.recheck": "Comprobar de nuevo",
  "diagnostics.health.checking": "Comprobando…",
  "diagnostics.health.findings.aria": "Hallazgos",
  "diagnostics.health.nothing": "Nada que corregir. Se revisó: {checks}.",
  "diagnostics.health.fine": "Correcto: {checks}.",
  "diagnostics.health.pending":
    "Las comprobaciones del disco y del reloj aún no se han ejecutado. Terminan unos segundos después de iniciar.",
  "diagnostics.health.badge":
    "{count, plural, one {# problema de estado} other {# problemas de estado}}",
  "diagnostics.health.badge.title":
    "Abrir las comprobaciones del estado del sistema en Diagnóstico",
  "diagnostics.health.severity.info": "Nota",
  "diagnostics.health.severity.warning": "Advertencia",
  "diagnostics.health.severity.error": "Error",
  "diagnostics.health.check.servers": "servidores",
  "diagnostics.health.check.servers_tls": "cifrado de los servidores",
  "diagnostics.health.check.servers_setup": "configuración de los servidores",
  "diagnostics.health.check.folders_writable": "las carpetas admiten escritura",
  "diagnostics.health.check.folders_distinct": "las carpetas no se solapan",
  "diagnostics.health.check.disk_speed": "velocidad de escritura del disco",
  "diagnostics.health.check.folders_filesystem":
    "un solo sistema de archivos para publicar",
  "diagnostics.health.check.hardlinks_filesystem": "enlaces físicos",
  "diagnostics.health.check.connections_for_line": "conexiones para la línea",
  "diagnostics.health.check.clock": "reloj",
  "diagnostics.health.check.tls_verify": "comprobación de certificados",
  "diagnostics.health.check.destinations_tls":
    "comprobación de certificados de copias de seguridad",
  "diagnostics.health.fix.servers": "Abrir Servidores",
  "diagnostics.health.fix.storage": "Abrir configuración de almacenamiento",
  "diagnostics.health.fix.pp": "Abrir configuración de posprocesamiento",
  "diagnostics.health.fix.backup": "Abrir destinos de copia de seguridad",
  "diagnostics.health.fix.general": "Abrir configuración general",
  "diagnostics.health.fix.network": "Abrir configuración de red",
  "diagnostics.health.fix.speed":
    "Ejecutar una prueba de velocidad del servidor",
  "diagnostics.health.folder.incomplete": "carpeta de descargas incompletas",
  "diagnostics.health.folder.complete": "carpeta de descargas completadas",
  "diagnostics.health.folder.temp": "carpeta temporal",
  "diagnostics.health.folderAt": "la {folder} ({path})",
  "diagnostics.health.folderPair": "{a} y {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# conexión} other {# conexiones}}",
  "diagnostics.health.servers_none.title": "No hay servidores configurados",
  "diagnostics.health.servers_none.detail":
    "Sin un servidor de noticias no se puede descargar nada. Añada el servidor de su proveedor de Usenet.",
  "diagnostics.health.servers_all_off.title": "Ningún servidor está activado",
  "diagnostics.health.servers_all_off.detail":
    "Todos los servidores están desactivados o sin conexiones, por lo que las tareas en cola no pueden descargarse.",
  "diagnostics.health.servers_only_fallback.title":
    "Solo hay servidores de respaldo activados",
  "diagnostics.health.servers_only_fallback.detail":
    "Los servidores de respaldo solo reciben peticiones de los artículos que los servidores principales no pudieron suministrar. Active o añada un servidor principal.",
  "diagnostics.health.servers_no_tls.title": "No todos los servidores usan TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {se conecta} other {se conectan}} sin TLS, por lo que el nombre de usuario, la contraseña y cada artículo viajan por la red sin cifrar. Active TLS y use el puerto TLS del proveedor, a menudo el 563.",
  "diagnostics.health.server_no_username.title":
    "Un servidor no tiene nombre de usuario",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {no tiene} other {no tienen}} nombre de usuario. La mayoría de los proveedores lo exigen; sin él, la conexión suele fallar.",
  "diagnostics.health.server_few_connections.title":
    "Un servidor permite pocas conexiones",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {permite} other {permiten}} menos de {limit} conexiones. Es lo correcto para un cupo pequeño; con uno mayor, auméntelo para aprovechar la línea por completo. El tope no es un objetivo: Gonzo decide cuántas usar.",
  "diagnostics.health.server_low_retention.title":
    "Un servidor tiene poca retención",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {está configurado} other {están configurados}} con menos de {days} días de retención. Salvo que se active la omisión, la cifra solo ordena los servidores, pero es menos probable que estén las publicaciones más antiguas.",
  "diagnostics.health.backup_no_verify.title":
    "Un destino de copia de seguridad no verifica su certificado",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {acepta} other {aceptan}} cualquier certificado, así que cualquiera en la ruta podría leer o sustituir las copias de seguridad enviadas allí. Fije la huella del certificado o use un certificado de confianza del sistema y vuelva a activar la verificación.",
  "diagnostics.health.tls_verify_off.title":
    "La verificación de certificados está desactivada",
  "diagnostics.health.tls_verify_off.detail":
    "No se verifican los certificados de {names} (Ajustes, Red). Alguien en el camino podría leer o sustituir esas llamadas. Fija el certificado del destino o instala uno de confianza y vuelve a activar la verificación.",
  "diagnostics.health.folders_overlap.title": "Las carpetas se solapan",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: es la misma carpeta o una está dentro de la otra. La limpieza de una puede afectar a los archivos de la otra; asigne a cada una su propia carpeta.",
  "diagnostics.health.folder_unwritable.title":
    "No se puede escribir en una carpeta",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Las tareas no pueden descargar ni publicar allí. Compruebe que existe y que el usuario de Gonzo puede escribir en ella.",
  "diagnostics.health.folder_very_slow.title":
    "La {folder} escribe muy despacio",
  "diagnostics.health.folder_very_slow.detail":
    "Una escritura breve sincronizada en {path} se ejecutó a {rate}. Las descargas no pueden escribirse más rápido. Apunte la carpeta a un disco local o SSD; una carpeta de red o una tarjeta SD suelen ser la causa.",
  "diagnostics.health.folder_slow.title": "La {folder} escribe despacio",
  "diagnostics.health.folder_slow.detail":
    "Una escritura breve sincronizada en {path} se ejecutó a {rate}. Si las descargas se mantienen por debajo de la velocidad de su línea, ejecute la prueba de disco en la página Diagnóstico.",
  "diagnostics.health.folder_slow.detailLine":
    "Una escritura breve sincronizada en {path} se ejecutó a {rate} mientras que la velocidad medida de la línea es {line}. Si las descargas se mantienen por debajo de la velocidad de su línea, ejecute la prueba de disco en la página Diagnóstico.",
  "diagnostics.health.folders_split_filesystem.title":
    "Las carpetas de incompletas y completadas están en sistemas de archivos distintos",
  "diagnostics.health.folders_split_filesystem.detail":
    "Las tareas terminadas no se pueden mover a su sitio con un cambio de nombre. Gonzo las copia, comprueba la copia y luego la publica, lo que requiere más tiempo y aproximadamente el espacio libre de una tarea más. Ponga ambas carpetas en un mismo sistema de archivos para publicar con un cambio de nombre.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Los enlaces físicos están activados, pero las carpetas están en sistemas de archivos distintos",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Crear enlaces físicos de los archivos verificados en la carpeta de salida exige que ambas carpetas estén en un mismo sistema de archivos, por lo que el ajuste no hace nada aquí ({error}). Ponga las carpetas en un mismo sistema de archivos o desactive los enlaces físicos.",
  "diagnostics.health.connections_too_few.title":
    "Demasiadas pocas conexiones para la velocidad de la línea",
  "diagnostics.health.connections_too_few.detail":
    "La velocidad medida de la línea es {line}. Con {total} permitidas y {basis}, hacen falta unas {need} para aprovecharla. Aumente el cupo si el proveedor le da más, o acepte que las descargas queden por debajo de la línea.",
  "diagnostics.health.connections_too_few.assumed":
    "suponiendo que una conexión transporta unos {rate} (es una suposición; una prueba de velocidad del servidor lo mide)",
  "diagnostics.health.connections_too_few.measured":
    "una prueba de servidor midió unos {rate} por conexión",
  "diagnostics.health.clock_unknown.title": "No se pudo comparar el reloj",
  "diagnostics.health.clock_unknown.detail":
    "Ningún servidor ni dirección web respondió con su hora ({error}), así que no se comprobó el reloj.",
  "diagnostics.health.clock_off.title": "El reloj está desajustado",
  "diagnostics.health.clock_far_off.title": "El reloj está muy desajustado",
  "diagnostics.health.clock.detailAhead":
    "El reloj de esta máquina va {offset} adelantado respecto a {source}. Los certificados, las programaciones y las fechas de los elementos RSS dependen de él; configure la sincronización horaria (NTP) en el host.",
  "diagnostics.health.clock.detailBehind":
    "El reloj de esta máquina va {offset} atrasado respecto a {source}. Los certificados, las programaciones y las fechas de los elementos RSS dependen de él; configure la sincronización horaria (NTP) en el host.",
  "diagnostics.speed.title": "Pruebas de velocidad",
  "diagnostics.speed.sub":
    "Mida un servidor, los discos y la red bajo demanda. Se ejecuta una prueba a la vez, cada una tiene límite de tiempo y de bytes, y todas se pueden cancelar.",
  "diagnostics.speed.running": "En ejecución",
  "diagnostics.speed.idle": "Inactivo",
  "diagnostics.speed.cancel": "Cancelar la prueba",
  "diagnostics.speed.pause": "Pausar las descargas durante la prueba",
  "diagnostics.speed.pause.hint":
    "Las descargas se reanudan al terminar. Si se deja desactivado, no se pausa nada y las cifras incluyen lo que usan las descargas en curso.",
  "diagnostics.speed.running.server": "Descargando artículos del servidor…",
  "diagnostics.speed.running.disk": "Escribiendo en las carpetas…",
  "diagnostics.speed.running.network": "Descargando el archivo de prueba…",
  "diagnostics.speed.running.serverPaused":
    "Descargando artículos del servidor (descargas en pausa)…",
  "diagnostics.speed.running.diskPaused":
    "Escribiendo en las carpetas (descargas en pausa)…",
  "diagnostics.speed.running.networkPaused":
    "Descargando el archivo de prueba (descargas en pausa)…",
  "diagnostics.speed.server.title": "Servidor de noticias",
  "diagnostics.speed.server.note":
    "Se conecta como la prueba de conexión y luego descarga hasta 40 artículos de una tarea reciente mediante hasta 4 conexiones, durante 10 segundos como máximo.",
  "diagnostics.speed.server.pick": "Servidor",
  "diagnostics.speed.server.off": "{name} (desactivado)",
  "diagnostics.speed.server.test": "Probar servidor",
  "diagnostics.speed.disk.title": "Discos",
  "diagnostics.speed.disk.note":
    "Escribe y sincroniza hasta 32 MB en un archivo temporal en la carpeta de incompletas y en la de completadas, y luego lo elimina.",
  "diagnostics.speed.disk.test": "Probar discos",
  "diagnostics.speed.network.title": "Red",
  "diagnostics.speed.network.note":
    "Descarga un archivo de prueba público a través del proxy de salida, como máximo 64 MB. Deje la dirección vacía para omitir esta prueba.",
  "diagnostics.speed.network.url": "Dirección del archivo de prueba",
  "diagnostics.speed.network.url.none":
    "No hay ninguna dirección definida: se omite la prueba de red.",
  "diagnostics.speed.network.test": "Probar red",
  "diagnostics.speed.network.skipped":
    "No hay ninguna dirección de archivo de prueba definida, por lo que se omitió la prueba de red. Introduzca la dirección de un archivo para descargar o prescinda de la prueba.",
  "diagnostics.speed.state.done": "Completada",
  "diagnostics.speed.state.failed": "Fallida",
  "diagnostics.speed.state.cancelled": "Cancelada",
  "diagnostics.speed.state.skipped": "Omitida",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, las descargas estaban en pausa",
  "diagnostics.speed.kv.download": "Descarga",
  "diagnostics.speed.kv.perConnection": "Por conexión ({count})",
  "diagnostics.speed.kv.articles": "Artículos",
  "diagnostics.speed.kv.articlesValue": "{articles} en {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} en {seconds}, {size}, {missing} faltan",
  "diagnostics.speed.kv.connect": "Conexión e inicio de sesión",
  "diagnostics.speed.kv.write": "Escritura, {folder}",
  "diagnostics.speed.kv.writeError": "no se puede escribir: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, sincronización {ms} ms",
  "diagnostics.speed.kv.firstByte": "Primer byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, a través de {proxy}",
  "diagnostics.speed.kv.transferred": "Transferido",
  "diagnostics.speed.kv.transferredValue": "{size} en {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} en {seconds} (detenido en el límite)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Descargando la dirección…",
  "diagnostics.speed.running.httpPaused":
    "Descargando la dirección (descargas en pausa)…",
  "diagnostics.speed.running.remote": "Leyendo de la fuente remota…",
  "diagnostics.speed.running.remotePaused":
    "Leyendo de la fuente remota (descargas en pausa)…",
  "diagnostics.speed.http.title": "Dirección web",
  "diagnostics.speed.http.note":
    "Descarga la dirección que escriba como lo hace una descarga web: con su proxy, sus reglas de direcciones y los inicios de sesión guardados. Lee como máximo 64 MB en 15 segundos, no escribe nada y no cuenta en las estadísticas. No se elige ninguna dirección por usted.",
  "diagnostics.speed.http.url": "Dirección a descargar",
  "diagnostics.speed.http.test": "Probar dirección",
  "diagnostics.speed.remote.title": "Fuente remota",
  "diagnostics.speed.remote.note":
    "Lee el archivo más grande de la carpeta de la fuente, como máximo 64 MB en 15 segundos, con una de las transferencias de la fuente. No se escribe nada y no cuenta en las estadísticas.",
  "diagnostics.speed.remote.none": "No hay ninguna fuente remota configurada.",
  "diagnostics.speed.remote.pick": "Fuente remota",
  "diagnostics.speed.remote.test": "Probar fuente",
  "diagnostics.speed.unsupported":
    "Los servicios debrid y BitTorrent no tienen prueba de velocidad: una cifra honesta necesita un archivo o un enjambre que elija usted mismo.",
  "diagnostics.speed.kv.target": "Probado",
  "diagnostics.speed.note.no_articles":
    "No había artículos que descargar; solo se midió la conexión.",
  "diagnostics.speed.note.no_job":
    "Aún no hay en el historial ningún trabajo con artículos, así que solo se midió la conexión. Añada un trabajo y repita la prueba.",
  "diagnostics.speed.code.not_supported":
    "No hay prueba de velocidad para {protocol}.",
  "diagnostics.speed.code.target_required": "Elija qué probar.",
  "diagnostics.speed.code.target_invalid":
    "La dirección debe ser http o https.",
  "diagnostics.speed.code.no_such_target":
    "Ese servidor o esa fuente ya no existe.",
  "diagnostics.speed.code.invalid": "La solicitud no se puede ejecutar.",
  "diagnostics.speed.code.busy":
    "Ya hay una prueba de velocidad en curso. Espere a que termine o cancélela.",
  "diagnostics.speed.code.slots_busy":
    "Las descargas usan todas las conexiones que permite este protocolo, así que la prueba no se ejecutó. Inténtelo de nuevo cuando terminen.",
  "diagnostics.speed.code.unavailable": "Esta prueba no está disponible.",
  "diagnostics.speed.code.connect_failed": "No se pudo conectar: {reason}.",
  "diagnostics.speed.code.no_articles":
    "No se pudo descargar ningún artículo: {reason}.",
  "diagnostics.speed.code.fetch_failed": "La descarga falló: {reason}.",
  "diagnostics.speed.code.http_status": "El servidor respondió {status}.",
  "diagnostics.speed.code.empty": "No se recibió nada.",
  "diagnostics.speed.code.no_file":
    "La fuente remota no contiene ningún archivo que leer.",
  "diagnostics.speed.code.failed": "La prueba falló.",
  "diagnostics.speed.reason.timeout": "se agotó el tiempo de la conexión",
  "diagnostics.speed.reason.dns_failed": "no se encontró el nombre del host",
  "diagnostics.speed.reason.connection_refused": "se rechazó la conexión",
  "diagnostics.speed.reason.tls_failed": "falló la conexión segura",
  "diagnostics.speed.reason.connection_lost": "se perdió la conexión",
  "diagnostics.speed.reason.auth_failed": "se rechazó el inicio de sesión",
  "diagnostics.speed.reason.blocked_address":
    "las direcciones privadas están bloqueadas (vea los ajustes de descargas web)",
  "diagnostics.speed.reason.articles_missing":
    "el servidor ya no tiene los artículos",
  "diagnostics.speed.reason.failed": "se produjo un error",
} satisfies Record<keyof typeof health, string>;
