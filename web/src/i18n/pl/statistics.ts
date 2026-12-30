import type { statistics } from "../en/statistics.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plStatistics = {
  "statistics.model.days":
    "{count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "statistics.model.overHours": ">{n} h",
  "statistics.model.hoursRange": "{from}–{to} h",
  "statistics.model.other": "Inne",
  "statistics.reason.missing_articles": "Zbyt wiele brakujących artykułów",
  "statistics.reason.password": "Błędne lub brakujące hasło archiwum",
  "statistics.reason.nzb_fetch": "Nie udało się pobrać NZB",
  "statistics.reason.no_space": "Brak miejsca na dysku",
  "statistics.reason.repair_failed": "Naprawa nie powiodła się",
  "statistics.reason.extract_failed": "Rozpakowywanie powiodło się",
  "statistics.reason.interrupted": "Przerwane przez restart",
  "statistics.reason.cancelled": "Anulowane",
  "statistics.reason.other": "Inne powody",
  "statistics.hooks.loadError": "Nie udało się załadować statystyk",
  "statistics.page.eyebrow": "Wgląd",
  "statistics.page.title": "Statystyki",
  "statistics.page.sub":
    "Co Gonzo dla Ciebie zrobił, na podstawie rekordów zadań i liczników serwerów",
  "statistics.page.range.aria": "Zakres",
  "statistics.page.range.all": "Wszystko",
  "statistics.page.export": "Eksportuj",
  "statistics.page.loadError": "Nie udało się załadować statystyk",
  "statistics.page.loading": "Ładowanie statystyk…",
  "statistics.cards.downloaded": "Pobrano",
  "statistics.cards.fromCounters": "z liczników serwerów",
  "statistics.cards.vsPrevious": "w porównaniu z poprzednim okresem ({span})",
  "statistics.cards.jobsFinished": "Zakończone zadania",
  "statistics.cards.noneInRange": "brak w tym zakresie",
  "statistics.cards.succeeded": "powodzenie: {rate}",
  "statistics.cards.succeededRecovered":
    "{rate} powodzeń, {recovered} odzyskanych w innym protokole",
  "statistics.cards.avgSpeed": "Średnia prędkość",
  "statistics.cards.noSamples": "nie próbkowano jeszcze pobierań",
  "statistics.cards.whileDownloading": "podczas pobierania",
  "statistics.cards.savedByRepair": "Uratowane naprawą",
  "statistics.cards.jobsUnit": "zadań",
  "statistics.cards.wouldHaveFailed": "nie powiodłoby się bez par2",
  "statistics.cards.fallbackUsed": "Użycie serwerów zapasowych",
  "statistics.cards.noArticles": "nie policzono jeszcze artykułów",
  "statistics.cards.fallbackShare": "artykułów, {size} z serwerów zapasowych",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (tydzień): {size}",
  "statistics.volume.title": "Dzienny wolumen",
  "statistics.volume.sub":
    "Wolumen na {per, select, day {dzień} week {tydzień} other {miesiąc}}, wg {by, select, server {serwera} protocol {protokołu} other {kategorii}}",
  "statistics.volume.server": "Serwer",
  "statistics.volume.category": "Kategoria",
  "statistics.volume.protocol": "Protokół",
  "statistics.volume.splitAria": "Podziel wolumen według",
  "statistics.volume.loadingSplit": "Ładowanie podziału…",
  "statistics.volume.empty": "W tym zakresie nic nie pobrano.",
  "statistics.volume.aria":
    "Wolumen na {per, select, day {dzień} week {tydzień} other {miesiąc}} wg {by, select, server {serwera} protocol {protokołu} other {kategorii}}, {series}",
  "statistics.missing.title": "Brakujące artykuły według serwera",
  "statistics.missing.sub": "% żądanych artykułów, dziennie",
  "statistics.missing.aria":
    "Odsetek żądanych artykułów zgłoszonych jako brakujące, według serwera",
  "statistics.missing.empty":
    "W tym zakresie nie policzono jeszcze wyników artykułów.",
  "statistics.protocol.col.protocol": "Protokół",
  "statistics.protocol.title": "Wg protokołu",
  "statistics.protocol.name.nzb": "Usenet",
  "statistics.protocol.name.http": "HTTP",
  "statistics.protocol.name.torrent": "BitTorrent",
  "statistics.protocol.name.remote": "Pliki zdalne",
  "statistics.protocol.name.debrid": "Debrid",
  "statistics.category.title": "Według kategorii",
  "statistics.category.col.category": "Kategoria",
  "statistics.category.col.share": "Udział w bajtach",
  "statistics.category.col.volume": "Wolumen",
  "statistics.category.col.jobs": "Zadania",
  "statistics.category.col.success": "Powodzenie",
  "statistics.category.empty": "W tym zakresie nie zakończono żadnych zadań.",
  "statistics.heat.title": "Kiedy działają pobierania",
  "statistics.heat.sub": "Średnia prędkość według godziny i dnia tygodnia",
  "statistics.heat.empty":
    "Brak próbek prędkości w tym zakresie. Są zbierane podczas pobierania.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "bezczynność",
  "statistics.heat.aria": "Średnia prędkość według dnia tygodnia i godziny",
  "statistics.heat.ariaOverall":
    "Średnia prędkość według dnia tygodnia i godziny, łącznie {speed}",
  "statistics.duration.title": "Czas do ukończenia",
  "statistics.duration.sub":
    "Zadania według łącznej liczby minut od kolejki do wyniku",
  "statistics.duration.empty": "W tym zakresie nie ukończono żadnych zadań.",
  "statistics.duration.aria":
    "Ukończone zadania według minut od kolejki do wyniku",
  "statistics.failure.title": "Dlaczego zadania się nie powiodły",
  "statistics.failure.sub":
    "W zakresie: {count, plural, one {# niepowodzenie} few {# niepowodzenia} many {# niepowodzeń} other {# niepowodzenia}}",
  "statistics.failure.empty":
    "W tym zakresie żadne zadanie nie powiodło się ani nie zostało anulowane.",
  "statistics.quota.title": "Prognoza limitu",
  "statistics.quota.sub": "{name} przy tempie z ostatnich 7 dni",
  "statistics.quota.subNone": "Serwery z limitem",
  "statistics.quota.empty":
    "Żaden serwer nie ma limitu. Ustaw go na serwerze, aby zobaczyć, kiedy się wyczerpie.",
  "statistics.quota.used": "Użyto {used} z {total}",
  "statistics.quota.noTraffic":
    "Brak ruchu w ostatnich 7 dniach, więc nie ma czego prognozować.",
  "statistics.quota.lasts":
    "Przy {rate} dziennie limit wystarczy na około {days}, mniej więcej do {date}.",
  "statistics.quota.days":
    "{count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "statistics.quota.priced":
    "Koszt serwerów zapasowych w tym miesiącu: {amount}.",
  "statistics.quota.pricedTop":
    "Koszt serwerów zapasowych w tym miesiącu: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "najdroższe zadanie",
  "statistics.quota.blockTip": "Mniejsze użycie bloków",
  "statistics.quota.noCost": "Brak kosztów",
  "statistics.quota.noCostBody":
    "Gonzo zapisuje bajty dostarczone codziennie przez każdy serwer, więc koszt pojawi się tutaj, gdy tylko serwer będzie miał cenę.",
  "statistics.users.title": "Użycie według użytkownika",
  "statistics.users.col.user": "Użytkownik",
  "statistics.users.col.bytes": "Pobrano",
  "statistics.users.col.allowance": "Limit",
  "statistics.users.col.completed": "Ukończone",
  "statistics.users.col.failed": "Nieudane",
  "statistics.users.system": "System",
  "statistics.users.none": "Brak",
  "statistics.users.empty": "Brak pobrań w tym zakresie",
} satisfies Record<keyof typeof statistics, string>;
