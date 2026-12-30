import type { importMessages } from "../en/importMessages.ts";

// de. Typed against the English keys: a key missing here fails tsc.
export const deImportMessages = {
  "importMsg.already_rolled_back": "Dieser Import wurde bereits zurückgesetzt.",
  "importMsg.backup_failed":
    "Die Sicherung vor dem Import ist fehlgeschlagen, daher wurde nichts importiert.",
  "importMsg.bad_choice": "Diese Auswahl ist ungültig.",
  "importMsg.bad_json": "Die Anfrage ist kein gültiges JSON.",
  "importMsg.category_differs":
    "Hier gibt es bereits eine Kategorie {existing} mit anderen Einstellungen ({fields}); der Import ersetzt sie.",
  "importMsg.category_dir_dropped":
    "Der Ordner der Kategorie {name} liegt außerhalb des Ordners für fertige Downloads, daher wird die Kategorie ohne Ordner importiert.",
  "importMsg.folder_differs":
    "Der Ordner „{role}“ ist hier {current}; der Import ändert ihn.",
  "importMsg.folder_nested":
    "Der Ordner „{role}“ wurde nicht geändert: Der Ordner für unfertige und der für fertige Downloads dürfen nicht ineinander liegen.",
  "importMsg.folder_unusable":
    "Der Ordner „{role}“ {path} existiert hier nicht oder ist nicht beschreibbar und wird daher nicht importiert.",
  "importMsg.folders_unavailable":
    "Ordner können hier nicht importiert werden, daher bleibt der Ordner „{role}“ unverändert.",
  "importMsg.history_not_imported": "Der Verlauf wird nicht importiert.",
  "importMsg.item_invalid":
    "Dieser Eintrag ({kind}) kann nicht importiert werden: Der Wert von {field} ist ungültig.",
  "importMsg.item_unsupported": "Dieser Eintrag kann nicht importiert werden.",
  "importMsg.key_differs":
    "Hier ist ein anderer API-Schlüssel für {scope} in Benutzung; der Import ersetzt ihn.",
  "importMsg.no_import": "Es gibt keinen Import zum Zurücksetzen.",
  "importMsg.no_snapshot":
    "Die Sicherungskopie dieses Imports ist nicht mehr verfügbar.",
  "importMsg.not_latest": "Nur der letzte Import kann zurückgesetzt werden.",
  "importMsg.not_recognised": "Das sieht nicht nach einer {client}-Datei aus.",
  "importMsg.not_selected": "Nicht ausgewählt.",
  "importMsg.not_settings":
    "Ein {kind} ist keine Einstellung. Es werden nur Einstellungen importiert.",
  "importMsg.partial_not_imported":
    "Teilweise geladene Downloads werden nicht importiert.",
  "importMsg.queue_not_imported": "Die Warteschlange wird nicht importiert.",
  "importMsg.reload_failed":
    "Die importierten Server wurden gespeichert, konnten aber noch nicht geladen werden.",
  "importMsg.same_as_existing": "Hier bereits identisch ({existing}).",
  "importMsg.script_never_run":
    "Skripte werden nie importiert oder ausgeführt.",
  "importMsg.server_differs":
    "Ein Server {existing} mit dieser Adresse und diesem Benutzer unterscheidet sich in {fields}; der Import ersetzt diese Einstellungen.",
  "importMsg.setting_not_supported":
    "{name} hat hier keine Entsprechung und wird nicht importiert.",
  "importMsg.new_key_needed":
    "Das Passwort der Web-Anmeldung von {user} kann nicht importiert werden. Erstellen Sie hier einen neuen API-Schlüssel für die Apps, die es verwendet haben.",
  "importMsg.port_fixed":
    "Der Listening-Port wird von der Umgebung dieses Servers festgelegt und daher nicht geändert.",
  "importMsg.setting_differs":
    "Hier ist ein anderer Wert ({current}) im Einsatz; der Import ersetzt ihn.",
  "importMsg.too_many_items":
    "Die Datei enthält mehr als {limit} Einstellungen.",
  "importMsg.torrents_not_imported":
    "Torrents, mit oder ohne Fortsetzungsdaten, werden nicht importiert.",
  "importMsg.encrypted_not_imported":
    "JDownloader speichert dies verschlüsselt. Es wird nie entschlüsselt, tragen Sie es daher hier von Hand ein.",
  "importMsg.value_clamped":
    "Der Wert {from} von {name} ist höher als hier erlaubt; es wird {to} verwendet.",
  "importMsg.unknown_client":
    "Einstellungen dieses Clients können nicht importiert werden.",
  "importMsg.unknown_item": "Dieser Eintrag ist nicht in der Vorschau.",
  "importMsg.unknown_token":
    "Die Vorschau ist abgelaufen oder unbekannt. Laden Sie die Datei erneut hoch.",
  "importMsg.upload_format":
    "Laden Sie die Einstellungsdatei als Multipart-Formulardaten im Feld „file“ hoch.",
  "importMsg.upload_invalid":
    "Der Upload enthält keine gültigen Formulardaten.",
  "importMsg.upload_no_file": "Der Upload enthält keine Datei.",
  "importMsg.upload_unreadable":
    "Der Upload konnte nicht gelesen werden. Dateien über {limit} werden abgelehnt.",
} satisfies Record<keyof typeof importMessages, string>;
