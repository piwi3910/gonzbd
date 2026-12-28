import type { diagnostics } from "../en/diagnostics.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlDiagnostics = {
  "diagnostics.page.eyebrow": "Systeem",
  "diagnostics.page.title": "Diagnose",
  "diagnostics.page.sub":
    "Live bewijs van waar de tijd naartoe gaat. Waarden zijn gemeten; onbekende waarden staan als —",
  "diagnostics.page.window.aria": "Periode",
  "diagnostics.page.grafana": "Openen in Grafana",
  "diagnostics.page.grafana.none":
    "Er is geen Grafana-adres ingesteld. Voeg er een toe onder Instellingen, Metrics.",
  "diagnostics.page.bundle": "Supportbundel downloaden",
  "diagnostics.page.run": "Benchmark starten",
  "diagnostics.page.loadError": "De metingen konden niet worden geladen",
  "diagnostics.page.loading": "Metingen laden…",
  "diagnostics.hooks.loadError": "Laden is niet gelukt",
  "diagnostics.useMetrics.loadError": "De metrics konden niet worden geladen",

  "diagnostics.verdict.error":
    "De waarschijnlijke beperking kon niet worden bepaald",
  "diagnostics.verdict.working": "De waarschijnlijke beperking wordt bepaald…",
  "diagnostics.verdict.show": "Bewijs tonen",
  "diagnostics.verdict.hide": "Bewijs verbergen",
  "diagnostics.verdict.evidence": "Bewijs",
  "diagnostics.verdict.evidence.aria": "Bewijs achter het oordeel",
  "diagnostics.verdict.samples":
    "{samples} metingen in de periode · zekerheid {label} ({percent}%)",
  "diagnostics.score.provider": "Provider",
  "diagnostics.score.decode": "Decoderen",
  "diagnostics.score.disk": "Schijf",
  "diagnostics.score.memory": "Geheugen",

  "diagnostics.pipeline.title": "Verwerkingsketen",
  "diagnostics.pipeline.sub":
    "De doorvoer van elke fase en hoe druk die is; de drukste fase bepaalt het tempo",
  "diagnostics.pipeline.network": "Netwerk",
  "diagnostics.pipeline.network.sub":
    "{conns} verb. · {depth} diep · {inFlight} onderweg",
  "diagnostics.pipeline.network.meter": "Gebruikte providercapaciteit",
  "diagnostics.pipeline.decode": "yEnc-decodering",
  "diagnostics.pipeline.decode.sub": "{perSec} artikelen/s · {cores} kernen",
  "diagnostics.pipeline.decode.meter": "Decodeer-CPU",
  "diagnostics.pipeline.buffers": "Buffers",
  "diagnostics.pipeline.buffers.sub":
    "van {budget} budget · piek achterstand {peak}",
  "diagnostics.pipeline.buffers.meter": "Geheugenbudget",
  "diagnostics.pipeline.budget.fixed":
    "Vast budget van {budget}, ingesteld met memory_budget. Het verandert niet vanzelf.",
  "diagnostics.pipeline.budget.floor":
    "Automatisch budget van {budget}, het minimum: de aanvragen onderweg vragen om {wanted}. {limit}",
  "diagnostics.pipeline.budget.fit":
    "Automatisch budget van {budget}, afgestemd op de aanvragen onderweg ({wanted}: verbindingen × pipelinediepte × artikelgrootte), hoogstens {max}. {limit}",
  "diagnostics.pipeline.budget.ceiling":
    "Automatisch budget op het plafond van {max}: de aanvragen onderweg vragen om {wanted}. Geef de container meer geheugen of stel memory_budget in. {limit}",
  "diagnostics.pipeline.budget.limit":
    "Geheugenlimiet {limit}; het plafond is een kwart ervan.",
  "diagnostics.pipeline.budget.limitUnknown":
    "De geheugenlimiet is onbekend, dus het plafond is 1 GiB.",
  "diagnostics.pipeline.write": "Schrijven",
  "diagnostics.pipeline.write.sub":
    "wachtrij {queue} · schrijven {latency} · achterstand {backlog}",
  "diagnostics.pipeline.write.meter": "Schrijfachterstand",

  "diagnostics.process.title": "Proces",
  "diagnostics.process.cpu": "CPU · Gonzo",
  "diagnostics.process.workers": "CPU · workers voor herstel en uitpakken",
  "diagnostics.process.cores": "{used} van {limit} kernen",
  "diagnostics.process.memoryContainer": "Geheugen · container",
  "diagnostics.process.memoryProcess": "Geheugen · proces",
  "diagnostics.process.noLimit": "(geen containerlimiet)",
  "diagnostics.process.noCgroup": "(geen cgroup v2)",
  "diagnostics.process.throttled": "CPU afgeremd",
  "diagnostics.process.throttled.na": "niet beschikbaar (geen cgroup v2)",
  "diagnostics.process.inWindow": "{time} in de periode",
  "diagnostics.process.heap": "Go-heap",
  "diagnostics.process.goroutines": "Goroutines",
  "diagnostics.process.checkpoint": "Checkpoint-vertraging",
  "diagnostics.process.uptime": "Looptijd",

  "diagnostics.resources.title": "Resources in de tijd",
  "diagnostics.resources.sub": "% van de limiet, laatste {window}",
  "diagnostics.resources.chart":
    "Resourcegebruik als percentage van de limiet, laatste {window}",
  "diagnostics.resources.hours": "{n} u",
  "diagnostics.resources.minutes": "{n} min",
  "diagnostics.resources.noMemory":
    "Geheugen wordt niet getekend: de container heeft geen geheugenlimiet.",
  "diagnostics.resources.empty": "Nog geen metingen.",
  "diagnostics.resources.loading": "Grafiek laden…",

  "diagnostics.connections.title": "Verbindingen per server",
  "diagnostics.connections.sub": "actief / inactief / maximum",
  "diagnostics.connections.none": "Er zijn nog geen servers ingesteld.",
  "diagnostics.connections.aria": "Verbindingsmetingen per server",
  "diagnostics.connections.disabled": "uitgeschakeld",
  "diagnostics.connections.col.server": "Server",
  "diagnostics.connections.col.conns": "Verb.",
  "diagnostics.connections.col.depth": "Diepte",
  "diagnostics.connections.col.inFlight": "Onderweg",
  "diagnostics.connections.col.latency": "Vertraging",
  "diagnostics.connections.col.p95": "p95",
  "diagnostics.connections.col.reqs": "Verz./s",
  "diagnostics.connections.col.errors": "Fouten",
  "diagnostics.connections.col.missing": "Ontbrekend",

  "diagnostics.api.title": "API onder belasting",
  "diagnostics.api.aria": "Responstijden van de API",
  "diagnostics.api.col.class": "Klasse",
  "diagnostics.api.col.requests": "Verzoeken",
  "diagnostics.api.col.mean": "Gemiddeld",
  "diagnostics.api.events": "Gebeurtenissenstroom",
  "diagnostics.api.events.live": "live",
  "diagnostics.api.events.idle": "inactief",
  "diagnostics.api.freshness": "actualiteit {delay}",
  "diagnostics.api.freshness.under": "< 1 s",

  "diagnostics.stages.title": "Nabewerkingsfasen",
  "diagnostics.stages.last":
    "{days, plural, one {Afgelopen dag} other {Afgelopen # dagen}}",
  "diagnostics.stages.since": "Sinds Gonzo startte",
  "diagnostics.stages.none":
    "In {days, plural, one {de afgelopen dag} other {de afgelopen # dagen}} is er geen nabewerking uitgevoerd.",
  "diagnostics.stages.noneSince":
    "Sinds Gonzo startte is er geen nabewerking uitgevoerd.",
  "diagnostics.stages.runs":
    "{name} · {runs, plural, one {# keer} other {# keer}}",
  "diagnostics.stages.runsFailed":
    "{name} · {runs, plural, one {# keer} other {# keer}}, {failed} mislukt",
  "diagnostics.stages.copies": "{name} · kopieën tussen apparaten {count}",
  "diagnostics.stages.mean": "gemiddeld {time}",

  "diagnostics.benchmark.title": "Benchmark",
  "diagnostics.benchmark.sub":
    "Maakt onderscheid tussen de beperkingen van provider, decodering en schijf met een kunstmatige belasting",
  "diagnostics.benchmark.running": "Bezig",
  "diagnostics.benchmark.lastRun": "Laatst uitgevoerd {when}",
  "diagnostics.benchmark.neverRun": "Nog niet uitgevoerd",
  "diagnostics.benchmark.unavailable":
    "De diagnostische benchmark is niet beschikbaar in deze build.",
  "diagnostics.benchmark.intro":
    "Meet of het netwerk, de decoder of de schijf je downloads beperkt. Dit kan kort bandbreedte en CPU gebruiken.",
  "diagnostics.benchmark.runningNote": "De benchmark loopt. Dit duurt even.",
  "diagnostics.benchmark.failed": "De benchmark is mislukt.",
  "diagnostics.benchmark.failedWith": "De benchmark is mislukt: {error}",
  "diagnostics.benchmark.mostLikely": "Meest waarschijnlijke beperking:",
  "diagnostics.benchmark.confidence": "(zekerheid {value})",
  "diagnostics.benchmark.uncertainty": "Onzekerheid:",
  "diagnostics.benchmark.evidence": "Benchmarkbewijs ({count})",
  "diagnostics.benchmark.evidence.aria": "Benchmarkbewijs",
  "diagnostics.benchmark.nextRun": "Volgende run",
  "diagnostics.benchmark.run": "Benchmark starten",
  "diagnostics.benchmark.runningButton": "Benchmark loopt…",
  "diagnostics.benchmark.took": "{n} s",
  "diagnostics.benchmark.provider.one": "Provider ({name}, {conns} verb.)",
  "diagnostics.benchmark.provider.many":
    "Provider ({count} servers, {conns} verb.)",
  "diagnostics.benchmark.decode": "Decoderen, {cores} cores",
  "diagnostics.benchmark.diskWrite": "Schijf schrijven",
  "diagnostics.benchmark.diskWriteIn": "Schijf schrijven, {dir}",
  "diagnostics.benchmark.repair": "par2-herstel, {gb} GB",
  "diagnostics.benchmark.mode.full": "Volledig: provider, decoderen, schijf",
  "diagnostics.benchmark.mode.full.cost":
    "Gebruikt je verbindingen, belast kort elke kern en schrijft tot 64 MB. Wijst de beperking aan.",
  "diagnostics.benchmark.mode.provider": "Alleen provider",
  "diagnostics.benchmark.mode.provider.cost":
    "Het netwerkdeel van de volledige run: dezelfde bandbreedte en verbindingen, geen extra CPU of schijf.",
  "diagnostics.benchmark.mode.disk": "Alleen schijf",
  "diagnostics.benchmark.mode.disk.cost":
    "Schrijft en synchroniseert tot 64 MB in de map voor onvolledige downloads. Geen netwerk.",
  "diagnostics.benchmark.mode.repair": "par2-herstel, 1 GB",
  "diagnostics.benchmark.mode.repair.cost":
    "Geen netwerk. Schrijft ongeveer 2,5 GB in de map voor onvolledige downloads en gebruikt de helft van de kernen tot het klaar is.",

  "diagnostics.model.secs.s": "{s} s",
  "diagnostics.model.secs.hm": "{h} u {m} m",
  "diagnostics.model.secs.ms": "{m} m {s} s",
  "diagnostics.model.uptime.dh": "{d} d {h} u",
  "diagnostics.model.uptime.hm": "{h} u {m} m",
  "diagnostics.model.uptime.m": "{m} m",
  "diagnostics.model.api.native": "Eigen API",
  "diagnostics.model.api.sabnzbd": "SABnzbd API",
  "diagnostics.model.api.ui": "Webinterface",
  "diagnostics.model.api.health": "Gezondheidscontroles",
  "diagnostics.model.api.metrics": "Metrics-scrape",
  "diagnostics.model.stage.download": "Downloaden",
  "diagnostics.model.stage.verify": "Controleren",
  "diagnostics.model.stage.repair": "Herstellen",
  "diagnostics.model.stage.extract": "Uitpakken",
  "diagnostics.model.stage.finalize": "Afronden",
  "diagnostics.model.line.cpu": "Gonzo-CPU",
  "diagnostics.model.line.workers": "Worker-CPU",
  "diagnostics.model.line.memory": "Geheugen",
  "diagnostics.model.cause.provider": "Doorvoer van de provider",
  "diagnostics.model.cause.decode": "Decodeer-CPU",
  "diagnostics.model.cause.disk": "Schijfschrijfsnelheid",
  "diagnostics.model.cause.memory": "Geheugen",
  "diagnostics.model.cause.idle": "Geen, inactief",
  "diagnostics.model.cause.none": "Geen enkele beperking",
  "diagnostics.model.ago.now": "zojuist",
  "diagnostics.model.ago.minutes":
    "{n, plural, one {# minuut geleden} other {# minuten geleden}}",
  "diagnostics.model.ago.hours":
    "{n, plural, one {# uur geleden} other {# uur geleden}}",
  "diagnostics.model.ago.days":
    "{n, plural, one {# dag geleden} other {# dagen geleden}}",
} satisfies Record<keyof typeof diagnostics, string>;
