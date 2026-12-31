import type { servers } from "../en/servers.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esServers = {
  "servers.page.sub":
    "{servers, plural, one {# servidor} other {# servidores}} · {conns} conexiones permitidas · ajuste automático {tuner, select, on {activado} other {desactivado}} · los artículos que faltan se reintentan en los servidores de respaldo por prioridad",
  "servers.page.import": "Importar desde SABnzbd",
  "servers.page.testAll": "Probar todos",
  "servers.page.add": "Añadir servidor",
  "servers.page.empty.title": "Aún no hay servidores",
  "servers.page.empty.description":
    "Añada su proveedor de Usenet para empezar a descargar.",
  "servers.page.error.delete": "No se pudo eliminar {name}: {error}",
  "servers.page.error.deleteAccount":
    "No se pudo eliminar la cuenta {name}: {error}",
  "servers.page.error.change": "No se pudo cambiar {name}: {error}",
  "servers.page.delete.server.title": "¿Eliminar este servidor?",
  "servers.page.delete.server.confirm": "Eliminar servidor",
  "servers.page.delete.server.body":
    "se quitará. Las tareas ya descargadas no se ven afectadas.",
  "servers.page.delete.account.title": "¿Eliminar esta cuenta?",
  "servers.page.delete.account.confirm": "Eliminar cuenta",
  "servers.page.delete.account.bodyBefore": "La cuenta",
  "servers.page.delete.account.bodyAfter":
    "se elimina. Sus servidores se conservan y cada uno usa su propio límite de conexiones.",
  "servers.serverCard.primary": "Principal",
  "servers.serverCard.fallback": "Respaldo",
  "servers.serverCard.noTls": "Sin TLS",
  "servers.serverCard.priority": "Prioridad {n}",
  "servers.serverCard.required": "Obligatorio",
  "servers.serverCard.optional": "Opcional",
  "servers.serverCard.group": "Grupo {name}",
  "servers.serverCard.skipped": "Omitido",
  "servers.serverCard.down": "Caído",
  "servers.replies.title": "Respuestas del servidor",
  "servers.replies.line": "Errores: {top} ×{count} en la última hora",
  "servers.replies.lineMore":
    "Errores: {top} ×{count} en la última hora, y {more, plural, one {# respuesta más} other {# respuestas más}}",
  "servers.replies.details": "Detalles",
  "servers.replies.hide": "Ocultar",
  "servers.replies.col.reply": "Respuesta",
  "servers.replies.col.what": "Qué significa",
  "servers.replies.col.hour": "Última hora",
  "servers.replies.col.total": "Desde el inicio",
  "servers.replies.col.last": "Visto por última vez",
  "servers.replies.erroring": "Errores",
  "servers.replies.kind.not_found": "no encontrado",
  "servers.replies.kind.removed": "eliminado",
  "servers.replies.kind.error": "error",
  "servers.replies.kind.connection": "conexión",
  "servers.replies.explain.400":
    "El servidor se está apagando o pide intentarlo más tarde (servicio no disponible temporalmente).",
  "servers.replies.explain.411":
    "El servidor no tiene el artículo (no existe ese grupo de noticias o artículo).",
  "servers.replies.explain.423":
    "El servidor no tiene el artículo (no hay ningún artículo con ese número).",
  "servers.replies.explain.430":
    "El servidor no tiene el artículo: caducó o nunca se recibió.",
  "servers.replies.explain.451":
    "Eliminado por motivos legales: el proveedor retiró el artículo (una retirada). Otro proveedor aún puede tenerlo.",
  "servers.replies.explain.480":
    "El servidor pide iniciar sesión antes de responder.",
  "servers.replies.explain.481":
    "El servidor rechazó el nombre de usuario o la contraseña.",
  "servers.replies.explain.482":
    "Se rechazó el inicio de sesión: la cuenta está bloqueada o la autenticación está fuera de secuencia.",
  "servers.replies.explain.502":
    "El servidor rechazó la conexión o el inicio de sesión: demasiadas conexiones para la cuenta, o la cuenta no tiene permiso.",
  "servers.replies.explain.503":
    "El servidor no puede atender ahora (fallo del programa o una función que no admite).",
  "servers.replies.explain.other":
    "El servidor respondió con un código que Gonzo no conoce; se muestra su propio texto.",
  "servers.replies.explain.timeout":
    "El servidor no respondió a tiempo (tiempo de espera agotado).",
  "servers.replies.explain.reset":
    "El servidor o la red restablecieron o interrumpieron la conexión.",
  "servers.replies.explain.refused":
    "El servidor rechazó la conexión: compruebe el host y el puerto.",
  "servers.replies.explain.tls":
    "Falló la conexión segura (TLS): compruebe el certificado y el ajuste de TLS.",
  "servers.replies.explain.dns": "No se pudo resolver el nombre del host.",
  "servers.replies.explain.eof":
    "El servidor cerró la conexión a mitad de una respuesta.",
  "servers.serverCard.healthy": "Correcto",
  "servers.serverCard.enable": "Activar {name}",
  "servers.serverCard.speed": "Velocidad",
  "servers.serverCard.latency": "Latencia p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Faltan",
  "servers.serverCard.recovered": "Recuperados",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Hoy",
  "servers.serverCard.connections": "Conexiones",
  "servers.serverCard.connections.tuner":
    "Conexiones · ajuste automático: {word}",
  "servers.serverCard.connections.fallback":
    "Conexiones · se usa solo para artículos que faltan",
  "servers.serverCard.quotaUsed": "La cuota está agotada.",
  "servers.serverCard.forecast": "{when} · quedan {days} días a {rate} al día",
  "servers.serverCard.forecast.renews": "Se renueva antes de agotarse",
  "servers.serverCard.forecast.runsOut": "Se agota {date}",
  "servers.serverCard.test.aria": "Probar {name}",
  "servers.serverCard.edit.aria": "Editar {name}",
  "servers.serverCard.tuningLog": "Registro de ajuste",
  "servers.serverCard.tuningLog.aria": "Registro de ajuste de {name}",
  "servers.serverCard.more": "Más opciones de {name}",
  "servers.serverCard.requiredNote":
    "Es obligatorio: las descargas se pausan hasta que responda.",
  "servers.model.cost.block": "Coste del bloque · {amount}",
  "servers.model.cost.blockFor": "Coste del bloque · {amount} por {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} usados",
  "servers.model.cost.monthly": "Coste mensual · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB con la cuota completa",
  "servers.model.tuner.starting": "iniciando",
  "servers.model.tuner.probing": "sondeando",
  "servers.model.tuner.holding": "manteniendo",
  "servers.model.tuner.settled": "estabilizado",
  "servers.model.tuner.idle": "esperando trabajo",
  "servers.model.tuner.pinned": "fijado",
  "servers.model.tuner.at": "{word} en {n}",
  "servers.model.decision.start": "inicio",
  "servers.model.decision.cap": "límite",
  "servers.model.decision.pin": "fijar",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "aumentar",
  "servers.model.decision.shrink": "reducir",
  "servers.model.decision.hold": "mantener",
  "servers.model.down.retryNow": "Reintentando ahora.",
  "servers.model.down.retryIn": "Próximo reintento en {time}.",
  "servers.model.down.failed": "La conexión falló",
  "servers.model.down.askedNow": "Se consulta de nuevo ahora.",
  "servers.model.down.askedAt":
    "Se consultará de nuevo a las {at}, dentro de {time}.",
  "servers.model.down.skipped":
    "Servidor opcional, omitido desde {since} tras {failures, plural, one {# fallo} other {# fallos}}. {when}",
  "servers.model.down.body":
    "Caído desde {since} tras {failures, plural, one {# fallo} other {# fallos}}. {retry} Compruebe el nombre de usuario y la contraseña, o la caducidad de la cuenta.",
  "servers.model.quota.block": "Cuota de bloque · sin reinicio",
  "servers.model.quota": "Cuota",
  "servers.model.quota.period":
    "{period, select, daily {Cuota diaria} weekly {Cuota semanal} other {Cuota mensual}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Cuota diaria} weekly {Cuota semanal} other {Cuota mensual}} · se reinicia {reset}",
  "servers.testAlert.dns": "Servidor no encontrado",
  "servers.testAlert.tcp": "No se pudo conectar",
  "servers.testAlert.proxy": "Falló el proxy",
  "servers.testAlert.tls": "Falló la conexión segura",
  "servers.testAlert.auth": "Falló la autenticación",
  "servers.testAlert.failed": "La prueba falló",
  "servers.testAlert.error": "No se pudo ejecutar la prueba",
  "servers.testAlert.testing": "Probando la conexión…",
  "servers.testAlert.connected": "Conectado",
  "servers.testAlert.connectedIn": "Conectado en {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: admitido (profundidad usada: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: no admitido (profundidad usada: {depth}).",
  "servers.endpoints.pipeline.ok": "Profundidad de pipelining {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining no admitido: profundidad {depth} de {configured}. {reason}",
  "servers.testAlert.noRetention": "El servidor no informa de su retención.",
  "servers.testAlert.retention":
    "Retención: {days, plural, one {# día} other {# días}}.",
  "servers.testAlert.used":
    "Se usó {family}{address}{asSet, select, yes {, según lo configurado} other {}}",
  "servers.testAlert.familySet":
    "Familia de direcciones establecida en {family}",
  "servers.testAlert.proxyUsed": "A través del proxy SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Sin proxy",
  "servers.testAlert.certExpired": "el certificado caducó el {date}",
  "servers.testAlert.certValid": "certificado válido hasta el {date}",
  "servers.tunerCard.title": "Decisiones del ajuste automático · {name}",
  "servers.tunerCard.sub":
    "Se mide cada {seconds} s con histéresis; los ajustes manuales fijan el número",
  "servers.tunerCard.pinned.aria": "Conexiones fijadas de {name}",
  "servers.tunerCard.set": "Aplicar",
  "servers.tunerCard.set.aria": "Fijar {name} en este número de conexiones",
  "servers.tunerCard.mode.aria": "Modo de ajuste",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Fijar",
  "servers.tunerCard.error.range": "Introduzca un número entero de 1 a {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Introduzca un número entero de 1 al tope",
  "servers.tunerCard.notRunning":
    "El ajuste adaptativo no está en marcha para este servidor.",
  "servers.tunerCard.disabled":
    "El ajuste se pausa mientras este servidor está desactivado.",
  "servers.tunerCard.none": "Aún no hay decisiones de ajuste.",
  "servers.tunerCard.table.aria": "Decisiones de ajuste de {name}",
  "servers.tunerCard.col.time": "Hora",
  "servers.tunerCard.col.connections": "Conexiones",
  "servers.tunerCard.col.decision": "Decisión",
  "servers.tunerCard.col.reason": "Motivo",
  "servers.tunerCard.col.goodput": "Rendimiento útil",
  "servers.tunerCard.fewer": "Mostrar menos",
  "servers.tunerCard.older": "Mostrar {count} más antiguas",
  "servers.accountsCard.title": "Cuentas compartidas",
  "servers.accountsCard.sub":
    "Las entradas que comparten una cuenta de proveedor se reparten su cupo de conexiones",
  "servers.accountsCard.new": "Nueva cuenta",
  "servers.accountsCard.none":
    "No hay cuentas compartidas. Dé el mismo cupo a dos entradas de una misma cuenta de proveedor añadiéndolas a una cuenta.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "aún sin servidores",
  "servers.accountsCard.connections": "{used} / {max} conexiones",
  "servers.accountsCard.edit": "Editar la cuenta {name}",
  "servers.accountsCard.error.name": "El nombre de la cuenta es obligatorio",
  "servers.accountsCard.error.max":
    "Una cuenta necesita un límite de conexiones compartido de al menos 1",
  "servers.accountsCard.name": "Nombre de la cuenta",
  "servers.accountsCard.shared": "Conexiones compartidas",
  "servers.accountsCard.shared.hint": "Todas sus entradas juntas",
  "servers.accountsCard.members": "Servidores de esta cuenta",
  "servers.accountsCard.addFirst": "Añada primero un servidor.",
  "servers.accountsCard.save": "Guardar cuenta",
  "servers.form.error.host": "El nombre del host es obligatorio",
  "servers.form.error.port": "El puerto debe estar entre 1 y 65535",
  "servers.form.error.maxConns": "Se necesita al menos una conexión",
  "servers.form.error.pipelineDepth":
    "La profundidad de pipeline debe ser al menos 1",
  "servers.form.error.priority": "La prioridad debe ser un número entero",
  "servers.form.error.retention": "La retención no puede ser negativa",
  "servers.form.error.providerGroup":
    "El nombre del grupo tiene un máximo de 64 caracteres",
  "servers.form.error.proxy":
    "Use una dirección socks5://, por ejemplo socks5://proxy.lan:1080",
  "servers.form.error.accountName": "El nombre de la cuenta es obligatorio",
  "servers.form.error.accountMax":
    "Una cuenta necesita un límite de conexiones compartido de al menos 1",
  "servers.form.error.costNegative": "El coste no puede ser negativo",
  "servers.form.error.currency":
    "La moneda debe ser un código de tres letras, como USD",
  "servers.form.error.quotaNegative": "La cuota no puede ser negativa",
  "servers.form.error.quotaPeriod":
    "Elija diaria, semanal o mensual para una cuota",
  "servers.form.error.weekday":
    "El día de la semana debe ser de domingo a sábado",
  "servers.form.error.monthDay": "El día del mes debe estar entre 1 y 28",
  "servers.serverForm.error.save": "No se pudo guardar el servidor",
  "servers.serverForm.edit": "Editar {name}",
  "servers.serverForm.description":
    "Se guarda solo tras una prueba correcta, salvo que guarde de todos modos",
  "servers.serverForm.saveChanges": "Guardar cambios",
  "servers.serverForm.saveServer": "Guardar servidor",
  "servers.serverForm.saveAnyway": "Guardar de todos modos",
  "servers.serverForm.name": "Nombre para mostrar",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Puerto",
  "servers.serverForm.tls": "TLS con validación de certificado",
  "servers.serverForm.username": "Nombre de usuario",
  "servers.serverForm.password": "Contraseña",
  "servers.serverForm.password.stored":
    "Hay una contraseña guardada. No se puede volver a mostrar. Escriba una nueva para reemplazarla; déjelo sin cambios para conservarla.",
  "servers.serverForm.password.hint":
    "Se guarda en este servidor y se oculta en la interfaz; ocultar no es cifrar.",
  "servers.serverForm.password.show": "Mostrar",
  "servers.serverForm.password.hide": "Ocultar",
  "servers.serverForm.maxConns": "Conexiones máx.",
  "servers.serverForm.maxConns.hint":
    "Un tope; el ajuste automático encuentra el número óptimo",
  "servers.serverForm.pipelineDepth": "Profundidad de pipeline",
  "servers.serverForm.ipVersion": "Familia de direcciones",
  "servers.serverForm.ipVersion.hint":
    "Automático toma la que prefiera el sistema. Elija una cuando la otra tenga una ruta defectuosa",
  "servers.serverForm.ipVersion.auto": "Automático",
  "servers.serverForm.ipVersion.v4": "Solo IPv4",
  "servers.serverForm.ipVersion.v6": "Solo IPv6",
  "servers.serverForm.proxy": "Proxy SOCKS5",
  "servers.serverForm.proxy.placeholder":
    "Usar el proxy del servidor de noticias",
  "servers.serverForm.proxy.hint":
    "socks5://[usuario:contraseña@]host:puerto. Vacío usa el proxy del servidor de noticias de Configuración, si existe. TLS se mantiene de extremo a extremo",
  "servers.serverForm.role": "Función",
  "servers.serverForm.account": "Cuenta del proveedor",
  "servers.serverForm.account.hint":
    "Comparta un cupo con otras entradas de la misma cuenta",
  "servers.serverForm.account.own": "Su propia cuenta",
  "servers.serverForm.account.new": "Nueva cuenta compartida…",
  "servers.serverForm.group": "Grupo del proveedor",
  "servers.serverForm.group.hint":
    "Las entradas con el mismo grupo son un solo proveedor: un artículo que una de ellas indica que falta no se pide a las demás. Las entradas de una misma cuenta compartida ya están agrupadas.",
  "servers.serverForm.whenDown": "Cuando no está accesible",
  "servers.serverForm.whenDown.hint":
    "Obligatorio pausa las descargas hasta que responda de nuevo. Opcional lo omite durante un periodo de espera tras fallos de conexión repetidos.",
  "servers.serverForm.whenDown.normal": "Rodearlo",
  "servers.serverForm.whenDown.required": "Obligatorio: pausar las descargas",
  "servers.serverForm.whenDown.optional":
    "Opcional: omitirlo durante un tiempo",
  "servers.serverForm.quota": "Cuota",
  "servers.serverForm.quota.placeholder": "Sin cuota",
  "servers.serverForm.retention": "Retención (días)",
  "servers.serverForm.retention.hint":
    "Los artículos más antiguos se piden a este servidor después de los demás; 0 significa desconocida o ilimitada",
  "servers.serverForm.skipRetention":
    "Omitir artículos más antiguos que la retención",
  "servers.serverForm.skipRetention.hint":
    "Desactivado, la retención solo decide el orden. Activado, nunca se pide a este servidor un artículo más antiguo que su retención, de modo que no se hacen peticiones que no pueden tener éxito. Requiere una retención superior a 0.",
  "servers.serverForm.quotaUnit": "Unidad de cuota",
  "servers.serverForm.quotaPeriod": "Periodo de la cuota",
  "servers.serverForm.period.none": "Sin cuota",
  "servers.serverForm.period.block": "Bloque (sin reinicio)",
  "servers.serverForm.period.daily": "Diaria",
  "servers.serverForm.period.weekly": "Semanal",
  "servers.serverForm.period.monthly": "Mensual",
  "servers.serverForm.resetsOn": "Se reinicia el",
  "servers.serverForm.resetsDay": "Se reinicia el día del mes",
  "servers.serverForm.resetsDay.hint": "1 a 28",
  "servers.serverForm.priority": "Prioridad",
  "servers.serverForm.priority.hint":
    "Los números más bajos se prueban primero",
  "servers.serverForm.cost": "Coste",
  "servers.serverForm.cost.placeholder": "Sin coste",
  "servers.serverForm.currency": "Moneda",
  "servers.serverForm.costPer": "El coste es",
  "servers.serverForm.costPer.block": "Pagado una vez por la cuota",
  "servers.serverForm.costPer.month": "Pagado cada mes",
  "servers.endpoints.primaryLabel": "Etiqueta de esta dirección",
  "servers.endpoints.label": "Etiqueta",
  "servers.endpoints.label.hint":
    "Por ejemplo US o EU. Se muestra junto a la dirección en las estadísticas",
  "servers.endpoints.row": "Dirección alternativa {n}",
  "servers.endpoints.add": "Añadir una dirección alternativa",
  "servers.endpoints.hint":
    "Otro nombre de host o puerto de la misma cuenta, por ejemplo de la otra región. Se usa cuando esta falla o rinde mal, dentro del mismo límite de conexiones",
  "servers.endpoints.makePrimary": "Hacer principal",
  "servers.endpoints.makePrimary.aria":
    "Hacer principal: dirección alternativa {n}",
  "servers.endpoints.moveUp": "Subir la dirección alternativa {n}",
  "servers.endpoints.moveDown": "Bajar la dirección alternativa {n}",
  "servers.endpoints.remove": "Quitar la dirección alternativa {n}",
  "servers.endpoints.mode": "Cómo se usan las direcciones",
  "servers.endpoints.mode.failover": "Conmutación por error",
  "servers.endpoints.mode.failover.hint":
    "Todas las conexiones usan la primera dirección en buen estado. Cuando falla o rinde claramente peor, las conexiones pasan a la siguiente, y vuelven cuando la primera ha respondido a las sondas durante un tiempo",
  "servers.endpoints.mode.balance": "Equilibrio de carga",
  "servers.endpoints.mode.balance.hint":
    "Las conexiones se reparten entre las direcciones en buen estado según lo que entrega cada una y con qué frecuencia falla. Una dirección en mal estado no recibe ninguna hasta que una sonda tenga éxito",
  "servers.endpoints.tuning": "Dejar que el ajuste reordene las direcciones",
  "servers.endpoints.tuning.hint":
    "Cuando una alternativa ha sido de forma constante más estable que la primera o tiene una velocidad de transferencia claramente mayor, el ajuste la pasa al principio y registra el motivo. Puede deshacerlo, lo que además mantiene el orden tal como está",
  "servers.endpoints.spools": "Las direcciones contienen artículos distintos",
  "servers.endpoints.spools.hint":
    "Desactivado para las regiones de un mismo proveedor: un artículo que una dirección indica que falta no se pide a las demás. Actívelo cuando sean almacenes independientes",
  "servers.endpoints.ceiling":
    "El límite de conexiones y el límite compartido de la cuenta cuentan todas las direcciones juntas, también mientras las conexiones pasan de una a otra",
  "servers.endpoints.state.down": "Caída",
  "servers.endpoints.state.using": "En uso",
  "servers.endpoints.state.balancing": "En rotación",
  "servers.endpoints.state.standby": "En espera",
  "servers.endpoints.weight": "Cuota {pct}",
  "servers.endpoints.downSince":
    "Caída desde {since}: {error}. Próxima sonda {next}, {ok} seguidas con éxito",
  "servers.endpoints.fig.connections": "Conexiones",
  "servers.endpoints.fig.data": "Datos",
  "servers.endpoints.fig.articles": "Artículos",
  "servers.endpoints.fig.answers":
    "{ok} encontrados, {missing} faltan, {failed} fallidos",
  "servers.endpoints.fig.articles.title":
    "{pct} de las respuestas indicaban que faltaba",
  "servers.endpoints.fig.latency": "Latencia p95",
  "servers.endpoints.stats.aria": "Direcciones de {name}",
  "servers.endpoints.stats.failover": "Direcciones, conmutación por error",
  "servers.endpoints.stats.balance": "Direcciones, equilibrio de carga",
  "servers.serverCard.endpoints.failover":
    "{n} direcciones, conmutación por error",
  "servers.serverCard.endpoints.balance": "{n} direcciones, equilibradas",
  "servers.form.error.endpointLabel":
    "La etiqueta tiene un máximo de 32 caracteres",
  "servers.form.error.endpointTwice": "Esta dirección aparece dos veces",
  "servers.replies.col.endpoint": "Dirección",
  "servers.testAlert.endpoints.allOk": "Las {n} direcciones se conectan",
  "servers.testAlert.endpoints.failed":
    "{bad} de {n} direcciones no se conectan",
  "servers.testAlert.endpoints.row.ok":
    "conectada en {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "sin TLS",
  "servers.endpointTuner.title": "Orden de direcciones de {name}",
  "servers.endpointTuner.sub":
    "El ajuste pasa una dirección al principio solo después de que haya sido de forma constante mejor que la primera durante al menos 15 minutos (tres muestras): menos errores, más estable o una velocidad de transferencia claramente mayor. Cada cambio indica sus cifras",
  "servers.endpointTuner.none":
    "El ajuste no ha cambiado el orden de las direcciones",
  "servers.endpointTuner.locked":
    "El orden está bloqueado: el ajuste lo deja como está",
  "servers.endpointTuner.table.aria":
    "Cambios de orden de direcciones de {name}",
  "servers.endpointTuner.col.order": "Nuevo orden",
  "servers.endpointTuner.figure":
    "{name}: {requests} peticiones, {errors} errores, {speed} por conexión, caída {downs} veces",
  "servers.endpointTuner.undone": "Deshecho",
  "servers.endpointTuner.undo": "Deshacer",
  "servers.endpointTuner.undo.aria":
    "Deshacer la última reordenación de las direcciones de {name}",
  "servers.hours.title": "Horas del proveedor de {name}",
  "servers.hours.sub":
    "Gonzo compara cada día de la semana y hora con las demás horas del servidor durante las últimas 4 semanas. Los días y las horas están en la zona horaria de la programación, {zone}",
  "servers.hours.server": "Servidor",
  "servers.hours.mode.label": "Horas del proveedor de {name}",
  "servers.hours.mode.off": "Desactivado",
  "servers.hours.mode.suggest": "Solo sugerir",
  "servers.hours.mode.apply": "Aplicar",
  "servers.hours.mode.hint.off":
    "Desactivado: no se examinan las horas de este servidor y no se cambia nada",
  "servers.hours.mode.hint.suggest":
    "Solo sugerir: las horas malas se muestran aquí y no se cambia nada",
  "servers.hours.mode.hint.apply":
    "Aplicar: en una hora mala este servidor baja de prioridad para los artículos nuevos y se usan primero los demás servidores; cada cambio se registra y se puede deshacer",
  "servers.hours.hold": "Retener este servidor en las horas malas",
  "servers.hours.hold.hint":
    "En lugar de solo bajar su prioridad. Un servidor retenido se sigue consultando por los artículos que ningún otro servidor tiene, y nunca se retiene si ningún otro servidor puede sustituirlo",
  "servers.hours.notEnough.title": "Aún no hay suficientes datos",
  "servers.hours.notEnough.body":
    "Hay {days} días de historial por ahora. Gonzo necesita unas 3 semanas, y al menos 6 días de la semana y horas con 3 o más observaciones cada uno, antes de marcar nada",
  "servers.hours.now.none":
    "{day} {hour} no es una hora mala para este servidor",
  "servers.hours.now.lowered":
    "{day} {hour} es una hora mala: este servidor baja de prioridad hasta que termine",
  "servers.hours.now.held":
    "{day} {hour} es una hora mala: este servidor queda retenido hasta que termine",
  "servers.hours.now.wouldLower":
    "{day} {hour} es una hora mala. Con Aplicar, este servidor bajaría de prioridad",
  "servers.hours.now.wouldHold":
    "{day} {hour} es una hora mala. Con Aplicar, este servidor quedaría retenido",
  "servers.hours.now.blocked":
    "{day} {hour} es una hora mala, pero no se cambia nada: ningún otro servidor podría hacerse cargo a esta hora",
  "servers.hours.grid.region": "Mapa de día de la semana por hora de {name}",
  "servers.hours.grid.aria":
    "Horas del proveedor de {name}, día de la semana por hora en {zone}. Las teclas de flecha mueven, Intro selecciona una hora",
  "servers.hours.corner": "Día y hora",
  "servers.hours.legend.aria": "Qué significan las celdas",
  "servers.hours.kind.none": "Sin datos",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Lenta",
  "servers.hours.kind.failing": "Con fallos",
  "servers.hours.kind.both": "Lenta y con fallos",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "LF",
  "servers.hours.cell.detail":
    "{speed} frente a una típica de {typical}, {failed} de los artículos fallaron, observada {n} veces",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Seleccione una hora en el mapa para ver sus cifras",
  "servers.hours.detail.title": "{day}, de {from} a {to}",
  "servers.hours.detail.noData":
    "El servidor entregó demasiado poco en esta hora, en las últimas 4 semanas, para poder decir nada",
  "servers.hours.detail.speed": "Velocidad durante la transferencia",
  "servers.hours.detail.fail": "Artículos fallidos",
  "servers.hours.detail.obs": "Observada",
  "servers.hours.detail.vs": "{value} (típica {typical})",
  "servers.hours.detail.obsValue": "{n} veces en 4 semanas",
  "servers.hours.detail.fine":
    "Sin marcar: esta hora es parecida a las demás horas del servidor",
  "servers.hours.rule.button": "Convertir en regla del programador",
  "servers.hours.rule.aria":
    "Convertir en regla del programador: {day}, de {from} a {to} de {name}",
  "servers.hours.rule.hint":
    "Añade una regla que desactiva el servidor el {day}, de {from} a {to}",
  "servers.hours.rule.added":
    "Se añadió la regla del programador «{name}». Edítela o elimínela en Configuración, Programación",
  "servers.hours.marked.title": "Horas marcadas como peores",
  "servers.hours.marked.none":
    "Ningún día de la semana y hora está marcado como claramente peor para este servidor",
  "servers.hours.marked.aria": "Horas marcadas como peores para {name}",
  "servers.hours.col.when": "Día y hora",
  "servers.hours.col.kind": "Tipo",
  "servers.hours.col.change": "Cambio",
  "servers.hours.log.title": "Cambios realizados por el ajuste",
  "servers.hours.log.none":
    "El ajuste no ha cambiado nada en las horas de este servidor",
  "servers.hours.log.aria": "Cambios de horas del proveedor de {name}",
  "servers.hours.change.lower": "Prioridad bajada",
  "servers.hours.change.hold": "Retenido",
  "servers.hours.change.restore": "Terminado",
  "servers.hours.undone": "Deshecho",
  "servers.hours.undo": "Deshacer",
  "servers.hours.undo.aria":
    "Deshacer el cambio de horas del proveedor de {name}; el servidor pasa a solo sugerir",
  "sources.add": "Añadir fuente",
  "sources.add.nzb": "Servidor Usenet",
  "sources.add.debrid": "Cuenta Debrid",
  "sources.add.remote": "Fuente remota",
  "sources.add.http": "Acceso a un sitio web",
  "sources.col.source": "Fuente",
  "sources.col.kind": "Protocolo",
  "sources.col.state": "Estado",
  "sources.col.speed": "Velocidad",
  "sources.col.conns": "Conexiones o pares",
  "sources.col.quota": "Cuota",
  "sources.col.error": "Último error",
  "sources.col.enabled": "Activa",
  "sources.detail": "Fuente seleccionada",
  "sources.empty.title": "Aún no hay fuentes",
  "sources.empty.description":
    "Añade un servidor Usenet, una cuenta Debrid o una fuente remota para que Gonzo tenga de dónde descargar.",
  "sources.empty.filtered": "Ninguna fuente coincide con estos filtros",
  "sources.filter.all": "Todas",
  "sources.filter.kind": "Protocolo",
  "sources.filter.state": "Estado",
  "sources.quota.bytes": "{used} de {limit}",
  "sources.quota.slots": "{used} de {limit} plazas",
  "sources.rename": "Renombrar",
  "sources.rename.invalid": "El nombre está vacío o es demasiado largo.",
  "sources.rename.label": "Nombre",
  "sources.settings.title": "Ajustes del protocolo",
  "sources.settings.sub":
    "Límites compartidos, orden y reglas de todo un protocolo",
  "sources.stat.of": "de {total} funcionan",
  "sources.stat.peers": "{n} pares",
  "sources.stat.problems": "{slow} lentas · {down} caídas",
  "sources.stat.remote": "Remotas y web",
  "sources.stat.servers": "{n} servidores · {conns} conexiones",
  "sources.stat.sources": "Fuentes",
  "sources.stat.working": "{n} funcionan",
  "sources.sub": "{up} de {total} fuentes funcionan",
  "sources.switch": "Activar o desactivar {name}",
  "sources.table": "Fuentes",
  "sources.torrentNetwork": "Red de torrents",
  "sources.reason.switched_off": "Desactivada",
  "sources.reason.unavailable":
    "Esta compilación no tiene cliente para este protocolo",
  "sources.reason.server_down":
    "Caída tras {failures} fallos, se reintenta a las {time}",
  "sources.reason.erroring": "{n} errores en la última hora",
  "sources.reason.high_latency": "Respuestas lentas (p95 {ms} ms)",
  "sources.reason.other": "Consulta la fuente para más detalles",
  "sources.reason.path_down":
    "La ruta de red está caída, los torrents quedan retenidos",
  "sources.reason.premium_expired": "El premium ha terminado",
  "sources.reason.protocol_disabled":
    "{protocol} está desactivado en los ajustes de protocolos",
  "sources.reason.rate_limited": "Limitada hasta las {time}",
  "sources.reason.service_down":
    "El servicio está caído, se reintenta a las {time}",
  "sources.reason.slots_full": "{used} de {limit} plazas en uso",
  "sources.reason.token_refused": "El servicio rechazó el token",
  "sources.reason.unreachable": "No accesible",
  "sources.error.auth_failed": "Inicio de sesión rechazado",
  "sources.error.connection_lost": "Conexión perdida",
  "sources.error.connection_refused": "Conexión rechazada",
  "sources.error.dns_failed": "Falló la resolución del nombre",
  "sources.error.failed": "Falló",
  "sources.error.path_down": "Ruta de red caída",
  "sources.error.rate_limited": "Limitada por tasa",
  "sources.error.timeout": "Tiempo agotado",
  "sources.error.tls_failed": "Falló TLS",
} satisfies Record<keyof typeof servers, string>;
