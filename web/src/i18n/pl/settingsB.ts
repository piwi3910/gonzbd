import type { settingsB } from "../en/settingsB.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plSettingsB = {
  "settings.import.neverMigrated": "Nigdy nie migrowane, z założenia",
  "settings.import.queueAndHistory": "Kolejka i historia",
  "settings.import.summaryMore": "{list}, jeszcze {count}",
  "settings.importPage.backupMade":
    "Najpierw utworzono kopię zapasową o nazwie {name}. ",
  "settings.importPage.cancel": "Anuluj import",
  "settings.importPage.changeHost":
    "Zmień host w aplikacjach używających API na ten, aby używały Gonzo.",
  "settings.importPage.check.connected": "Połączono.",
  "settings.importPage.check.failed": "Niepowodzenie.",
  "settings.importPage.check.ok": "OK.",
  "settings.importPage.check.problem": "Problem.",
  "settings.importPage.check.skipped": "Pominięto.",
  "settings.importPage.checks.folders": "Kontrole folderów",
  "settings.importPage.checks.servers": "Kontrole połączeń z serwerami",
  "settings.importPage.chooseFile": "Najpierw wybierz plik sabnzbd.ini.",
  "settings.importPage.col.item": "Element",
  "settings.importPage.col.outcome": "Wynik",
  "settings.importPage.eyebrow": "Konfiguracja",
  "settings.importPage.finished": "Import zakończony.",
  "settings.importPage.imported": "Co zaimportowano",
  "settings.importPage.kind.apiKey": "Klucz API",
  "settings.importPage.kind.category": "Kategoria",
  "settings.importPage.kind.folder": "Folder",
  "settings.importPage.kind.rssFeed": "Kanał RSS",
  "settings.importPage.kind.server": "Serwer",
  "settings.importPage.kind.speedLimit": "Limit prędkości",
  "settings.importPage.last.noRollback":
    "Nie można już tego wycofać, ponieważ ustawienia zostały zmienione po imporcie.",
  "settings.importPage.last.sub": "Zastosowano {when}.",
  "settings.importPage.last.title": "Ostatni import",
  "settings.importPage.preview": "Podgląd importu",
  "settings.importPage.progress": "Postęp",
  "settings.importPage.reading": "Odczytywanie…",
  "settings.importPage.rollback": "Wycofaj ten import",
  "settings.importPage.rollbackFailed": "Nie udało się wycofać: {error}",
  "settings.importPage.step.apply": "Zastosuj",
  "settings.importPage.step.mapPaths": "Mapuj ścieżki",
  "settings.importPage.step.review": "Przejrzyj",
  "settings.importPage.step.upload": "Wgraj sabnzbd.ini",
  "settings.importPage.sub":
    "Nic nie jest zapisywane, dopóki nie zastosujesz. Kopia do wycofania Twoich bieżących ustawień jest zachowywana.",
  "settings.importPage.title": "Importuj z SABnzbd",
  "settings.importPage.unavailable.body":
    "Import z SABnzbd nie jest dostępny na tym serwerze.",
  "settings.importPage.unavailable.title": "Import jest niedostępny",
  "settings.importPage.undo":
    "Cofnij w każdej chwili w Ustawienia › Kopia zapasowa i import.",
  "settings.importPage.upload.aria": "Wgraj sabnzbd.ini",
  "settings.importPage.upload.label": "Plik konfiguracji SABnzbd (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Przenosi serwery, kategorie, klucze API, kanały RSS z ich filtrami, sortery, foldery i limit prędkości z pliku sabnzbd.ini. Kolejka i historia nie są importowane i żadne skrypty nie są uruchamiane.",
  "settings.importPage.upload.title": "Wgraj swoją konfigurację",
  "settings.importPage.wrong": "Coś poszło nie tak",
  "settings.importReview.all.caption":
    "Każde ustawienie SABnzbd i co się z nim dzieje",
  "settings.importReview.all.summary": "Wszystkie ustawienia w pliku ({count})",
  "settings.importReview.apply":
    "Zastosuj {count, plural, one {# ustawienie} few {# ustawienia} many {# ustawień} other {# ustawienia}}",
  "settings.importReview.categories.aria": "Kategorie w pliku",
  "settings.importReview.categories.title": "Kategorie",
  "settings.importReview.category.changes": "Zmienia {list}",
  "settings.importReview.category.changes.fallback": "kategorię",
  "settings.importReview.category.completeFolder": "(folder ukończonych)",
  "settings.importReview.category.import.aria": "Importuj kategorię {name}",
  "settings.importReview.col.action": "Akcja",
  "settings.importReview.col.category": "Kategoria",
  "settings.importReview.col.check": "Kontrola",
  "settings.importReview.col.connections": "Połączenia",
  "settings.importReview.col.detail": "Szczegóły",
  "settings.importReview.col.feed": "Kanał",
  "settings.importReview.col.folder": "Folder",
  "settings.importReview.col.import": "Importuj",
  "settings.importReview.col.key": "Klucz",
  "settings.importReview.col.mapsTo": "Mapuje na",
  "settings.importReview.col.result": "Wynik",
  "settings.importReview.col.rules": "Reguły",
  "settings.importReview.col.sabPath": "Ścieżka SABnzbd",
  "settings.importReview.col.scope": "Zakres",
  "settings.importReview.col.server": "Serwer",
  "settings.importReview.col.setting": "Ustawienie",
  "settings.importReview.col.status": "Stan",
  "settings.importReview.conflicts.title": "Sprawdź to przed zastosowaniem",
  "settings.importReview.count.category":
    "{count, plural, one {# kategoria} few {# kategorie} many {# kategorii} other {# kategorii}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# zduplikowany serwer} few {# zduplikowane serwery} many {# zduplikowanych serwerów} other {# zduplikowanego serwera}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# kanał RSS} few {# kanały RSS} many {# kanałów RSS} other {# kanału RSS}}",
  "settings.importReview.count.key":
    "{count, plural, one {# klucz} few {# klucze} many {# kluczy} other {# klucza}}",
  "settings.importReview.count.path":
    "{count, plural, one {# ścieżka} few {# ścieżki} many {# ścieżek} other {# ścieżki}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# ścieżka do zmapowania} few {# ścieżki do zmapowania} many {# ścieżek do zmapowania} other {# ścieżki do zmapowania}}",
  "settings.importReview.count.server":
    "{count, plural, one {# serwer} few {# serwery} many {# serwerów} other {# serwera}}",
  "settings.importReview.dup.addSecond": "Dodaj jako drugi wpis",
  "settings.importReview.dup.replace": "Zastąp bieżący",
  "settings.importReview.dup.skip": "Pomiń, zachowaj bieżący",
  "settings.importReview.endNote":
    "Najpierw tworzona jest kopia zapasowa Twoich bieżących ustawień, widoczna w Ustawienia › Kopia zapasowa i import. Stamtąd możesz ją w każdej chwili cofnąć.",
  "settings.importReview.failed": "Import nie powiódł się",
  "settings.importReview.feed.alreadyHere": "Już istnieje jako {name}",
  "settings.importReview.feed.alreadyHere.fallback": "kanał",
  "settings.importReview.feed.import.aria": "Importuj kanał {name}",
  "settings.importReview.feed.new": "Nowy",
  "settings.importReview.feed.newOff": "Nowy, wyłączony",
  "settings.importReview.feed.notImported": "Nie zaimportowano, {reason}",
  "settings.importReview.feeds.aria": "Kanały RSS w pliku",
  "settings.importReview.feeds.sub":
    "Adresy są tu ukryte, ponieważ zawierają klucz Twojego indeksatora. Kanały zachowują stan włączenia, a to, co wymieniają teraz, jest oznaczone jako widziane, więc przy pierwszym uruchomieniu nic nie zostanie pobrane.",
  "settings.importReview.feeds.title": "Kanały RSS",
  "settings.importReview.importing": "Importowanie…",
  "settings.importReview.item.changed": "zmieniono",
  "settings.importReview.item.supported": "obsługiwane",
  "settings.importReview.key.import.aria": "Importuj klucz: {scope}",
  "settings.importReview.key.replaces": "Zastępuje bieżący klucz",
  "settings.importReview.key.same": "Taki sam jak bieżący",
  "settings.importReview.keys.aria": "Klucze API w pliku",
  "settings.importReview.keys.sub":
    "Zachowane, aby aplikacje używające API działały dalej po zmianie ich hosta",
  "settings.importReview.keys.title": "Klucze API",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Te ustawienia SABnzbd nie mają odpowiednika w Gonzo lub są poza zakresem",
  "settings.importReview.notImported.title": "Nie zaimportowano",
  "settings.importReview.note.noTls": "bez TLS",
  "settings.importReview.note.priority": "priorytet {n}",
  "settings.importReview.note.role": "rola: {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "użytkownik {name}",
  "settings.importReview.nothingSelected": "Nic nie zaznaczono",
  "settings.importReview.path.free": " · wolne: {size}",
  "settings.importReview.path.mapsTo.aria": "Mapuje na dla: {path}",
  "settings.importReview.path.notMapped": "Niezmapowane",
  "settings.importReview.path.placeholder": "Wybierz folder",
  "settings.importReview.paths.aria": "Foldery do zmapowania",
  "settings.importReview.paths.sub":
    "Foldery SABnzbd pochodzą z innej maszyny lub kontenera. Zmapuj każdy na folder, w którym Gonzo może zapisywać.",
  "settings.importReview.paths.title": "Ścieżki",
  "settings.importReview.scope.main": "Pełny dostęp",
  "settings.importReview.scope.nzb": "Tylko dodawanie",
  "settings.importReview.server.addAs": "Dodaj jako {name}",
  "settings.importReview.server.addFallback":
    "Dodaj jako zapasowy, priorytet {n}",
  "settings.importReview.server.cannotBeImported": "nie można zaimportować",
  "settings.importReview.server.cannotImport": "Nie można zaimportować",
  "settings.importReview.server.changes": "Zmienia {list}",
  "settings.importReview.server.duplicate.aria": "Akcja dla duplikatu: {name}",
  "settings.importReview.server.import.aria": "Importuj serwer {name}",
  "settings.importReview.server.matches": "Pasuje do {name}",
  "settings.importReview.server.matches.fallback": "serwera",
  "settings.importReview.server.new": "Nowy",
  "settings.importReview.servers.aria": "Serwery w pliku",
  "settings.importReview.servers.sub":
    "Hasła pozostają zamaskowane; są importowane w niezmienionej postaci",
  "settings.importReview.servers.title": "Serwery",
  "settings.importReview.speed.apply": "Zastosuj limit prędkości",
  "settings.importReview.speed.noLimit": "bez limitu",
  "settings.importReview.speed.none": "brak",
  "settings.importReview.speed.sub": "Limit SABnzbd {raw} stanie się {limit}",
  "settings.importReview.speed.subCurrent":
    "Limit SABnzbd {raw} stanie się {limit} (obecnie {current})",
  "settings.importReview.speed.title": "Limit prędkości",
  "settings.importReview.stat.allSupported": "Wszystko jest obsługiwane",
  "settings.importReview.stat.needsDecision": "Wymaga decyzji",
  "settings.importReview.stat.notSupported": "Nieobsługiwane",
  "settings.importReview.stat.nothingWaits": "Nic na Ciebie nie czeka",
  "settings.importReview.stat.settings": "ustawień",
  "settings.importReview.stat.willImport": "Zostanie zaimportowane",
  "settings.importReview.stillSab.body":
    "Zaimportowanie kluczy API ich nie przenosi. Po zastosowaniu zmień host w każdej aplikacji na ten albo zatrzymaj SABnzbd i daj Gonzo jego port.",
  "settings.importReview.stillSab.title":
    "Aplikacje używające API nadal wskazują na SABnzbd",
  "settings.integrationsPane.addFolder": "Dodaj dodatkowy folder",
  "settings.integrationsPane.addMapping": "Dodaj kolejne mapowanie ścieżki",
  "settings.integrationsPane.anotherPath": "Inna ścieżka",
  "settings.integrationsPane.anotherPath.hint":
    "Wygrywa najdłuższa pasująca ścieżka Gonzo",
  "settings.integrationsPane.clientsSeen": "Zaobserwowani klienci",
  "settings.integrationsPane.clientsSeen.hint":
    "Narzędzia, które wywołały API w ciągu ostatnich {hours} h",
  "settings.integrationsPane.description":
    "Inne narzędzia łączą się z Gonzo przez jego API pod adresem {where}, z kluczem poniżej.",
  "settings.integrationsPane.extraFolder": "Dodatkowy folder",
  "settings.integrationsPane.extraFolder.n": "Dodatkowy folder {n}",
  "settings.integrationsPane.extraFolders":
    "Dodatkowe foldery, z których API może dodawać pliki",
  "settings.integrationsPane.extraFolders.hint":
    "Oprócz folderów obserwowanego, niekompletnych i ukończonych; dla narzędzi dodających pliki NZB według ścieżki",
  "settings.integrationsPane.gonzoPath.n": "Ścieżka Gonzo {n}",
  "settings.integrationsPane.host": "host {host}, port {port}",
  "settings.integrationsPane.keysFailed": "Nie udało się załadować kluczy API",
  "settings.integrationsPane.lastSeen": "Ostatnio widziano: {list}",
  "settings.integrationsPane.noClient": "Nie zaobserwowano jeszcze klienta",
  "settings.integrationsPane.noneYet": "Brak",
  "settings.integrationsPane.pathSeen": "Ścieżka widziana przez narzędzie",
  "settings.integrationsPane.pathSeen.hint":
    "Gdy kontener narzędzia montuje pobrane pliki w innym miejscu",
  "settings.integrationsPane.pathSeen.n":
    "Ścieżka widziana przez narzędzie {n}",
  "settings.integrationsPane.removeFolder": "Usuń dodatkowy folder {n}",
  "settings.integrationsPane.removeMapping": "Usuń mapowanie ścieżki {n}",
  "settings.integrationsPane.report": "Zgłaszaj niepowodzenia",
  "settings.integrationsPane.report.hint":
    "Nieudane zadania są zgłaszane przez API jako nieudane, aby narzędzie, które je dodało, mogło wybrać inne wydanie",
  "settings.integrationsPane.save.aria": "Zapisz ustawienia dostępu do API",
  "settings.integrationsPane.saved": "Zapisano ustawienia dostępu do API",
  "settings.integrationsPane.settingsFailed":
    "Nie udało się załadować tych ustawień",
  "settings.integrationsPane.title": "Dostęp do API",
  "settings.kioskDialogs.copyFailed": "Nie udało się skopiować",
  "settings.kioskDialogs.copyFailed.body": "Zaznacz link i skopiuj go ręcznie.",
  "settings.kioskDialogs.copyLink": "Kopiuj link",
  "settings.kioskDialogs.link.description":
    "Skopiuj go teraz. Jest pokazywany tylko raz; Gonzo przechowuje tylko skrót i nie może go pokazać ponownie.",
  "settings.kioskDialogs.link.hint":
    "Otwórz go raz na wyświetlaczu. Loguje jako przeglądający, a potem usuwa token z adresu.",
  "settings.kioskDialogs.link.hintRotated":
    "Stary link przestał działać, a kiosk został wylogowany. Otwórz ten na wyświetlaczu.",
  "settings.kioskDialogs.link.label": "Link do logowania",
  "settings.kioskDialogs.link.title": "Link do logowania dla {username}",
  "settings.kioskDialogs.linkCopied": "Skopiowano link",
  "settings.kioskDialogs.newLink.title":
    "Nowy link do logowania dla {username}",
  "settings.kioskDialogs.revoke.action": "Unieważnij token",
  "settings.kioskDialogs.revoke.body":
    "{username} zostaje od razu wylogowany i nie może się zalogować, dopóki nie zmienisz tokenu, aby utworzyć nowy link.",
  "settings.kioskDialogs.revoke.title":
    "Unieważnić token użytkownika {username}?",
  "settings.kioskDialogs.revoked":
    "Token użytkownika {username} został unieważniony",
  "settings.kioskDialogs.rotate.action": "Zmień token",
  "settings.kioskDialogs.rotate.body":
    "Obecny link przestaje działać, a {username} zostaje od razu wylogowany. Dostajesz nowy link do otwarcia na wyświetlaczu.",
  "settings.kioskDialogs.rotate.title": "Zmienić token użytkownika {username}?",
  "settings.mcp.access": "Dostęp",
  "settings.mcp.access.hint":
    "Wyślij klucz z zakresem MCP (Klucze API według aplikacji) lub osobisty token (Osobiste tokeny API) jako nagłówek Bearer. Nic innego nie jest akceptowane, nawet w adresie.",
  "settings.mcp.address": "Adres",
  "settings.mcp.address.hint": "Podaj ten adres klientowi MCP asystenta",
  "settings.mcp.claudeCode": "Claude Code: dodaj z terminala",
  "settings.mcp.claudeConfig": "Claude Code: wpis mcpServers (.mcp.json)",
  "settings.mcp.description":
    "Pozwala asystentowi AI odczytać kolejkę, historię i powód, dla którego zadanie czeka lub się nie powiodło. Tylko odczyt: nic tu nie może zmienić kolejki, a sekrety są usuwane z każdej odpowiedzi.",
  "settings.mcp.desktop":
    "Plik konfiguracji Claude Desktop uruchamia lokalne programy i nie ma pola na nagłówek, więc połącz go przez program przekazujący na ten adres. Zastąp YOUR_KEY_OR_TOKEN kluczem lub tokenem.",
  "settings.mcp.enable": "Włącz serwer MCP",
  "settings.mcp.enable.hint":
    "Domyślnie wyłączone. Gdy wyłączone, adres odpowiada 404.",
  "settings.mcp.generic": "Dowolny klient: adres i nagłówek",
  "settings.mcp.loadFailed": "Nie udało się załadować ustawień serwera MCP",
  "settings.mcp.off": "Serwer MCP jest wyłączony",
  "settings.mcp.on": "Serwer MCP jest włączony",
  "settings.mcp.saveFailed": "Nie udało się zapisać ustawień serwera MCP",
  "settings.mcp.title": "Serwer MCP",
  "settings.mcp.tools": "Narzędzia: {tools}",
  "settings.qbit.address": "Adres",
  "settings.qbit.address.hint":
    "Dodaj Gonzo jako klienta pobierania qBittorrent w aplikacji z tymi wartościami",
  "settings.qbit.credentials": "Logowanie",
  "settings.qbit.enable": "Włącz API zgodne z qBittorrent",
  "settings.qbit.enable.hint":
    "Domyślnie włączone. Gdy jest wyłączone, API odpowiada 404.",
  "settings.qbit.host": "Host",
  "settings.qbit.keys":
    "Nazwa użytkownika: dowolna. Hasło: klucz API (główny lub dla aplikacji; jego zakres ogranicza, co aplikacja może zrobić).",
  "settings.qbit.loadFailed": "Nie udało się wczytać ustawień API qBittorrent",
  "settings.qbit.off": "API zgodne z qBittorrent jest wyłączone",
  "settings.qbit.on": "API zgodne z qBittorrent jest włączone",
  "settings.qbit.port": "Port",
  "settings.qbit.saveFailed": "Nie udało się zapisać ustawień API qBittorrent",
  "settings.qbit.urlBase": "Baza URL",
  "settings.qbit.urlBase.empty": "(pusta)",
  "settings.metricsSection.description":
    "Format Prometheus pod /metrics dla Grafana lub dowolnego scrapera",
  "settings.metricsSection.expose": "Udostępnij /metrics",
  "settings.metricsSection.expose.hint":
    "Wymaga klucza metryk lub nie wymaga go w zaufanej sieci",
  "settings.metricsSection.getDashboard": "Pobierz JSON panelu",
  "settings.metricsSection.grafana": "Panel Grafana",
  "settings.metricsSection.grafana.aria": "Adres Grafana",
  "settings.metricsSection.grafana.hint": "Link pokazywany w Diagnostyce",
  "settings.metricsSection.grafanaCleared": "Wyczyszczono adres Grafana",
  "settings.metricsSection.grafanaSaved": "Zapisano adres Grafana",
  "settings.metricsSection.loadFailed":
    "Nie udało się załadować ustawień metryk",
  "settings.metricsSection.off": "/metrics jest wyłączone",
  "settings.metricsSection.on": "/metrics jest włączone",
  "settings.metricsSection.saveFailed": "Nie udało się zapisać ustawień metryk",
  "settings.metricsSection.title": "Metryki",
  "settings.metricsSection.trusted": "Zaufana sieć",
  "settings.metricsSection.trusted.aria": "Zaufana sieć nie wymaga klucza",
  "settings.metricsSection.trusted.hint":
    "Adresy lokalne odczytują /metrics bez klucza. Za proxy wymień je najpierw jako zaufane proxy",
  "settings.model.noLimit": "Bez limitu",
  "settings.model.pp.downloadOnly": "Tylko pobierz",
  "settings.model.pp.repairExtract": "Napraw i rozpakuj",
  "settings.model.pp.repairExtractDelete": "Napraw, rozpakuj, usuń archiwa",
  "settings.model.pp.repairOnly": "Tylko napraw",
  "settings.model.ppShort.downloadOnly": "Tylko pobierz",
  "settings.model.ppShort.repairExtract": "Naprawa, rozpakowanie",
  "settings.model.ppShort.repairExtractDelete":
    "Naprawa, rozpakowanie, usunięcie",
  "settings.model.ppShort.repairOnly": "Tylko naprawa",
  "settings.model.priority.force": "Wymuś",
  "settings.model.priority.high": "Wysoki",
  "settings.model.priority.low": "Niski",
  "settings.model.priority.normal": "Normalny",
  "settings.networkPane.listen": "Adres nasłuchu",
  "settings.networkPane.listen.hint":
    "Ustawiany przez GONZO_LISTEN; zmiana wymaga ponownego uruchomienia",
  "settings.networkPane.news.description":
    "Proxy SOCKS5 dla połączeń z serwerami newsów. Serwer może mieć własne proxy w swoich ustawieniach, które wygrywa z tym. TLS pozostaje szyfrowany end to end: certyfikat serwera jest sprawdzany względem nazwy serwera newsów",
  "settings.networkPane.news.footerNote":
    "Serwery łączą się ponownie przez nie od razu",
  "settings.networkPane.news.hint":
    "socks5://, z user:password@, gdy wymaga logowania. Hasło jest tu zamaskowane, co ukrywa je przed wzrokiem, ale nie jest szyfrowaniem. Pozostaw puste, aby nie używać",
  "settings.networkPane.news.removed": "Usunięto proxy serwerów newsów",
  "settings.networkPane.news.save": "Zapisz proxy serwerów newsów",
  "settings.networkPane.news.saved": "Zapisano proxy serwerów newsów",
  "settings.networkPane.news.title": "Proxy serwerów newsów",
  "settings.networkPane.proxyAddress": "Adres proxy",
  "settings.networkPane.publicUrl": "Publiczny adres URL",
  "settings.networkPane.publicUrl.hint":
    "Adres, pod którym ludzie docierają do Gonzo. Klucze dostępu wymagają go za zwrotnym proxy. Obowiązuje po ponownym uruchomieniu",
  "settings.networkPane.publicUrl.locked":
    "Ustawiony przez GONZO_PUBLIC_URL lub plik konfiguracji; zmień go tam",
  "settings.networkPane.restartBody":
    "Zaufane proxy i publiczny adres URL są odczytywane przy uruchamianiu Gonzo. Zapisane wartości różnią się od używanych.",
  "settings.verifyTls.title": "Sprawdzanie certyfikatów",
  "settings.verifyTls.description":
    "Każde wywołanie sprawdza certyfikat serwera. Wyłącz to tylko dla celu z certyfikatem z podpisem własnym, któremu ufasz; wywołanie pozostaje szyfrowane, ale każdy certyfikat jest akceptowany.",
  "settings.verifyTls.class.indexers": "Indeksatory",
  "settings.verifyTls.class.webhooks": "Webhooki",
  "settings.verifyTls.class.remote": "Źródła zdalne",
  "settings.verifyTls.hint.indexers":
    "Wyszukiwania i pobierania z Twoich indeksatorów i Prowlarra. Dotyczy tylko własnego adresu indeksatora.",
  "settings.verifyTls.hint.webhooks":
    "Wywołania Twoich webhooków powiadomień. Dotyczy tylko własnego adresu webhooka.",
  "settings.verifyTls.hint.remote":
    "Źródła zdalne przez FTPS, WebDAV i S3. Certyfikat przypięty do źródła nadal musi się zgadzać.",
  "settings.verifyTls.confirm": "Rozumiem ryzyko",
  "settings.verifyTls.confirm.hint":
    "Wywołania dla {classes} zaakceptują każdy certyfikat, więc ktoś na trasie mógłby je odczytać lub zmienić i zobaczyć przenoszone klucze.",
  "settings.verifyTls.save": "Zapisz sprawdzanie certyfikatów",
  "settings.verifyTls.saved": "Zapisano sprawdzanie certyfikatów",
  "settings.verifyTls.footerNote":
    "Usługi debrid, sprawdzanie aktualizacji, instalacje wtyczek i cele kopii zapasowych zawsze weryfikują. Każda zmiana trafia do dziennika aktywności.",
  "settings.verifyTls.warning.title": "Sprawdzanie certyfikatów jest wyłączone",
  "settings.verifyTls.warning.body":
    "Certyfikaty nie są weryfikowane dla {classes}. {count, plural, other {Te wywołania akceptują każdy certyfikat, dopóki nie włączysz sprawdzania ponownie.}}",
  "settings.networkPane.restartTitle":
    "Uruchom ponownie Gonzo, aby zastosować te ustawienia",
  "settings.networkPane.reverse.description":
    "W co Gonzo wierzy w sprawie proxy przed nim",
  "settings.networkPane.reverse.footerNote":
    "Obowiązuje po ponownym uruchomieniu Gonzo",
  "settings.networkPane.reverse.save": "Zapisz ustawienia zwrotnego proxy",
  "settings.networkPane.reverse.saved": "Zapisano ustawienia zwrotnego proxy",
  "settings.networkPane.reverse.title": "Zwrotne proxy",
  "settings.networkPane.trusted": "Zaufane proxy",
  "settings.networkPane.trusted.hint":
    "Adresy lub zakresy CIDR, po jednym w wierszu, których X-Forwarded-For i X-Forwarded-Proto są uznawane. Obowiązuje po ponownym uruchomieniu",
  "settings.networkPane.trusted.locked":
    "Ustawione przez GONZO_TRUSTED_PROXIES lub plik konfiguracji; zmień je tam",
  "settings.networkPane.web.description":
    "Proxy dla pobierania linków, webhooków i sprawdzania aktualizacji. Serwery Usenet nie są przez nie osiągane, zobacz proxy serwerów newsów poniżej",
  "settings.networkPane.web.footerNote": "Obowiązuje od razu",
  "settings.networkPane.web.hint":
    "http://, https:// lub socks5://, z user:password@, gdy wymaga logowania. Pozostaw puste, aby nie używać",
  "settings.networkPane.web.removed": "Usunięto proxy żądań sieciowych",
  "settings.networkPane.web.save": "Zapisz proxy żądań sieciowych",
  "settings.networkPane.web.saved": "Zapisano proxy żądań sieciowych",
  "settings.networkPane.web.title": "Proxy żądań sieciowych",
  "settings.networkPane.what": "ustawienia sieci",
  "settings.notifLog.event.backupUploadFailed":
    "Wysłanie kopii zapasowej nie powiodło się",
  "settings.notifLog.event.diskLow": "Mało miejsca na dysku",
  "settings.notifLog.event.jobAdded": "Dodano zadanie",
  "settings.notifLog.event.jobCompleted": "Zadanie ukończone",
  "settings.notifLog.event.jobFailed": "Zadanie nie powiodło się",
  "settings.notifLog.event.jobNotImported": "Wynik nie został zaimportowany",
  "settings.notifLog.event.jobHeld": "Zadanie wstrzymane",
  "settings.notifLog.event.queueFinished": "Kolejka zakończona",
  "settings.notifLog.event.queuePaused": "Kolejka wstrzymana",
  "settings.notifLog.event.queueResumed": "Kolejka wznowiona",
  "settings.notifLog.event.quotaLow": "Limit serwera",
  "settings.notifLog.event.serverDown": "Serwer niedostępny",
  "settings.notifLog.event.test": "Test",
  "settings.notifLog.event.updateAvailable": "Dostępna aktualizacja",
  "settings.notifLog.method.email": "E-mail",
  "settings.notifLog.method.push": "Web push",
  "settings.notifLog.result.failed": "Niepowodzenie",
  "settings.notifLog.result.ok": "Wysłano",
  "settings.notifLog.result.retrying": "Ponawianie",
  "settings.notifLog.result.skipped": "Pominięto",
  "settings.notificationLog.allChannels": "Wszystkie kanały",
  "settings.notificationLog.allEvents": "Wszystkie zdarzenia",
  "settings.notificationLog.allResults": "Wszystkie wyniki",
  "settings.notificationLog.attempt": "próba {n}",
  "settings.notificationLog.channel": "Kanał",
  "settings.notificationLog.days":
    "{count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "settings.notificationLog.description":
    "Każde zdarzenie, które się zdarzyło, i każda próba jego dostarczenia, od najnowszych",
  "settings.notificationLog.empty":
    "Nic jeszcze się nie zdarzyło. Zdarzenia pojawiają się tu na bieżąco.",
  "settings.notificationLog.event": "Zdarzenie",
  "settings.notificationLog.footerNote":
    "Sekrety i tokeny w adresach webhooków nigdy nie są zachowywane. Stare wpisy są usuwane po okresie przechowywania.",
  "settings.notificationLog.keepFor": "Przechowuj przez",
  "settings.notificationLog.loadMore": "Załaduj więcej",
  "settings.notificationLog.noChannel":
    "Żaden kanał nie subskrybował tego zdarzenia.",
  "settings.notificationLog.noMatch":
    "Żadne zdarzenie nie pasuje do tych filtrów.",
  "settings.notificationLog.queuedAgain":
    "Zakolejkowano do ponownego wysłania.",
  "settings.notificationLog.resend": "Wyślij ponownie",
  "settings.notificationLog.resend.aria": "Wyślij ponownie do: {name}",
  "settings.notificationLog.resend.theDestination": "miejsca docelowego",
  "settings.notificationLog.result": "Wynik",
  "settings.notificationLog.skipped": "Pominięto: {reason}",
  "settings.notificationLog.title": "Dziennik powiadomień",
  "settings.notificationsSection.accessToken": "Token dostępu (opcjonalnie)",
  "settings.notificationsSection.addChannel": "Dodaj kanał",
  "settings.notificationsSection.appriseUrl": "Adres URL Apprise API",
  "settings.notificationsSection.configure": "Konfiguruj",
  "settings.notificationsSection.configure.aria": "Konfiguruj: {name}",
  "settings.notificationsSection.description":
    "Gdzie Gonzo informuje Cię o niepowodzeniach, braku miejsca na dysku i niedostępnych serwerach",
  "settings.notificationsSection.documentation": "Dokumentacja: {type}",
  "settings.notificationsSection.editor.addTitle": "Dodaj kanał: {type}",
  "settings.notificationsSection.editor.description":
    "Powiadomienia są wysyłane przez samego Gonzo. Sekrety są przechowywane, ale nigdy więcej nie pokazywane.",
  "settings.notificationsSection.editor.editTitle": "Edytuj kanał: {type}",
  "settings.notificationsSection.editor.saveFailed":
    "Nie udało się zapisać kanału",
  "settings.notificationsSection.empty":
    "Brak kanałów. Dodaj jeden, aby dostawać informacje o niepowodzeniach, braku miejsca na dysku i niedostępnych serwerach.",
  "settings.notificationsSection.enabled.aria": "Włączono: {name}",
  "settings.notificationsSection.failed": "Niepowodzenie {time}",
  "settings.notificationsSection.footerNote":
    "Dostarczenia są ponawiane kilka razy; niepowodzenie pojawia się w dzienniku aktywności.",
  "settings.notificationsSection.from": "Od",
  "settings.notificationsSection.optional": "{label} (opcjonalnie)",
  "settings.notificationsSection.password": "Hasło",
  "settings.notificationsSection.port": "Port",
  "settings.notificationsSection.security": "Zabezpieczenia",
  "settings.notificationsSection.security.none":
    "Brak (hasło nie jest wysyłane)",
  "settings.notificationsSection.sendFor": "Wysyłaj dla",
  "settings.notificationsSection.sent": "Wysłano {time}",
  "settings.notificationsSection.serverUrl": "Adres URL serwera",
  "settings.notificationsSection.signingSecret":
    "Tajny klucz podpisu (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "Host SMTP",
  "settings.notificationsSection.stored":
    "Zapisane. Wpisz nową wartość, aby je zastąpić.",
  "settings.notificationsSection.tag": "Tag (opcjonalnie)",
  "settings.notificationsSection.test.aria": "Wyślij test przez: {name}",
  "settings.notificationsSection.testSent":
    "Testowe powiadomienie wysłano przez: {name}.",
  "settings.notificationsSection.title": "Powiadomienia",
  "settings.notificationsSection.to": "Do",
  "settings.notificationsSection.to.hint":
    "Rozdziel kilka adresów przecinkami.",
  "settings.notificationsSection.topic": "Temat",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Zapisany. Wpisz nowy adres URL, aby go zastąpić.",
  "settings.notificationsSection.username": "Nazwa użytkownika",
  "settings.postProcessSection.action.download": "Pobierz mimo to",
  "settings.postProcessSection.action.fail":
    "Zakończ wcześnie niepowodzeniem i zgłoś przez API",
  "settings.postProcessSection.action.pause": "Wstrzymaj i zapytaj mnie",
  "settings.postProcessSection.check": "Sprawdzaj nowe zadania",
  "settings.postProcessSection.check.aria": "Kontrola kondycji",
  "settings.postProcessSection.check.hint":
    "Próbkuje {percent} artykułów, co najmniej {min}, na każdym włączonym serwerze",
  "settings.postProcessSection.deobfuscate":
    "Zmieniaj nazwy zaciemnionych plików",
  "settings.postProcessSection.deobfuscate.hint":
    "Nadaje plikom o nazwach podobnych do skrótów ich prawdziwą nazwę z nagłówków archiwów, tematu NZB lub typu pliku i nazywa największy plik multimedialny po zadaniu. Każda zmiana nazwy jest wymieniona w dzienniku zadania",
  "settings.postProcessSection.directUnpack":
    "Domyślnie bezpośrednie rozpakowywanie",
  "settings.postProcessSection.directUnpack.hint":
    "Rozpakowuj archiwa, gdy reszta się pobiera; przy dużych zadaniach kończy się szybciej, ale obciąża dysk bardziej",
  "settings.postProcessSection.failEarly": "Próg wczesnego niepowodzenia",
  "settings.postProcessSection.failEarly.hint":
    "Zgłoś niepowodzenie przez API od razu",
  "settings.postProcessSection.hardlink":
    "Twarde dowiązania ukończonych plików w trakcie pobierania",
  "settings.postProcessSection.hardlink.hint":
    "Plik kompletny i zweryfikowany (nie archiwum ani plik odzyskiwania) jest dowiązywany do folderu zadania w Ukończonych, gdy tylko jest gotowy. Wynik końcowy zachowuje dowiązania; jeśli zadanie się nie powiedzie, są ponownie usuwane. Wymaga niekompletnych i ukończonych w jednym systemie plików.",
  "settings.postProcessSection.hardlink.notPossible":
    "Teraz niemożliwe: {reason}",
  "settings.postProcessSection.health.description":
    "Pyta każdy serwer, czy próbka artykułów istnieje, zanim zużyje przepustowość",
  "settings.postProcessSection.health.title":
    "Kontrola kondycji przed pobraniem",
  "settings.postProcessSection.healthNote":
    "Ustawienia kontroli kondycji są w: {link}.",
  "settings.postProcessSection.healthNote.link": "Pamięć i kategorie",
  "settings.postProcessSection.incomplete":
    "Gdy zadanie wygląda na niekompletne",
  "settings.postProcessSection.incomplete.aria": "Akcja dla niekompletnych",
  "settings.postProcessSection.incomplete.hint":
    "Poniżej progu naprawialności nawet z par2",
  "settings.postProcessSection.removeSamples": "Usuwaj pliki próbek",
  "settings.postProcessSection.removeSamples.hint":
    "Usuwa pliki o nazwie sample lub proof, znacznie mniejsze niż główny film, oraz foldery, które w ten sposób zostają puste. Pliki, które nie należą do zadania, nigdy nie są ruszane",
  "settings.postProcessSection.sampleRateError":
    "Wpisz udział od 0,1% do 100%.",
  "settings.postProcessSection.sampleSize": "Rozmiar próbki",
  "settings.postProcessSection.sampleSize.hint":
    "Udział artykułów zadania, o które pytać",
  "settings.postProcessSection.saveHealth.aria": "Zapisz kontrolę kondycji",
  "settings.postProcessSection.saveUnpacking.aria": "Zapisz rozpakowywanie",
  "settings.postProcessSection.saved":
    "Zapisano ustawienia przetwarzania końcowego",
  "settings.postProcessSection.skipExt": "Pomijaj te rozszerzenia",
  "settings.postProcessSection.skipExt.aria": "Rozszerzenia do pominięcia",
  "settings.postProcessSection.skipExt.hint":
    "Pliki z tymi rozszerzeniami nigdy nie dostają nazwy zadania, na przykład .iso .avi",
  "settings.postProcessSection.threshold.aria": "Próg",
  "settings.postProcessSection.thresholdError": "Wpisz od 0% do 100%.",
  "settings.postProcessSection.unpacking.description":
    "Kategorie mogą to zastąpić w panelu Pamięć i kategorie",
  "settings.postProcessSection.unpacking.title": "Rozpakowywanie",
  "settings.postProcessSection.what": "ustawienia przetwarzania końcowego",
  "settings.push.blocked":
    "Powiadomienia są zablokowane dla tej witryny. Zezwól na nie w ustawieniach witryny w przeglądarce, a potem spróbuj ponownie.",
  "settings.push.needsBrowser": "Push wymaga przeglądarki.",
  "settings.push.needsHttps":
    "Push wymaga HTTPS (lub localhost). Otwórz Gonzo przez HTTPS, aby go włączyć.",
  "settings.push.unsupported": "Ta przeglądarka nie obsługuje Web Push.",
  "push.action.open": "Otwórz",
  "push.action.remove": "Usuń z historii",
  "push.action.resume": "Wznów",
  "push.action.retry": "Ponów",
  "push.result.remove":
    "{name} usunięto z historii. Jego pliki zostały zachowane.",
  "push.result.resume": "Pobieranie wznowiono.",
  "push.result.resumeJob": "{name} wznowiono.",
  "push.result.retry": "{name} ponownie zakolejkowano.",
  "push.result.unreachable":
    "Nie udało się połączyć z Gonzo. Otwórz aplikację, aby spróbować ponownie.",
  "settings.quotaAlerts.alertAt": "Alert przy",
  "settings.quotaAlerts.alertAt.hint":
    "Procent limitu serwera, oddzielone przecinkami (od 1 do 100, do sześciu)",
  "settings.quotaAlerts.description":
    "Powiadom mnie, gdy limit serwera się wyczerpuje",
  "settings.quotaAlerts.enabled": "Alertuj, gdy limit się wyczerpuje",
  "settings.quotaAlerts.enabled.aria": "Alerty limitu włączone",
  "settings.quotaAlerts.enabled.hint":
    "Wyłącz, aby zatrzymać wszystkie alerty limitu; wartości procentowe zostają zachowane",
  "settings.quotaAlerts.footerNote":
    "Każdy alert jest wysyłany raz na okres limitu. Kanały wybierają, czy go otrzymują, przez zdarzenie Limit serwera.",
  "settings.quotaAlerts.off": "Alerty limitu są wyłączone.",
  "settings.quotaAlerts.on": "Alerty limitu są włączone.",
  "settings.quotaAlerts.percentages.aria": "Wartości procentowe alertów",
  "settings.quotaAlerts.percentages.error":
    "Wpisz całkowite wartości procentowe od 1 do 100",
  "settings.quotaAlerts.saved": "Zapisano wartości procentowe alertów limitu.",
  "settings.quotaAlerts.title": "Alerty limitu",
  "settings.resetSection.clearFailed": "Nie udało się wyczyścić historii",
  "settings.resetSection.clearHistory": "Wyczyść historię",
  "settings.resetSection.clearHistory.hint":
    "Usuwa każde zakończone zadanie z Historii; pobrane pliki zostają na dysku",
  "settings.resetSection.clearHistory.hintCount":
    "Usuwa {count, plural, one {# wiersz} few {# wiersze} many {# wierszy} other {# wiersza}}; pliki zostają na dysku",
  "settings.resetSection.clearModal.all":
    "Każde zakończone zadanie zostanie usunięte z Historii.",
  "settings.resetSection.clearModal.count":
    "Usuwa {count, plural, one {# wiersz} few {# wiersze} many {# wierszy} other {# wiersza}} z Historii.",
  "settings.resetSection.clearModal.files":
    "Pliki w folderze ukończonych nie są ruszane.",
  "settings.resetSection.clearModal.title": "Wyczyścić całą historię?",
  "settings.resetSection.description": "Tego nie można cofnąć",
  "settings.resetSection.forgetModal.body":
    "Opróżnia wykresy Statystyk, zeruje liczniki każdego serwera i sprawia, że tuner połączeń uczy się od nowa. Zadania, historia, zużycie limitu i ręczne limity połączeń zostają. Tego nie można cofnąć.",
  "settings.resetSection.forgetModal.title": "Zapomnieć statystyki serwerów?",
  "settings.resetSection.forgetStats": "Zapomnij statystyki serwerów",
  "settings.resetSection.forgetStats.hint": "Zeruje liczniki i naukę tunera",
  "settings.resetSection.removed":
    "Usunięto {n} {count, plural, one {wiersz} few {wiersze} many {wierszy} other {wiersza}} z historii",
  "settings.resetSection.removed.body":
    "Pliki na dysku pozostawiono bez zmian.",
  "settings.resetSection.resetStats": "Zresetuj statystyki",
  "settings.resetSection.statsFailed": "Nie udało się zresetować statystyk",
  "settings.resetSection.statsReset": "Zresetowano statystyki serwerów",
  "settings.resetSection.statsReset.body":
    "Zestawienia, liczniki serwerów i nauka tunera zostały wyczyszczone.",
  "settings.resetSection.title": "Reset",
  "settings.rss.action.accept": "Akceptuj",
  "settings.rss.action.accept.hint": "Dodaj element, gdy pasuje, i zakończ",
  "settings.rss.action.reject": "Odrzuć",
  "settings.rss.action.reject.hint": "Pomiń element, gdy pasuje, i zakończ",
  "settings.rss.action.require": "Wymagaj",
  "settings.rss.action.require.hint":
    "Pomiń element, chyba że pasuje; jeśli pasuje, przejdź do następnej reguły",
  "settings.rss.decision.accept": "Akceptuj · reguła {rule}",
  "settings.rss.decision.ignored": "Zignorowano",
  "settings.rss.decision.reject": "Odrzuć",
  "settings.rss.decision.rejectRule": "Odrzuć · reguła {rule}",
  "settings.rss.interval.days": "{n} d",
  "settings.rss.interval.hours": "{n} h",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "Priorytet kategorii",
  "settings.rss.priority.force": "Wymuś",
  "settings.rss.priority.high": "Wysoki",
  "settings.rss.priority.low": "Niski",
  "settings.rss.priority.normal": "Normalny",
  "settings.rss.sets.category": "kategoria {value}",
  "settings.rss.sets.paused": "dodano jako wstrzymane",
  "settings.rss.sets.priority": "priorytet: {priority}",
  "settings.rss.tests.atLeast": "co najmniej {size}",
  "settings.rss.tests.atMost": "najwyżej {size}",
  "settings.rss.tests.category": "kategoria {value}",
  "settings.rss.tests.everyItem": "każdy element",
  "settings.rss.tests.maxAge": "młodszy niż {hours} h",
  "settings.rss.tests.sizeRange": "{min} do {max}",
  "settings.rss.tests.title": "tytuł {value}",
  "settings.rssFeedEditor.addTitle": "Dodaj kanał",
  "settings.rssFeedEditor.added": "Dodano kanał",
  "settings.rssFeedEditor.added.body":
    "Zostanie odczytany za chwilę. To, co wymienia teraz, jest oznaczone jako widziane, więc nic nie zostanie dodane, dopóki nie dodasz reguł i nie pojawi się nowy element.",
  "settings.rssFeedEditor.address": "Adres",
  "settings.rssFeedEditor.address.hint":
    "Pokazany bez klucza. Pozostaw, aby zachować zapisany adres, lub wklej nowy",
  "settings.rssFeedEditor.address.hintNew":
    "Klucz w nim jest przechowywany jako sekret i pokazywany ukryty",
  "settings.rssFeedEditor.address.hintRevealed":
    "Pokazany z kluczem. Zapisanie zachowuje go bez zmian",
  "settings.rssFeedEditor.answers":
    "Kanał odpowiada {count, plural, one {# elementem} few {# elementami} many {# elementami} other {# elementu}}.",
  "settings.rssFeedEditor.backlog": "Weź zaległości przy pierwszym pobraniu",
  "settings.rssFeedEditor.backlog.hint":
    "Wyłączone: pierwsze pobranie tylko oznacza to, co kanał wymienia, jako widziane. Włączone: wymienione elementy są sprawdzane względem reguł, jakby były nowe, do 100 na pobranie.",
  "settings.rssFeedEditor.torrent": "Przyjmuj torrenty",
  "settings.rssFeedEditor.torrent.hint":
    "Domyślnie wyłączone. Włącz dla kanału z torrentami (kanał Torznab lub dowolny kanał z linkami magnet albo plikami .torrent): element zaakceptowany przez regułę uruchamia wtedy pobieranie torrenta, który dołącza do roju. Kanał bez tego ustawienia nigdy nie uruchamia torrenta.",
  "settings.rssFeedEditor.category": "Kategoria",
  "settings.rssFeedEditor.category.hint": "Reguła może ustawić inną",
  "settings.rssFeedEditor.category.none":
    "Brak, niech zdecyduje dopasowanie kategorii",
  "settings.rssFeedEditor.check": "Sprawdź kanał",
  "settings.rssFeedEditor.checkEvery": "Sprawdzaj co",
  "settings.rssFeedEditor.deleteConfirm": "Usuń kanał i jego reguły",
  "settings.rssFeedEditor.deleted": "Usunięto: {name}",
  "settings.rssFeedEditor.editTitle": "Edytuj kanał · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indeksator, seriale",
  "settings.rssFeedEditor.priority": "Priorytet",
  "settings.rssFeedEditor.revealFailed": "Nie udało się pokazać adresu",
  "settings.rssFeedEditor.saveFailed": "Nie udało się zapisać kanału",
  "settings.rssFeedEditor.saved": "Zapisano kanał",
  "settings.rssFeedEditor.showKey": "Pokaż klucz",
  "settings.rssHistory.caption": "Elementy pobrane z kanałów",
  "settings.rssHistory.col.feed": "Kanał",
  "settings.rssHistory.col.item": "Element",
  "settings.rssHistory.col.rule": "Reguła",
  "settings.rssHistory.col.when": "Kiedy",
  "settings.rssHistory.couldNotAdd": "Nie udało się go dodać",
  "settings.rssHistory.empty": "Z żadnego kanału nic jeszcze nie dodano.",
  "settings.rssHistory.notAdded": "Nie dodano",
  "settings.rssHistory.sub":
    "Każdy element dodany przez kanał jest zapamiętywany, więc nigdy nie zostanie dodany dwa razy, nawet gdy kanał wymieni go ponownie.",
  "settings.rssHistory.title": "Pobrane elementy",
  "settings.rssHistory.what": "pobrane elementy",
  "settings.rssPane.addFeed": "Dodaj kanał",
  "settings.rssPane.added": "dodano: {n}",
  "settings.rssPane.changeFailed": "Nie udało się zmienić: {name}",
  "settings.rssPane.col.actions": "Akcje",
  "settings.rssPane.col.every": "Co",
  "settings.rssPane.col.feed": "Kanał",
  "settings.rssPane.col.lastFetch": "Ostatnie pobranie",
  "settings.rssPane.col.on": "Wł.",
  "settings.rssPane.col.rules": "Reguły",
  "settings.rssPane.couldNotBeRead": "nie udało się odczytać",
  "settings.rssPane.edit.aria": "Edytuj: {name}",
  "settings.rssPane.empty":
    "Brak kanałów. Dodaj adres RSS indeksatora, a potem nadaj mu reguły określające, co brać.",
  "settings.rssPane.enable.aria": "Włącz: {name}",
  "settings.rssPane.fetchAll": "Pobierz wszystkie teraz",
  "settings.rssPane.fetchFailed": "Nie udało się pobrać: {name}",
  "settings.rssPane.fetchNow.aria": "Pobierz teraz: {name}",
  "settings.rssPane.fetchStartFailed": "Nie udało się rozpocząć pobierania",
  "settings.rssPane.fetchingAll": "Pobieranie każdego kanału",
  "settings.rssPane.fetchingAll.body":
    "Wyniki pojawią się na liście za chwilę.",
  "settings.rssPane.noRules": "Brak",
  "settings.rssPane.notFetched": "Jeszcze nie pobrano",
  "settings.rssPane.read": "Odczytano: {name}",
  "settings.rssPane.readResult":
    "{items, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}}, dodano: {taken}.",
  "settings.rssPane.seeded":
    "Oznaczono jako widziane: {count, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}}. Wszystko, co nowe od teraz, jest sprawdzane względem reguł.",
  "settings.rssPane.status.items":
    "{count, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}} · {time}",
  "settings.rssPane.statusError": "Błąd",
  "settings.rssPane.sub":
    "Gonzo odczytuje każdy kanał w jego interwale i dodaje elementy, które akceptują jego reguły. Element, którego nie przyjmuje żadna reguła akceptująca, jest ignorowany, więc kanał bez reguł niczego nie dodaje. Pierwsze pobranie kanału oznacza to, co wymienia, jako widziane.",
  "settings.rssPane.title": "Kanały RSS",
  "settings.rssPane.unavailable": "Kanały RSS są niedostępne",
  "settings.rssPane.unreadable": "Nie udało się odczytać: {name}",
  "settings.rssPane.what": "kanały RSS",
  "settings.rssPreview.caption": "Elementy w kanale",
  "settings.rssPreview.col.age": "Wiek",
  "settings.rssPreview.col.decidedBy": "Zdecydowała",
  "settings.rssPreview.col.fetchNow": "Pobranie teraz",
  "settings.rssPreview.col.item": "Element",
  "settings.rssPreview.col.size": "Rozmiar",
  "settings.rssPreview.empty":
    "Uruchom podgląd, aby zobaczyć elementy kanału względem zapisanych reguł.",
  "settings.rssPreview.ignored": " · Zignorowane: {count}",
  "settings.rssPreview.notAdded": "Nie dodano",
  "settings.rssPreview.remembered.failed": "Nie udało się dodać",
  "settings.rssPreview.remembered.seen": "Widziany przed uruchomieniem reguł",
  "settings.rssPreview.remembered.taken": "Już dodano",
  "settings.rssPreview.rule": "Reguła {n}: {count}",
  "settings.rssPreview.run": "Uruchom podgląd",
  "settings.rssPreview.runAgain": "Uruchom ponownie",
  "settings.rssPreview.sub":
    "Odczytuje kanał teraz i pokazuje, co każda reguła zrobiłaby z każdym elementem. Nic nie jest dodawane.",
  "settings.rssPreview.summary":
    "{total, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}}, do dodania: {would}. ",
  "settings.rssPreview.title": "Podgląd",
  "settings.rssPreview.wouldAdd": "Zostałby dodany",
  "settings.rssRules.accepted":
    "Co dostaje zaakceptowany element, zamiast własnych ustawień kanału. Pozostaw pole bez zmian, aby je zachować.",
  "settings.rssRules.action": "Akcja",
  "settings.rssRules.addPaused": "Dodaj zadanie jako wstrzymane",
  "settings.rssRules.addRule": "Dodaj regułę",
  "settings.rssRules.addTitle": "Dodaj regułę do: {name}",
  "settings.rssRules.added": "Dodano regułę",
  "settings.rssRules.caption": "Reguły: {name}",
  "settings.rssRules.category": "Kategoria",
  "settings.rssRules.category.feed": "Kategoria kanału",
  "settings.rssRules.categoryMatches": "Kategoria pasuje do",
  "settings.rssRules.categoryMatches.hint":
    "Własna kategoria kanału, na przykład TV > HD. Ta sama składnia",
  "settings.rssRules.col.action": "Akcja",
  "settings.rssRules.col.actions": "Akcje",
  "settings.rssRules.col.drag": "Przeciągnij",
  "settings.rssRules.col.gets": "Dostaje",
  "settings.rssRules.col.matches": "Gdy element pasuje do",
  "settings.rssRules.default":
    "Każdy element, którego nie przyjęła żadna reguła akceptująca",
  "settings.rssRules.defaultNoRules":
    "Każdy element, którego nie przyjęła żadna reguła akceptująca. Ten kanał nie ma reguł, więc niczego nie dodaje",
  "settings.rssRules.delete": "Usuń regułę {n}",
  "settings.rssRules.deleteFailed": "Nie udało się usunąć reguły",
  "settings.rssRules.deleted": "Usunięto regułę {n}",
  "settings.rssRules.editTitle": "Edytuj regułę",
  "settings.rssRules.hoursError": "Wpisz całkowitą liczbę godzin.",
  "settings.rssRules.ignore": "Ignoruj",
  "settings.rssRules.largest": "Największy rozmiar",
  "settings.rssRules.moveDown": "Przenieś regułę {n} w dół",
  "settings.rssRules.moveUp": "Przenieś regułę {n} w górę",
  "settings.rssRules.name": "Nazwa (opcjonalnie)",
  "settings.rssRules.name.placeholder": "Odcinki 1080p",
  "settings.rssRules.oldest": "Najstarszy, w godzinach",
  "settings.rssRules.oldest.hint": "Element bez daty w kanale nie przechodzi",
  "settings.rssRules.priority": "Priorytet",
  "settings.rssRules.priority.feed": "Priorytet kanału",
  "settings.rssRules.reorderFailed": "Nie udało się zmienić kolejności reguł",
  "settings.rssRules.saveFailed": "Nie udało się zapisać reguły",
  "settings.rssRules.saveRule": "Zapisz regułę",
  "settings.rssRules.saved": "Zapisano regułę",
  "settings.rssRules.sizeError": "Wpisz rozmiar, na przykład 500 MB lub 2 GB.",
  "settings.rssRules.smallest": "Najmniejszy rozmiar",
  "settings.rssRules.smallest.hint":
    "Element bez rozmiaru w kanale nie przechodzi testu rozmiaru",
  "settings.rssRules.sub":
    "Reguły działają od góry do dołu. Decyduje pierwsza pasująca reguła akceptująca lub odrzucająca. Reguła wymagająca pomija element, chyba że pasuje, a w przeciwnym razie przechodzi do następnej reguły. Element, którego nie przyjmuje żadna reguła akceptująca, jest ignorowany. Przeciągnij, aby zmienić kolejność.",
  "settings.rssRules.syntax":
    "Wieloznacznik (* dowolny tekst, ? jeden znak) pasujący do całej wartości lub re: i wyrażenie regularne pasujące do jej części. Wielkość liter jest ignorowana",
  "settings.rssRules.title": "Reguły · {name}",
  "settings.rssRules.titleMatches": "Tytuł pasuje do",
  "settings.rssRules.what": "reguły",
  "settings.settings.backUpNow": "Utwórz kopię teraz",
  "settings.settings.backupFailed": "Kopia zapasowa nie powiodła się",
  "settings.settings.backupMade": "Utworzono kopię zapasową",
  "settings.settings.backupMade.body":
    "{name} jest na liście w Kopia zapasowa i import.",
  "settings.settings.eyebrow": "Konfiguracja",
  "settings.settings.importIni": "Importuj sabnzbd.ini",
  "settings.settings.notBuilt": "Ten panel jeszcze nie jest gotowy.",
  "settings.settings.sub":
    "Zmiany obowiązują po zapisaniu; każda sekcja pokazuje, na co wpływa",
  "settings.settings.title": "Ustawienia",
  "settings.notifLog.event.debridPremium": "Wygasanie premium debrid",
  "settings.notifLog.event.seedingGoal": "Osiągnięto cel seedowania",
  "settings.notifLog.event.killSwitch": "Wyłącznik awaryjny torrentów",
  "settings.notifLog.event.sourceDown": "Źródło nie działa lub wróciło",
} satisfies Record<keyof typeof settingsB, string>;
