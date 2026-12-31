import type { v2Settings } from "../en/v2Settings.ts";

// es. Typed against the English keys: a key missing here fails tsc.
export const esV2Settings = {
  "settings.v2.sub.general":
    "Idioma, apariencia, comprobación de duplicados y qué hacen las descargas nuevas",
  "settings.v2.sub.protocols":
    "Activa o desactiva cada protocolo y fija su límite de velocidad y sus objetivos de siembra",
  "settings.v2.sub.storage":
    "Carpetas, categorías, reglas de ordenación, la carpeta vigilada y lo que se limpia",
  "settings.v2.sub.pp":
    "Qué ocurre con una descarga al terminar: reparación, descompresión y contraseñas",
  "settings.v2.sub.arr":
    "Conecta tus aplicaciones multimedia mediante las API de SABnzbd y qBittorrent",
  "settings.v2.sub.notify":
    "Dónde te avisa Gonzo de lo ocurrido: canales, eventos, alertas de cuota, webhooks y notificaciones push",
  "settings.v2.sub.plugins":
    "Instala complementos, revisa qué puede hacer cada uno y decide en cuáles confiar",
  "settings.v2.sub.rss": "Fuentes que añaden descargas por sí solas",
  "settings.v2.sub.users": "Cuentas, cuotas, claves de API y tokens",
  "settings.v2.sub.network":
    "DNS, proxies, certificados, puertos y los puntos de métricas",
  "settings.v2.sub.backup":
    "Copia y restaura la configuración, o tráela desde otro cliente",
  "settings.v2.sub.about": "La versión que usas y si hay una más reciente",
  "settings.v2.sub.plugin": "Los ajustes de este complemento",
  "settings.v2.unsaved.title": "Cambios sin guardar",
  "settings.v2.unsaved.save": "Guardar cambios",
  "settings.v2.unsaved.discard": "Descartar cambios",
  "settings.v2.unsaved.section": "Esta sección",
  "settings.v2.leave.title": "¿Salir sin guardar?",
  "settings.v2.leave.body": "Estos tienen cambios sin guardar: {names}.",
  "settings.v2.leave.stay": "Quedarme aquí",
  "settings.v2.leave.leave": "Salir sin guardar",
  "settings.v2.protocols.title": "Protocolos",
  "settings.v2.protocols.sub":
    "Un protocolo desactivado no acepta trabajos nuevos y sus trabajos en cola esperan",
  "settings.v2.protocols.col.protocol": "Protocolo",
  "settings.v2.protocols.col.limit": "Límite de velocidad actual",
  "settings.v2.protocols.col.state": "Estado",
  "settings.v2.protocols.use": "Usar {name}",
  "settings.v2.protocols.switchedOn": "{name} activado",
  "settings.v2.protocols.switchedOff":
    "{name} desactivado, sus trabajos en cola están en pausa",
  "settings.v2.protocols.loadError": "No se pudieron cargar los protocolos",
  "settings.v2.orphans.title": "Archivos sobrantes",
  "settings.v2.orphans.sub": "Archivos que no pertenecen a ningún trabajo",
  "settings.v2.orphans.find": "Buscar sobrantes",
  "settings.v2.orphans.body":
    "Una simulación lista los archivos de las carpetas de incompletos y temporales y de las carpetas de publicación interrumpida que no pertenecen a ningún trabajo. No se elimina nada hasta que lo marques y lo confirmes.",
} satisfies Record<keyof typeof v2Settings, string>;
