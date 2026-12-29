import type { settingsC } from "../en/settingsC.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plSettingsC = {
  "settings.signInBox.idle.1d": "1 dzień",
  "settings.signInBox.idle.7d": "7 dni",
  "settings.signInBox.idle.30d": "30 dni",
  "settings.signInBox.idle.never": "Nigdy",
  "settings.signInBox.idleSaved": "Zapisano limit bezczynności",
  "settings.signInBox.idleFailed": "Nie udało się zapisać limitu bezczynności",
  "settings.signInBox.signedOut": "Wylogowano: {device}",
  "settings.signInBox.signOutFailed": "Nie udało się wylogować tej sesji",
  "settings.signInBox.title": "Twoje logowanie",
  "settings.signInBox.description":
    "Klucze dostępu działają z Touch ID, Windows Hello i telefonami",
  "settings.signInBox.passkeys": "Klucze dostępu",
  "settings.signInBox.noPasskeys": "Brak kluczy dostępu",
  "settings.signInBox.needPublicUrl":
    "Ustaw GONZO_PUBLIC_URL, aby włączyć klucze dostępu",
  "settings.signInBox.removePasskey": "Usuń klucz dostępu {name}",
  "settings.signInBox.addPasskey": "Dodaj klucz dostępu",
  "settings.signInBox.password": "Hasło",
  "settings.signInBox.passwordHint":
    "{changed}; potrzebne tylko bez klucza dostępu",
  "settings.signInBox.change": "Zmień",
  "settings.signInBox.twoFactor": "Kod dwuskładnikowy",
  "settings.signInBox.twoFactorHint":
    "Wymagany po haśle, nigdy po kluczu dostępu",
  "settings.signInBox.twoFactor.aria": "Dwuskładnikowe",
  "settings.signInBox.idleLabel": "Wylogowuj bezczynne sesje po",
  "settings.signInBox.idle.aria": "Limit bezczynności",
  "settings.signInBox.activeSessions": "Aktywne sesje",
  "settings.signInBox.thisSession": "Ta sesja",
  "settings.signInBox.current": "Bieżąca",
  "settings.signInBox.signOutAria": "Wyloguj: {device}",
  "settings.signInBox.signOut": "Wyloguj",
  "settings.signInBox.passkeyAdded": "Dodano klucz dostępu {name}",
  "settings.signInBox.passkeyRemoved": "Usunięto klucz dostępu {name}",
  "settings.signInBox.passwordChanged": "Hasło zostało zmienione",
  "settings.signInBox.twoFactorOff":
    "Uwierzytelnianie dwuskładnikowe jest wyłączone",
  "settings.users.scope.full.label": "Pełny dostęp",
  "settings.users.scope.full.can":
    "Pełny: dodawanie, kolejka, historia, usuwanie",
  "settings.users.scope.addOnly.label": "Tylko dodawanie",
  "settings.users.scope.addOnly.can": "Tylko dodawanie",
  "settings.users.scope.readOnly.label": "Tylko odczyt",
  "settings.users.scope.readOnly.can": "Tylko odczyt",
  "settings.users.scope.ownJobs.label": "Dodawanie i odczyt własnych zadań",
  "settings.users.scope.ownJobs.can": "Tylko dodawanie i odczyt",
  "settings.users.scope.metrics.label": "Tylko metryki (Prometheus)",
  "settings.users.scope.metrics.can": "Odczytuje tylko /metrics",
  "settings.users.scope.mcp.label": "MCP (tylko odczyt)",
  "settings.users.scope.mcp.can": "Odczytuje tylko przez serwer MCP",
  "settings.users.scope.stream.label": "Tylko odtwarzanie multimediów",
  "settings.users.scope.stream.can":
    "Odtwarza pliki multimedialne zadań, nic więcej",
  "settings.users.scope.widget.label": "Widżet panelu",
  "settings.users.scope.widget.can":
    "Odczytuje podsumowanie widżetu oraz listy kolejki i historii, nic więcej",
  "settings.users.ago.never": "nigdy",
  "settings.users.ago.now": "teraz",
  "settings.users.ago.minutes": "{n} min temu",
  "settings.users.ago.yesterday": "wczoraj",
  "settings.users.ago.days": "{n} d temu",
  "settings.users.signIn.tokenOnly": "Tylko token",
  "settings.users.signIn.passkey":
    "Klucz dostępu · {count, plural, one {# urządzenie} few {# urządzenia} many {# urządzeń} other {# urządzenia}}",
  "settings.users.signIn.passwordTotp": "Hasło + TOTP",
  "settings.users.signIn.password": "Hasło",
  "settings.users.changed.never": "Nigdy nie zmieniano",
  "settings.users.changed.today": "Zmieniono dzisiaj",
  "settings.users.changed.days":
    "Zmieniono {count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}} temu",
  "settings.signInDialogs.currentPassword": "Obecne hasło",
  "settings.signInDialogs.twoFactorCode": "Kod dwuskładnikowy",
  "settings.signInDialogs.addPasskey.title": "Dodaj klucz dostępu",
  "settings.signInDialogs.addPasskey.description":
    "Urządzenie poprosi o Touch ID, Windows Hello, PIN lub klucz bezpieczeństwa.",
  "settings.signInDialogs.createPasskey": "Utwórz klucz dostępu",
  "settings.signInDialogs.name": "Nazwa",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Aby odróżniać swoje klucze dostępu. Opcjonalnie.",
  "settings.signInDialogs.removePasskey.title": "Usunąć klucz dostępu {name}?",
  "settings.signInDialogs.removePasskey.description":
    "Wpisz hasło, aby potwierdzić. Nie będzie można się już nim logować.",
  "settings.signInDialogs.removePasskey": "Usuń klucz dostępu",
  "settings.signInDialogs.password.tooShort":
    "Nowe hasło musi mieć co najmniej 8 znaków",
  "settings.signInDialogs.password.mismatch": "Nowe hasła nie są zgodne",
  "settings.signInDialogs.changePassword": "Zmień hasło",
  "settings.signInDialogs.newPassword": "Nowe hasło",
  "settings.signInDialogs.confirmPassword": "Potwierdź nowe hasło",
  "settings.signInDialogs.codesCopied": "Skopiowano kody odzyskiwania",
  "settings.signInDialogs.codesCopyFailed":
    "Nie udało się skopiować kodów odzyskiwania",
  "settings.signInDialogs.recovery.title": "Zapisz kody odzyskiwania",
  "settings.signInDialogs.recovery.description":
    "Każdy kod loguje Cię raz, jeśli utracisz aplikację uwierzytelniającą. Są pokazywane tylko teraz.",
  "settings.signInDialogs.recovery.copy": "Kopiuj kody",
  "settings.signInDialogs.recovery.saved": "Zapisałem je",
  "settings.signInDialogs.recovery.aria": "Kody odzyskiwania",
  "settings.signInDialogs.enrol.title": "Włącz uwierzytelnianie dwuskładnikowe",
  "settings.signInDialogs.enrol.description":
    "Dodaj to konto do aplikacji uwierzytelniającej, a potem wpisz pokazywany przez nią kod.",
  "settings.signInDialogs.enrol.confirm": "Potwierdź kod",
  "settings.signInDialogs.enrol.start": "Start",
  "settings.signInDialogs.enrol.secret": "Sekret",
  "settings.signInDialogs.enrol.secret.hint":
    "Wpisz go w aplikacji uwierzytelniającej, jeśli nie możesz otworzyć linku poniżej.",
  "settings.signInDialogs.enrol.link": "Link konfiguracji (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Kod z aplikacji",
  "settings.signInDialogs.enrol.note":
    "Po haśle logowanie wymaga 6-cyfrowego kodu. Klucz dostępu nigdy go nie wymaga.",
  "settings.signInDialogs.disable.title":
    "Wyłączyć uwierzytelnianie dwuskładnikowe?",
  "settings.signInDialogs.disable.description":
    "Wpisz hasło, aby potwierdzić. Twoje kody odzyskiwania przestaną działać.",
  "settings.signInDialogs.disable.button": "Wyłącz",
  "settings.signInDialogs.password": "Hasło",
  "settings.usersBox.signIn.password": "Hasło",
  "settings.usersBox.signIn.token":
    "Tylko token: link dla wyświetlacza ściennego",
  "settings.usersBox.role.admin": "Administrator: zmienia wszystko",
  "settings.usersBox.role.viewer": "Przeglądający: widzi, nie może zmieniać",
  "settings.usersBox.enterUsername": "Wpisz nazwę użytkownika",
  "settings.usersBox.passwordTooShort": "Hasło musi mieć co najmniej 8 znaków",
  "settings.usersBox.invite.title": "Zaproś użytkownika",
  "settings.usersBox.invite.descriptionToken":
    "Przeglądający, który loguje się linkiem, a nie hasłem: dla wyświetlacza ściennego. Link dostajesz raz, po jego utworzeniu.",
  "settings.usersBox.invite.descriptionPassword":
    "Loguje się tym hasłem, a potem może dodać własny klucz dostępu.",
  "settings.usersBox.invite.createKiosk": "Utwórz kiosk",
  "settings.usersBox.invite.createUser": "Utwórz użytkownika",
  "settings.usersBox.username": "Nazwa użytkownika",
  "settings.usersBox.email": "E-mail",
  "settings.usersBox.email.optional": "Opcjonalnie",
  "settings.usersBox.signInField": "Logowanie",
  "settings.usersBox.role": "Rola",
  "settings.usersBox.role.tokenHint":
    "Konto tylko z tokenem jest zawsze przeglądającym",
  "settings.usersBox.initialPassword": "Hasło początkowe",
  "settings.usersBox.updated": "Zaktualizowano: {name}",
  "settings.usersBox.edit.title": "Edytuj: {name}",
  "settings.usersBox.resetPassword": "Zresetuj hasło",
  "settings.usersBox.resetPassword.hint":
    "Pozostaw puste, aby zachować obecne hasło. Wszystkie jego sesje się kończą.",
  "settings.usersBox.resetTotp": "Zresetuj uwierzytelnianie dwuskładnikowe",
  "settings.usersBox.resetTotp.hint":
    "Usuwa aplikację uwierzytelniającą i kody odzyskiwania; można ją skonfigurować ponownie.",
  "settings.usersBox.deleted": "Usunięto: {name}",
  "settings.usersBox.title": "Użytkownicy",
  "settings.usersBox.sub":
    "Przeglądający widzą wszystko i niczego nie zmieniają: bez wstrzymywania, dodawania i usuwania",
  "settings.usersBox.inviteButton": "Zaproś użytkownika",
  "settings.usersBox.what": "użytkownicy",
  "settings.usersBox.col.user": "Użytkownik",
  "settings.usersBox.col.role": "Rola",
  "settings.usersBox.col.signIn": "Logowanie",
  "settings.usersBox.col.lastActive": "Ostatnia aktywność",
  "settings.usersBox.col.actions": "Akcje",
  "settings.usersBox.badge.admin": "Administrator",
  "settings.usersBox.badge.viewer": "Przeglądający",
  "settings.usersBox.revoked": " · unieważniony",
  "settings.usersBox.now": "teraz",
  "settings.usersBox.editAria": "Edytuj: {name}",
  "settings.usersBox.moreAria": "Więcej dla: {name}",
  "settings.usersBox.rotateToken": "Zmień token",
  "settings.usersBox.revokeToken": "Unieważnij token",
  "settings.usersBox.deleteUser": "Usuń użytkownika",
  "settings.usersBox.invited": "Zaproszono: {name}",
  "settings.usersBox.delete.title": "Usunąć {name}?",
  "settings.usersBox.delete.body":
    "Nie będzie mógł się już logować, a jego sesje i klucze dostępu kończą się od razu.",
  "settings.storageSection.check.checking": "Sprawdzanie",
  "settings.storageSection.check.missing": "Brak",
  "settings.storageSection.check.notFolder": "To nie folder",
  "settings.storageSection.check.notWritable": "Brak możliwości zapisu",
  "settings.storageSection.check.writable": "Zapisywalny",
  "settings.storageSection.hint.free": "Wolne: {size}",
  "settings.storageSection.hint.sameAsComplete": "ten sam dysk co ukończone",
  "settings.storageSection.hint.differentFromComplete":
    "inny dysk niż ukończone",
  "settings.storageSection.hint.sameAsIncomplete":
    "ten sam dysk co niekompletne",
  "settings.storageSection.hint.differentFromIncomplete":
    "inny dysk niż niekompletne",
  "settings.storageSection.thresholdRule":
    "Wpisz udział, na przykład 8%, lub rozmiar, na przykład 20 GB, albo Wyłączone.",
  "settings.storageSection.factorRule":
    "Wpisz współczynnik od 1 do 10, na przykład 1,1.",
  "settings.storageSection.saved": "Zapisano ustawienia pamięci",
  "settings.storageSection.savedWithNote": "Zapisano, z uwagą",
  "settings.storageSection.what": "ustawienia pamięci",
  "settings.storageSection.sameDisk":
    "Ten sam dysk: ukończone zadania są przenoszone na miejsce",
  "settings.storageSection.differentDisk":
    "Inny dysk: ukończone zadania są kopiowane, sprawdzane, a potem publikowane",
  "settings.storageSection.runningKeep":
    "Trwające zadania zachowują {dirs}, dopóki się nie zakończą",
  "settings.storageSection.belowMinimum":
    "Poniżej minimum: trwające pobierania czekają na miejsce.",
  "settings.storageSection.lastScanFound":
    " Ostatnie skanowanie znalazło {count, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}}, {size}.",
  "settings.storageSection.lastScanNothing":
    " Ostatnie skanowanie nic nie znalazło.",
  "settings.storageSection.title": "Pamięć",
  "settings.storageSection.description":
    "Każdy folder jest sprawdzany pod kątem uprawnień i wolnego miejsca przy zapisie",
  "settings.storageSection.save.aria": "Zapisz pamięć",
  "settings.storageSection.incomplete": "Folder niekompletnych",
  "settings.storageSection.incomplete.hint":
    "Pobrania częściowe i praca naprawy",
  "settings.storageSection.complete": "Folder ukończonych",
  "settings.storageSection.complete.hint": "Zakończone pobrania",
  "settings.storageSection.pause": "Wstrzymaj przyjmowanie poniżej",
  "settings.storageSection.pause.hint":
    "Dla folderu niekompletnych; zadania czekają zamiast kończyć się niepowodzeniem",
  "settings.storageSection.pause.aria": "Próg wstrzymania",
  "settings.storageSection.reserve": "Rezerwa na rozpakowywanie",
  "settings.storageSection.reserve.hint":
    "Szacowana z rozmiarów archiwów; nieznane rozmiary liczone są jako {factor}×",
  "settings.storageSection.reserve.aria": "Rezerwa na rozpakowywanie",
  "settings.storageSection.orphans": "Czyść osierocone pliki",
  "settings.storageSection.orphans.hint":
    "Pliki, które nie należą do żadnego zadania, sprawdzane co tydzień; pokazywane przed usunięciem",
  "settings.storageSection.orphans.auto":
    "Usuwaj to, co znajdzie skanowanie, bez pytania",
  "settings.storageSection.unimported":
    "Ostrzegaj o wyniku, którego nikt nie zaimportował",
  "settings.storageSection.unimported.hint":
    "Minuty, przez które zakończone pobranie może zostać w swoim folderze, zanim zostanie oznaczone jako Nie zaimportowano i dostaniesz powiadomienie; 0 wyłącza. Liczą się tylko pobrania dodane przez inną aplikację.",
  "settings.storageSection.unimported.aria":
    "Minuty, po których wynik liczy się jako niezaimportowany",
  "settings.storageSection.unimported.rule":
    "Użyj całkowitej liczby minut od 0 do 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# pobranie} few {# pobrania} many {# pobrań} other {# pobrania}} ({size}) nie zaimportowano.",
  "settings.storageSection.unimported.show": "Pokaż w Historii",
  "settings.storageSection.owner": "Własność plików",
  "settings.storageSection.owner.hint":
    "Właściciel i tryb opublikowanych plików",
  "settings.storageSection.owner.cannotChange":
    "Ten proces nie może zmienić właściciela; stosowany jest tylko tryb.",
  "settings.storageSection.owner.aria": "Właściciel pliku",
  "settings.storageSection.mode.aria": "Tryb pliku",
  "settings.storageSettings.off": "Wyłączone",
  "settings.storageSettings.offWord": "wyłączone",
  "settings.watchSection.lastScan.never": "Jeszcze nie skanowano",
  "settings.watchSection.lastScan.added":
    "Dodano {added, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}} o {time}",
  "settings.watchSection.lastScan.addedRejected":
    "Dodano {added, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}} o {time}, odrzucono {failed, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}}",
  "settings.watchSection.what": "obserwowany folder",
  "settings.watchSection.intervalRule":
    "Wpisz całkowitą liczbę sekund od 1 do 3600.",
  "settings.watchSection.saved": "Zapisano obserwowany folder",
  "settings.watchSection.turnedOff": "Wyłączono obserwowany folder",
  "settings.watchSection.scan.added":
    "Dodano {count, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}}",
  "settings.watchSection.scan.failed":
    "Nie udało się dodać {count, plural, one {# pliku} few {# plików} many {# plików} other {# pliku}}.",
  "settings.watchSection.scan.error": "Skanowanie nie powiodło się",
  "settings.watchSection.title": "Obserwowany folder",
  "settings.watchSection.description":
    "Z tego folderu brane są pliki NZB (także spakowane lub skompresowane), pliki torrent, pliki .magnet, Metalinki i pliki z linkami (.url lub .txt, jeden adres w wierszu): są dodawane, a potem przenoszone do processed/. Plik, którego nie można dodać, trafia do failed/ razem z powodem. Pozostałe pliki zostają na miejscu",
  "settings.watchSection.save.aria": "Zapisz obserwowany folder",
  "settings.watchSection.fromConfig":
    "Folder pochodzi z konfiguracji kontenera, dopóki nie zapiszesz tu własnego",
  "settings.watchSection.folder": "Folder",
  "settings.watchSection.folder.hint":
    "Skanowany co {seconds} s. Pozostaw puste, aby wyłączyć obserwowanie",
  "settings.watchSection.folder.aria": "Obserwowany folder",
  "settings.watchSection.interval": "Interwał skanowania",
  "settings.watchSection.interval.hint":
    "Sekundy między skanowaniami, od 1 do 3600",
  "settings.watchSection.interval.aria": "Interwał skanowania w sekundach",
  "settings.watchSection.sub": "Kategoria z podfolderu",
  "settings.watchSection.sub.hint":
    "/watch/tv/x.torrent trafia do kategorii tv",
  "settings.watchSection.lastScan": "Ostatnie skanowanie",
  "settings.watchSection.scanNow": "Skanuj teraz",
  "settings.timeZoneField.currentTime": "Aktualny czas",
  "settings.timeZoneField.label": "Strefa czasowa",
  "settings.timeZoneField.choices": "Wybór: {label}",
  "settings.timeZoneField.none": "Żadna strefa nie pasuje",
  "settings.tokens.scope.stream.label": "Odtwarzanie multimediów",
  "settings.tokens.scope.stream.can":
    "Odtwarza pliki multimedialne zadań, nic więcej",
  "settings.tokens.scope.read.label": "Odczyt",
  "settings.tokens.scope.read.can": "Tylko odczyt",
  "settings.tokens.scope.write.label": "Odczyt i obsługa",
  "settings.tokens.scope.write.can": "Odczyt, dodawanie i sterowanie zadaniami",
  "settings.tokens.scope.admin.label": "Wszystko, co mogę",
  "settings.tokens.scope.admin.can": "Wszystko, co możesz",
  "settings.tokens.expiry.never": "Nigdy",
  "settings.tokens.expiry.30": "Za 30 dni",
  "settings.tokens.expiry.90": "Za 90 dni",
  "settings.tokens.expiry.365": "Za rok",
  "settings.unpackingPolicy.enc.fail": "Zakończ zadanie niepowodzeniem",
  "settings.unpackingPolicy.enc.pause": "Wstrzymaj i zapytaj mnie",
  "settings.unpackingPolicy.enc.continue":
    "Kontynuuj, opublikuj archiwum bez zmian",
  "settings.unpackingPolicy.dup.refuse":
    "Odrzuć dokładną kopię, dodaj podobne wydanie",
  "settings.unpackingPolicy.dup.allow": "Dodaj z notatką",
  "settings.unpackingPolicy.dup.pause": "Dodaj jako wstrzymane i zapytaj mnie",
  "settings.unpackingPolicy.dup.fail": "Dodaj jako nieudane",
  "settings.unpackingPolicy.dup.backup": "Zachowaj jako zapasowe",
  "settings.unpackingPolicy.mode.off": "Wyłączone",
  "settings.unpackingPolicy.mode.block": "Blokuj wymienione rozszerzenia",
  "settings.unpackingPolicy.mode.allow":
    "Zezwalaj tylko na wymienione rozszerzenia",
  "settings.unpackingPolicy.what": "ustawienia rozpakowywania",
  "settings.unpackingPolicy.revealFailed": "Nie udało się pokazać listy",
  "settings.unpackingPolicy.attemptsRule": "Wpisz liczbę od 1 do 100.",
  "settings.unpackingPolicy.saved.passwords": "Zapisano ustawienia haseł",
  "settings.unpackingPolicy.saved.duplicates": "Zapisano obsługę duplikatów",
  "settings.unpackingPolicy.saved.unwanted":
    "Zapisano ustawienia niechcianych plików",
  "settings.unpackingPolicy.save.aria": "Zapisz: {what}",
  "settings.unpackingPolicy.section.passwords":
    "ustawienia zaszyfrowanych archiwów",
  "settings.unpackingPolicy.section.unwanted": "ustawienia niechcianych plików",
  "settings.unpackingPolicy.section.duplicates": "obsługa duplikatów",
  "settings.unpackingPolicy.enc.title": "Zaszyfrowane archiwa",
  "settings.unpackingPolicy.enc.description":
    "Hasła z zadania, a potem z Twojej listy są próbowane po kolei; to, które działa, zostaje przy zadaniu",
  "settings.unpackingPolicy.list": "Lista haseł",
  "settings.unpackingPolicy.list.none":
    "Brak zapisanych haseł. Jedno w wierszu; przechowywane jako sekret i szyfrowane w kopiach zapasowych",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# hasło} few {# hasła} many {# haseł} other {# hasła}} przechowywane jako sekret i szyfrowane w kopiach zapasowych; pokazanie listy jest zapisywane w dzienniku audytu",
  "settings.unpackingPolicy.list.show": "Pokaż i edytuj",
  "settings.unpackingPolicy.list.label": "Hasła, jedno w wierszu",
  "settings.unpackingPolicy.list.aria": "Hasła",
  "settings.unpackingPolicy.tries": "Prób haseł na archiwum",
  "settings.unpackingPolicy.tries.hint":
    "Kończy się po tylu z Twojej listy i subskrybowanych list łącznie, które się do tego wliczają; hasło samego zadania nie jest liczone",
  "settings.passwordSources.what": "źródła list haseł",
  "settings.passwordSources.title": "Źródła list haseł",
  "settings.passwordSources.sub":
    "Listy haseł archiwów, które Gonzo pobiera dla Ciebie i próbuje po Twojej własnej liście. Zwykły tekst, jedno hasło w wierszu, # dla komentarzy, do {entries} haseł. Wliczają się do prób haseł na archiwum",
  "settings.passwordSources.viewer":
    "Tylko administratorzy mogą widzieć lub zmieniać źródła list haseł.",
  "settings.passwordSources.empty":
    "Brak źródeł. Gonzo nie dostarcza listy; dodaj adres https lub plik w folderze konfiguracji",
  "settings.passwordSources.add": "Dodaj źródło",
  "settings.passwordSources.refreshAll": "Odśwież wszystkie",
  "settings.passwordSources.refreshedAll": "Odświeżono listy haseł",
  "settings.passwordSources.refreshedAll.body":
    "Odświeżono {refreshed, plural, one {# źródło} few {# źródła} many {# źródeł} other {# źródła}}, niepowodzenia: {failed}, {added, plural, one {# nowe hasło} few {# nowe hasła} many {# nowych haseł} other {# nowego hasła}}",
  "settings.passwordSources.refreshAllFailed":
    "Nie udało się odświeżyć list haseł",
  "settings.passwordSources.col.source": "Źródło",
  "settings.passwordSources.col.interval": "Odświeżanie",
  "settings.passwordSources.col.passwords": "Hasła",
  "settings.passwordSources.col.lastFetch": "Ostatnie pobranie",
  "settings.passwordSources.col.on": "Wł.",
  "settings.passwordSources.col.actions": "Akcje",
  "settings.passwordSources.kind": "Rodzaj źródła",
  "settings.passwordSources.kind.url": "Adres internetowy",
  "settings.passwordSources.kind.file": "Plik w folderze konfiguracji",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "plik",
  "settings.passwordSources.interval": "Odświeżanie",
  "settings.passwordSources.interval.hourly": "Co godzinę",
  "settings.passwordSources.interval.6h": "Co 6 godzin",
  "settings.passwordSources.interval.daily": "Codziennie",
  "settings.passwordSources.interval.weekly": "Co tydzień",
  "settings.passwordSources.entries":
    "{count, plural, one {# hasło} few {# hasła} many {# haseł} other {# hasła}}",
  "settings.passwordSources.never": "Jeszcze nie pobrano",
  "settings.passwordSources.failed": "Niepowodzenie",
  "settings.passwordSources.enable.aria": "Używaj: {name}",
  "settings.passwordSources.refreshNow.aria": "Odśwież teraz: {name}",
  "settings.passwordSources.edit.aria": "Edytuj: {name}",
  "settings.passwordSources.refreshed": "Odświeżono: {name}",
  "settings.passwordSources.refreshFailed": "Nie odświeżono: {name}",
  "settings.passwordSources.changeFailed": "Nie udało się zmienić: {name}",
  "settings.passwordSources.retry":
    "Ponawiaj nieudane zadania, gdy odświeżenie doda hasła",
  "settings.passwordSources.retry.hint":
    "Domyślnie wyłączone. Po odświeżeniu, które dodało hasła, zadania, które w ciągu ostatnich 7 dni nie powiodły się, bo archiwum wymagało hasła, i nadal mają swoje pliki, są ponawiane raz",
  "settings.passwordSources.addTitle": "Dodaj źródło listy haseł",
  "settings.passwordSources.editTitle": "Edytuj: {name}",
  "settings.passwordSources.name.placeholder": "Moja lista haseł",
  "settings.passwordSources.address": "Adres",
  "settings.passwordSources.address.hint":
    "Tylko https. Ciąg zapytania jest przechowywany jako sekret i nigdy nie trafia do dziennika",
  "settings.passwordSources.address.hintStored":
    "Zapisany adres jest ukryty. Wpisz pełny adres, z ciągiem zapytania, aby go zmienić",
  "settings.passwordSources.headerName": "Nazwa nagłówka",
  "settings.passwordSources.headerName.hint":
    "Opcjonalnie, na przykład Authorization lub X-Token",
  "settings.passwordSources.headerValue": "Wartość nagłówka",
  "settings.passwordSources.headerValue.hint":
    "Przechowywana jako sekret i szyfrowana w kopiach zapasowych. Maskowanie tutaj to nie szyfrowanie",
  "settings.passwordSources.headerValue.hintStored":
    "Wartość jest zapisana. Wpisz nową, aby ją zastąpić",
  "settings.passwordSources.file": "Plik",
  "settings.passwordSources.file.hint":
    "Względem folderu konfiguracji ({dir}) lub ścieżka bezwzględna w nim. Przeglądanie wybiera folder; dodaj nazwę pliku",
  "settings.passwordSources.added": "Dodano źródło",
  "settings.passwordSources.saved": "Zapisano źródło",
  "settings.passwordSources.deleted": "Usunięto: {name}",
  "settings.passwordSources.deleteConfirm": "Usuń i zapomnij jego hasła",
  "settings.passwordSources.saveFailed": "Nie udało się zapisać źródła",
  "settings.unpackingPolicy.enc.when": "Gdy żadne hasło nie otwiera archiwum",
  "settings.unpackingPolicy.enc.when.hint":
    "Kategorie mogą wybrać własne w panelu Pamięć i kategorie. Nieudane zadania dostają powód encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Akcja dla zaszyfrowanych archiwów",
  "settings.unpackingPolicy.unw.title": "Niechciane pliki",
  "settings.unpackingPolicy.unw.description":
    "Sprawdzane względem nazw plików NZB przy dodawaniu zadania i ponownie względem wszystkiego, co rozpakowano z jego archiwów",
  "settings.unpackingPolicy.unw.list": "Lista rozszerzeń",
  "settings.unpackingPolicy.unw.list.hint":
    "Blokowanie odrzuca pliki z wymienionym rozszerzeniem; zezwalanie odrzuca każdy plik bez takiego",
  "settings.unpackingPolicy.unw.mode.aria": "Tryb niechcianych rozszerzeń",
  "settings.unpackingPolicy.unw.extensions": "Rozszerzenia",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Bez kropki, wielkość liter bez znaczenia; * i ? to symbole wieloznaczne, na przykład exe, scr lub r??. Pliki odzyskiwania nigdy nie są sprawdzane",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Gdy plik jest niechciany",
  "settings.unpackingPolicy.unw.when.off":
    "Nie ma efektu, gdy lista jest wyłączona",
  "settings.unpackingPolicy.unw.when.on":
    "Powód jest pokazany przy zadaniu. Wznowienie wstrzymanego zadania akceptuje plik",
  "settings.unpackingPolicy.unw.action.aria": "Akcja dla niechcianych plików",
  "settings.unpackingPolicy.dup.title": "Duplikaty",
  "settings.unpackingPolicy.dup.description":
    "Zadanie jest duplikatem zadania niezakończonego błędem ani nieanulowanego, gdy jest tym samym pobraniem (ten sam NZB, ten sam torrent według info hash lub ten sam adres webowy lub zdalny) albo ma tę samą nazwę i rozmiar, a jeśli nie jest odrzucane, także gdy jest tym samym filmem (tytuł i rok) lub odcinkiem (serial, sezon i odcinek lub data emisji). PROPER lub REPACK przechodzi raz",
  "settings.unpackingPolicy.dup.when": "Gdy zadanie jest duplikatem",
  "settings.unpackingPolicy.dup.when.hint":
    "Kategorie mogą wybrać własne w panelu Pamięć i kategorie. Powód i oryginał są pokazane przy zadaniu. Kopia zapasowa startuje, gdy oryginał się nie powiedzie. Aplikacje dodające zadania przez API SABnzbd dostają takie samo traktowanie",
  "settings.unpackingPolicy.dup.aria": "Akcja dla duplikatów",
  "settings.qr.tooLong": "Tekst jest za długi na kod QR ({max} bajtów).",
  "settings.webhooks.event.jobAdded": "Dodano zadanie",
  "settings.webhooks.event.jobCompleted": "Zadanie ukończone",
  "settings.webhooks.event.jobFailed": "Zadanie nie powiodło się",
  "settings.webhooks.event.jobNotImported": "Wynik nie został zaimportowany",
  "settings.webhooks.event.jobHeld": "Zadanie wstrzymane",
  "settings.webhooks.event.diskLow": "Mało miejsca na dysku",
  "settings.webhooks.event.serverDown": "Serwer niedostępny",
  "settings.webhooks.event.quotaLow": "Limit serwera",
  "settings.webhooks.event.queueFinished": "Kolejka zakończona",
  "settings.webhooks.event.queuePaused": "Kolejka wstrzymana",
  "settings.webhooks.event.queueResumed": "Kolejka wznowiona",
  "settings.webhooks.event.updateAvailable": "Dostępna aktualizacja",
  "settings.webhooks.event.backupUploadFailed":
    "Wysłanie kopii zapasowej nie powiodło się",
  "settings.webhooks.noEvents": "Brak zdarzeń",
  "settings.webhooks.notAHeader":
    "„{line}” nie jest nagłówkiem; zapisz go jako Nazwa: wartość.",
  "settings.webhooks.quietRule":
    "Użyj czasu 24-godzinnego, na przykład 23:00–07:00.",
  "settings.webhooks.device.browser": "Przeglądarka",
  "settings.webhooks.device.on": "{browser} na {os}",
  "settings.thirdParty.group.mediaServers": "Serwery multimediów",
  "settings.thirdParty.group.arr": "Aplikacje *arr",
  "settings.thirdParty.group.homeAutomation": "Automatyka domowa",
  "settings.thirdParty.group.custom": "Własne",
  "settings.thirdParty.trigger.test": "Test",
  "settings.thirdParty.noTriggers": "Brak wyzwalaczy",
  "settings.mqtt.summary":
    "Publikuje stan do brokera MQTT, z wykrywaniem Home Assistant, i przyjmuje polecenia wstrzymania, wznowienia i limitu prędkości",
  "settings.mqtt.does": "Publikuje stan, przyjmuje polecenia",
  "settings.mqtt.connectedAt": "Połączono {at}",
  "settings.mqtt.lostAt": "Brak połączenia {at}",
  "settings.mqtt.editor.hint":
    "Gonzo utrzymuje jedno połączenie z brokerem i publikuje stan w ustawionym interwale oraz od razu, gdy przełącza się między pobieraniem, wstrzymaniem i bezczynnością. Polecenia przychodzą na tematy poleceń tematu bazowego; historia wymienia każde z nich.",
  "settings.mqtt.test.hint":
    "Łączy się z brokerem z własnym ID klienta i niczego nie publikuje.",
  "settings.mqtt.trigger.connection": "Połączenie",
  "settings.mqtt.trigger.command": "Polecenie",
  "settings.mqtt.action.connected": "Połączono",
  "settings.mqtt.action.disconnected": "Brak połączenia",
  "settings.mqtt.action.pause": "Wstrzymaj (przycisk)",
  "settings.mqtt.action.resume": "Wznów (przycisk)",
  "settings.mqtt.action.downloads": "Przełącznik pobierania",
  "settings.mqtt.action.limit": "Limit prędkości (KiB/s)",
  "settings.mqtt.action.limitPercent": "Limit prędkości (udział w łączu)",
  "settings.mqtt.field.url.label": "Adres brokera",
  "settings.mqtt.field.url.help":
    "Schemat to mqtt, mqtts (TLS), ws lub wss. Domyślny port to 1883 dla mqtt, 8883 dla mqtts, 80 dla ws i 443 dla wss.",
  "settings.mqtt.field.username.label": "Nazwa użytkownika",
  "settings.mqtt.field.password.label": "Hasło",
  "settings.mqtt.field.password.help":
    "Przechowywane zaszyfrowane; nigdy więcej nie jest pokazywane.",
  "settings.mqtt.field.clientId.label": "ID klienta",
  "settings.mqtt.field.clientId.help": "Musi być unikalne na brokerze.",
  "settings.mqtt.field.baseTopic.label": "Temat bazowy",
  "settings.mqtt.field.baseTopic.help":
    "Stan trafia do <base>/state, polecenia do <base>/command/..., dostępność do <base>/availability.",
  "settings.mqtt.field.discovery.label": "Wiadomości wykrywania",
  "settings.mqtt.field.discovery.help":
    "Publikuje zachowywane konfiguracje encji w formacie wykrywania MQTT, aby system automatyki domowej sam znalazł czujniki, przełącznik i limit prędkości.",
  "settings.mqtt.field.discoveryPrefix.label": "Prefiks wykrywania",
  "settings.mqtt.field.discoveryPrefix.help":
    "Prefiks wykrywania Twojego systemu automatyki domowej.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Zachowuj wiadomości stanu",
  "settings.mqtt.field.retain.help":
    "Zachowuje ostatni stan na brokerze, aby nowy subskrybent widział go od razu.",
  "settings.mqtt.field.interval.label": "Publikuj co",
  "settings.mqtt.field.interval.help":
    "Stan jest też publikowany od razu, gdy przełącza się między pobieraniem, wstrzymaniem i bezczynnością.",
  "settings.mqtt.field.tlsVerify.label": "Sprawdzanie certyfikatu TLS",
  "settings.mqtt.field.tlsVerify.help": "Dotyczy mqtts:// i wss://.",
  "settings.mqtt.field.tlsCaFile.label": "Plik certyfikatu CA",
  "settings.mqtt.field.tlsCaFile.help":
    "Tylko dla brokera, którego certyfikat podpisał prywatny urząd: plik PEM z certyfikatem tego urzędu.",
  "settings.mqtt.option.yes": "Tak",
  "settings.mqtt.option.no": "Nie",
  "settings.mqtt.option.qos0": "0, co najwyżej raz",
  "settings.mqtt.option.qos1": "1, co najmniej raz",
  "settings.mqtt.option.qos2": "2, dokładnie raz",
  "settings.mqtt.option.interval5": "5 sekund",
  "settings.mqtt.option.interval10": "10 sekund",
  "settings.mqtt.option.interval30": "30 sekund",
  "settings.mqtt.option.interval60": "60 sekund",
  "settings.mqtt.option.verify": "Weryfikuj certyfikat i nazwę hosta",
  "settings.mqtt.option.insecure": "Nie weryfikuj (niezalecane)",
  "settings.thirdParty.rule": "{action}, gdy {trigger}",
  "settings.thirdPartyCard.never": "Nigdy",
  "settings.thirdPartyCard.error": "błąd",
  "settings.thirdPartyCard.retrying": "{code} · ponawianie {at}",
  "settings.thirdPartyCard.failed": "{code} · niepowodzenie {at}",
  "settings.thirdPartyCard.add.title": "Dodaj integrację",
  "settings.thirdPartyCard.add.description":
    "Wybierz aplikację, z którą ma rozmawiać Gonzo.",
  "settings.thirdPartyCard.toggleFailed": "Nie udało się zmienić: {name}",
  "settings.thirdPartyCard.test.reachable": "{name} jest osiągalny",
  "settings.thirdPartyCard.test.reachableInfo": "{name} jest osiągalny: {info}",
  "settings.thirdPartyCard.test.sent": "Wysłano zdarzenie testowe do: {name}",
  "settings.thirdPartyCard.test.body": "{ms} ms. Jest w historii uruchomień.",
  "settings.thirdPartyCard.test.failed": "Test nie powiódł się: {name}",
  "settings.thirdPartyCard.test.noAnswer": "Brak odpowiedzi.",
  "settings.thirdPartyCard.test.error": "Nie udało się przetestować: {name}",
  "settings.thirdPartyCard.what": "integracje",
  "settings.thirdPartyCard.title": "Integracje zewnętrzne",
  "settings.thirdPartyCard.sub":
    "Połącz aplikacje wokół Gonzo: informuje je, gdy pobieranie jest gotowe, lub wywołuje dowolny adres URL. Gonzo wywołuje ich API; nigdy nie uruchamia kodu.",
  "settings.thirdPartyCard.add": "Dodaj integrację",
  "settings.thirdPartyCard.empty":
    "Brak integracji. Dodaj Sonarr, Plex, Jellyfin, Home Assistant lub własny webhook, aby aplikacja reagowała po zakończeniu zadania.",
  "settings.thirdPartyCard.caption": "Integracje",
  "settings.thirdPartyCard.col.name": "Nazwa",
  "settings.thirdPartyCard.col.does": "Co robi",
  "settings.thirdPartyCard.col.last": "Ostatnie uruchomienie",
  "settings.thirdPartyCard.col.on": "Wł.",
  "settings.thirdPartyCard.col.actions": "Akcje",
  "settings.thirdPartyCard.enableAria": "Włącz: {name}",
  "settings.thirdPartyCard.testAria": "Testuj: {name}",
  "settings.thirdPartyCard.editAria": "Edytuj: {name}",
  "settings.thirdPartyRuns.queued": "Zakolejkowano do ponownego uruchomienia.",
  "settings.thirdPartyRuns.connectionTest": "Test połączenia",
  "settings.thirdPartyRuns.title": "Historia dostarczeń",
  "settings.thirdPartyRuns.description":
    "Każde uruchomienie akcji, jeden wiersz na próbę, od najnowszych",
  "settings.thirdPartyRuns.footerNote":
    "Adresy pokazują tylko host i ścieżkę; tokeny, parametry zapytania i sekrety nie są nigdy zachowywane.",
  "settings.thirdPartyRuns.filter.integration": "Integracja",
  "settings.thirdPartyRuns.filter.allIntegrations": "Wszystkie integracje",
  "settings.thirdPartyRuns.filter.trigger": "Wyzwalacz",
  "settings.thirdPartyRuns.filter.allTriggers": "Wszystkie wyzwalacze",
  "settings.thirdPartyRuns.filter.result": "Wynik",
  "settings.thirdPartyRuns.filter.allResults": "Wszystkie wyniki",
  "settings.thirdPartyRuns.empty.filtered":
    "Żadne uruchomienie nie pasuje do tych filtrów.",
  "settings.thirdPartyRuns.empty.none":
    "Żadna integracja jeszcze się nie uruchomiła.",
  "settings.thirdPartyRuns.caption": "Uruchomienia integracji",
  "settings.thirdPartyRuns.col.when": "Kiedy",
  "settings.thirdPartyRuns.col.app": "Aplikacja",
  "settings.thirdPartyRuns.col.trigger": "Wyzwalacz",
  "settings.thirdPartyRuns.col.action": "Akcja",
  "settings.thirdPartyRuns.col.request": "Żądanie",
  "settings.thirdPartyRuns.col.result": "Wynik",
  "settings.thirdPartyRuns.col.took": "Czas",
  "settings.thirdPartyRuns.col.attempt": "Próba",
  "settings.thirdPartyRuns.col.actions": "Akcje",
  "settings.thirdPartyRuns.signed": "podpisane",
  "settings.thirdPartyRuns.detailsAria": "Szczegóły uruchomienia z {time}",
  "settings.thirdPartyRuns.details": "Szczegóły",
  "settings.thirdPartyRuns.rerunAria": "Uruchom ponownie: {name}",
  "settings.thirdPartyRuns.rerun": "Uruchom ponownie",
  "settings.thirdPartyRuns.requestBody": "Treść żądania",
  "settings.thirdPartyRuns.response": "Odpowiedź",
  "settings.thirdPartyRuns.none": "(brak)",
  "settings.thirdPartyRuns.loadMore": "Załaduj więcej",
  "settings.keys.main.label": "Pełny klucz API",
  "settings.keys.main.what":
    "Pełny dostęp: kolejka, historia, dodawanie, usuwanie",
  "settings.keys.main.aria": "Klucz API",
  "settings.keys.nzb.label": "Klucz NZB",
  "settings.keys.nzb.what":
    "Tylko dodawanie; bezpieczny dla indeksatorów i rozszerzeń przeglądarki",
  "settings.keys.nzb.aria": "Klucz NZB",
  "settings.keys.showFailed": "Nie udało się pokazać klucza: {scope}",
  "settings.keys.copied": "Skopiowano klucz",
  "settings.keys.copyFailed": "Nie udało się skopiować",
  "settings.keys.copyFailed.body": "Pokaż klucz i skopiuj go ręcznie.",
  "settings.keys.regenerated": "Wygenerowano ponownie: {label}",
  "settings.keys.regenerated.body":
    "Zaktualizuj każde narzędzie, które używało starego.",
  "settings.keys.regenerateFailed": "Nie udało się wygenerować klucza ponownie",
  "settings.keys.regenerate.title": "Wygenerować ponownie: {label}?",
  "settings.keys.regenerate.button": "Wygeneruj klucz ponownie",
  "settings.keys.regenerate.body":
    "Obecny klucz przestaje działać od razu. Każde narzędzie, które go używa, musi dostać nowy klucz.",
  "settings.keys.unknownLabel": "Klucz: {scope}",
  "settings.keys.reveal": "Odsłoń: {name}",
  "settings.keys.hide": "Ukryj: {name}",
  "settings.keys.copy": "Kopiuj: {name}",
  "settings.keys.regenerate": "Wygeneruj ponownie: {name}",
  "settings.thirdPartyEditor.secret.stored": "Zapisano sekret {name}",
  "settings.thirdPartyEditor.secret.stored.body":
    "Odwołuj się do niego w nagłówku jako {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "Nie udało się usunąć: {name}",
  "settings.thirdPartyEditor.secret.legend": "Sekrety dla nagłówków",
  "settings.thirdPartyEditor.secret.hint":
    "Odwołuj się do sekretu w nagłówku jako {ref}. Wartości są przechowywane i nigdy więcej nie pokazywane.",
  "settings.thirdPartyEditor.secret.usedHere": "używany przez ten webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "używany przez {count, plural, one {# webhook} few {# webhooki} many {# webhooków} other {# webhooka}}",
  "settings.thirdPartyEditor.secret.unused": "nieużywany",
  "settings.thirdPartyEditor.secret.deleteAria": "Usuń sekret {name}",
  "settings.thirdPartyEditor.secret.name": "Nazwa sekretu",
  "settings.thirdPartyEditor.secret.value": "Wartość sekretu",
  "settings.thirdPartyEditor.secret.store": "Zapisz sekret",
  "settings.thirdPartyEditor.field.stored":
    "Zapisane. Wpisz nową wartość, aby je zastąpić.",
  "settings.thirdPartyEditor.field.optional": "Opcjonalnie.",
  "settings.thirdPartyEditor.title.add": "Dodaj: {app}",
  "settings.thirdPartyEditor.title.edit": "Edytuj: {app} · {name}",
  "settings.thirdPartyEditor.added": "Dodano integrację",
  "settings.thirdPartyEditor.saved": "Zapisano integrację",
  "settings.thirdPartyEditor.deleted": "Usunięto: {name}",
  "settings.thirdPartyEditor.saveFailed": "Nie udało się zapisać integracji",
  "settings.thirdPartyEditor.name": "Nazwa",
  "settings.thirdPartyEditor.method": "Metoda",
  "settings.thirdPartyEditor.method.get":
    "Wysyła pola ładunku jako parametry zapytania",
  "settings.thirdPartyEditor.signing": "Tajny klucz podpisu (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Wysyłany jako X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Tylko te kategorie",
  "settings.thirdPartyEditor.categories.hint":
    "Pozostaw puste dla każdej kategorii.",
  "settings.thirdPartyEditor.triggers": "Wyzwalacze",
  "settings.thirdPartyEditor.rules.legend": "Gdy to się dzieje, zrób to",
  "settings.thirdPartyEditor.rules.none":
    "Brak wyzwalaczy. Dodaj jeden, aby {app} coś robił.",
  "settings.thirdPartyEditor.rules.action": "Akcja {n}",
  "settings.thirdPartyEditor.rules.trigger": "Wyzwalacz {n}",
  "settings.thirdPartyEditor.rules.remove": "Usuń regułę {n}",
  "settings.thirdPartyEditor.rules.calls": "Wywołuje",
  "settings.thirdPartyEditor.rules.add": "Dodaj wyzwalacz",
  "settings.thirdPartyEditor.headers": "Nagłówki",
  "settings.thirdPartyEditor.headers.hint":
    "Jeden w wierszu, Nazwa: wartość. Wartością może być {ref}.",
  "settings.thirdPartyEditor.payload": "Szablon ładunku (opcjonalnie)",
  "settings.thirdPartyEditor.payload.hint":
    "Pozostaw puste, aby wysłać domyślny JSON pokazany poniżej.",
  "settings.thirdPartyEditor.payload.title": "ładunek · {event}",
  "settings.thirdPartyEditor.testConnection": "Testuj połączenie",
  "settings.thirdPartyEditor.test.custom": "Wysyła przykładowe zdarzenie.",
  "settings.thirdPartyEditor.test.reads":
    "Odczytuje {call}; niczego nie zmienia.",
  "settings.thirdPartyEditor.docs": "Dokumentacja API: {app}",
  "settings.thirdPartyEditor.result.connected": "Połączono",
  "settings.thirdPartyEditor.result.connectedInfo": "Połączono · {info}",
  "settings.thirdPartyEditor.result.sent": "Wysłano",
  "settings.thirdPartyEditor.result.failed": "Test nie powiódł się",
  "settings.thirdPartyEditor.result.works":
    "Adres i dane uwierzytelniające działają.",
  "settings.thirdPartyEditor.result.eventSent": "Wysłano zdarzenie testowe.",
  "settings.usersBox.role.user":
    "Użytkownik: dodaje własne pobrania i nimi zarządza",
  "settings.usersBox.badge.user": "Użytkownik",
  "settings.usersBox.categories": "Kategorie, których może używać",
  "settings.usersBox.categories.hint":
    "Pobrania trafiają do folderu ich kategorii, więc to Ty decydujesz, gdzie lądują pliki użytkownika.",
  "settings.usersBox.categories.default": "Bez kategorii (domyślna)",
  "settings.usersBox.categories.none":
    "Gdy nic nie jest zaznaczone, ten użytkownik nie może dodać pobrania.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Brak kategorii} one {# kategoria} few {# kategorie} many {# kategorii} other {# kategorii}}",
  "settings.quota.title": "Limit pobierania",
  "settings.quota.sub":
    "Bajty, które użytkownik może pobrać w ciągu dnia, tygodnia lub miesiąca, liczone w strefie {zone}. Zadanie, które by się nie zmieściło, zostaje w kolejce i jest wstrzymane z podaniem powodu; startuje, gdy limit się odnowi lub gdy zdejmiesz wstrzymanie. Waga określa udział użytkownika w kolejkach, gdy kolejność jest według użytkownika.",
  "settings.quota.what": "limity pobierania",
  "settings.quota.mine": "Twój limit pobierania",
  "settings.quota.mineSub":
    "To, co pobrano w tym okresie. Twoje zadania są wstrzymywane, gdy limit się wyczerpie.",
  "settings.quota.mineFigures":
    "Waga priorytetu {weight}, zadań naraz: {jobs}.",
  "settings.quota.daysAria": "Bajty pobrane w każdym z ostatnich 30 dni",
  "settings.quota.period": "Odnawia się co",
  "settings.quota.period.day": "Dzień",
  "settings.quota.period.week": "Tydzień",
  "settings.quota.period.month": "Miesiąc",
  "settings.quota.per.day": "dziennie",
  "settings.quota.per.week": "tygodniowo",
  "settings.quota.per.month": "miesięcznie",
  "settings.quota.allowanceGb": "Limit (GB)",
  "settings.quota.jobsAtOnce": "Zadania naraz",
  "settings.quota.weight": "Waga priorytetu (od 1 do 100)",
  "settings.quota.none": "Brak",
  "settings.quota.noLimit": "Bez limitu",
  "settings.quota.noAllowance": "Brak limitu: pobieranie nie jest ograniczone.",
  "settings.quota.usedOf": "{used} z {total} {per}",
  "settings.quota.renews": "Odnawia się {when}.",
  "settings.quota.held": "Wstrzymane",
  "settings.quota.lifted": "Wstrzymanie zdjęte",
  "settings.quota.badAllowance":
    "Wpisz limit jako liczbę gigabajtów lub pozostaw puste, aby go nie było.",
  "settings.quota.badJobs": "Wpisz liczbę zadań od 0 do 1000.",
  "settings.quota.badWeight": "Wpisz wagę od 1 do 100.",
  "settings.quota.saved": "Zapisano limit: {name}",
  "settings.quota.liftedToast": "Zdjęto wstrzymanie dla {name} w tym okresie",
  "settings.quota.restoredToast": "Przywrócono wstrzymanie dla {name}",
  "settings.quota.groupFor": "Limit pobierania: {name}",
  "settings.quota.save": "Zapisz: {name}",
  "settings.quota.lift": "Zdejmij wstrzymanie: {name}",
  "settings.quota.restore": "Przywróć wstrzymanie: {name}",
  "settings.quota.remove": "Usuń limity: {name}",
  "settings.webhooks.event.debridPremium": "Wygasanie premium debrid",
  "settings.webhooks.event.seedingGoal": "Osiągnięto cel seedowania",
  "settings.webhooks.event.killSwitch": "Wyłącznik awaryjny torrentów",
} satisfies Record<keyof typeof settingsC, string>;
