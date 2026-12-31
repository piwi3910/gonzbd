import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const plV2Import = {
  "import2.title": "Importuj z {client}",
  "import2.sub":
    "Tylko ustawienia: serwery, kategorie, klucze API, foldery i kilka nazwanych ustawień. Kolejka, historia, torrenty i skrypty nigdy nie są importowane.",
  "import2.picker": "Aplikacja, z której importujesz",
  "import2.upload.title": "Ustawienia {client}",
  "import2.upload.aria": "Prześlij ustawienia {client}",
  "import2.fileLabel": "Plik ustawień {client}",
  "import2.file.sabnzbd": "Wybierz sabnzbd.ini.",
  "import2.file.nzbget":
    "Wybierz nzbget.conf. Jego hasło kontrolne nigdy nie jest odczytywane.",
  "import2.file.qbittorrent":
    "Wybierz razem qBittorrent.conf i categories.json albo jeden zip z obydwoma.",
  "import2.file.transmission":
    "Wybierz settings.json albo zip folderu konfiguracji Transmission.",
  "import2.file.jdownloader":
    "Wybierz pliki JSON z folderu cfg JDownloadera albo jego zip. Zaszyfrowane konta nigdy nie są odszyfrowywane.",
  "import2.chooseFiles": "Najpierw wybierz plik.",
  "import2.configOnly":
    "Importowane są tylko ustawienia. Kolejka, częściowe pobrania, historia, torrenty i skrypty nigdy nie są importowane.",
  "import2.step.upload": "Prześlij ustawienia {client}",
  "import2.counts": "Podsumowanie podglądu",
  "import2.status.supported": "Gotowe",
  "import2.status.changed": "Różni się tutaj",
  "import2.status.unsupported": "Nie importowane",
  "import2.review.title": "Ustawienia znalezione w pliku {client}",
  "import2.review.sub":
    "Wybierz, co zaimportować. Pozycje różniące się od ustawień tutaj są importowane tylko na życzenie.",
  "import2.none": "Nic z tego pliku nie da się zaimportować.",
  "import2.col.import": "Importuj",
  "import2.col.value": "Wartość",
  "import2.col.status": "Stan",
  "import2.col.notes": "Uwagi",
  "import2.pick": "Importuj {name}",
  "import2.kind.setting": "Ustawienie",
  "import2.kind.schedule": "Harmonogram prędkości",
  "import2.noLimit": "Bez limitu",
  "import2.setting.speed_usenet": "Limit prędkości Usenet",
  "import2.setting.speed_http": "Limit prędkości pobrań z sieci",
  "import2.setting.active_jobs_http": "Jednoczesne pobrania z sieci",
  "import2.setting.speed_torrent": "Limit pobierania BitTorrent",
  "import2.setting.speed_torrent_up": "Limit wysyłania BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Alternatywny limit pobierania BitTorrent",
  "import2.setting.alt_speed_torrent_up":
    "Alternatywny limit wysyłania BitTorrent",
  "import2.setting.seed_ratio": "Docelowy współczynnik udostępniania",
  "import2.setting.seed_minutes": "Docelowy czas udostępniania (minuty)",
  "import2.setting.torrent_port": "Port nasłuchu BitTorrent",
  "import2.replace": "Zastąp ustawienia, które tu się różnią ({count})",
  "import2.rollbackNote":
    "Przed każdą zmianą zapisywana jest kopia do cofnięcia.",
  "import2.chooseOther": "Wybierz inny plik",
  "import2.apply": "Importuj zaznaczone ({count})",
  "import2.done": "Import zakończony",
  "import2.action.created": "Dodano",
  "import2.action.updated": "Zastąpiono",
  "import2.action.skipped": "Pominięto",
  "setup2.import.other": "Importuj z innej aplikacji",
} satisfies Record<keyof typeof v2Import, string>;
