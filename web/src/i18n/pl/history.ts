import type { history } from "../en/history.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Zamiast tego ponów pobieranie lub dodaj link ponownie.",
  "history.details.cannotRerunBody.remote":
    "{text} Zamiast tego ponów pobieranie lub dodaj plik ponownie.",
  "history.details.cannotRerunBody.torrent":
    "{text} Zamiast tego ponów pobieranie lub dodaj torrent ponownie.",
  "history.details.droppedMirrors": "Odrzucone lustra",
  "history.details.retryHint.debrid":
    "Ponowienie ponownie prosi usługę o pliki i kontynuuje od tego, co jest na dysku. ",
  "history.details.retryHint.http":
    "Ponowienie pobiera plik jeszcze raz z jego adresu i kontynuuje od tego, co jest na dysku, jeśli serwer pozwala na wznawianie. ",
  "history.details.retryHint.remote":
    "Ponowienie kopiuje pliki jeszcze raz ze źródła i kontynuuje od tego, co jest na dysku. ",
  "history.details.retryHint.torrent":
    "Ponowienie ponownie dołącza do roju i kontynuuje od fragmentów, które na dysku nadal są zweryfikowane. ",
  "history.details.seeding": "Seedowanie",
  "history.details.servedBy": "Pobrano z",
  "history.details.uploaded": "Wysłano",
  "history.failure.articles_missing": "Brakujące artykuły na każdym serwerze",
  "history.failure.failed.debrid": "Pobieranie przez debrid nie powiodło się",
  "history.failure.failed.http": "Pobieranie z sieci nie powiodło się",
  "history.failure.failed.remote": "Transfer zdalny nie powiódł się",
  "history.failure.failed.torrent": "Pobieranie torrenta nie powiodło się",
  "history.failure.fetch_failed.source": "Nie udało się połączyć ze źródłem",
  "history.failure.fetch_failed.torrent": "Nie udało się pobrać torrenta",
  "history.failure.repair_insufficient": "Za mało danych naprawczych",
  "history.failure.password_required": "Wymagane hasło",
  "history.failure.encrypted_no_password": "Żadne hasło nie otwiera archiwum",
  "history.failure.unwanted_extension": "Niechciany plik",
  "history.failure.no_space": "Brak miejsca na dysku",
  "history.failure.fetch_failed": "Nie udało się pobrać NZB",
  "history.failure.verify_failed": "Weryfikacja nie powiodła się",
  "history.failure.extract_failed": "Rozpakowywanie nie powiodło się",
  "history.failure.publish_failed": "Nie udało się opublikować wyniku",
  "history.failure.interrupted": "Przerwane",
  "history.failure.past_retention": "Starsze, niż trzyma którykolwiek serwer",
  "history.failure.failed": "Nieudane",
  "history.data.loadError": "Nie udało się załadować historii",
  "history.failure.verify_failed.http": "Suma kontrolna się nie zgadza",
  "history.failure.verify_failed.torrent": "Fragmenty nie przeszły sprawdzenia",
  "history.model.finished.today": "Dziś {time}",
  "history.model.finished.yesterday": "Wczoraj {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Połączenie ze źródłem",
  "history.model.stage.fetchTorrent": "Pobranie torrenta",
  "history.model.stage.verifyChecksum": "Suma kontrolna",
  "history.model.stage.verifyTorrent": "Sprawdzanie fragmentów",
  "history.model.took.hm": "{h} h {m} min",
  "history.model.took.ms": "{m} min {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} z {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Pobranie NZB",
  "history.model.stage.download": "Pobieranie",
  "history.model.stage.verify": "Weryfikacja",
  "history.model.stage.repair": "Naprawa",
  "history.model.stage.extract": "Rozpakowywanie",
  "history.model.stage.publish": "Publikowanie",
  "history.model.outcome.completed": "Ukończone",
  "history.model.outcome.repaired": "Naprawione",
  "history.model.outcome.failed": "Nieudane",
  "history.model.outcome.cancelled": "Anulowane",
  "history.model.outputKept": "pliki pozostawione w niekompletnych",
  "history.retention.days":
    "{count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "history.retention.year": "1 rok",
  "history.retention.forever": "Na zawsze",
  "history.retention.never": "Nigdy",
  "history.retention.saved": "Zapisano retencję.",
  "history.retention.enterWhole": "Wpisz liczbę całkowitą, 0 lub więcej.",
  "history.retention.title": "Retencja",
  "history.retention.description":
    "Wiersze historii są usuwane; pliki na dysku nie.",
  "history.retention.keepFor": "Przechowuj historię przez",
  "history.retention.keepFor.hint": "Starsze wiersze są usuwane co noc",
  "history.retention.keepAtMost": "Przechowuj najwyżej",
  "history.retention.keepAtMost.hint":
    "Obowiązuje limit osiągnięty pierwszy; 0 zachowuje każdy wiersz",
  "history.retention.maxRows.aria": "Maksymalna liczba wierszy",
  "history.retention.archiveAfter": "Archiwizuj po",
  "history.retention.archiveAfter.hint":
    "Zakończone zadania trafiają do widoku archiwum i znikają z historii API SABnzbd",
  "history.retention.keepDeleted": "Zachowuj usunięte zadania w archiwum",
  "history.retention.keepDeleted.hint":
    "Włączone: usunięcie przez API SABnzbd przenosi zakończone zadania do archiwum. Wyłączone: usuwa je na dobre",
  "history.retention.keepFailed": "Zachowuj nieudane zadania do obsłużenia",
  "history.details.rerunStarted":
    "Przetwarzanie końcowe uruchomiono ponownie z pobranych plików. Śledź je w Pobraniach.",
  "history.details.stageAttempt": "{stage} · próba {attempt} z {total}",
  "history.details.tookDownload": "pobieranie: {time}",
  "history.details.tookPostprocess": "przetwarzanie końcowe: {time}",
  "history.details.jobId": "ID zadania",
  "history.details.stage": "Etap",
  "history.details.downloaded": "Pobrano",
  "history.details.keptFiles": "Zachowane pliki",
  "history.details.keptCount":
    "{count, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}} · co najmniej {size}",
  "history.details.size": "Rozmiar",
  "history.details.took": "Czas",
  "history.details.cost": "Koszt",
  "history.details.added": "Dodano",
  "history.details.finished": "Zakończono",
  "history.details.archive": "Archiwum",
  "history.details.inArchive": "W archiwum",
  "history.details.output": "Wynik",
  "history.details.addedBy": "Dodane przez",
  "history.details.addedByStatus": "{app} · status {status}",
  "history.details.failedAt": "Niepowodzenie na etapie: {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Usuń pliki",
  "history.details.markCompleted": "Oznacz jako ukończone",
  "history.details.retryPostprocess": "Ponów przetwarzanie końcowe",
  "history.details.retryDownload": "Ponów pobieranie",
  "history.details.removeFromHistory": "Usuń z historii",
  "history.details.noExplanation": "Dla tego zadania nie zapisano wyjaśnienia.",
  "history.details.shortBlocks":
    "Brakuje jeszcze {count, plural, one {# bloku} few {# bloków} many {# bloków} other {# bloku}} par2.",
  "history.details.markedTitle": "Oznaczono ręcznie jako ukończone",
  "history.details.markedBody":
    "To zadanie nie powiodło się i zostało oznaczone jako ukończone. Jego pliki pozostawiono tam, gdzie są, i nie ogłoszono ukończenia.",
  "history.details.notImportedTitle": "Nie zaimportowano",
  "history.details.notImportedBody":
    "To pobieranie się zakończyło, a jego folder nadal jest na miejscu: żadna aplikacja go nie przejęła. Sprawdź, czy aplikacja, która je dodała, może odczytać {path}. Jeśli nie potrzebujesz plików, użyj poniżej Usuń pliki; Gonzo nigdy nie usuwa ich sam.",
  "history.details.cannotRerun":
    "Nie można ponownie uruchomić przetwarzania końcowego",
  "history.details.cannotRerunBody":
    "{text} Zamiast tego ponów pobieranie lub dodaj NZB ponownie.",
  "history.details.missingByServer": "Brakujące według serwera",
  "history.details.missingPercent": "brakuje {percent}%",
  "history.details.whatNext": "Co dalej",
  "history.details.appSeesFailure":
    "{app} zauważy niepowodzenie przy następnym odpytaniu i może poszukać innego wydania. ",
  "history.details.retryReuses":
    "Ponowienie tutaj wykorzysta już pobrane {size}.",
  "history.details.retryQueues":
    "Ponowienie tutaj ponownie kolejkuje zadanie; pliki zachowane z nieudanego przebiegu zostaną użyte ponownie.",
  "history.details.stageLogs": "Dzienniki etapów",
  "history.details.noPostprocess":
    "Dla tego zadania nie wykonano przetwarzania końcowego.",
  "history.details.stageSummary": "{stage}, próba {attempt}: {result}",
  "history.details.stageOk": "zakończony powodzeniem",
  "history.details.stageFailed": "nie powiódł się",
  "history.details.stageUnfinished": "nie zakończył się",
  "history.details.stageOutcome": "Wynik: {outcome}",
  "history.details.logAria": "Dziennik: {stage}, próba {attempt}",
  "history.details.noOutput": "(brak wyniku)",
  "history.details.stateChanges": "Zmiany stanu",
  "history.details.start": "start",
  "history.page.tab.all": "Wszystkie",
  "history.page.col.outcome": "Wynik",
  "history.page.col.size": "Rozmiar",
  "history.page.col.finished": "Zakończono",
  "history.page.col.took": "Czas",
  "history.page.col.output": "Wynik",
  "history.page.col.actions": "Akcje",
  "history.page.retryPartial":
    "Nie ponowiono {failed} z {total} {total, plural, one {zadania} few {zadań} many {zadań} other {zadania}}",
  "history.page.retried":
    "Ponownie zakolejkowano {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}}",
  "history.page.retriedBody": "Śledź je w Pobraniach.",
  "history.page.retryError": "Nie udało się ponowić",
  "history.page.markPartial":
    "Nie oznaczono {failed} z {total} {total, plural, one {zadania} few {zadań} many {zadań} other {zadania}}",
  "history.page.marked":
    "Oznaczono jako ukończone: {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}}",
  "history.page.markedBody":
    "Pliki pozostawiono tam, gdzie są. Nie ogłoszono ukończenia.",
  "history.page.markError": "Nie udało się oznaczyć jako ukończone",
  "history.page.movePartial":
    "Nie przeniesiono {failed} z {total} {total, plural, one {zadania} few {zadań} many {zadań} other {zadania}}",
  "history.page.movedToArchive":
    "Przeniesiono do archiwum: {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}}",
  "history.page.movedBack":
    "Przeniesiono z powrotem do historii: {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}}",
  "history.page.moveError": "Nie udało się przenieść",
  "history.page.removed":
    "Usunięto {count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}} z {source, select, archive {archiwum} other {historii}}",
  "history.page.removeKept":
    "Zachowano {count}, ponieważ nie udało się usunąć ich plików: {error}",
  "history.page.removeFilesDeleted":
    "Usunięto pliki {count, plural, one {# zadania} few {# zadań} many {# zadań} other {# zadania}}.",
  "history.page.removeFilesKept": "Pliki na dysku pozostawiono bez zmian.",
  "history.page.removeError": "Nie udało się usunąć",
  "history.page.askRemoveOne":
    "Usunąć to zadanie z {source, select, archive {archiwum} other {historii}}?",
  "history.page.askRemoveMany":
    "Usunąć {count} zadań z {source, select, archive {archiwum} other {historii}}?",
  "history.page.askRemoveManyText":
    "Zadania do usunięcia z {source, select, archive {archiwum} other {historii}}: {count}.",
  "history.page.clearFailedTitle":
    "Usunąć z historii {count, plural, one {# nieudane zadanie} few {# nieudane zadania} many {# nieudanych zadań} other {# nieudanego zadania}}?",
  "history.page.clearFailedText":
    "Każde nieudane zadanie z zakresu: {range} zostanie usunięte z historii.",
  "history.page.clearFailedTextFiltered":
    "Każde nieudane zadanie z zakresu: {range}, pasujące do wyszukiwania i kategorii, zostanie usunięte z historii.",
  "history.page.clearFailedTextProtocol":
    "Każde nieudane zadanie z zakresu: {range}, używające wybranego protokołu i pasujące do ewentualnego wyszukiwania i kategorii, zostanie usunięte z historii.",
  "history.page.pathCopied": "Skopiowano ścieżkę wyniku",
  "history.page.pathCopyFailed": "Nie udało się skopiować ścieżki",
  "history.page.menu.openDetails": "Otwórz szczegóły",
  "history.page.menu.retryDownload": "Ponów pobieranie",
  "history.page.menu.markCompleted": "Oznacz jako ukończone…",
  "history.page.menu.moveBack": "Przenieś z powrotem do historii",
  "history.page.menu.moveToArchive": "Przenieś do archiwum",
  "history.page.menu.copyPath": "Kopiuj ścieżkę wyniku",
  "history.page.menu.removeFromHistory": "Usuń z historii…",
  "history.page.menu.deleteAndRemove": "Usuń pliki i zadanie…",
  "history.page.allCategories": "Wszystkie kategorie",
  "history.page.import.aria": "Status importu",
  "history.page.import.any": "Dowolny wynik",
  "history.page.import.notImported": "Nie zaimportowano",
  "history.page.notImportedBadge": "Nie zaimportowano · {size}",
  "history.page.notImportedHint":
    "Żadna aplikacja nie przejęła tego pobrania; jego wynik nadal jest w {path}",
  "history.page.anyReason": "Dowolny powód niepowodzenia",
  "history.page.eyebrow": "Klient pobierania",
  "history.page.title": "Historia",
  "history.page.subArchive":
    "{count, plural, one {# zarchiwizowane zadanie} few {# zarchiwizowane zadania} many {# zarchiwizowanych zadań} other {# zarchiwizowanego zadania}} · pominięte w historii API SABnzbd · wyniki zostają na dysku",
  "history.page.subHistory":
    "{count, plural, one {# zadanie} few {# zadania} many {# zadań} other {# zadania}} w zakresie: {range} · wyniki zostają na dysku po usunięciu historii",
  "history.page.loading": "Ładowanie historii…",
  "history.page.view.aria": "Widok",
  "history.page.view.archive": "Archiwum",
  "history.page.exportCsv": "Eksportuj CSV",
  "history.page.clearFailed": "Wyczyść nieudane",
  "history.page.archiveOffTitle":
    "Archiwizowanie usuniętych zadań jest wyłączone",
  "history.page.archiveOffBody":
    "Usunięcie przez API SABnzbd usuwa zadania na dobre.",
  "history.page.archiveOffNoAge":
    " Nie ustawiono też wieku archiwizacji, więc archiwizowane są tylko zadania przeniesione tu ręcznie.",
  "history.page.archiveOffAge":
    " Do archiwum trafiają tylko zadania starsze niż {days, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}} lub przeniesione tu ręcznie.",
  "history.page.loadError": "Nie udało się załadować historii",
  "history.page.success": "powodzenie: {rate}%",
  "history.page.noFinished": "jeszcze brak zakończonych pobrań",
  "history.page.vsPrevious":
    "w porównaniu z poprzednimi {days, plural, one {# dniem} few {# dniami} many {# dniami} other {# dnia}}",
  "history.page.inRange": "w tym zakresie",
  "history.page.median": "Mediana czasu do ukończenia",
  "history.page.medianSub":
    "pobieranie {download} · przetwarzanie końcowe {post}",
  "history.page.noCompleted": "brak ukończonych zadań",
  "history.page.delivered": "Dostarczone dane",
  "history.page.perDay": "{size} dziennie",
  "history.page.completedJobs": "ukończone zadania",
  "history.page.emptyArchiveTitle": "Archiwum jest puste",
  "history.page.emptyTitle": "Nic jeszcze nie zostało zakończone",
  "history.page.emptyArchiveBody":
    "Zakończone zadania starsze niż wiek archiwizacji trafiają tutaj. Ustaw wiek w polu Archiwizuj po lub przenieś zadanie ręcznie.",
  "history.page.emptyBody":
    "Zakończone pobrania, niepowodzenia i anulowania pojawiają się tutaj.",
  "history.page.archivedJobs": "Zarchiwizowane zadania",
  "history.page.finishedJobs": "Zakończone zadania",
  "history.page.searchArchive": "Szukaj w archiwum",
  "history.page.searchHistory": "Szukaj w historii",
  "history.page.category.aria": "Kategoria",
  "history.page.failureReason.aria": "Powód niepowodzenia",
  "history.page.bulk.aria": "Akcje dla zaznaczonych zadań",
  "history.page.selected": "Zaznaczono: {count}",
  "history.page.onlyFailedRetry": "Ponowić można tylko nieudane zadania",
  "history.page.retryCount": "Ponów: {count}",
  "history.page.onlyFailedMark":
    "Jako ukończone można oznaczyć tylko nieudane zadania",
  "history.page.markCount": "Oznacz jako ukończone: {count}",
  "history.page.mark": "Oznacz jako ukończone",
  "history.page.removeFromArchive": "Usuń z archiwum",
  "history.page.removeFromHistory": "Usuń z historii",
  "history.page.deleteFiles": "Usuń pliki",
  "history.page.noMatch":
    "Żadne zakończone zadanie nie pasuje do tych filtrów.",
  "history.page.nothingArchived": "Nic nie jest zarchiwizowane.",
  "history.page.nothingInRange":
    "W tym zakresie dat nic nie zostało zakończone.",
  "history.page.selectAll": "Zaznacz wszystkie widoczne",
  "history.page.select": "Zaznacz: {name}",
  "history.page.markedByHand": "oznaczono ręcznie jako ukończone",
  "history.page.notified": "powiadomiono: {app}",
  "history.page.retryRow": "Ponów: {name}",
  "history.page.copyPathRow": "Kopiuj ścieżkę wyniku: {name}",
  "history.page.moreActions": "Więcej akcji dla: {name}",
  "history.page.keep": "Zachowaj",
  "history.page.deleteAndRemove": "Usuń pliki i zadanie",
  "history.page.alsoDelete": "Usuń także pliki z dysku",
  "history.page.alsoDelete.hint":
    "Opublikowany wynik zadania i jego folder plików niekompletnych. Nic innego nie jest ruszane.",
  "history.page.markTitleOne": "Oznaczyć to nieudane zadanie jako ukończone?",
  "history.page.markTitleMany":
    "Oznaczyć nieudane zadania ({count}) jako ukończone?",
  "history.page.keepFailed": "Zachowaj jako nieudane",
  "history.page.markJobs": "Zadania: {count}",
  "history.page.markBody":
    "Zadanie jest zgłaszane jako ukończone aplikacji, która je dodała. Jego pliki zostają tam, gdzie są, i nic nie jest przenoszone ani usuwane. Nie jest uruchamiane powiadomienie o ukończeniu ani akcja integracji, ponieważ pobieranie się nie zakończyło. Zmiana jest zapisywana w dzienniku audytu.",
  "history.page.range.today": "dziś",
  "history.page.range.lastDays": "ostatnie {days} dni",
  "history.page.range.span": "{from} do {to}",
} satisfies Record<keyof typeof history, string>;
