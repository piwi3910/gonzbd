import type { settingsB } from "../en/settingsB.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSettingsB = {
  "settings.import.neverMigrated": "Nunca se migra, por diseño",
  "settings.import.queueAndHistory": "Cola e historial",
  "settings.import.summaryMore": "{list}, {count} más",
  "settings.importPage.backupMade":
    "Antes se creó una copia de seguridad llamada {name}. ",
  "settings.importPage.cancel": "Cancelar importación",
  "settings.importPage.changeHost":
    "Cambie el host en las aplicaciones que usan la API por este para que usen Gonzo.",
  "settings.importPage.check.connected": "Conectado.",
  "settings.importPage.check.failed": "Fallido.",
  "settings.importPage.check.ok": "Correcto.",
  "settings.importPage.check.problem": "Problema.",
  "settings.importPage.check.skipped": "Omitido.",
  "settings.importPage.checks.folders": "Comprobaciones de carpetas",
  "settings.importPage.checks.servers":
    "Comprobaciones de conexión de servidores",
  "settings.importPage.chooseFile": "Elija primero su archivo sabnzbd.ini.",
  "settings.importPage.col.item": "Elemento",
  "settings.importPage.col.outcome": "Resultado",
  "settings.importPage.eyebrow": "Configuración",
  "settings.importPage.finished": "Importación finalizada.",
  "settings.importPage.imported": "Lo que se importó",
  "settings.importPage.kind.apiKey": "Clave de API",
  "settings.importPage.kind.category": "Categoría",
  "settings.importPage.kind.folder": "Carpeta",
  "settings.importPage.kind.rssFeed": "Feed RSS",
  "settings.importPage.kind.server": "Servidor",
  "settings.importPage.kind.speedLimit": "Límite de velocidad",
  "settings.importPage.last.noRollback":
    "Ya no se puede revertir porque la configuración cambió después.",
  "settings.importPage.last.sub": "Aplicada {when}.",
  "settings.importPage.last.title": "Última importación",
  "settings.importPage.preview": "Vista previa de la importación",
  "settings.importPage.progress": "Progreso",
  "settings.importPage.reading": "Leyendo…",
  "settings.importPage.rollback": "Revertir esta importación",
  "settings.importPage.rollbackFailed": "No se pudo revertir: {error}",
  "settings.importPage.step.apply": "Aplicar",
  "settings.importPage.step.mapPaths": "Asignar rutas",
  "settings.importPage.step.review": "Revisar",
  "settings.importPage.step.upload": "Subir sabnzbd.ini",
  "settings.importPage.sub":
    "No se guarda nada hasta que aplique. Se conserva una copia de reversión de su configuración actual.",
  "settings.importPage.title": "Importar desde SABnzbd",
  "settings.importPage.unavailable.body":
    "La importación de SABnzbd no está disponible en este servidor.",
  "settings.importPage.unavailable.title": "La importación no está disponible",
  "settings.importPage.undo":
    "Deshaga en cualquier momento desde Configuración › Copia de seguridad e importación.",
  "settings.importPage.upload.aria": "Subir sabnzbd.ini",
  "settings.importPage.upload.label":
    "Archivo de configuración de SABnzbd (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Trae servidores, categorías, claves de API, feeds RSS con sus filtros, clasificadores, carpetas y el límite de velocidad desde un archivo sabnzbd.ini. Su cola y su historial no se importan y no se ejecuta ningún script.",
  "settings.importPage.upload.title": "Suba su configuración",
  "settings.importPage.wrong": "Algo salió mal",
  "settings.importReview.all.caption":
    "Cada ajuste de SABnzbd y lo que ocurre con él",
  "settings.importReview.all.summary":
    "Todos los ajustes del archivo ({count})",
  "settings.importReview.apply":
    "Aplicar {count, plural, one {# ajuste} other {# ajustes}}",
  "settings.importReview.categories.aria": "Categorías del archivo",
  "settings.importReview.categories.title": "Categorías",
  "settings.importReview.category.changes": "Cambia {list}",
  "settings.importReview.category.changes.fallback": "la categoría",
  "settings.importReview.category.completeFolder": "(carpeta de completados)",
  "settings.importReview.category.import.aria": "Importar la categoría {name}",
  "settings.importReview.col.action": "Acción",
  "settings.importReview.col.category": "Categoría",
  "settings.importReview.col.check": "Comprobación",
  "settings.importReview.col.connections": "Conexiones",
  "settings.importReview.col.detail": "Detalle",
  "settings.importReview.col.feed": "Feed",
  "settings.importReview.col.folder": "Carpeta",
  "settings.importReview.col.import": "Importar",
  "settings.importReview.col.key": "Clave",
  "settings.importReview.col.mapsTo": "Se asigna a",
  "settings.importReview.col.result": "Resultado",
  "settings.importReview.col.rules": "Reglas",
  "settings.importReview.col.sabPath": "Ruta de SABnzbd",
  "settings.importReview.col.scope": "Ámbito",
  "settings.importReview.col.server": "Servidor",
  "settings.importReview.col.setting": "Ajuste",
  "settings.importReview.col.status": "Estado",
  "settings.importReview.conflicts.title": "Revise esto antes de aplicar",
  "settings.importReview.count.category":
    "{count, plural, one {# categoría} other {# categorías}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# servidor duplicado} other {# servidores duplicados}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# feed RSS} other {# feeds RSS}}",
  "settings.importReview.count.key":
    "{count, plural, one {# clave} other {# claves}}",
  "settings.importReview.count.path":
    "{count, plural, one {# ruta} other {# rutas}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# ruta por asignar} other {# rutas por asignar}}",
  "settings.importReview.count.server":
    "{count, plural, one {# servidor} other {# servidores}}",
  "settings.importReview.dup.addSecond": "Añadir como segunda entrada",
  "settings.importReview.dup.replace": "Reemplazar el actual",
  "settings.importReview.dup.skip": "Omitir, conservar el actual",
  "settings.importReview.endNote":
    "Antes se hace una copia de seguridad de su configuración actual, que aparece en Configuración › Copia de seguridad e importación. Puede deshacer desde allí en cualquier momento.",
  "settings.importReview.failed": "La importación falló",
  "settings.importReview.feed.alreadyHere": "Ya existe como {name}",
  "settings.importReview.feed.alreadyHere.fallback": "un feed",
  "settings.importReview.feed.import.aria": "Importar el feed {name}",
  "settings.importReview.feed.new": "Nuevo",
  "settings.importReview.feed.newOff": "Nuevo, desactivado",
  "settings.importReview.feed.notImported": "No importado, {reason}",
  "settings.importReview.feeds.aria": "Feeds RSS del archivo",
  "settings.importReview.feeds.sub":
    "Las direcciones se ocultan aquí porque contienen la clave de su indexador. Los feeds conservan su estado activado o desactivado, y lo que listan ahora se marca como visto, así que no se descarga nada la primera vez que se ejecutan.",
  "settings.importReview.feeds.title": "Feeds RSS",
  "settings.importReview.importing": "Importando…",
  "settings.importReview.item.changed": "cambiado",
  "settings.importReview.item.supported": "compatible",
  "settings.importReview.key.import.aria": "Importar la clave de {scope}",
  "settings.importReview.key.replaces": "Reemplaza la clave actual",
  "settings.importReview.key.same": "Igual que la actual",
  "settings.importReview.keys.aria": "Claves de API del archivo",
  "settings.importReview.keys.sub":
    "Se conservan para que las aplicaciones que usan la API sigan funcionando cuando cambie su host",
  "settings.importReview.keys.title": "Claves de API",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Estos ajustes de SABnzbd no tienen equivalente en Gonzo o quedan fuera del alcance",
  "settings.importReview.notImported.title": "No importado",
  "settings.importReview.note.noTls": "sin TLS",
  "settings.importReview.note.priority": "prioridad {n}",
  "settings.importReview.note.role": "rol {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "usuario {name}",
  "settings.importReview.nothingSelected": "Nada seleccionado",
  "settings.importReview.path.free": " · {size} libres",
  "settings.importReview.path.mapsTo.aria": "Se asigna a para {path}",
  "settings.importReview.path.notMapped": "Sin asignar",
  "settings.importReview.path.placeholder": "Elija una carpeta",
  "settings.importReview.paths.aria": "Carpetas por asignar",
  "settings.importReview.paths.sub":
    "Las carpetas de SABnzbd son de otra máquina o contenedor. Asigne cada una a una carpeta en la que Gonzo pueda escribir.",
  "settings.importReview.paths.title": "Rutas",
  "settings.importReview.scope.main": "Acceso completo",
  "settings.importReview.scope.nzb": "Solo añadir",
  "settings.importReview.server.addAs": "Añadir como {name}",
  "settings.importReview.server.addFallback":
    "Añadir como respaldo, prioridad {n}",
  "settings.importReview.server.cannotBeImported": "no se puede importar",
  "settings.importReview.server.cannotImport": "No se puede importar",
  "settings.importReview.server.changes": "Cambia {list}",
  "settings.importReview.server.duplicate.aria":
    "Acción para duplicado de {name}",
  "settings.importReview.server.import.aria": "Importar el servidor {name}",
  "settings.importReview.server.matches": "Coincide con {name}",
  "settings.importReview.server.matches.fallback": "un servidor",
  "settings.importReview.server.new": "Nuevo",
  "settings.importReview.servers.aria": "Servidores del archivo",
  "settings.importReview.servers.sub":
    "Las contraseñas siguen ocultas; se importan tal como están",
  "settings.importReview.servers.title": "Servidores",
  "settings.importReview.speed.apply": "Aplicar el límite de velocidad",
  "settings.importReview.speed.noLimit": "sin límite",
  "settings.importReview.speed.none": "ninguno",
  "settings.importReview.speed.sub":
    "El límite de SABnzbd {raw} pasa a ser {limit}",
  "settings.importReview.speed.subCurrent":
    "El límite de SABnzbd {raw} pasa a ser {limit} (actualmente {current})",
  "settings.importReview.speed.title": "Límite de velocidad",
  "settings.importReview.stat.allSupported": "Todo es compatible",
  "settings.importReview.stat.needsDecision": "Requiere una decisión",
  "settings.importReview.stat.notSupported": "No compatible",
  "settings.importReview.stat.nothingWaits": "Nada espera su decisión",
  "settings.importReview.stat.settings": "ajustes",
  "settings.importReview.stat.willImport": "Se importará",
  "settings.importReview.stillSab.body":
    "Importar las claves de API no las traslada. Tras aplicar, cambie el host en cada aplicación por este, o detenga SABnzbd y asigne su puerto a Gonzo.",
  "settings.importReview.stillSab.title":
    "Las aplicaciones que usan la API siguen apuntando a SABnzbd",
  "settings.integrationsPane.addFolder": "Añadir una carpeta adicional",
  "settings.integrationsPane.addMapping": "Añadir otra asignación de ruta",
  "settings.integrationsPane.anotherPath": "Otra ruta",
  "settings.integrationsPane.anotherPath.hint":
    "Gana la ruta de Gonzo que coincida más larga",
  "settings.integrationsPane.clientsSeen": "Clientes detectados",
  "settings.integrationsPane.clientsSeen.hint":
    "Herramientas que llamaron a la API en las últimas {hours} h",
  "settings.integrationsPane.description":
    "Otras herramientas acceden a Gonzo mediante su API en {where}, con la clave que aparece abajo.",
  "settings.integrationsPane.extraFolder": "Carpeta adicional",
  "settings.integrationsPane.extraFolder.n": "Carpeta adicional {n}",
  "settings.integrationsPane.extraFolders":
    "Carpetas adicionales desde las que la API puede añadir archivos",
  "settings.integrationsPane.extraFolders.hint":
    "Además de las carpetas vigilada, de incompletos y de completados; para herramientas que añaden archivos NZB por ruta",
  "settings.integrationsPane.gonzoPath.n": "Ruta de Gonzo {n}",
  "settings.integrationsPane.host": "host {host}, puerto {port}",
  "settings.integrationsPane.keysFailed":
    "No se pudieron cargar las claves de API",
  "settings.integrationsPane.lastSeen": "Visto por última vez: {list}",
  "settings.integrationsPane.noClient": "Aún no se ha detectado ningún cliente",
  "settings.integrationsPane.noneYet": "Ninguno todavía",
  "settings.integrationsPane.pathSeen": "Ruta que ve la herramienta",
  "settings.integrationsPane.pathSeen.hint":
    "Cuando el contenedor de la herramienta monta las descargas en otro lugar",
  "settings.integrationsPane.pathSeen.n": "Ruta que ve la herramienta {n}",
  "settings.integrationsPane.removeFolder": "Quitar la carpeta adicional {n}",
  "settings.integrationsPane.removeMapping": "Quitar la asignación de ruta {n}",
  "settings.integrationsPane.report": "Informar de fallos",
  "settings.integrationsPane.report.hint":
    "Las tareas fallidas se informan como fallidas a través de la API, para que la herramienta que las añadió pueda elegir otra versión",
  "settings.integrationsPane.save.aria":
    "Guardar la configuración de acceso a la API",
  "settings.integrationsPane.saved":
    "Configuración de acceso a la API guardada",
  "settings.integrationsPane.settingsFailed":
    "No se pudo cargar esta configuración",
  "settings.integrationsPane.title": "Acceso a la API",
  "settings.kioskDialogs.copyFailed": "No se pudo copiar",
  "settings.kioskDialogs.copyFailed.body":
    "Seleccione el enlace y cópielo a mano.",
  "settings.kioskDialogs.copyLink": "Copiar enlace",
  "settings.kioskDialogs.link.description":
    "Cópielo ahora. Solo se muestra una vez; Gonzo guarda únicamente un hash y no puede volver a mostrarlo.",
  "settings.kioskDialogs.link.hint":
    "Ábralo una vez en la pantalla. Inicia sesión como espectador y después quita el token de la dirección.",
  "settings.kioskDialogs.link.hintRotated":
    "El enlace anterior dejó de funcionar y se cerró la sesión del quiosco. Abra este en la pantalla.",
  "settings.kioskDialogs.link.label": "Enlace de inicio de sesión",
  "settings.kioskDialogs.link.title":
    "Enlace de inicio de sesión para {username}",
  "settings.kioskDialogs.linkCopied": "Enlace copiado",
  "settings.kioskDialogs.newLink.title":
    "Nuevo enlace de inicio de sesión para {username}",
  "settings.kioskDialogs.revoke.action": "Revocar token",
  "settings.kioskDialogs.revoke.body":
    "Se cierra la sesión de {username} de inmediato y no podrá iniciar sesión hasta que rote el token para crear un enlace nuevo.",
  "settings.kioskDialogs.revoke.title": "¿Revocar el token de {username}?",
  "settings.kioskDialogs.revoked": "Se revocó el token de {username}",
  "settings.kioskDialogs.rotate.action": "Rotar token",
  "settings.kioskDialogs.rotate.body":
    "El enlace actual deja de funcionar y se cierra la sesión de {username} de inmediato. Recibirá un enlace nuevo para abrir en la pantalla.",
  "settings.kioskDialogs.rotate.title": "¿Rotar el token de {username}?",
  "settings.mcp.access": "Acceso",
  "settings.mcp.access.hint":
    "Envíe una clave con el ámbito MCP (Claves de API por aplicación) o un token personal (Tokens de API personales) como encabezado Bearer. No se acepta nada más, ni siquiera en la dirección.",
  "settings.mcp.address": "Dirección",
  "settings.mcp.address.hint":
    "Indique esta dirección al cliente MCP del asistente",
  "settings.mcp.claudeCode": "Claude Code: añádalo desde una terminal",
  "settings.mcp.claudeConfig": "Claude Code: entrada mcpServers (.mcp.json)",
  "settings.mcp.description":
    "Permite que un asistente de IA lea la cola, el historial y el motivo por el que una tarea espera o falló. Solo lee: nada de aquí puede cambiar la cola, y los secretos se eliminan de cada respuesta.",
  "settings.mcp.desktop":
    "El archivo de configuración de Claude Desktop inicia programas locales y no tiene campo para un encabezado, así que conéctelo mediante un programa que reenvíe a esta dirección. Reemplace YOUR_KEY_OR_TOKEN por la clave o el token.",
  "settings.mcp.enable": "Activar el servidor MCP",
  "settings.mcp.enable.hint":
    "Desactivado de forma predeterminada. Mientras está desactivado, la dirección responde 404.",
  "settings.mcp.generic": "Cualquier cliente: dirección y encabezado",
  "settings.mcp.loadFailed":
    "No se pudo cargar la configuración del servidor MCP",
  "settings.mcp.off": "El servidor MCP está desactivado",
  "settings.mcp.on": "El servidor MCP está activado",
  "settings.mcp.saveFailed":
    "No se pudo guardar la configuración del servidor MCP",
  "settings.mcp.title": "Servidor MCP",
  "settings.mcp.tools": "Herramientas: {tools}",
  "settings.qbit.address": "Dirección",
  "settings.qbit.address.hint":
    "Añade Gonzo como cliente de descarga qBittorrent en la aplicación con estos valores",
  "settings.qbit.credentials": "Inicio de sesión",
  "settings.qbit.enable": "Activar la API compatible con qBittorrent",
  "settings.qbit.enable.hint":
    "Activada por defecto. Mientras esté desactivada, la API responde 404.",
  "settings.qbit.host": "Host",
  "settings.qbit.keys":
    "Nombre de usuario: cualquiera. Contraseña: una clave de API (principal o por aplicación; su alcance limita lo que la aplicación puede hacer).",
  "settings.qbit.loadFailed":
    "No se pudieron cargar los ajustes de la API de qBittorrent",
  "settings.qbit.off": "La API compatible con qBittorrent está desactivada",
  "settings.qbit.on": "La API compatible con qBittorrent está activada",
  "settings.qbit.port": "Puerto",
  "settings.qbit.saveFailed":
    "No se pudieron guardar los ajustes de la API de qBittorrent",
  "settings.qbit.urlBase": "Base de la URL",
  "settings.qbit.urlBase.empty": "(vacía)",
  "settings.metricsSection.description":
    "Formato Prometheus en /metrics para Grafana o cualquier recolector",
  "settings.metricsSection.expose": "Exponer /metrics",
  "settings.metricsSection.expose.hint":
    "Requiere la clave de métricas, o ninguna desde la red de confianza",
  "settings.metricsSection.getDashboard": "Obtener JSON del panel",
  "settings.metricsSection.grafana": "Panel de Grafana",
  "settings.metricsSection.grafana.aria": "Dirección de Grafana",
  "settings.metricsSection.grafana.hint":
    "Enlace que se muestra en Diagnóstico",
  "settings.metricsSection.grafanaCleared": "Dirección de Grafana borrada",
  "settings.metricsSection.grafanaSaved": "Dirección de Grafana guardada",
  "settings.metricsSection.loadFailed":
    "No se pudo cargar la configuración de métricas",
  "settings.metricsSection.off": "/metrics está desactivado",
  "settings.metricsSection.on": "/metrics está activado",
  "settings.metricsSection.saveFailed":
    "No se pudo guardar la configuración de métricas",
  "settings.metricsSection.title": "Métricas",
  "settings.metricsSection.trusted": "Red de confianza",
  "settings.metricsSection.trusted.aria":
    "La red de confianza no necesita clave",
  "settings.metricsSection.trusted.hint":
    "Las direcciones locales leen /metrics sin clave. Detrás de un proxy, primero inclúyalo como proxy de confianza",
  "settings.model.noLimit": "Sin límite",
  "settings.model.pp.downloadOnly": "Solo descargar",
  "settings.model.pp.repairExtract": "Reparar y extraer",
  "settings.model.pp.repairExtractDelete":
    "Reparar, extraer y eliminar archivos comprimidos",
  "settings.model.pp.repairOnly": "Solo reparar",
  "settings.model.ppShort.downloadOnly": "Solo descargar",
  "settings.model.ppShort.repairExtract": "Reparar, extraer",
  "settings.model.ppShort.repairExtractDelete": "Reparar, extraer, eliminar",
  "settings.model.ppShort.repairOnly": "Solo reparar",
  "settings.model.priority.force": "Forzar",
  "settings.model.priority.high": "Alta",
  "settings.model.priority.low": "Baja",
  "settings.model.priority.normal": "Normal",
  "settings.networkPane.listen": "Dirección de escucha",
  "settings.networkPane.listen.hint":
    "Se define con GONZO_LISTEN; cambiarla requiere reiniciar",
  "settings.networkPane.news.description":
    "Un proxy SOCKS5 para las conexiones a los servidores de noticias. Un servidor puede tener su propio proxy en su configuración, que prevalece sobre este. TLS se mantiene de extremo a extremo: el certificado del servidor se comprueba con el nombre del servidor de noticias",
  "settings.networkPane.news.footerNote":
    "Los servidores se reconectan a través de él de inmediato",
  "settings.networkPane.news.hint":
    "socks5://, con usuario:contraseña@ cuando pida inicio de sesión. La contraseña se oculta aquí, lo que la quita de la vista pero no es cifrado. Déjelo vacío para ninguno",
  "settings.networkPane.news.removed":
    "Proxy del servidor de noticias eliminado",
  "settings.networkPane.news.save": "Guardar proxy del servidor de noticias",
  "settings.networkPane.news.saved": "Proxy del servidor de noticias guardado",
  "settings.networkPane.news.title": "Proxy del servidor de noticias",
  "settings.networkPane.proxyAddress": "Dirección del proxy",
  "settings.networkPane.publicUrl": "URL pública",
  "settings.networkPane.publicUrl.hint":
    "La dirección con la que se accede a Gonzo. Las passkeys la necesitan detrás de un proxy inverso. Se aplica tras reiniciar",
  "settings.networkPane.publicUrl.locked":
    "Se define con GONZO_PUBLIC_URL o el archivo de configuración; cámbiela allí",
  "settings.networkPane.restartBody":
    "Los proxies de confianza y la URL pública se leen cuando Gonzo arranca. Los valores guardados difieren de los que están en uso.",
  "settings.verifyTls.title": "Comprobación de certificados",
  "settings.verifyTls.description":
    "Cada llamada verifica el certificado del servidor. Desactívala solo para un destino con certificado autofirmado en el que confíes; la llamada sigue cifrada, pero se acepta cualquier certificado.",
  "settings.verifyTls.class.indexers": "Indexadores",
  "settings.verifyTls.class.webhooks": "Webhooks",
  "settings.verifyTls.class.remote": "Fuentes remotas",
  "settings.verifyTls.hint.indexers":
    "Búsquedas y descargas de tus indexadores y de Prowlarr. Solo afecta a la dirección propia del indexador.",
  "settings.verifyTls.hint.webhooks":
    "Llamadas a tus webhooks de notificación. Solo afecta a la dirección propia del webhook.",
  "settings.verifyTls.hint.remote":
    "Fuentes remotas por FTPS, WebDAV y S3. Un certificado fijado en una fuente sigue teniendo que coincidir.",
  "settings.verifyTls.confirm": "Entiendo el riesgo",
  "settings.verifyTls.confirm.hint":
    "Las llamadas de {classes} aceptarán cualquier certificado, así que alguien en el camino podría leerlas o modificarlas y ver las claves que llevan.",
  "settings.verifyTls.save": "Guardar comprobación de certificados",
  "settings.verifyTls.saved": "Comprobación de certificados guardada",
  "settings.verifyTls.footerNote":
    "Los servicios debrid, la comprobación de actualizaciones, la instalación de complementos y los destinos de copia de seguridad siempre verifican. Cada cambio queda en el registro de actividad.",
  "settings.verifyTls.warning.title":
    "La comprobación de certificados está desactivada",
  "settings.verifyTls.warning.body":
    "No se verifican los certificados de {classes}. {count, plural, other {Estas llamadas aceptan cualquier certificado hasta que vuelvas a activar la comprobación.}}",
  "settings.networkPane.restartTitle":
    "Reinicie Gonzo para aplicar esta configuración",
  "settings.networkPane.reverse.description":
    "Lo que Gonzo da por cierto sobre el proxy que tiene delante",
  "settings.networkPane.reverse.footerNote":
    "Se aplica cuando Gonzo se reinicia",
  "settings.networkPane.reverse.save":
    "Guardar configuración del proxy inverso",
  "settings.networkPane.reverse.saved":
    "Configuración del proxy inverso guardada",
  "settings.networkPane.reverse.title": "Proxy inverso",
  "settings.networkPane.trusted": "Proxies de confianza",
  "settings.networkPane.trusted.hint":
    "Direcciones o rangos CIDR, uno por línea, cuyos X-Forwarded-For y X-Forwarded-Proto se consideran fiables. Se aplica tras reiniciar",
  "settings.networkPane.trusted.locked":
    "Se define con GONZO_TRUSTED_PROXIES o el archivo de configuración; cámbielos allí",
  "settings.networkPane.web.description":
    "Un proxy para la obtención de enlaces, los webhooks y la comprobación de actualizaciones. Los servidores de Usenet no se alcanzan a través de él; consulte el proxy del servidor de noticias más abajo",
  "settings.networkPane.web.footerNote": "Se aplica de inmediato",
  "settings.networkPane.web.hint":
    "http://, https:// o socks5://, con usuario:contraseña@ cuando pida inicio de sesión. Déjelo vacío para ninguno",
  "settings.networkPane.web.removed": "Proxy de solicitudes web eliminado",
  "settings.networkPane.web.save": "Guardar proxy de solicitudes web",
  "settings.networkPane.web.saved": "Proxy de solicitudes web guardado",
  "settings.networkPane.web.title": "Proxy de solicitudes web",
  "settings.networkPane.what": "la configuración de red",
  "settings.notifLog.event.backupUploadFailed":
    "Falló la subida de la copia de seguridad",
  "settings.notifLog.event.diskLow": "Poco espacio en disco",
  "settings.notifLog.event.jobAdded": "Tarea añadida",
  "settings.notifLog.event.jobCompleted": "Tarea completada",
  "settings.notifLog.event.jobFailed": "Tarea fallida",
  "settings.notifLog.event.jobNotImported": "Resultado no importado",
  "settings.notifLog.event.jobHeld": "Tarea retenida",
  "settings.notifLog.event.queueFinished": "Cola terminada",
  "settings.notifLog.event.queuePaused": "Cola en pausa",
  "settings.notifLog.event.queueResumed": "Cola reanudada",
  "settings.notifLog.event.quotaLow": "Cuota del servidor",
  "settings.notifLog.event.serverDown": "Servidor caído",
  "settings.notifLog.event.test": "Prueba",
  "settings.notifLog.event.updateAvailable": "Actualización disponible",
  "settings.notifLog.method.email": "Correo electrónico",
  "settings.notifLog.method.push": "Web push",
  "settings.notifLog.result.failed": "Fallido",
  "settings.notifLog.result.ok": "Enviado",
  "settings.notifLog.result.retrying": "Reintentando",
  "settings.notifLog.result.skipped": "Omitido",
  "settings.notificationLog.allChannels": "Todos los canales",
  "settings.notificationLog.allEvents": "Todos los eventos",
  "settings.notificationLog.allResults": "Todos los resultados",
  "settings.notificationLog.attempt": "intento {n}",
  "settings.notificationLog.channel": "Canal",
  "settings.notificationLog.days":
    "{count, plural, one {# día} other {# días}}",
  "settings.notificationLog.description":
    "Cada evento que se disparó y cada intento de entregarlo, los más recientes primero",
  "settings.notificationLog.empty":
    "Todavía no se ha disparado nada. Los eventos aparecen aquí cuando ocurren.",
  "settings.notificationLog.event": "Evento",
  "settings.notificationLog.footerNote":
    "Nunca se guardan los secretos ni los tokens de las direcciones de webhook. Las entradas antiguas se eliminan pasado el período de retención.",
  "settings.notificationLog.keepFor": "Conservar durante",
  "settings.notificationLog.loadMore": "Cargar más",
  "settings.notificationLog.noChannel":
    "Ningún canal estaba suscrito a este evento.",
  "settings.notificationLog.noMatch":
    "Ningún evento coincide con estos filtros.",
  "settings.notificationLog.queuedAgain": "En cola para enviarse de nuevo.",
  "settings.notificationLog.resend": "Reenviar",
  "settings.notificationLog.resend.aria": "Reenviar a {name}",
  "settings.notificationLog.resend.theDestination": "el destino",
  "settings.notificationLog.result": "Resultado",
  "settings.notificationLog.skipped": "Omitido: {reason}",
  "settings.notificationLog.title": "Registro de notificaciones",
  "settings.notificationsSection.accessToken": "Token de acceso (opcional)",
  "settings.notificationsSection.addChannel": "Añadir canal",
  "settings.notificationsSection.appriseUrl": "URL de la API de Apprise",
  "settings.notificationsSection.configure": "Configurar",
  "settings.notificationsSection.configure.aria": "Configurar {name}",
  "settings.notificationsSection.description":
    "Dónde le avisa Gonzo de fallos, poco espacio en disco y servidores caídos",
  "settings.notificationsSection.documentation": "Documentación de {type}",
  "settings.notificationsSection.editor.addTitle": "Añadir canal {type}",
  "settings.notificationsSection.editor.description":
    "Las notificaciones se envían desde el propio Gonzo. Los secretos se guardan pero nunca se vuelven a mostrar.",
  "settings.notificationsSection.editor.editTitle": "Editar canal {type}",
  "settings.notificationsSection.editor.saveFailed":
    "No se pudo guardar el canal",
  "settings.notificationsSection.empty":
    "Aún no hay canales. Añada uno para recibir avisos de fallos, poco espacio en disco y servidores caídos.",
  "settings.notificationsSection.enabled.aria": "{name} activado",
  "settings.notificationsSection.failed": "Falló {time}",
  "settings.notificationsSection.footerNote":
    "Las entregas se reintentan varias veces; un fallo aparece en el registro de actividad.",
  "settings.notificationsSection.from": "De",
  "settings.notificationsSection.optional": "{label} (opcional)",
  "settings.notificationsSection.password": "Contraseña",
  "settings.notificationsSection.port": "Puerto",
  "settings.notificationsSection.security": "Seguridad",
  "settings.notificationsSection.security.none":
    "Ninguna (no se envía contraseña)",
  "settings.notificationsSection.sendFor": "Enviar para",
  "settings.notificationsSection.sent": "Enviado {time}",
  "settings.notificationsSection.serverUrl": "URL del servidor",
  "settings.notificationsSection.signingSecret":
    "Secreto de firma (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "Host SMTP",
  "settings.notificationsSection.stored":
    "Guardado. Escriba un valor nuevo para reemplazarlo.",
  "settings.notificationsSection.tag": "Etiqueta (opcional)",
  "settings.notificationsSection.test.aria":
    "Enviar una prueba mediante {name}",
  "settings.notificationsSection.testSent":
    "Notificación de prueba enviada mediante {name}.",
  "settings.notificationsSection.title": "Notificaciones",
  "settings.notificationsSection.to": "Para",
  "settings.notificationsSection.to.hint":
    "Separe varias direcciones con comas.",
  "settings.notificationsSection.topic": "Tema",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Guardada. Escriba una URL nueva para reemplazarla.",
  "settings.notificationsSection.username": "Nombre de usuario",
  "settings.postProcessSection.action.download": "Descargar de todos modos",
  "settings.postProcessSection.action.fail":
    "Fallar pronto e informarlo mediante la API",
  "settings.postProcessSection.action.pause": "Pausar y preguntarme",
  "settings.postProcessSection.check": "Comprobar tareas nuevas",
  "settings.postProcessSection.check.aria": "Comprobación de estado",
  "settings.postProcessSection.check.hint":
    "Toma una muestra del {percent} de los artículos, al menos {min}, en cada servidor activado",
  "settings.postProcessSection.deobfuscate": "Renombrar archivos ofuscados",
  "settings.postProcessSection.deobfuscate.hint":
    "Da a los archivos con nombres tipo hash su nombre real a partir de las cabeceras del archivo comprimido, el asunto del NZB o el tipo de archivo, y nombra el archivo multimedia más grande como la tarea. Cada cambio de nombre figura en el registro de la tarea",
  "settings.postProcessSection.directUnpack":
    "Extracción directa de forma predeterminada",
  "settings.postProcessSection.directUnpack.hint":
    "Extrae los archivos comprimidos mientras se descarga el resto; termina antes en tareas grandes, usa más E/S de disco",
  "settings.postProcessSection.failEarly": "Umbral para fallar pronto",
  "settings.postProcessSection.failEarly.hint":
    "Informar del fallo mediante la API de inmediato",
  "settings.postProcessSection.hardlink":
    "Crear enlaces físicos de los archivos terminados durante la descarga",
  "settings.postProcessSection.hardlink.hint":
    "Un archivo completo y verificado (que no sea un archivo comprimido ni un archivo de recuperación) se enlaza en la carpeta de la tarea en Completados en cuanto termina. El resultado final conserva los enlaces; si la tarea falla, se vuelven a quitar. Requiere que Incompletos y Completados estén en el mismo sistema de archivos.",
  "settings.postProcessSection.hardlink.notPossible":
    "No es posible ahora: {reason}",
  "settings.postProcessSection.health.description":
    "Pregunta a cada servidor si existe una muestra de artículos antes de gastar ancho de banda",
  "settings.postProcessSection.health.title":
    "Comprobación de estado antes de la descarga",
  "settings.postProcessSection.healthNote":
    "La configuración de la comprobación de estado está en {link}.",
  "settings.postProcessSection.healthNote.link": "Almacenamiento y categorías",
  "settings.postProcessSection.incomplete":
    "Cuando una tarea parece incompleta",
  "settings.postProcessSection.incomplete.aria": "Acción para incompletas",
  "settings.postProcessSection.incomplete.hint":
    "Por debajo del umbral reparable incluso con par2",
  "settings.postProcessSection.removeSamples": "Eliminar archivos de muestra",
  "settings.postProcessSection.removeSamples.hint":
    "Elimina los archivos llamados sample o proof que son mucho más pequeños que el vídeo principal, y las carpetas que quedan vacías. Nunca se tocan los archivos que no forman parte de la tarea",
  "settings.postProcessSection.sampleRateError":
    "Introduzca una proporción de 0,1 % a 100 %.",
  "settings.postProcessSection.sampleSize": "Tamaño de la muestra",
  "settings.postProcessSection.sampleSize.hint":
    "Proporción de los artículos de una tarea sobre los que preguntar",
  "settings.postProcessSection.saveHealth.aria":
    "Guardar comprobación de estado",
  "settings.postProcessSection.saveUnpacking.aria": "Guardar extracción",
  "settings.postProcessSection.saved":
    "Configuración de posprocesamiento guardada",
  "settings.postProcessSection.skipExt": "No tocar estas extensiones",
  "settings.postProcessSection.skipExt.aria": "Extensiones que no se tocan",
  "settings.postProcessSection.skipExt.hint":
    "Los archivos con estas extensiones nunca se renombran con el nombre de la tarea, por ejemplo .iso .avi",
  "settings.postProcessSection.threshold.aria": "Umbral",
  "settings.postProcessSection.thresholdError": "Introduzca de 0 % a 100 %.",
  "settings.postProcessSection.unpacking.description":
    "Las categorías pueden sustituir esto en el panel Almacenamiento y categorías",
  "settings.postProcessSection.unpacking.title": "Extracción",
  "settings.postProcessSection.what": "configuración de posprocesamiento",
  "settings.push.blocked":
    "Las notificaciones están bloqueadas para este sitio. Permítalas en la configuración de sitios del navegador y vuelva a intentarlo.",
  "settings.push.needsBrowser": "Push requiere un navegador.",
  "settings.push.needsHttps":
    "Push requiere HTTPS (o localhost). Abra Gonzo mediante HTTPS para activarlo.",
  "settings.push.unsupported": "Este navegador no es compatible con Web Push.",
  "push.action.open": "Abrir",
  "push.action.remove": "Quitar del historial",
  "push.action.resume": "Reanudar",
  "push.action.retry": "Reintentar",
  "push.result.remove":
    "{name} se quitó del historial. Sus archivos se conservan.",
  "push.result.resume": "Descargas reanudadas.",
  "push.result.resumeJob": "{name} se reanudó.",
  "push.result.retry": "{name} está de nuevo en la cola.",
  "push.result.unreachable":
    "No se pudo contactar con Gonzo. Abra la aplicación para intentarlo de nuevo.",
  "settings.quotaAlerts.alertAt": "Avisar al llegar a",
  "settings.quotaAlerts.alertAt.hint":
    "Porcentaje de la cuota de un servidor, separado por comas (de 1 a 100, hasta seis)",
  "settings.quotaAlerts.description":
    "Avisarme cuando se agote la cuota de un servidor",
  "settings.quotaAlerts.enabled": "Avisar a medida que se agota una cuota",
  "settings.quotaAlerts.enabled.aria": "Alertas de cuota activadas",
  "settings.quotaAlerts.enabled.hint":
    "Desactívelo para detener todas las alertas de cuota; los porcentajes se conservan",
  "settings.quotaAlerts.footerNote":
    "Cada alerta se envía una vez por período de cuota. Los canales eligen si la reciben con el evento Cuota del servidor.",
  "settings.quotaAlerts.off": "Las alertas de cuota están desactivadas.",
  "settings.quotaAlerts.on": "Las alertas de cuota están activadas.",
  "settings.quotaAlerts.percentages.aria": "Porcentajes de alerta",
  "settings.quotaAlerts.percentages.error":
    "Introduzca porcentajes enteros de 1 a 100",
  "settings.quotaAlerts.saved": "Porcentajes de alerta de cuota guardados.",
  "settings.quotaAlerts.title": "Alertas de cuota",
  "settings.resetSection.clearFailed": "No se pudo borrar el historial",
  "settings.resetSection.clearHistory": "Borrar historial",
  "settings.resetSection.clearHistory.hint":
    "Elimina todas las tareas terminadas del Historial; los archivos descargados permanecen en el disco",
  "settings.resetSection.clearHistory.hintCount":
    "Elimina {count, plural, one {# fila} other {# filas}}; los archivos permanecen en el disco",
  "settings.resetSection.clearModal.all":
    "Todas las tareas terminadas se eliminan del Historial.",
  "settings.resetSection.clearModal.count":
    "Elimina {count, plural, one {# fila} other {# filas}} del Historial.",
  "settings.resetSection.clearModal.files":
    "Los archivos de la carpeta de completados no se tocan.",
  "settings.resetSection.clearModal.title": "¿Borrar todo el historial?",
  "settings.resetSection.description": "Estas acciones no se pueden deshacer",
  "settings.resetSection.forgetModal.body":
    "Esto vacía los gráficos de Estadísticas, pone a cero los contadores de cada servidor y hace que el ajustador de conexiones aprenda desde cero. Las tareas, el historial, el uso de cuota y los límites manuales de conexiones se conservan. No se puede deshacer.",
  "settings.resetSection.forgetModal.title":
    "¿Olvidar las estadísticas de los servidores?",
  "settings.resetSection.forgetStats": "Olvidar estadísticas de servidores",
  "settings.resetSection.forgetStats.hint":
    "Restablece los contadores y el aprendizaje del ajustador",
  "settings.resetSection.removed":
    "Eliminadas {n} {count, plural, one {fila} other {filas}} del historial",
  "settings.resetSection.removed.body": "Los archivos del disco no se tocaron.",
  "settings.resetSection.resetStats": "Restablecer estadísticas",
  "settings.resetSection.statsFailed":
    "No se pudieron restablecer las estadísticas",
  "settings.resetSection.statsReset":
    "Estadísticas de servidores restablecidas",
  "settings.resetSection.statsReset.body":
    "Se borraron los resúmenes, los contadores de servidores y el aprendizaje del ajustador.",
  "settings.resetSection.title": "Restablecer",
  "settings.rss.action.accept": "Aceptar",
  "settings.rss.action.accept.hint":
    "Añadir el elemento cuando coincide, y detenerse",
  "settings.rss.action.reject": "Rechazar",
  "settings.rss.action.reject.hint":
    "Omitir el elemento cuando coincide, y detenerse",
  "settings.rss.action.require": "Exigir",
  "settings.rss.action.require.hint":
    "Omitir el elemento a menos que coincida; si coincide, pasar a la siguiente regla",
  "settings.rss.decision.accept": "Aceptar · regla {rule}",
  "settings.rss.decision.ignored": "Ignorado",
  "settings.rss.decision.reject": "Rechazar",
  "settings.rss.decision.rejectRule": "Rechazar · regla {rule}",
  "settings.rss.interval.days": "{n} d",
  "settings.rss.interval.hours": "{n} h",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "La prioridad de la categoría",
  "settings.rss.priority.force": "Forzar",
  "settings.rss.priority.high": "Alta",
  "settings.rss.priority.low": "Baja",
  "settings.rss.priority.normal": "Normal",
  "settings.rss.sets.category": "categoría {value}",
  "settings.rss.sets.paused": "añadido en pausa",
  "settings.rss.sets.priority": "prioridad {priority}",
  "settings.rss.tests.atLeast": "al menos {size}",
  "settings.rss.tests.atMost": "como máximo {size}",
  "settings.rss.tests.category": "categoría {value}",
  "settings.rss.tests.everyItem": "cada elemento",
  "settings.rss.tests.maxAge": "menos de {hours} h de antigüedad",
  "settings.rss.tests.sizeRange": "de {min} a {max}",
  "settings.rss.tests.title": "título {value}",
  "settings.rssFeedEditor.addTitle": "Añadir feed",
  "settings.rssFeedEditor.added": "Feed añadido",
  "settings.rssFeedEditor.added.body":
    "Se leerá en un momento. Lo que lista ahora se marca como visto, así que no se añade nada hasta que añada reglas y aparezca un elemento nuevo.",
  "settings.rssFeedEditor.address": "Dirección",
  "settings.rssFeedEditor.address.hint":
    "Se muestra sin su clave. Déjela para conservar la dirección guardada, o pegue una nueva",
  "settings.rssFeedEditor.address.hintNew":
    "La clave que contiene se guarda como secreto y se muestra oculta",
  "settings.rssFeedEditor.address.hintRevealed":
    "Se muestra con su clave. Al guardar se conserva tal como está",
  "settings.rssFeedEditor.answers":
    "El feed responde con {count, plural, one {# elemento} other {# elementos}}.",
  "settings.rssFeedEditor.backlog": "Tomar el atrasado en la primera lectura",
  "settings.rssFeedEditor.backlog.hint":
    "Desactivado, la primera lectura solo marca como visto lo que lista el feed. Activado, los elementos que lista se comprueban con las reglas como si fueran nuevos, hasta 100 por lectura.",
  "settings.rssFeedEditor.torrent": "Aceptar torrents",
  "settings.rssFeedEditor.torrent.hint":
    "Desactivado por defecto. Actívalo para un feed de torrents (un feed Torznab, o cualquier feed con enlaces magnet o archivos .torrent): un elemento que una regla acepta inicia entonces una descarga torrent, que se une a un enjambre. Un feed sin este ajuste nunca inicia un torrent.",
  "settings.rssFeedEditor.category": "Categoría",
  "settings.rssFeedEditor.category.hint": "Una regla puede establecer otra",
  "settings.rssFeedEditor.category.none":
    "Ninguna, que decida la coincidencia de categoría",
  "settings.rssFeedEditor.check": "Comprobar el feed",
  "settings.rssFeedEditor.checkEvery": "Comprobar cada",
  "settings.rssFeedEditor.deleteConfirm": "Eliminar el feed y sus reglas",
  "settings.rssFeedEditor.deleted": "{name} eliminado",
  "settings.rssFeedEditor.editTitle": "Editar feed · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexador, TV",
  "settings.rssFeedEditor.priority": "Prioridad",
  "settings.rssFeedEditor.revealFailed": "No se pudo mostrar la dirección",
  "settings.rssFeedEditor.saveFailed": "No se pudo guardar el feed",
  "settings.rssFeedEditor.saved": "Feed guardado",
  "settings.rssFeedEditor.showKey": "Mostrar la clave",
  "settings.rssHistory.caption": "Elementos tomados de los feeds",
  "settings.rssHistory.col.feed": "Feed",
  "settings.rssHistory.col.item": "Elemento",
  "settings.rssHistory.col.rule": "Regla",
  "settings.rssHistory.col.when": "Cuándo",
  "settings.rssHistory.couldNotAdd": "No se pudo añadir",
  "settings.rssHistory.empty": "Todavía no se ha añadido nada desde un feed.",
  "settings.rssHistory.notAdded": "No añadido",
  "settings.rssHistory.sub":
    "Se recuerda cada elemento que añadió un feed, así que nunca se añade dos veces, aunque el feed lo vuelva a listar.",
  "settings.rssHistory.title": "Elementos tomados",
  "settings.rssHistory.what": "los elementos tomados",
  "settings.rssPane.addFeed": "Añadir feed",
  "settings.rssPane.added": "{n} añadidos",
  "settings.rssPane.changeFailed": "No se pudo cambiar {name}",
  "settings.rssPane.col.actions": "Acciones",
  "settings.rssPane.col.every": "Cada",
  "settings.rssPane.col.feed": "Feed",
  "settings.rssPane.col.lastFetch": "Última lectura",
  "settings.rssPane.col.on": "Activo",
  "settings.rssPane.col.rules": "Reglas",
  "settings.rssPane.couldNotBeRead": "no se pudo leer",
  "settings.rssPane.edit.aria": "Editar {name}",
  "settings.rssPane.empty":
    "Aún no hay feeds. Añada la dirección RSS de un indexador y luego dele reglas sobre qué tomar.",
  "settings.rssPane.enable.aria": "Activar {name}",
  "settings.rssPane.fetchAll": "Leer todos ahora",
  "settings.rssPane.fetchFailed": "No se pudo leer {name}",
  "settings.rssPane.fetchNow.aria": "Leer {name} ahora",
  "settings.rssPane.fetchStartFailed": "No se pudo iniciar la lectura",
  "settings.rssPane.fetchingAll": "Leyendo todos los feeds",
  "settings.rssPane.fetchingAll.body":
    "Los resultados aparecen en la lista en un momento.",
  "settings.rssPane.noRules": "Ninguna",
  "settings.rssPane.notFetched": "Aún no se ha leído",
  "settings.rssPane.read": "{name} leído",
  "settings.rssPane.readResult":
    "{items, plural, one {# elemento} other {# elementos}}, {taken} añadidos.",
  "settings.rssPane.seeded":
    "{count, plural, one {# elemento marcado} other {# elementos marcados}} como visto. Todo lo nuevo a partir de ahora se comprueba con las reglas.",
  "settings.rssPane.status.items":
    "{count, plural, one {# elemento} other {# elementos}} · {time}",
  "settings.rssPane.statusError": "Error",
  "settings.rssPane.sub":
    "Gonzo lee cada feed según su intervalo y añade los elementos que sus reglas aceptan. Un elemento que ninguna regla de aceptación toma se ignora, así que un feed sin reglas no añade nada. La primera lectura de un feed marca como visto lo que lista.",
  "settings.rssPane.title": "Feeds RSS",
  "settings.rssPane.unavailable": "Los feeds RSS no están disponibles",
  "settings.rssPane.unreadable": "No se pudo leer {name}",
  "settings.rssPane.what": "los feeds RSS",
  "settings.rssPreview.caption": "Elementos del feed",
  "settings.rssPreview.col.age": "Antigüedad",
  "settings.rssPreview.col.decidedBy": "Decidido por",
  "settings.rssPreview.col.fetchNow": "Una lectura ahora",
  "settings.rssPreview.col.item": "Elemento",
  "settings.rssPreview.col.size": "Tamaño",
  "settings.rssPreview.empty":
    "Ejecute la vista previa para ver los elementos del feed frente a las reglas guardadas.",
  "settings.rssPreview.ignored": " · Ignorados: {count}",
  "settings.rssPreview.notAdded": "No añadido",
  "settings.rssPreview.remembered.failed": "No se pudo añadir",
  "settings.rssPreview.remembered.seen": "Visto antes de aplicar las reglas",
  "settings.rssPreview.remembered.taken": "Ya añadido",
  "settings.rssPreview.rule": "Regla {n}: {count}",
  "settings.rssPreview.run": "Ejecutar vista previa",
  "settings.rssPreview.runAgain": "Ejecutar de nuevo",
  "settings.rssPreview.sub":
    "Lee el feed ahora y muestra qué haría cada regla con cada elemento. No se añade nada.",
  "settings.rssPreview.summary":
    "{total, plural, one {# elemento} other {# elementos}}, se añadirían {would}. ",
  "settings.rssPreview.title": "Vista previa",
  "settings.rssPreview.wouldAdd": "Se añadiría",
  "settings.rssRules.accepted":
    "Lo que recibe un elemento aceptado, en lugar de la configuración propia del feed. Deje un campo sin tocar para conservarla.",
  "settings.rssRules.action": "Acción",
  "settings.rssRules.addPaused": "Añadir la tarea en pausa",
  "settings.rssRules.addRule": "Añadir regla",
  "settings.rssRules.addTitle": "Añadir una regla a {name}",
  "settings.rssRules.added": "Regla añadida",
  "settings.rssRules.caption": "Reglas de {name}",
  "settings.rssRules.category": "Categoría",
  "settings.rssRules.category.feed": "La categoría del feed",
  "settings.rssRules.categoryMatches": "La categoría coincide con",
  "settings.rssRules.categoryMatches.hint":
    "La categoría propia del feed, como TV > HD. Misma sintaxis",
  "settings.rssRules.col.action": "Acción",
  "settings.rssRules.col.actions": "Acciones",
  "settings.rssRules.col.drag": "Arrastrar",
  "settings.rssRules.col.gets": "Recibe",
  "settings.rssRules.col.matches": "Cuando el elemento coincide",
  "settings.rssRules.default":
    "Cualquier elemento que ninguna regla de aceptación tomó",
  "settings.rssRules.defaultNoRules":
    "Cualquier elemento que ninguna regla de aceptación tomó. Este feed no tiene reglas, así que no añade nada",
  "settings.rssRules.delete": "Eliminar la regla {n}",
  "settings.rssRules.deleteFailed": "No se pudo eliminar la regla",
  "settings.rssRules.deleted": "Regla {n} eliminada",
  "settings.rssRules.editTitle": "Editar regla",
  "settings.rssRules.hoursError": "Introduzca horas enteras.",
  "settings.rssRules.ignore": "Ignorar",
  "settings.rssRules.largest": "Tamaño máximo",
  "settings.rssRules.moveDown": "Bajar la regla {n}",
  "settings.rssRules.moveUp": "Subir la regla {n}",
  "settings.rssRules.name": "Nombre (opcional)",
  "settings.rssRules.name.placeholder": "Episodios en 1080p",
  "settings.rssRules.oldest": "Antigüedad máxima, en horas",
  "settings.rssRules.oldest.hint": "Un elemento sin fecha en el feed no pasa",
  "settings.rssRules.priority": "Prioridad",
  "settings.rssRules.priority.feed": "La prioridad del feed",
  "settings.rssRules.reorderFailed": "No se pudieron reordenar las reglas",
  "settings.rssRules.saveFailed": "No se pudo guardar la regla",
  "settings.rssRules.saveRule": "Guardar regla",
  "settings.rssRules.saved": "Regla guardada",
  "settings.rssRules.sizeError": "Introduzca un tamaño como 500 MB o 2 GB.",
  "settings.rssRules.smallest": "Tamaño mínimo",
  "settings.rssRules.smallest.hint":
    "Un elemento sin tamaño en el feed no pasa una prueba de tamaño",
  "settings.rssRules.sub":
    "Las reglas se ejecutan de arriba abajo. Decide la primera regla de aceptar o rechazar que coincida. Una regla de exigir omite el elemento a menos que coincida, y en ese caso pasa a la siguiente regla. Un elemento que ninguna regla de aceptación toma se ignora. Arrastre para reordenar.",
  "settings.rssRules.syntax":
    "Un comodín (* cualquier texto, ? un carácter) que coincide con todo el valor, o re: y una expresión regular que coincide con una parte. Se ignoran las mayúsculas y minúsculas",
  "settings.rssRules.title": "Reglas · {name}",
  "settings.rssRules.titleMatches": "El título coincide con",
  "settings.rssRules.what": "las reglas",
  "settings.settings.backUpNow": "Hacer copia ahora",
  "settings.settings.backupFailed": "La copia de seguridad falló",
  "settings.settings.backupMade": "Copia de seguridad realizada",
  "settings.settings.backupMade.body":
    "{name} está en la lista de Copia de seguridad e importación.",
  "settings.settings.eyebrow": "Configuración",
  "settings.settings.importIni": "Importar sabnzbd.ini",
  "settings.settings.notBuilt": "Este panel aún no está creado.",
  "settings.settings.sub":
    "Los cambios se aplican al guardar; cada sección muestra qué afecta",
  "settings.settings.title": "Configuración",
  "settings.notifLog.event.debridPremium": "El premium de debrid termina",
  "settings.notifLog.event.seedingGoal": "Objetivo de siembra alcanzado",
  "settings.notifLog.event.killSwitch": "Interruptor de seguridad de torrents",
  "settings.notifLog.event.sourceDown": "Fuente caída o recuperada",
} satisfies Record<keyof typeof settingsB, string>;
