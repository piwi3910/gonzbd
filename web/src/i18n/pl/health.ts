import type { health } from "../en/health.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plHealth = {
  "shell.update.title": "Dostępna aktualizacja",
  "shell.update.reload": "Załaduj ponownie",
  "shell.update.body":
    "Nowa wersja Gonzo jest gotowa. Załaduj ponownie, aby jej użyć; pobieranie trwa dalej.",
  "settings.appSection.install.installed":
    "Gonzo jest zainstalowany na tym urządzeniu",
  "settings.appSection.install.ios":
    "Dotknij Udostępnij w Safari, a potem wybierz Dodaj do ekranu początkowego",
  "settings.appSection.install.prompt":
    "Dodaje Gonzo do aplikacji tego urządzenia, we własnym oknie",
  "settings.appSection.installButton": "Zainstaluj aplikację",
  "settings.appSection.install.started": "Gonzo jest instalowany",
  "settings.appSection.install.failed": "Nie udało się zainstalować aplikacji",
  "diagnostics.health.title": "Kondycja systemu",
  "diagnostics.health.sub":
    "Ustawienia, które są sprzeczne, ujawniają dane lub spowalniają pobieranie",
  "diagnostics.health.attention": "Do sprawdzenia: {count}",
  "diagnostics.health.ok": "Brak problemów",
  "diagnostics.health.checked": "Dysk i zegar sprawdzono {ago}",
  "diagnostics.health.recheck": "Sprawdź ponownie",
  "diagnostics.health.checking": "Sprawdzanie…",
  "diagnostics.health.findings.aria": "Ustalenia",
  "diagnostics.health.nothing": "Nic do naprawienia. Sprawdzono: {checks}.",
  "diagnostics.health.fine": "W porządku: {checks}.",
  "diagnostics.health.pending":
    "Kontrole dysku i zegara jeszcze się nie odbyły. Kończą się w ciągu kilku sekund od uruchomienia.",
  "diagnostics.health.badge":
    "{count, plural, one {# problem z kondycją} few {# problemy z kondycją} many {# problemów z kondycją} other {# problemu z kondycją}}",
  "diagnostics.health.badge.title":
    "Otwórz kontrole kondycji systemu w Diagnostyce",
  "diagnostics.health.severity.info": "Uwaga",
  "diagnostics.health.severity.warning": "Ostrzeżenie",
  "diagnostics.health.severity.error": "Błąd",
  "diagnostics.health.check.servers": "serwery",
  "diagnostics.health.check.servers_tls": "szyfrowanie serwerów",
  "diagnostics.health.check.servers_setup": "ustawienia serwerów",
  "diagnostics.health.check.folders_writable": "możliwość zapisu w folderach",
  "diagnostics.health.check.folders_distinct":
    "folder nie nakładają się na siebie",
  "diagnostics.health.check.disk_speed": "szybkość zapisu na dysk",
  "diagnostics.health.check.folders_filesystem":
    "jeden system plików do publikowania",
  "diagnostics.health.check.hardlinks_filesystem": "twarde dowiązania",
  "diagnostics.health.check.connections_for_line": "połączenia dla łącza",
  "diagnostics.health.check.clock": "zegar",
  "diagnostics.health.check.tls_verify": "sprawdzanie certyfikatów",
  "diagnostics.health.check.destinations_tls":
    "kontrole certyfikatów kopii zapasowych",
  "diagnostics.health.fix.servers": "Otwórz Serwery",
  "diagnostics.health.fix.storage": "Otwórz ustawienia pamięci",
  "diagnostics.health.fix.pp": "Otwórz ustawienia przetwarzania końcowego",
  "diagnostics.health.fix.backup": "Otwórz miejsca docelowe kopii zapasowych",
  "diagnostics.health.fix.general": "Otwórz ustawienia ogólne",
  "diagnostics.health.fix.network": "Otwórz ustawienia sieci",
  "diagnostics.health.fix.speed": "Uruchom test prędkości serwera",
  "diagnostics.health.folder.incomplete": "folder plików niekompletnych",
  "diagnostics.health.folder.complete": "folder plików ukończonych",
  "diagnostics.health.folder.temp": "folder tymczasowy",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} i {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# połączenie} few {# połączenia} many {# połączeń} other {# połączenia}}",
  "diagnostics.health.servers_none.title":
    "Nie skonfigurowano żadnych serwerów",
  "diagnostics.health.servers_none.detail":
    "Bez serwera newsów nic nie da się pobrać. Dodaj serwer swojego dostawcy Usenet.",
  "diagnostics.health.servers_all_off.title": "Żaden serwer nie jest włączony",
  "diagnostics.health.servers_all_off.detail":
    "Każdy serwer jest wyłączony lub nie ma połączeń, więc zadania z kolejki nie mogą się pobierać.",
  "diagnostics.health.servers_only_fallback.title":
    "Włączone są tylko serwery zapasowe",
  "diagnostics.health.servers_only_fallback.detail":
    "Serwery zapasowe są pytane tylko o artykuły, których nie mogły dostarczyć serwery główne. Włącz lub dodaj serwer główny.",
  "diagnostics.health.servers_no_tls.title": "Nie każdy serwer używa TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {łączy się} few {łączą się} many {łączą się} other {łączą się}} bez TLS, więc nazwa użytkownika, hasło i każdy artykuł przechodzą przez sieć bez szyfrowania. Włącz TLS i użyj portu TLS dostawcy, często 563.",
  "diagnostics.health.server_no_username.title":
    "Serwer nie ma nazwy użytkownika",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {nie ma} few {nie mają} many {nie mają} other {nie mają}} nazwy użytkownika. Większość dostawców ją wymaga; bez niej połączenie zwykle się nie uda.",
  "diagnostics.health.server_few_connections.title":
    "Serwer dopuszcza mało połączeń",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {dopuszcza} few {dopuszczają} many {dopuszczają} other {dopuszczają}} mniej niż {limit} połączeń. To właściwe przy małym limicie; przy większym zwiększ wartość, aby w pełni wykorzystać łącze. Pułap nie jest celem: Gonzo decyduje, ile użyć.",
  "diagnostics.health.server_low_retention.title": "Serwer ma niską retencję",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {ma ustawioną} few {mają ustawioną} many {mają ustawioną} other {mają ustawioną}} retencję krótszą niż {days} dni. Jeśli pomijanie nie jest włączone, wartość tylko porządkuje serwery, ale starsze posty są mniej prawdopodobne.",
  "diagnostics.health.backup_no_verify.title":
    "Miejsce docelowe kopii zapasowych nie weryfikuje certyfikatu",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {akceptuje} few {akceptują} many {akceptują} other {akceptują}} dowolny certyfikat, więc każdy na trasie mógłby odczytać lub podmienić wysyłane tam kopie zapasowe. Przypnij odcisk certyfikatu lub użyj certyfikatu zaufanego przez system, a potem włącz weryfikację ponownie.",
  "diagnostics.health.tls_verify_off.title":
    "Weryfikacja certyfikatów jest wyłączona",
  "diagnostics.health.tls_verify_off.detail":
    "Certyfikaty nie są weryfikowane dla {names} (Ustawienia, Sieć). Ktoś na trasie mógłby odczytać lub podmienić te wywołania. Przypnij certyfikat celu lub zainstaluj zaufany i włącz weryfikację ponownie.",
  "diagnostics.health.folders_overlap.title": "Foldery nakładają się",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: ten sam folder albo jeden leży w drugim. Czyszczenie jednego może wtedy dosięgnąć plików drugiego; daj każdemu własny folder.",
  "diagnostics.health.folder_unwritable.title":
    "Nie można zapisywać w folderze",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Zadania nie mogą tam pobierać ani publikować. Sprawdź, czy folder istnieje i czy użytkownik Gonzo może w nim zapisywać.",
  "diagnostics.health.folder_very_slow.title": "{folder}: bardzo wolny zapis",
  "diagnostics.health.folder_very_slow.detail":
    "Krótki zapis z synchronizacją do {path} przebiegł z szybkością {rate}. Pobierania nie da się zapisywać szybciej. Wskaż folder na dysku lokalnym lub SSD; zwykle winny jest udział sieciowy lub karta SD.",
  "diagnostics.health.folder_slow.title": "{folder}: wolny zapis",
  "diagnostics.health.folder_slow.detail":
    "Krótki zapis z synchronizacją do {path} przebiegł z szybkością {rate}. Jeśli pobierania pozostają poniżej prędkości łącza, uruchom test dysku na stronie Diagnostyka.",
  "diagnostics.health.folder_slow.detailLine":
    "Krótki zapis z synchronizacją do {path} przebiegł z szybkością {rate}, a zmierzona prędkość łącza to {line}. Jeśli pobierania pozostają poniżej prędkości łącza, uruchom test dysku na stronie Diagnostyka.",
  "diagnostics.health.folders_split_filesystem.title":
    "Foldery niekompletnych i ukończonych są na różnych systemach plików",
  "diagnostics.health.folders_split_filesystem.detail":
    "Ukończonych zadań nie można przenieść na miejsce przez zmianę nazwy. Gonzo kopiuje je, sprawdza kopię i dopiero publikuje, co zajmuje więcej czasu i około jednego dodatkowego zadania wolnego miejsca. Umieść oba foldery w jednym systemie plików, aby publikować przez zmianę nazwy.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Twarde dowiązania są włączone, ale foldery są na różnych systemach plików",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Tworzenie twardych dowiązań do zweryfikowanych plików w folderze wyjściowym wymaga obu folderów w jednym systemie plików, więc to ustawienie tu nic nie robi ({error}). Umieść foldery w jednym systemie plików lub wyłącz twarde dowiązania.",
  "diagnostics.health.connections_too_few.title":
    "Za mało połączeń jak na prędkość łącza",
  "diagnostics.health.connections_too_few.detail":
    "Zmierzona prędkość łącza to {line}. Przy dozwolonych połączeniach ({total}) i {basis} potrzeba ich około {need}, aby ją wypełnić. Zwiększ limit, jeśli dostawca daje więcej, albo pogódź się z pobieraniem poniżej prędkości łącza.",
  "diagnostics.health.connections_too_few.assumed":
    "założeniu, że jedno połączenie przenosi około {rate} (to założenie; test prędkości serwera to zmierzy)",
  "diagnostics.health.connections_too_few.measured":
    "pomiarze, w którym test serwera dał około {rate} na połączenie",
  "diagnostics.health.clock_unknown.title": "Nie udało się porównać zegara",
  "diagnostics.health.clock_unknown.detail":
    "Żaden serwer ani adres internetowy nie odpowiedział swoim czasem ({error}), więc zegara nie sprawdzono.",
  "diagnostics.health.clock_off.title": "Zegar jest przestawiony",
  "diagnostics.health.clock_far_off.title": "Zegar jest bardzo przestawiony",
  "diagnostics.health.clock.detailAhead":
    "Zegar tej maszyny jest przyspieszony o {offset} względem {source}. Zależą od niego certyfikaty, harmonogramy i daty elementów RSS; skonfiguruj synchronizację czasu (NTP) na hoście.",
  "diagnostics.health.clock.detailBehind":
    "Zegar tej maszyny jest opóźniony o {offset} względem {source}. Zależą od niego certyfikaty, harmonogramy i daty elementów RSS; skonfiguruj synchronizację czasu (NTP) na hoście.",
  "diagnostics.speed.title": "Testy prędkości",
  "diagnostics.speed.sub":
    "Mierz serwer, dyski i sieć na żądanie. Jednocześnie działa jeden test, każdy jest ograniczony czasem i bajtami i każdy można anulować.",
  "diagnostics.speed.running": "W toku",
  "diagnostics.speed.idle": "Bezczynny",
  "diagnostics.speed.cancel": "Anuluj test",
  "diagnostics.speed.pause": "Wstrzymaj pobieranie na czas testu",
  "diagnostics.speed.pause.hint":
    "Pobieranie wznawia się po jego zakończeniu. Przy wyłączonej opcji nic nie jest wstrzymywane, a wyniki obejmują to, czego używają trwające pobierania.",
  "diagnostics.speed.running.server": "Pobieranie artykułów z serwera…",
  "diagnostics.speed.running.disk": "Zapis do folderów…",
  "diagnostics.speed.running.network": "Pobieranie pliku testowego…",
  "diagnostics.speed.running.serverPaused":
    "Pobieranie artykułów z serwera (pobieranie wstrzymane)…",
  "diagnostics.speed.running.diskPaused":
    "Zapis do folderów (pobieranie wstrzymane)…",
  "diagnostics.speed.running.networkPaused":
    "Pobieranie pliku testowego (pobieranie wstrzymane)…",
  "diagnostics.speed.server.title": "Serwer newsów",
  "diagnostics.speed.server.note":
    "Łączy się jak test połączenia, a potem pobiera do 40 artykułów ostatniego zadania przez maksymalnie 4 połączenia, przez najwyżej 10 sekund.",
  "diagnostics.speed.server.pick": "Serwer",
  "diagnostics.speed.server.off": "{name} (wył.)",
  "diagnostics.speed.server.test": "Testuj serwer",
  "diagnostics.speed.disk.title": "Dyski",
  "diagnostics.speed.disk.note":
    "Zapisuje i synchronizuje do 32 MB w pliku tymczasowym w folderze niekompletnych i ukończonych, a potem go usuwa.",
  "diagnostics.speed.disk.test": "Testuj dyski",
  "diagnostics.speed.network.title": "Sieć",
  "diagnostics.speed.network.note":
    "Pobiera publiczny plik testowy przez wychodzące proxy, najwyżej 64 MB. Pozostaw adres pusty, aby pominąć ten test.",
  "diagnostics.speed.network.url": "Adres pliku testowego",
  "diagnostics.speed.network.url.none":
    "Nie ustawiono adresu: test sieci zostanie pominięty.",
  "diagnostics.speed.network.test": "Testuj sieć",
  "diagnostics.speed.network.skipped":
    "Nie ustawiono adresu pliku testowego, więc test sieci pominięto. Wpisz adres pliku do pobrania lub pomiń test.",
  "diagnostics.speed.state.done": "Gotowe",
  "diagnostics.speed.state.failed": "Niepowodzenie",
  "diagnostics.speed.state.cancelled": "Anulowano",
  "diagnostics.speed.state.skipped": "Pominięto",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, pobieranie było wstrzymane",
  "diagnostics.speed.kv.download": "Pobieranie",
  "diagnostics.speed.kv.perConnection": "Na połączenie ({count})",
  "diagnostics.speed.kv.articles": "Artykuły",
  "diagnostics.speed.kv.articlesValue": "{articles} w {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} w {seconds}, {size}, brakuje {missing}",
  "diagnostics.speed.kv.connect": "Połączenie i logowanie",
  "diagnostics.speed.kv.write": "Zapis, {folder}",
  "diagnostics.speed.kv.writeError": "nie można zapisać: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, synchronizacja {ms} ms",
  "diagnostics.speed.kv.firstByte": "Pierwszy bajt",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, przez {proxy}",
  "diagnostics.speed.kv.transferred": "Przesłano",
  "diagnostics.speed.kv.transferredValue": "{size} w {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} w {seconds} (zatrzymano na limicie)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Pobieranie adresu…",
  "diagnostics.speed.running.httpPaused":
    "Pobieranie adresu (pobieranie wstrzymane)…",
  "diagnostics.speed.running.remote": "Odczyt ze źródła zdalnego…",
  "diagnostics.speed.running.remotePaused":
    "Odczyt ze źródła zdalnego (pobieranie wstrzymane)…",
  "diagnostics.speed.http.title": "Adres internetowy",
  "diagnostics.speed.http.note":
    "Pobiera wpisany adres tak jak pobieranie z sieci: przez jego proxy, reguły adresów i zapisane dane logowania. Odczytuje najwyżej 64 MB w 15 sekund, niczego nie zapisuje i nie jest wliczane do statystyk. Żaden adres nie jest wybierany za Ciebie.",
  "diagnostics.speed.http.url": "Adres do pobrania",
  "diagnostics.speed.http.test": "Testuj adres",
  "diagnostics.speed.remote.title": "Źródło zdalne",
  "diagnostics.speed.remote.note":
    "Odczytuje największy plik w folderze źródła, najwyżej 64 MB w 15 sekund, używając jednego z transferów źródła. Niczego nie zapisuje i nie wlicza do statystyk.",
  "diagnostics.speed.remote.none":
    "Nie skonfigurowano żadnego źródła zdalnego.",
  "diagnostics.speed.remote.pick": "Źródło zdalne",
  "diagnostics.speed.remote.test": "Testuj źródło",
  "diagnostics.speed.unsupported":
    "Usługi debrid i BitTorrent nie mają testu prędkości: rzetelny wynik wymaga pliku lub roju wybranego przez Ciebie.",
  "diagnostics.speed.kv.target": "Testowano",
  "diagnostics.speed.note.no_articles":
    "Brak artykułów do pobrania; zmierzono tylko połączenie.",
  "diagnostics.speed.note.no_job":
    "W historii nie ma jeszcze zadania z artykułami, więc zmierzono tylko połączenie. Dodaj zadanie i uruchom test ponownie.",
  "diagnostics.speed.code.not_supported":
    "Dla {protocol} nie ma testu prędkości.",
  "diagnostics.speed.code.target_required": "Wybierz, co testować.",
  "diagnostics.speed.code.target_invalid":
    "Adres musi być adresem http lub https.",
  "diagnostics.speed.code.no_such_target":
    "Ten serwer lub źródło już nie istnieje.",
  "diagnostics.speed.code.invalid": "Nie można wykonać tego żądania.",
  "diagnostics.speed.code.busy":
    "Test prędkości już trwa. Poczekaj na jego koniec lub go anuluj.",
  "diagnostics.speed.code.slots_busy":
    "Pobieranie zajmuje wszystkie połączenia dozwolone dla tego protokołu, więc test się nie uruchomił. Spróbuj ponownie po ich zakończeniu.",
  "diagnostics.speed.code.unavailable": "Ten test jest niedostępny.",
  "diagnostics.speed.code.connect_failed": "Nie udało się połączyć: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Nie udało się pobrać żadnego artykułu: {reason}.",
  "diagnostics.speed.code.fetch_failed":
    "Pobieranie się nie powiodło: {reason}.",
  "diagnostics.speed.code.http_status": "Serwer odpowiedział kodem {status}.",
  "diagnostics.speed.code.empty": "Nic nie zostało odebrane.",
  "diagnostics.speed.code.no_file":
    "Źródło zdalne nie zawiera pliku do odczytu.",
  "diagnostics.speed.code.failed": "Test się nie powiódł.",
  "diagnostics.speed.reason.timeout": "upłynął limit czasu połączenia",
  "diagnostics.speed.reason.dns_failed": "nie znaleziono nazwy hosta",
  "diagnostics.speed.reason.connection_refused": "połączenie zostało odrzucone",
  "diagnostics.speed.reason.tls_failed":
    "połączenie szyfrowane nie powiodło się",
  "diagnostics.speed.reason.connection_lost": "połączenie zostało zerwane",
  "diagnostics.speed.reason.auth_failed": "logowanie zostało odrzucone",
  "diagnostics.speed.reason.blocked_address":
    "adresy prywatne są zablokowane (zob. ustawienia pobierania z sieci)",
  "diagnostics.speed.reason.articles_missing":
    "serwer nie ma już tych artykułów",
  "diagnostics.speed.reason.failed": "wystąpił błąd",
} satisfies Record<keyof typeof health, string>;
