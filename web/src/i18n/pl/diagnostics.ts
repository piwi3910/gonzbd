import type { diagnostics } from "../en/diagnostics.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plDiagnostics = {
  "diagnostics.page.eyebrow": "System",
  "diagnostics.page.title": "Diagnostyka",
  "diagnostics.page.sub":
    "Dowody na żywo, gdzie ucieka czas. Wartości są zmierzone; nieznane wyświetlają się jako —",
  "diagnostics.page.window.aria": "Okno",
  "diagnostics.page.grafana": "Otwórz w Grafana",
  "diagnostics.page.grafana.none":
    "Nie ustawiono adresu Grafana. Dodaj go w Ustawieniach, w sekcji Metryki.",
  "diagnostics.page.bundle": "Pobierz pakiet wsparcia",
  "diagnostics.page.run": "Uruchom test wydajności",
  "diagnostics.page.loadError": "Nie udało się załadować pomiarów",
  "diagnostics.page.loading": "Ładowanie pomiarów…",
  "diagnostics.hooks.loadError": "Nie udało się załadować",
  "diagnostics.useMetrics.loadError": "Nie udało się załadować metryk",
  "diagnostics.verdict.error":
    "Nie udało się ustalić prawdopodobnego ograniczenia",
  "diagnostics.verdict.working": "Ustalanie prawdopodobnego ograniczenia…",
  "diagnostics.verdict.show": "Pokaż dowody",
  "diagnostics.verdict.hide": "Ukryj dowody",
  "diagnostics.verdict.evidence": "Dowody",
  "diagnostics.verdict.evidence.aria": "Dowody stojące za werdyktem",
  "diagnostics.verdict.samples":
    "Próbek w oknie: {samples} · pewność: {label} ({percent}%)",
  "diagnostics.score.provider": "Dostawca",
  "diagnostics.score.decode": "Dekodowanie",
  "diagnostics.score.disk": "Dysk",
  "diagnostics.score.memory": "Pamięć",
  "diagnostics.pipeline.title": "Potok",
  "diagnostics.pipeline.sub":
    "Przepustowość każdego etapu i jego obciążenie; najbardziej obciążony etap wyznacza tempo",
  "diagnostics.pipeline.network": "Sieć",
  "diagnostics.pipeline.network.sub":
    "połączenia: {conns} · głębokość: {depth} · w locie: {inFlight}",
  "diagnostics.pipeline.network.meter": "Wykorzystana wydajność dostawcy",
  "diagnostics.pipeline.decode": "Dekodowanie yEnc",
  "diagnostics.pipeline.decode.sub": "{perSec} artykułów/s · rdzenie: {cores}",
  "diagnostics.pipeline.decode.meter": "Procesor dekodowania",
  "diagnostics.pipeline.buffers": "Bufory",
  "diagnostics.pipeline.buffers.sub":
    "z budżetu {budget} · szczyt zaległości: {peak}",
  "diagnostics.pipeline.buffers.meter": "Budżet pamięci",
  "diagnostics.pipeline.budget.fixed":
    "Stały budżet {budget}, ustawiony przez memory_budget. Nie zmienia się sam.",
  "diagnostics.pipeline.budget.floor":
    "Automatyczny budżet {budget}, jego minimum: żądania w locie wymagają {wanted}. {limit}",
  "diagnostics.pipeline.budget.fit":
    "Automatyczny budżet {budget}, dobrany do żądań w locie ({wanted}: połączenia × głębokość potoku × rozmiar artykułu), najwyżej {max}. {limit}",
  "diagnostics.pipeline.budget.ceiling":
    "Automatyczny budżet na swoim pułapie {max}: żądania w locie wymagają {wanted}. Zwiększ pamięć kontenera lub ustaw memory_budget. {limit}",
  "diagnostics.pipeline.budget.limit":
    "Limit pamięci {limit}; pułap to jedna czwarta tej wartości.",
  "diagnostics.pipeline.budget.limitUnknown":
    "Limit pamięci jest nieznany, więc pułap wynosi 1 GiB.",
  "diagnostics.pipeline.write": "Zapis",
  "diagnostics.pipeline.write.sub":
    "kolejka: {queue} · zapis: {latency} · zaległość: {backlog}",
  "diagnostics.pipeline.write.meter": "Zaległość zapisu",
  "diagnostics.process.title": "Proces",
  "diagnostics.process.cpu": "CPU · gonzbd",
  "diagnostics.process.workers": "CPU · procesy robocze (par2, unrar)",
  "diagnostics.process.cores": "{used} z {limit} rdzeni",
  "diagnostics.process.memoryContainer": "Pamięć · kontener",
  "diagnostics.process.memoryProcess": "Pamięć · proces",
  "diagnostics.process.noLimit": "(brak limitu kontenera)",
  "diagnostics.process.noCgroup": "(brak cgroup v2)",
  "diagnostics.process.throttled": "Ograniczanie CPU",
  "diagnostics.process.throttled.na": "niedostępne (brak cgroup v2)",
  "diagnostics.process.inWindow": "{time} w oknie",
  "diagnostics.process.heap": "Sterta Go",
  "diagnostics.process.goroutines": "Gorutyny",
  "diagnostics.process.checkpoint": "Opóźnienie punktu kontrolnego",
  "diagnostics.process.uptime": "Czas działania",
  "diagnostics.resources.title": "Zasoby w czasie",
  "diagnostics.resources.sub": "% limitu, ostatnie {window}",
  "diagnostics.resources.chart":
    "Użycie zasobów w procentach limitu, ostatnie {window}",
  "diagnostics.resources.hours": "{n} h",
  "diagnostics.resources.minutes": "{n} min",
  "diagnostics.resources.noMemory":
    "Pamięć nie jest rysowana: kontener nie ma limitu pamięci.",
  "diagnostics.resources.empty": "Jeszcze brak próbek.",
  "diagnostics.resources.loading": "Ładowanie wykresu…",
  "diagnostics.connections.title": "Połączenia według serwera",
  "diagnostics.connections.sub": "aktywne / bezczynne / pułap",
  "diagnostics.connections.none":
    "Nie skonfigurowano jeszcze żadnych serwerów.",
  "diagnostics.connections.aria": "Pomiary połączeń dla każdego serwera",
  "diagnostics.connections.disabled": "wyłączony",
  "diagnostics.connections.col.server": "Serwer",
  "diagnostics.connections.col.conns": "Poł.",
  "diagnostics.connections.col.depth": "Głębokość",
  "diagnostics.connections.col.inFlight": "W locie",
  "diagnostics.connections.col.latency": "Opóźnienie",
  "diagnostics.connections.col.p95": "p95",
  "diagnostics.connections.col.reqs": "Żądania/s",
  "diagnostics.connections.col.errors": "Błędy",
  "diagnostics.connections.col.missing": "Brakuje",
  "diagnostics.api.title": "API pod obciążeniem",
  "diagnostics.api.aria": "Czasy odpowiedzi API",
  "diagnostics.api.col.class": "Klasa",
  "diagnostics.api.col.requests": "Żądania",
  "diagnostics.api.col.mean": "Średnia",
  "diagnostics.api.events": "Strumień zdarzeń",
  "diagnostics.api.events.live": "na żywo",
  "diagnostics.api.events.idle": "bezczynny",
  "diagnostics.api.freshness": "świeżość {delay}",
  "diagnostics.api.freshness.under": "< 1 s",
  "diagnostics.stages.title": "Etapy przetwarzania końcowego",
  "diagnostics.stages.last":
    "{days, plural, one {Ostatni dzień} few {Ostatnie # dni} many {Ostatnie # dni} other {Ostatnie # dnia}}",
  "diagnostics.stages.since": "Od uruchomienia gonzbd",
  "diagnostics.stages.none":
    "W ciągu {days, plural, one {ostatniego dnia} few {ostatnich # dni} many {ostatnich # dni} other {ostatnich # dnia}} nie wykonano żadnego przetwarzania końcowego.",
  "diagnostics.stages.noneSince":
    "Od uruchomienia gonzbd nie wykonano żadnego przetwarzania końcowego.",
  "diagnostics.stages.runs":
    "{name} · {runs, plural, one {# uruchomienie} few {# uruchomienia} many {# uruchomień} other {# uruchomienia}}",
  "diagnostics.stages.runsFailed":
    "{name} · {runs, plural, one {# uruchomienie} few {# uruchomienia} many {# uruchomień} other {# uruchomienia}}, nieudane: {failed}",
  "diagnostics.stages.copies": "{name} · kopie między urządzeniami: {count}",
  "diagnostics.stages.mean": "średnio {time}",
  "diagnostics.benchmark.title": "Test wydajności",
  "diagnostics.benchmark.sub":
    "Rozdziela ograniczenia dostawcy, dekodowania i dysku za pomocą syntetycznego obciążenia",
  "diagnostics.benchmark.running": "W toku",
  "diagnostics.benchmark.lastRun": "Ostatnie uruchomienie: {when}",
  "diagnostics.benchmark.neverRun": "Nigdy nie uruchomiono",
  "diagnostics.benchmark.unavailable":
    "Test wydajności diagnostycznej nie jest dostępny w tym wydaniu.",
  "diagnostics.benchmark.intro":
    "Sprawdza, czy pobieranie ogranicza sieć, dekoder czy dysk. Może na krótko zużyć przepustowość i CPU.",
  "diagnostics.benchmark.runningNote":
    "Trwa test wydajności. To potrwa chwilę.",
  "diagnostics.benchmark.failed": "Test wydajności nie powiódł się.",
  "diagnostics.benchmark.failedWith":
    "Test wydajności nie powiódł się: {error}",
  "diagnostics.benchmark.mostLikely": "Najbardziej prawdopodobne ograniczenie:",
  "diagnostics.benchmark.confidence": "(pewność {value})",
  "diagnostics.benchmark.uncertainty": "Niepewność:",
  "diagnostics.benchmark.evidence": "Dowody z testu wydajności ({count})",
  "diagnostics.benchmark.evidence.aria": "Dowody z testu wydajności",
  "diagnostics.benchmark.nextRun": "Następne uruchomienie",
  "diagnostics.benchmark.run": "Uruchom test wydajności",
  "diagnostics.benchmark.runningButton": "Test wydajności trwa…",
  "diagnostics.benchmark.took": "{n} s",
  "diagnostics.benchmark.provider.one":
    "Dostawca ({name}, połączenia: {conns})",
  "diagnostics.benchmark.provider.many":
    "Dostawca (serwery: {count}, połączenia: {conns})",
  "diagnostics.benchmark.decode": "Dekodowanie, rdzenie: {cores}",
  "diagnostics.benchmark.diskWrite": "Zapis na dysk",
  "diagnostics.benchmark.diskWriteIn": "Zapis na dysk, {dir}",
  "diagnostics.benchmark.repair": "Naprawa par2, {gb} GB",
  "diagnostics.benchmark.mode.full": "Pełny: dostawca, dekodowanie, dysk",
  "diagnostics.benchmark.mode.full.cost":
    "Używa Twoich połączeń, na krótko każdego rdzenia i zapisuje do 64 MB. Wskazuje ograniczenie.",
  "diagnostics.benchmark.mode.provider": "Tylko dostawca",
  "diagnostics.benchmark.mode.provider.cost":
    "Część sieciowa pełnego uruchomienia: ta sama przepustowość i połączenia, bez dodatkowego CPU ani dysku.",
  "diagnostics.benchmark.mode.disk": "Tylko dysk",
  "diagnostics.benchmark.mode.disk.cost":
    "Zapisuje i synchronizuje do 64 MB w folderze plików niekompletnych. Bez sieci.",
  "diagnostics.benchmark.mode.repair": "Naprawa par2, 1 GB",
  "diagnostics.benchmark.mode.repair.cost":
    "Bez sieci. Zapisuje około 2,5 GB w folderze plików niekompletnych i do końca używa połowy rdzeni.",
  "diagnostics.model.secs.s": "{s} s",
  "diagnostics.model.secs.hm": "{h} h {m} min",
  "diagnostics.model.secs.ms": "{m} min {s} s",
  "diagnostics.model.uptime.dh": "{d} d {h} h",
  "diagnostics.model.uptime.hm": "{h} h {m} min",
  "diagnostics.model.uptime.m": "{m} min",
  "diagnostics.model.api.native": "Natywne API",
  "diagnostics.model.api.sabnzbd": "API SABnzbd",
  "diagnostics.model.api.ui": "Interfejs WWW",
  "diagnostics.model.api.health": "Kontrole stanu",
  "diagnostics.model.api.metrics": "Zbieranie metryk",
  "diagnostics.model.stage.download": "Pobieranie",
  "diagnostics.model.stage.verify": "Weryfikacja",
  "diagnostics.model.stage.repair": "Naprawa",
  "diagnostics.model.stage.extract": "Rozpakowywanie",
  "diagnostics.model.stage.finalize": "Finalizacja",
  "diagnostics.model.line.cpu": "CPU gonzbd",
  "diagnostics.model.line.workers": "CPU procesów roboczych",
  "diagnostics.model.line.memory": "Pamięć",
  "diagnostics.model.cause.provider": "Przepustowość dostawcy",
  "diagnostics.model.cause.decode": "CPU dekodowania",
  "diagnostics.model.cause.disk": "Zapisy na dysk",
  "diagnostics.model.cause.memory": "Pamięć",
  "diagnostics.model.cause.idle": "Brak, bezczynność",
  "diagnostics.model.cause.none": "Brak jednego ograniczenia",
  "diagnostics.model.ago.now": "przed chwilą",
  "diagnostics.model.ago.minutes":
    "{n, plural, one {# minutę temu} few {# minuty temu} many {# minut temu} other {# minuty temu}}",
  "diagnostics.model.ago.hours":
    "{n, plural, one {# godzinę temu} few {# godziny temu} many {# godzin temu} other {# godziny temu}}",
  "diagnostics.model.ago.days":
    "{n, plural, one {# dzień temu} few {# dni temu} many {# dni temu} other {# dnia temu}}",
} satisfies Record<keyof typeof diagnostics, string>;
