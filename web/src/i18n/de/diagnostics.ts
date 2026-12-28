import type { diagnostics } from "../en/diagnostics.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deDiagnostics = {
  "diagnostics.page.eyebrow": "System",
  "diagnostics.page.title": "Diagnose",
  "diagnostics.page.sub":
    "Live-Belege dafür, wo die Zeit bleibt. Die Werte sind gemessen; unbekannte Werte erscheinen als —",
  "diagnostics.page.window.aria": "Zeitfenster",
  "diagnostics.page.grafana": "In Grafana öffnen",
  "diagnostics.page.grafana.none":
    "Es ist keine Grafana-Adresse festgelegt. Tragen Sie eine unter Einstellungen, Metriken ein.",
  "diagnostics.page.bundle": "Support-Paket herunterladen",
  "diagnostics.page.run": "Benchmark starten",
  "diagnostics.page.loadError": "Die Messwerte konnten nicht geladen werden",
  "diagnostics.page.loading": "Messwerte werden geladen…",
  "diagnostics.hooks.loadError": "Laden fehlgeschlagen",
  "diagnostics.useMetrics.loadError":
    "Die Metriken konnten nicht geladen werden",
  "diagnostics.verdict.error":
    "Die wahrscheinliche Begrenzung konnte nicht ermittelt werden",
  "diagnostics.verdict.working":
    "Die wahrscheinliche Begrenzung wird ermittelt…",
  "diagnostics.verdict.show": "Belege anzeigen",
  "diagnostics.verdict.hide": "Belege ausblenden",
  "diagnostics.verdict.evidence": "Belege",
  "diagnostics.verdict.evidence.aria": "Belege für den Befund",
  "diagnostics.verdict.samples":
    "{samples} Messwerte im Zeitfenster · Zuverlässigkeit {label} ({percent} %)",
  "diagnostics.score.provider": "Provider",
  "diagnostics.score.decode": "Dekodierung",
  "diagnostics.score.disk": "Datenträger",
  "diagnostics.score.memory": "Arbeitsspeicher",
  "diagnostics.pipeline.title": "Pipeline",
  "diagnostics.pipeline.sub":
    "Durchsatz und Auslastung jeder Stufe; die am stärksten ausgelastete Stufe bestimmt das Tempo",
  "diagnostics.pipeline.network": "Netzwerk",
  "diagnostics.pipeline.network.sub":
    "{conns} Verb. · {depth} tief · {inFlight} unterwegs",
  "diagnostics.pipeline.network.meter": "Genutzte Provider-Kapazität",
  "diagnostics.pipeline.decode": "yEnc-Dekodierung",
  "diagnostics.pipeline.decode.sub": "{perSec} Artikel/s · {cores} Kerne",
  "diagnostics.pipeline.decode.meter": "Dekodier-CPU",
  "diagnostics.pipeline.buffers": "Puffer",
  "diagnostics.pipeline.buffers.sub":
    "von {budget} Budget · Rückstau-Spitze {peak}",
  "diagnostics.pipeline.buffers.meter": "Speicherbudget",
  "diagnostics.pipeline.budget.fixed":
    "Festes Budget von {budget}, gesetzt mit memory_budget. Es ändert sich nicht von selbst.",
  "diagnostics.pipeline.budget.floor":
    "Automatisches Budget von {budget}, sein Minimum: Die laufenden Anfragen erfordern {wanted}. {limit}",
  "diagnostics.pipeline.budget.fit":
    "Automatisches Budget von {budget}, bemessen nach den laufenden Anfragen ({wanted}: Verbindungen × Pipeline-Tiefe × Artikelgröße), höchstens {max}. {limit}",
  "diagnostics.pipeline.budget.ceiling":
    "Automatisches Budget an seiner Obergrenze von {max}: Die laufenden Anfragen erfordern {wanted}. Erhöhen Sie den Container-Speicher oder setzen Sie memory_budget. {limit}",
  "diagnostics.pipeline.budget.limit":
    "Speicherlimit {limit}; die Obergrenze ist ein Viertel davon.",
  "diagnostics.pipeline.budget.limitUnknown":
    "Das Speicherlimit ist unbekannt, daher beträgt die Obergrenze 1 GiB.",
  "diagnostics.pipeline.write": "Schreiben",
  "diagnostics.pipeline.write.sub":
    "Warteschlange {queue} · Schreiben {latency} · Rückstau {backlog}",
  "diagnostics.pipeline.write.meter": "Schreib-Rückstau",
  "diagnostics.process.title": "Prozess",
  "diagnostics.process.cpu": "CPU · Gonzo",
  "diagnostics.process.workers": "CPU · Worker für Reparatur und Entpacken",
  "diagnostics.process.cores": "{used} von {limit} Kernen",
  "diagnostics.process.memoryContainer": "Speicher · Container",
  "diagnostics.process.memoryProcess": "Speicher · Prozess",
  "diagnostics.process.noLimit": "(kein Container-Limit)",
  "diagnostics.process.noCgroup": "(kein cgroup v2)",
  "diagnostics.process.throttled": "CPU gedrosselt",
  "diagnostics.process.throttled.na": "nicht verfügbar (kein cgroup v2)",
  "diagnostics.process.inWindow": "{time} im Zeitfenster",
  "diagnostics.process.heap": "Go-Heap",
  "diagnostics.process.goroutines": "Goroutinen",
  "diagnostics.process.checkpoint": "Checkpoint-Latenz",
  "diagnostics.process.uptime": "Laufzeit",
  "diagnostics.resources.title": "Ressourcen im Zeitverlauf",
  "diagnostics.resources.sub": "% des Limits, letzte {window}",
  "diagnostics.resources.chart":
    "Ressourcennutzung in Prozent des Limits, letzte {window}",
  "diagnostics.resources.hours": "{n} Std.",
  "diagnostics.resources.minutes": "{n} Min.",
  "diagnostics.resources.noMemory":
    "Der Speicher wird nicht dargestellt: Der Container hat kein Speicherlimit.",
  "diagnostics.resources.empty": "Noch keine Messwerte.",
  "diagnostics.resources.loading": "Diagramm wird geladen…",
  "diagnostics.connections.title": "Verbindungen pro Server",
  "diagnostics.connections.sub": "aktiv / inaktiv / Obergrenze",
  "diagnostics.connections.none": "Es sind noch keine Server eingerichtet.",
  "diagnostics.connections.aria": "Verbindungsmessungen pro Server",
  "diagnostics.connections.disabled": "deaktiviert",
  "diagnostics.connections.col.server": "Server",
  "diagnostics.connections.col.conns": "Verb.",
  "diagnostics.connections.col.depth": "Tiefe",
  "diagnostics.connections.col.inFlight": "Unterwegs",
  "diagnostics.connections.col.latency": "Latenz",
  "diagnostics.connections.col.p95": "p95",
  "diagnostics.connections.col.reqs": "Anfr./s",
  "diagnostics.connections.col.errors": "Fehler",
  "diagnostics.connections.col.missing": "Fehlend",
  "diagnostics.api.title": "API unter Last",
  "diagnostics.api.aria": "API-Antwortzeiten",
  "diagnostics.api.col.class": "Klasse",
  "diagnostics.api.col.requests": "Anfragen",
  "diagnostics.api.col.mean": "Mittel",
  "diagnostics.api.events": "Ereignisstrom",
  "diagnostics.api.events.live": "live",
  "diagnostics.api.events.idle": "inaktiv",
  "diagnostics.api.freshness": "Aktualität {delay}",
  "diagnostics.api.freshness.under": "< 1 s",
  "diagnostics.stages.title": "Stufen der Nachbearbeitung",
  "diagnostics.stages.last":
    "{days, plural, one {Letzter Tag} other {Letzte # Tage}}",
  "diagnostics.stages.since": "Seit dem Start von Gonzo",
  "diagnostics.stages.none":
    "In {days, plural, one {dem letzten Tag} other {den letzten # Tagen}} lief keine Nachbearbeitung.",
  "diagnostics.stages.noneSince":
    "Seit dem Start von Gonzo lief keine Nachbearbeitung.",
  "diagnostics.stages.runs":
    "{name} · {runs, plural, one {# Lauf} other {# Läufe}}",
  "diagnostics.stages.runsFailed":
    "{name} · {runs, plural, one {# Lauf} other {# Läufe}}, {failed} fehlgeschlagen",
  "diagnostics.stages.copies": "{name} · Kopien über Gerätegrenzen {count}",
  "diagnostics.stages.mean": "Mittel {time}",
  "diagnostics.benchmark.title": "Benchmark",
  "diagnostics.benchmark.sub":
    "Trennt Provider-, Dekodier- und Datenträgerlimits mit einer synthetischen Last",
  "diagnostics.benchmark.running": "Läuft",
  "diagnostics.benchmark.lastRun": "Letzter Lauf {when}",
  "diagnostics.benchmark.neverRun": "Noch nie ausgeführt",
  "diagnostics.benchmark.unavailable":
    "Der Diagnose-Benchmark ist in dieser Version nicht verfügbar.",
  "diagnostics.benchmark.intro":
    "Misst, ob Netzwerk, Dekodierer oder Datenträger Ihre Downloads begrenzt. Er kann kurzzeitig Bandbreite und CPU belegen.",
  "diagnostics.benchmark.runningNote":
    "Der Benchmark läuft. Das dauert einen Moment.",
  "diagnostics.benchmark.failed": "Der Benchmark ist fehlgeschlagen.",
  "diagnostics.benchmark.failedWith":
    "Der Benchmark ist fehlgeschlagen: {error}",
  "diagnostics.benchmark.mostLikely": "Wahrscheinlichste Begrenzung:",
  "diagnostics.benchmark.confidence": "(Zuverlässigkeit {value})",
  "diagnostics.benchmark.uncertainty": "Unsicherheit:",
  "diagnostics.benchmark.evidence": "Benchmark-Belege ({count})",
  "diagnostics.benchmark.evidence.aria": "Benchmark-Belege",
  "diagnostics.benchmark.nextRun": "Nächster Lauf",
  "diagnostics.benchmark.run": "Benchmark starten",
  "diagnostics.benchmark.runningButton": "Benchmark läuft…",
  "diagnostics.benchmark.took": "{n} s",
  "diagnostics.benchmark.provider.one": "Provider ({name}, {conns} Verb.)",
  "diagnostics.benchmark.provider.many":
    "Provider ({count} Server, {conns} Verb.)",
  "diagnostics.benchmark.decode": "Dekodierung, {cores} Kerne",
  "diagnostics.benchmark.diskWrite": "Schreiben auf Datenträger",
  "diagnostics.benchmark.diskWriteIn": "Schreiben auf Datenträger, {dir}",
  "diagnostics.benchmark.repair": "par2-Reparatur, {gb} GB",
  "diagnostics.benchmark.mode.full":
    "Vollständig: Provider, Dekodierung, Datenträger",
  "diagnostics.benchmark.mode.full.cost":
    "Nutzt Ihre Verbindungen, kurzzeitig jeden Kern und schreibt bis zu 64 MB. Benennt die Begrenzung.",
  "diagnostics.benchmark.mode.provider": "Nur Provider",
  "diagnostics.benchmark.mode.provider.cost":
    "Der Netzwerkteil des vollständigen Laufs: dieselbe Bandbreite und dieselben Verbindungen, keine zusätzliche CPU oder Datenträgerlast.",
  "diagnostics.benchmark.mode.disk": "Nur Datenträger",
  "diagnostics.benchmark.mode.disk.cost":
    "Schreibt und synchronisiert bis zu 64 MB im Ordner für unvollständige Downloads. Kein Netzwerk.",
  "diagnostics.benchmark.mode.repair": "par2-Reparatur, 1 GB",
  "diagnostics.benchmark.mode.repair.cost":
    "Kein Netzwerk. Schreibt etwa 2,5 GB in den Ordner für unvollständige Downloads und nutzt bis zum Ende die Hälfte der Kerne.",
  "diagnostics.model.secs.s": "{s} s",
  "diagnostics.model.secs.hm": "{h} Std. {m} Min.",
  "diagnostics.model.secs.ms": "{m} Min. {s} s",
  "diagnostics.model.uptime.dh": "{d} T. {h} Std.",
  "diagnostics.model.uptime.hm": "{h} Std. {m} Min.",
  "diagnostics.model.uptime.m": "{m} Min.",
  "diagnostics.model.api.native": "Native API",
  "diagnostics.model.api.sabnzbd": "SABnzbd API",
  "diagnostics.model.api.ui": "Web-Oberfläche",
  "diagnostics.model.api.health": "Zustandsprüfungen",
  "diagnostics.model.api.metrics": "Metrik-Abruf",
  "diagnostics.model.stage.download": "Download",
  "diagnostics.model.stage.verify": "Prüfen",
  "diagnostics.model.stage.repair": "Reparieren",
  "diagnostics.model.stage.extract": "Entpacken",
  "diagnostics.model.stage.finalize": "Abschließen",
  "diagnostics.model.line.cpu": "Gonzo-CPU",
  "diagnostics.model.line.workers": "Worker-CPU",
  "diagnostics.model.line.memory": "Arbeitsspeicher",
  "diagnostics.model.cause.provider": "Provider-Durchsatz",
  "diagnostics.model.cause.decode": "Dekodier-CPU",
  "diagnostics.model.cause.disk": "Schreibzugriffe auf den Datenträger",
  "diagnostics.model.cause.memory": "Arbeitsspeicher",
  "diagnostics.model.cause.idle": "Keine, inaktiv",
  "diagnostics.model.cause.none": "Keine einzelne Begrenzung",
  "diagnostics.model.ago.now": "gerade eben",
  "diagnostics.model.ago.minutes":
    "{n, plural, one {vor # Minute} other {vor # Minuten}}",
  "diagnostics.model.ago.hours":
    "{n, plural, one {vor # Stunde} other {vor # Stunden}}",
  "diagnostics.model.ago.days":
    "{n, plural, one {vor # Tag} other {vor # Tagen}}",
} satisfies Record<keyof typeof diagnostics, string>;
