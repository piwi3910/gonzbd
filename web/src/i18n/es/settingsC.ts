import type { settingsC } from "../en/settingsC.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSettingsC = {
  "settings.signInBox.idle.1d": "1 día",
  "settings.signInBox.idle.7d": "7 días",
  "settings.signInBox.idle.30d": "30 días",
  "settings.signInBox.idle.never": "Nunca",
  "settings.signInBox.idleSaved": "Tiempo de inactividad guardado",
  "settings.signInBox.idleFailed":
    "No se pudo guardar el tiempo de inactividad",
  "settings.signInBox.signedOut": "Sesión cerrada en {device}",
  "settings.signInBox.signOutFailed": "No se pudo cerrar esa sesión",
  "settings.signInBox.title": "Su inicio de sesión",
  "settings.signInBox.description":
    "Las passkeys funcionan con Touch ID, Windows Hello y teléfonos",
  "settings.signInBox.passkeys": "Passkeys",
  "settings.signInBox.noPasskeys": "Aún no hay passkeys",
  "settings.signInBox.needPublicUrl":
    "Defina GONZO_PUBLIC_URL para activar las passkeys",
  "settings.signInBox.removePasskey": "Quitar la passkey {name}",
  "settings.signInBox.addPasskey": "Añadir passkey",
  "settings.signInBox.password": "Contraseña",
  "settings.signInBox.passwordHint":
    "{changed}; solo se necesita sin una passkey",
  "settings.signInBox.change": "Cambiar",
  "settings.signInBox.twoFactor": "Código de dos factores",
  "settings.signInBox.twoFactorHint":
    "Se pide tras una contraseña, nunca tras una passkey",
  "settings.signInBox.twoFactor.aria": "Dos factores",
  "settings.signInBox.idleLabel": "Cerrar las sesiones inactivas después de",
  "settings.signInBox.idle.aria": "Tiempo de inactividad",
  "settings.signInBox.activeSessions": "Sesiones activas",
  "settings.signInBox.thisSession": "Esta sesión",
  "settings.signInBox.current": "Actual",
  "settings.signInBox.signOutAria": "Cerrar sesión en {device}",
  "settings.signInBox.signOut": "Cerrar sesión",
  "settings.signInBox.passkeyAdded": "Se añadió la passkey {name}",
  "settings.signInBox.passkeyRemoved": "Se quitó la passkey {name}",
  "settings.signInBox.passwordChanged": "Se cambió su contraseña",
  "settings.signInBox.twoFactorOff": "Los dos factores están desactivados",
  "settings.users.scope.full.label": "Acceso completo",
  "settings.users.scope.full.can": "Completo: añadir, cola, historial, quitar",
  "settings.users.scope.addOnly.label": "Solo añadir",
  "settings.users.scope.addOnly.can": "Solo añadir",
  "settings.users.scope.readOnly.label": "Solo lectura",
  "settings.users.scope.readOnly.can": "Solo lectura",
  "settings.users.scope.ownJobs.label": "Añadir y leer sus propias tareas",
  "settings.users.scope.ownJobs.can": "Solo añadir y leer",
  "settings.users.scope.metrics.label": "Solo métricas (Prometheus)",
  "settings.users.scope.metrics.can": "Solo lee /metrics",
  "settings.users.scope.mcp.label": "MCP (solo lectura)",
  "settings.users.scope.mcp.can": "Solo lee a través del servidor MCP",
  "settings.users.scope.stream.label": "Solo reproducir medios",
  "settings.users.scope.stream.can":
    "Reproduce los archivos multimedia de las tareas, nada más",
  "settings.users.scope.widget.label": "Widget del panel",
  "settings.users.scope.widget.can":
    "Lee el resumen del widget y las listas de la cola y del historial, nada más",
  "settings.users.ago.never": "nunca",
  "settings.users.ago.now": "ahora",
  "settings.users.ago.minutes": "hace {n} min",
  "settings.users.ago.yesterday": "ayer",
  "settings.users.ago.days": "hace {n} d",
  "settings.users.signIn.tokenOnly": "Solo token",
  "settings.users.signIn.passkey":
    "Passkey · {count, plural, one {# dispositivo} other {# dispositivos}}",
  "settings.users.signIn.passwordTotp": "Contraseña + TOTP",
  "settings.users.signIn.password": "Contraseña",
  "settings.users.changed.never": "Nunca cambiada",
  "settings.users.changed.today": "Cambiada hoy",
  "settings.users.changed.days":
    "Cambiada hace {count, plural, one {# día} other {# días}}",
  "settings.signInDialogs.currentPassword": "Contraseña actual",
  "settings.signInDialogs.twoFactorCode": "Código de dos factores",
  "settings.signInDialogs.addPasskey.title": "Añadir una passkey",
  "settings.signInDialogs.addPasskey.description":
    "Su dispositivo pedirá Touch ID, Windows Hello, un PIN o una llave de seguridad.",
  "settings.signInDialogs.createPasskey": "Crear passkey",
  "settings.signInDialogs.name": "Nombre",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint": "Para distinguir sus passkeys. Opcional.",
  "settings.signInDialogs.removePasskey.title": "¿Quitar la passkey {name}?",
  "settings.signInDialogs.removePasskey.description":
    "Introduzca su contraseña para confirmar. Ya no podrá iniciar sesión con ella.",
  "settings.signInDialogs.removePasskey": "Quitar passkey",
  "settings.signInDialogs.password.tooShort":
    "La nueva contraseña debe tener al menos 8 caracteres",
  "settings.signInDialogs.password.mismatch":
    "Las nuevas contraseñas no coinciden",
  "settings.signInDialogs.changePassword": "Cambiar contraseña",
  "settings.signInDialogs.newPassword": "Nueva contraseña",
  "settings.signInDialogs.confirmPassword": "Confirmar nueva contraseña",
  "settings.signInDialogs.codesCopied": "Códigos de recuperación copiados",
  "settings.signInDialogs.codesCopyFailed":
    "No se pudieron copiar los códigos de recuperación",
  "settings.signInDialogs.recovery.title": "Guarde sus códigos de recuperación",
  "settings.signInDialogs.recovery.description":
    "Cada código permite iniciar sesión una vez si pierde su autenticador. Solo se muestran ahora.",
  "settings.signInDialogs.recovery.copy": "Copiar códigos",
  "settings.signInDialogs.recovery.saved": "Ya los guardé",
  "settings.signInDialogs.recovery.aria": "Códigos de recuperación",
  "settings.signInDialogs.enrol.title": "Activar los dos factores",
  "settings.signInDialogs.enrol.description":
    "Añada esta cuenta a una aplicación de autenticación e introduzca el código que muestre.",
  "settings.signInDialogs.enrol.confirm": "Confirmar código",
  "settings.signInDialogs.enrol.start": "Iniciar",
  "settings.signInDialogs.enrol.secret": "Secreto",
  "settings.signInDialogs.enrol.secret.hint":
    "Escríbalo en su aplicación de autenticación si no puede abrir el enlace de abajo.",
  "settings.signInDialogs.enrol.link": "Enlace de configuración (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Código de la aplicación",
  "settings.signInDialogs.enrol.note":
    "Tras una contraseña, el inicio de sesión pide un código de 6 dígitos. Una passkey nunca lo pide.",
  "settings.signInDialogs.disable.title": "¿Desactivar los dos factores?",
  "settings.signInDialogs.disable.description":
    "Introduzca su contraseña para confirmar. Sus códigos de recuperación dejarán de funcionar.",
  "settings.signInDialogs.disable.button": "Desactivar",
  "settings.signInDialogs.password": "Contraseña",
  "settings.usersBox.signIn.password": "Contraseña",
  "settings.usersBox.signIn.token":
    "Solo token: un enlace para una pantalla de pared",
  "settings.usersBox.role.admin": "Administrador: cambia todo",
  "settings.usersBox.role.viewer": "Espectador: ve, no puede cambiar",
  "settings.usersBox.enterUsername": "Introduzca un nombre de usuario",
  "settings.usersBox.passwordTooShort":
    "La contraseña debe tener al menos 8 caracteres",
  "settings.usersBox.invite.title": "Invitar usuario",
  "settings.usersBox.invite.descriptionToken":
    "Un espectador que inicia sesión con un enlace, no con una contraseña: para una pantalla de pared. Recibirá el enlace una sola vez, después de crearlo.",
  "settings.usersBox.invite.descriptionPassword":
    "Inicia sesión con esta contraseña y después puede añadir una passkey propia.",
  "settings.usersBox.invite.createKiosk": "Crear quiosco",
  "settings.usersBox.invite.createUser": "Crear usuario",
  "settings.usersBox.username": "Nombre de usuario",
  "settings.usersBox.email": "Correo electrónico",
  "settings.usersBox.email.optional": "Opcional",
  "settings.usersBox.signInField": "Inicio de sesión",
  "settings.usersBox.role": "Rol",
  "settings.usersBox.role.tokenHint":
    "Una cuenta solo con token siempre es de espectador",
  "settings.usersBox.initialPassword": "Contraseña inicial",
  "settings.usersBox.updated": "Se actualizó a {name}",
  "settings.usersBox.edit.title": "Editar a {name}",
  "settings.usersBox.resetPassword": "Restablecer contraseña",
  "settings.usersBox.resetPassword.hint":
    "Déjelo vacío para conservar la contraseña actual. Todas sus sesiones se cerrarán.",
  "settings.usersBox.resetTotp": "Restablecer los dos factores",
  "settings.usersBox.resetTotp.hint":
    "Elimina el autenticador y los códigos de recuperación; puede volver a registrarse.",
  "settings.usersBox.deleted": "Se eliminó a {name}",
  "settings.usersBox.title": "Usuarios",
  "settings.usersBox.sub":
    "Los espectadores lo ven todo y no cambian nada: sin pausar, añadir ni eliminar",
  "settings.usersBox.inviteButton": "Invitar usuario",
  "settings.usersBox.what": "los usuarios",
  "settings.usersBox.col.user": "Usuario",
  "settings.usersBox.col.role": "Rol",
  "settings.usersBox.col.signIn": "Inicio de sesión",
  "settings.usersBox.col.lastActive": "Última actividad",
  "settings.usersBox.col.actions": "Acciones",
  "settings.usersBox.badge.admin": "Administrador",
  "settings.usersBox.badge.viewer": "Espectador",
  "settings.usersBox.revoked": " · revocado",
  "settings.usersBox.now": "ahora",
  "settings.usersBox.editAria": "Editar a {name}",
  "settings.usersBox.moreAria": "Más opciones para {name}",
  "settings.usersBox.rotateToken": "Rotar token",
  "settings.usersBox.revokeToken": "Revocar token",
  "settings.usersBox.deleteUser": "Eliminar usuario",
  "settings.usersBox.invited": "Se invitó a {name}",
  "settings.usersBox.delete.title": "¿Eliminar a {name}?",
  "settings.usersBox.delete.body":
    "Ya no podrá iniciar sesión y sus sesiones y passkeys terminan de inmediato.",
  "settings.storageSection.check.checking": "Comprobando",
  "settings.storageSection.check.missing": "No existe",
  "settings.storageSection.check.notFolder": "No es una carpeta",
  "settings.storageSection.check.notWritable": "No se puede escribir",
  "settings.storageSection.check.writable": "Se puede escribir",
  "settings.storageSection.hint.free": "{size} libres",
  "settings.storageSection.hint.sameAsComplete": "mismo disco que completas",
  "settings.storageSection.hint.differentFromComplete":
    "disco distinto de completas",
  "settings.storageSection.hint.sameAsIncomplete":
    "mismo disco que incompletas",
  "settings.storageSection.hint.differentFromIncomplete":
    "disco distinto de incompletas",
  "settings.storageSection.thresholdRule":
    "Introduzca una proporción como 8% o un tamaño como 20 GB, o Desactivado.",
  "settings.storageSection.factorRule":
    "Introduzca un factor de 1 a 10, por ejemplo 1.1.",
  "settings.storageSection.saved": "Configuración de almacenamiento guardada",
  "settings.storageSection.savedWithNote": "Guardado, con una nota",
  "settings.storageSection.what": "la configuración de almacenamiento",
  "settings.storageSection.sameDisk":
    "Mismo disco: las tareas terminadas se mueven a su sitio",
  "settings.storageSection.differentDisk":
    "Disco distinto: las tareas terminadas se copian, se comprueban y luego se publican",
  "settings.storageSection.runningKeep":
    "Las tareas en curso conservan {dirs} hasta que terminen",
  "settings.storageSection.belowMinimum":
    "Por debajo del mínimo: las descargas en curso esperan a que haya espacio.",
  "settings.storageSection.lastScanFound":
    " La última exploración encontró {count, plural, one {# elemento} other {# elementos}}, {size}.",
  "settings.storageSection.lastScanNothing":
    " La última exploración no encontró nada.",
  "settings.storageSection.title": "Almacenamiento",
  "settings.storageSection.description":
    "Al guardar se comprueban los permisos y el espacio libre de cada carpeta",
  "settings.storageSection.save.aria": "Guardar almacenamiento",
  "settings.storageSection.incomplete": "Carpeta de incompletas",
  "settings.storageSection.incomplete.hint":
    "Descargas parciales y trabajo de reparación",
  "settings.storageSection.complete": "Carpeta de completas",
  "settings.storageSection.complete.hint": "Descargas terminadas",
  "settings.storageSection.pause": "Pausar la entrada por debajo de",
  "settings.storageSection.pause.hint":
    "En la carpeta de incompletas; las tareas esperan en lugar de fallar",
  "settings.storageSection.pause.aria": "Umbral de pausa",
  "settings.storageSection.reserve": "Reserva para la extracción",
  "settings.storageSection.reserve.hint":
    "Estimada a partir del tamaño de los archivos; los tamaños desconocidos cuentan como {factor}×",
  "settings.storageSection.reserve.aria": "Reserva de extracción",
  "settings.storageSection.orphans": "Limpiar archivos huérfanos",
  "settings.storageSection.orphans.hint":
    "Archivos que no pertenecen a ninguna tarea, revisados cada semana; se muestran antes de quitarlos",
  "settings.storageSection.orphans.auto":
    "Quitar lo que encuentre la exploración sin preguntar",
  "settings.storageSection.unimported":
    "Avisar de resultados que nadie importó",
  "settings.storageSection.unimported.hint":
    "Minutos que una descarga terminada puede quedarse en su carpeta antes de marcarse como No importada y de que se le avise; 0 lo desactiva. Solo cuentan las descargas que añadió otra aplicación.",
  "settings.storageSection.unimported.aria":
    "Minutos antes de que un resultado cuente como no importado",
  "settings.storageSection.unimported.rule":
    "Use un número entero de minutos de 0 a 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# descarga} other {# descargas}} ({size}) no importadas.",
  "settings.storageSection.unimported.show": "Mostrar en el historial",
  "settings.storageSection.owner": "Propiedad de los archivos",
  "settings.storageSection.owner.hint":
    "Propietario y modo de los archivos publicados",
  "settings.storageSection.owner.cannotChange":
    "Este proceso no puede cambiar el propietario; solo se aplica el modo.",
  "settings.storageSection.owner.aria": "Propietario de los archivos",
  "settings.storageSection.mode.aria": "Modo de los archivos",
  "settings.storageSettings.off": "Desactivado",
  "settings.storageSettings.offWord": "desactivado",
  "settings.watchSection.lastScan.never": "Aún no se ha explorado",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# archivo añadido} other {# archivos añadidos}} a las {time}",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# archivo añadido} other {# archivos añadidos}} a las {time}, {failed, plural, one {# archivo rechazado} other {# archivos rechazados}}",
  "settings.watchSection.what": "la carpeta vigilada",
  "settings.watchSection.intervalRule":
    "Introduzca segundos enteros de 1 a 3600.",
  "settings.watchSection.saved": "Carpeta vigilada guardada",
  "settings.watchSection.turnedOff": "Carpeta vigilada desactivada",
  "settings.watchSection.scan.added":
    "{count, plural, one {# archivo añadido} other {# archivos añadidos}}",
  "settings.watchSection.scan.failed":
    "{count, plural, one {No se pudo añadir # archivo.} other {No se pudieron añadir # archivos.}}",
  "settings.watchSection.scan.error": "Falló la exploración",
  "settings.watchSection.title": "Carpeta vigilada",
  "settings.watchSection.description":
    "De esta carpeta se toman archivos NZB (también los comprimidos), archivos torrent, archivos .magnet, Metalinks y archivos de enlaces (.url o .txt, una dirección por línea): se añaden y luego se mueven a processed/. Un archivo que no se puede añadir se mueve a failed/ con el motivo. Los demás archivos no se tocan",
  "settings.watchSection.save.aria": "Guardar carpeta vigilada",
  "settings.watchSection.fromConfig":
    "La carpeta procede de la configuración del contenedor hasta que guarde una aquí",
  "settings.watchSection.folder": "Carpeta",
  "settings.watchSection.folder.hint":
    "Se explora cada {seconds} s. Déjela vacía para desactivar la vigilancia",
  "settings.watchSection.folder.aria": "Carpeta vigilada",
  "settings.watchSection.interval": "Intervalo de exploración",
  "settings.watchSection.interval.hint":
    "Segundos entre exploraciones, de 1 a 3600",
  "settings.watchSection.interval.aria": "Intervalo de exploración en segundos",
  "settings.watchSection.sub": "Categoría según la subcarpeta",
  "settings.watchSection.sub.hint": "/watch/tv/x.torrent va a la categoría tv",
  "settings.watchSection.lastScan": "Última exploración",
  "settings.watchSection.scanNow": "Explorar ahora",
  "settings.timeZoneField.currentTime": "Hora actual",
  "settings.timeZoneField.label": "Zona horaria",
  "settings.timeZoneField.choices": "Opciones de {label}",
  "settings.timeZoneField.none": "Ninguna zona coincide",
  "settings.tokens.scope.stream.label": "Reproducir medios",
  "settings.tokens.scope.stream.can":
    "Reproduce los archivos multimedia de las tareas, nada más",
  "settings.tokens.scope.read.label": "Lectura",
  "settings.tokens.scope.read.can": "Solo lectura",
  "settings.tokens.scope.write.label": "Lectura y operación",
  "settings.tokens.scope.write.can": "Leer, añadir y controlar tareas",
  "settings.tokens.scope.admin.label": "Todo lo que yo puedo hacer",
  "settings.tokens.scope.admin.can": "Todo lo que usted puede hacer",
  "settings.tokens.expiry.never": "Nunca",
  "settings.tokens.expiry.30": "En 30 días",
  "settings.tokens.expiry.90": "En 90 días",
  "settings.tokens.expiry.365": "En un año",
  "settings.unpackingPolicy.enc.fail": "Hacer fallar la tarea",
  "settings.unpackingPolicy.enc.pause": "Pausar y preguntarme",
  "settings.unpackingPolicy.enc.continue":
    "Continuar y publicar el archivo tal cual",
  "settings.unpackingPolicy.dup.refuse":
    "Rechazar una copia exacta, añadir una versión similar",
  "settings.unpackingPolicy.dup.allow": "Añadirla con una nota",
  "settings.unpackingPolicy.dup.pause": "Añadirla en pausa y preguntarme",
  "settings.unpackingPolicy.dup.fail": "Añadirla como fallida",
  "settings.unpackingPolicy.dup.backup": "Conservarla como respaldo",
  "settings.unpackingPolicy.mode.off": "Desactivado",
  "settings.unpackingPolicy.mode.block": "Bloquear las extensiones de la lista",
  "settings.unpackingPolicy.mode.allow":
    "Permitir solo las extensiones de la lista",
  "settings.unpackingPolicy.what": "la configuración de extracción",
  "settings.unpackingPolicy.revealFailed": "No se pudo mostrar la lista",
  "settings.unpackingPolicy.attemptsRule": "Introduzca un número de 1 a 100.",
  "settings.unpackingPolicy.saved.passwords":
    "Configuración de contraseñas guardada",
  "settings.unpackingPolicy.saved.duplicates": "Gestión de duplicados guardada",
  "settings.unpackingPolicy.saved.unwanted":
    "Configuración de archivos no deseados guardada",
  "settings.unpackingPolicy.save.aria": "Guardar {what}",
  "settings.unpackingPolicy.section.passwords":
    "la configuración de archivos cifrados",
  "settings.unpackingPolicy.section.unwanted":
    "la configuración de archivos no deseados",
  "settings.unpackingPolicy.section.duplicates": "la gestión de duplicados",
  "settings.unpackingPolicy.enc.title": "Archivos cifrados",
  "settings.unpackingPolicy.enc.description":
    "Se prueban por orden las contraseñas de la tarea y después las de su lista; la que funciona se conserva en la tarea",
  "settings.unpackingPolicy.list": "Lista de contraseñas",
  "settings.unpackingPolicy.list.none":
    "No hay contraseñas guardadas. Una por línea; se guardan como secreto y se sellan en las copias de seguridad",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# contraseña guardada} other {# contraseñas guardadas}} como secreto y selladas en las copias de seguridad; mostrar la lista queda registrado en el registro de auditoría",
  "settings.unpackingPolicy.list.show": "Mostrar y editar",
  "settings.unpackingPolicy.list.label": "Contraseñas, una por línea",
  "settings.unpackingPolicy.list.aria": "Contraseñas",
  "settings.unpackingPolicy.tries": "Contraseñas probadas por archivo",
  "settings.unpackingPolicy.tries.hint":
    "Se detiene tras este número entre su lista y las listas suscritas juntas, que cuentan para el límite; la contraseña propia de la tarea no cuenta",
  "settings.passwordSources.what": "las fuentes de listas de contraseñas",
  "settings.passwordSources.title": "Fuentes de listas de contraseñas",
  "settings.passwordSources.sub":
    "Listas de contraseñas de archivos que Gonzo obtiene por usted y prueba después de su propia lista. Texto sin formato, una contraseña por línea, # para comentarios, hasta {entries} contraseñas. Cuentan para las contraseñas probadas por archivo",
  "settings.passwordSources.viewer":
    "Solo los administradores pueden ver o cambiar las fuentes de listas de contraseñas.",
  "settings.passwordSources.empty":
    "No hay fuentes. Gonzo no incluye ninguna lista; añada una dirección https o un archivo en la carpeta de configuración",
  "settings.passwordSources.add": "Añadir fuente",
  "settings.passwordSources.refreshAll": "Actualizar todas",
  "settings.passwordSources.refreshedAll": "Listas de contraseñas actualizadas",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# fuente actualizada} other {# fuentes actualizadas}}, {failed} con fallos, {added, plural, one {# contraseña nueva} other {# contraseñas nuevas}}",
  "settings.passwordSources.refreshAllFailed":
    "No se pudieron actualizar las listas de contraseñas",
  "settings.passwordSources.col.source": "Fuente",
  "settings.passwordSources.col.interval": "Actualización",
  "settings.passwordSources.col.passwords": "Contraseñas",
  "settings.passwordSources.col.lastFetch": "Última obtención",
  "settings.passwordSources.col.on": "Activa",
  "settings.passwordSources.col.actions": "Acciones",
  "settings.passwordSources.kind": "Tipo de fuente",
  "settings.passwordSources.kind.url": "Dirección web",
  "settings.passwordSources.kind.file":
    "Archivo en la carpeta de configuración",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "archivo",
  "settings.passwordSources.interval": "Actualización",
  "settings.passwordSources.interval.hourly": "Cada hora",
  "settings.passwordSources.interval.6h": "Cada 6 horas",
  "settings.passwordSources.interval.daily": "Diaria",
  "settings.passwordSources.interval.weekly": "Semanal",
  "settings.passwordSources.entries":
    "{count, plural, one {# contraseña} other {# contraseñas}}",
  "settings.passwordSources.never": "Aún no obtenida",
  "settings.passwordSources.failed": "Falló",
  "settings.passwordSources.enable.aria": "Usar {name}",
  "settings.passwordSources.refreshNow.aria": "Actualizar {name} ahora",
  "settings.passwordSources.edit.aria": "Editar {name}",
  "settings.passwordSources.refreshed": "{name} actualizada",
  "settings.passwordSources.refreshFailed": "{name} no se actualizó",
  "settings.passwordSources.changeFailed": "No se pudo cambiar {name}",
  "settings.passwordSources.retry":
    "Reintentar las tareas fallidas cuando una actualización añada contraseñas",
  "settings.passwordSources.retry.hint":
    "Desactivado de forma predeterminada. Tras una actualización que añadió contraseñas, las tareas que fallaron en los últimos 7 días porque un archivo necesitaba una contraseña, y que aún conservan sus archivos, se reintentan una vez",
  "settings.passwordSources.addTitle":
    "Añadir una fuente de lista de contraseñas",
  "settings.passwordSources.editTitle": "Editar {name}",
  "settings.passwordSources.name.placeholder": "Mi lista de contraseñas",
  "settings.passwordSources.address": "Dirección",
  "settings.passwordSources.address.hint":
    "Solo https. La cadena de consulta se guarda como secreto y nunca se registra",
  "settings.passwordSources.address.hintStored":
    "La dirección guardada está oculta. Introduzca la dirección completa, con su cadena de consulta, para cambiarla",
  "settings.passwordSources.headerName": "Nombre del encabezado",
  "settings.passwordSources.headerName.hint":
    "Opcional, por ejemplo Authorization o X-Token",
  "settings.passwordSources.headerValue": "Valor del encabezado",
  "settings.passwordSources.headerValue.hint":
    "Se guarda como secreto y se sella en las copias de seguridad. Ocultarlo aquí no es cifrado",
  "settings.passwordSources.headerValue.hintStored":
    "Hay un valor guardado. Escriba uno nuevo para reemplazarlo",
  "settings.passwordSources.file": "Archivo",
  "settings.passwordSources.file.hint":
    "Relativo a la carpeta de configuración ({dir}), o una ruta absoluta dentro de ella. Examinar elige una carpeta; añada el nombre del archivo",
  "settings.passwordSources.added": "Fuente añadida",
  "settings.passwordSources.saved": "Fuente guardada",
  "settings.passwordSources.deleted": "{name} quitada",
  "settings.passwordSources.deleteConfirm": "Quitar y olvidar sus contraseñas",
  "settings.passwordSources.saveFailed": "No se pudo guardar la fuente",
  "settings.unpackingPolicy.enc.when":
    "Cuando ninguna contraseña abre un archivo",
  "settings.unpackingPolicy.enc.when.hint":
    "Las categorías pueden elegir la suya en el panel Almacenamiento y categorías. Las tareas fallidas reciben el motivo encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Acción para archivos cifrados",
  "settings.unpackingPolicy.unw.title": "Archivos no deseados",
  "settings.unpackingPolicy.unw.description":
    "Se comprueban con los nombres de archivo de un NZB al añadir la tarea y de nuevo con todo lo extraído de sus archivos",
  "settings.unpackingPolicy.unw.list": "Lista de extensiones",
  "settings.unpackingPolicy.unw.list.hint":
    "Bloquear rechaza los archivos con una extensión de la lista; permitir rechaza todos los que no tengan una",
  "settings.unpackingPolicy.unw.mode.aria": "Modo de extensiones no deseadas",
  "settings.unpackingPolicy.unw.extensions": "Extensiones",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Sin el punto, sin distinguir mayúsculas; * y ? son comodines, como exe, scr o r??. Los archivos de recuperación nunca se comprueban",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Cuando un archivo no es deseado",
  "settings.unpackingPolicy.unw.when.off":
    "No tiene efecto mientras la lista esté desactivada",
  "settings.unpackingPolicy.unw.when.on":
    "El motivo se muestra en la tarea. Reanudar una tarea en pausa acepta el archivo",
  "settings.unpackingPolicy.unw.action.aria":
    "Acción para archivos no deseados",
  "settings.unpackingPolicy.dup.title": "Duplicados",
  "settings.unpackingPolicy.dup.description":
    "Un trabajo es un duplicado de otro que no ha fallado ni se ha cancelado cuando es la misma descarga (el mismo NZB, el mismo torrent por info hash o la misma dirección web o remota) o el mismo nombre y tamaño y, salvo que se rechace, cuando es la misma película (título y año) o episodio (serie, temporada y episodio, o fecha de emisión). Un PROPER o REPACK pasa una vez",
  "settings.unpackingPolicy.dup.when": "Cuando una tarea es un duplicado",
  "settings.unpackingPolicy.dup.when.hint":
    "Las categorías pueden elegir la suya en el panel Almacenamiento y categorías. El motivo y el original se muestran en la tarea. Un respaldo se inicia cuando falla el original. Las aplicaciones que añaden tareas mediante la API de SABnzbd reciben el mismo trato",
  "settings.unpackingPolicy.dup.aria": "Acción para duplicados",
  "settings.qr.tooLong":
    "El texto es demasiado largo para un código QR ({max} bytes).",
  "settings.webhooks.event.jobAdded": "Tarea añadida",
  "settings.webhooks.event.jobCompleted": "Tarea completada",
  "settings.webhooks.event.jobFailed": "Tarea fallida",
  "settings.webhooks.event.jobNotImported": "Resultado no importado",
  "settings.webhooks.event.jobHeld": "Tarea retenida",
  "settings.webhooks.event.diskLow": "Poco espacio en disco",
  "settings.webhooks.event.serverDown": "Servidor caído",
  "settings.webhooks.event.quotaLow": "Cuota del servidor",
  "settings.webhooks.event.queueFinished": "Cola terminada",
  "settings.webhooks.event.queuePaused": "Cola en pausa",
  "settings.webhooks.event.queueResumed": "Cola reanudada",
  "settings.webhooks.event.updateAvailable": "Actualización disponible",
  "settings.webhooks.event.backupUploadFailed":
    "Falló la subida de la copia de seguridad",
  "settings.webhooks.noEvents": "Sin eventos",
  "settings.webhooks.notAHeader":
    "«{line}» no es un encabezado; escríbalo como Nombre: valor.",
  "settings.webhooks.quietRule":
    "Use horas en formato de 24 horas, como 23:00–07:00.",
  "settings.webhooks.device.browser": "Navegador",
  "settings.webhooks.device.on": "{browser} en {os}",
  "settings.thirdParty.group.mediaServers": "Servidores multimedia",
  "settings.thirdParty.group.arr": "Aplicaciones *arr",
  "settings.thirdParty.group.homeAutomation": "Domótica",
  "settings.thirdParty.group.custom": "Personalizado",
  "settings.thirdParty.trigger.test": "Probar",
  "settings.thirdParty.noTriggers": "Sin disparadores",
  "settings.mqtt.summary":
    "Publica el estado en un broker MQTT, con descubrimiento de Home Assistant, y acepta comandos de pausa, reanudación y límite de velocidad",
  "settings.mqtt.does": "Publica el estado, acepta comandos",
  "settings.mqtt.connectedAt": "Conectado {at}",
  "settings.mqtt.lostAt": "Sin conexión {at}",
  "settings.mqtt.editor.hint":
    "Gonzo mantiene una conexión con el broker y publica el estado en el intervalo que defina, y de inmediato cuando cambia entre descargando, en pausa e inactivo. Los comandos llegan a los temas de comando del tema base; el historial muestra cada uno.",
  "settings.mqtt.test.hint":
    "Se conecta al broker con un ID de cliente propio y no publica nada.",
  "settings.mqtt.trigger.connection": "Conexión",
  "settings.mqtt.trigger.command": "Comando",
  "settings.mqtt.action.connected": "Conectado",
  "settings.mqtt.action.disconnected": "Sin conexión",
  "settings.mqtt.action.pause": "Pausar (botón)",
  "settings.mqtt.action.resume": "Reanudar (botón)",
  "settings.mqtt.action.downloads": "Interruptor de descargas",
  "settings.mqtt.action.limit": "Límite de velocidad (KiB/s)",
  "settings.mqtt.action.limitPercent":
    "Límite de velocidad (porcentaje de la línea)",
  "settings.mqtt.field.url.label": "Dirección del broker",
  "settings.mqtt.field.url.help":
    "El esquema es mqtt, mqtts (TLS), ws o wss. El puerto predeterminado es 1883 para mqtt, 8883 para mqtts, 80 para ws y 443 para wss.",
  "settings.mqtt.field.username.label": "Nombre de usuario",
  "settings.mqtt.field.password.label": "Contraseña",
  "settings.mqtt.field.password.help":
    "Se guarda sellada; no vuelve a mostrarse.",
  "settings.mqtt.field.clientId.label": "ID de cliente",
  "settings.mqtt.field.clientId.help": "Debe ser único en el broker.",
  "settings.mqtt.field.baseTopic.label": "Tema base",
  "settings.mqtt.field.baseTopic.help":
    "El estado va a <base>/state, los comandos a <base>/command/... y la disponibilidad a <base>/availability.",
  "settings.mqtt.field.discovery.label": "Mensajes de descubrimiento",
  "settings.mqtt.field.discovery.help":
    "Publica configuraciones de entidades retenidas en el formato de descubrimiento MQTT, para que un sistema de domótica encuentre por sí solo los sensores, el interruptor y el límite de velocidad.",
  "settings.mqtt.field.discoveryPrefix.label": "Prefijo de descubrimiento",
  "settings.mqtt.field.discoveryPrefix.help":
    "El prefijo de descubrimiento de su sistema de domótica.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Retener los mensajes de estado",
  "settings.mqtt.field.retain.help":
    "Conserva el último estado en el broker para que un nuevo suscriptor lo vea de inmediato.",
  "settings.mqtt.field.interval.label": "Publicar cada",
  "settings.mqtt.field.interval.help":
    "El estado también se publica de inmediato cuando cambia entre descargando, en pausa e inactivo.",
  "settings.mqtt.field.tlsVerify.label": "Comprobación del certificado TLS",
  "settings.mqtt.field.tlsVerify.help": "Se aplica a mqtts:// y wss://.",
  "settings.mqtt.field.tlsCaFile.label": "Archivo del certificado de CA",
  "settings.mqtt.field.tlsCaFile.help":
    "Solo para un broker cuyo certificado firmó una autoridad privada: un archivo PEM con el certificado de esa autoridad.",
  "settings.mqtt.option.yes": "Sí",
  "settings.mqtt.option.no": "No",
  "settings.mqtt.option.qos0": "0, como máximo una vez",
  "settings.mqtt.option.qos1": "1, al menos una vez",
  "settings.mqtt.option.qos2": "2, exactamente una vez",
  "settings.mqtt.option.interval5": "5 segundos",
  "settings.mqtt.option.interval10": "10 segundos",
  "settings.mqtt.option.interval30": "30 segundos",
  "settings.mqtt.option.interval60": "60 segundos",
  "settings.mqtt.option.verify": "Verificar el certificado y el nombre de host",
  "settings.mqtt.option.insecure": "No verificar (no recomendado)",
  "settings.thirdParty.rule": "{action} cuando {trigger}",
  "settings.thirdPartyCard.never": "Nunca",
  "settings.thirdPartyCard.error": "error",
  "settings.thirdPartyCard.retrying": "{code} · reintentando {at}",
  "settings.thirdPartyCard.failed": "{code} · falló {at}",
  "settings.thirdPartyCard.add.title": "Añadir una integración",
  "settings.thirdPartyCard.add.description":
    "Elija la aplicación con la que Gonzo debe comunicarse.",
  "settings.thirdPartyCard.toggleFailed": "No se pudo cambiar {name}",
  "settings.thirdPartyCard.test.reachable": "{name} es accesible",
  "settings.thirdPartyCard.test.reachableInfo": "{name} es accesible: {info}",
  "settings.thirdPartyCard.test.sent": "Evento de prueba enviado a {name}",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. Está en el historial de ejecuciones.",
  "settings.thirdPartyCard.test.failed": "Falló la prueba de {name}",
  "settings.thirdPartyCard.test.noAnswer": "Sin respuesta.",
  "settings.thirdPartyCard.test.error": "No se pudo probar {name}",
  "settings.thirdPartyCard.what": "las integraciones",
  "settings.thirdPartyCard.title": "Integraciones de terceros",
  "settings.thirdPartyCard.sub":
    "Conecte las aplicaciones que rodean a Gonzo: les avisa cuando una descarga está lista o llama a cualquier URL. Gonzo llama a su API; nunca ejecuta código.",
  "settings.thirdPartyCard.add": "Añadir integración",
  "settings.thirdPartyCard.empty":
    "Aún no hay integraciones. Añada Sonarr, Plex, Jellyfin, Home Assistant o un webhook personalizado para que una aplicación actúe cuando termine una tarea.",
  "settings.thirdPartyCard.caption": "Integraciones",
  "settings.thirdPartyCard.col.name": "Nombre",
  "settings.thirdPartyCard.col.does": "Qué hace",
  "settings.thirdPartyCard.col.last": "Última ejecución",
  "settings.thirdPartyCard.col.on": "Activa",
  "settings.thirdPartyCard.col.actions": "Acciones",
  "settings.thirdPartyCard.enableAria": "Activar {name}",
  "settings.thirdPartyCard.testAria": "Probar {name}",
  "settings.thirdPartyCard.editAria": "Editar {name}",
  "settings.thirdPartyRuns.queued": "En cola para ejecutarse de nuevo.",
  "settings.thirdPartyRuns.connectionTest": "Prueba de conexión",
  "settings.thirdPartyRuns.title": "Historial de entregas",
  "settings.thirdPartyRuns.description":
    "Cada ejecución de una acción, una fila por intento, las más recientes primero",
  "settings.thirdPartyRuns.footerNote":
    "Las direcciones muestran solo el host y la ruta; los tokens, los parámetros de consulta y los secretos nunca se conservan.",
  "settings.thirdPartyRuns.filter.integration": "Integración",
  "settings.thirdPartyRuns.filter.allIntegrations": "Todas las integraciones",
  "settings.thirdPartyRuns.filter.trigger": "Disparador",
  "settings.thirdPartyRuns.filter.allTriggers": "Todos los disparadores",
  "settings.thirdPartyRuns.filter.result": "Resultado",
  "settings.thirdPartyRuns.filter.allResults": "Todos los resultados",
  "settings.thirdPartyRuns.empty.filtered":
    "Ninguna ejecución coincide con estos filtros.",
  "settings.thirdPartyRuns.empty.none":
    "Aún no se ha ejecutado ninguna integración.",
  "settings.thirdPartyRuns.caption": "Ejecuciones de integraciones",
  "settings.thirdPartyRuns.col.when": "Cuándo",
  "settings.thirdPartyRuns.col.app": "Aplicación",
  "settings.thirdPartyRuns.col.trigger": "Disparador",
  "settings.thirdPartyRuns.col.action": "Acción",
  "settings.thirdPartyRuns.col.request": "Solicitud",
  "settings.thirdPartyRuns.col.result": "Resultado",
  "settings.thirdPartyRuns.col.took": "Duración",
  "settings.thirdPartyRuns.col.attempt": "Intento",
  "settings.thirdPartyRuns.col.actions": "Acciones",
  "settings.thirdPartyRuns.signed": "firmada",
  "settings.thirdPartyRuns.detailsAria":
    "Detalles de la ejecución de las {time}",
  "settings.thirdPartyRuns.details": "Detalles",
  "settings.thirdPartyRuns.rerunAria": "Ejecutar de nuevo para {name}",
  "settings.thirdPartyRuns.rerun": "Ejecutar de nuevo",
  "settings.thirdPartyRuns.requestBody": "Cuerpo de la solicitud",
  "settings.thirdPartyRuns.response": "Respuesta",
  "settings.thirdPartyRuns.none": "(ninguno)",
  "settings.thirdPartyRuns.loadMore": "Cargar más",
  "settings.keys.main.label": "Clave de API completa",
  "settings.keys.main.what": "Acceso completo: cola, historial, añadir, quitar",
  "settings.keys.main.aria": "Clave de API",
  "settings.keys.nzb.label": "Clave NZB",
  "settings.keys.nzb.what":
    "Solo añadir; segura para indexadores y extensiones del navegador",
  "settings.keys.nzb.aria": "Clave NZB",
  "settings.keys.showFailed": "No se pudo mostrar la clave {scope}",
  "settings.keys.copied": "Clave copiada",
  "settings.keys.copyFailed": "No se pudo copiar",
  "settings.keys.copyFailed.body": "Muestre la clave y cópiela a mano.",
  "settings.keys.regenerated": "Se regeneró {label}",
  "settings.keys.regenerated.body":
    "Actualice todas las herramientas que usaban la anterior.",
  "settings.keys.regenerateFailed": "No se pudo regenerar la clave",
  "settings.keys.regenerate.title": "¿Regenerar {label}?",
  "settings.keys.regenerate.button": "Regenerar clave",
  "settings.keys.regenerate.body":
    "La clave actual dejará de funcionar de inmediato. Habrá que dar la nueva clave a todas las herramientas que la usen.",
  "settings.keys.unknownLabel": "Clave {scope}",
  "settings.keys.reveal": "Mostrar {name}",
  "settings.keys.hide": "Ocultar {name}",
  "settings.keys.copy": "Copiar {name}",
  "settings.keys.regenerate": "Regenerar {name}",
  "settings.thirdPartyEditor.secret.stored": "Secreto {name} guardado",
  "settings.thirdPartyEditor.secret.stored.body":
    "Haga referencia a él en un encabezado como {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed": "No se pudo eliminar {name}",
  "settings.thirdPartyEditor.secret.legend": "Secretos para encabezados",
  "settings.thirdPartyEditor.secret.hint":
    "Haga referencia a uno en un encabezado como {ref}. Los valores se guardan y no vuelven a mostrarse.",
  "settings.thirdPartyEditor.secret.usedHere": "usado por este webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "usado por {count, plural, one {# webhook} other {# webhooks}}",
  "settings.thirdPartyEditor.secret.unused": "sin usar",
  "settings.thirdPartyEditor.secret.deleteAria": "Eliminar el secreto {name}",
  "settings.thirdPartyEditor.secret.name": "Nombre del secreto",
  "settings.thirdPartyEditor.secret.value": "Valor del secreto",
  "settings.thirdPartyEditor.secret.store": "Guardar secreto",
  "settings.thirdPartyEditor.field.stored":
    "Guardado. Escriba un valor nuevo para reemplazarlo.",
  "settings.thirdPartyEditor.field.optional": "Opcional.",
  "settings.thirdPartyEditor.title.add": "Añadir {app}",
  "settings.thirdPartyEditor.title.edit": "Editar {app} · {name}",
  "settings.thirdPartyEditor.added": "Integración añadida",
  "settings.thirdPartyEditor.saved": "Integración guardada",
  "settings.thirdPartyEditor.deleted": "{name} eliminada",
  "settings.thirdPartyEditor.saveFailed": "No se pudo guardar la integración",
  "settings.thirdPartyEditor.name": "Nombre",
  "settings.thirdPartyEditor.method": "Método",
  "settings.thirdPartyEditor.method.get":
    "Envía los campos de la carga como parámetros de consulta",
  "settings.thirdPartyEditor.signing": "Secreto de firma (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Se envía como X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Solo estas categorías",
  "settings.thirdPartyEditor.categories.hint":
    "Déjelo vacío para todas las categorías.",
  "settings.thirdPartyEditor.triggers": "Disparadores",
  "settings.thirdPartyEditor.rules.legend": "Cuando ocurra esto, hacer esto",
  "settings.thirdPartyEditor.rules.none":
    "Sin disparadores. Añada uno para que {app} haga algo.",
  "settings.thirdPartyEditor.rules.action": "Acción {n}",
  "settings.thirdPartyEditor.rules.trigger": "Disparador {n}",
  "settings.thirdPartyEditor.rules.remove": "Quitar la regla {n}",
  "settings.thirdPartyEditor.rules.calls": "Llama a",
  "settings.thirdPartyEditor.rules.add": "Añadir un disparador",
  "settings.thirdPartyEditor.headers": "Encabezados",
  "settings.thirdPartyEditor.headers.hint":
    "Uno por línea, Nombre: valor. Un valor puede ser {ref}.",
  "settings.thirdPartyEditor.payload": "Plantilla de carga (opcional)",
  "settings.thirdPartyEditor.payload.hint":
    "Déjela vacía para enviar el JSON predeterminado que se muestra abajo.",
  "settings.thirdPartyEditor.payload.title": "carga · {event}",
  "settings.thirdPartyEditor.testConnection": "Probar conexión",
  "settings.thirdPartyEditor.test.custom": "Envía un evento de ejemplo.",
  "settings.thirdPartyEditor.test.reads": "Lee {call}; no cambia nada.",
  "settings.thirdPartyEditor.docs": "Documentación de la API de {app}",
  "settings.thirdPartyEditor.result.connected": "Conectado",
  "settings.thirdPartyEditor.result.connectedInfo": "Conectado · {info}",
  "settings.thirdPartyEditor.result.sent": "Enviado",
  "settings.thirdPartyEditor.result.failed": "La prueba falló",
  "settings.thirdPartyEditor.result.works":
    "La dirección y las credenciales funcionan.",
  "settings.thirdPartyEditor.result.eventSent": "Se envió un evento de prueba.",
  "settings.usersBox.role.user":
    "Usuario: añade y gestiona sus propias descargas",
  "settings.usersBox.badge.user": "Usuario",
  "settings.usersBox.categories": "Categorías que puede usar",
  "settings.usersBox.categories.hint":
    "Las descargas van a la carpeta de su categoría, así que usted decide dónde acaban los archivos de un usuario.",
  "settings.usersBox.categories.default": "Sin categoría (la predeterminada)",
  "settings.usersBox.categories.none":
    "Si no marca ninguna, este usuario no puede añadir una descarga.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Sin categorías} one {# categoría} other {# categorías}}",
  "settings.quota.title": "Cuota de descarga",
  "settings.quota.sub":
    "Bytes que un usuario puede descargar al día, a la semana o al mes, contados en {zone}. Una tarea que no cabría permanece en cola y se retiene con el motivo; empieza cuando se renueva la cuota o cuando levante la retención. El peso define la parte de turnos de un usuario cuando el orden de la cola es por usuario.",
  "settings.quota.what": "las cuotas de descarga",
  "settings.quota.mine": "Su cuota de descarga",
  "settings.quota.mineSub":
    "Lo que ha descargado en este periodo. Sus tareas se retienen cuando se agota.",
  "settings.quota.mineFigures":
    "Peso de prioridad {weight}, tareas simultáneas: {jobs}.",
  "settings.quota.daysAria":
    "Bytes descargados cada uno de los últimos 30 días",
  "settings.quota.period": "Se renueva cada",
  "settings.quota.period.day": "Día",
  "settings.quota.period.week": "Semana",
  "settings.quota.period.month": "Mes",
  "settings.quota.per.day": "al día",
  "settings.quota.per.week": "a la semana",
  "settings.quota.per.month": "al mes",
  "settings.quota.allowanceGb": "Cuota (GB)",
  "settings.quota.jobsAtOnce": "Tareas simultáneas",
  "settings.quota.weight": "Peso de prioridad (de 1 a 100)",
  "settings.quota.none": "Ninguna",
  "settings.quota.noLimit": "Sin límite",
  "settings.quota.noAllowance": "Sin cuota: las descargas no tienen límite.",
  "settings.quota.usedOf": "{used} de {total} {per}",
  "settings.quota.renews": "Se renueva {when}.",
  "settings.quota.held": "Retenida",
  "settings.quota.lifted": "Retención levantada",
  "settings.quota.badAllowance":
    "Introduzca la cuota como un número de gigabytes, o déjela vacía para ninguna.",
  "settings.quota.badJobs": "Introduzca un número de tareas de 0 a 1000.",
  "settings.quota.badWeight": "Introduzca un peso de 1 a 100.",
  "settings.quota.saved": "Cuota de {name} guardada",
  "settings.quota.liftedToast":
    "Retención de {name} levantada para este periodo",
  "settings.quota.restoredToast": "Retención de {name} restablecida",
  "settings.quota.groupFor": "Cuota de descarga de {name}",
  "settings.quota.save": "Guardar {name}",
  "settings.quota.lift": "Levantar la retención de {name}",
  "settings.quota.restore": "Restablecer la retención de {name}",
  "settings.quota.remove": "Quitar los límites de {name}",
  "settings.webhooks.event.debridPremium": "El premium de debrid termina",
  "settings.webhooks.event.seedingGoal": "Objetivo de siembra alcanzado",
  "settings.webhooks.event.killSwitch": "Interruptor de seguridad de torrents",
  "settings.webhooks.event.sourceDown": "Fuente caída o recuperada",
} satisfies Record<keyof typeof settingsC, string>;
