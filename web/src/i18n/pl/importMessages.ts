import type { importMessages } from "../en/importMessages.ts";

// pl. Typed against the English keys: a key missing here fails tsc.
export const plImportMessages = {
  "importMsg.already_rolled_back": "Ten import został już cofnięty.",
  "importMsg.backup_failed":
    "Kopia zapasowa wykonana przed importem nie powiodła się, więc nic nie zaimportowano.",
  "importMsg.bad_choice": "Ten wybór jest nieprawidłowy.",
  "importMsg.bad_json": "Żądanie nie jest poprawnym JSON-em.",
  "importMsg.category_differs":
    "Kategoria {existing} już tu istnieje z innymi ustawieniami ({fields}); import je zastępuje.",
  "importMsg.category_dir_dropped":
    "Folder kategorii {name} leży poza folderem ukończonych pobrań, więc kategoria zostanie zaimportowana bez folderu.",
  "importMsg.folder_differs":
    "Folder „{role}” to tutaj {current}; import go zmienia.",
  "importMsg.folder_nested":
    "Folder „{role}” nie został zmieniony: folder pobrań w toku i folder ukończonych nie mogą leżeć jeden w drugim.",
  "importMsg.folder_unusable":
    "Folder „{role}” {path} nie istnieje tutaj lub nie można do niego zapisywać, więc nie jest importowany.",
  "importMsg.folders_unavailable":
    "Folderów nie można tu importować, więc folder „{role}” pozostaje bez zmian.",
  "importMsg.history_not_imported": "Historia nie jest importowana.",
  "importMsg.item_invalid":
    "Tego elementu ({kind}) nie można zaimportować: wartość {field} jest nieprawidłowa.",
  "importMsg.item_unsupported": "Tego elementu nie można zaimportować.",
  "importMsg.key_differs":
    "Używany jest tu inny klucz API dla {scope}; import go zastępuje.",
  "importMsg.no_import": "Nie ma importu do cofnięcia.",
  "importMsg.no_snapshot":
    "Kopia do cofnięcia tego importu nie jest już dostępna.",
  "importMsg.not_latest": "Można cofnąć tylko ostatni import.",
  "importMsg.not_recognised": "To nie wygląda na plik {client}.",
  "importMsg.not_selected": "Nie wybrano.",
  "importMsg.not_settings":
    "{kind} nie jest ustawieniem. Importowane są tylko ustawienia.",
  "importMsg.partial_not_imported": "Częściowe pobrania nie są importowane.",
  "importMsg.queue_not_imported": "Kolejka nie jest importowana.",
  "importMsg.reload_failed":
    "Zaimportowane serwery zapisano, ale nie udało się ich jeszcze załadować.",
  "importMsg.same_as_existing": "Już takie samo tutaj ({existing}).",
  "importMsg.script_never_run":
    "Skrypty nigdy nie są importowane ani uruchamiane.",
  "importMsg.server_differs":
    "Serwer {existing} z tym adresem i użytkownikiem różni się w: {fields}; import zastępuje te ustawienia.",
  "importMsg.setting_not_supported":
    "{name} nie ma tu odpowiednika i nie jest importowany.",
  "importMsg.new_key_needed":
    "Hasła logowania do interfejsu WWW użytkownika {user} nie można zaimportować. Utwórz tutaj nowy klucz API dla aplikacji, które z niego korzystały.",
  "importMsg.port_fixed":
    "Port nasłuchu jest ustalony przez środowisko tego serwera, więc nie zostanie zmieniony.",
  "importMsg.setting_differs":
    "Tutaj używana jest inna wartość ({current}); import ją zastąpi.",
  "importMsg.too_many_items": "Plik zawiera więcej niż {limit} ustawień.",
  "importMsg.torrents_not_imported":
    "Torrenty, z danymi wznowienia lub bez, nie są importowane.",
  "importMsg.encrypted_not_imported":
    "JDownloader przechowuje to w postaci zaszyfrowanej. Nigdy nie jest odszyfrowywane, więc wpisz to tutaj ręcznie.",
  "importMsg.value_clamped":
    "Wartość {from} dla {name} jest wyższa, niż tu dozwolono; użyta zostanie wartość {to}.",
  "importMsg.unknown_client": "Ustawień tego klienta nie można importować.",
  "importMsg.unknown_item": "Tego elementu nie ma w podglądzie.",
  "importMsg.unknown_token":
    "Podgląd wygasł lub jest nieznany. Prześlij plik ponownie.",
  "importMsg.upload_format":
    "Prześlij plik ustawień jako dane formularza multipart w polu „file”.",
  "importMsg.upload_invalid": "Przesłane dane nie są poprawnym formularzem.",
  "importMsg.upload_no_file": "Przesłanie nie zawiera pliku.",
  "importMsg.upload_unreadable":
    "Nie udało się odczytać przesłanych danych. Pliki większe niż {limit} są odrzucane.",
} satisfies Record<keyof typeof importMessages, string>;
