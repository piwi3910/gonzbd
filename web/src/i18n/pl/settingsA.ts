import type { settingsA } from "../en/settingsA.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plSettingsA = {
  "settings.general.title": "Ogólne",
  "settings.general.description":
    "Jak ta instalacja się nazywa i jak określa czas",
  "settings.general.what": "ustawienia ogólne",
  "settings.general.save": "Zapisz ustawienia ogólne",
  "settings.general.saved": "Zapisano ustawienia ogólne",
  "settings.general.baseUrlRestart":
    "Bazowy adres URL zacznie obowiązywać po ponownym uruchomieniu Gonzo",
  "settings.general.restartTitle":
    "Uruchom ponownie Gonzo, aby zastosować bazowy adres URL",
  "settings.general.restartBody":
    "Gonzo działa teraz pod {running}; zapisany bazowy adres URL to {saved}.",
  "settings.general.instanceName": "Nazwa instancji",
  "settings.general.instanceName.hint":
    "Pokazywana w tytule karty przeglądarki",
  "settings.general.timeZone": "Strefa czasowa",
  "settings.general.timeZone.hint":
    "Strefa czasowa harmonogramu: używają jej też reguły harmonogramu, urlopy i nocna kopia zapasowa. Obowiązuje od razu",
  "settings.general.timeZone.now": "Aktualny czas w tej strefie czasowej",
  "settings.general.useHost": "Użyj strefy czasowej hosta kontenera",
  "settings.general.useHost.hint":
    "Podążaj za strefą hosta lub kontenera (zmienna TZ, w przeciwnym razie /etc/localtime) zamiast wybierać ją ręcznie. Teraz to {zone}",
  "settings.general.startPaused": "Rozpoczynaj nowe pobierania w pauzie",
  "settings.general.startPaused.hint":
    "Pobierania dodane z aplikacji webowej, rozszerzenia przeglądarki lub natywnego API czekają w kolejce, aż je wznowisz, chyba że żądanie stanowi inaczej. Pobierania dodane przez API zgodne z SABnzbd i qBittorrent, kanały RSS i obserwowany folder nadal startują od razu",
  "settings.general.allowUnsignedPlugins": "Zezwalaj na niepodpisane wtyczki",
  "settings.general.allowUnsignedPlugins.hint":
    "Wyłączone: wtyczkę można zainstalować lub zaktualizować tylko z pakietu podpisanego zaufanym kluczem. Już zainstalowane wtyczki nadal działają",
  "settings.general.baseUrl": "Bazowy adres URL",
  "settings.general.baseUrl.provisioned":
    "Ustawiony przez GONZO_BASE_URL lub plik konfiguracji; zmień go tam",
  "settings.general.baseUrl.hint":
    "Ścieżka, pod którą działa Gonzo, na przykład /gonzo. Puste oznacza katalog główny. Obowiązuje po ponownym uruchomieniu",
  "settings.general.speedUnits": "Jednostki prędkości",
  "settings.general.speedUnits.hint":
    "Każda prędkość jest pokazywana i wpisywana w bajtach (KiB/s, MiB/s, GiB/s) lub w bitach (Kbit/s, Mbit/s, Gbit/s), w zależności od tego, w czym sprzedawane jest Twoje łącze. 1 Mbit/s to 1 000 000 bitów na sekundę. Twój własny wybór, zapisywany od razu po wybraniu",
  "settings.general.speedUnits.bytes": "Bajty (MiB/s)",
  "settings.general.speedUnits.bits": "Bity (Mbit/s)",
  "settings.general.speedUnits.saved": "Zapisano jednostki prędkości",
  "settings.general.language": "Język",
  "settings.general.language.hint":
    "Język interfejsu. Automatyczny podąża za przeglądarką. Twój własny wybór, zapisywany od razu po wybraniu. Komunikaty zapisywane przez serwer, takie jak szczegółowy powód niepowodzenia zadania, pozostają po angielsku",
  "settings.general.language.auto": "Automatycznie (przeglądarka)",
  "settings.general.language.saved": "Zapisano język",
  "settings.panes.general": "Ogólne",
  "settings.panes.downloads": "Pobieranie",
  "settings.panes.storage": "Pamięć i kategorie",
  "settings.panes.pp": "Przetwarzanie końcowe",
  "settings.panes.integrations": "Dostęp do API",
  "settings.panes.notifications": "Powiadomienia",
  "settings.panes.webhooks": "Integracje zewnętrzne",
  "settings.panes.app": "Aplikacja na telefon i komputer",
  "settings.panes.metrics": "Metryki",
  "settings.panes.watch": "Obserwowany folder",
  "settings.panes.rss": "Kanały RSS",
  "settings.panes.users": "Użytkownicy",
  "settings.panes.network": "Sieć i proxy",
  "settings.panes.backup": "Kopia zapasowa i import",
  "settings.panes.appearance": "Wygląd",
  "settings.panes.about": "Informacje i aktualizacje",
  "settings.panes.settings": "Ustawienia",
  "settings.panes.group.core": "Podstawowe",
  "settings.panes.group.connect": "Połączenia",
  "settings.panes.group.security": "Bezpieczeństwo",
  "settings.panes.group.system": "System",
  "settings.common.loadingWhat": "Ładowanie: {what}",
  "settings.common.couldNotLoad": "Nie udało się załadować: {what}",
  "settings.common.notAvailableYet": "{title} nie jest jeszcze dostępne",
  "settings.aboutPane.checkOff": "Sprawdzanie jest wyłączone",
  "settings.aboutPane.notChecked": "Jeszcze nie sprawdzono",
  "settings.aboutPane.firstCheck": "Pierwsze sprawdzenie nastąpi wkrótce",
  "settings.aboutPane.available": "Dostępna jest wersja {latest}",
  "settings.aboutPane.upToDate": "Masz aktualną wersję ({version})",
  "settings.aboutPane.noInfo": "Brak jeszcze informacji o wydaniach",
  "settings.aboutPane.releaseNotes": "Informacje o wydaniu",
  "settings.aboutPane.lastChecked": "Ostatnio sprawdzono {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Ostatnio sprawdzono {when}; nie udało się połączyć z serwerem wydań",
  "settings.aboutPane.what": "szczegóły wersji",
  "settings.aboutPane.checkOn": "Włączono sprawdzanie aktualizacji",
  "settings.aboutPane.checkTurnedOff": "Wyłączono sprawdzanie aktualizacji",
  "settings.aboutPane.alertTitle": "Dostępny jest Gonzo {latest}",
  "settings.aboutPane.alertBody": "Używasz wersji {version}.",
  "settings.aboutPane.backUpNow": "Utwórz kopię teraz",
  "settings.aboutPane.backUpPassphrase": "Kopia z hasłem szyfrującym",
  "settings.aboutPane.installsNothing":
    "Gonzo niczego sam nie instaluje. Najpierw utwórz kopię zapasową, a potem samodzielnie wdróż nowy obraz.",
  "settings.aboutPane.version.title": "Wersja",
  "settings.aboutPane.version.description": "Aktualnie działająca kompilacja",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Data kompilacji",
  "settings.aboutPane.goVersion": "Wersja Go",
  "settings.aboutPane.platform": "Platforma",
  "settings.aboutPane.data.title": "Źródła danych",
  "settings.aboutPane.data.description":
    "Dane dołączone do Gonzo wraz z uznaniem autorstwa, którego wymaga ich licencja.",
  "settings.aboutPane.geoCredit": "Geolokalizacja IP przez {source}",
  "settings.aboutPane.geo": "IP na kraj",
  "settings.aboutPane.geo.hint":
    "Przypisuje peery torrentów do kraju bez pytania zewnętrznej usługi. Licencja CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Baza z {month}",
  "settings.aboutPane.geoMissing": "Brak w tej wersji",
  "settings.aboutPane.updates.title": "Aktualizacje",
  "settings.aboutPane.updates.description":
    "Dowiedz się, kiedy zostanie opublikowane nowe wydanie",
  "settings.aboutPane.check": "Sprawdzaj nowe wydania",
  "settings.aboutPane.check.hint":
    "Domyślnie wyłączone. Po włączeniu Gonzo raz dziennie pyta wydania projektu na GitHubie, przez wychodzące proxy, jeśli jest ustawione. Żądanie zawiera tylko gonzo/<version>; nic o Tobie ani o tej instalacji. Włącz zdarzenie Dostępna aktualizacja w Powiadomieniach, aby dostawać informacje",
  "settings.aboutPane.latest": "Najnowsze wydanie",
  "settings.appearancePane.theme.system": "Systemowy",
  "settings.appearancePane.theme.light": "Jasny",
  "settings.appearancePane.theme.dark": "Ciemny",
  "settings.appearancePane.density.comfortable": "Wygodna",
  "settings.appearancePane.density.compact": "Zwarta",
  "settings.appearancePane.saved": "Zapisano wygląd",
  "settings.appearancePane.title": "Wygląd",
  "settings.appearancePane.description":
    "Jak Gonzo wygląda dla Ciebie. Każdy użytkownik ma własny",
  "settings.appearancePane.save": "Zapisz wygląd",
  "settings.appearancePane.footerNote": "Zapisane na Twoim koncie",
  "settings.appearancePane.theme": "Motyw",
  "settings.appearancePane.theme.hint":
    "Systemowy podąża za ustawieniem jasnego lub ciemnego motywu tego urządzenia",
  "settings.appearancePane.density": "Gęstość",
  "settings.appearancePane.density.hint":
    "Zwarta mieści więcej wierszy na ekranie",
  "settings.appearancePane.showResources":
    "Pokazuj CPU i pamięć na górnym pasku",
  "settings.appearancePane.showResources.hint":
    "Obok prędkości pobierania, na szerokich ekranach; otwiera Diagnostykę",
  "settings.appearancePane.showTorrentFiles":
    "Wybieraj pliki przy dodawaniu torrenta",
  "settings.appearancePane.showTorrentFiles.hint":
    "Okno Dodaj pobieranie pokazuje pliki torrenta lub linku magnet, gdy tylko nadejdą jego metadane. Po wyłączeniu dodawane są wszystkie pliki z wyjątkiem tych, które pomijają reguły niechcianych rozszerzeń, tak jak przy dodawaniu przez API.",
  "settings.appSection.qrTooLong": "Adres jest za długi na kod QR.",
  "settings.appSection.loadFailed": "Nie udało się załadować ustawień push",
  "settings.appSection.pushOn": "Push jest włączony na tym urządzeniu",
  "settings.appSection.pushOnBody":
    "Urządzenie {device} będzie dostawać powiadomienia.",
  "settings.appSection.pushOff": "Push jest wyłączony na tym urządzeniu",
  "settings.appSection.turnOnFailed": "Nie udało się włączyć push",
  "settings.appSection.turnOffFailed": "Nie udało się wyłączyć push",
  "settings.appSection.testSent":
    "Test wysłano na {count, plural, one {# urządzenie} few {# urządzenia} many {# urządzeń} other {# urządzenia}}",
  "settings.appSection.testPartial": "Test dotarł do {sent} z {total} urządzeń",
  "settings.appSection.testPartialBody":
    "Urządzenie, które pozostaje nieosiągalne, zostaje usunięte, gdy jego usługa push zgłosi wygaśnięcie.",
  "settings.appSection.testFailed": "Testowy push nie powiódł się",
  "settings.appSection.removed": "Usunięto: {device}",
  "settings.appSection.removeFailed": "Nie udało się usunąć: {device}",
  "settings.appSection.quietSaved": "Zapisano godziny ciszy",
  "settings.appSection.quietOff": "Wyłączono godziny ciszy",
  "settings.appSection.noDevice":
    "Żadne urządzenie nie jest zasubskrybowane. Włącz push, aby dostawać tu powiadomienia.",
  "settings.appSection.devicesSubscribed":
    "Zasubskrybowano {count, plural, one {# urządzenie} few {# urządzenia} many {# urządzeń} other {# urządzenia}} · {names}",
  "settings.appSection.title": "Aplikacja na telefon i komputer",
  "settings.appSection.description":
    "Zainstaluj Gonzo z przeglądarki; bez sklepu z aplikacjami",
  "settings.appSection.install": "Zainstaluj jako aplikację",
  "settings.appSection.install.hint":
    "Otwórz tę stronę na telefonie i wybierz Dodaj do ekranu początkowego",
  "settings.appSection.showQr": "Pokaż kod QR",
  "settings.appSection.push": "Powiadomienia push",
  "settings.appSection.sendTest": "Wyślij test",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Godziny ciszy",
  "settings.appSection.quiet.hint":
    "Bez push między tymi godzinami, z wyjątkiem niepowodzeń",
  "settings.appSection.thisDevice": "{device} (to urządzenie)",
  "settings.appSection.lastPush": "ostatni push {time}",
  "settings.appSection.lastPushFailed": "ostatni push nie powiódł się: {error}",
  "settings.appSection.noAnswer": "brak odpowiedzi",
  "settings.appSection.noPushYet": "nie wysłano jeszcze push",
  "settings.appSection.removeDevice": "Usuń: {device}",
  "settings.appSection.qr.description":
    "Zeskanuj to aparatem telefonu, a następnie wybierz Dodaj do ekranu początkowego.",
  "settings.appSection.qr.aria": "Kod QR dla {address}",
  "settings.appSection.notHttps":
    "Ten adres nie jest HTTPS, więc telefon zainstaluje go jako zakładkę i nie może odbierać push. Otwórz Gonzo przez HTTPS, aby uzyskać pełną aplikację.",
  "settings.backupKeyCard.copied": "Skopiowano klucz kopii zapasowej",
  "settings.backupKeyCard.couldNotCopy": "Nie udało się skopiować",
  "settings.backupKeyCard.couldNotShow":
    "Nie udało się wyświetlić klucza kopii zapasowej",
  "settings.backupKeyCard.copyByHand": "Zaznacz klucz i skopiuj go ręcznie.",
  "settings.backupKeyCard.title": "Klucz kopii zapasowej",
  "settings.backupKeyCard.keyId": "ID klucza {id}",
  "settings.backupKeyCard.download": "Pobierz",
  "settings.backupKeyCard.keepCopy": "Zachowaj kopię w innym miejscu",
  "settings.backupKeyCard.keepCopy.body":
    "Przechowuj ten klucz poza tym serwerem, na przykład w menedżerze haseł. Bez niego kopii zapasowych zaszyfrowanych tym kluczem nie da się przywrócić na innej maszynie ani po utracie folderu stanu.",
  "settings.backupKeyCard.sub":
    "Każda kopia zapasowa zawiera sekrety, zaszyfrowane kluczem kopii zapasowej tej instancji",
  "settings.backupKeyCard.showButton": "Pokaż klucz kopii zapasowej",
  "settings.backupKeyCard.keyIdNote": "ID klucza",
  "settings.backupKeyCard.note":
    "Zachowaj kopię klucza w miejscu innym niż ten serwer. Bez niego sekretów z kopii zapasowej nie da się przywrócić na innej maszynie ani po utracie folderu stanu. Kopia zaszyfrowana hasłem wymaga zamiast tego tego hasła.",
  "settings.backup.kind.manual": "Ręczna",
  "settings.backup.kind.nightly": "Nocna",
  "settings.backup.kind.before_upgrade": "Przed aktualizacją",
  "settings.backup.kind.before_import": "Przed importem",
  "settings.backup.kind.before_restore": "Przed przywróceniem",
  "settings.backup.today": "Dziś {time}",
  "settings.backup.yesterday": "Wczoraj {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} i jeszcze {count}",
  "settings.backup.cmp.counts": "W kopii: {backup} · teraz: {now}",
  "settings.backup.cmp.wouldBeRemoved": "Zostaną usunięte: {names}",
  "settings.backup.cmp.wouldComeBack": "Wrócą: {names}",
  "settings.backup.cmp.keysChanged":
    "W kopii: {backup} · teraz: {now}: zmieni się {changed}",
  "settings.backup.cmp.catsChanged":
    "W kopii: {backup} · teraz: {now}, zmieniono {changed}",
  "settings.backup.cmp.history": "Wiersze w kopii: {backup} · teraz: {now}",
  "settings.backup.cmp.servers": "Serwery",
  "settings.backup.cmp.categories": "Kategorie",
  "settings.backup.cmp.apiKeys": "Klucze API",
  "settings.backup.cmp.historyLabel": "Historia",
  "settings.backupPane.step.check": "Sprawdź plik",
  "settings.backupPane.step.compare": "Porównaj",
  "settings.backupPane.step.restore": "Przywróć",
  "settings.backupPane.step.recheck": "Sprawdź kolejkę ponownie",
  "settings.backupPane.passphrase.tooShort": "Użyj co najmniej {min} znaków.",
  "settings.backupPane.passphrase.mismatch":
    "Obie frazy hasła nie są takie same.",
  "settings.backupPane.passphrase.title": "Zaszyfruj frazą hasła",
  "settings.backupPane.passphrase.confirm": "Utwórz kopię z frazą hasła",
  "settings.backupPane.passphrase.note":
    "Hasła serwerów i klucze API w tej kopii są szyfrowane kluczem utworzonym z tej frazy hasła, zamiast klucza kopii zapasowej tej instancji, aby kopię można było przywrócić na innej maszynie. Gonzo jej nie przechowuje: bez niej tych sekretów nie da się odzyskać. Reszta kopii nie jest szyfrowana.",
  "settings.backupPane.passphrase": "Fraza hasła",
  "settings.backupPane.passphrase.repeat": "Powtórz frazę hasła",
  "settings.backupPane.made": "Utworzono kopię zapasową",
  "settings.backupPane.madeSealed":
    "{name} (sekrety zaszyfrowane Twoją frazą hasła)",
  "settings.backupPane.failed": "Kopia zapasowa nie powiodła się",
  "settings.backupPane.couldNotDownload": "Nie udało się pobrać",
  "settings.backupPane.deleted": "Usunięto kopię zapasową",
  "settings.backupPane.couldNotDelete": "Nie udało się usunąć",
  "settings.backupPane.restored": "Przywrócono kopię zapasową",
  "settings.backupPane.title": "Kopie zapasowe",
  "settings.backupPane.sub":
    "Ustawienia, serwery, klucze, kategorie, harmonogramy i historia, z sekretami zaszyfrowanymi kluczem kopii zapasowej tej instancji. Nigdy same pobrane pliki.",
  "settings.backupPane.sealInstead": "Zaszyfruj zamiast tego frazą hasła",
  "settings.backupPane.backUpNow": "Utwórz kopię teraz",
  "settings.backupPane.what": "kopie zapasowe",
  "settings.backupPane.empty":
    "Brak kopii zapasowych. Utwórz kopię teraz, aby zrobić pierwszą.",
  "settings.backupPane.newestFirst": "Kopie zapasowe, od najnowszych",
  "settings.backupPane.col.file": "Plik",
  "settings.backupPane.col.made": "Utworzono",
  "settings.backupPane.col.size": "Rozmiar",
  "settings.backupPane.col.kind": "Rodzaj",
  "settings.backupPane.col.actions": "Akcje",
  "settings.backupPane.downloadFile": "Pobierz: {name}",
  "settings.backupPane.restoreFile": "Przywróć: {name}",
  "settings.backupPane.deleteFile": "Usuń: {name}",
  "settings.backupPane.restoreTitle": "Przywrócić {name}?",
  "settings.backupPane.restoreMeta": "Utworzono {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Przywróć",
  "settings.backupPane.checking": "Sprawdzanie pliku…",
  "settings.backupPane.cannotRestore":
    "Tej kopii zapasowej nie można przywrócić",
  "settings.backupPane.pauseTitle":
    "Pobieranie jest wstrzymywane na czas przywracania",
  "settings.backupPane.pauseBody":
    "Około {seconds} s. Zadania będące teraz w kolejce są zachowywane i sprawdzane ponownie; pliki na dysku nie są ruszane. Najpierw tworzona jest kopia bieżącego stanu.",
  "settings.backupPane.plainTitle": "Ta kopia zapasowa zawiera sekrety",
  "settings.backupPane.plainBody":
    "Hasła serwerów i klucze API są w pliku jako zwykły tekst, bez szyfrowania. Utworzył ją starszy Gonzo. Przywrócenie zastępuje te obecnie używane.",
  "settings.backupPane.secretsBackTitle": "Sekrety też wracają",
  "settings.backupPane.secretsBackBody":
    "Są zaszyfrowane kluczem kopii zapasowej tej instancji, więc hasła serwerów i klucze API są przywracane bez pytania.",
  "settings.backupPane.keyForSecrets": "Klucz kopii zapasowej dla sekretów",
  "settings.backupPane.keyForSecrets.placeholder":
    "Wklej klucz kopii zapasowej lub pozostaw puste, aby przywrócić wszystko poza sekretami",
  "settings.backupPane.passForSecrets": "Fraza hasła dla sekretów",
  "settings.backupPane.passForSecrets.placeholder":
    "Pozostaw puste, aby przywrócić wszystko poza sekretami",
  "settings.backupPane.restoring":
    "Przywracanie. Pobieranie jest wstrzymane do jego zakończenia.",
  "settings.backupPane.doneTitle": "Przywrócono",
  "settings.backupPane.doneBody":
    "Kopia zapasowa poprzedniego stanu to {previous}. Ponownie sprawdzono {count, plural, one {# zadanie z kolejki} few {# zadania z kolejki} many {# zadań z kolejki} other {# zadania z kolejki}}{pause, select, paused {; pobieranie pozostaje wstrzymane, tak jak było.} resumed {; pobieranie wznowiono.} other {.}}{secrets, select, restored { Hasła serwerów i klucze API przywrócono z kopii zapasowej.} kept { Hasła serwerów i klucze API używane wcześniej zachowano.} other {}}",
  "settings.backupPane.keptWord": "zachowana",
  "settings.backupPane.deleteTitle": "Usunąć {name}?",
  "settings.backupPane.deleteButton": "Usuń kopię zapasową",
  "settings.backupPane.deleteBody":
    "Archiwum zostanie usunięte z tego serwera. Pobrane pliki nie są dotknięte.",
  "settings.backupPane.auto.what": "ustawienia automatycznych kopii zapasowych",
  "settings.backupPane.auto.timeError":
    "Użyj formatu 24-godzinnego GG:MM, na przykład 12:00.",
  "settings.backupPane.auto.daysError":
    "Wpisz całkowitą liczbę dni, 1 lub więcej.",
  "settings.backupPane.auto.folderError":
    "Użyj ścieżki bezwzględnej, zaczynającej się od /.",
  "settings.backupPane.auto.saved": "Zapisano automatyczne kopie zapasowe",
  "settings.backupPane.auto.title": "Automatyczne kopie zapasowe",
  "settings.backupPane.auto.saveAria": "Zapisz automatyczne kopie zapasowe",
  "settings.backupPane.auto.nightly": "Co noc o",
  "settings.backupPane.auto.nightly.hint":
    "Pozostaw puste, aby nie tworzyć nocnej kopii. Tworzona jest też przed każdym importem i przywróceniem",
  "settings.backupPane.auto.timeAria": "Godzina kopii zapasowej",
  "settings.backupPane.auto.keep": "Przechowuj przez",
  "settings.backupPane.auto.keep.hint":
    "Liczba dni przechowywania nocnej kopii; ręczne kopie zostają, dopóki ich nie usuniesz",
  "settings.backupPane.auto.daysAria": "Dni przechowywania",
  "settings.backupPane.auto.folder": "Folder",
  "settings.backupPane.auto.folder.hint":
    "Na woluminie stanu, chyba że wybierzesz inny",
  "settings.backupPane.auto.folderAria": "Folder kopii zapasowych",
  "settings.backupPane.import.none": "Brak importu.",
  "settings.backupPane.import.rolledBack": "wycofano",
  "settings.backupPane.import.rollbackKept": "zachowano kopię do wycofania",
  "settings.backupPane.import.noRollback": "nie można już wycofać",
  "settings.backupPane.import.last":
    "Ostatni import {when} · serwery: {servers}, klucze: {keys}, kategorie: {categories} · {state}",
  "settings.backupPane.import.loadFailed":
    "Nie udało się załadować ostatniego importu.",
  "settings.backupPane.import.title": "Importuj z SABnzbd",
  "settings.backupPane.import.sub":
    "Serwery, klucze, kategorie i ścieżki; nigdy kolejka ani historia",
  "settings.backupPane.import.open": "Otwórz import",
  "settings.categoriesCard.noCap": "Bez limitu",
  "settings.categoriesCard.custom": "Własny…",
  "settings.categoriesCard.aliases.tooMany":
    "Kategoria przyjmuje najwyżej 50 aliasów.",
  "settings.categoriesCard.aliases.tooLong":
    "„{alias}…” jest dłuższe niż 100 znaków.",
  "settings.categoriesCard.aliases.twice":
    "„{alias}” jest wymienione dwa razy.",
  "settings.categoriesCard.couldNotReorder": "Nie udało się zmienić kolejności",
  "settings.categoriesCard.nameRequired":
    "Wpisz nazwę kategorii, na przykład tv lub movies.",
  "settings.categoriesCard.nameExists":
    "Kategoria o tej nazwie już istnieje. Edytuj ją z listy.",
  "settings.categoriesCard.capError":
    "Wpisz prędkość w {unit}, na przykład {example}.",
  "settings.categoriesCard.saved": "Zapisano kategorię {name}",
  "settings.categoriesCard.deleted": "Usunięto kategorię {name}",
  "settings.categoriesCard.moved":
    "Przeniesiono {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}} do: {target}.",
  "settings.categoriesCard.movedDefault":
    "Przeniesiono {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}} do kategorii domyślnej.",
  "settings.categoriesCard.couldNotDelete": "Nie udało się usunąć: {name}",
  "settings.categoriesCard.what": "kategorie",
  "settings.categoriesCard.title": "Kategorie",
  "settings.categoriesCard.sub":
    "Kolejność ustala pierwszeństwo, gdy zadanie pasuje do kilku; przeciągnij, aby zmienić. Aplikacje używające API wybierają kategorię po nazwie.",
  "settings.categoriesCard.add": "Dodaj kategorię",
  "settings.categoriesCard.byPrecedence": "Kategorie według pierwszeństwa",
  "settings.categoriesCard.col.order": "Kolejność",
  "settings.categoriesCard.col.category": "Kategoria",
  "settings.categoriesCard.col.folder": "Folder",
  "settings.categoriesCard.col.priority": "Priorytet",
  "settings.categoriesCard.col.pp": "Przetwarzanie końcowe",
  "settings.categoriesCard.col.cap": "Limit prędkości",
  "settings.categoriesCard.col.unpack": "Rozpakowywanie",
  "settings.categoriesCard.col.actions": "Akcje",
  "settings.categoriesCard.defaultChip": "* domyślna",
  "settings.categoriesCard.completeFolder": "(folder ukończonych)",
  "settings.categoriesCard.directUnpack": "Bezpośrednie rozpakowywanie",
  "settings.categoriesCard.editCategory": "Edytuj kategorię {name}",
  "settings.categoriesCard.deleteCategory": "Usuń kategorię {name}",
  "settings.categoriesCard.newCategory": "Nowa kategoria",
  "settings.categoriesCard.editTitle": "Edytuj kategorię · {name}",
  "settings.categoriesCard.defaultWord": "domyślna",
  "settings.categoriesCard.editor.description":
    "Dotyczy nowych zadań; trwające zadania zachowują swoje ustawienia",
  "settings.categoriesCard.moveUp": "Przenieś w górę",
  "settings.categoriesCard.moveDown": "Przenieś w dół",
  "settings.categoriesCard.saveAria": "Zapisz kategorię",
  "settings.categoriesCard.name": "Nazwa",
  "settings.categoriesCard.name.defaultHint":
    "Kategorii domyślnej nie można zmienić ani usunąć",
  "settings.categoriesCard.name.hint":
    "Kategorii nie można przemianować; usuń ją i dodaj nową",
  "settings.categoriesCard.outputFolder": "Folder wyjściowy",
  "settings.categoriesCard.outputFolder.hint": "Wewnątrz folderu ukończonych",
  "settings.categoriesCard.defaultPriority": "Domyślny priorytet",
  "settings.categoriesCard.capLabel": "Limit prędkości tej kategorii",
  "settings.categoriesCard.capHint": "Limit globalny nadal obowiązuje",
  "settings.categoriesCard.customCap": "Własny limit prędkości ({unit})",
  "settings.categoriesCard.pp": "Przetwarzanie końcowe",
  "settings.categoriesCard.encrypted": "Zaszyfrowane archiwa",
  "settings.categoriesCard.duplicates": "Duplikaty",
  "settings.categoriesCard.followDefault": "Zgodnie z domyślnym ({value})",
  "settings.categoriesCard.debrid": "Wysyłaj torrenty do debrid",
  "settings.categoriesCard.debrid.none": "Nie używaj debrid",
  "settings.categoriesCard.debrid.hint":
    "Torrenty i linki magnet tej kategorii trafiają na to konto debrid zamiast zostać odrzucone.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Wysyła NZB i jego nazwę do TorBox, który go pobiera i udostępnia pliki przez HTTPS. Tryb zapasowy robi to tylko wtedy, gdy własne serwery nie mogą ukończyć zadania lub żaden nie jest skonfigurowany.",
  "settings.categoriesCard.torbox.off": "Wyłączone",
  "settings.categoriesCard.torbox.fallback": "Zapasowo",
  "settings.categoriesCard.torbox.always": "Zawsze",
  "settings.categoriesCard.torboxAccount": "Konto TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automatycznie",
  "settings.categoriesCard.debridUncached":
    "Jeśli nie ma go w pamięci podręcznej",
  "settings.categoriesCard.debridUncached.hint":
    "Co dzieje się z torrentem tej kategorii, gdy usługa debrid nie ma go w pamięci podręcznej.",
  "settings.categoriesCard.debridUnknown":
    "Jeśli usługa nie potrafi tego określić",
  "settings.categoriesCard.debridUnknown.hint":
    "To samo, gdy usługa nie ma sprawdzania pamięci podręcznej (Real-Debrid, AllDebrid), sprawdzenie się nie powiedzie albo torrent nie ma skrótu informacyjnego. Nigdy nie wstrzymuje pobierania.",
  "settings.categoriesCard.debridPolicy.debrid": "Mimo to wyślij do debrid",
  "settings.categoriesCard.debridPolicy.torrent": "Pobierz klientem BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Odrzuć",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Traktuj jak brak w pamięci podręcznej",
  "settings.categoriesCard.debridPolicy.custom":
    "Własna kolejność (ustawiona przez API)",
  "settings.categoriesCard.matchNames": "Dopasuj nazwy",
  "settings.categoriesCard.matchNames.hint":
    "Używane, gdy zadanie przychodzi bez kategorii",
  "settings.categoriesCard.aliasesLabel": "Aliasy",
  "settings.categoriesCard.aliases.hint":
    "Inne nazwy tej kategorii, na przykład kategoria lub numer indeksatora. Użyj *, aby dopasować dowolny tekst, i ?, aby dopasować jeden znak; wielkość liter jest ignorowana. Wygrywa dokładna nazwa kategorii, potem pierwsza kategoria na liście z pasującym aliasem.",
  "settings.categoriesCard.direct": "Bezpośrednie rozpakowywanie",
  "settings.categoriesCard.direct.hint":
    "Rozpakowuj archiwa, gdy reszta się pobiera; przy dużych zadaniach kończy się szybciej, ale obciąża dysk bardziej",
  "settings.categoriesCard.direct.followHint":
    "Podąża za domyślnym w panelu Przetwarzanie końcowe. Rozpakowuj archiwa, gdy reszta się pobiera; przy dużych zadaniach kończy się szybciej, ale obciąża dysk bardziej",
  "settings.categoriesCard.deobfuscate": "Zmieniaj nazwy zaciemnionych plików",
  "settings.categoriesCard.deobfuscate.hint":
    "Przywraca prawdziwe nazwy z nagłówków archiwów, tematu NZB i typu pliku",
  "settings.categoriesCard.deobfuscate.followHint":
    "Podąża za domyślnym w panelu Przetwarzanie końcowe. Przywraca prawdziwe nazwy z nagłówków archiwów, tematu NZB i typu pliku",
  "settings.categoriesCard.samples": "Usuwaj pliki próbek",
  "settings.categoriesCard.samples.hint":
    "Usuwa pliki próbek i dowodów znacznie mniejsze niż główny film",
  "settings.categoriesCard.samples.followHint":
    "Podąża za domyślnym w panelu Przetwarzanie końcowe. Usuwa pliki próbek i dowodów znacznie mniejsze niż główny film",
  "settings.categoriesCard.hardlink":
    "Twarde dowiązania ukończonych plików w trakcie pobierania",
  "settings.categoriesCard.hardlink.notPossible": "Teraz niemożliwe: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Dowiązuje zweryfikowane pliki niebędące archiwami do folderu zadania w Ukończonych, gdy reszta się pobiera; usuwa je ponownie, jeśli zadanie się nie powiedzie",
  "settings.categoriesCard.hardlink.followHint":
    "Podąża za domyślnym w panelu Przetwarzanie końcowe. Dowiązuje zweryfikowane pliki niebędące archiwami do folderu zadania w Ukończonych, gdy reszta się pobiera; usuwa je ponownie, jeśli zadanie się nie powiedzie",
  "settings.categoriesCard.sbl":
    "Zawsze zaczynaj przed kategoriami o niższym priorytecie",
  "settings.categoriesCard.deleteTitle": "Usunąć kategorię {name}?",
  "settings.categoriesCard.deleteButton": "Usuń kategorię",
  "settings.categoriesCard.deleteBody":
    "Zakończone pobrania nie są ruszane. Pobierania w kolejce lub aktywne w tej kategorii zostaną przeniesione do:",
  "settings.categoriesCard.moveTo": "Przenieś pobierania z kolejki do",
  "settings.categoriesCard.defaultCategory": "Kategoria domyślna",
  "settings.clientKeysBox.couldNotCopy": "Nie udało się skopiować",
  "settings.clientKeysBox.copied": "Skopiowano klucz",
  "settings.clientKeysBox.copyByHand": "Zaznacz klucz i skopiuj go ręcznie.",
  "settings.clientKeysBox.newKeyFor": "Nowy klucz dla: {name}",
  "settings.clientKeysBox.keyFor": "Klucz dla: {name}",
  "settings.clientKeysBox.shownOnce":
    "Skopiuj go teraz. Jest pokazywany tylko raz; Gonzo przechowuje tylko skrót i nie może go pokazać ponownie.",
  "settings.clientKeysBox.copyKey": "Kopiuj klucz",
  "settings.clientKeysBox.apiKey": "Klucz API",
  "settings.clientKeysBox.rotatedHint":
    "Stary klucz przestał działać. Przekaż ten aplikacji.",
  "settings.clientKeysBox.newHint":
    "Przekaż ten klucz aplikacji jako jej klucz API.",
  "settings.clientKeysBox.nameRequired":
    "Nazwij aplikację, która będzie używać tego klucza",
  "settings.clientKeysBox.new.title": "Nowy klucz",
  "settings.clientKeysBox.new.description":
    "Jeden klucz na aplikację, aby każdy można było wyłączyć lub zmienić osobno.",
  "settings.clientKeysBox.create": "Utwórz klucz",
  "settings.clientKeysBox.app": "Aplikacja",
  "settings.clientKeysBox.app.placeholder": "Narzędzie lub aplikacja",
  "settings.clientKeysBox.can": "Może",
  "settings.clientKeysBox.couldNotEnable": "Nie udało się włączyć: {name}",
  "settings.clientKeysBox.couldNotDisable": "Nie udało się wyłączyć: {name}",
  "settings.clientKeysBox.revokedToast": "Klucz dla {name} został unieważniony",
  "settings.clientKeysBox.title": "Klucze API według aplikacji",
  "settings.clientKeysBox.sub":
    "Jeden klucz na klienta, więc jedna aplikacja nigdy nie usunie tego, co dodała inna. Każdy klucz widzi i zmienia tylko własne zadania, chyba że ma pełny dostęp.",
  "settings.clientKeysBox.newKey": "Nowy klucz",
  "settings.clientKeysBox.what": "klucze API",
  "settings.clientKeysBox.empty":
    "Brak kluczy dla aplikacji. Nowy klucz tworzy pierwszy.",
  "settings.clientKeysBox.col.app": "Aplikacja",
  "settings.clientKeysBox.col.key": "Klucz",
  "settings.clientKeysBox.col.can": "Może",
  "settings.clientKeysBox.col.lastUsed": "Ostatnio użyty",
  "settings.clientKeysBox.col.on": "Wł.",
  "settings.clientKeysBox.col.actions": "Akcje",
  "settings.clientKeysBox.neverUsed": "nigdy nieużyty",
  "settings.clientKeysBox.enable": "Włącz: {name}",
  "settings.clientKeysBox.rotate": "Zmień klucz: {name}",
  "settings.clientKeysBox.revoke": "Unieważnij: {name}",
  "settings.clientKeysBox.rotateTitle": "Zmienić klucz dla {name}?",
  "settings.clientKeysBox.rotateButton": "Zmień klucz",
  "settings.clientKeysBox.rotateBody":
    "Obecny klucz przestaje działać od razu. {name} musi dostać nowy.",
  "settings.clientKeysBox.revokeTitle": "Unieważnić klucz dla {name}?",
  "settings.clientKeysBox.revokeButton": "Unieważnij klucz",
  "settings.clientKeysBox.revokeBody":
    "Klucz przestaje działać od razu i nie można go przywrócić; utwórz nowy klucz, jeśli {name} ponownie potrzebuje dostępu.",
  "settings.apiTokensBox.copied": "Skopiowano: {what}",
  "settings.apiTokensBox.couldNotCopy": "Nie udało się skopiować",
  "settings.apiTokensBox.copyByHand": "Zaznacz {what} i skopiuj ręcznie.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Skopiuj go teraz. Jest pokazywany tylko raz; Gonzo przechowuje tylko skrót i nie może go pokazać ponownie.",
  "settings.apiTokensBox.copyToken": "Kopiuj token",
  "settings.apiTokensBox.apiToken": "Token API",
  "settings.apiTokensBox.bearerHint":
    "Wyślij go jako Authorization: Bearer, nigdy w adresie.",
  "settings.apiTokensBox.tryIt": "Wypróbuj",
  "settings.apiTokensBox.nameRequired": "Nazwij, co będzie używać tego tokenu",
  "settings.apiTokensBox.new.title": "Nowy token",
  "settings.apiTokensBox.new.description":
    "Token działa jako Ty i nigdy nie może więcej, niż pozwala Twoja rola.",
  "settings.apiTokensBox.create": "Utwórz token",
  "settings.apiTokensBox.name": "Nazwa",
  "settings.apiTokensBox.name.placeholder": "Skrypt lub narzędzie",
  "settings.apiTokensBox.can": "Może",
  "settings.apiTokensBox.viewerHint":
    "Przeglądający może tworzyć tylko tokeny do odczytu.",
  "settings.apiTokensBox.expires": "Wygasa",
  "settings.apiTokensBox.revokedToast": "Token {name} został unieważniony",
  "settings.apiTokensBox.title": "Osobiste tokeny API",
  "settings.apiTokensBox.sub":
    "Dla skryptów i narzędzi wywołujących natywne API jako Ty. Każdy token ma zakres i można go unieważnić osobno.",
  "settings.apiTokensBox.everyone": "Tokeny wszystkich",
  "settings.apiTokensBox.newToken": "Nowy token",
  "settings.apiTokensBox.what": "tokeny API",
  "settings.apiTokensBox.emptyEveryone":
    "Nikt jeszcze nie utworzył tokenu. Nowy token tworzy pierwszy.",
  "settings.apiTokensBox.emptyMine":
    "Nie masz jeszcze tokenów. Nowy token tworzy pierwszy.",
  "settings.apiTokensBox.col.name": "Nazwa",
  "settings.apiTokensBox.col.user": "Użytkownik",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Może",
  "settings.apiTokensBox.col.lastUsed": "Ostatnio użyty",
  "settings.apiTokensBox.col.expires": "Wygasa",
  "settings.apiTokensBox.col.actions": "Akcje",
  "settings.apiTokensBox.limitedTo": "ograniczony do {scope}",
  "settings.apiTokensBox.neverUsed": "nigdy nieużyty",
  "settings.apiTokensBox.expired": "wygasł",
  "settings.apiTokensBox.revoke": "Unieważnij: {name}",
  "settings.apiTokensBox.revokeTitle": "Unieważnić {name}?",
  "settings.apiTokensBox.revokeButton": "Unieważnij token",
  "settings.apiTokensBox.revokeBody":
    "Token przestaje działać od razu, tak samo jak każdy otwarty przez niego strumień zdarzeń. Nie można go przywrócić; utwórz nowy token, jeśli coś nadal potrzebuje dostępu.",
  "settings.destinations.kind.folder": "Folder lub punkt montowania",
  "settings.destinations.kind.folder.hint":
    "Folder, w którym Gonzo może zapisywać: dysk lokalny albo udział NFS lub SMB zamontowany w kontenerze",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Transfer plików przez SSH, z przypiętym kluczem hosta",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "Zwykły FTP lub FTP przez TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint": "Udział Windows lub Samba, SMB 2 i 3",
  "settings.destinations.kind.s3": "Magazyn S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 i inne magazyny zgodne z S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Kolekcja WebDAV przez http lub https",
  "settings.destinations.err.name": "Nadaj miejscu docelowemu nazwę.",
  "settings.destinations.err.number":
    "Wpisz liczbę całkowitą lub pozostaw puste, aby nie było limitu.",
  "settings.destinations.err.path":
    "Użyj ścieżki bezwzględnej, zaczynającej się od /.",
  "settings.destinations.err.bucket": "Wpisz nazwę kubełka (bucket).",
  "settings.destinations.err.accessKey": "Wpisz klucz dostępu.",
  "settings.destinations.err.secretKey": "Wpisz klucz tajny.",
  "settings.destinations.err.url":
    "Wpisz adres, na przykład https://dav.example.com/backups.",
  "settings.destinations.err.host": "Wpisz nazwę hosta lub adres serwera.",
  "settings.destinations.err.port":
    "Port musi mieścić się w zakresie od 1 do 65535.",
  "settings.destinations.err.share": "Wpisz nazwę udziału.",
  "settings.destinations.err.username": "Wpisz nazwę użytkownika.",
  "settings.destinations.err.password":
    "Wpisz hasło lub użyj klucza prywatnego.",
  "settings.destinations.err.privateKey": "Wklej klucz prywatny.",
  "settings.destinations.keepsBoth":
    "Zachowuje {count} najnowszych lub nowszych niż {days} dni",
  "settings.destinations.keepsCount": "Zachowuje {count} najnowszych",
  "settings.destinations.keepsDays": "Zachowuje nowsze niż {days} dni",
  "settings.destinations.keepsAll": "Zachowuje wszystko",
  "settings.destinations.notUploaded": "Jeszcze nie wysłano",
  "settings.destinations.uploaded": "Wysłano",
  "settings.destinations.failed": "Niepowodzenie",
  "settings.destinationsCard.fetched": "Pobrano kopię zapasową",
  "settings.destinationsCard.fetchedBody":
    "{name} jest na liście kopii zapasowych; sprawdź ją i przywróć.",
  "settings.destinationsCard.couldNotDownload": "Nie udało się pobrać",
  "settings.destinationsCard.remote.title": "Kopie zapasowe w: {name}",
  "settings.destinationsCard.remote.description":
    "Pobierz jedną na listę kopii zapasowych, a potem przywróć ją jak zwykle.",
  "settings.destinationsCard.couldNotList":
    "Nie udało się wyświetlić tamtejszych kopii zapasowych",
  "settings.destinationsCard.connecting": "Łączenie z {name}…",
  "settings.destinationsCard.noneStored":
    "W tym miejscu docelowym nie ma jeszcze kopii zapasowych Gonzo.",
  "settings.destinationsCard.remote.newestFirst":
    "Kopie zapasowe w {name}, od najnowszych",
  "settings.destinationsCard.col.file": "Plik",
  "settings.destinationsCard.col.made": "Utworzono",
  "settings.destinationsCard.col.size": "Rozmiar",
  "settings.destinationsCard.col.kind": "Rodzaj",
  "settings.destinationsCard.col.actions": "Akcje",
  "settings.destinationsCard.restore": "Przywróć",
  "settings.destinationsCard.download": "Pobierz",
  "settings.destinationsCard.restoreFile": "Przywróć: {name}",
  "settings.destinationsCard.downloadFile": "Pobierz: {name}",
  "settings.destinationsCard.uploadStarted": "Rozpoczęto wysyłanie",
  "settings.destinationsCard.uploadStartedBody":
    "Najnowsza kopia zapasowa jest kopiowana do {name}.",
  "settings.destinationsCard.couldNotUpload": "Nie udało się wysłać",
  "settings.destinationsCard.removed": "Usunięto miejsce docelowe",
  "settings.destinationsCard.couldNotRemove": "Nie udało się usunąć",
  "settings.destinationsCard.title": "Zdalne miejsca docelowe",
  "settings.destinationsCard.sub":
    "Każda kopia zapasowa jest tu kopiowana po zapisaniu, aby utrata dysku nie zabrała kopii zapasowych.",
  "settings.destinationsCard.add": "Dodaj miejsce docelowe",
  "settings.destinationsCard.what": "miejsca docelowe",
  "settings.destinationsCard.empty":
    "Brak zdalnych miejsc docelowych. Dodaj miejsce docelowe SFTP, FTP, SMB, S3, WebDAV lub zamontowany folder, aby trzymać kopie poza tym serwerem.",
  "settings.destinationsCard.col.destination": "Miejsce docelowe",
  "settings.destinationsCard.col.type": "Typ",
  "settings.destinationsCard.col.lastUpload": "Ostatnie wysłanie",
  "settings.destinationsCard.off": "Wyłączone",
  "settings.destinationsCard.uploadNewest":
    "Wyślij najnowszą kopię zapasową do: {name}",
  "settings.destinationsCard.backupsOn": "Kopie zapasowe w: {name}",
  "settings.destinationsCard.edit": "Edytuj: {name}",
  "settings.destinationsCard.remove": "Usuń: {name}",
  "settings.destinationsCard.removeTitle": "Usunąć {name}?",
  "settings.destinationsCard.removeButton": "Usuń miejsce docelowe",
  "settings.destinationsCard.removeBody":
    "Gonzo przestaje tam kopiować kopie zapasowe. Kopie już zapisane w miejscu docelowym nie są usuwane.",
  "settings.destinationEditor.step.connect": "Połączenie i logowanie",
  "settings.destinationEditor.step.write": "Zapis pliku testowego",
  "settings.destinationEditor.step.read": "Odczyt z powrotem",
  "settings.destinationEditor.step.delete": "Usunięcie",
  "settings.destinationEditor.hostKeyFirst":
    "Najpierw przetestuj połączenie: pokazany klucz hosta zostanie przypięty.",
  "settings.destinationEditor.added": "Dodano miejsce docelowe",
  "settings.destinationEditor.savedToast": "Zapisano miejsce docelowe",
  "settings.destinationEditor.addTitle": "Dodaj miejsce docelowe",
  "settings.destinationEditor.editTitle": "Edytuj miejsce docelowe · {name}",
  "settings.destinationEditor.couldNotSave":
    "Nie udało się zapisać miejsca docelowego",
  "settings.destinationEditor.name": "Nazwa",
  "settings.destinationEditor.name.placeholder": "NAS, kubełek poza siedzibą",
  "settings.destinationEditor.type": "Typ",
  "settings.destinationEditor.folder": "Folder",
  "settings.destinationEditor.folder.hint":
    "W przypadku NFS zamontuj eksport w kontenerze (wolumen Docker lub Kubernetes) i wybierz tu punkt montowania",
  "settings.destinationEditor.host": "Host",
  "settings.destinationEditor.port": "Port",
  "settings.destinationEditor.share": "Udział",
  "settings.destinationEditor.domain": "Domena",
  "settings.destinationEditor.optional": "Opcjonalnie",
  "settings.destinationEditor.userName": "Nazwa użytkownika",
  "settings.destinationEditor.userName.ftpHint":
    "Puste dla logowania anonimowego",
  "settings.destinationEditor.dirInShare": "Katalog w udziale",
  "settings.destinationEditor.dir": "Katalog",
  "settings.destinationEditor.dir.hint": "Tworzony, jeśli nie istnieje",
  "settings.destinationEditor.signInWith": "Zaloguj się przy użyciu",
  "settings.destinationEditor.auth.password": "Hasło",
  "settings.destinationEditor.auth.key": "Klucz prywatny",
  "settings.destinationEditor.password": "Hasło",
  "settings.destinationEditor.password.stored":
    "Zapisane; wpisz nowe, aby je zastąpić",
  "settings.destinationEditor.keyPassphrase": "Fraza hasła klucza",
  "settings.destinationEditor.keyPassphrase.hint":
    "Tylko gdy klucz jest zaszyfrowany",
  "settings.destinationEditor.privateKey": "Klucz prywatny",
  "settings.destinationEditor.privateKey.stored":
    "Zapisany; wklej nowy klucz, aby go zastąpić",
  "settings.destinationEditor.privateKey.hint":
    "Zapisywany jako sekret i nigdy więcej nie pokazywany",
  "settings.destinationEditor.pinned": "Przypięty klucz hosta",
  "settings.destinationEditor.forget": "Zapomnij",
  "settings.destinationEditor.notPinned":
    "Jeszcze nie przypięto. Przetestuj połączenie: klucz pokazany przez serwer zostanie przypięty, a inny klucz będzie odtąd odrzucany.",
  "settings.destinationEditor.security": "Zabezpieczenia",
  "settings.destinationEditor.tls.none": "Brak (zwykły FTP)",
  "settings.destinationEditor.tls.explicit": "Jawny TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "Niejawny TLS (FTPS, port 990)",
  "settings.destinationEditor.tls.plainHint":
    "Zwykły FTP wysyła hasło bez szyfrowania",
  "settings.destinationEditor.tls.checkedHint":
    "Certyfikat jest sprawdzany względem głównych certyfikatów systemu",
  "settings.destinationEditor.endpoint": "Punkt końcowy",
  "settings.destinationEditor.endpoint.hint":
    "Puste dla AWS. MinIO, Backblaze B2, Wasabi i Cloudflare R2 mają własne",
  "settings.destinationEditor.region": "Region",
  "settings.destinationEditor.region.hint": "auto dla Cloudflare R2",
  "settings.destinationEditor.bucket": "Kubełek",
  "settings.destinationEditor.prefix": "Prefiks",
  "settings.destinationEditor.prefix.hint":
    "Kopie zapasowe trafiają pod ten prefiks klucza",
  "settings.destinationEditor.accessKey": "Klucz dostępu",
  "settings.destinationEditor.secretKey": "Klucz tajny",
  "settings.destinationEditor.pathStyle": "Adresowanie w stylu ścieżki",
  "settings.destinationEditor.address": "Adres",
  "settings.destinationEditor.address.hint":
    "Kolekcja, w której przechowywane są kopie zapasowe; tworzona, jeśli brakuje",
  "settings.destinationEditor.certPin": "Przypięcie certyfikatu",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 certyfikatu serwera",
  "settings.destinationEditor.certPin.hint":
    "Opcjonalnie: ufaj tylko temu certyfikatowi, dla serwera z certyfikatem samopodpisanym",
  "settings.destinationEditor.skipVerify": "Nie weryfikuj certyfikatu",
  "settings.destinationEditor.skipVerify.hint":
    "Każdy w sieci może wtedy odczytać ruch",
  "settings.destinationEditor.keepNewest": "Zachowaj najnowsze",
  "settings.destinationEditor.noLimit": "Bez limitu",
  "settings.destinationEditor.keepNewest.hint": "Kopie zapasowe",
  "settings.destinationEditor.keepFor": "Zachowaj przez",
  "settings.destinationEditor.keepFor.hint":
    "Dni. Gdy ustawione są oba, kopia jest zachowywana, jeśli zachowuje ją którekolwiek",
  "settings.destinationEditor.retention.proxy":
    "Retencja usuwa tylko własne pliki kopii zapasowych Gonzo w tym miejscu, nigdy najnowszy ani kopię wykonaną przed aktualizacją. To miejsce docelowe korzysta z wychodzącego proxy.",
  "settings.destinationEditor.retention.folder":
    "Retencja usuwa tylko własne pliki kopii zapasowych Gonzo w tym miejscu, nigdy najnowszy ani kopię wykonaną przed aktualizacją. Folder jest zapisywany bezpośrednio.",
  "settings.destinationEditor.retention.direct":
    "Retencja usuwa tylko własne pliki kopii zapasowych Gonzo w tym miejscu, nigdy najnowszy ani kopię wykonaną przed aktualizacją. To miejsce docelowe łączy się bezpośrednio; wychodzące proxy nie ma zastosowania.",
  "settings.destinationEditor.enabled": "Włączone",
  "settings.destinationEditor.beforeUpgrade":
    "Wysyłaj też kopię wykonaną przed aktualizacją",
  "settings.destinationEditor.testing": "Testowanie…",
  "settings.destinationEditor.testConnection": "Testuj połączenie",
  "settings.destinationEditor.testResult": "Wynik testu połączenia",
  "settings.destinationEditor.works":
    "Miejsce docelowe działa: plik testowy został zapisany, odczytany i usunięty.",
  "settings.destinationEditor.hostKeyPinned":
    "Klucz hosta {key} jest przypięty.",
  "settings.destinationEditor.hostKeyShown": "Klucz hosta {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "Klucz hosta serwera się zmienił",
  "settings.destinationEditor.hostKeyChanged.body":
    "Przedstawił inny klucz niż przypięty. Jeśli serwer został zainstalowany od nowa, przypnij nowy klucz; w przeciwnym razie ktoś może przechwytywać połączenie.",
  "settings.destinationEditor.pinNewKey": "Przypnij nowy klucz",
  "settings.destinationEditor.certNotTrusted": "Certyfikat niezaufany",
  "settings.destinationEditor.certNotTrusted.body":
    "Certyfikat serwera ma SHA-256 {fingerprint}. Jeśli to ten, którego oczekujesz, przypnij go, aby mu zaufać.",
  "settings.destinationEditor.pinCert": "Przypnij ten certyfikat",
  "settings.downloadsPane.couldNotLoad": "Nie udało się załadować",
  "settings.downloadsPane.couldNotLoadLimit": "Nie udało się załadować limitu",
  "settings.downloadsPane.limitError":
    "Wpisz liczbę, 0 lub więcej. 0 oznacza brak limitu.",
  "settings.downloadsPane.limitRemoved": "Usunięto limit przepustowości",
  "settings.downloadsPane.limitSaved": "Zapisano limit przepustowości",
  "settings.downloadsPane.bandwidth.title": "Limit przepustowości",
  "settings.downloadsPane.bandwidth.description":
    "Najwięcej, ile mogą razem użyć wszystkie pobierania. Reguła harmonogramu lub przycisk wstrzymania zmienia to na jakiś czas; harmonogram przejmuje kontrolę przy następnej godzinie.",
  "settings.downloadsPane.bandwidth.save": "Zapisz limit przepustowości",
  "settings.speedLimits.title": "Limity dla protokołów",
  "settings.speedLimits.description":
    "Każdy protokół może mieć limit poniżej limitu globalnego powyżej, który obowiązuje wszystkie łącznie: wyższy limit jest obniżany do tej wartości, a protokół bez limitu jest przez niego ograniczany. Wysyłanie BitTorrent nie jest pobieraniem, więc limit globalny go nie ogranicza. 0 oznacza brak limitu.",
  "settings.speedLimits.alt": "{name}, alternatywny",
  "settings.speedLimits.altGlobal": "Limit globalny, alternatywny",
  "settings.speedLimits.altOn": "Prędkości alternatywne",
  "settings.speedLimits.altOn.hint":
    "Gdy są włączone, wartości alternatywne zastępują zwykłe tam, gdzie je ustawiono (powyżej 0). Reguła harmonogramu może je włączać o określonych porach dnia.",
  "settings.speedLimits.hint": "Dotyczy każdej wartości powyżej.",
  "settings.speedLimits.save": "Zapisz limity dla protokołów",
  "settings.speedLimits.saved": "Zapisano limity dla protokołów",
  "settings.speedLimits.couldNotLoad":
    "Nie udało się wczytać limitów dla protokołów",
  "settings.downloadsPane.limit": "Limit",
  "settings.downloadsPane.limit.hint": "0 oznacza brak limitu.",
  "settings.downloadsPane.unit": "Jednostka",
  "settings.downloadsPane.cancelSaved": "Zapisano zachowanie przy anulowaniu",
  "settings.downloadsPane.cancel.title": "Gdy pobieranie jest anulowane",
  "settings.downloadsPane.cancel.save": "Zapisz zachowanie przy anulowaniu",
  "settings.downloadsPane.files": "Pobrane pliki",
  "settings.downloadsPane.files.hint":
    "Dotyczy sytuacji, gdy żądanie anulowania tego nie określa. Zakończone pobrania nigdy nie są ruszane.",
  "settings.downloadsPane.files.retain": "Zachowaj już pobrane pliki",
  "settings.downloadsPane.files.delete": "Usuń już pobrane pliki",
  "settings.downloadsPane.delayError":
    "Wpisz całkowitą liczbę minut, od 0 do 1440.",
  "settings.downloadsPane.delayOff":
    "Bardzo nowe posty nie są już wstrzymywane",
  "settings.downloadsPane.delaySaved": "Zapisano opóźnienie propagacji",
  "settings.downloadsPane.delay.title": "Wstrzymuj bardzo nowe posty",
  "settings.downloadsPane.delay.description":
    "Zadanie, którego najnowszy artykuł opublikowano mniej niż tyle czasu temu, czeka w kolejce, aby każdy serwer go miał przed rozpoczęciem pobierania. Kolejka pokazuje, kiedy się zacznie. Priorytet Wymuś i Wymuś start pomijają oczekiwanie.",
  "settings.downloadsPane.delay.save": "Zapisz opóźnienie propagacji",
  "settings.downloadsPane.delay": "Opóźnienie propagacji (minuty)",
  "settings.downloadsPane.delay.hint": "0 niczego nie wstrzymuje",
  "settings.downloadsPane.jobsError": "Wpisz liczbę całkowitą od 1 do 8.",
  "settings.downloadsPane.jobsSaved":
    "Zapisano liczbę jednocześnie pobieranych zadań",
  "settings.downloadsPane.jobs.title": "Jednocześnie pobierane zadania",
  "settings.downloadsPane.jobs.description":
    "Ile zadań pobiera się jednocześnie, w kolejności kolejki. Liczą się tylko zadania używające połączeń: zadanie, które przez kilka sekund nie pobrało żadnych danych, jest zablokowane i przestaje się liczyć, dopóki nie ruszy, więc zawsze działa do tylu produktywnych zadań. Niezależnie od liczby, następne zadanie startuje też samo, gdy połączenia serwera stoją bezczynnie przez kilka sekund, bo trwające zadania nie mają już z niego czego pobierać, więc wolne lub zablokowane zadanie nigdy nie blokuje kolejki. Limity połączeń serwera obowiązują dla wszystkich zadań razem, a zadanie wcześniejsze w kolejce dostaje połączenia pierwsze.",
  "settings.downloadsPane.jobs.save": "Zapisz liczbę zadań naraz",
  "settings.downloadsPane.jobs": "Jednocześnie pobierane zadania",
  "settings.downloadsPane.jobs.hint": "Od 1 do 8; domyślnie 1",
  "settings.downloadsPane.hopelessSaved": "Zapisano",
  "settings.downloadsPane.hopeless.title":
    "Zadania, których nie da się ukończyć",
  "settings.downloadsPane.hopeless.description":
    "Gdy na każdym serwerze brakuje więcej artykułów, niż mogą naprawić dane odzyskiwania zadania, zadanie jest zatrzymywane i od razu kończy się niepowodzeniem zamiast pobierać resztę. Dotychczas pobrane pliki są zachowywane do ponowienia.",
  "settings.downloadsPane.hopeless":
    "Przerywaj zadania, których nie da się ukończyć",
  "settings.downloadsPane.hopeless.hint":
    "Domyślnie włączone, jak fail_hopeless_jobs w SABnzbd. Do 5 brakujących artykułów nigdy nie zatrzymuje zadania.",
  "settings.downloadsPane.wholeError": "Wpisz liczbę całkowitą, 0 lub więcej.",
  "settings.downloadsPane.retentionSaved": "Zapisano retencję historii",
  "settings.downloadsPane.retention.title": "Retencja historii",
  "settings.downloadsPane.retention.description":
    "Stare wpisy są automatycznie usuwane z Historii. Pobrane pliki w folderze ukończonych nigdy nie są usuwane. 0 zachowuje wszystko.",
  "settings.downloadsPane.retention.save": "Zapisz retencję historii",
  "settings.downloadsPane.keepDays": "Przechowuj wpisy przez (dni)",
  "settings.downloadsPane.keepDays.hint": "Starsze wpisy znikają",
  "settings.downloadsPane.keepCount": "Przechowuj najwyżej (wpisów)",
  "settings.downloadsPane.keepCount.hint": "Najstarsze wpisy znikają pierwsze",
  "settings.downloadsPane.web.title": "Pobieranie plików sieciowych",
  "settings.downloadsPane.web.description":
    "Linki dodane jako pliki sieciowe są pobierane przez HTTP lub HTTPS, w kilku częściach naraz, jeśli serwer na to pozwala. Limit przepustowości powyżej obowiązuje również je.",
  "settings.downloadsPane.web.save": "Zapisz ustawienia plików sieciowych",
  "settings.downloadsPane.web.saved": "Ustawienia plików sieciowych zapisane",
  "settings.downloadsPane.web.conns": "Połączenia na hosta",
  "settings.downloadsPane.web.conns.hint":
    "Otwarte naraz do jednego hosta, łącznie dla wszystkich zadań.",
  "settings.downloadsPane.web.connsError": "Wpisz liczbę całkowitą od 1 do 16.",
  "settings.downloadsPane.sites.title":
    "Dane logowania do witryn z plikami sieciowymi",
  "settings.downloadsPane.sites.description":
    "Nagłówki i plik cookie wysyłane do witryny przy pobieraniu z niej pliku sieciowego, na przykład nagłówek Authorization. Trafiają tylko do tej witryny. Tutaj są pokazane zamaskowane; maskowanie to nie szyfrowanie.",
  "settings.downloadsPane.sites.none": "Żadna witryna nie ma danych logowania.",
  "settings.downloadsPane.sites.summary":
    "Nagłówki: {headers} · Cookie: {cookie, select, yes {ustawiony} other {brak}}",
  "settings.downloadsPane.sites.remove": "Usuń",
  "settings.downloadsPane.sites.removeAria": "Usuń dane logowania dla {host}",
  "settings.downloadsPane.sites.removed": "Dane logowania usunięte",
  "settings.downloadsPane.sites.saved": "Dane logowania zapisane",
  "settings.downloadsPane.sites.host": "Witryna",
  "settings.downloadsPane.sites.host.hint":
    "Nazwa hosta, na przykład files.example.org, z portem, jeśli nie jest domyślny. Ponowne zapisanie witryny zastępuje jej dane logowania.",
  "settings.downloadsPane.sites.hostError": "Wpisz nazwę hosta witryny.",
  "settings.downloadsPane.sites.headers": "Nagłówki",
  "settings.downloadsPane.sites.headers.hint":
    "Jeden w wierszu, w postaci Nazwa: wartość",
  "settings.downloadsPane.sites.headerError":
    "Zapisz każdy nagłówek w postaci Nazwa: wartość.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Na przykład session=abc123",
  "settings.downloadsPane.sites.save": "Zapisz dane logowania",
  "settings.debridRules.title": "Reguły routingu",
  "settings.debridRules.description":
    "Reguły decydują po kolei, dokąd trafia pobieranie. Obowiązuje pierwsza pasująca reguła; pobieranie, do którego nie pasuje żadna reguła, podąża za ustawieniem swojej kategorii.",
  "settings.debridRules.none":
    "Nie ma jeszcze reguł. Każde pobieranie podąża za ustawieniem swojej kategorii.",
  "settings.debridRules.matchesAll": "Pasuje do każdego pobierania",
  "settings.debridRules.off": "wyłączona",
  "settings.debridRules.up": "W górę",
  "settings.debridRules.down": "W dół",
  "settings.debridRules.edit": "Edytuj",
  "settings.debridRules.remove": "Usuń",
  "settings.debridRules.upAria": "Przesuń regułę {name} w górę",
  "settings.debridRules.downAria": "Przesuń regułę {name} w dół",
  "settings.debridRules.editAria": "Edytuj regułę {name}",
  "settings.debridRules.removeAria": "Usuń regułę {name}",
  "settings.debridRules.add": "Dodaj regułę",
  "settings.debridRules.formAria": "Reguła routingu",
  "settings.debridRules.name": "Nazwa",
  "settings.debridRules.nameError": "Nadaj regule nazwę.",
  "settings.debridRules.numberError":
    "Rozmiary i czasy oczekiwania to liczby od 0.",
  "settings.debridRules.enabled": "Reguła jest włączona",
  "settings.debridRules.categories": "Kategorie",
  "settings.debridRules.list.hint":
    "Oddzielone przecinkami. Puste pasuje do wszystkiego.",
  "settings.debridRules.minSize": "Najmniejszy rozmiar (GiB)",
  "settings.debridRules.maxSize": "Największy rozmiar (GiB)",
  "settings.debridRules.size.hint":
    "Puste lub 0 oznacza brak limitu. Pobieranie o nieznanym rozmiarze nie pasuje do limitu rozmiaru.",
  "settings.debridRules.indexers": "Indekser lub kanały",
  "settings.debridRules.trackers": "Trackery",
  "settings.debridRules.trackers.hint":
    "Nazwy hostów oddzielone przecinkami; pasuje też poddomena.",
  "settings.debridRules.kinds": "Rodzaj pobierania",
  "settings.debridRules.kind.torrent_file": "Plik .torrent",
  "settings.debridRules.kind.magnet": "Link magnet",
  "settings.debridRules.kind.hoster_link": "Link do hostingu plików",
  "settings.debridRules.send": "Wyślij do",
  "settings.debridRules.send.follow": "Konto kategorii",
  "settings.debridRules.send.accounts": "Te konta debrid",
  "settings.debridRules.send.direct": "Bez konta debrid (bezpośrednio)",
  "settings.debridRules.account": "Konto {n}",
  "settings.debridRules.noAccount": "Brak",
  "settings.debridRules.onlyCached": "Tylko gdy w pamięci podręcznej",
  "settings.debridRules.onlyCached.hint":
    "Używaj konta tylko dla tego, co usługa ma w pamięci podręcznej; reszta idzie według kroków poniżej lub do klienta BitTorrent.",
  "settings.debridRules.routes": "Kroki",
  "settings.debridRules.routes.follow": "Kroki kategorii",
  "settings.debridRules.wait":
    "Najdłuższy czas oczekiwania na element spoza pamięci podręcznej (minuty)",
  "settings.debridRules.wait.hint":
    "Po tym czasie zadanie przechodzi do następnego kroku albo kończy się błędem, gdy żadnego nie ma. Przy 0 obowiązuje wartość domyślna poniżej.",
  "settings.debridRules.saveRule": "Zapisz regułę",
  "settings.debridRules.cancel": "Anuluj",
  "settings.debridRules.saved": "Zapisano reguły routingu",
  "settings.debridRules.defaultWait":
    "Domyślny najdłuższy czas oczekiwania (minuty)",
  "settings.debridRules.defaultWait.hint":
    "Dla elementu, który usługa musi pobrać sama. Przy 0 zadanie czeka tak długo, jak trzeba.",
  "settings.debridRules.saveWait": "Zapisz domyślny czas oczekiwania",
  "settings.debridRules.testTitle": "Przetestuj przykładowe pobieranie",
  "settings.debridRules.sample.category": "Przykładowa kategoria",
  "settings.debridRules.sample.size": "Przykładowy rozmiar (GiB)",
  "settings.debridRules.sample.indexer": "Przykładowy indekser",
  "settings.debridRules.sample.tracker": "Przykładowy tracker",
  "settings.debridRules.test": "Przetestuj reguły",
  "settings.debridRules.testBad": "Nie udało się przetestować reguł",
  "settings.debridRules.result.rule": "Reguła {position}: {name}",
  "settings.debridRules.result.category":
    "Żadna reguła nie pasuje: obowiązuje ustawienie kategorii.",
  "settings.debridRules.result.none":
    "Żadna reguła nie pasuje i nie dotyczy żadne konto debrid.",
  "settings.debridRules.result.accounts": "Konta: {list}",
  "settings.debridRules.result.wait": "czeka najwyżej {minutes} min",
  "settings.debridRules.cache.any": "Dowolny",
  "settings.debridRules.cache.cached": "W pamięci podręcznej",
  "settings.debridRules.cache.not_cached": "Poza pamięcią podręczną",
  "settings.debridRules.cache.unknown": "Nie wiadomo",
  "settings.debridRules.route.debrid": "wysłano do usługi debrid",
  "settings.debridRules.route.torrent": "Klient BitTorrent",
  "settings.debridRules.route.refuse": "odrzucono",
  "settings.debrid.title": "Konta debrid",
  "settings.debrid.description":
    "Usługa debrid pobiera torrent, link magnet lub link do hostingu po swojej stronie i daje Gonzo linki HTTPS do pobrania. Nie jest potrzebny port przychodzący, a inni uczestnicy nigdy nie widzą twojego adresu. To, co pobierasz, jest twoją odpowiedzialnością i podlega warunkom każdej usługi.",
  "settings.debrid.none": "Nie ma jeszcze kont debrid.",
  "settings.debrid.name": "Nazwa",
  "settings.debrid.service": "Usługa",
  "settings.debrid.token": "Token API",
  "settings.debrid.token.hint":
    "Skopiuj go ze strony konta w usłudze. Jest przechowywany jako sekret: pokazywany zamaskowany, trzymany poza logami i diagnostyką, a w kopii zapasowej zawarty tylko w jej zapieczętowanym wpisie.",
  "settings.debrid.nameError": "Wpisz nazwę konta.",
  "settings.debrid.tokenError": "Wpisz token API.",
  "settings.debrid.save": "Dodaj konto",
  "settings.debrid.saved": "Dodano konto debrid",
  "settings.debrid.removed": "Usunięto konto debrid",
  "settings.debrid.remove": "Usuń",
  "settings.debrid.removeAria": "Usuń konto debrid {name}",
  "settings.debrid.test": "Testuj",
  "settings.debrid.testAria": "Testuj konto debrid {name}",
  "settings.debrid.testToken": "Testuj token",
  "settings.debrid.testOk": "{service} przyjęła token",
  "settings.debrid.testBody": "Konto {user}. {plan}",
  "settings.debrid.testPremium": "Premium do {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Brak aktywnej subskrypcji premium.",
  "settings.debrid.testBad": "Token nie został przyjęty",
  "settings.clientKeysBox.owner": "Należy do",
  "settings.clientKeysBox.owner.none": "Nikogo: klucz globalny",
  "settings.clientKeysBox.owner.hint":
    "Zadania dodane przez ten klucz należą do tej osoby, a klucz widzi tylko jej zadania.",
  "settings.clientKeysBox.owner.noneHint":
    "Klucz globalny widzi każde zadanie i dodaje zadania systemu.",
  "settings.clientKeysBox.ownedBy": "Należy do: {name}",
  "settings.torrentNet.title": "Sieć torrentów",
  "settings.torrentNet.description":
    "Skąd wychodzi ruch torrentów. Peery i trackery widzą adres, z którego pochodzi. Powiąż go z interfejsem VPN lub proxy SOCKS5, aby twój adres nie trafiał do roju; gdy ta ścieżka padnie, torrenty natychmiast się zatrzymają (kill switch).",
  "settings.torrentNet.mode": "Trasa",
  "settings.torrentNet.mode.direct": "Trasa domyślna (adres widoczny)",
  "settings.torrentNet.mode.interface": "Interfejs sieciowy (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "Ruch torrentów używa domyślnej trasy tego komputera i ujawnia jego adres każdemu peerowi i trackerowi. Wybierz interfejs lub proxy albo uruchom Gonzo za kontenerem VPN.",
  "settings.torrentNet.interface": "Interfejs",
  "settings.torrentNet.interface.choose": "Wybierz interfejs",
  "settings.torrentNet.interface.up": "działa",
  "settings.torrentNet.interface.down": "wyłączony",
  "settings.torrentNet.interface.saved": "{name} (nie znaleziono tutaj)",
  "settings.torrentNet.interface.hint":
    "Gniazda, połączenia z peerami, DHT i trackery są powiązane z adresem tego interfejsu. Jeśli przestanie działać lub straci adres, torrenty się zatrzymają.",
  "settings.torrentNet.proxy": "Adres SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Peery i trackery HTTP idą przez proxy. DHT, uTP i trackery UDP są wyłączone, a w tym trybie nic nie nasłuchuje połączeń przychodzących. Hasło jest przechowywane jako sekret i pokazywane zamaskowane.",
  "settings.torrentNet.status.direct":
    "Ruch torrentów używa trasy domyślnej (adres widoczny).",
  "settings.torrentNet.status.up": "Powiązano z {route}.",
  "settings.torrentNet.status.down":
    "Kill switch aktywny: torrenty są wstrzymane. {reason}. Wznowią się same, gdy ścieżka wróci.",
  "settings.torrentNet.port": "Port nasłuchu",
  "settings.torrentNet.port.hint":
    "TCP i UDP, od 1024 do 65535. Przekieruj go sam na routerze lub VPN albo włącz poniżej automatyczne mapowanie.",
  "settings.torrentNet.port.provisioned":
    "Ustawiony przez GONZO_TORRENT_PORT w kontenerze. Opublikuj ten port po obu stronach mapowania, TCP i UDP (na przykład 51413:51413 i 51413:51413/udp); zmień go tam.",
  "settings.torrentNet.portMapping": "Mapuj port przez UPnP i NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Domyślnie wyłączone. Tylko dla trasy domyślnej; przy interfejsie lub proxy bez skutku.",
  "settings.torrentNet.checkPort": "Sprawdź port",
  "settings.torrentNet.check.listening":
    "Port {port} jest otwarty na tym komputerze: klient torrentów na nim nasłuchuje.",
  "settings.torrentNet.check.free":
    "Port {port} jest wolny i można go użyć. Klient startuje z pierwszym torrentem.",
  "settings.torrentNet.check.in_use": "Port {port} zajmuje inny program.",
  "settings.torrentNet.check.no_listener":
    "W trybie SOCKS5 nic nie nasłuchuje, więc nie ma portu do sprawdzenia.",
  "settings.torrentNet.check.path_down":
    "Ścieżka sieciowa nie działa, więc nic nie jest powiązane.",
  "settings.torrentNet.check.cannot_bind":
    "Portu {port} nie można tu powiązać.",
  "settings.torrentNet.check.external":
    "To sprawdzenie nie wywołuje żadnej zewnętrznej usługi, więc nie wie, czy port jest otwarty z internetu. Do tego służy test z internetu.",
  "settings.torrentNet.check.inbound":
    "Widziano połączeń przychodzących od peerów: {count}.",
  "settings.torrentNet.external": "Przetestuj z internetu",
  "settings.torrentNet.external.hint":
    "Prosi zewnętrzną usługę o połączenie z Twoim portem. Nic nie jest wysyłane, dopóki nie naciśniesz przycisku.",
  "settings.torrentNet.external.socks5":
    "Niedostępne w trybie SOCKS5: nic nie nasłuchuje.",
  "settings.torrentNet.external.service": "Usługa testu portu",
  "settings.torrentNet.external.service.hint":
    "Adres zewnętrznej usługi, która łączy się z Twoim portem. {placeholder} oznacza miejsce na port. Puste pole oznacza ustawienie domyślne.",
  "settings.torrentNet.external.confirm.title":
    "Przetestować port z internetu?",
  "settings.torrentNet.external.confirm.body":
    "Aby przetestować port, Gonzo prosi {host}, zewnętrzną usługę, o połączenie z Twoim publicznym adresem na porcie {port}. {host} pozna Twój publiczny adres i ten port. Żądanie opuszcza komputer tą samą drogą co ruch torrentów. Nic nie jest wysyłane przed Twoim potwierdzeniem, a po zmianie usługi zostaniesz zapytany ponownie.",
  "settings.torrentNet.external.confirm.ok": "Testuj przez {host}",
  "settings.torrentNet.external.open":
    "Port {port} jest otwarty z internetu. Testowany adres: {address}.",
  "settings.torrentNet.external.closed":
    "Port {port} jest zamknięty z internetu. Testowany adres: {address}. Sprawdź przekierowanie portów na routerze lub VPN.",
  "settings.torrentNet.external.notTested":
    "Nie udało się przetestować: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "w trybie SOCKS5 nic nie nasłuchuje.",
  "settings.torrentNet.external.reason.path_down":
    "ścieżka sieciowa nie działa ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "żaden torrent nie działa, więc nic nie zajmuje portu. Uruchom torrent i spróbuj ponownie.",
  "settings.torrentNet.external.reason.bad_url":
    "adres usługi jest nieprawidłowy.",
  "settings.torrentNet.external.reason.unreached":
    "nie można połączyć się z {host}.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} udzielił odpowiedzi, której Gonzo nie rozumie.",
  "settings.torrentNet.save": "Zapisz sieć torrentów",
  "settings.torrentNet.saved": "Zapisano sieć torrentów",
  "settings.categoriesCard.seedRatio": "Limit współczynnika seedowania",
  "settings.categoriesCard.seedRatio.hint":
    "Ukończone torrenty tej kategorii przestają być seedowane przy tym współczynniku (wysłano / rozmiar), a ich kopia do seedowania jest usuwana. 0 oznacza brak limitu; puste pole stosuje ustawienie z Pobierania.",
  "settings.categoriesCard.seedRatio.error":
    "Podaj współczynnik od 0 do 1000 albo zostaw puste pole",
  "settings.categoriesCard.seedMinutes": "Limit czasu seedowania (minuty)",
  "settings.categoriesCard.seedMinutes.hint":
    "Ukończone torrenty tej kategorii przestają być seedowane po tym czasie od publikacji. 0 oznacza brak limitu; puste pole stosuje ustawienie z Pobierania.",
  "settings.categoriesCard.seedMinutes.error":
    "Podaj pełne minuty albo zostaw puste pole",
  "settings.categoriesCard.seedFollow": "Ustawienie z Pobierania",
  "settings.downloadsPane.seeding.title": "Seedowanie torrentów",
  "settings.downloadsPane.seeding.description":
    "Ukończony torrent jest publikowany jak każde pobranie i wysyła dalej z własnych plików, aż osiągnie limit; wtedy te pliki są usuwane. Opublikowana kopia nigdy nie jest ruszana. Kategoria może ustawić własne limity.",
  "settings.downloadsPane.seeding.enabled": "Seeduj ukończone torrenty dalej",
  "settings.downloadsPane.seeding.enabled.hint":
    "Wyłączone: ukończony torrent jest publikowany i zatrzymywany.",
  "settings.downloadsPane.seeding.ratio": "Limit współczynnika",
  "settings.downloadsPane.seeding.ratio.hint":
    "Zatrzymaj przy tym współczynniku (wysłano / rozmiar). 0 oznacza brak limitu.",
  "settings.downloadsPane.seeding.minutes": "Limit czasu seedowania (minuty)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Zatrzymaj po tym czasie od publikacji. 0 oznacza brak limitu.",
  "settings.downloadsPane.seeding.save": "Zapisz ustawienia seedowania",
  "settings.downloadsPane.seeding.saved": "Zapisano ustawienia seedowania",
  "settings.downloadsPane.seeding.ratioError":
    "Podaj współczynnik od 0 do 1000",
  "settings.downloadsPane.seeding.minutesError": "Podaj pełne minuty",
  "settings.debrid.state.ok": "Działa",
  "settings.debrid.state.unknown": "Jeszcze nie sprawdzono",
  "settings.debrid.state.refused": "Token odrzucony",
  "settings.debrid.state.expired": "Brak premium",
  "settings.debrid.state.down": "Usługa zawodzi",
  "settings.debrid.state.rateLimited": "Limit żądań",
  "settings.debrid.state.full": "Wszystkie sloty zajęte",
  "settings.debrid.premiumUntil":
    "Premium do {date}: {days, plural, one {został # dzień} few {zostały # dni} many {zostało # dni} other {zostało # dnia}}.",
  "settings.debrid.premiumEnded": "Premium wygasło {date}.",
  "settings.debrid.premiumNone": "Brak aktywnego premium.",
  "settings.debrid.premiumSoon": "Premium wkrótce wygaśnie",
  "settings.debrid.slotsUsed": "Zajęte sloty: {used} z {slots}",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# zadanie działa} few {# zadania działają} many {# zadań działa} other {# zadania działa}} na tym koncie",
  "settings.debrid.backoff": "Gonzo spróbuje tego konta ponownie o {time}.",
  "settings.debrid.errors": "Ostatnie błędy",
  "settings.debrid.slots": "Sloty",
  "settings.debrid.slots.hint":
    "Ile zadań może działać jednocześnie na tym koncie; 0 oznacza brak limitu po stronie Gonzo. Pełne konto jest pomijane, gdy kategoria z wieloma kontami wybiera jedno.",
  "settings.debrid.slotsAria": "Sloty konta debrid {name}",
  "settings.debrid.slotsError": "Wpisz liczbę całkowitą od 0 do 1000.",
  "settings.categoriesCard.debrid.fallback": "Konto zapasowe {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Zadanie trafia na pierwsze konto, które działa i ma wolny slot. Jeśli konto zawiedzie przed rozpoczęciem pobierania, zadanie przechodzi na następne.",
  "settings.categoriesCard.debrid.fallback.remove": "Usuń to konto zapasowe",
  "settings.categoriesCard.debrid.fallback.add": "Dodaj konto zapasowe",
  "settings.categoriesCard.debrid.fallback.pick": "Wybierz konto",
  "settings.debrid.premiumUnknown":
    "Usługa nie podaje, kiedy kończy się premium.",
  "settings.panes.protocols": "Protokoły",
  "settings.panes.arr": "Sonarr i Radarr",
  "settings.panes.notify": "Powiadomienia i webhooki",
} satisfies Record<keyof typeof settingsA, string>;
