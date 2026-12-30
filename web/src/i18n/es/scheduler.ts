import type { scheduler } from "../en/scheduler.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esScheduler = {
  "scheduler.hooks.loadError": "No se pudo cargar la programación",
  "scheduler.page.eyebrow": "Automatización",
  "scheduler.page.title": "Programador",
  "scheduler.page.sub":
    "Las reglas cambian la velocidad y las pausas según la hora del día. Las reglas posteriores prevalecen donde se solapan",
  "scheduler.page.pause": "Pausar programación",
  "scheduler.page.resume": "Reanudar programación",
  "scheduler.page.addRule": "Añadir regla",
  "scheduler.page.unavailable": "Este servidor aún no admite programaciones",
  "scheduler.page.notSaved": "No se guardó la programación",
  "scheduler.page.loading": "Cargando la programación…",
  "scheduler.page.requestFailed": "La solicitud ha fallado",
  "scheduler.page.aServer": "un servidor",
  "scheduler.page.copyName": "Copia de {name}",
  "scheduler.page.toast.saved": "Regla guardada y aplicada",
  "scheduler.page.toast.duplicated": "Regla duplicada",
  "scheduler.page.toast.deleted": "Regla eliminada",
  "scheduler.page.week": "Semana",
  "scheduler.page.week.hint":
    "Haga clic y arrastre para pintar una regla sobre las horas",
  "scheduler.page.week.aria": "Semana efectiva",
  "scheduler.page.legend.full": "Velocidad máxima",
  "scheduler.page.legend.limited": "Limitada",
  "scheduler.page.legend.ppPaused": "Posprocesamiento en pausa",
  "scheduler.page.legend.paused": "En pausa",
  "scheduler.page.legend.serverOff": "Servidor apagado",
  "scheduler.page.serverOff.aria":
    "{rule}: {servers} desactivado, {day} {time}. Editar la regla",
  "scheduler.page.rules": "Reglas",
  "scheduler.page.rules.sub":
    "{count, plural, one {# regla} other {# reglas}} · se evalúan cada minuto en {zone}, la zona horaria definida en Configuración > General",
  "scheduler.page.rules.none":
    "Todavía no hay reglas. Sin reglas, nada se pausa ni se limita según una programación. Añada una regla o arrastre sobre la semana para pintar una.",
  "scheduler.page.rules.caption": "Reglas de programación",
  "scheduler.page.col.rule": "Regla",
  "scheduler.page.col.when": "Cuándo",
  "scheduler.page.col.action": "Acción",
  "scheduler.page.col.actions": "Acciones",
  "scheduler.page.enable": "Activar {name}",
  "scheduler.page.edit": "Editar {name}",
  "scheduler.page.duplicate": "Duplicar {name}",
  "scheduler.page.delete": "Eliminar {name}",
  "scheduler.page.delete.title": "¿Eliminar {name}?",
  "scheduler.page.delete.description":
    "La regla deja de aplicarse de inmediato. Lo que mantenía, una pausa o un límite, se levanta.",
  "scheduler.page.delete.confirm": "Eliminar regla",
  "scheduler.editor.new": "Nueva regla",
  "scheduler.editor.edit": "Editar regla",
  "scheduler.editor.save": "Guardar regla",
  "scheduler.editor.days": "Días",
  "scheduler.editor.pickDays": "Elegir días",
  "scheduler.editor.from": "Desde",
  "scheduler.editor.until": "Hasta",
  "scheduler.editor.until.placeholder": "próxima regla",
  "scheduler.editor.until.hint": "Vacío se mantiene hasta la próxima regla",
  "scheduler.editor.until.hintServer":
    "El servidor se vuelve a activar entonces",
  "scheduler.editor.action": "Acción",
  "scheduler.editor.target": "Límite para",
  "scheduler.editor.limit.hintTarget":
    "Una velocidad, por ejemplo {example}. El límite de un protocolo nunca supera el límite global.",
  "scheduler.editor.altspeed.hint":
    "Mientras la regla esté vigente, las velocidades alternativas de Ajustes, Descargas están activadas.",
  "scheduler.editor.limit": "Límite de velocidad",
  "scheduler.editor.limit.hint":
    "O un % de la velocidad de línea medida, p. ej. 40 %",
  "scheduler.editor.servers": "Servidores por desactivar",
  "scheduler.editor.servers.none": "Todavía no hay servidores configurados.",
  "scheduler.editor.refresh.hint":
    "Actualiza una vez, en este momento, todas las fuentes de listas de contraseñas activadas. No tiene hora de fin y no cambia ningún ajuste",
  "scheduler.editor.servers.hint":
    "Cada uno vuelve a su estado anterior cuando termina la ventana.",
  "scheduler.editor.categories": "Solo para las categorías",
  "scheduler.editor.categories.hintSome":
    "Se aplica solo a las tareas de estas categorías; las demás tareas no se detienen ni se limitan por ella",
  "scheduler.editor.categories.hintAll": "Vacío se aplica a todas las tareas",
  "scheduler.editor.ignoreForce":
    "Permitir que las tareas con prioridad Forzar ignoren esta regla",
  "scheduler.editor.error.days": "Elija al menos un día.",
  "scheduler.editor.error.from":
    "Introduzca una hora como HH:MM, por ejemplo 18:00.",
  "scheduler.editor.error.until":
    "Introduzca una hora como HH:MM o déjelo vacío.",
  "scheduler.editor.error.untilSame": "Hasta debe ser distinto de Desde.",
  "scheduler.editor.error.limit":
    "Introduzca una velocidad mayor que 0 en {unit}, por ejemplo {example}, o un porcentaje de la velocidad de línea, por ejemplo 40 %.",
  "scheduler.editor.error.servers": "Elija al menos un servidor.",
  "scheduler.editor.error.disableUntil":
    "Un servidor desactivado necesita una hora de fin para poder volver a activarse.",
  "scheduler.overrides.title": "Excepciones",
  "scheduler.overrides.vacation": "Modo vacaciones",
  "scheduler.overrides.vacation.until":
    "Velocidad máxima día y noche hasta el final del {day}",
  "scheduler.overrides.vacation.hint":
    "Velocidad máxima día y noche hasta una fecha",
  "scheduler.overrides.vacation.ends": "Las vacaciones terminan después del",
  "scheduler.overrides.disk": "Pausar cuando el disco tenga menos de",
  "scheduler.overrides.disk.hint": "Se comprueba antes de iniciar cada tarea",
  "scheduler.overrides.disk.aria": "Umbral de espacio libre",
  "scheduler.overrides.error.size":
    "«{text}» no es un tamaño; use un número con MB, GB o TB, por ejemplo 50 GB",
  "scheduler.overrides.worker":
    "Reducir la prioridad de los procesos mientras usa el NAS",
  "scheduler.overrides.worker.edit": "Editar regla",
  "scheduler.overrides.worker.edit.aria":
    "Editar la regla de prioridad de los procesos",
  "scheduler.overrides.worker.switch": "Reducir la prioridad de los procesos",
  "scheduler.worker.title": "Editar prioridad de los procesos",
  "scheduler.worker.description":
    "La reparación y la extracción se ejecutan con este valor nice durante estas horas, para que el NAS siga respondiendo.",
  "scheduler.worker.nice": "Valor nice",
  "scheduler.worker.nice.hint":
    "1 es apenas inferior a lo normal; {max} es la prioridad más baja",
  "scheduler.worker.until.hint": "Una ventana puede cruzar la medianoche",
  "scheduler.worker.error.nice": "Use un número entero de 1 a {max}.",
  "scheduler.worker.error.from":
    "Introduzca una hora como HH:MM, por ejemplo 08:00.",
  "scheduler.worker.error.until":
    "Introduzca una hora como HH:MM, por ejemplo 23:00.",
  "scheduler.model.days.every": "Todos los días",
  "scheduler.model.days.none": "Ningún día",
  "scheduler.model.days.pick": "Elegir",
  "scheduler.model.from": "desde las {time}",
  "scheduler.model.when": "{days} · {time}",
  "scheduler.model.ruleName": "Regla {n}",
  "scheduler.model.workerPriority":
    "nice {nice} para reparación y extracción, {from}–{until}",
  "scheduler.model.action.limit": "Límite {limit}",
  "scheduler.model.action.limit.verb": "limita a {limit}",
  "scheduler.model.action.full": "Velocidad máxima, sin límite",
  "scheduler.model.action.full.verb": "funciona a velocidad máxima",
  "scheduler.model.target.global": "Límite global",
  "scheduler.model.action.targetLimit": "{name}: {limit}",
  "scheduler.model.action.targetLimit.verb": "limita {name} a {limit}",
  "scheduler.model.action.targetFull": "{name}: sin límite",
  "scheduler.model.action.targetFull.verb": "quita el límite de {name}",
  "scheduler.model.action.pauseseeding": "Pausar la siembra",
  "scheduler.model.action.pauseseeding.verb": "pausa la siembra",
  "scheduler.model.action.altspeed": "Velocidades alternativas",
  "scheduler.model.action.altspeed.verb": "activa las velocidades alternativas",
  "scheduler.model.action.pause": "Pausar descargas",
  "scheduler.model.action.pause.verb": "pausa las descargas",
  "scheduler.model.action.resume": "Reanudar descargas",
  "scheduler.model.action.resume.verb": "reanuda las descargas",
  "scheduler.model.action.pausepp": "Pausar posprocesamiento",
  "scheduler.model.action.pausepp.verb": "pausa el posprocesamiento",
  "scheduler.model.action.resumepp": "Reanudar posprocesamiento",
  "scheduler.model.action.resumepp.verb": "reanuda el posprocesamiento",
  "scheduler.model.action.disable": "Desactivar un servidor",
  "scheduler.model.action.disable.verb": "apaga un servidor",
  "scheduler.model.action.refresh": "Actualizar listas de contraseñas",
  "scheduler.model.action.refresh.verb": "actualiza las listas de contraseñas",
  "scheduler.model.choice.limit": "Limitar velocidad",
  "scheduler.model.choice.full": "Velocidad máxima",
  "scheduler.model.cell.full": "Velocidad máxima",
  "scheduler.model.cell.paused": "En pausa",
  "scheduler.model.cell.ppPaused": "Posprocesamiento en pausa",
  "scheduler.model.cell.scoped": "{rule}: {what} para {categories}",
  "scheduler.model.cell.serversOff": "{rule}: {servers} desactivado",
  "scheduler.model.cell.mixed": "cambia dentro de esta hora",
  "scheduler.model.scoped.limit": "límite {limit}",
  "scheduler.model.scoped.paused": "en pausa",
  "scheduler.model.scoped.ppPaused": "posprocesamiento en pausa",
  "scheduler.model.scoped.full": "velocidad máxima",
  "scheduler.model.in.under": "menos de un minuto",
  "scheduler.model.in.dh": "{d} d {h} h",
  "scheduler.model.in.d": "{d} d",
  "scheduler.model.in.hm": "{h} h {m} min",
  "scheduler.model.in.h": "{h} h",
  "scheduler.model.in.m": "{m} min",
  "scheduler.model.next.at": "{time}, dentro de {in}",
  "scheduler.model.next.end": "{rule} termina a las {at}.",
  "scheduler.model.next.start": "{rule} empieza a las {at} y {verb}.",
  "scheduler.model.next.startFor":
    "{rule} empieza a las {at} y {verb} para {categories}.",
  "scheduler.model.next.startUntil":
    "{rule} empieza a las {at} y {verb} hasta {end}.",
  "scheduler.model.next.startForUntil":
    "{rule} empieza a las {at} y {verb} para {categories} hasta {end}.",
  "scheduler.model.parts.ends": "termina a las {time}",
  "scheduler.model.parts.span": "de {from} a {to}",
  "scheduler.model.parts.rest": "{what}, {span}",
  "scheduler.model.parts.restFor": "{what} para {categories}, {span}",
  "scheduler.model.head.paused.title": "La programación está en pausa",
  "scheduler.model.head.paused.body":
    "Ninguna regla se aplica hasta que la reanude. La velocidad y las pausas se mantienen como se establecieron a mano.",
  "scheduler.model.head.vacation.title":
    "Modo vacaciones hasta el final del {day}",
  "scheduler.model.head.vacation.body":
    "Velocidad máxima día y noche; las reglas y los cambios programados quedan aparte. Se desactiva solo entonces y la programación vuelve a encargarse.",
  "scheduler.model.head.timedPause.title": "Ahora: en pausa hasta las {time}",
  "scheduler.model.head.timedPause.body":
    "Una pausa temporizada; después la programación vuelve a encargarse.",
  "scheduler.model.head.ruleTitle": "Ahora: en pausa por {rule}",
  "scheduler.model.head.endsAt": "Termina a las {time}.",
  "scheduler.model.head.holds": "Se mantiene hasta la próxima regla.",
  "scheduler.model.head.byHand.title": "Ahora: en pausa manual",
  "scheduler.model.head.byHand.body":
    "Establecida a mano; se mantiene hasta la próxima regla.",
  "scheduler.model.head.timedLimit.title": "Ahora: límite temporizado {limit}",
  "scheduler.model.head.timedLimit.body":
    "Se mantiene hasta las {time}; después la programación vuelve a encargarse.",
  "scheduler.model.head.ruleLimit.title": "Ahora: {rule} limita a {limit}",
  "scheduler.model.head.ruleLimit.anon":
    "Ahora: límite {limit} establecido por una regla",
  "scheduler.model.head.manualLimit.title": "Ahora: límite manual {limit}",
  "scheduler.model.head.full.rule": "Ahora: velocidad máxima por {rule}",
  "scheduler.model.head.full.none": "Ahora: velocidad máxima, sin límite",
  "scheduler.model.head.noRule": "No hay ninguna regla próxima.",
} satisfies Record<keyof typeof scheduler, string>;
