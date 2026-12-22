import type { dscp } from "../en/dscp.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esDscp = {
  "dscp.title": "Marcado de tráfico (DSCP)",
  "dscp.description":
    "Marque lo que gonzbd envía con un valor DSCP por tipo de tráfico, de modo que un router que encola por clase pueda dar poca prioridad a las descargas sin filtrar por puertos o direcciones. Solo se marcan los paquetes que gonzbd envía; para marcar los datos entrantes hace falta el router (consulte la documentación).",
  "dscp.enable": "Marcar el tráfico",
  "dscp.enable.hint":
    "Desactivado por defecto: mientras lo esté, gonzbd no establece ninguna opción de socket. Un cambio se aplica a las conexiones nuevas, sin reiniciar; las abiertas conservan el valor con el que se crearon. Se sugiere CS1 (baja prioridad) para las descargas.",
  "dscp.class.usenet": "Descargas de Usenet",
  "dscp.class.usenet.hint":
    "Todas las conexiones a servidores de noticias, incluidos los extremos alternativos. A través de un proxy, solo se marca la conexión que gonzbd abre hacia el proxy.",
  "dscp.class.download": "Otras descargas salientes",
  "dscp.class.download.hint":
    "Obtención de archivos NZB por dirección y, más adelante, las demás fuentes de descarga.",
  "dscp.class.api": "Llamadas a indexadores e integraciones",
  "dscp.class.api.hint": "Llamadas a indexadores e integraciones, y webhooks.",
  "dscp.class.web": "Interfaz web y respuestas de la API",
  "dscp.class.web.hint":
    "Lo que gonzbd sirve a los navegadores y a las aplicaciones que usan su API.",
  "dscp.value.none": "Sin marcar",
  "dscp.value.number": "Número (0 a 63)",
  "dscp.number.aria": "{class}: número DSCP de 0 a 63",
  "dscp.number.invalid": "Introduzca un número entero de 0 a 63",
  "dscp.save": "Guardar marcado de tráfico",
  "dscp.saved": "Marcado de tráfico guardado",
  "dscp.footerNote": "Las conexiones nuevas usan el cambio de inmediato",
  "dscp.loadFailed": "No se pudo cargar el marcado de tráfico",
  "dscp.status.off": "Desactivado",
  "dscp.status.pending": "Esperando una conexión",
  "dscp.status.ok": "Marcado",
  "dscp.status.refused": "Rechazado por el sistema",
  "dscp.refused.detail":
    "El sistema indicó: {error}. gonzbd sigue funcionando, sin marcar.",
  "diagnostics.dscp.title": "Marcado de tráfico (DSCP)",
  "diagnostics.dscp.sub":
    "Si cada tipo de tráfico está marcado y si el sistema aceptó la marca.",
  "diagnostics.dscp.off":
    "El marcado está desactivado. Actívelo en Configuración, Red.",
  "diagnostics.dscp.value": "Valor",
  "diagnostics.dscp.counts": "{marked} marcados, {refused} rechazados",
  "diagnostics.dscp.settings": "Configuración",
} satisfies Record<keyof typeof dscp, string>;
