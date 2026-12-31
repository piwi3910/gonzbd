import type { v2Settings } from "../en/v2Settings.ts";

// pl. Typed against the English keys: a key missing here fails tsc.
export const plV2Settings = {
  "settings.v2.sub.general":
    "Język, wygląd, wykrywanie duplikatów i zachowanie nowych pobrań",
  "settings.v2.sub.protocols":
    "Włącz lub wyłącz każdy protokół, ustaw limit prędkości i cele seedowania",
  "settings.v2.sub.storage":
    "Foldery, kategorie, reguły sortowania, folder obserwowany i to, co jest sprzątane",
  "settings.v2.sub.pp":
    "Co dzieje się z pobraniem po zakończeniu: naprawa, rozpakowanie i hasła",
  "settings.v2.sub.arr":
    "Połącz swoje aplikacje multimedialne przez API SABnzbd i qBittorrent",
  "settings.v2.sub.notify":
    "Gdzie Gonzo daje znać, co się stało: kanały, zdarzenia, alerty limitów, webhooki i powiadomienia push",
  "settings.v2.sub.plugins":
    "Instaluj wtyczki, sprawdzaj, co każda może, i decyduj, komu ufać",
  "settings.v2.sub.rss": "Kanały, które same dodają pobrania",
  "settings.v2.sub.users": "Konta, limity, klucze API i tokeny",
  "settings.v2.sub.network":
    "DNS, serwery proxy, certyfikaty, porty i punkty końcowe metryk",
  "settings.v2.sub.backup":
    "Twórz kopie zapasowe i przywracaj konfigurację albo przenieś ją z innego klienta",
  "settings.v2.sub.about": "Używana wersja i informacja, czy jest nowsza",
  "settings.v2.sub.plugin": "Ustawienia tej wtyczki",
  "settings.v2.unsaved.title": "Niezapisane zmiany",
  "settings.v2.unsaved.save": "Zapisz zmiany",
  "settings.v2.unsaved.discard": "Odrzuć zmiany",
  "settings.v2.unsaved.section": "Ta sekcja",
  "settings.v2.leave.title": "Wyjść bez zapisywania?",
  "settings.v2.leave.body": "W tych miejscach są niezapisane zmiany: {names}.",
  "settings.v2.leave.stay": "Zostań tutaj",
  "settings.v2.leave.leave": "Wyjdź bez zapisywania",
  "settings.v2.protocols.title": "Protokoły",
  "settings.v2.protocols.sub":
    "Wyłączony protokół nie przyjmuje nowych zadań, a jego zadania w kolejce czekają",
  "settings.v2.protocols.col.protocol": "Protokół",
  "settings.v2.protocols.col.limit": "Obecny limit prędkości",
  "settings.v2.protocols.col.state": "Stan",
  "settings.v2.protocols.use": "Używaj: {name}",
  "settings.v2.protocols.switchedOn": "Włączono: {name}",
  "settings.v2.protocols.switchedOff":
    "Wyłączono: {name}, jego zadania w kolejce są wstrzymane",
  "settings.v2.protocols.loadError": "Nie udało się wczytać protokołów",
  "settings.v2.orphans.title": "Pozostałe pliki",
  "settings.v2.orphans.sub": "Pliki, które nie należą do żadnego zadania",
  "settings.v2.orphans.find": "Znajdź pozostałości",
  "settings.v2.orphans.body":
    "Próbny przebieg wypisuje pliki w folderach niekompletnych i tymczasowych oraz w przerwanych folderach publikacji, które nie należą do żadnego zadania. Nic nie zostanie usunięte, dopóki tego nie zaznaczysz i nie potwierdzisz.",
} satisfies Record<keyof typeof v2Settings, string>;
