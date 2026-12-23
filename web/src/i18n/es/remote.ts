import type { remote } from "../en/remote.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esRemote = {
  "settings.remoteSources.title": "Fuentes remotas",
  "settings.remoteSources.description":
    "Servidores desde los que se descargan archivos y carpetas por FTP, FTPS, SFTP, WebDAV o S3. Sus credenciales se muestran aquí enmascaradas, lo que no es cifrado, y se sellan en las copias de seguridad.",
  "settings.remoteSources.add": "Añadir fuente",
  "settings.remoteSources.empty": "Aún no hay ninguna fuente remota.",
  "settings.remoteSources.what": "las fuentes remotas",
  "settings.remoteSources.col.source": "Fuente",
  "settings.remoteSources.col.type": "Tipo",
  "settings.remoteSources.col.actions": "Acciones",
  "settings.remoteSources.edit": "Editar {name}",
  "settings.remoteSources.remove": "Quitar {name}",
  "settings.remoteSources.removeTitle": "¿Quitar {name}?",
  "settings.remoteSources.removeBody":
    "Se olvida la fuente, junto con lo que recordaba su carpeta vigilada. No se toca nada en el servidor. Las descargas que la usan fallan hasta que se vuelva a añadir.",
  "settings.remoteSources.removeButton": "Quitar fuente",
  "settings.remoteSources.removed": "Fuente remota quitada",
  "settings.remoteSources.couldNotRemove": "No se pudo quitar la fuente",
  "settings.remoteSources.addTitle": "Añadir fuente remota",
  "settings.remoteSources.editTitle": "Editar fuente remota · {name}",
  "settings.remoteSources.added": "Fuente remota añadida",
  "settings.remoteSources.saved": "Fuente remota guardada",
  "settings.remoteSources.couldNotSave": "No se pudo guardar la fuente remota",
  "settings.remoteSources.err.name": "Ponle un nombre a la fuente.",
  "settings.remoteSources.root": "Carpeta de inicio",
  "settings.remoteSources.root.hint":
    "Las rutas de las descargas empiezan aquí. Vacío es la carpeta de inicio de sesión.",
  "settings.remoteSources.prefix.hint":
    "Las rutas de las descargas empiezan bajo este prefijo de clave.",
  "settings.remoteSources.parallel": "Transferencias en paralelo",
  "settings.remoteSources.parallel.hint":
    "Abiertas a la vez con este servidor, entre todas las descargas (de 1 a 8).",
  "settings.remoteSources.parallel.error":
    "Introduce un número entero de 1 a 8.",
  "settings.remoteSources.watch.enable": "Vigilar una carpeta",
  "settings.remoteSources.watch.enable.hint":
    "Cada elemento nuevo de la carpeta se convierte en una descarga. Un elemento se toma cuando su tamaño y su fecha fueron los mismos en dos comprobaciones seguidas, así que un archivo que aún se está escribiendo se deja en paz.",
  "settings.remoteSources.watch.path": "Carpeta que vigilar",
  "settings.remoteSources.watch.path.hint":
    "Relativa a la carpeta de inicio. Vacío es la propia carpeta de inicio.",
  "settings.remoteSources.watch.category": "Categoría",
  "settings.remoteSources.watch.interval": "Comprobar cada (segundos)",
  "settings.remoteSources.watch.interval.error":
    "Introduce un número entero de 10 a 86400.",
  "settings.remoteSources.watch.delete":
    "Eliminar la copia remota cuando se publique la descarga",
  "settings.remoteSources.watch.delete.hint":
    "Desactivado por defecto. Solo elimina los archivos de esa descarga en el servidor, solo después de publicar el resultado y solo mientras no hayan cambiado. Las carpetas se dejan en su sitio.",
  "settings.remoteSources.watch.error": "La última comprobación falló: {error}",
  "settings.remoteSources.step.list": "Listar la carpeta de inicio",
  "settings.remoteSources.step.watch": "Listar la carpeta vigilada",
  "settings.remoteSources.works": "La fuente es accesible.",
  "settings.remoteSources.limit.title": "Descargas de archivos remotos",
  "settings.remoteSources.limit.description":
    "Los archivos de las fuentes remotas se descargan con varias transferencias a la vez por fuente. El límite de velocidad global también se aplica a ellos.",
  "settings.remoteSources.limit.save": "Guardar el límite de velocidad",
  "settings.remoteSources.limit.saved": "Límite de velocidad remoto guardado",
  "add.tabs.remote": "Remoto",
  "add.remote.source": "Fuente remota",
  "add.remote.path": "Ruta",
  "add.remote.path.hint":
    "Un archivo o una carpeta, relativa a la carpeta de inicio de la fuente. Vacío es todo.",
  "add.remote.add": "Añadir a la lista",
  "add.remote.none":
    "Aún no hay ninguna fuente remota. Añade una en Ajustes, Descargas y elígela aquí.",
  "add.remote.loading": "Cargando las fuentes remotas…",
  "add.remote.loadFailed": "No se pudieron cargar las fuentes remotas",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "todo",
} satisfies Record<keyof typeof remote, string>;
