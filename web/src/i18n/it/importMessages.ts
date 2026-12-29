import type { importMessages } from "../en/importMessages.ts";

// it. Typed against the English keys: a key missing here fails tsc.
export const itImportMessages = {
  "importMsg.already_rolled_back": "Questa importazione è già stata annullata.",
  "importMsg.backup_failed":
    "Il backup eseguito prima dell'importazione non è riuscito, quindi non è stato importato nulla.",
  "importMsg.bad_choice": "Questa scelta non è valida.",
  "importMsg.bad_json": "La richiesta non è un JSON valido.",
  "importMsg.category_differs":
    "Qui esiste già una categoria {existing} con impostazioni diverse ({fields}); l'importazione le sostituisce.",
  "importMsg.category_dir_dropped":
    "La cartella della categoria {name} si trova fuori dalla cartella dei download completati, quindi la categoria viene importata senza cartella.",
  "importMsg.folder_differs":
    "La cartella «{role}» qui è {current}; l'importazione la modifica.",
  "importMsg.folder_nested":
    "La cartella «{role}» non è stata modificata: la cartella dei download incompleti e quella dei completati non possono essere una dentro l'altra.",
  "importMsg.folder_unusable":
    "La cartella «{role}» {path} qui non esiste o non è scrivibile, quindi non viene importata.",
  "importMsg.folders_unavailable":
    "Qui non è possibile importare le cartelle, quindi la cartella «{role}» resta com'è.",
  "importMsg.history_not_imported": "La cronologia non viene importata.",
  "importMsg.item_invalid":
    "Questo elemento ({kind}) non può essere importato: il valore di {field} non è valido.",
  "importMsg.item_unsupported": "Questo elemento non può essere importato.",
  "importMsg.key_differs":
    "Qui è in uso un'altra chiave API per {scope}; l'importazione la sostituisce.",
  "importMsg.no_import": "Non c'è nessuna importazione da annullare.",
  "importMsg.no_snapshot":
    "La copia di ripristino di questa importazione non è più disponibile.",
  "importMsg.not_latest": "Si può annullare solo l'importazione più recente.",
  "importMsg.not_recognised": "Non sembra un file di {client}.",
  "importMsg.not_selected": "Non selezionato.",
  "importMsg.not_settings":
    "Un {kind} non è un'impostazione. Vengono importate solo le impostazioni.",
  "importMsg.partial_not_imported":
    "I download parziali non vengono importati.",
  "importMsg.queue_not_imported": "La coda non viene importata.",
  "importMsg.reload_failed":
    "I server importati sono stati salvati ma non è stato ancora possibile caricarli.",
  "importMsg.same_as_existing": "Già uguale qui ({existing}).",
  "importMsg.script_never_run":
    "Gli script non vengono mai importati né eseguiti.",
  "importMsg.server_differs":
    "Un server {existing} con questo indirizzo e utente differisce per {fields}; l'importazione sostituisce queste impostazioni.",
  "importMsg.setting_not_supported":
    "{name} non ha un equivalente qui e non viene importato.",
  "importMsg.new_key_needed":
    "La password dell'accesso web di {user} non può essere importata. Crea qui una nuova chiave API per le app che la usavano.",
  "importMsg.port_fixed":
    "La porta di ascolto è fissata dall'ambiente di questo server, quindi non viene modificata.",
  "importMsg.setting_differs":
    "Qui è in uso un altro valore ({current}); l'importazione lo sostituisce.",
  "importMsg.too_many_items": "Il file contiene più di {limit} impostazioni.",
  "importMsg.torrents_not_imported":
    "I torrent, con o senza dati di ripresa, non vengono importati.",
  "importMsg.encrypted_not_imported":
    "JDownloader lo conserva cifrato. Non viene mai decifrato, quindi inseriscilo qui a mano.",
  "importMsg.value_clamped":
    "Il valore {from} di {name} supera quello consentito qui; viene usato {to}.",
  "importMsg.unknown_client":
    "Le impostazioni di questo client non possono essere importate.",
  "importMsg.unknown_item": "Questo elemento non è nell'anteprima.",
  "importMsg.unknown_token":
    "L'anteprima è scaduta o sconosciuta. Carica di nuovo il file.",
  "importMsg.upload_format":
    "Carica il file delle impostazioni come dati di modulo multipart nel campo «file».",
  "importMsg.upload_invalid":
    "Il caricamento non contiene dati di modulo validi.",
  "importMsg.upload_no_file": "Il caricamento non contiene alcun file.",
  "importMsg.upload_unreadable":
    "Impossibile leggere il caricamento. I file più grandi di {limit} vengono rifiutati.",
} satisfies Record<keyof typeof importMessages, string>;
