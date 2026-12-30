import type { plugins } from "../en/plugins.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esPlugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Configuración de plugins",
  "plugins.frame.failed": "No se pudo cargar la página del plugin.",
  "plugins.page.loading": "Cargando la página del plugin",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Página del plugin",
  "plugins.page.frameTitle": "{title}, del plugin {plugin}",
  "plugins.page.missing.title": "Esta página del plugin no está disponible",
  "plugins.page.missing.body":
    "El plugin está desactivado, se eliminó o no tiene esta página.",
  "plugins.page.missing.back": "Volver al resumen",
  "plugins.panel.aria": "{title}, del plugin {plugin}",
  "plugins.panel.by": "Plugin: {plugin}",
  "plugins.settings.what": "la configuración de {plugin}",
  "plugins.settings.save": "Guardar configuración",
  "plugins.settings.saved": "Configuración del plugin guardada",
  "plugins.settings.nothingToSave": "No hay cambios",
  "plugins.settings.footerNote":
    "{plugin} guarda estos valores en su propio almacenamiento. Los secretos no se vuelven a mostrar y se sellan en las copias de seguridad.",
  "plugins.settings.defaultSub": "Configuración de este plugin.",
  "plugins.settings.off.title": "Este plugin está desactivado",
  "plugins.settings.off.body":
    "Puede rellenar ahora la configuración de {plugin}; la usará cuando se active.",
  "plugins.settings.secretSet": "Guardado. Escriba para reemplazar.",
  "plugins.settings.clearSecret": "Borrar",
  "plugins.settings.none": "Ninguno",
  "plugins.settings.listHint": "Una entrada por línea",
  "plugins.settings.missing.title": "Este plugin no tiene configuración",
  "plugins.settings.missing.body":
    "Se eliminó el plugin o ya no existe su formulario de configuración.",
  "plugins.settings.error.required": "Este campo es obligatorio.",
  "plugins.settings.error.tooLong": "Máximo {max} caracteres.",
  "plugins.settings.error.pattern": "Esto no tiene el formato esperado.",
  "plugins.settings.error.number": "Introduzca un número.",
  "plugins.settings.error.whole": "Introduzca un número entero.",
  "plugins.settings.error.min": "Mínimo {min}.",
  "plugins.settings.error.max": "Máximo {max}.",
  "plugins.settings.error.items": "Máximo {max} entradas.",
} satisfies Record<keyof typeof plugins, string>;
