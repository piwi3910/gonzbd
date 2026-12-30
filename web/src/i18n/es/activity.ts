import type { activity } from "../en/activity.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esActivity = {
  "activity.hooks.loadFailed": "No se pudo cargar el registro de actividad",
  "activity.hooks.markFailed": "No se pudieron marcar las entradas como leídas",
  "activity.hooks.logFailed": "No se pudo cargar el registro",
  "activity.hooks.levelFailed": "No se pudo cambiar el nivel de registro",
  "activity.retry.added": "{name} falló; se añadió otra versión como {to}",
  "activity.retry.none": "{name} falló; no se añadió ninguna otra versión",
  "activity.retry.openNew": "Abrir la nueva tarea",
  "activity.retry.reason.no_indexers":
    "No hay ningún indexador configurado para buscar",
  "activity.retry.reason.indexers_failed": "Ningún indexador respondió",
  "activity.retry.reason.no_results": "Los indexadores no encontraron nada",
  "activity.retry.reason.no_match": "Ningún resultado era la misma versión",
  "activity.retry.reason.search_failed": "La búsqueda falló",
  "activity.retry.reason.result_expired":
    "El resultado caducó antes de poder añadirse",
  "activity.retry.reason.torrents_off": "BitTorrent no está activado aquí",
  "activity.retry.reason.fetch_failed": "No se pudo obtener el torrent",
  "activity.retry.reason.duplicate": "Esa versión ya es una tarea",
  "activity.retry.reason.route_refused":
    "El enrutamiento de la categoría rechazó el torrent",
  "activity.retry.reason.add_refused": "Gonzo se negó a añadir la versión",
  "activity.retry.reason.add_failed": "Falló al añadir la versión",
  "activity.retry.reason.interrupted": "Gonzo se detuvo durante la búsqueda",
  "activity.retry.reason.shutting_down": "Gonzo se estaba apagando",
  "activity.retry.reason.protocol_tried":
    "Esta versión ya se probó en ese protocolo",
  "activity.source.all": "Todos los orígenes",
  "activity.source.job": "Tarea",
  "activity.source.server": "Servidor",
  "activity.source.storage": "Almacenamiento",
  "activity.source.scheduler": "Programador",
  "activity.source.settings": "Configuración",
  "activity.source.audit": "Auditoría",
  "activity.source.notification": "Notificación",
  "activity.source.queue": "Cola",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Copia de seguridad",
  "activity.source.plugin": "Plugin",
  "activity.day.today": "Hoy · {date}",
  "activity.day.yesterday": "Ayer · {date}",
  "activity.event.jobAdded": "Tarea añadida",
  "activity.event.jobFailed": "Tarea fallida",
  "activity.event.jobNotImported": "Salida no importada",
  "activity.event.jobHeld": "Tarea retenida",
  "activity.event.jobCompleted": "Tarea completada",
  "activity.event.diskLow": "Disco por debajo del umbral",
  "activity.event.serverDown": "Servidor caído",
  "activity.event.quotaLow": "Cuota del servidor",
  "activity.event.queueFinished": "Cola terminada",
  "activity.event.queuePaused": "Cola en pausa",
  "activity.event.queueResumed": "Cola reanudada",
  "activity.event.updateAvailable": "Actualización disponible",
  "activity.event.backupUploadFailed":
    "Falló la subida de la copia de seguridad",
  "activity.group.chat": "Chat",
  "activity.group.push": "Push",
  "activity.group.email": "Correo electrónico",
  "activity.group.homeMedia": "Hogar y multimedia",
  "activity.group.other": "Otros",
  "activity.channel.email": "Correo electrónico (SMTP)",
  "activity.channel.ntfy": "Tema {topic} en {host}",
  "activity.channel.webhookSigned":
    "POST de JSON a cualquier URL, firmado con HMAC-SHA256",
  "activity.channel.webhook": "POST de JSON a cualquier URL",
  "activity.channel.email.summary": "SMTP mediante {host}, para {to}",
  "activity.channel.apprise":
    "POST a un punto de conexión de la API de Apprise",
  "activity.row.markRead.aria": "Marcar como leída: {title}",
  "activity.tabs.all": "Todas",
  "activity.tabs.unread": "No leídas",
  "activity.tabs.warnings": "Advertencias",
  "activity.tabs.errors": "Errores",
  "activity.tabs.audit": "Auditoría",
  "activity.page.eyebrow": "Sistema",
  "activity.page.title": "Registro de actividad",
  "activity.page.sub":
    "Todo lo que hizo Gonzo y todo lo que se le hizo, lo más reciente primero. Los secretos se ocultan",
  "activity.page.follow": "Seguir en directo",
  "activity.page.markAllRead": "Marcar todo como leído",
  "activity.page.export": "Exportar",
  "activity.list.aria": "Actividad",
  "activity.list.loading": "Cargando el registro de actividad",
  "activity.list.loadEarlier": "Cargar eventos anteriores",
  "activity.filters.search": "Buscar eventos",
  "activity.filters.source": "Origen",
  "activity.empty.title": "Aún no ha ocurrido nada",
  "activity.empty.noMatch": "Ninguna entrada coincide",
  "activity.empty.body":
    "Aquí aparecen las tareas que terminan, los servidores que caen, los cambios de configuración y los inicios de sesión.",
  "activity.empty.noMatchBody":
    "Cambie la pestaña, el origen o la búsqueda para ver más.",
  "activity.logs.title": "Registros sin procesar",
  "activity.logs.sub": "JSON estructurado, con datos sensibles ocultos",
  "activity.logs.level": "Nivel",
  "activity.logs.empty": "Aún no hay líneas de registro en este nivel.",
  "activity.logs.debugHint":
    "Las líneas de depuración solo se conservan mientras el registro de depuración está activado.",
  "activity.logs.download": "Descargar registros",
  "activity.logs.debugUntil": "Depuración hasta las {time} · Detener",
  "activity.logs.debug15": "Depuración durante 15 min",
  "activity.bell.label": "Notificaciones",
  "activity.bell.labelUnread": "Notificaciones, {count} sin leer",
  "activity.bell.panel.aria": "Última actividad",
  "activity.bell.empty": "Aún no hay nada.",
  "activity.bell.list.aria": "Últimas entradas",
  "activity.bell.open": "Abrir el registro de actividad",
  "activity.bell.view": "Ver actividad",
  "activity.event.debridPremium": "El premium de debrid termina",
  "activity.event.seedingGoal": "Objetivo de siembra alcanzado",
  "activity.event.killSwitch": "Interruptor de seguridad de torrents",
  "activity.coded.seedingGoal.title": "{name} alcanzó su objetivo de siembra",
  "activity.coded.seedingGoal.ratio": "Ratio {ratio} alcanzado.",
  "activity.coded.seedingGoal.time": "Sembrado durante {minutes} min.",
  "activity.coded.killSwitch.down":
    "Red de torrents caída: los torrents están en pausa",
  "activity.coded.killSwitch.up":
    "La red de torrents ha vuelto: los torrents continúan",
  "activity.coded.killSwitch.reason.noInterface":
    "No se ha elegido ninguna interfaz de red.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "No se pueden listar las interfaces de red.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "La interfaz {interface} está caída.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "La interfaz {interface} no tiene dirección.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "La interfaz {interface} no existe.",
  "activity.coded.killSwitch.reason.noProxy":
    "No se ha definido ningún proxy SOCKS5.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "La dirección del proxy SOCKS5 no es válida.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "El proxy SOCKS5 no responde.",
  "activity.coded.killSwitch.reason.unknown":
    "La ruta de red no se puede usar.",
  "activity.coded.debridPremium.ending":
    "{name}: el premium termina en {days, plural, one {# día} other {# días}}",
  "activity.coded.debridPremium.today": "{name}: el premium termina hoy",
  "activity.coded.debridPremium.ended": "{name}: el premium ha terminado",
  "activity.coded.debridPremium.detail":
    "Cuenta {service} {name}, premium hasta {date}. Renuévala para que las descargas sigan pasando por esta cuenta.",
  "activity.coded.source.down":
    "{kind, select, debrid {Cuenta debrid} remote {Fuente remota} http {Sitio} other {Fuente}} {name}: no funciona",
  "activity.coded.source.up":
    "{kind, select, debrid {Cuenta debrid} remote {Fuente remota} http {Sitio} other {Fuente}} {name}: vuelve a funcionar",
  "activity.coded.source.reason.tokenRefused":
    "El servicio rechazó el token de API.",
  "activity.coded.source.reason.premiumExpired": "El premium ha terminado.",
  "activity.coded.source.reason.serviceDown": "El servicio está fallando.",
  "activity.coded.source.reason.unreachable":
    "No se puede acceder a la fuente.",
  "activity.coded.source.reason.unknown": "No funciona.",
  "activity.event.sourceDown": "Fuente caída o recuperada",
} satisfies Record<keyof typeof activity, string>;
