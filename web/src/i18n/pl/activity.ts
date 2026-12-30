import type { activity } from "../en/activity.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plActivity = {
  "activity.hooks.loadFailed": "Nie udało się załadować dziennika aktywności",
  "activity.hooks.markFailed": "Nie udało się oznaczyć wpisów jako przeczytane",
  "activity.hooks.logFailed": "Nie udało się załadować dziennika",
  "activity.hooks.levelFailed": "Nie udało się zmienić poziomu dziennika",
  "activity.retry.added":
    "{name} nie powiodło się; dodano inne wydanie jako {to}",
  "activity.retry.none": "{name} nie powiodło się; nie dodano innego wydania",
  "activity.retry.openNew": "Otwórz nowe zadanie",
  "activity.retry.reason.no_indexers":
    "Nie skonfigurowano żadnego indeksera do wyszukiwania",
  "activity.retry.reason.indexers_failed": "Żaden indekser nie odpowiedział",
  "activity.retry.reason.no_results": "Indeksery niczego nie znalazły",
  "activity.retry.reason.no_match": "Żaden wynik nie był tym samym wydaniem",
  "activity.retry.reason.search_failed": "Wyszukiwanie nie powiodło się",
  "activity.retry.reason.result_expired":
    "Wynik wygasł, zanim udało się go dodać",
  "activity.retry.reason.torrents_off": "BitTorrent nie jest tu włączony",
  "activity.retry.reason.fetch_failed": "Nie udało się pobrać torrenta",
  "activity.retry.reason.duplicate": "To wydanie jest już zadaniem",
  "activity.retry.reason.route_refused": "Routing kategorii odrzucił torrent",
  "activity.retry.reason.add_refused": "Gonzo odmówił dodania wydania",
  "activity.retry.reason.add_failed": "Dodanie wydania nie powiodło się",
  "activity.retry.reason.interrupted":
    "Gonzo zatrzymał się w trakcie wyszukiwania",
  "activity.retry.reason.shutting_down": "Gonzo się wyłączał",
  "activity.retry.reason.protocol_tried":
    "To wydanie zostało już wypróbowane w tym protokole",
  "activity.source.all": "Wszystkie źródła",
  "activity.source.job": "Zadanie",
  "activity.source.server": "Serwer",
  "activity.source.storage": "Pamięć",
  "activity.source.scheduler": "Harmonogram",
  "activity.source.settings": "Ustawienia",
  "activity.source.audit": "Audyt",
  "activity.source.notification": "Powiadomienie",
  "activity.source.queue": "Kolejka",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Kopia zapasowa",
  "activity.source.plugin": "Wtyczka",
  "activity.day.today": "Dzisiaj · {date}",
  "activity.day.yesterday": "Wczoraj · {date}",
  "activity.event.jobAdded": "Dodano zadanie",
  "activity.event.jobFailed": "Zadanie nie powiodło się",
  "activity.event.jobNotImported": "Wynik nie został zaimportowany",
  "activity.event.jobHeld": "Zadanie wstrzymane",
  "activity.event.jobCompleted": "Zadanie ukończone",
  "activity.event.diskLow": "Wolne miejsce poniżej progu",
  "activity.event.serverDown": "Serwer niedostępny",
  "activity.event.quotaLow": "Limit serwera",
  "activity.event.queueFinished": "Kolejka zakończona",
  "activity.event.queuePaused": "Kolejka wstrzymana",
  "activity.event.queueResumed": "Kolejka wznowiona",
  "activity.event.updateAvailable": "Dostępna aktualizacja",
  "activity.event.backupUploadFailed":
    "Wysłanie kopii zapasowej nie powiodło się",
  "activity.group.chat": "Czat",
  "activity.group.push": "Push",
  "activity.group.email": "E-mail",
  "activity.group.homeMedia": "Dom i multimedia",
  "activity.group.other": "Inne",
  "activity.channel.email": "E-mail (SMTP)",
  "activity.channel.ntfy": "Temat {topic} na {host}",
  "activity.channel.webhookSigned":
    "POST JSON na dowolny adres URL, podpisany HMAC-SHA256",
  "activity.channel.webhook": "POST JSON na dowolny adres URL",
  "activity.channel.email.summary": "SMTP przez {host}, do {to}",
  "activity.channel.apprise": "POST do punktu końcowego Apprise API",
  "activity.row.markRead.aria": "Oznacz jako przeczytane: {title}",
  "activity.tabs.all": "Wszystkie",
  "activity.tabs.unread": "Nieprzeczytane",
  "activity.tabs.warnings": "Ostrzeżenia",
  "activity.tabs.errors": "Błędy",
  "activity.tabs.audit": "Audyt",
  "activity.page.eyebrow": "System",
  "activity.page.title": "Dziennik aktywności",
  "activity.page.sub":
    "Wszystko, co zrobił Gonzo, i wszystko, co z nim zrobiono, od najnowszych. Sekrety są ukryte",
  "activity.page.follow": "Śledź na żywo",
  "activity.page.markAllRead": "Oznacz wszystko jako przeczytane",
  "activity.page.export": "Eksportuj",
  "activity.list.aria": "Aktywność",
  "activity.list.loading": "Ładowanie dziennika aktywności",
  "activity.list.loadEarlier": "Załaduj wcześniejsze zdarzenia",
  "activity.filters.search": "Szukaj zdarzeń",
  "activity.filters.source": "Źródło",
  "activity.empty.title": "Nic się jeszcze nie wydarzyło",
  "activity.empty.noMatch": "Brak pasujących wpisów",
  "activity.empty.body":
    "Tutaj pojawiają się ukończone zadania, niedostępne serwery, zmiany ustawień i logowania.",
  "activity.empty.noMatchBody":
    "Zmień kartę, źródło lub wyszukiwanie, aby zobaczyć więcej.",
  "activity.logs.title": "Surowe dzienniki",
  "activity.logs.sub": "Ustrukturyzowany JSON, z ukrytymi sekretami",
  "activity.logs.level": "Poziom",
  "activity.logs.empty": "Brak wierszy dziennika na tym poziomie.",
  "activity.logs.debugHint":
    "Wiersze debugowania są zachowywane tylko, gdy włączone jest logowanie debugowania.",
  "activity.logs.download": "Pobierz dzienniki",
  "activity.logs.debugUntil": "Debugowanie do {time} · Zatrzymaj",
  "activity.logs.debug15": "Debugowanie przez 15 min",
  "activity.bell.label": "Powiadomienia",
  "activity.bell.labelUnread": "Powiadomienia, nieprzeczytane: {count}",
  "activity.bell.panel.aria": "Ostatnia aktywność",
  "activity.bell.empty": "Na razie nic.",
  "activity.bell.list.aria": "Ostatnie wpisy",
  "activity.bell.open": "Otwórz dziennik aktywności",
  "activity.bell.view": "Zobacz aktywność",
  "activity.event.debridPremium": "Wygasanie premium debrid",
  "activity.event.seedingGoal": "Osiągnięto cel seedowania",
  "activity.event.killSwitch": "Wyłącznik awaryjny torrentów",
  "activity.coded.seedingGoal.title": "{name} osiągnął swój cel seedowania",
  "activity.coded.seedingGoal.ratio": "Osiągnięto współczynnik {ratio}.",
  "activity.coded.seedingGoal.time": "Seedowano przez {minutes} min.",
  "activity.coded.killSwitch.down":
    "Sieć torrentów niedostępna: torrenty są wstrzymane",
  "activity.coded.killSwitch.up":
    "Sieć torrentów wróciła: torrenty są kontynuowane",
  "activity.coded.killSwitch.reason.noInterface":
    "Nie wybrano interfejsu sieciowego.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "Nie można wyświetlić interfejsów sieciowych.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "Interfejs {interface} jest wyłączony.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "Interfejs {interface} nie ma adresu.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "Interfejs {interface} nie istnieje.",
  "activity.coded.killSwitch.reason.noProxy":
    "Nie ustawiono serwera proxy SOCKS5.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "Adres serwera proxy SOCKS5 jest nieprawidłowy.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "Serwer proxy SOCKS5 nie odpowiada.",
  "activity.coded.killSwitch.reason.unknown":
    "Ścieżka sieciowa jest nieużyteczna.",
  "activity.coded.debridPremium.ending":
    "{name}: premium kończy się za {days, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "activity.coded.debridPremium.today": "{name}: premium kończy się dzisiaj",
  "activity.coded.debridPremium.ended": "{name}: premium wygasło",
  "activity.coded.debridPremium.detail":
    "Konto {service} {name}, premium do {date}. Odnów je, aby pobieranie przez to konto trwało dalej.",
  "activity.coded.source.down":
    "{kind, select, debrid {Konto debrid} remote {Zdalne źródło} http {Witryna} other {Źródło}} {name}: nie działa",
  "activity.coded.source.up":
    "{kind, select, debrid {Konto debrid} remote {Zdalne źródło} http {Witryna} other {Źródło}} {name}: znów działa",
  "activity.coded.source.reason.tokenRefused": "Usługa odrzuciła token API.",
  "activity.coded.source.reason.premiumExpired": "Premium wygasło.",
  "activity.coded.source.reason.serviceDown": "Usługa zawodzi.",
  "activity.coded.source.reason.unreachable": "Źródło jest nieosiągalne.",
  "activity.coded.source.reason.unknown": "Nie działa.",
  "activity.event.sourceDown": "Źródło nie działa lub wróciło",
} satisfies Record<keyof typeof activity, string>;
