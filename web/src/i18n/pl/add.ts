import type { add } from "../en/add.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plAdd = {
  "add.toast.added":
    "Dodano do kolejki {count, plural, one {# pobranie} few {# pobrania} many {# pobrań} other {# pobrania}}{paused, select, yes {, wstrzymane} other {}}{refused, plural, =0 {} one {; # NZB z archiwów odrzucono jako duplikat} few {; # NZB z archiwów odrzucono jako duplikaty} many {; # NZB z archiwów odrzucono jako duplikaty} other {; # NZB z archiwów odrzucono jako duplikaty}}.",
  "add.priority.force": "Wymuś",
  "add.priority.high": "Wysoki",
  "add.priority.normal": "Normalny",
  "add.priority.low": "Niski",
  "add.pp.downloadOnly": "Tylko pobierz",
  "add.pp.repairOnly": "Tylko napraw",
  "add.pp.repairExtract": "Napraw i rozpakuj",
  "add.pp.repairExtractDelete": "Napraw, rozpakuj i usuń archiwa",
  "add.ppWords.downloadOnly": "tylko pobieranie",
  "add.ppWords.repair": "naprawa",
  "add.ppWords.repairExtract": "naprawa, rozpakowanie",
  "add.ppWords.repairExtractDelete": "naprawa, rozpakowanie, usunięcie",
  "add.dup.alreadyDownloaded": "Już pobrano {when}",
  "add.dup.alreadyQueued": "Już w kolejce",
  "add.dup.byHash": "według skrótu NZB",
  "add.dup.byName": "według nazwy",
  "add.dup.whenToday": "dziś o {time}",
  "add.dup.whenOn": "dnia {date}",
  "add.dup.matchesHistory":
    "{name} pasuje do zadania ukończonego {when} ({how}).",
  "add.dup.matchesQueue":
    "{name} pasuje do zadania {job}, które jest w kolejce ({how}).",
  "add.smart.action.refuse":
    "dodane jak zwykle, ponieważ odrzucane są tylko dokładne kopie",
  "add.smart.action.allow": "dodane z notatką wskazującą oryginał",
  "add.smart.action.pause": "dodane jako wstrzymane do czasu Twojej decyzji",
  "add.smart.action.fail": "nie zostanie pobrane: dodane jako nieudane",
  "add.smart.action.backup":
    "dodane jako wstrzymane; ruszy, jeśli oryginał się nie powiedzie",
  "add.smart.inHistory": "w historii",
  "add.smart.inQueue": "w kolejce",
  "add.smart.note":
    "To samo wydanie ({detail}) co {job} ({where}). Zostanie ono: {action}.",
  "add.dialog.tooMany":
    "Jedno żądanie przyjmuje najwyżej {max} plików i adresów URL; zmieści się jeszcze {room}.",
  "add.dialog.urlEmpty":
    "Wpisz jeden link w wierszu: adres URL http lub https albo link magnet",
  "add.dialog.urlBad": "To nie jest adres URL ani link magnet: {url}",
  "add.dialog.descriptionEmpty":
    "Dodaj pliki i linki dowolnego protokołu: Usenet, BitTorrent, web, pliki zdalne lub debrid",
  "add.dialog.checking": "Sprawdzanie duplikatów…",
  "add.dialog.ready":
    "Gotowe: {count, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}} · {size}",
  "add.dialog.categoryDefaultWith": "Domyślne kategorii: {level}",
  "add.dialog.categoryDefault": "Domyślne kategorii",
  "add.dialog.title": "Dodaj pobieranie",
  "add.kind.unsupportedNote":
    "Pobrania typu {kinds} nie są jeszcze obsługiwane. Usuń je, aby dodać resztę.",
  "add.kind.notSupported": "Jeszcze nieobsługiwany",
  "add.kind.remote": "Plik zdalny",
  "add.kind.viaDebrid": "{kind} przez debrid",
  "add.row.debrid": "Wyślij do usługi debrid",
  "add.row.debrid.hint":
    "Usługa debrid pobiera link, torrent lub link magnet po swojej stronie, a Gonzo pobiera stamtąd wynik.",
  "add.row.sequential": "Pobieraj po kolei",
  "add.row.sequential.hint":
    "Pobiera fragmenty po kolei, aby film można było oglądać w trakcie pobierania. Może to być wolniejsze.",
  "add.form.debrid": "Konto debrid",
  "add.form.debrid.byCategory": "Zgodnie z kategorią",
  "add.form.debrid.hint":
    "Konto, które pobiera to, co wysłano do debrid. Torrenty kategorii, która wysyła je na konto, trafiają tam bez pytania.",
  "add.kind.http": "Plik sieciowy",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Link do pliku, który nie jest NZB, na przykład archiwum, obrazu dysku lub filmu, zaczyna jako plik sieciowy. Zmień to w jego wierszu, jeśli to nieprawda.",
  "add.row.webFile": "Pobierz jako plik sieciowy",
  "add.row.webFile.hint":
    "Pobiera link w niezmienionej postaci, bez odczytywania go jako NZB.",
  "add.row.checksumFor.aria": "Suma kontrolna {name}",
  "add.row.checksum.placeholder": "Suma kontrolna, opcjonalna (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB z adresu URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Dodaj jako wstrzymane",
  "add.dialog.addCount":
    "{count, plural, one {Dodaj # pobranie} few {Dodaj # pobrania} many {Dodaj # pobrań} other {Dodaj # pobrania}}",
  "add.dialog.couldNotAdd": "Nie udało się dodać pobrań",
  "add.dropzone.browse": "przeglądaj",
  "add.dropzone.files.aria": "Pliki do pobrania",
  "add.url.label": "Adresy URL i linki magnet",
  "add.url.hint":
    "Jeden link w wierszu: link internetowy, link magnet, adres pliku .torrent lub ścieżka zdalna. Torrent jest porównywany z zadaniami według info hash, link internetowy lub zdalny według adresu; link NZB tylko według nazwy, bo jest pobierany dopiero przy dodawaniu zadania.",
  "add.url.add": "Dodaj adresy URL",
  "add.paste.name.placeholder": "wklejony",
  "add.list.aria": "Pliki do dodania",
  "add.row.couldNotCheck": "Nie udało się sprawdzić: {error}",
  "add.row.healthErrorAdd": "{error}. Nadal możesz go dodać.",
  "add.row.fetchedWhenAdded": "pobierany przy dodawaniu",
  "add.row.entries":
    "{count, plural, one {# NZB, po jednym zadaniu} few {# NZB, po jednym zadaniu} many {# NZB, po jednym zadaniu} other {# NZB, po jednym zadaniu}}",
  "add.row.checking": "sprawdzanie…",
  "add.row.categoryGuess": "przypuszczalna kategoria: {category}",
  "add.row.noGuess": "brak przypuszczalnej kategorii",
  "add.row.categoryFor.aria": "Kategoria dla: {name}",
  "add.row.categorySame": "Taka sama ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Priorytet dla: {name}",
  "add.row.priorityDefault": "Domyślny",
  "add.row.entriesIn.aria": "NZB w: {name}",
  "add.row.entryDuplicate": "duplikat zadania z kolejki lub historii",
  "add.row.remove.aria": "Usuń plik {name}",
  "add.badge.checking": "Sprawdzanie",
  "add.badge.notNzb": "To nie jest NZB",
  "add.badge.addingAgain": "Dodawany ponownie",
  "add.badge.repeated": "Powtórzony na tej liście",
  "add.badge.health": "Kondycja {pct}",
  "add.badge.valid": "Prawidłowy NZB",
  "add.dups.title":
    "{count, plural, one {# duplikat} few {# duplikaty} many {# duplikatów} other {# duplikatu}}",
  "add.dups.addAnyway": "Dodaj mimo to",
  "add.dups.twice": "{name} występuje na tej liście dwa razy.",
  "add.dups.skippedOne": "Zostanie pominięty, chyba że dodasz go mimo to.",
  "add.dups.skippedMany": "Zostaną pominięte, chyba że dodasz je mimo to.",
  "add.forced.title":
    "{count, plural, one {Zostanie dodany # duplikat} few {Zostaną dodane # duplikaty} many {Zostanie dodanych # duplikatów} other {Zostanie dodanych # duplikatów}}",
  "add.forced.skip": "Pomiń",
  "add.forced.body": "Zostaną dodane, mimo że to samo pobranie już istnieje.",
  "add.form.category": "Kategoria",
  "add.form.categoryAuto": "Auto z nazwy",
  "add.form.categoryHint": "Auto używa przypuszczenia dla każdego pliku",
  "add.form.postProcessing": "Przetwarzanie końcowe",
  "add.form.priority": "Priorytet",
  "add.form.password": "Hasło archiwum",
  "add.form.password.placeholder": "Puste użyje hasła zapisanego w NZB",
  "add.form.password.hint": "Odczytywane też ze znacznika {tag} w nazwie pliku",
  "add.advanced.title": "Zaawansowane",
  "add.advanced.meta":
    "{count, plural, one {# opcja} few {# opcje} many {# opcji} other {# opcji}}",
  "add.advanced.rename": "Zmień nazwę zadania",
  "add.advanced.renameMany":
    "Zmiana nazwy działa, gdy dodawane jest jedno pobranie",
  "add.advanced.renameOne": "Pozostaw puste, aby użyć nazwy pliku",
  "add.advanced.outputDir": "Własny folder wyjściowy",
  "add.advanced.outputDir.placeholder": "Folder kategorii",
  "add.advanced.outputDirUnder": "W {dir}; dotyczy każdego pliku",
  "add.advanced.outputDirUnderComplete":
    "W folderze ukończonych; dotyczy każdego pliku",
  "add.advanced.startPaused": "Zacznij od wstrzymania",
  "add.advanced.startPaused.hint": "Zadania czekają w kolejce, aż je wznowisz",
  "add.tabs.links": "Lista linków",
  "add.links.label": "Linki",
  "add.links.hint":
    "Jeden link http lub https w wierszu, najwyżej {max}. Puste wiersze i wiersze zaczynające się od # są pomijane. Każdy link staje się osobnym zadaniem, z opcjami poniżej dla wszystkich.",
  "add.links.file": "Wybierz plik .txt",
  "add.links.file.aria": "Plik tekstowy z linkami",
  "add.links.fileTooLarge": "Ten plik jest za duży na listę linków.",
  "add.links.fileUnreadable": "Nie udało się odczytać pliku.",
  "add.links.count":
    "{count, plural, one {# link} few {# linki} many {# linków} other {# linku}}",
  "add.links.tooMany":
    "Linków: {count}; lista przyjmuje najwyżej {max}. Podziel ją na dwie.",
  "add.links.description.empty": "Wklej linki lub wybierz plik .txt",
  "add.links.description.ready":
    "Gotowe: {count, plural, one {# link} few {# linki} many {# linków} other {# linku}}",
  "add.links.description.working":
    "Pobieranie i sprawdzanie: {count, plural, one {# link} few {# linki} many {# linków} other {# linku}}…",
  "add.links.description.done": "Dodano: {added}, pominięto: {skipped}",
  "add.links.addCount":
    "{count, plural, one {Dodaj # link} few {Dodaj # linki} many {Dodaj # linków} other {Dodaj # linku}}",
  "add.links.adding": "Dodawanie…",
  "add.links.back": "Wróć do listy",
  "add.links.done": "Gotowe",
  "add.links.result.aria": "Wynik dla każdego linku",
  "add.links.summary":
    "{added, plural, =0 {Nic nie dodano} one {Dodano # zadanie} few {Dodano # zadania} many {Dodano # zadań} other {Dodano # zadania}}; {skipped, plural, =0 {żaden wiersz nie został pominięty} one {pominięto # wiersz} few {pominięto # wiersze} many {pominięto # wierszy} other {pominięto # wiersza}} (duplikaty: {duplicates}, nieprawidłowe: {invalid}, jeszcze nieobsługiwane: {unsupported}).",
  "add.links.status.added": "Dodano",
  "add.links.status.duplicate": "Pominięto, duplikat",
  "add.links.status.duplicateAdded": "Dodano, duplikat",
  "add.links.status.invalid": "Nieprawidłowy",
  "add.links.status.unsupported": "Jeszcze nieobsługiwany",
  "add.links.unsupportedHint":
    "Linki magnet i pliki torrent wymagają pobierania torrentów lub konta debrid, które je przyjmie.",
  "add.links.dup.repeat": "Ten sam link co we wcześniejszym wierszu",
  "add.links.dup.refuse": "Pominięto: kopia {name}",
  "add.links.dup.allow": "Dodano mimo to: kopia {name}",
  "add.links.dup.pause": "Dodano jako wstrzymane: kopia {name}",
  "add.links.dup.fail": "Dodano jako nieudane: kopia {name}",
  "add.links.dup.backup": "Dodano jako zapasowe dla {name}",
  "add.share.title": "Udostępniono w Gonzo",
  "add.share.body":
    "Nic nie zostanie dodane, dopóki tego tutaj nie potwierdzisz. Najpierw sprawdź, co zostało udostępnione.",
  "add.share.unsupported":
    "{count, plural, one {Pominięto # udostępnioną pozycję} few {Pominięto # udostępnione pozycje} many {Pominięto # udostępnionych pozycji} other {Pominięto # udostępnionej pozycji}}: Gonzo przyjmuje pliki NZB i torrent oraz linki http, https lub magnet.",
  "add.share.empty":
    "Nic z udostępnionych treści nie dało się dodać: Gonzo przyjmuje pliki NZB i torrent oraz linki http, https lub magnet.",
  "add.files.loadingFile": "Odczytywanie listy plików…",
  "add.files.loadingMagnet":
    "Oczekiwanie na listę plików z roju. Może to potrwać do 3 minut.",
  "add.files.descriptionWaiting": "Oczekiwanie na listę plików torrenta…",
  "add.files.skip": "Dodaj bez wybierania plików",
  "add.files.skipped":
    "Bez wyboru plików: brane są wszystkie pliki z wyjątkiem tych, które pomijają reguły niechcianych rozszerzeń.",
  "add.files.held":
    "Sieć torrentów jest niedostępna ({reason}), więc listy plików nie można teraz pobrać.",
  "add.files.timeout": "Lista plików z roju nie dotarła na czas.",
  "add.files.failed": "Nie udało się odczytać listy plików: {error}",
  "add.files.fallback":
    "Dodanie bierze wszystkie pliki z wyjątkiem tych, które pomijają reguły niechcianych rozszerzeń.",
  "add.files.retry": "Spróbuj ponownie",
  "add.files.selectAll": "Zaznacz wszystko",
  "add.files.selectNone": "Odznacz wszystko",
  "add.files.summary":
    "Zaznaczono {selected} z {total, plural, one {# pliku} few {# plików} many {# plików} other {# pliku}} · {selectedSize} z {totalSize}",
  "add.files.none": "Zaznacz co najmniej jeden plik, aby dodać ten torrent.",
  "add.files.unwanted.block":
    "{count, plural, one {# plik jest odznaczony} few {# pliki są odznaczone} many {# plików jest odznaczonych} other {# pliku jest odznaczonych}}, ponieważ rozszerzenie jest na liście blokad ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# plik jest odznaczony} few {# pliki są odznaczone} many {# plików jest odznaczonych} other {# pliku jest odznaczonych}}, ponieważ rozszerzenia nie ma na liście dozwolonych ({extensions}): {names}",
  "add.files.show": "Pokaż {name}",
  "add.files.hide": "Ukryj {name}",
  "add.files.select.aria": "Zaznacz {name}",
  "add.files.tree.aria": "Pliki: {name}",
  "add.dup.byInfoHash": "według info hash",
  "add.dup.byUrl": "według adresu",
  "add.badge.ready": "Gotowe",
  "add.zone.title": "Upuść pliki lub wklej cokolwiek",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · linki ftp, sftp, webdav i s3 · do {count} pozycji",
  "add.zone.placeholder": "Wklej linki, magnety lub NZB, jeden link w wierszu",
  "add.modes.aria": "Inne sposoby dodawania",
  "add.row.routeFor.aria": "Trasa dla {name}",
  "add.row.route": "Trasa: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, jeśli w pamięci podręcznej",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, nawet bez pamięci podręcznej",
  "add.route.refuse": "Odrzuć",
  "add.route.debrid": "Debrid",
  "add.route.http": "Pobieranie z sieci",
  "add.route.remote": "Zdalne źródło",
  "add.routeCached.cached": "w pamięci podręcznej",
  "add.routeCached.not_cached": "nie w pamięci podręcznej",
  "add.routeCached.unknown": "pamięć podręczna nieznana",
  "add.routeReason.available": "Dostępna",
  "add.routeReason.own_servers": "Twoje własne serwery newsów",
  "add.routeReason.direct": "Pobierane bezpośrednio",
  "add.routeReason.torbox_fallback":
    "Używana, gdy Twoim serwerom brakuje artykułów",
  "add.routeReason.torbox_always": "Zawsze używana dla tej kategorii",
  "add.routeReason.no_debrid_account": "Nie skonfigurowano konta debrid",
  "add.routeReason.cached": "Usługa ma to w pamięci podręcznej",
  "add.routeReason.not_cached": "Usługa nie ma tego w pamięci podręcznej",
  "add.routeReason.no_check":
    "Usługa nie może sprawdzić swojej pamięci podręcznej",
  "add.routeReason.no_hash": "Torrent nie ma skrótu info do sprawdzenia",
  "add.routeReason.check_failed":
    "Sprawdzanie pamięci podręcznej nie odpowiedziało",
  "add.routeReason.already_cached": "Już w pamięci podręcznej usługi",
  "add.routeReason.torrent_path_down": "Ścieżka sieciowa torrentów nie działa",
  "add.routeReason.torrent_unavailable":
    "Nie skonfigurowano programu do pobierania torrentów",
  "add.routeReason.rule_direct": "Wysłane prosto do usługi przez regułę {rule}",
  "add.routeReason.rule": "Wybrana przez regułę {rule}",
  "add.routeReason.refuse": "Ta lista kończy się odrzuceniem torrenta",
  "add.routeReason.list_used_up": "Wszystkie kroki listy zostały wykorzystane",
} satisfies Record<keyof typeof add, string>;
