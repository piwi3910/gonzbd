import type { setup } from "../en/setup.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.server": "Serwer",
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
    "gonzbd sprawdza, czy może zapisywać w obu folderach i ile mają miejsca. Sprawdzenie niczego nie tworzy ani nie zapisuje.",
  "setup.storage.checkFailed": "Nie udało się sprawdzić folderów",
  "setup.storage.categories": "Kategorie",
  "setup.storage.categoriesLead":
    "Kategoria umieszcza ukończone pobrania we własnym folderze. Aplikacja dodająca pobrania wysyła własną kategorię, więc dodaj te, których używasz, na przykład tv i movies.",
  "setup.storage.noCategory": "Brak kategorii.",
  "setup.storage.category": "Kategoria",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Folder",
  "setup.apps.lead":
    "Inne narzędzia łączą się z gonzbd przez jego API. W takim narzędziu dodaj klienta pobierania z tym adresem i swoim pełnym kluczem API (znajdziesz go w panelu Dostęp do API w Ustawieniach). Jako typ klienta pobierania wybierz SABnzbd.",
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
  "setup.main.heading": "Skonfiguruj gonzbd w około dwie minuty",
  "setup.main.intro":
    "Jeśli masz konfigurację SABnzbd, większość pól wypełni się sama: serwery, klucze, kategorie i ścieżki. Kolejki i historia nie są importowane.",
  "setup.main.stateFolder": "Folder stanu",
  "setup.main.step": "Krok {step} z {total}",
  "setup.main.skipSetup": "Pomiń konfigurację",
  "setup.main.loading": "Ładowanie konfiguracji…",
} satisfies Record<keyof typeof setup, string>;
