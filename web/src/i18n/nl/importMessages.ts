import type { importMessages } from "../en/importMessages.ts";

// nl. Typed against the English keys: a key missing here fails tsc.
export const nlImportMessages = {
  "importMsg.already_rolled_back": "Deze import is al teruggedraaid.",
  "importMsg.backup_failed":
    "De back-up vóór de import is mislukt, dus er is niets geïmporteerd.",
  "importMsg.bad_choice": "Die keuze is niet geldig.",
  "importMsg.bad_json": "Het verzoek is geen geldige JSON.",
  "importMsg.category_differs":
    "Er bestaat hier al een categorie {existing} met andere instellingen ({fields}); importeren vervangt ze.",
  "importMsg.category_dir_dropped":
    "De map van categorie {name} ligt buiten de map voor voltooide downloads, dus de categorie wordt zonder map geïmporteerd.",
  "importMsg.folder_differs":
    "De {role}-map is hier {current}; importeren wijzigt die.",
  "importMsg.folder_nested":
    "De {role}-map is niet gewijzigd: de map voor onvoltooide en die voor voltooide downloads mogen niet binnen elkaar liggen.",
  "importMsg.folder_unusable":
    "De {role}-map {path} bestaat hier niet of is niet beschrijfbaar, dus ze wordt niet geïmporteerd.",
  "importMsg.folders_unavailable":
    "Mappen kunnen hier niet worden geïmporteerd, dus de {role}-map blijft zoals ze is.",
  "importMsg.history_not_imported": "De geschiedenis wordt niet geïmporteerd.",
  "importMsg.item_invalid":
    "Dit item ({kind}) kan niet worden geïmporteerd: de waarde van {field} is ongeldig.",
  "importMsg.item_unsupported": "Dit item kan niet worden geïmporteerd.",
  "importMsg.key_differs":
    "Hier is een andere API-sleutel voor {scope} in gebruik; importeren vervangt die.",
  "importMsg.no_import": "Er is geen import om terug te draaien.",
  "importMsg.no_snapshot":
    "De terugdraaikopie van deze import is niet meer beschikbaar.",
  "importMsg.not_latest":
    "Alleen de meest recente import kan worden teruggedraaid.",
  "importMsg.not_recognised": "Dit lijkt geen {client}-bestand te zijn.",
  "importMsg.not_selected": "Niet geselecteerd.",
  "importMsg.not_settings":
    "Een {kind} is geen instelling. Alleen instellingen worden geïmporteerd.",
  "importMsg.partial_not_imported":
    "Gedeeltelijke downloads worden niet geïmporteerd.",
  "importMsg.queue_not_imported": "De wachtrij wordt niet geïmporteerd.",
  "importMsg.reload_failed":
    "De geïmporteerde servers zijn opgeslagen maar konden nog niet worden geladen.",
  "importMsg.same_as_existing": "Hier al hetzelfde ({existing}).",
  "importMsg.script_never_run":
    "Scripts worden nooit geïmporteerd of uitgevoerd.",
  "importMsg.server_differs":
    "Een server {existing} met dit adres en deze gebruiker verschilt in {fields}; importeren vervangt die instellingen.",
  "importMsg.setting_not_supported":
    "{name} heeft hier geen equivalent en wordt niet geïmporteerd.",
  "importMsg.new_key_needed":
    "Het wachtwoord van de weblogin van {user} kan niet worden geïmporteerd. Maak hier een nieuwe API-sleutel voor de apps die het gebruikten.",
  "importMsg.port_fixed":
    "De luisterpoort wordt vastgelegd door de omgeving van deze server en wordt dus niet gewijzigd.",
  "importMsg.setting_differs":
    "Hier is een andere waarde ({current}) in gebruik; importeren vervangt die.",
  "importMsg.too_many_items":
    "Het bestand bevat meer dan {limit} instellingen.",
  "importMsg.torrents_not_imported":
    "Torrents, met of zonder hervattingsgegevens, worden niet geïmporteerd.",
  "importMsg.encrypted_not_imported":
    "JDownloader slaat dit versleuteld op. Het wordt nooit ontsleuteld, dus voer het hier met de hand in.",
  "importMsg.value_clamped":
    "De waarde {from} van {name} is hoger dan hier is toegestaan; {to} wordt gebruikt.",
  "importMsg.unknown_client":
    "Instellingen van deze client kunnen niet worden geïmporteerd.",
  "importMsg.unknown_item": "Dat item staat niet in het voorbeeld.",
  "importMsg.unknown_token":
    "Het voorbeeld is verlopen of onbekend. Upload het bestand opnieuw.",
  "importMsg.upload_format":
    'Upload het instellingenbestand als multipart-formuliergegevens in het veld "file".',
  "importMsg.upload_invalid": "De upload is geen geldige formuliergegevens.",
  "importMsg.upload_no_file": "De upload bevat geen bestand.",
  "importMsg.upload_unreadable":
    "De upload kon niet worden gelezen. Bestanden groter dan {limit} worden geweigerd.",
} satisfies Record<keyof typeof importMessages, string>;
