import type { forecast } from "../en/forecast.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esForecast = {
  "forecast.class.likely": "Probable que se complete",
  "forecast.class.doubtful": "Dudosa",
  "forecast.class.unlikely": "Improbable que se complete",
  "forecast.class.unknown": "Sin pronóstico",
  "forecast.classShort.likely": "Probable",
  "forecast.classShort.doubtful": "Dudosa",
  "forecast.classShort.unlikely": "Improbable",
  "forecast.classShort.unknown": "Desconocido",
  "forecast.reason.sample_missing":
    "Faltan {missing} de {sampled} artículos de muestra en todos los servidores",
  "forecast.reason.sample_complete":
    "Los {sampled} artículos de muestra están en algún servidor",
  "forecast.reason.sample_unavailable":
    "Ahora mismo no se pudo consultar a ningún servidor sobre este NZB",
  "forecast.reason.not_sampled":
    "Sin muestra: no se consultó a ningún servidor sobre este NZB; el pronóstico se basa en su antigüedad, sus bloques PAR2 y lo que midieron sus servidores",
  "forecast.reason.par2_short":
    "PAR2 cubre el {coverage_pct} % pero parece faltar el {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 cubre el {coverage_pct} % y parece faltar el {missing_pct} %",
  "forecast.reason.par2_none": "Sin datos de recuperación PAR2",
  "forecast.reason.par2_unknown":
    "Hay datos de recuperación PAR2, pero aún no se conoce su tamaño",
  "forecast.reason.age_rate":
    "Publicada hace {age}; sus servidores tienen un {rate_pct} % de éxito con esa antigüedad",
  "forecast.reason.age_old":
    "Publicada hace {age}; aún no se mide ninguna tasa de éxito para esa antigüedad",
  "forecast.reason.no_evidence": "Aún no hay nada en que basar un pronóstico",
  "forecast.age.days": "{count, plural, one {# día} other {# días}}",
  "forecast.age.months": "{count, plural, one {# mes} other {# meses}}",
  "forecast.age.years": "{count, plural, one {# año} other {# años}}",
  "forecast.reasons.aria": "Motivos del pronóstico de {name}",
  "forecast.note":
    "Una predicción a partir de una pequeña muestra de artículos, no una promesa.",
  "forecast.queue.label": "Pronóstico de finalización: {class}. {reason}",
  "forecast.card.title": "Pronóstico de finalización",
  "forecast.card.sub":
    "Se hizo al añadir la tarea, a partir de una muestra de sus artículos.",
  "forecast.card.outcome": "Lo que ocurrió: {what}",
  "forecast.outcome.completed": "la tarea se completó",
  "forecast.outcome.failed": "la tarea falló",
  "forecast.outcome.cancelled": "la tarea se canceló",
  "forecast.stats.title": "Precisión del pronóstico",
  "forecast.stats.sub":
    "Cómo se compararon los pronósticos de finalización con lo ocurrido, para las tareas añadidas en este intervalo",
  "forecast.stats.col.forecast": "Pronóstico",
  "forecast.stats.col.completed": "Completadas",
  "forecast.stats.col.failed": "Fallidas",
  "forecast.stats.col.cancelled": "Canceladas",
  "forecast.stats.col.pending": "Sin terminar",
  "forecast.stats.likelyCompleted":
    "El {pct} de las tareas probables se completó ({done} de {total}).",
  "forecast.stats.unlikelyFailed":
    "El {pct} de las tareas improbables falló ({done} de {total}).",
  "forecast.stats.noneEnded":
    "Aún no se ha comparado ningún pronóstico con un resultado en este intervalo.",
  "forecast.stats.overTime": "A lo largo del tiempo",
  "forecast.stats.legend.likely": "Tareas probables que se completaron",
  "forecast.stats.legend.unlikely": "Tareas improbables que fallaron",
  "forecast.stats.chartAria":
    "Proporción de tareas probables que se completaron y de tareas improbables que fallaron, por día",
  "forecast.stats.table": "Pronóstico frente a resultado",
  "forecast.band.lt_1d": "<1 día",
  "forecast.band.lt_7d": "<1 semana",
  "forecast.band.lt_30d": "<1 mes",
  "forecast.band.lt_1y": "<1 año",
  "forecast.band.lt_3y": "<3 años",
  "forecast.band.older": "Más antiguas",
  "forecast.providers.title": "Aportación de los proveedores",
  "forecast.providers.sub":
    "Éxito según la antigüedad del artículo y los artículos que solo suministró cada servidor",
  "forecast.providers.col.server": "Servidor",
  "forecast.providers.col.unique": "Únicos",
  "forecast.providers.col.backup": "Consultado como respaldo",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} únicos",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "de respaldo",
  "forecast.providers.off": "desactivado",
  "forecast.providers.removed": "quitado",
  "forecast.providers.empty": "Aún no se ha medido nada en este intervalo.",
  "forecast.providers.footnote":
    "El éxito son los artículos que un servidor tenía sobre los artículos que tenía o le faltaban cuando se le consultó primero; un tiempo de espera agotado o una conexión interrumpida no se le contabilizan en contra. Los artículos únicos son los que un servidor suministró cuando otro no pudo, así que un servidor que se consulta primero y lo tiene todo no muestra ninguno.",
  "forecast.providers.table":
    "Éxito del proveedor y aportación única por antigüedad del artículo",
  "forecast.providers.drop.title": "{name} aporta poco en este intervalo",
  "forecast.providers.drop.body":
    "{unique} de {articles} artículos ({share}) vinieron solo de este servidor, y se le consultó {lookups} veces como respaldo. Es una sugerencia basada en esas cifras, no un veredicto: aún puede proteger artículos que no aparecieron en este intervalo. Si le cuesta dinero, quizá quiera reconsiderar mantenerlo.",
  "forecast.providers.drop.rule":
    "Aparece una sugerencia para un servidor activado al que se consultó al menos {lookups} veces como respaldo, cuando los servidores entregaron juntos al menos {articles} artículos y él solo suministró menos del {share} de ellos.",
  "forecast.ranking.title": "Clasificar servidores por éxito",
  "forecast.ranking.help":
    "Ordena los servidores de la misma prioridad y rol según la frecuencia con que tenían el artículo, para la antigüedad del artículo. Un servidor nunca cambia de nivel de prioridad ni de rol, y el orden configurado desempata y se aplica hasta que se haya medido lo suficiente. El orden es solo una preferencia: un artículo va al servidor mejor clasificado que tenga una conexión libre, y al siguiente de inmediato si el mejor no tiene ninguna, de modo que todas las conexiones siguen en uso y la velocidad total no baja.",
  "forecast.ranking.switch":
    "Clasificar los servidores de la misma prioridad por éxito medido",
  "forecast.ranking.evidence":
    "Un servidor necesita {min} consultas en un tramo de antigüedad antes de compararse en él.",
  "forecast.ranking.error": "No se pudo cambiar la clasificación",
} satisfies Record<keyof typeof forecast, string>;
