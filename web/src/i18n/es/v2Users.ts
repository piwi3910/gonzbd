import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const esV2Users = {
  "v2users.plugins.network.granted":
    "Se concede acceso a la red a {count, plural, one {# host} other {# hosts}}.",
  "v2users.plugins.network.none": "No se ha concedido acceso a la red.",
  "v2users.plugins.unsigned.on": "Se permiten los plugins sin firmar",
  "v2users.plugins.unsigned.off": "Se rechazan los plugins sin firmar",
  "v2users.plugins.policy.title": "Política de plugins",
  "v2users.plugins.policy.sub":
    "Los plugins se ejecutan aislados y solo con los permisos que usted aprobó",
  "v2users.import.title": "Importar desde otra aplicación",
  "v2users.import.sub":
    "Solo ajustes: servidores, claves, categorías y carpetas. La cola, las descargas parciales y el historial nunca se importan.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf y categories.json: categorías, rutas de guardado, límites de velocidad y de siembra",
  "v2users.import.nzbget":
    "nzbget.conf: servidores, categorías, carpetas y límite de velocidad",
  "v2users.import.transmission":
    "settings.json: carpetas, límites de velocidad y el horario de velocidad alternativa",
  "v2users.import.jdownloader":
    "La carpeta cfg: carpeta de descarga, límite de velocidad y descargas simultáneas",
  "v2users.import.go": "Importar",
  "v2users.import.goAria": "Importar desde {client}",
} satisfies Record<keyof typeof v2Users, string>;
