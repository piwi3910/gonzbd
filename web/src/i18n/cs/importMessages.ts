import type { importMessages } from "../en/importMessages.ts";

// cs. Typed against the English keys: a key missing here fails tsc.
export const csImportMessages = {
  "importMsg.already_rolled_back": "Tento import už byl vrácen zpět.",
  "importMsg.backup_failed":
    "Záloha před importem selhala, takže nebylo nic importováno.",
  "importMsg.bad_choice": "Tato volba není platná.",
  "importMsg.bad_json": "Požadavek není platný JSON.",
  "importMsg.category_differs":
    "Kategorie {existing} už tu existuje s jiným nastavením ({fields}); import je nahradí.",
  "importMsg.category_dir_dropped":
    "Složka kategorie {name} leží mimo složku dokončených stahování, takže se kategorie importuje bez složky.",
  "importMsg.folder_differs":
    "Složka „{role}“ je tu {current}; import ji změní.",
  "importMsg.folder_nested":
    "Složka „{role}“ nebyla změněna: složka nedokončených a složka dokončených stahování nesmí ležet jedna v druhé.",
  "importMsg.folder_unusable":
    "Složka „{role}“ {path} tu neexistuje nebo do ní nelze zapisovat, takže se neimportuje.",
  "importMsg.folders_unavailable":
    "Složky se tu importovat nedají, takže složka „{role}“ zůstává, jak je.",
  "importMsg.history_not_imported": "Historie se neimportuje.",
  "importMsg.item_invalid":
    "Tuto položku ({kind}) nelze importovat: hodnota {field} není platná.",
  "importMsg.item_unsupported": "Tuto položku nelze importovat.",
  "importMsg.key_differs":
    "Tu se používá jiný klíč API pro {scope}; import jej nahradí.",
  "importMsg.no_import": "Není žádný import, který by šel vrátit zpět.",
  "importMsg.no_snapshot":
    "Záloha pro vrácení tohoto importu už není k dispozici.",
  "importMsg.not_latest": "Vrátit zpět lze jen poslední import.",
  "importMsg.not_recognised": "Vypadá to, že to není soubor {client}.",
  "importMsg.not_selected": "Nevybráno.",
  "importMsg.not_settings":
    "{kind} není nastavení. Importují se jen nastavení.",
  "importMsg.partial_not_imported": "Částečná stahování se neimportují.",
  "importMsg.queue_not_imported": "Fronta se neimportuje.",
  "importMsg.reload_failed":
    "Importované servery byly uloženy, ale zatím se nepodařilo je načíst.",
  "importMsg.same_as_existing": "Už je tu stejné ({existing}).",
  "importMsg.script_never_run": "Skripty se nikdy neimportují ani nespouštějí.",
  "importMsg.server_differs":
    "Server {existing} se stejnou adresou a uživatelem se liší v: {fields}; import tato nastavení nahradí.",
  "importMsg.setting_not_supported": "{name} tu nemá obdobu a neimportuje se.",
  "importMsg.new_key_needed":
    "Heslo webového přihlášení uživatele {user} nelze importovat. Vytvořte zde nový klíč API pro aplikace, které ho používaly.",
  "importMsg.port_fixed":
    "Port pro naslouchání je pevně dán prostředím tohoto serveru, proto se nemění.",
  "importMsg.setting_differs":
    "Zde se používá jiná hodnota ({current}); import ji nahradí.",
  "importMsg.too_many_items": "Soubor obsahuje více než {limit} nastavení.",
  "importMsg.torrents_not_imported":
    "Torrenty, s daty pro obnovení i bez nich, se neimportují.",
  "importMsg.encrypted_not_imported":
    "JDownloader to ukládá zašifrované. Nikdy se nedešifruje, proto to zadejte zde ručně.",
  "importMsg.value_clamped":
    "Hodnota {from} u {name} je vyšší, než je zde povoleno; použije se {to}.",
  "importMsg.unknown_client": "Nastavení tohoto klienta nelze importovat.",
  "importMsg.unknown_item": "Tato položka není v náhledu.",
  "importMsg.unknown_token":
    "Náhled vypršel nebo není znám. Nahrajte soubor znovu.",
  "importMsg.upload_format":
    "Nahrajte soubor s nastavením jako data formuláře multipart v poli „file“.",
  "importMsg.upload_invalid": "Nahrání nejsou platná data formuláře.",
  "importMsg.upload_no_file": "Nahrání neobsahuje žádný soubor.",
  "importMsg.upload_unreadable":
    "Nahrání nešlo přečíst. Soubory větší než {limit} se odmítají.",
} satisfies Record<keyof typeof importMessages, string>;
