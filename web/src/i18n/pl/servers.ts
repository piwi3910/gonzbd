import type { servers } from "../en/servers.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plServers = {
  "servers.page.eyebrow": "Źródła",
  "servers.page.title": "Serwery",
  "servers.page.sub":
    "{servers, plural, one {# serwer} few {# serwery} many {# serwerów} other {# serwera}} · dozwolone połączenia: {conns} · tuner {tuner, select, on {włączony} other {wyłączony}} · brakujące artykuły są ponawiane na serwerach zapasowych według priorytetu",
  "servers.page.import": "Importuj z SABnzbd",
  "servers.page.testAll": "Testuj wszystkie",
  "servers.page.add": "Dodaj serwer",
  "servers.page.loading": "Ładowanie serwerów",
  "servers.page.empty.title": "Brak serwerów",
  "servers.page.empty.description":
    "Dodaj swojego dostawcę Usenet, aby zacząć pobierać.",
  "servers.page.error.delete": "Nie udało się usunąć {name}: {error}",
  "servers.page.error.deleteAccount":
    "Nie udało się usunąć konta {name}: {error}",
  "servers.page.error.change": "Nie udało się zmienić {name}: {error}",
  "servers.page.delete.server.title": "Usunąć ten serwer?",
  "servers.page.delete.server.confirm": "Usuń serwer",
  "servers.page.delete.server.body":
    "zostanie usunięty. Już pobrane zadania nie są dotknięte.",
  "servers.page.delete.account.title": "Usunąć to konto?",
  "servers.page.delete.account.confirm": "Usuń konto",
  "servers.page.delete.account.bodyBefore": "Konto",
  "servers.page.delete.account.bodyAfter":
    "zostanie usunięte. Jego serwery zostają, a każdy używa własnego limitu połączeń.",
  "servers.serverCard.primary": "Główny",
  "servers.serverCard.fallback": "Zapasowy",
  "servers.serverCard.noTls": "Bez TLS",
  "servers.serverCard.priority": "Priorytet {n}",
  "servers.serverCard.required": "Wymagany",
  "servers.serverCard.optional": "Opcjonalny",
  "servers.serverCard.group": "Grupa {name}",
  "servers.serverCard.skipped": "Pominięty",
  "servers.serverCard.down": "Niedostępny",
  "servers.replies.title": "Odpowiedzi serwera",
  "servers.replies.line": "Błędy: {top} ×{count} w ostatniej godzinie",
  "servers.replies.lineMore":
    "Błędy: {top} ×{count} w ostatniej godzinie oraz {more, plural, one {# inna odpowiedź} few {# inne odpowiedzi} many {# innych odpowiedzi} other {# innej odpowiedzi}}",
  "servers.replies.details": "Szczegóły",
  "servers.replies.hide": "Ukryj",
  "servers.replies.col.reply": "Odpowiedź",
  "servers.replies.col.what": "Co oznacza",
  "servers.replies.col.hour": "Ostatnia godzina",
  "servers.replies.col.total": "Od startu",
  "servers.replies.col.last": "Ostatnio widziana",
  "servers.replies.erroring": "Błędy",
  "servers.replies.kind.not_found": "nie znaleziono",
  "servers.replies.kind.removed": "usunięty",
  "servers.replies.kind.error": "błąd",
  "servers.replies.kind.connection": "połączenie",
  "servers.replies.explain.400":
    "Serwer się wyłącza lub prosi o ponowną próbę później (usługa chwilowo niedostępna).",
  "servers.replies.explain.411":
    "Serwer nie ma artykułu (brak takiej grupy dyskusyjnej lub artykułu).",
  "servers.replies.explain.423":
    "Serwer nie ma artykułu (brak artykułu o tym numerze).",
  "servers.replies.explain.430":
    "Serwer nie ma artykułu: wygasł lub nigdy nie został odebrany.",
  "servers.replies.explain.451":
    "Usunięty z przyczyn prawnych: dostawca zdjął artykuł (takedown). Inny dostawca może go nadal mieć.",
  "servers.replies.explain.480": "Serwer żąda logowania, zanim odpowie.",
  "servers.replies.explain.481": "Serwer odrzucił nazwę użytkownika lub hasło.",
  "servers.replies.explain.482":
    "Logowanie odrzucone: konto jest zablokowane lub uwierzytelnianie jest poza kolejnością.",
  "servers.replies.explain.502":
    "Serwer odrzucił połączenie lub logowanie: zbyt wiele połączeń dla konta albo konto nie ma dostępu.",
  "servers.replies.explain.503":
    "Serwer nie może teraz obsługiwać (błąd programu lub nieobsługiwana funkcja).",
  "servers.replies.explain.other":
    "Serwer odpowiedział kodem, którego gonzbd nie zna; pokazany jest jego własny tekst.",
  "servers.replies.explain.timeout":
    "Serwer nie odpowiedział na czas (przekroczenie czasu).",
  "servers.replies.explain.reset":
    "Połączenie zostało zresetowane lub przerwane przez serwer albo sieć.",
  "servers.replies.explain.refused":
    "Serwer odrzucił połączenie: sprawdź host i port.",
  "servers.replies.explain.tls":
    "Bezpieczne połączenie (TLS) nie powiodło się: sprawdź certyfikat i ustawienie TLS.",
  "servers.replies.explain.dns": "Nie udało się wyszukać nazwy hosta.",
  "servers.replies.explain.eof":
    "Serwer zamknął połączenie w trakcie odpowiedzi.",
  "servers.serverCard.healthy": "Sprawny",
  "servers.serverCard.enable": "Włącz: {name}",
  "servers.serverCard.speed": "Prędkość",
  "servers.serverCard.latency": "Opóźnienie p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Brakujące",
  "servers.serverCard.recovered": "Odzyskane",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Dzisiaj",
  "servers.serverCard.connections": "Połączenia",
  "servers.serverCard.connections.tuner": "Połączenia · tuner: {word}",
  "servers.serverCard.connections.fallback":
    "Połączenia · używany tylko dla brakujących artykułów",
  "servers.serverCard.quotaUsed": "Limit został wyczerpany.",
  "servers.serverCard.forecast":
    "{when} · zostało {days} dni przy {rate} dziennie",
  "servers.serverCard.forecast.renews": "Odnawia się przed wyczerpaniem",
  "servers.serverCard.forecast.runsOut": "Wyczerpie się {date}",
  "servers.serverCard.test.aria": "Testuj: {name}",
  "servers.serverCard.edit.aria": "Edytuj: {name}",
  "servers.serverCard.tuningLog": "Dziennik strojenia",
  "servers.serverCard.tuningLog.aria": "Dziennik strojenia: {name}",
  "servers.serverCard.more": "Więcej dla: {name}",
  "servers.serverCard.requiredNote":
    "Jest wymagany: pobieranie jest wstrzymane, dopóki nie odpowie.",
  "servers.model.cost.block": "Koszt bloku · {amount}",
  "servers.model.cost.blockFor": "Koszt bloku · {amount} za {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · użyto {used}",
  "servers.model.cost.monthly": "Koszt miesięczny · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB przy pełnym limicie",
  "servers.model.tuner.starting": "uruchamianie",
  "servers.model.tuner.probing": "sondowanie",
  "servers.model.tuner.holding": "utrzymywanie",
  "servers.model.tuner.settled": "ustabilizowany",
  "servers.model.tuner.idle": "oczekiwanie na pracę",
  "servers.model.tuner.pinned": "przypięty",
  "servers.model.tuner.at": "{word}: {n}",
  "servers.model.decision.start": "start",
  "servers.model.decision.cap": "limit",
  "servers.model.decision.pin": "przypięcie",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "zwiększenie",
  "servers.model.decision.shrink": "zmniejszenie",
  "servers.model.decision.hold": "utrzymanie",
  "servers.model.down.retryNow": "Ponawianie teraz.",
  "servers.model.down.retryIn": "Następna próba za {time}.",
  "servers.model.down.failed": "Połączenie nie powiodło się",
  "servers.model.down.askedNow": "Zapytano ponownie teraz.",
  "servers.model.down.askedAt": "Zapytano ponownie o {at}, za {time}.",
  "servers.model.down.skipped":
    "Serwer opcjonalny, pominięty od {since} po {failures, plural, one {# niepowodzeniu} few {# niepowodzeniach} many {# niepowodzeniach} other {# niepowodzenia}}. {when}",
  "servers.model.down.body":
    "Niedostępny od {since} po {failures, plural, one {# niepowodzeniu} few {# niepowodzeniach} many {# niepowodzeniach} other {# niepowodzenia}}. {retry} Sprawdź nazwę użytkownika i hasło lub ważność konta.",
  "servers.model.quota.block": "Limit bloku · bez resetu",
  "servers.model.quota": "Limit",
  "servers.model.quota.period":
    "{period, select, daily {Limit dzienny} weekly {Limit tygodniowy} other {Limit miesięczny}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Limit dzienny} weekly {Limit tygodniowy} other {Limit miesięczny}} · reset: {reset}",
  "servers.testAlert.dns": "Nie znaleziono serwera",
  "servers.testAlert.tcp": "Nie udało się połączyć",
  "servers.testAlert.proxy": "Proxy nie zadziałało",
  "servers.testAlert.tls": "Bezpieczne połączenie nie powiodło się",
  "servers.testAlert.auth": "Uwierzytelnianie nie powiodło się",
  "servers.testAlert.failed": "Test nie powiódł się",
  "servers.testAlert.error": "Nie udało się wykonać testu",
  "servers.testAlert.testing": "Testowanie połączenia…",
  "servers.testAlert.connected": "Połączono",
  "servers.testAlert.connectedIn": "Połączono w {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: obsługiwany (użyta głębokość: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: nieobsługiwany (użyta głębokość: {depth}).",
  "servers.endpoints.pipeline.ok": "Głębokość pipeliningu {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining nieobsługiwany: głębokość {depth} z {configured}. {reason}",
  "servers.testAlert.noRetention": "Serwer nie podaje swojej retencji.",
  "servers.testAlert.retention":
    "Retencja: {days, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}.",
  "servers.testAlert.used":
    "Użyto {family}{address}{asSet, select, yes {, zgodnie z ustawieniem} other {}}",
  "servers.testAlert.familySet": "Rodzina adresów ustawiona na {family}",
  "servers.testAlert.proxyUsed": "Przez proxy SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Bez proxy",
  "servers.testAlert.certExpired": "certyfikat wygasł {date}",
  "servers.testAlert.certValid": "certyfikat ważny do {date}",
  "servers.tunerCard.title": "Decyzje tunera · {name}",
  "servers.tunerCard.sub":
    "Mierzone co {seconds} s z histerezą; zastąpienia przypinają liczbę",
  "servers.tunerCard.pinned.aria": "Przypięte połączenia: {name}",
  "servers.tunerCard.set": "Ustaw",
  "servers.tunerCard.set.aria": "Przypnij {name} do tej liczby połączeń",
  "servers.tunerCard.mode.aria": "Tryb strojenia",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Przypięcie",
  "servers.tunerCard.error.range": "Wpisz liczbę całkowitą od 1 do {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Wpisz liczbę całkowitą od 1 do pułapu",
  "servers.tunerCard.notRunning":
    "Adaptacyjne strojenie nie działa dla tego serwera.",
  "servers.tunerCard.disabled":
    "Strojenie jest wstrzymane, gdy ten serwer jest wyłączony.",
  "servers.tunerCard.none": "Brak decyzji strojenia.",
  "servers.tunerCard.table.aria": "Decyzje strojenia: {name}",
  "servers.tunerCard.col.time": "Czas",
  "servers.tunerCard.col.connections": "Połączenia",
  "servers.tunerCard.col.decision": "Decyzja",
  "servers.tunerCard.col.reason": "Powód",
  "servers.tunerCard.col.goodput": "Przepustowość użyteczna",
  "servers.tunerCard.fewer": "Pokaż mniej",
  "servers.tunerCard.older": "Pokaż starsze: {count}",
  "servers.accountsCard.title": "Wspólne konta",
  "servers.accountsCard.sub":
    "Wpisy dzielące jedno konto dostawcy dzielą jego limit połączeń",
  "servers.accountsCard.new": "Nowe konto",
  "servers.accountsCard.none":
    "Brak wspólnych kont. Daj dwóm wpisom jednego konta dostawcy ten sam limit, dodając je do konta.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "jeszcze brak serwerów",
  "servers.accountsCard.connections": "połączenia: {used} / {max}",
  "servers.accountsCard.edit": "Edytuj konto {name}",
  "servers.accountsCard.error.name": "Nazwa konta jest wymagana",
  "servers.accountsCard.error.max":
    "Konto potrzebuje wspólnego limitu połączeń co najmniej 1",
  "servers.accountsCard.name": "Nazwa konta",
  "servers.accountsCard.shared": "Wspólne połączenia",
  "servers.accountsCard.shared.hint": "Wszystkie jego wpisy razem",
  "servers.accountsCard.members": "Serwery na tym koncie",
  "servers.accountsCard.addFirst": "Najpierw dodaj serwer.",
  "servers.accountsCard.save": "Zapisz konto",
  "servers.form.error.host": "Nazwa hosta jest wymagana",
  "servers.form.error.port": "Port musi mieścić się w zakresie od 1 do 65535",
  "servers.form.error.maxConns": "Wymagane jest co najmniej jedno połączenie",
  "servers.form.error.pipelineDepth":
    "Głębokość potoku musi wynosić co najmniej 1",
  "servers.form.error.priority": "Priorytet musi być liczbą całkowitą",
  "servers.form.error.retention": "Retencja nie może być ujemna",
  "servers.form.error.providerGroup": "Nazwa grupy ma najwyżej 64 znaki",
  "servers.form.error.proxy":
    "Użyj adresu socks5://, na przykład socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Nazwa konta jest wymagana",
  "servers.form.error.accountMax":
    "Konto potrzebuje wspólnego limitu połączeń co najmniej 1",
  "servers.form.error.costNegative": "Koszt nie może być ujemny",
  "servers.form.error.currency":
    "Waluta musi być trzyliterowym kodem, takim jak USD",
  "servers.form.error.quotaNegative": "Limit nie może być ujemny",
  "servers.form.error.quotaPeriod":
    "Wybierz dzienny, tygodniowy lub miesięczny okres limitu",
  "servers.form.error.weekday":
    "Dzień tygodnia musi być od niedzieli do soboty",
  "servers.form.error.monthDay": "Dzień miesiąca musi być od 1 do 28",
  "servers.serverForm.error.save": "Nie udało się zapisać serwera",
  "servers.serverForm.edit": "Edytuj: {name}",
  "servers.serverForm.description":
    "Zapisywany dopiero po pomyślnym teście, chyba że zapiszesz mimo to",
  "servers.serverForm.saveChanges": "Zapisz zmiany",
  "servers.serverForm.saveServer": "Zapisz serwer",
  "servers.serverForm.saveAnyway": "Zapisz mimo to",
  "servers.serverForm.name": "Nazwa wyświetlana",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Port",
  "servers.serverForm.tls": "TLS z weryfikacją certyfikatu",
  "servers.serverForm.username": "Nazwa użytkownika",
  "servers.serverForm.password": "Hasło",
  "servers.serverForm.password.stored":
    "Hasło jest zapisane. Nie można go pokazać ponownie. Wpisz nowe, aby je zastąpić; pozostaw bez zmian, aby je zachować.",
  "servers.serverForm.password.hint":
    "Przechowywane na tym serwerze i zamaskowane w interfejsie; maskowanie to nie szyfrowanie.",
  "servers.serverForm.password.show": "Pokaż",
  "servers.serverForm.password.hide": "Ukryj",
  "servers.serverForm.maxConns": "Maks. połączeń",
  "servers.serverForm.maxConns.hint": "Pułap; tuner znajdzie najlepszą liczbę",
  "servers.serverForm.pipelineDepth": "Głębokość potoku",
  "servers.serverForm.ipVersion": "Rodzina adresów",
  "servers.serverForm.ipVersion.hint":
    "Automatyczna wybiera tę, którą preferuje system. Wybierz jedną, gdy druga ma uszkodzoną trasę",
  "servers.serverForm.ipVersion.auto": "Automatyczna",
  "servers.serverForm.ipVersion.v4": "Tylko IPv4",
  "servers.serverForm.ipVersion.v6": "Tylko IPv6",
  "servers.serverForm.proxy": "Proxy SOCKS5",
  "servers.serverForm.proxy.placeholder": "Użyj proxy serwera newsów",
  "servers.serverForm.proxy.hint":
    "socks5://[użytkownik:hasło@]host:port. Puste używa proxy serwera newsów z Ustawień, jeśli ustawione. TLS pozostaje szyfrowany end to end",
  "servers.serverForm.role": "Rola",
  "servers.serverForm.account": "Konto dostawcy",
  "servers.serverForm.account.hint":
    "Dziel limit z innymi wpisami tego samego konta",
  "servers.serverForm.account.own": "Własne konto",
  "servers.serverForm.account.new": "Nowe wspólne konto…",
  "servers.serverForm.group": "Grupa dostawcy",
  "servers.serverForm.group.hint":
    "Wpisy z tą samą grupą to jeden dostawca: artykuł zgłoszony przez jeden z nich jako brakujący nie jest pytany u pozostałych. Wpisy na jednym wspólnym koncie są już zgrupowane.",
  "servers.serverForm.whenDown": "Gdy jest nieosiągalny",
  "servers.serverForm.whenDown.hint":
    "Wymagany wstrzymuje pobieranie, dopóki znów nie odpowie. Opcjonalny pomija go na czas odczekania po powtarzających się niepowodzeniach połączenia.",
  "servers.serverForm.whenDown.normal": "Omijaj go",
  "servers.serverForm.whenDown.required": "Wymagany: wstrzymaj pobieranie",
  "servers.serverForm.whenDown.optional": "Opcjonalny: pomiń na jakiś czas",
  "servers.serverForm.quota": "Limit",
  "servers.serverForm.quota.placeholder": "Brak limitu",
  "servers.serverForm.retention": "Retencja (dni)",
  "servers.serverForm.retention.hint":
    "Starsze artykuły są pytane u tego serwera po pozostałych; 0 oznacza nieznana lub nieograniczona",
  "servers.serverForm.skipRetention": "Pomijaj artykuły starsze niż retencja",
  "servers.serverForm.skipRetention.hint":
    "Wyłączone: retencja tylko ustala kolejność. Włączone: ten serwer nie jest nigdy pytany o artykuł starszy niż jego retencja, więc nie są wykonywane żądania, które nie mogą się udać. Wymaga retencji powyżej 0.",
  "servers.serverForm.quotaUnit": "Jednostka limitu",
  "servers.serverForm.quotaPeriod": "Okres limitu",
  "servers.serverForm.period.none": "Brak limitu",
  "servers.serverForm.period.block": "Blok (bez resetu)",
  "servers.serverForm.period.daily": "Dzienny",
  "servers.serverForm.period.weekly": "Tygodniowy",
  "servers.serverForm.period.monthly": "Miesięczny",
  "servers.serverForm.resetsOn": "Reset w",
  "servers.serverForm.resetsDay": "Reset w dniu miesiąca",
  "servers.serverForm.resetsDay.hint": "Od 1 do 28",
  "servers.serverForm.priority": "Priorytet",
  "servers.serverForm.priority.hint": "Niższe liczby są próbowane pierwsze",
  "servers.serverForm.cost": "Koszt",
  "servers.serverForm.cost.placeholder": "Brak kosztu",
  "servers.serverForm.currency": "Waluta",
  "servers.serverForm.costPer": "Koszt jest",
  "servers.serverForm.costPer.block": "Płacony raz za limit",
  "servers.serverForm.costPer.month": "Płacony co miesiąc",
  "servers.endpoints.primaryLabel": "Etykieta tego adresu",
  "servers.endpoints.label": "Etykieta",
  "servers.endpoints.label.hint":
    "Na przykład US lub EU. Pokazywana obok adresu w statystykach",
  "servers.endpoints.row": "Adres alternatywny {n}",
  "servers.endpoints.add": "Dodaj adres alternatywny",
  "servers.endpoints.hint":
    "Inna nazwa hosta lub port tego samego konta, na przykład w innym regionie. Używany, gdy ten zawodzi lub działa słabo, w ramach tego samego limitu połączeń",
  "servers.endpoints.makePrimary": "Ustaw jako główny",
  "servers.endpoints.makePrimary.aria":
    "Ustaw jako główny: adres alternatywny {n}",
  "servers.endpoints.moveUp": "Przenieś adres alternatywny {n} w górę",
  "servers.endpoints.moveDown": "Przenieś adres alternatywny {n} w dół",
  "servers.endpoints.remove": "Usuń adres alternatywny {n}",
  "servers.endpoints.mode": "Jak używane są adresy",
  "servers.endpoints.mode.failover": "Przełączanie awaryjne",
  "servers.endpoints.mode.failover.hint":
    "Każde połączenie używa pierwszego sprawnego adresu. Gdy zawodzi lub działa wyraźnie gorzej, połączenia przechodzą na następny, a wracają, gdy pierwszy przez jakiś czas odpowiada na sondy",
  "servers.endpoints.mode.balance": "Równoważenie obciążenia",
  "servers.endpoints.mode.balance.hint":
    "Połączenia są rozdzielane między sprawne adresy według tego, ile każdy dostarcza i jak często zawodzi. Niesprawny adres nie dostaje żadnych, dopóki sonda się nie powiedzie",
  "servers.endpoints.tuning": "Pozwól strojeniu zmieniać kolejność adresów",
  "servers.endpoints.tuning.hint":
    "Gdy alternatywa jest stale stabilniejsza od pierwszego adresu lub ma wyraźnie wyższą prędkość transferu, strojenie przesuwa ją na początek i zapisuje powód. Możesz to cofnąć, co też zachowuje obecną kolejność",
  "servers.endpoints.spools": "Adresy zawierają różne artykuły",
  "servers.endpoints.spools.hint":
    "Wyłączone dla regionów jednego dostawcy: artykuł zgłoszony przez jeden adres jako brakujący nie jest pytany u pozostałych. Włącz, gdy to osobne magazyny",
  "servers.endpoints.ceiling":
    "Limit połączeń i wspólny limit konta liczą wszystkie adresy razem, także gdy połączenia przechodzą między nimi",
  "servers.endpoints.state.down": "Niedostępny",
  "servers.endpoints.state.using": "W użyciu",
  "servers.endpoints.state.balancing": "W rotacji",
  "servers.endpoints.state.standby": "W gotowości",
  "servers.endpoints.weight": "Udział {pct}",
  "servers.endpoints.downSince":
    "Niedostępny od {since}: {error}. Następna sonda {next}, udanych z rzędu: {ok}",
  "servers.endpoints.fig.connections": "Połączenia",
  "servers.endpoints.fig.data": "Dane",
  "servers.endpoints.fig.articles": "Artykuły",
  "servers.endpoints.fig.answers":
    "znaleziono: {ok}, brakuje: {missing}, niepowodzeń: {failed}",
  "servers.endpoints.fig.articles.title": "Brakujących odpowiedzi: {pct}",
  "servers.endpoints.fig.latency": "Opóźnienie p95",
  "servers.endpoints.stats.aria": "Adresy: {name}",
  "servers.endpoints.stats.failover": "Adresy, przełączanie awaryjne",
  "servers.endpoints.stats.balance": "Adresy, równoważenie obciążenia",
  "servers.serverCard.endpoints.failover":
    "adresów: {n}, przełączanie awaryjne",
  "servers.serverCard.endpoints.balance": "adresów: {n}, równoważenie",
  "servers.form.error.endpointLabel": "Etykieta ma najwyżej 32 znaki",
  "servers.form.error.endpointTwice": "Ten adres jest wymieniony dwa razy",
  "servers.replies.col.endpoint": "Adres",
  "servers.testAlert.endpoints.allOk": "Wszystkie adresy ({n}) się łączą",
  "servers.testAlert.endpoints.failed": "Nie łączy się {bad} z {n} adresów",
  "servers.testAlert.endpoints.row.ok": "połączono w {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "bez TLS",
  "servers.endpointTuner.title": "Kolejność adresów: {name}",
  "servers.endpointTuner.sub":
    "Strojenie przesuwa adres na początek dopiero wtedy, gdy przez co najmniej 15 minut (trzy próbki) był stale lepszy od pierwszego: mniej błędów, stabilniejszy lub wyraźnie wyższa prędkość transferu. Każda zmiana podaje swoje liczby",
  "servers.endpointTuner.none": "Strojenie nie zmieniło kolejności adresów",
  "servers.endpointTuner.locked":
    "Kolejność jest zablokowana: strojenie jej nie zmienia",
  "servers.endpointTuner.table.aria": "Zmiany kolejności adresów: {name}",
  "servers.endpointTuner.col.order": "Nowa kolejność",
  "servers.endpointTuner.figure":
    "{name}: żądania: {requests}, błędy: {errors}, {speed} na połączenie, niedostępny {downs} razy",
  "servers.endpointTuner.undone": "Cofnięto",
  "servers.endpointTuner.undo": "Cofnij",
  "servers.endpointTuner.undo.aria":
    "Cofnij ostatnią zmianę kolejności adresów: {name}",
  "servers.hours.title": "Godziny dostawcy: {name}",
  "servers.hours.sub":
    "gonzbd porównuje każdy dzień tygodnia i godzinę z pozostałymi godzinami serwera z ostatnich 4 tygodni. Dni tygodnia i godziny są w strefie czasowej harmonogramu, {zone}",
  "servers.hours.server": "Serwer",
  "servers.hours.mode.label": "Godziny dostawcy: {name}",
  "servers.hours.mode.off": "Wyłączone",
  "servers.hours.mode.suggest": "Tylko sugeruj",
  "servers.hours.mode.apply": "Stosuj",
  "servers.hours.mode.hint.off":
    "Wyłączone: godziny tego serwera nie są analizowane i nic nie jest zmieniane",
  "servers.hours.mode.hint.suggest":
    "Tylko sugeruj: złe godziny są pokazywane tutaj i nic nie jest zmieniane",
  "servers.hours.mode.hint.apply":
    "Stosuj: w złej godzinie ten serwer traci priorytet dla nowych artykułów, a najpierw używane są inne serwery; każda zmiana jest zapisywana i można ją cofnąć",
  "servers.hours.hold": "Wstrzymuj ten serwer w złych godzinach",
  "servers.hours.hold.hint":
    "Zamiast tylko obniżać jego priorytet. Wstrzymany serwer jest nadal pytany o artykuły, których nie ma żaden inny, i nigdy nie jest wstrzymywany, gdy żaden inny serwer nie może go zastąpić",
  "servers.hours.notEnough.title": "Jeszcze za mało danych",
  "servers.hours.notEnough.body":
    "Dotychczas {days} dni historii. gonzbd potrzebuje około 3 tygodni oraz co najmniej 6 dni tygodnia i godzin z co najmniej 3 obserwacjami każda, zanim cokolwiek oznaczy",
  "servers.hours.now.none":
    "{day} {hour} nie jest złą godziną dla tego serwera",
  "servers.hours.now.lowered":
    "{day} {hour} to zła godzina: ten serwer ma obniżony priorytet do jej końca",
  "servers.hours.now.held":
    "{day} {hour} to zła godzina: ten serwer jest wstrzymany do jej końca",
  "servers.hours.now.wouldLower":
    "{day} {hour} to zła godzina. Przy opcji Stosuj ten serwer miałby obniżony priorytet",
  "servers.hours.now.wouldHold":
    "{day} {hour} to zła godzina. Przy opcji Stosuj ten serwer byłby wstrzymany",
  "servers.hours.now.blocked":
    "{day} {hour} to zła godzina, ale nic nie jest zmieniane: żaden inny serwer nie mógłby przejąć w tej godzinie",
  "servers.hours.grid.region": "Mapa dni tygodnia i godzin: {name}",
  "servers.hours.grid.aria":
    "Godziny dostawcy {name}, dzień tygodnia według godziny w strefie {zone}. Strzałki przesuwają, Enter wybiera godzinę",
  "servers.hours.corner": "Dzień tygodnia i godzina",
  "servers.hours.legend.aria": "Co oznaczają komórki",
  "servers.hours.kind.none": "Brak danych",
  "servers.hours.kind.ok": "Normalnie",
  "servers.hours.kind.slow": "Wolno",
  "servers.hours.kind.failing": "Awarie",
  "servers.hours.kind.both": "Wolno i z awariami",
  "servers.hours.glyph.slow": "W",
  "servers.hours.glyph.failing": "A",
  "servers.hours.glyph.both": "WA",
  "servers.hours.cell.detail":
    "{speed} wobec typowych {typical}, nieudanych artykułów: {failed}, obserwacji: {n}",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Wybierz godzinę na mapie, aby zobaczyć jej liczby",
  "servers.hours.detail.title": "{day}, {from} do {to}",
  "servers.hours.detail.noData":
    "Serwer dostarczył w tej godzinie w ostatnich 4 tygodniach zbyt mało, aby coś stwierdzić",
  "servers.hours.detail.speed": "Prędkość podczas transferu",
  "servers.hours.detail.fail": "Nieudane artykuły",
  "servers.hours.detail.obs": "Obserwacje",
  "servers.hours.detail.vs": "{value} (typowo {typical})",
  "servers.hours.detail.obsValue": "{n} razy w 4 tygodniach",
  "servers.hours.detail.fine":
    "Nie oznaczono: ta godzina jest zbliżona do pozostałych godzin serwera",
  "servers.hours.rule.button": "Zamień na regułę harmonogramu",
  "servers.hours.rule.aria":
    "Zamień na regułę harmonogramu: {day}, {from} do {to}, {name}",
  "servers.hours.rule.hint":
    "Dodaje regułę, która wyłącza serwer w dniu {day}, {from} do {to}",
  "servers.hours.rule.added":
    "Dodano regułę harmonogramu „{name}”. Edytuj lub usuń ją w Ustawieniach, w sekcji Harmonogram",
  "servers.hours.marked.title": "Godziny oznaczone jako gorsze",
  "servers.hours.marked.none":
    "Żaden dzień tygodnia ani godzina nie jest oznaczona jako wyraźnie gorsza dla tego serwera",
  "servers.hours.marked.aria": "Godziny oznaczone jako gorsze: {name}",
  "servers.hours.col.when": "Dzień tygodnia i godzina",
  "servers.hours.col.kind": "Rodzaj",
  "servers.hours.col.change": "Zmiana",
  "servers.hours.log.title": "Zmiany wprowadzone przez strojenie",
  "servers.hours.log.none":
    "Strojenie nie zmieniło niczego w godzinach tego serwera",
  "servers.hours.log.aria": "Zmiany godzin dostawcy: {name}",
  "servers.hours.change.lower": "Obniżony priorytet",
  "servers.hours.change.hold": "Wstrzymany",
  "servers.hours.change.restore": "Zakończono",
  "servers.hours.undone": "Cofnięto",
  "servers.hours.undo": "Cofnij",
  "servers.hours.undo.aria":
    "Cofnij zmianę godzin dostawcy: {name}; serwer przechodzi na tryb Tylko sugeruj",
} satisfies Record<keyof typeof servers, string>;
