import type { tabstatus } from "../en/tabstatus.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esTabstatus = {
  "tabstatus.queued": "{count} en cola",
  "tabstatus.paused": "En pausa",
  "tabstatus.section.title": "Pestaña del navegador e icono de la aplicación",
  "tabstatus.section.description":
    "Lo que gonzbd muestra mientras esta página está en segundo plano",
  "tabstatus.pref":
    "Mostrar el estado de las descargas en la pestaña del navegador y en el icono de la aplicación",
  "tabstatus.pref.hint":
    "La velocidad, el número de tareas y el progreso en el título de la pestaña, un anillo de progreso en el icono de la pestaña y, en la aplicación instalada, el número de tareas en el icono de la barra de tareas o del Dock. Se guarda en este navegador para su cuenta",
} satisfies Record<keyof typeof tabstatus, string>;
