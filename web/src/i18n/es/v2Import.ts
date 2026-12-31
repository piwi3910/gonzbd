import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const esV2Import = {
  "import2.title": "Importar desde {client}",
  "import2.sub":
    "Solo ajustes: servidores, categorías, claves de API, carpetas y algunos ajustes con nombre. La cola, el historial, los torrents y los scripts nunca se importan.",
  "import2.picker": "Aplicación desde la que importar",
  "import2.upload.title": "Ajustes de {client}",
  "import2.upload.aria": "Subir los ajustes de {client}",
  "import2.fileLabel": "Archivo de ajustes de {client}",
  "import2.file.sabnzbd": "Elige sabnzbd.ini.",
  "import2.file.nzbget":
    "Elige nzbget.conf. Su contraseña de control nunca se lee.",
  "import2.file.qbittorrent":
    "Elige qBittorrent.conf y categories.json juntos, o un zip que contenga ambos.",
  "import2.file.transmission":
    "Elige settings.json, o un zip de la carpeta de configuración de Transmission.",
  "import2.file.jdownloader":
    "Elige los archivos JSON de la carpeta cfg de JDownloader, o un zip de ella. Las cuentas cifradas nunca se descifran.",
  "import2.chooseFiles": "Elige primero un archivo.",
  "import2.configOnly":
    "Solo se importan ajustes. La cola, las descargas parciales, el historial, los torrents y los scripts nunca se importan.",
  "import2.step.upload": "Subir los ajustes de {client}",
  "import2.counts": "Totales de la vista previa",
  "import2.status.supported": "Listo",
  "import2.status.changed": "Difiere aquí",
  "import2.status.unsupported": "No se importa",
  "import2.review.title": "Ajustes encontrados en el archivo de {client}",
  "import2.review.sub":
    "Elige qué importar. Los elementos que difieren de lo configurado aquí solo se importan si lo pides.",
  "import2.none": "Nada de este archivo se puede importar.",
  "import2.col.import": "Importar",
  "import2.col.value": "Valor",
  "import2.col.status": "Estado",
  "import2.col.notes": "Notas",
  "import2.pick": "Importar {name}",
  "import2.kind.setting": "Ajuste",
  "import2.kind.schedule": "Horario de velocidad",
  "import2.noLimit": "Sin límite",
  "import2.setting.speed_usenet": "Límite de velocidad de Usenet",
  "import2.setting.speed_http": "Límite de velocidad de descargas web",
  "import2.setting.active_jobs_http": "Descargas web simultáneas",
  "import2.setting.speed_torrent": "Límite de descarga de BitTorrent",
  "import2.setting.speed_torrent_up": "Límite de subida de BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Límite alternativo de descarga de BitTorrent",
  "import2.setting.alt_speed_torrent_up":
    "Límite alternativo de subida de BitTorrent",
  "import2.setting.seed_ratio": "Ratio objetivo de siembra",
  "import2.setting.seed_minutes": "Tiempo objetivo de siembra (minutos)",
  "import2.setting.torrent_port": "Puerto de escucha de BitTorrent",
  "import2.replace": "Reemplazar los ajustes de aquí que difieren ({count})",
  "import2.rollbackNote":
    "Antes de cambiar nada se guarda una copia para revertir.",
  "import2.chooseOther": "Elegir otro archivo",
  "import2.apply": "Importar la selección ({count})",
  "import2.done": "Importación terminada",
  "import2.action.created": "Añadido",
  "import2.action.updated": "Reemplazado",
  "import2.action.skipped": "Omitido",
  "setup2.import.other": "Importar desde otra aplicación",
} satisfies Record<keyof typeof v2Import, string>;
