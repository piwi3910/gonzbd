// Texts for the messages the settings import sends as a code plus parameters
// (GONZBD-336): one per code the server answers with. Keys: importMsg.<code>, the
// code without its "import." prefix.
export const importMessages = {
  "importMsg.already_rolled_back": "This import was already rolled back.",
  "importMsg.backup_failed":
    "The backup made before the import failed, so nothing was imported.",
  "importMsg.bad_choice": "That choice is not valid.",
  "importMsg.bad_json": "The request is not valid JSON.",
  "importMsg.category_differs":
    "A category named {existing} exists here with different settings ({fields}); importing replaces them.",
  "importMsg.category_dir_dropped":
    "The folder of category {name} lies outside the complete folder, so the category is imported without a folder.",
  "importMsg.folder_differs":
    "The {role} folder here is {current}; importing changes it.",
  "importMsg.folder_nested":
    "The {role} folder was not changed: the incomplete and the complete folder cannot lie inside each other.",
  "importMsg.folder_unusable":
    "The {role} folder {path} does not exist here or cannot be written to, so it is not imported.",
  "importMsg.folders_unavailable":
    "Folders cannot be imported here, so the {role} folder stays as it is.",
  "importMsg.history_not_imported": "The history is not imported.",
  "importMsg.item_invalid":
    "This {kind} cannot be imported: its {field} is not valid.",
  "importMsg.item_unsupported": "This item cannot be imported.",
  "importMsg.key_differs":
    "A different {scope} API key is in use here; importing replaces it.",
  "importMsg.no_import": "There is no import to roll back.",
  "importMsg.no_snapshot":
    "The rollback copy of this import is no longer available.",
  "importMsg.not_latest": "Only the most recent import can be rolled back.",
  "importMsg.not_recognised": "This does not look like a {client} file.",
  "importMsg.not_selected": "Not selected.",
  "importMsg.not_settings":
    "A {kind} is not a setting. Only settings are imported.",
  "importMsg.partial_not_imported": "Partial downloads are not imported.",
  "importMsg.queue_not_imported": "The queue is not imported.",
  "importMsg.reload_failed":
    "The imported servers were saved but could not be loaded yet.",
  "importMsg.same_as_existing": "Already the same here ({existing}).",
  "importMsg.script_never_run": "Scripts are never imported or run.",
  "importMsg.server_differs":
    "A server {existing} with this address and user differs in {fields}; importing replaces those settings.",
  "importMsg.setting_not_supported":
    "{name} has no equivalent here and is not imported.",
  "importMsg.new_key_needed":
    "The web login password of {user} cannot be imported. Create a new API key here for the apps that used it.",
  "importMsg.port_fixed":
    "The listening port is fixed by the environment of this server, so it is not changed.",
  "importMsg.setting_differs":
    "A different value ({current}) is in use here; importing replaces it.",
  "importMsg.too_many_items": "The file holds more than {limit} settings.",
  "importMsg.torrents_not_imported":
    "Torrents, with or without resume data, are not imported.",
  "importMsg.encrypted_not_imported":
    "JDownloader stores this encrypted. It is never decrypted, so enter it here by hand.",
  "importMsg.value_clamped":
    "The value {from} of {name} is more than is allowed here; {to} is used.",
  "importMsg.unknown_client": "Settings cannot be imported from this client.",
  "importMsg.unknown_item": "That item is not in the preview.",
  "importMsg.unknown_token":
    "The preview has expired or is unknown. Upload the file again.",
  "importMsg.upload_format":
    'Upload the settings file as multipart form data in the field "file".',
  "importMsg.upload_invalid": "The upload is not valid form data.",
  "importMsg.upload_no_file": "The upload holds no file.",
  "importMsg.upload_unreadable":
    "The upload could not be read. Files larger than {limit} are refused.",
} as const;
