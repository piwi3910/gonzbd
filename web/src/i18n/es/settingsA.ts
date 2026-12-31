import type { settingsA } from "../en/settingsA.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSettingsA = {
  "settings.general.title": "General",
  "settings.general.description":
    "Cómo se nombra esta instalación y cómo indica la hora",
  "settings.general.what": "los ajustes generales",
  "settings.general.save": "Guardar configuración general",
  "settings.general.saved": "Configuración general guardada",
  "settings.general.baseUrlRestart":
    "La URL base se aplica cuando Gonzo se reinicia",
  "settings.general.restartTitle": "Reinicie Gonzo para aplicar la URL base",
  "settings.general.restartBody":
    "Gonzo se sirve ahora en {running}; la URL base guardada es {saved}.",
  "settings.general.instanceName": "Nombre de la instancia",
  "settings.general.instanceName.hint":
    "Se muestra en el título de la pestaña del navegador",
  "settings.general.timeZone": "Zona horaria",
  "settings.general.timeZone.hint":
    "La zona horaria del programador: las reglas de programación, las vacaciones y la copia de seguridad nocturna también la usan. Se aplica de inmediato",
  "settings.general.timeZone.now": "Hora actual en la zona horaria",
  "settings.general.useHost": "Usar la zona horaria del host del contenedor",
  "settings.general.useHost.hint":
    "Seguir la zona del host o del contenedor (la variable TZ o, si no existe, /etc/localtime) en lugar de elegir una. Ahora es {zone}",
  "settings.general.startPaused": "Iniciar las descargas nuevas en pausa",
  "settings.general.startPaused.hint":
    "Las descargas añadidas desde la aplicación web, la extensión del navegador o la API nativa esperan en la cola hasta que las reanudes, salvo que la petición indique otra cosa. Las descargas añadidas mediante las API compatibles con SABnzbd y qBittorrent, los feeds RSS y la carpeta vigilada siguen empezando de inmediato",
  "settings.general.allowUnsignedPlugins": "Permitir plugins sin firmar",
  "settings.general.allowUnsignedPlugins.hint":
    "Desactivado: un plugin solo se puede instalar o actualizar desde un paquete firmado con una clave de confianza. Los plugins ya instalados siguen funcionando",
  "settings.general.baseUrl": "URL base",
  "settings.general.baseUrl.provisioned":
    "Definida con GONZO_BASE_URL o el archivo de configuración; cámbiela allí",
  "settings.general.baseUrl.hint":
    "La ruta bajo la que se sirve Gonzo, por ejemplo /gonzo. Si está vacía, se sirve en la raíz. Se aplica tras un reinicio",
  "settings.general.speedUnits": "Unidades de velocidad",
  "settings.general.speedUnits.hint":
    "Todas las velocidades se muestran y se escriben en bytes (KiB/s, MiB/s, GiB/s) o en bits (Kbit/s, Mbit/s, Gbit/s), según en cuál se venda su línea. 1 Mbit/s son 1 000 000 de bits por segundo. Es una elección propia y se guarda en cuanto la elige",
  "settings.general.speedUnits.bytes": "Bytes (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Unidades de velocidad guardadas",
  "settings.general.language": "Idioma",
  "settings.general.language.hint":
    "El idioma de la interfaz. Automático sigue al navegador. Es una elección propia y se guarda en cuanto la elige. Los mensajes que escribe el servidor, como el motivo detallado del fallo de una tarea, siguen en inglés",
  "settings.general.language.auto": "Automático (navegador)",
  "settings.general.language.saved": "Idioma guardado",
  "settings.panes.general": "General",
  "settings.panes.downloads": "Descargas",
  "settings.panes.storage": "Almacenamiento y categorías",
  "settings.panes.pp": "Posprocesamiento",
  "settings.panes.integrations": "Acceso a la API",
  "settings.panes.notifications": "Notificaciones",
  "settings.panes.webhooks": "Integraciones de terceros",
  "settings.panes.app": "Aplicación móvil y de escritorio",
  "settings.panes.metrics": "Métricas",
  "settings.panes.watch": "Carpeta vigilada",
  "settings.panes.rss": "Fuentes RSS",
  "settings.panes.users": "Usuarios",
  "settings.panes.network": "Red y proxy",
  "settings.panes.backup": "Copia de seguridad e importación",
  "settings.panes.appearance": "Apariencia",
  "settings.panes.about": "Acerca de y actualizaciones",
  "settings.panes.settings": "Configuración",
  "settings.panes.group.core": "Núcleo",
  "settings.panes.group.connect": "Conexión",
  "settings.panes.group.security": "Seguridad",
  "settings.panes.group.system": "Sistema",
  "settings.common.loadingWhat": "Cargando {what}",
  "settings.common.couldNotLoad": "No se pudo cargar {what}",
  "settings.common.notAvailableYet": "{title} aún no está disponible",
  "settings.aboutPane.checkOff": "La comprobación está desactivada",
  "settings.aboutPane.notChecked": "Aún no se ha comprobado",
  "settings.aboutPane.firstCheck": "La primera comprobación se hará en breve",
  "settings.aboutPane.available": "La versión {latest} está disponible",
  "settings.aboutPane.upToDate": "Está al día ({version})",
  "settings.aboutPane.noInfo": "Aún no hay información de versiones",
  "settings.aboutPane.releaseNotes": "Notas de la versión",
  "settings.aboutPane.lastChecked": "Última comprobación: {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Última comprobación: {when}; no se pudo contactar con el servidor de versiones",
  "settings.aboutPane.what": "los detalles de la versión",
  "settings.aboutPane.checkOn": "Comprobación de actualizaciones activada",
  "settings.aboutPane.checkTurnedOff":
    "Comprobación de actualizaciones desactivada",
  "settings.aboutPane.alertTitle": "Gonzo {latest} está disponible",
  "settings.aboutPane.alertBody": "Está usando la versión {version}.",
  "settings.aboutPane.backUpNow": "Hacer copia ahora",
  "settings.aboutPane.backUpPassphrase": "Copia con frase de contraseña",
  "settings.aboutPane.installsNothing":
    "Gonzo no instala nada por sí mismo. Haga primero una copia y después vuelva a desplegar usted la nueva imagen.",
  "settings.aboutPane.version.title": "Versión",
  "settings.aboutPane.version.description": "La compilación en ejecución",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Fecha de compilación",
  "settings.aboutPane.goVersion": "Versión de Go",
  "settings.aboutPane.platform": "Plataforma",
  "settings.aboutPane.data.title": "Créditos de datos",
  "settings.aboutPane.data.description":
    "Datos que se incluyen con Gonzo, con el crédito que exige su licencia.",
  "settings.aboutPane.geoCredit": "Geolocalización IP por {source}",
  "settings.aboutPane.geo": "IP a país",
  "settings.aboutPane.geo.hint":
    "Sitúa a los pares de torrent en un país sin consultar un servicio externo. Licencia CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Base de datos de {month}",
  "settings.aboutPane.geoMissing": "No incluida en esta compilación",
  "settings.aboutPane.updates.title": "Actualizaciones",
  "settings.aboutPane.updates.description":
    "Descubra cuándo se publica una nueva versión",
  "settings.aboutPane.check": "Buscar nuevas versiones",
  "settings.aboutPane.check.hint":
    "Desactivado de forma predeterminada. Si se activa, Gonzo consulta una vez al día las versiones de GitHub del proyecto, a través del proxy de salida si hay uno configurado. La solicitud solo lleva gonzo/<version>; nada sobre usted ni esta instalación. Active el evento Actualización disponible en Notificaciones para recibir un aviso",
  "settings.aboutPane.latest": "Última versión",
  "settings.appearancePane.theme.system": "Sistema",
  "settings.appearancePane.theme.light": "Claro",
  "settings.appearancePane.theme.dark": "Oscuro",
  "settings.appearancePane.density.comfortable": "Cómoda",
  "settings.appearancePane.density.compact": "Compacta",
  "settings.appearancePane.saved": "Apariencia guardada",
  "settings.appearancePane.title": "Apariencia",
  "settings.appearancePane.description":
    "Cómo ve Gonzo. Cada usuario conserva la suya",
  "settings.appearancePane.save": "Guardar apariencia",
  "settings.appearancePane.footerNote": "Se guarda con su cuenta",
  "settings.appearancePane.theme": "Tema",
  "settings.appearancePane.theme.hint":
    "Sistema sigue el ajuste claro u oscuro de este dispositivo",
  "settings.appearancePane.density": "Densidad",
  "settings.appearancePane.density.hint":
    "La densidad compacta muestra más filas en pantalla",
  "settings.appearancePane.showResources":
    "Mostrar CPU y memoria en la barra superior",
  "settings.appearancePane.showResources.hint":
    "Junto a la velocidad de descarga, en pantallas anchas; abre Diagnóstico",
  "settings.appearancePane.showTorrentFiles":
    "Elegir los archivos al añadir un torrent",
  "settings.appearancePane.showTorrentFiles.hint":
    "El cuadro Añadir descarga muestra los archivos de un torrent, o de un enlace magnet en cuanto llegan sus metadatos. Desactivado, se añaden todos los archivos, salvo los que dejan fuera las reglas de extensiones no deseadas, como hace una adición por la API.",
  "settings.appSection.qrTooLong":
    "La dirección es demasiado larga para un código QR.",
  "settings.appSection.loadFailed":
    "No se pudieron cargar los ajustes de notificaciones push",
  "settings.appSection.pushOn":
    "Las notificaciones push están activadas en este dispositivo",
  "settings.appSection.pushOnBody": "{device} recibirá notificaciones.",
  "settings.appSection.pushOff":
    "Las notificaciones push están desactivadas en este dispositivo",
  "settings.appSection.turnOnFailed":
    "No se pudieron activar las notificaciones push",
  "settings.appSection.turnOffFailed":
    "No se pudieron desactivar las notificaciones push",
  "settings.appSection.testSent":
    "Prueba enviada a {count, plural, one {# dispositivo} other {# dispositivos}}",
  "settings.appSection.testPartial":
    "La prueba llegó a {sent} de {total} dispositivos",
  "settings.appSection.testPartialBody":
    "Un dispositivo que siga sin estar disponible se elimina cuando su servicio push indique que ha caducado.",
  "settings.appSection.testFailed": "Falló la notificación push de prueba",
  "settings.appSection.removed": "{device} eliminado",
  "settings.appSection.removeFailed": "No se pudo eliminar {device}",
  "settings.appSection.quietSaved": "Horas de silencio guardadas",
  "settings.appSection.quietOff": "Horas de silencio desactivadas",
  "settings.appSection.noDevice":
    "Ningún dispositivo está suscrito. Actívelo para recibir notificaciones aquí.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# dispositivo suscrito} other {# dispositivos suscritos}} · {names}",
  "settings.appSection.title": "Aplicación móvil y de escritorio",
  "settings.appSection.description":
    "Instale Gonzo desde el navegador; sin tienda de aplicaciones",
  "settings.appSection.install": "Instalar como aplicación",
  "settings.appSection.install.hint":
    "Abra esta página en su teléfono y elija Añadir a la pantalla de inicio",
  "settings.appSection.showQr": "Mostrar código QR",
  "settings.appSection.push": "Notificaciones push",
  "settings.appSection.sendTest": "Enviar prueba",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Horas de silencio",
  "settings.appSection.quiet.hint":
    "Sin notificaciones push entre estas horas, salvo fallos",
  "settings.appSection.thisDevice": "{device} (este dispositivo)",
  "settings.appSection.lastPush": "última notificación push: {time}",
  "settings.appSection.lastPushFailed":
    "falló la última notificación push: {error}",
  "settings.appSection.noAnswer": "sin respuesta",
  "settings.appSection.noPushYet":
    "aún no se ha enviado ninguna notificación push",
  "settings.appSection.removeDevice": "Quitar {device}",
  "settings.appSection.qr.description":
    "Escanéelo con la cámara del teléfono y elija Añadir a la pantalla de inicio.",
  "settings.appSection.qr.aria": "Código QR de {address}",
  "settings.appSection.notHttps":
    "Esta dirección no usa HTTPS, así que el teléfono la instala como marcador y no puede recibir notificaciones push. Abra Gonzo mediante HTTPS para tener la aplicación completa.",
  "settings.backupKeyCard.copied": "Clave de la copia de seguridad copiada",
  "settings.backupKeyCard.couldNotCopy": "No se pudo copiar",
  "settings.backupKeyCard.couldNotShow":
    "No se pudo mostrar la clave de copia de seguridad",
  "settings.backupKeyCard.copyByHand": "Seleccione la clave y cópiela a mano.",
  "settings.backupKeyCard.title": "Clave de la copia de seguridad",
  "settings.backupKeyCard.keyId": "ID de clave {id}",
  "settings.backupKeyCard.download": "Descargar",
  "settings.backupKeyCard.keepCopy": "Guarde una copia en otro lugar",
  "settings.backupKeyCard.keepCopy.body":
    "Guarde esta clave fuera de este servidor, por ejemplo en un gestor de contraseñas. Sin ella, las copias de seguridad selladas con ella no se pueden restaurar en otra máquina ni tras perder la carpeta de estado.",
  "settings.backupKeyCard.sub":
    "Cada copia de seguridad contiene los secretos, cifrados con la clave de copia de seguridad de esta instancia",
  "settings.backupKeyCard.showButton": "Mostrar clave de la copia de seguridad",
  "settings.backupKeyCard.keyIdNote": "ID de clave",
  "settings.backupKeyCard.note":
    "Guarde una copia de la clave en un lugar distinto de este servidor. Sin ella, los secretos de una copia de seguridad no se pueden restaurar en otra máquina ni tras perder la carpeta de estado. Una copia de seguridad sellada con una frase de contraseña necesita esa frase en su lugar.",
  "settings.backup.kind.manual": "Manual",
  "settings.backup.kind.nightly": "Nocturna",
  "settings.backup.kind.before_upgrade": "Antes de actualizar",
  "settings.backup.kind.before_import": "Antes de importar",
  "settings.backup.kind.before_restore": "Antes de restaurar",
  "settings.backup.today": "Hoy {time}",
  "settings.backup.yesterday": "Ayer {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} y {count} más",
  "settings.backup.cmp.counts": "{backup} en la copia · {now} ahora",
  "settings.backup.cmp.wouldBeRemoved": "Se quitaría {names}",
  "settings.backup.cmp.wouldComeBack": "Volvería {names}",
  "settings.backup.cmp.keysChanged":
    "{backup} en la copia · {now} ahora: cambiarían {changed}",
  "settings.backup.cmp.catsChanged":
    "{backup} en la copia · {now} ahora, {changed} modificadas",
  "settings.backup.cmp.history": "{backup} filas en la copia · {now} ahora",
  "settings.backup.cmp.servers": "Servidores",
  "settings.backup.cmp.categories": "Categorías",
  "settings.backup.cmp.apiKeys": "Claves de API",
  "settings.backup.cmp.historyLabel": "Historial",
  "settings.backupPane.step.check": "Comprobar archivo",
  "settings.backupPane.step.compare": "Comparar",
  "settings.backupPane.step.restore": "Restaurar",
  "settings.backupPane.step.recheck": "Volver a comprobar la cola",
  "settings.backupPane.passphrase.tooShort": "Use al menos {min} caracteres.",
  "settings.backupPane.passphrase.mismatch":
    "Las dos frases de contraseña no coinciden.",
  "settings.backupPane.passphrase.title": "Sellar con una frase de contraseña",
  "settings.backupPane.passphrase.confirm":
    "Copia de seguridad con frase de contraseña",
  "settings.backupPane.passphrase.note":
    "Las contraseñas de servidores y las claves de API de esta copia se cifran con una clave derivada de esta frase de contraseña, en lugar de la clave de copia de seguridad de esta instancia, de modo que la copia se puede restaurar en otra máquina. Gonzo no la almacena: sin ella no se pueden recuperar esos secretos. Todo lo demás de la copia no está cifrado.",
  "settings.backupPane.passphrase": "Frase de contraseña",
  "settings.backupPane.passphrase.repeat": "Repetir frase de contraseña",
  "settings.backupPane.made": "Copia de seguridad creada",
  "settings.backupPane.madeSealed":
    "{name} (secretos sellados con su frase de contraseña)",
  "settings.backupPane.failed": "Falló la copia de seguridad",
  "settings.backupPane.couldNotDownload": "No se pudo descargar",
  "settings.backupPane.deleted": "Copia de seguridad eliminada",
  "settings.backupPane.couldNotDelete": "No se pudo eliminar",
  "settings.backupPane.restored": "Copia de seguridad restaurada",
  "settings.backupPane.title": "Copias de seguridad",
  "settings.backupPane.sub":
    "Configuración, servidores, claves, categorías, programaciones e historial, con los secretos cifrados con la clave de copia de seguridad de esta instancia. Nunca las descargas en sí.",
  "settings.backupPane.sealInstead": "Sellar con una frase de contraseña",
  "settings.backupPane.backUpNow": "Hacer copia ahora",
  "settings.backupPane.what": "las copias de seguridad",
  "settings.backupPane.empty":
    "Aún no hay copias de seguridad. Hacer copia ahora crea la primera.",
  "settings.backupPane.newestFirst":
    "Copias de seguridad, las más recientes primero",
  "settings.backupPane.col.file": "Archivo",
  "settings.backupPane.col.made": "Creada",
  "settings.backupPane.col.size": "Tamaño",
  "settings.backupPane.col.kind": "Tipo",
  "settings.backupPane.col.actions": "Acciones",
  "settings.backupPane.downloadFile": "Descargar {name}",
  "settings.backupPane.restoreFile": "Restaurar {name}",
  "settings.backupPane.deleteFile": "Eliminar {name}",
  "settings.backupPane.restoreTitle": "¿Restaurar {name}?",
  "settings.backupPane.restoreMeta": "Creada {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Restaurar",
  "settings.backupPane.checking": "Comprobando el archivo…",
  "settings.backupPane.cannotRestore":
    "Esta copia de seguridad no se puede restaurar",
  "settings.backupPane.pauseTitle":
    "Las descargas se pausan durante la restauración",
  "settings.backupPane.pauseBody":
    "Unos {seconds} segundos. Las tareas que están ahora en la cola se conservan y se vuelven a comprobar después; los archivos en disco no se tocan. Antes se hace una copia de seguridad del estado actual.",
  "settings.backupPane.plainTitle": "Esta copia de seguridad contiene secretos",
  "settings.backupPane.plainBody":
    "Las contraseñas de servidores y las claves de API están en el archivo como texto sin cifrar. La creó una versión anterior de Gonzo. Al restaurar se sustituyen las que están en uso ahora.",
  "settings.backupPane.secretsBackTitle": "Los secretos también se restauran",
  "settings.backupPane.secretsBackBody":
    "Están cifrados con la clave de copia de seguridad de esta instancia, así que las contraseñas de servidores y las claves de API se restauran sin preguntar.",
  "settings.backupPane.keyForSecrets":
    "Clave de copia de seguridad para los secretos",
  "settings.backupPane.keyForSecrets.placeholder":
    "Pegue la clave de copia de seguridad o déjelo vacío para restaurar todo menos los secretos",
  "settings.backupPane.passForSecrets": "Frase de contraseña para los secretos",
  "settings.backupPane.passForSecrets.placeholder":
    "Déjelo vacío para restaurar todo menos los secretos",
  "settings.backupPane.restoring":
    "Restaurando. Las descargas están en pausa hasta que termine.",
  "settings.backupPane.doneTitle": "Restaurada",
  "settings.backupPane.doneBody":
    "Hay una copia de seguridad del estado anterior: {previous}. Se volvió a comprobar {count, plural, one {# tarea en cola} other {# tareas en cola}}{pause, select, paused {; las descargas siguen en pausa como estaban.} resumed {; las descargas se reanudaron.} other {.}}{secrets, select, restored { Las contraseñas de servidores y las claves de API se restauraron desde la copia de seguridad.} kept { Se conservaron las contraseñas de servidores y las claves de API que estaban en uso antes.} other {}}",
  "settings.backupPane.keptWord": "conservada",
  "settings.backupPane.deleteTitle": "¿Eliminar {name}?",
  "settings.backupPane.deleteButton": "Eliminar copia de seguridad",
  "settings.backupPane.deleteBody":
    "El archivo se quita de este servidor. Los archivos descargados no se ven afectados.",
  "settings.backupPane.auto.what":
    "los ajustes de la copia de seguridad automática",
  "settings.backupPane.auto.timeError":
    "Use el formato de 24 horas HH:MM, por ejemplo 12:00.",
  "settings.backupPane.auto.daysError":
    "Introduzca un número entero de días, 1 o más.",
  "settings.backupPane.auto.folderError":
    "Use una ruta absoluta, que empiece por /.",
  "settings.backupPane.auto.saved": "Copias de seguridad automáticas guardadas",
  "settings.backupPane.auto.title": "Copias de seguridad automáticas",
  "settings.backupPane.auto.saveAria":
    "Guardar copias de seguridad automáticas",
  "settings.backupPane.auto.nightly": "Cada noche a las",
  "settings.backupPane.auto.nightly.hint":
    "Déjelo vacío para no hacer copia nocturna. También se hace antes de cada importación y restauración",
  "settings.backupPane.auto.timeAria": "Hora de la copia de seguridad",
  "settings.backupPane.auto.keep": "Conservar durante",
  "settings.backupPane.auto.keep.hint":
    "Días que se conserva una copia nocturna; las copias manuales permanecen hasta que las elimine",
  "settings.backupPane.auto.daysAria": "Días de conservación",
  "settings.backupPane.auto.folder": "Carpeta",
  "settings.backupPane.auto.folder.hint":
    "En el volumen de estado, salvo que elija otra",
  "settings.backupPane.auto.folderAria": "Carpeta de copias de seguridad",
  "settings.backupPane.import.none": "Aún no hay importaciones.",
  "settings.backupPane.import.rolledBack": "revertida",
  "settings.backupPane.import.rollbackKept": "copia de reversión conservada",
  "settings.backupPane.import.noRollback": "ya no se puede revertir",
  "settings.backupPane.import.last":
    "Última importación {when} · {servers} servidores, {keys} claves, {categories} categorías · {state}",
  "settings.backupPane.import.loadFailed":
    "No se pudo cargar la última importación.",
  "settings.backupPane.import.title": "Importar desde SABnzbd",
  "settings.backupPane.import.sub":
    "Servidores, claves, categorías y rutas; nunca la cola ni el historial",
  "settings.backupPane.import.open": "Abrir importación",
  "settings.categoriesCard.noCap": "Sin límite",
  "settings.categoriesCard.custom": "Personalizado…",
  "settings.categoriesCard.aliases.tooMany":
    "Una categoría admite como máximo 50 alias.",
  "settings.categoriesCard.aliases.tooLong":
    "«{alias}…» supera los 100 caracteres.",
  "settings.categoriesCard.aliases.twice": "«{alias}» aparece dos veces.",
  "settings.categoriesCard.couldNotReorder": "No se pudo reordenar",
  "settings.categoriesCard.nameRequired":
    "Introduzca un nombre para la categoría, como tv o movies.",
  "settings.categoriesCard.nameExists":
    "Ya existe una categoría con este nombre. Edítela desde la lista.",
  "settings.categoriesCard.capError":
    "Introduzca una velocidad en {unit}, como {example}.",
  "settings.categoriesCard.saved": "Categoría {name} guardada",
  "settings.categoriesCard.deleted": "Categoría {name} eliminada",
  "settings.categoriesCard.moved":
    "{count, plural, one {# tarea movida} other {# tareas movidas}} a {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# tarea movida} other {# tareas movidas}} a la categoría predeterminada.",
  "settings.categoriesCard.couldNotDelete": "No se pudo eliminar {name}",
  "settings.categoriesCard.what": "las categorías",
  "settings.categoriesCard.title": "Categorías",
  "settings.categoriesCard.sub":
    "El orden fija la precedencia cuando una tarea coincide con varias; arrastre para reordenar. Las aplicaciones que usan la API eligen una categoría por su nombre.",
  "settings.categoriesCard.add": "Añadir categoría",
  "settings.categoriesCard.byPrecedence": "Categorías por orden de precedencia",
  "settings.categoriesCard.col.order": "Orden",
  "settings.categoriesCard.col.category": "Categoría",
  "settings.categoriesCard.col.folder": "Carpeta",
  "settings.categoriesCard.col.priority": "Prioridad",
  "settings.categoriesCard.col.pp": "Posprocesamiento",
  "settings.categoriesCard.col.cap": "Límite de velocidad",
  "settings.categoriesCard.col.unpack": "Extracción",
  "settings.categoriesCard.col.actions": "Acciones",
  "settings.categoriesCard.defaultChip": "* predeterminada",
  "settings.categoriesCard.completeFolder": "(carpeta de completadas)",
  "settings.categoriesCard.directUnpack": "Extracción directa",
  "settings.categoriesCard.editCategory": "Editar categoría {name}",
  "settings.categoriesCard.deleteCategory": "Eliminar categoría {name}",
  "settings.categoriesCard.newCategory": "Nueva categoría",
  "settings.categoriesCard.editTitle": "Editar categoría · {name}",
  "settings.categoriesCard.defaultWord": "predeterminada",
  "settings.categoriesCard.editor.description":
    "Se aplica a las tareas nuevas; las tareas en curso conservan su configuración",
  "settings.categoriesCard.moveUp": "Subir",
  "settings.categoriesCard.moveDown": "Bajar",
  "settings.categoriesCard.saveAria": "Guardar categoría",
  "settings.categoriesCard.name": "Nombre",
  "settings.categoriesCard.name.defaultHint":
    "La categoría predeterminada no se puede renombrar ni eliminar",
  "settings.categoriesCard.name.hint":
    "Una categoría no se puede renombrar; elimínela y añada una nueva",
  "settings.categoriesCard.outputFolder": "Carpeta de salida",
  "settings.categoriesCard.outputFolder.hint":
    "Dentro de la carpeta de completadas",
  "settings.categoriesCard.defaultPriority": "Prioridad predeterminada",
  "settings.categoriesCard.capLabel": "Límite de velocidad para esta categoría",
  "settings.categoriesCard.capHint": "El límite global se sigue aplicando",
  "settings.categoriesCard.customCap":
    "Límite de velocidad personalizado ({unit})",
  "settings.categoriesCard.pp": "Posprocesamiento",
  "settings.categoriesCard.encrypted": "Archivos cifrados",
  "settings.categoriesCard.duplicates": "Duplicados",
  "settings.categoriesCard.followDefault":
    "Seguir el valor predeterminado ({value})",
  "settings.categoriesCard.debrid": "Enviar torrents a debrid",
  "settings.categoriesCard.debrid.none": "No usar debrid",
  "settings.categoriesCard.debrid.hint":
    "Los torrents y enlaces magnet de esta categoría van a esta cuenta debrid en lugar de ser rechazados.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Envía el NZB y su nombre a TorBox, que lo obtiene y sirve los archivos por HTTPS. El respaldo solo lo hace cuando tus servidores no pueden completar la tarea o no hay ninguno configurado.",
  "settings.categoriesCard.torbox.off": "Desactivado",
  "settings.categoriesCard.torbox.fallback": "Respaldo",
  "settings.categoriesCard.torbox.always": "Siempre",
  "settings.categoriesCard.torboxAccount": "Cuenta de TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automática",
  "settings.categoriesCard.debridUncached": "Si no está en caché",
  "settings.categoriesCard.debridUncached.hint":
    "Qué ocurre con un torrent de esta categoría cuando el servicio debrid no lo tiene en caché.",
  "settings.categoriesCard.debridUnknown": "Si el servicio no puede decirlo",
  "settings.categoriesCard.debridUnknown.hint":
    "Lo mismo cuando el servicio no tiene comprobación de caché (Real-Debrid, AllDebrid), la comprobación falla o el torrent no tiene hash de información. Nunca retiene la descarga.",
  "settings.categoriesCard.debridPolicy.debrid":
    "Enviar a debrid de todos modos",
  "settings.categoriesCard.debridPolicy.torrent":
    "Descargar con el cliente BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Rechazar",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Tratar como no almacenado en caché",
  "settings.categoriesCard.debridPolicy.custom":
    "Orden personalizado (definido por la API)",
  "settings.categoriesCard.matchNames": "Nombres coincidentes",
  "settings.categoriesCard.matchNames.hint":
    "Se usa cuando una tarea llega sin categoría",
  "settings.categoriesCard.aliasesLabel": "Alias",
  "settings.categoriesCard.aliases.hint":
    "Otros nombres de esta categoría, como la categoría o el número de un indexador. Use * para cualquier texto y ? para un carácter; no se distingue entre mayúsculas y minúsculas. Gana el nombre exacto de la categoría y después la primera categoría de la lista con un alias coincidente.",
  "settings.categoriesCard.direct": "Extracción directa",
  "settings.categoriesCard.direct.hint":
    "Extrae los archivos mientras se descarga el resto; termina antes en tareas grandes, pero usa más E/S de disco",
  "settings.categoriesCard.direct.followHint":
    "Sigue el valor predeterminado del panel Posprocesamiento. Extrae los archivos mientras se descarga el resto; termina antes en tareas grandes, pero usa más E/S de disco",
  "settings.categoriesCard.deobfuscate": "Renombrar archivos ofuscados",
  "settings.categoriesCard.deobfuscate.hint":
    "Restaura los nombres reales a partir de las cabeceras del archivo, el asunto del NZB y el tipo de archivo",
  "settings.categoriesCard.deobfuscate.followHint":
    "Sigue el valor predeterminado del panel Posprocesamiento. Restaura los nombres reales a partir de las cabeceras del archivo, el asunto del NZB y el tipo de archivo",
  "settings.categoriesCard.samples": "Eliminar archivos de muestra",
  "settings.categoriesCard.samples.hint":
    "Elimina los archivos de muestra y de prueba mucho más pequeños que el vídeo principal",
  "settings.categoriesCard.samples.followHint":
    "Sigue el valor predeterminado del panel Posprocesamiento. Elimina los archivos de muestra y de prueba mucho más pequeños que el vídeo principal",
  "settings.categoriesCard.hardlink":
    "Crear enlaces físicos de los archivos terminados durante la descarga",
  "settings.categoriesCard.hardlink.notPossible":
    "Ahora no es posible: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Enlaza los archivos verificados que no son archivadores en la carpeta de la tarea dentro de Completadas mientras se descarga el resto; se quitan de nuevo si la tarea falla",
  "settings.categoriesCard.hardlink.followHint":
    "Sigue el valor predeterminado del panel Posprocesamiento. Enlaza los archivos verificados que no son archivadores en la carpeta de la tarea dentro de Completadas mientras se descarga el resto; se quitan de nuevo si la tarea falla",
  "settings.categoriesCard.sbl":
    "Empezar siempre antes que las categorías de menor prioridad",
  "settings.categoriesCard.deleteTitle": "¿Eliminar la categoría {name}?",
  "settings.categoriesCard.deleteButton": "Eliminar categoría",
  "settings.categoriesCard.deleteBody":
    "Las descargas ya terminadas no se tocan. Las descargas en cola o activas de esta categoría se mueven a:",
  "settings.categoriesCard.moveTo": "Mover las descargas en cola a",
  "settings.categoriesCard.defaultCategory": "Categoría predeterminada",
  "settings.clientKeysBox.couldNotCopy": "No se pudo copiar",
  "settings.clientKeysBox.copied": "Clave copiada",
  "settings.clientKeysBox.copyByHand": "Seleccione la clave y cópiela a mano.",
  "settings.clientKeysBox.newKeyFor": "Nueva clave para {name}",
  "settings.clientKeysBox.keyFor": "Clave de {name}",
  "settings.clientKeysBox.shownOnce":
    "Cópiela ahora. Solo se muestra una vez; Gonzo guarda únicamente un hash y no puede volver a mostrarla.",
  "settings.clientKeysBox.copyKey": "Copiar clave",
  "settings.clientKeysBox.apiKey": "Clave de API",
  "settings.clientKeysBox.rotatedHint":
    "La clave anterior dejó de funcionar. Entregue esta a la aplicación.",
  "settings.clientKeysBox.newHint":
    "Entregue esta clave a la aplicación como su clave de API.",
  "settings.clientKeysBox.nameRequired":
    "Indique el nombre de la aplicación que usará esta clave",
  "settings.clientKeysBox.new.title": "Nueva clave",
  "settings.clientKeysBox.new.description":
    "Una clave por aplicación, de modo que cada una se pueda desactivar o rotar por separado.",
  "settings.clientKeysBox.create": "Crear clave",
  "settings.clientKeysBox.app": "Aplicación",
  "settings.clientKeysBox.app.placeholder": "Herramienta o aplicación",
  "settings.clientKeysBox.can": "Permisos",
  "settings.clientKeysBox.couldNotEnable": "No se pudo activar {name}",
  "settings.clientKeysBox.couldNotDisable": "No se pudo desactivar {name}",
  "settings.clientKeysBox.revokedToast": "Se revocó la clave de {name}",
  "settings.clientKeysBox.title": "Claves de API por aplicación",
  "settings.clientKeysBox.sub":
    "Una clave por cliente, para que una aplicación nunca pueda quitar lo que añadió otra. Cada clave solo ve y modifica sus propias tareas, salvo que tenga acceso total.",
  "settings.clientKeysBox.newKey": "Nueva clave",
  "settings.clientKeysBox.what": "las claves de API",
  "settings.clientKeysBox.empty":
    "Aún no hay claves por aplicación. Nueva clave crea la primera.",
  "settings.clientKeysBox.col.app": "Aplicación",
  "settings.clientKeysBox.col.key": "Clave",
  "settings.clientKeysBox.col.can": "Permisos",
  "settings.clientKeysBox.col.lastUsed": "Último uso",
  "settings.clientKeysBox.col.on": "Activa",
  "settings.clientKeysBox.col.actions": "Acciones",
  "settings.clientKeysBox.neverUsed": "nunca usada",
  "settings.clientKeysBox.enable": "Activar {name}",
  "settings.clientKeysBox.rotate": "Rotar {name}",
  "settings.clientKeysBox.revoke": "Revocar {name}",
  "settings.clientKeysBox.rotateTitle": "¿Rotar la clave de {name}?",
  "settings.clientKeysBox.rotateButton": "Rotar clave",
  "settings.clientKeysBox.rotateBody":
    "La clave actual deja de funcionar de inmediato. Hay que entregar la nueva a {name}.",
  "settings.clientKeysBox.revokeTitle": "¿Revocar la clave de {name}?",
  "settings.clientKeysBox.revokeButton": "Revocar clave",
  "settings.clientKeysBox.revokeBody":
    "La clave deja de funcionar de inmediato y no se puede recuperar; cree una nueva si {name} necesita acceso de nuevo.",
  "settings.apiTokensBox.copied": "{what} copiado",
  "settings.apiTokensBox.couldNotCopy": "No se pudo copiar",
  "settings.apiTokensBox.copyByHand": "Seleccione el {what} y cópielo a mano.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Cópielo ahora. Solo se muestra una vez; Gonzo guarda únicamente un hash y no puede volver a mostrarlo.",
  "settings.apiTokensBox.copyToken": "Copiar token",
  "settings.apiTokensBox.apiToken": "Token de API",
  "settings.apiTokensBox.bearerHint":
    "Envíelo como Authorization: Bearer, nunca en la dirección.",
  "settings.apiTokensBox.tryIt": "Pruébelo",
  "settings.apiTokensBox.nameRequired":
    "Indique el nombre de lo que usará este token",
  "settings.apiTokensBox.new.title": "Nuevo token",
  "settings.apiTokensBox.new.description":
    "Un token actúa en su nombre y nunca puede hacer más de lo que permite su rol.",
  "settings.apiTokensBox.create": "Crear token",
  "settings.apiTokensBox.name": "Nombre",
  "settings.apiTokensBox.name.placeholder": "Script o herramienta",
  "settings.apiTokensBox.can": "Permisos",
  "settings.apiTokensBox.viewerHint":
    "Un lector solo puede crear tokens de lectura.",
  "settings.apiTokensBox.expires": "Caduca",
  "settings.apiTokensBox.revokedToast": "Se revocó el token {name}",
  "settings.apiTokensBox.title": "Tokens de API personales",
  "settings.apiTokensBox.sub":
    "Para scripts y herramientas que llaman a la API nativa en su nombre. Cada token tiene un alcance y se puede revocar por separado.",
  "settings.apiTokensBox.everyone": "Tokens de todos",
  "settings.apiTokensBox.newToken": "Nuevo token",
  "settings.apiTokensBox.what": "los tokens de API",
  "settings.apiTokensBox.emptyEveryone":
    "Nadie ha creado un token todavía. Nuevo token crea el primero.",
  "settings.apiTokensBox.emptyMine":
    "Aún no tiene tokens. Nuevo token crea el primero.",
  "settings.apiTokensBox.col.name": "Nombre",
  "settings.apiTokensBox.col.user": "Usuario",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Permisos",
  "settings.apiTokensBox.col.lastUsed": "Último uso",
  "settings.apiTokensBox.col.expires": "Caduca",
  "settings.apiTokensBox.col.actions": "Acciones",
  "settings.apiTokensBox.limitedTo": "limitado a {scope}",
  "settings.apiTokensBox.neverUsed": "nunca usado",
  "settings.apiTokensBox.expired": "caducado",
  "settings.apiTokensBox.revoke": "Revocar {name}",
  "settings.apiTokensBox.revokeTitle": "¿Revocar {name}?",
  "settings.apiTokensBox.revokeButton": "Revocar token",
  "settings.apiTokensBox.revokeBody":
    "El token deja de funcionar de inmediato, y también cualquier flujo de eventos que tenga abierto. No se puede recuperar; cree un token nuevo si algo aún necesita acceso.",
  "settings.destinations.kind.folder": "Carpeta o punto de montaje",
  "settings.destinations.kind.folder.hint":
    "Una carpeta en la que Gonzo puede escribir: un disco local o un recurso compartido NFS o SMB montado en el contenedor",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Transferencia de archivos por SSH, con clave de host fijada",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "FTP simple o FTP sobre TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Un recurso compartido de Windows o Samba, SMB 2 y 3",
  "settings.destinations.kind.s3": "Almacenamiento S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 y otros almacenes compatibles con S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Una colección WebDAV mediante http o https",
  "settings.destinations.err.name": "Póngale un nombre al destino.",
  "settings.destinations.err.number":
    "Introduzca un número entero o déjelo vacío para no poner límite.",
  "settings.destinations.err.path": "Use una ruta absoluta, que empiece por /.",
  "settings.destinations.err.bucket": "Introduzca el nombre del bucket.",
  "settings.destinations.err.accessKey": "Introduzca la clave de acceso.",
  "settings.destinations.err.secretKey": "Introduzca la clave secreta.",
  "settings.destinations.err.url":
    "Introduzca la dirección, por ejemplo https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Introduzca el nombre de host o la dirección del servidor.",
  "settings.destinations.err.port": "El puerto está entre 1 y 65535.",
  "settings.destinations.err.share":
    "Introduzca el nombre del recurso compartido.",
  "settings.destinations.err.username": "Introduzca el nombre de usuario.",
  "settings.destinations.err.password":
    "Introduzca la contraseña o use una clave privada.",
  "settings.destinations.err.privateKey": "Pegue la clave privada.",
  "settings.destinations.keepsBoth":
    "Conserva las {count} más recientes o las de menos de {days} días",
  "settings.destinations.keepsCount": "Conserva las {count} más recientes",
  "settings.destinations.keepsDays": "Conserva las de menos de {days} días",
  "settings.destinations.keepsAll": "Lo conserva todo",
  "settings.destinations.notUploaded": "Aún no subida",
  "settings.destinations.uploaded": "Subida",
  "settings.destinations.failed": "Fallida",
  "settings.destinationsCard.fetched": "Copia de seguridad descargada",
  "settings.destinationsCard.fetchedBody":
    "{name} está en la lista de copias de seguridad; compruébela y restáurela.",
  "settings.destinationsCard.couldNotDownload": "No se pudo descargar",
  "settings.destinationsCard.remote.title": "Copias de seguridad en {name}",
  "settings.destinationsCard.remote.description":
    "Descargue una a la lista de copias de seguridad y restáurela como de costumbre.",
  "settings.destinationsCard.couldNotList":
    "No se pudieron listar las copias de seguridad de allí",
  "settings.destinationsCard.connecting": "Conectando con {name}…",
  "settings.destinationsCard.noneStored":
    "Aún no hay copias de seguridad de Gonzo almacenadas en este destino.",
  "settings.destinationsCard.remote.newestFirst":
    "Copias de seguridad en {name}, las más recientes primero",
  "settings.destinationsCard.col.file": "Archivo",
  "settings.destinationsCard.col.made": "Creada",
  "settings.destinationsCard.col.size": "Tamaño",
  "settings.destinationsCard.col.kind": "Tipo",
  "settings.destinationsCard.col.actions": "Acciones",
  "settings.destinationsCard.restore": "Restaurar",
  "settings.destinationsCard.download": "Descargar",
  "settings.destinationsCard.restoreFile": "Restaurar {name}",
  "settings.destinationsCard.downloadFile": "Descargar {name}",
  "settings.destinationsCard.uploadStarted": "Subida iniciada",
  "settings.destinationsCard.uploadStartedBody":
    "Se está copiando la copia de seguridad más reciente a {name}.",
  "settings.destinationsCard.couldNotUpload": "No se pudo subir",
  "settings.destinationsCard.removed": "Destino quitado",
  "settings.destinationsCard.couldNotRemove": "No se pudo quitar",
  "settings.destinationsCard.title": "Destinos remotos",
  "settings.destinationsCard.sub":
    "Cada copia de seguridad se copia aquí después de escribirse, para que perder un disco no se lleve también las copias.",
  "settings.destinationsCard.add": "Añadir destino",
  "settings.destinationsCard.what": "los destinos",
  "settings.destinationsCard.empty":
    "No hay destinos remotos. Añada un destino SFTP, FTP, SMB, S3, WebDAV o una carpeta montada para guardar copias fuera de este servidor.",
  "settings.destinationsCard.col.destination": "Destino",
  "settings.destinationsCard.col.type": "Tipo",
  "settings.destinationsCard.col.lastUpload": "Última subida",
  "settings.destinationsCard.off": "Desactivado",
  "settings.destinationsCard.uploadNewest":
    "Subir la copia de seguridad más reciente a {name}",
  "settings.destinationsCard.backupsOn": "Copias de seguridad en {name}",
  "settings.destinationsCard.edit": "Editar {name}",
  "settings.destinationsCard.remove": "Quitar {name}",
  "settings.destinationsCard.removeTitle": "¿Quitar {name}?",
  "settings.destinationsCard.removeButton": "Quitar destino",
  "settings.destinationsCard.removeBody":
    "Gonzo deja de copiar copias de seguridad allí. Las copias ya almacenadas en el destino no se eliminan.",
  "settings.destinationEditor.step.connect": "Conectar e iniciar sesión",
  "settings.destinationEditor.step.write": "Escribir un archivo de prueba",
  "settings.destinationEditor.step.read": "Volver a leerlo",
  "settings.destinationEditor.step.delete": "Eliminarlo",
  "settings.destinationEditor.hostKeyFirst":
    "Pruebe primero la conexión: se fija la clave de host que muestre.",
  "settings.destinationEditor.added": "Destino añadido",
  "settings.destinationEditor.savedToast": "Destino guardado",
  "settings.destinationEditor.addTitle": "Añadir destino",
  "settings.destinationEditor.editTitle": "Editar destino · {name}",
  "settings.destinationEditor.couldNotSave": "No se pudo guardar el destino",
  "settings.destinationEditor.name": "Nombre",
  "settings.destinationEditor.name.placeholder": "NAS, bucket externo",
  "settings.destinationEditor.type": "Tipo",
  "settings.destinationEditor.folder": "Carpeta",
  "settings.destinationEditor.folder.hint":
    "Para NFS, monte la exportación en el contenedor (un volumen de Docker o de Kubernetes) y elija aquí el punto de montaje",
  "settings.destinationEditor.host": "Host",
  "settings.destinationEditor.port": "Puerto",
  "settings.destinationEditor.share": "Recurso compartido",
  "settings.destinationEditor.domain": "Dominio",
  "settings.destinationEditor.optional": "Opcional",
  "settings.destinationEditor.userName": "Nombre de usuario",
  "settings.destinationEditor.userName.ftpHint": "Vacío para un acceso anónimo",
  "settings.destinationEditor.dirInShare":
    "Directorio en el recurso compartido",
  "settings.destinationEditor.dir": "Directorio",
  "settings.destinationEditor.dir.hint": "Se crea si no existe",
  "settings.destinationEditor.signInWith": "Iniciar sesión con",
  "settings.destinationEditor.auth.password": "Contraseña",
  "settings.destinationEditor.auth.key": "Clave privada",
  "settings.destinationEditor.password": "Contraseña",
  "settings.destinationEditor.password.stored":
    "Almacenada; escriba una nueva para sustituirla",
  "settings.destinationEditor.keyPassphrase": "Frase de contraseña de la clave",
  "settings.destinationEditor.keyPassphrase.hint":
    "Solo cuando la clave está cifrada",
  "settings.destinationEditor.privateKey": "Clave privada",
  "settings.destinationEditor.privateKey.stored":
    "Almacenada; pegue una nueva clave para sustituirla",
  "settings.destinationEditor.privateKey.hint":
    "Se almacena como secreto y no se vuelve a mostrar",
  "settings.destinationEditor.pinned": "Clave de host fijada",
  "settings.destinationEditor.forget": "Olvidar",
  "settings.destinationEditor.notPinned":
    "Aún no fijada. Pruebe la conexión: la clave que muestre el servidor se fija y, a partir de entonces, se rechaza una clave distinta.",
  "settings.destinationEditor.security": "Seguridad",
  "settings.destinationEditor.tls.none": "Ninguna (FTP simple)",
  "settings.destinationEditor.tls.explicit": "TLS explícito (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "TLS implícito (FTPS, puerto 990)",
  "settings.destinationEditor.tls.plainHint":
    "El FTP simple envía la contraseña sin cifrar",
  "settings.destinationEditor.tls.checkedHint":
    "El certificado se comprueba con las raíces del sistema",
  "settings.destinationEditor.endpoint": "Endpoint",
  "settings.destinationEditor.endpoint.hint":
    "Vacío para AWS. MinIO, Backblaze B2, Wasabi y Cloudflare R2 tienen el suyo",
  "settings.destinationEditor.region": "Región",
  "settings.destinationEditor.region.hint": "auto para Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Prefijo",
  "settings.destinationEditor.prefix.hint":
    "Las copias de seguridad van bajo este prefijo de clave",
  "settings.destinationEditor.accessKey": "Clave de acceso",
  "settings.destinationEditor.secretKey": "Clave secreta",
  "settings.destinationEditor.pathStyle": "Direccionamiento por ruta",
  "settings.destinationEditor.address": "Dirección",
  "settings.destinationEditor.address.hint":
    "La colección en la que se guardan las copias de seguridad; se crea si falta",
  "settings.destinationEditor.certPin": "Certificado fijado",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 del certificado del servidor",
  "settings.destinationEditor.certPin.hint":
    "Opcional: confiar solo en este certificado, para un servidor con uno autofirmado",
  "settings.destinationEditor.skipVerify": "No verificar el certificado",
  "settings.destinationEditor.skipVerify.hint":
    "Cualquiera en la red podrá entonces leer el tráfico",
  "settings.destinationEditor.keepNewest": "Conservar las más recientes",
  "settings.destinationEditor.noLimit": "Sin límite",
  "settings.destinationEditor.keepNewest.hint": "Copias de seguridad",
  "settings.destinationEditor.keepFor": "Conservar durante",
  "settings.destinationEditor.keepFor.hint":
    "Días. Si se definen ambos, una copia se conserva cuando cualquiera de los dos la conserva",
  "settings.destinationEditor.retention.proxy":
    "La retención elimina solo los archivos de copia de seguridad propios de Gonzo que haya allí, nunca el más reciente ni la copia hecha antes de una actualización. Este destino pasa por el proxy de salida.",
  "settings.destinationEditor.retention.folder":
    "La retención elimina solo los archivos de copia de seguridad propios de Gonzo que haya allí, nunca el más reciente ni la copia hecha antes de una actualización. En una carpeta se escribe directamente.",
  "settings.destinationEditor.retention.direct":
    "La retención elimina solo los archivos de copia de seguridad propios de Gonzo que haya allí, nunca el más reciente ni la copia hecha antes de una actualización. Este destino se conecta directamente; el proxy de salida no se aplica.",
  "settings.destinationEditor.enabled": "Activado",
  "settings.destinationEditor.beforeUpgrade":
    "Subir también la copia de seguridad hecha antes de una actualización",
  "settings.destinationEditor.testing": "Probando…",
  "settings.destinationEditor.testConnection": "Probar conexión",
  "settings.destinationEditor.testResult": "Resultado de la prueba de conexión",
  "settings.destinationEditor.works":
    "El destino funciona: se escribió un archivo de prueba, se volvió a leer y se eliminó.",
  "settings.destinationEditor.hostKeyPinned":
    "La clave de host {key} está fijada.",
  "settings.destinationEditor.hostKeyShown": "Clave de host {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "La clave de host del servidor cambió",
  "settings.destinationEditor.hostKeyChanged.body":
    "Presentó una clave distinta de la fijada. Si reinstaló el servidor, fije la nueva clave; de lo contrario, alguien podría estar interceptando la conexión.",
  "settings.destinationEditor.pinNewKey": "Fijar la nueva clave",
  "settings.destinationEditor.certNotTrusted": "Certificado no confiable",
  "settings.destinationEditor.certNotTrusted.body":
    "El certificado del servidor tiene el SHA-256 {fingerprint}. Si es el que espera, fíjelo para confiar en él.",
  "settings.destinationEditor.pinCert": "Fijar este certificado",
  "settings.downloadsPane.couldNotLoad": "No se pudo cargar",
  "settings.downloadsPane.couldNotLoadLimit": "No se pudo cargar el límite",
  "settings.downloadsPane.limitError":
    "Introduzca un número, 0 o más. 0 significa sin límite.",
  "settings.downloadsPane.limitRemoved": "Límite de ancho de banda quitado",
  "settings.downloadsPane.limitSaved": "Límite de ancho de banda guardado",
  "settings.downloadsPane.bandwidth.title": "Límite de ancho de banda",
  "settings.downloadsPane.bandwidth.description":
    "Lo máximo que pueden usar todas las descargas juntas. Una regla de programación o el botón de pausa lo cambian durante un tiempo; la programación vuelve a tomar el control en su siguiente hora.",
  "settings.downloadsPane.bandwidth.save": "Guardar límite de ancho de banda",
  "settings.speedLimits.title": "Límites por protocolo",
  "settings.speedLimits.description":
    "Cada protocolo puede tener un límite por debajo del límite global de arriba, que rige para todos juntos: un límite superior se reduce a ese valor, y un protocolo sin límite queda sujeto a él. La subida de BitTorrent no es una descarga, así que el límite global no la restringe. 0 significa sin límite.",
  "settings.speedLimits.alt": "{name}, alternativa",
  "settings.speedLimits.altGlobal": "Límite global, alternativa",
  "settings.speedLimits.altOn": "Velocidades alternativas",
  "settings.speedLimits.altOn.hint":
    "Mientras están activadas, los valores alternativos sustituyen a los normales donde se han definido (por encima de 0). Una regla de la programación puede activarlas a ciertas horas del día.",
  "settings.speedLimits.hint": "Se aplica a cada cifra de arriba.",
  "settings.speedLimits.save": "Guardar los límites por protocolo",
  "settings.speedLimits.saved": "Límites por protocolo guardados",
  "settings.speedLimits.couldNotLoad":
    "No se pudieron cargar los límites por protocolo",
  "settings.downloadsPane.limit": "Límite",
  "settings.downloadsPane.limit.hint": "0 significa sin límite.",
  "settings.downloadsPane.unit": "Unidad",
  "settings.downloadsPane.cancelSaved": "Comportamiento al cancelar guardado",
  "settings.downloadsPane.cancel.title": "Cuando se cancela una descarga",
  "settings.downloadsPane.cancel.save": "Guardar comportamiento al cancelar",
  "settings.downloadsPane.files": "Archivos descargados",
  "settings.downloadsPane.files.hint":
    "Se aplica cuando la solicitud de cancelación no elige. Las descargas terminadas nunca se tocan.",
  "settings.downloadsPane.files.retain":
    "Conservar los archivos ya descargados",
  "settings.downloadsPane.files.delete": "Eliminar los archivos ya descargados",
  "settings.downloadsPane.delayError":
    "Introduzca un número entero de minutos, de 0 a 1440.",
  "settings.downloadsPane.delayOff":
    "Las publicaciones muy recientes ya no se retienen",
  "settings.downloadsPane.delaySaved": "Retraso de propagación guardado",
  "settings.downloadsPane.delay.title": "Retener publicaciones muy recientes",
  "settings.downloadsPane.delay.description":
    "Una tarea cuyo artículo más reciente se publicó hace menos de este tiempo espera en la cola, para que todos los servidores lo tengan antes de que empiece la descarga. La cola muestra cuándo empieza. La prioridad Forzar y Forzar inicio omiten la espera.",
  "settings.downloadsPane.delay.save": "Guardar retraso de propagación",
  "settings.downloadsPane.delay": "Retraso de propagación (minutos)",
  "settings.downloadsPane.delay.hint": "0 no retiene nada",
  "settings.downloadsPane.jobsError": "Introduzca un número entero de 1 a 8.",
  "settings.downloadsPane.jobsSaved": "Tareas descargadas a la vez guardadas",
  "settings.downloadsPane.jobs.title": "Tareas descargadas a la vez",
  "settings.downloadsPane.jobs.description":
    "Cuántas tareas se descargan a la vez, en el orden de la cola. Solo cuentan las tareas que usan conexiones: una tarea que no ha recibido ningún dato durante unos segundos está detenida y deja de contar hasta que vuelva a hacerlo, de modo que siempre hay hasta este número de tareas productivas. Sea cual sea el número, la siguiente tarea también empieza por sí sola cuando las conexiones de un servidor quedan inactivas durante unos segundos porque las tareas en curso no tienen nada más que obtener de él, así que una tarea lenta o detenida nunca bloquea la cola. Los límites de conexiones del servidor rigen para todas las tareas en conjunto, y la tarea que va por delante en la cola obtiene las conexiones primero.",
  "settings.downloadsPane.jobs.save": "Guardar tareas a la vez",
  "settings.downloadsPane.jobs": "Tareas descargadas a la vez",
  "settings.downloadsPane.jobs.hint": "De 1 a 8; el valor predeterminado es 1",
  "settings.downloadsPane.hopelessSaved": "Guardado",
  "settings.downloadsPane.hopeless.title": "Tareas que no pueden completarse",
  "settings.downloadsPane.hopeless.description":
    "Cuando faltan en todos los servidores más artículos de los que pueden reparar los datos de recuperación de la tarea, la tarea se detiene y falla de inmediato en lugar de descargar el resto. Los archivos descargados hasta entonces se conservan para un reintento.",
  "settings.downloadsPane.hopeless":
    "Hacer fallar las tareas que no pueden completarse",
  "settings.downloadsPane.hopeless.hint":
    "Activado de forma predeterminada, como fail_hopeless_jobs de SABnzbd. Hasta 5 artículos que faltan nunca detienen una tarea.",
  "settings.downloadsPane.wholeError": "Introduzca un número entero, 0 o más.",
  "settings.downloadsPane.retentionSaved": "Retención del historial guardada",
  "settings.downloadsPane.retention.title": "Retención del historial",
  "settings.downloadsPane.retention.description":
    "Las entradas antiguas se quitan del Historial automáticamente. Los archivos descargados en su carpeta de completadas nunca se eliminan. 0 lo conserva todo.",
  "settings.downloadsPane.retention.save": "Guardar retención del historial",
  "settings.downloadsPane.keepDays": "Conservar entradas durante (días)",
  "settings.downloadsPane.keepDays.hint":
    "Las entradas más antiguas se eliminan",
  "settings.downloadsPane.keepCount": "Conservar como máximo (entradas)",
  "settings.downloadsPane.keepCount.hint":
    "Las entradas más antiguas se eliminan primero",
  "settings.downloadsPane.web.title": "Descargas de archivos web",
  "settings.downloadsPane.web.description":
    "Los enlaces añadidos como archivos web se descargan por HTTP o HTTPS, en varias partes a la vez cuando el servidor lo permite. El límite de ancho de banda de arriba también se aplica a ellos.",
  "settings.downloadsPane.web.save": "Guardar ajustes de archivos web",
  "settings.downloadsPane.web.saved": "Ajustes de archivos web guardados",
  "settings.downloadsPane.web.conns": "Conexiones por host",
  "settings.downloadsPane.web.conns.hint":
    "Abiertas a la vez con un host, entre todas las tareas.",
  "settings.downloadsPane.web.connsError":
    "Introduce un número entero de 1 a 16.",
  "settings.downloadsPane.sites.title":
    "Credenciales de sitios de archivos web",
  "settings.downloadsPane.sites.description":
    "Encabezados y una cookie que se envían a un sitio cuando se descarga un archivo web de él, por ejemplo un encabezado Authorization. Solo van a ese sitio. Aquí se muestran enmascarados; enmascarar no es cifrar.",
  "settings.downloadsPane.sites.none": "Ningún sitio tiene credenciales.",
  "settings.downloadsPane.sites.summary":
    "Encabezados: {headers} · Cookie: {cookie, select, yes {definida} other {ninguna}}",
  "settings.downloadsPane.sites.remove": "Quitar",
  "settings.downloadsPane.sites.removeAria":
    "Quitar las credenciales de {host}",
  "settings.downloadsPane.sites.removed": "Credenciales quitadas",
  "settings.downloadsPane.sites.saved": "Credenciales guardadas",
  "settings.downloadsPane.sites.host": "Sitio",
  "settings.downloadsPane.sites.host.hint":
    "Un nombre de host como files.example.org, con el puerto si no es el predeterminado. Guardar de nuevo un sitio sustituye sus credenciales.",
  "settings.downloadsPane.sites.hostError":
    "Introduce el nombre de host del sitio.",
  "settings.downloadsPane.sites.headers": "Encabezados",
  "settings.downloadsPane.sites.headers.hint":
    "Uno por línea, como Nombre: valor",
  "settings.downloadsPane.sites.headerError":
    "Escribe cada encabezado como Nombre: valor.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Por ejemplo session=abc123",
  "settings.downloadsPane.sites.save": "Guardar credenciales",
  "settings.debridRules.title": "Reglas de enrutamiento",
  "settings.debridRules.description":
    "Las reglas deciden, por orden, adónde va una descarga. Gana la primera regla que coincide; una descarga a la que no se aplica ninguna regla sigue el ajuste de su categoría.",
  "settings.debridRules.none":
    "Aún no hay reglas. Cada descarga sigue el ajuste de su categoría.",
  "settings.debridRules.matchesAll": "Coincide con todas las descargas",
  "settings.debridRules.off": "desactivada",
  "settings.debridRules.up": "Subir",
  "settings.debridRules.down": "Bajar",
  "settings.debridRules.edit": "Editar",
  "settings.debridRules.remove": "Eliminar",
  "settings.debridRules.upAria": "Subir la regla {name}",
  "settings.debridRules.downAria": "Bajar la regla {name}",
  "settings.debridRules.editAria": "Editar la regla {name}",
  "settings.debridRules.removeAria": "Eliminar la regla {name}",
  "settings.debridRules.add": "Añadir una regla",
  "settings.debridRules.formAria": "Regla de enrutamiento",
  "settings.debridRules.name": "Nombre",
  "settings.debridRules.nameError": "Ponle un nombre a la regla.",
  "settings.debridRules.numberError":
    "Los tamaños y las esperas son números a partir de 0.",
  "settings.debridRules.enabled": "La regla está activa",
  "settings.debridRules.categories": "Categorías",
  "settings.debridRules.list.hint":
    "Separados por comas. Vacío coincide con todo.",
  "settings.debridRules.minSize": "Tamaño mínimo (GiB)",
  "settings.debridRules.maxSize": "Tamaño máximo (GiB)",
  "settings.debridRules.size.hint":
    "Vacío o 0 significa sin límite. Una descarga de tamaño desconocido no coincide con un límite de tamaño.",
  "settings.debridRules.indexers": "Indexadores o feeds",
  "settings.debridRules.trackers": "Trackers",
  "settings.debridRules.trackers.hint":
    "Nombres de host separados por comas; un subdominio también coincide.",
  "settings.debridRules.kinds": "Tipo de descarga",
  "settings.debridRules.kind.torrent_file": "Archivo .torrent",
  "settings.debridRules.kind.magnet": "Enlace magnet",
  "settings.debridRules.kind.hoster_link": "Enlace a un alojador de archivos",
  "settings.debridRules.send": "Enviar a",
  "settings.debridRules.send.follow": "La cuenta de la categoría",
  "settings.debridRules.send.accounts": "Estas cuentas debrid",
  "settings.debridRules.send.direct": "Ninguna cuenta debrid (directo)",
  "settings.debridRules.account": "Cuenta {n}",
  "settings.debridRules.noAccount": "Ninguna",
  "settings.debridRules.onlyCached": "Solo si está en caché",
  "settings.debridRules.onlyCached.hint":
    "Usar la cuenta solo para lo que el servicio tiene en caché; lo demás sigue los pasos de abajo o el cliente BitTorrent.",
  "settings.debridRules.routes": "Pasos",
  "settings.debridRules.routes.follow": "Los pasos de la categoría",
  "settings.debridRules.wait":
    "Espera máxima para un elemento que no está en caché (minutos)",
  "settings.debridRules.wait.hint":
    "Pasado ese tiempo la tarea pasa al siguiente paso, o falla si no queda ninguno. Con 0 se usa el valor predeterminado de abajo.",
  "settings.debridRules.saveRule": "Guardar regla",
  "settings.debridRules.cancel": "Cancelar",
  "settings.debridRules.saved": "Reglas de enrutamiento guardadas",
  "settings.debridRules.defaultWait": "Espera máxima predeterminada (minutos)",
  "settings.debridRules.defaultWait.hint":
    "Para un elemento que el servicio tiene que obtener por su cuenta. Con 0 espera todo lo que tarde el servicio.",
  "settings.debridRules.saveWait": "Guardar la espera predeterminada",
  "settings.debridRules.testTitle": "Probar una descarga de ejemplo",
  "settings.debridRules.sample.category": "Categoría de ejemplo",
  "settings.debridRules.sample.size": "Tamaño de ejemplo (GiB)",
  "settings.debridRules.sample.indexer": "Indexador de ejemplo",
  "settings.debridRules.sample.tracker": "Tracker de ejemplo",
  "settings.debridRules.test": "Probar las reglas",
  "settings.debridRules.testBad": "No se pudieron probar las reglas",
  "settings.debridRules.result.rule": "Regla {position}: {name}",
  "settings.debridRules.result.category":
    "Ninguna regla coincide: se aplica el ajuste de la categoría.",
  "settings.debridRules.result.none":
    "Ninguna regla coincide y no se aplica ninguna cuenta debrid.",
  "settings.debridRules.result.accounts": "Cuentas: {list}",
  "settings.debridRules.result.wait": "espera {minutes} min como máximo",
  "settings.debridRules.cache.any": "Cualquiera",
  "settings.debridRules.cache.cached": "En caché",
  "settings.debridRules.cache.not_cached": "No está en caché",
  "settings.debridRules.cache.unknown": "No se puede saber",
  "settings.debridRules.route.debrid": "enviado al servicio debrid",
  "settings.debridRules.route.torrent": "Cliente BitTorrent",
  "settings.debridRules.route.refuse": "rechazado",
  "settings.debrid.title": "Cuentas debrid",
  "settings.debrid.description":
    "Un servicio debrid obtiene un torrent, un enlace magnet o un enlace de alojamiento por su lado y da a Gonzo enlaces HTTPS para descargar. No hace falta ningún puerto de entrada y los pares nunca ven tu dirección. Lo que descargas es responsabilidad tuya y está sujeto a las condiciones de cada servicio.",
  "settings.debrid.none": "Aún no hay cuentas debrid.",
  "settings.debrid.name": "Nombre",
  "settings.debrid.service": "Servicio",
  "settings.debrid.token": "Token de API",
  "settings.debrid.token.hint":
    "Cópialo de la página de cuenta del servicio. Se guarda como secreto: se muestra enmascarado, queda fuera de los registros y del diagnóstico, y solo se incluye en una copia de seguridad en su entrada sellada.",
  "settings.debrid.nameError": "Escribe un nombre para la cuenta.",
  "settings.debrid.tokenError": "Introduce el token de API.",
  "settings.debrid.save": "Añadir cuenta",
  "settings.debrid.saved": "Cuenta debrid añadida",
  "settings.debrid.removed": "Cuenta debrid eliminada",
  "settings.debrid.remove": "Eliminar",
  "settings.debrid.removeAria": "Eliminar la cuenta debrid {name}",
  "settings.debrid.test": "Probar",
  "settings.debrid.testAria": "Probar la cuenta debrid {name}",
  "settings.debrid.testToken": "Probar token",
  "settings.debrid.testOk": "{service} aceptó el token",
  "settings.debrid.testBody": "Cuenta {user}. {plan}",
  "settings.debrid.testPremium": "Premium hasta {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Sin suscripción premium activa.",
  "settings.debrid.testBad": "No se aceptó el token",
  "settings.clientKeysBox.owner": "Pertenece a",
  "settings.clientKeysBox.owner.none": "Nadie: una clave global",
  "settings.clientKeysBox.owner.hint":
    "Las tareas que añada esta clave son suyas, y la clave solo ve sus tareas.",
  "settings.clientKeysBox.owner.noneHint":
    "Una clave global ve todas las tareas y añade tareas del sistema.",
  "settings.clientKeysBox.ownedBy": "Pertenece a {name}",
  "settings.torrentNet.title": "Red de torrents",
  "settings.torrentNet.description":
    "Desde dónde sale el tráfico de torrents. Los pares y los trackers ven la dirección de la que procede. Vincúlalo a una interfaz VPN o a un proxy SOCKS5 para mantener tu dirección fuera del enjambre; si ese camino cae, los torrents se detienen al instante (kill switch).",
  "settings.torrentNet.mode": "Ruta",
  "settings.torrentNet.mode.direct": "Ruta predeterminada (dirección expuesta)",
  "settings.torrentNet.mode.interface": "Interfaz de red (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "El tráfico de torrents usa la ruta predeterminada de este equipo y expone su dirección a cada par y tracker. Elige una interfaz o un proxy, o ejecuta Gonzo detrás de un contenedor VPN.",
  "settings.torrentNet.interface": "Interfaz",
  "settings.torrentNet.interface.choose": "Elige una interfaz",
  "settings.torrentNet.interface.up": "activa",
  "settings.torrentNet.interface.down": "inactiva",
  "settings.torrentNet.interface.saved": "{name} (no se encuentra aquí)",
  "settings.torrentNet.interface.hint":
    "Los sockets, las conexiones con pares, la DHT y los trackers se vinculan a la dirección de esta interfaz. Si cae o pierde su dirección, los torrents se detienen.",
  "settings.torrentNet.proxy": "Dirección SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Los pares y los trackers HTTP pasan por el proxy. La DHT, uTP y los trackers UDP están desactivados y nada escucha conexiones entrantes en este modo. La contraseña se guarda como secreto y se muestra enmascarada.",
  "settings.torrentNet.status.direct":
    "El tráfico de torrents usa la ruta predeterminada (dirección expuesta).",
  "settings.torrentNet.status.up": "Vinculado a {route}.",
  "settings.torrentNet.status.down":
    "Kill switch activo: los torrents están en pausa. {reason}. Continúan solos cuando el camino vuelva.",
  "settings.torrentNet.port": "Puerto de escucha",
  "settings.torrentNet.port.hint":
    "TCP y UDP, de 1024 a 65535. Redirígelo tú en el router o la VPN, o activa abajo la asignación automática.",
  "settings.torrentNet.port.provisioned":
    "Lo fija GONZO_TORRENT_PORT en el contenedor. Publica este puerto en ambos lados de la asignación, TCP y UDP (por ejemplo 51413:51413 y 51413:51413/udp); cámbialo allí.",
  "settings.torrentNet.portMapping": "Asignar el puerto con UPnP y NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Desactivado por defecto. Solo para la ruta predeterminada; con interfaz o proxy no tiene efecto.",
  "settings.torrentNet.checkPort": "Comprobar puerto",
  "settings.torrentNet.check.listening":
    "El puerto {port} está abierto en este equipo: el cliente de torrents escucha en él.",
  "settings.torrentNet.check.free":
    "El puerto {port} está libre y puede usarse. El cliente arranca con el primer torrent.",
  "settings.torrentNet.check.in_use": "El puerto {port} lo usa otro programa.",
  "settings.torrentNet.check.no_listener":
    "En modo SOCKS5 nada escucha, así que no hay puerto que comprobar.",
  "settings.torrentNet.check.path_down":
    "El camino de red está caído, así que no hay nada vinculado.",
  "settings.torrentNet.check.cannot_bind":
    "El puerto {port} no se puede vincular aquí.",
  "settings.torrentNet.check.external":
    "Esta comprobación no llama a ningún servicio externo, así que no puede saber si el puerto está abierto desde internet. Para eso use la prueba desde internet.",
  "settings.torrentNet.check.inbound":
    "Se han visto {count} conexiones entrantes de pares.",
  "settings.torrentNet.external": "Probar desde internet",
  "settings.torrentNet.external.hint":
    "Pide a un servicio externo que se conecte a su puerto. No se envía nada hasta que pulse el botón.",
  "settings.torrentNet.external.socks5":
    "No disponible en modo SOCKS5: nada escucha.",
  "settings.torrentNet.external.service": "Servicio de prueba del puerto",
  "settings.torrentNet.external.service.hint":
    "Dirección de un servicio externo que se conecta a su puerto. {placeholder} marca dónde va el puerto. Vacío usa el valor predeterminado.",
  "settings.torrentNet.external.confirm.title":
    "¿Probar el puerto desde internet?",
  "settings.torrentNet.external.confirm.body":
    "Para probar el puerto, Gonzo pide a {host}, un servicio externo, que se conecte a su dirección pública en el puerto {port}. {host} conoce su dirección pública y ese puerto. La petición sale por el mismo camino que el tráfico torrent. No se envía nada hasta que lo confirme, y se le preguntará de nuevo si cambia el servicio.",
  "settings.torrentNet.external.confirm.ok": "Probar con {host}",
  "settings.torrentNet.external.open":
    "El puerto {port} está abierto desde internet. Dirección probada: {address}.",
  "settings.torrentNet.external.closed":
    "El puerto {port} está cerrado desde internet. Dirección probada: {address}. Revise la redirección de puertos de su router o VPN.",
  "settings.torrentNet.external.notTested": "No se pudo probar: {reason}",
  "settings.torrentNet.external.reason.socks5": "en modo SOCKS5 nada escucha.",
  "settings.torrentNet.external.reason.path_down":
    "el camino de red está caído ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "no hay ningún torrent en marcha, así que nada ocupa el puerto. Inicie un torrent y vuelva a probar.",
  "settings.torrentNet.external.reason.bad_url":
    "la dirección del servicio no es utilizable.",
  "settings.torrentNet.external.reason.unreached":
    "no se pudo contactar con {host}.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} dio una respuesta que Gonzo no entiende.",
  "settings.torrentNet.save": "Guardar la red de torrents",
  "settings.torrentNet.saved": "Red de torrents guardada",
  "settings.categoriesCard.seedRatio": "Límite de ratio de siembra",
  "settings.categoriesCard.seedRatio.hint":
    "Los torrents terminados de esta categoría dejan de sembrar con este ratio (subido / tamaño) y se elimina su copia de siembra. 0 es sin límite; vacío sigue el ajuste de Descargas.",
  "settings.categoriesCard.seedRatio.error":
    "Introduce un ratio de 0 a 1000, o déjalo vacío",
  "settings.categoriesCard.seedMinutes":
    "Límite de tiempo de siembra (minutos)",
  "settings.categoriesCard.seedMinutes.hint":
    "Los torrents terminados de esta categoría dejan de sembrar pasado este tiempo desde su publicación. 0 es sin límite; vacío sigue el ajuste de Descargas.",
  "settings.categoriesCard.seedMinutes.error":
    "Introduce minutos enteros, o déjalo vacío",
  "settings.categoriesCard.seedFollow": "Ajuste de Descargas",
  "settings.downloadsPane.seeding.title": "Siembra de torrents",
  "settings.downloadsPane.seeding.description":
    "Un torrent terminado se publica como cualquier descarga y sigue subiendo desde sus propios archivos hasta alcanzar un límite; entonces esos archivos se eliminan. La copia publicada nunca se toca. Una categoría puede fijar sus propios límites.",
  "settings.downloadsPane.seeding.enabled":
    "Seguir sembrando los torrents terminados",
  "settings.downloadsPane.seeding.enabled.hint":
    "Desactivado: un torrent terminado se publica y se detiene.",
  "settings.downloadsPane.seeding.ratio": "Límite de ratio",
  "settings.downloadsPane.seeding.ratio.hint":
    "Detener con este ratio (subido / tamaño). 0 es sin límite.",
  "settings.downloadsPane.seeding.minutes":
    "Límite de tiempo de siembra (minutos)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Detener pasado este tiempo desde la publicación. 0 es sin límite.",
  "settings.downloadsPane.seeding.save": "Guardar los ajustes de siembra",
  "settings.downloadsPane.seeding.saved": "Ajustes de siembra guardados",
  "settings.downloadsPane.seeding.ratioError": "Introduce un ratio de 0 a 1000",
  "settings.downloadsPane.seeding.minutesError": "Introduce minutos enteros",
  "settings.debrid.state.ok": "Funciona",
  "settings.debrid.state.unknown": "Aún sin comprobar",
  "settings.debrid.state.refused": "Token rechazado",
  "settings.debrid.state.expired": "Sin premium",
  "settings.debrid.state.down": "Servicio con fallos",
  "settings.debrid.state.rateLimited": "Límite de peticiones",
  "settings.debrid.state.full": "Todas las ranuras en uso",
  "settings.debrid.premiumUntil":
    "Premium hasta el {date}: {days, plural, one {queda # día} other {quedan # días}}.",
  "settings.debrid.premiumEnded": "El premium terminó el {date}.",
  "settings.debrid.premiumNone": "Sin premium activo.",
  "settings.debrid.premiumSoon": "El premium termina pronto",
  "settings.debrid.slotsUsed": "{used} de {slots} ranuras en uso",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# tarea en curso} other {# tareas en curso}} en esta cuenta",
  "settings.debrid.backoff": "Gonzo volverá a probar esta cuenta a las {time}.",
  "settings.debrid.errors": "Errores recientes",
  "settings.debrid.slots": "Ranuras",
  "settings.debrid.slots.hint":
    "Cuántas tareas pueden ejecutarse a la vez en esta cuenta; 0 no fija ningún límite de Gonzo. Una cuenta llena se omite cuando una categoría con varias cuentas elige una.",
  "settings.debrid.slotsAria": "Ranuras de la cuenta debrid {name}",
  "settings.debrid.slotsError": "Introduce un número entero de 0 a 1000.",
  "settings.categoriesCard.debrid.fallback": "Cuenta de reserva {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Una tarea va a la primera cuenta que funciona y tiene una ranura libre. Si una cuenta falla antes de que empiece la descarga, la tarea pasa a la siguiente.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Quitar esta cuenta de reserva",
  "settings.categoriesCard.debrid.fallback.add": "Añadir una cuenta de reserva",
  "settings.categoriesCard.debrid.fallback.pick": "Elige una cuenta",
  "settings.debrid.premiumUnknown":
    "El servicio no indica cuándo termina el premium.",
  "settings.panes.protocols": "Protocolos",
  "settings.panes.arr": "Sonarr y Radarr",
  "settings.panes.notify": "Notificaciones y webhooks",
} satisfies Record<keyof typeof settingsA, string>;
