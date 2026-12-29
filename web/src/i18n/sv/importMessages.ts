import type { importMessages } from "../en/importMessages.ts";

// sv. Typed against the English keys: a key missing here fails tsc.
export const svImportMessages = {
  "importMsg.already_rolled_back": "Den här importen har redan ångrats.",
  "importMsg.backup_failed":
    "Säkerhetskopian före importen misslyckades, så ingenting importerades.",
  "importMsg.bad_choice": "Det valet är inte giltigt.",
  "importMsg.bad_json": "Begäran är inte giltig JSON.",
  "importMsg.category_differs":
    "Det finns redan en kategori {existing} här med andra inställningar ({fields}); importen ersätter dem.",
  "importMsg.category_dir_dropped":
    "Mappen för kategorin {name} ligger utanför mappen för färdiga nedladdningar, så kategorin importeras utan mapp.",
  "importMsg.folder_differs":
    "Mappen ”{role}” är {current} här; importen ändrar den.",
  "importMsg.folder_nested":
    "Mappen ”{role}” ändrades inte: mappen för ofärdiga och den för färdiga nedladdningar får inte ligga i varandra.",
  "importMsg.folder_unusable":
    "Mappen ”{role}” {path} finns inte här eller går inte att skriva till, så den importeras inte.",
  "importMsg.folders_unavailable":
    "Mappar kan inte importeras här, så mappen ”{role}” förblir som den är.",
  "importMsg.history_not_imported": "Historiken importeras inte.",
  "importMsg.item_invalid":
    "Det här objektet ({kind}) kan inte importeras: värdet för {field} är ogiltigt.",
  "importMsg.item_unsupported": "Det här objektet kan inte importeras.",
  "importMsg.key_differs":
    "En annan API-nyckel för {scope} används här; importen ersätter den.",
  "importMsg.no_import": "Det finns ingen import att ångra.",
  "importMsg.no_snapshot":
    "Återställningskopian för den här importen finns inte längre.",
  "importMsg.not_latest": "Bara den senaste importen kan ångras.",
  "importMsg.not_recognised": "Det här ser inte ut som en {client}-fil.",
  "importMsg.not_selected": "Inte vald.",
  "importMsg.not_settings":
    "En {kind} är ingen inställning. Bara inställningar importeras.",
  "importMsg.partial_not_imported": "Delvisa nedladdningar importeras inte.",
  "importMsg.queue_not_imported": "Kön importeras inte.",
  "importMsg.reload_failed":
    "De importerade servrarna sparades men kunde inte laddas ännu.",
  "importMsg.same_as_existing": "Redan likadan här ({existing}).",
  "importMsg.script_never_run": "Skript importeras eller körs aldrig.",
  "importMsg.server_differs":
    "En server {existing} med den här adressen och användaren skiljer sig i {fields}; importen ersätter de inställningarna.",
  "importMsg.setting_not_supported":
    "{name} har ingen motsvarighet här och importeras inte.",
  "importMsg.new_key_needed":
    "Lösenordet för webbinloggningen för {user} kan inte importeras. Skapa en ny API-nyckel här för de appar som använde det.",
  "importMsg.port_fixed":
    "Lyssningsporten är fast satt av den här serverns miljö och ändras därför inte.",
  "importMsg.setting_differs":
    "Här används ett annat värde ({current}); importen ersätter det.",
  "importMsg.too_many_items": "Filen innehåller fler än {limit} inställningar.",
  "importMsg.torrents_not_imported":
    "Torrents, med eller utan återupptagningsdata, importeras inte.",
  "importMsg.encrypted_not_imported":
    "JDownloader lagrar detta krypterat. Det dekrypteras aldrig, så ange det här för hand.",
  "importMsg.value_clamped":
    "Värdet {from} för {name} är högre än vad som tillåts här; {to} används.",
  "importMsg.unknown_client":
    "Inställningar från den här klienten kan inte importeras.",
  "importMsg.unknown_item": "Det objektet finns inte i förhandsgranskningen.",
  "importMsg.unknown_token":
    "Förhandsgranskningen har gått ut eller är okänd. Ladda upp filen igen.",
  "importMsg.upload_format":
    "Ladda upp inställningsfilen som multipart-formulärdata i fältet ”file”.",
  "importMsg.upload_invalid":
    "Uppladdningen innehåller inga giltiga formulärdata.",
  "importMsg.upload_no_file": "Uppladdningen innehåller ingen fil.",
  "importMsg.upload_unreadable":
    "Uppladdningen kunde inte läsas. Filer större än {limit} avvisas.",
} satisfies Record<keyof typeof importMessages, string>;
