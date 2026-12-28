import type { setup } from "../en/setup.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.storage": "Pamięć",
  "setup.pill.apps": "Aplikacje",
  "setup.pill.done": "Gotowe",
  "setup.loadFailed": "Nie udało się załadować konfiguracji",
  "setup.continue": "Dalej",
  "setup.skipForNow": "Pomiń na razie",
  "setup.server.import.title": "Przechodzisz z SABnzbd?",
  "setup.server.import.body":
    "Wgraj sabnzbd.ini, aby zaimportować wszystkie serwery wraz z danymi logowania. Przed zapisaniem zobaczysz podgląd.",
  "setup.server.import.upload": "Wgraj sabnzbd.ini",
  "setup.server.host": "Host",
  "setup.server.port": "Port",
  "setup.server.username": "Nazwa użytkownika",
  "setup.server.password": "Hasło",
  "setup.server.maxConns": "Maks. połączeń",
  "setup.server.maxConns.hint":
    "Limit Twojego planu; tuner znajdzie najlepszą liczbę",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Weryfikuj certyfikat",
  "setup.server.added": "Serwer został dodany i przetestowany",
  "setup.server.addedHint":
    "Kolejne serwery, serwery zapasowe i konta blokowe możesz dodać na ekranie Serwery.",
  "setup.server.testing": "Testowanie…",
  "setup.server.testContinue": "Testuj i dalej",
  "setup.storage.categoryNameRequired": "Podaj nazwę kategorii.",
  "setup.storage.incomplete": "Folder niekompletnych",
  "setup.storage.complete": "Folder ukończonych",
  "setup.storage.lead":
    "Gonzo sprawdza, czy może zapisywać w obu folderach i ile mają miejsca. Sprawdzenie niczego nie tworzy ani nie zapisuje.",
  "setup.storage.checkFailed": "Nie udało się sprawdzić folderów",
  "setup.storage.categories": "Kategorie",
  "setup.storage.categoriesLead":
    "Kategoria umieszcza ukończone pobrania we własnym folderze. Aplikacja dodająca pobrania wysyła własną kategorię, więc dodaj te, których używasz, na przykład tv i movies.",
  "setup.storage.noCategory": "Brak kategorii.",
  "setup.storage.category": "Kategoria",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Folder",
  "setup.apps.lead":
    "Inne narzędzia łączą się z Gonzo przez jego API. W takim narzędziu dodaj klienta pobierania z poniższymi wartościami. Ta strona sama zauważy pierwsze wywołanie.",
  "setup.apps.hostPort": "Host i port",
  "setup.apps.apiKey": "Klucz API",
  "setup.apps.showKey": "Pokaż klucz API",
  "setup.apps.connected": "Klient jest połączony",
  "setup.apps.connectedBody":
    "{client} wywołał API przy użyciu pełnego klucza API.",
  "setup.apps.waiting":
    "Oczekiwanie na pierwsze wywołanie API. Ta strona zauważy je sama.",
  "setup.done.ready":
    "Wszystko gotowe do pobierania. Wszystko to można później zmienić w Ustawieniach.",
  "setup.done.readyNamed":
    "{username}, wszystko gotowe do pobierania. Wszystko to można później zmienić w Ustawieniach.",
  "setup.done.stepDone": "Gotowe",
  "setup.done.stepSkipped": "Pominięto",
  "setup.done.stepNotDone": "Niewykonane",
  "setup.done.open": "Otwórz panel",
  "setup.account.exists": "Konto administratora istnieje",
  "setup.account.signedInAs": "Zalogowano jako {username}.",
  "setup.account.body":
    "Klucze zarządza się w Ustawieniach, w sekcji Użytkownicy.",
  "setup.title.account": "Twoje konto administratora",
  "setup.title.server": "Dodaj pierwszy serwer Usenet",
  "setup.title.storage": "Sprawdź foldery i dodaj kategorie",
  "setup.title.apps": "Połącz aplikację",
  "setup.title.done": "Wszystko gotowe",
  "setup.main.free": "Wolne: {size}",
  "setup.main.firstRun": "Pierwsze uruchomienie",
  "setup.main.heading": "Skonfiguruj Gonzo w około dwie minuty",
  "setup.main.intro":
    "Wybierz protokoły, których użyjesz, a Gonzo przeprowadzi cię przez każdy z nich. Jeśli masz konfigurację SABnzbd, serwery, klucze, kategorie i ścieżki wypełnią się same. Kolejki i historia nie są importowane.",
  "setup.main.stateFolder": "Folder stanu",
  "setup.main.step": "Krok {step} z {total}",
  "setup.main.skipSetup": "Pomiń konfigurację",
  "setup.main.loading": "Ładowanie konfiguracji…",
  "setup.pill.protocols": "Protokoły",
  "setup.apps.sab.title": "API SABnzbd",
  "setup.apps.sab.lead":
    "Do pobierań z Usenetu. Jako typ klienta pobierania wybierz SABnzbd i użyj swojego pełnego klucza API (znajdziesz go w panelu Dostęp do API w Ustawieniach).",
  "setup.apps.copy": "Kopiuj: {what}",
  "setup.apps.copied": "Skopiowano",
  "setup.apps.copyFailed": "Nie udało się skopiować",
  "setup.apps.qbit.title": "API qBittorrent",
  "setup.apps.qbit.lead":
    "Do torrentów. W drugim narzędziu wybierz qBittorrent jako typ klienta pobierania i wpisz te wartości.",
  "setup.apps.qbit.off": "API zgodne z qBittorrent jest wyłączone.",
  "setup.apps.qbit.open": "Włącz je w Integracjach",
  "setup.apps.qbit.password":
    "Hasło: klucz API (główny lub dla aplikacji) albo hasło ustawione w Integracjach. Przy kluczu nazwa użytkownika jest ignorowana.",
  "setup.title.protocols": "Wybierz, co będziesz pobierać",
  "setup.title.torrent": "Skonfiguruj BitTorrent",
  "setup.title.debrid": "Dodaj konto debrid",
  "setup.title.remote": "Dodaj źródło zdalne",
  "setup.title.web": "Skonfiguruj strony WWW",
  "setup.protocols.lead":
    "Wybierz każdy protokół, którego użyjesz. Każdy dostaje własny krok, a pozostałe nie przeszkadzają. Kolejny skonfigurujesz później na jego stronie.",
  "setup.protocols.legend": "Protokoły",
  "setup.protocols.none":
    "Wybierz co najmniej jeden protokół albo pomiń ten krok.",
  "setup.protocols.hint.nzb":
    "Pliki NZB pobierane od twojego dostawcy Usenetu.",
  "setup.protocols.hint.torrent":
    "Pliki torrent i linki magnet, opcjonalnie przez VPN lub proxy.",
  "setup.protocols.hint.debrid":
    "Usługa debrid pobiera dla ciebie torrenty i linki hostingów.",
  "setup.protocols.hint.remote": "Pliki na serwerach FTP, SFTP, WebDAV lub S3.",
  "setup.protocols.hint.http": "Linki do plików w sieci.",
  "setup.protocol.ready": "Ten krok jest gotowy",
  "setup.protocol.lead.torrent":
    "Wybierz, którędy wychodzi ruch torrentów. Bezpośrednio pokazuje twój adres innym uczestnikom; interfejs VPN lub proxy SOCKS5 go ukrywa. Indeksery i seedowanie są na stronie BitTorrent. Dalej zachowuje to, co tu widać.",
  "setup.protocol.lead.debrid":
    "Dodaj token API usługi debrid. Jest przechowywany jako sekret i możesz go przetestować przed dalszym krokiem.",
  "setup.protocol.lead.remote":
    "Dodaj lokalizację FTP, SFTP, WebDAV lub S3. Gonzo wyświetla jej pliki i je pobiera.",
  "setup.protocol.lead.web":
    "Pliki z sieci pobierają się bez konfiguracji. Dodaj stronę tylko wtedy, gdy wymaga ciasteczka logowania lub nagłówka, albo przejdź dalej.",
} satisfies Record<keyof typeof setup, string>;
