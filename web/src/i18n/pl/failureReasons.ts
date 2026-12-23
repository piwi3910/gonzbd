import type { failureReasons } from "../en/failureReasons.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plFailureReasons = {
  "history.reason.intake.fetch_failed":
    "Nie udało się pobrać NZB z jego adresu URL.",
  "history.reason.intake.nzb_invalid":
    "NZB jest nieprawidłowy lub używa czegoś, czego gonzbd nie obsługuje.",
  "history.reason.intake.nzb_empty": "NZB nie zawiera żadnych plików.",
  "history.reason.intake.nzb_too_large": "NZB przekracza limit rozmiaru.",
  "history.reason.intake.duplicate":
    "Istnieje pobranie o tej samej zawartości lub nazwie: {original}.",
  "history.reason.download.articles_missing":
    "Brakuje {missing} z {total} artykułów na każdym serwerze, a dane odzyskiwania ich nie pokrywają.",
  "history.reason.download.health_check":
    "Kontrola kondycji przed pobraniem znalazła na serwerach tylko około {percent}% artykułów.",
  "history.reason.download.cannot_complete":
    "Brakuje {missing} z {total} artykułów na każdym serwerze, więc zadania nie da się ukończyć i zatrzymano je wcześniej.",
  "history.reason.download.nzb_gaps":
    "W NZB brakuje artykułów lub pliki są krótsze, niż zadeklarowano, więc wynik miałby luki.",
  "history.reason.download.past_retention":
    "Wydanie jest starsze niż retencja każdego serwera.",
  "history.reason.download.server_auth":
    "Serwer odrzucił logowanie, więc nie można było pobrać artykułów: {servers}.",
  "history.reason.download.servers_unavailable":
    "Serwery były nieosiągalne, więc nie można było pobrać artykułów: {servers}.",
  "history.reason.download.disk_full":
    "Dysk jest pełny lub nie można na nim zapisywać podczas pobierania.",
  "history.reason.download.failed": "Pobieranie zatrzymało się z błędem.",
  "history.reason.download.checksum_mismatch":
    "Pobrany plik nie zgadza się ze swoją sumą kontrolną, więc nic nie opublikowano.",
  "history.reason.verify.failed":
    "Weryfikacja pobranych plików nie powiodła się.",
  "history.reason.repair.insufficient":
    "Uszkodzonych lub brakujących bloków: {bad}, a dostępnych bloków odzyskiwania jest tylko {available}.",
  "history.reason.repair.failed": "Naprawa PAR2 nie powiodła się.",
  "history.reason.repair.par2_invalid":
    "Pliki PAR2 są nieprawidłowe, więc nie można zweryfikować ani naprawić plików.",
  "history.reason.unpack.password_wrong": "Hasło archiwum jest błędne.",
  "history.reason.unpack.password_missing": "Archiwum wymaga hasła.",
  "history.reason.unpack.encrypted":
    "Archiwum jest zaszyfrowane i żadne znane hasło go nie otwiera.",
  "history.reason.unpack.crc":
    "Archiwum jest uszkodzone (błąd sumy kontrolnej).",
  "history.reason.unpack.volume_missing": "Brakuje woluminu archiwum: {name}.",
  "history.reason.unpack.unsupported":
    "Format lub metoda archiwum nie jest obsługiwana.",
  "history.reason.unpack.limit":
    "Archiwum jest większe, niż pozwalają limity rozpakowywania.",
  "history.reason.unpack.no_files": "Archiwa nie zawierają plików.",
  "history.reason.unpack.disk_full":
    "Dysk jest pełny lub nie można na nim zapisywać podczas rozpakowywania.",
  "history.reason.unpack.unwanted_extension":
    "Znaleziono plik z niechcianym rozszerzeniem.",
  "history.reason.unpack.failed": "Rozpakowywanie nie powiodło się.",
  "history.reason.publish.nothing": "Nie ma nic do opublikowania.",
  "history.reason.publish.plugin_refused":
    "Wtyczka odrzuciła zadanie przed jego opublikowaniem.",
  "history.reason.publish.plugin_emptied":
    "Wtyczka usunęła wszystkie pliki, więc nie ma nic do opublikowania.",
  "history.reason.publish.sorter_failed":
    "Sortowanie nie mogło umieścić wyniku.",
  "history.reason.publish.disk_full":
    "Dysk jest pełny lub nie można na nim zapisywać podczas publikowania.",
  "history.reason.publish.failed": "Nie udało się opublikować wyniku.",
  "history.reason.plugin.job_failed":
    "Wtyczka zakończyła zadanie niepowodzeniem.",
  "history.reason.system.interrupted":
    "gonzbd zatrzymał się lub został uruchomiony ponownie, gdy zadanie trwało.",
  "history.reason.system.unknown": "Zadanie nie powiodło się.",
  "history.reason.user.cancelled": "Anulowane przez użytkownika.",
} satisfies Record<keyof typeof failureReasons, string>;
