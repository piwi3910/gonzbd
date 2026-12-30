import type { importMessages } from "../en/importMessages.ts";

// es. Typed against the English keys: a key missing here fails tsc.
export const esImportMessages = {
  "importMsg.already_rolled_back": "Esta importación ya se revirtió.",
  "importMsg.backup_failed":
    "La copia de seguridad previa a la importación falló, así que no se importó nada.",
  "importMsg.bad_choice": "Esa opción no es válida.",
  "importMsg.bad_json": "La solicitud no es JSON válido.",
  "importMsg.category_differs":
    "Aquí ya existe una categoría {existing} con ajustes distintos ({fields}); la importación los sustituye.",
  "importMsg.category_dir_dropped":
    "La carpeta de la categoría {name} está fuera de la carpeta de descargas completadas, así que la categoría se importa sin carpeta.",
  "importMsg.folder_differs":
    "La carpeta «{role}» aquí es {current}; la importación la cambia.",
  "importMsg.folder_nested":
    "La carpeta «{role}» no se cambió: la carpeta de descargas incompletas y la de completadas no pueden estar una dentro de otra.",
  "importMsg.folder_unusable":
    "La carpeta «{role}» {path} no existe aquí o no se puede escribir en ella, así que no se importa.",
  "importMsg.folders_unavailable":
    "Aquí no se pueden importar carpetas, así que la carpeta «{role}» queda como está.",
  "importMsg.history_not_imported": "El historial no se importa.",
  "importMsg.item_invalid":
    "Este elemento ({kind}) no se puede importar: el valor de {field} no es válido.",
  "importMsg.item_unsupported": "Este elemento no se puede importar.",
  "importMsg.key_differs":
    "Aquí se usa otra clave de API para {scope}; la importación la sustituye.",
  "importMsg.no_import": "No hay ninguna importación que revertir.",
  "importMsg.no_snapshot":
    "La copia de reversión de esta importación ya no está disponible.",
  "importMsg.not_latest": "Solo se puede revertir la importación más reciente.",
  "importMsg.not_recognised": "Esto no parece un archivo de {client}.",
  "importMsg.not_selected": "No seleccionado.",
  "importMsg.not_settings":
    "Un {kind} no es un ajuste. Solo se importan ajustes.",
  "importMsg.partial_not_imported": "Las descargas parciales no se importan.",
  "importMsg.queue_not_imported": "La cola no se importa.",
  "importMsg.reload_failed":
    "Los servidores importados se guardaron pero aún no se pudieron cargar.",
  "importMsg.same_as_existing": "Ya es igual aquí ({existing}).",
  "importMsg.script_never_run": "Los scripts nunca se importan ni se ejecutan.",
  "importMsg.server_differs":
    "Un servidor {existing} con esta dirección y usuario difiere en {fields}; la importación sustituye esos ajustes.",
  "importMsg.setting_not_supported":
    "{name} no tiene equivalente aquí y no se importa.",
  "importMsg.new_key_needed":
    "La contraseña del acceso web de {user} no se puede importar. Cree aquí una nueva clave de API para las aplicaciones que la usaban.",
  "importMsg.port_fixed":
    "El puerto de escucha lo fija el entorno de este servidor, por lo que no se cambia.",
  "importMsg.setting_differs":
    "Aquí se usa otro valor ({current}); la importación lo sustituye.",
  "importMsg.too_many_items": "El archivo contiene más de {limit} ajustes.",
  "importMsg.torrents_not_imported":
    "Los torrents, con o sin datos de reanudación, no se importan.",
  "importMsg.encrypted_not_imported":
    "JDownloader lo guarda cifrado. Nunca se descifra, así que introdúzcalo aquí a mano.",
  "importMsg.value_clamped":
    "El valor {from} de {name} supera lo permitido aquí; se usa {to}.",
  "importMsg.unknown_client": "No se pueden importar ajustes de este cliente.",
  "importMsg.unknown_item": "Ese elemento no está en la vista previa.",
  "importMsg.unknown_token":
    "La vista previa caducó o no se conoce. Sube el archivo de nuevo.",
  "importMsg.upload_format":
    "Sube el archivo de ajustes como datos de formulario multipart en el campo «file».",
  "importMsg.upload_invalid": "La subida no son datos de formulario válidos.",
  "importMsg.upload_no_file": "La subida no contiene ningún archivo.",
  "importMsg.upload_unreadable":
    "No se pudo leer la subida. Se rechazan los archivos de más de {limit}.",
} satisfies Record<keyof typeof importMessages, string>;
