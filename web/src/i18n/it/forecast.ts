import type { forecast } from "../en/forecast.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itForecast = {
  "forecast.class.likely": "Probabile completamento",
  "forecast.class.doubtful": "Dubbio",
  "forecast.class.unlikely": "Completamento improbabile",
  "forecast.class.unknown": "Nessuna previsione",
  "forecast.classShort.likely": "Probabile",
  "forecast.classShort.doubtful": "Dubbio",
  "forecast.classShort.unlikely": "Improbabile",
  "forecast.classShort.unknown": "Sconosciuto",
  "forecast.reason.sample_missing":
    "{missing} articoli su {sampled} campionati mancano su tutti i server",
  "forecast.reason.sample_complete":
    "Tutti i {sampled} articoli campionati sono presenti su un server",
  "forecast.reason.sample_unavailable":
    "Al momento nessun server ha potuto essere interrogato su questo NZB",
  "forecast.reason.not_sampled":
    "Non campionato: nessun server è stato interrogato su questo NZB; la previsione si basa sulla sua età, sui suoi blocchi PAR2 e su ciò che hanno misurato i server",
  "forecast.reason.par2_short":
    "PAR2 copre il {coverage_pct} % ma sembra mancare il {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 copre il {coverage_pct} % e sembra mancare il {missing_pct} %",
  "forecast.reason.par2_none": "Nessun dato di ripristino PAR2",
  "forecast.reason.par2_unknown":
    "I dati di recupero PAR2 sono presenti, ma la loro dimensione non è ancora nota",
  "forecast.reason.age_rate":
    "Pubblicato {age} fa; i server hanno un tasso di successo del {rate_pct} % a questa età",
  "forecast.reason.age_old":
    "Pubblicato {age} fa; per questa età non è ancora misurato alcun tasso di successo",
  "forecast.reason.no_evidence": "Ancora nulla su cui basare una previsione",
  "forecast.age.days": "{count, plural, one {# giorno} other {# giorni}}",
  "forecast.age.months": "{count, plural, one {# mese} other {# mesi}}",
  "forecast.age.years": "{count, plural, one {# anno} other {# anni}}",
  "forecast.reasons.aria": "Motivi della previsione per {name}",
  "forecast.note":
    "Una stima basata su un piccolo campione di articoli, non una promessa.",
  "forecast.queue.label": "Previsione di completamento: {class}. {reason}",
  "forecast.card.title": "Previsione di completamento",
  "forecast.card.sub":
    "Calcolata all’aggiunta del job, da un campione dei suoi articoli.",
  "forecast.card.outcome": "Cos’è successo: {what}",
  "forecast.outcome.completed": "il job è stato completato",
  "forecast.outcome.failed": "il job non è riuscito",
  "forecast.outcome.cancelled": "il job è stato annullato",
  "forecast.stats.title": "Accuratezza delle previsioni",
  "forecast.stats.sub":
    "Come si confrontano le previsioni di completamento con ciò che è successo, per i job aggiunti in questo intervallo",
  "forecast.stats.col.forecast": "Previsione",
  "forecast.stats.col.completed": "Completati",
  "forecast.stats.col.failed": "Non riusciti",
  "forecast.stats.col.cancelled": "Annullati",
  "forecast.stats.col.pending": "Non terminati",
  "forecast.stats.likelyCompleted":
    "{pct} dei job probabili è stato completato ({done} su {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} dei job improbabili non è riuscito ({done} su {total}).",
  "forecast.stats.noneEnded":
    "In questo intervallo nessuna previsione è ancora stata confrontata con un esito.",
  "forecast.stats.overTime": "Nel tempo",
  "forecast.stats.legend.likely": "Job probabili completati",
  "forecast.stats.legend.unlikely": "Job improbabili non riusciti",
  "forecast.stats.chartAria":
    "Quota dei job probabili completati e dei job improbabili non riusciti, per giorno",
  "forecast.stats.table": "Previsione ed esito",
  "forecast.band.lt_1d": "<1 giorno",
  "forecast.band.lt_7d": "<1 settimana",
  "forecast.band.lt_30d": "<1 mese",
  "forecast.band.lt_1y": "<1 anno",
  "forecast.band.lt_3y": "<3 anni",
  "forecast.band.older": "Più vecchi",
  "forecast.providers.title": "Contributo dei provider",
  "forecast.providers.sub":
    "Successo per età dell’articolo e articoli forniti solo da ciascun server",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Unici",
  "forecast.providers.col.backup": "Interrogato come riserva",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} unici",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "di riserva",
  "forecast.providers.off": "off",
  "forecast.providers.removed": "rimosso",
  "forecast.providers.empty":
    "In questo intervallo non è ancora stato misurato nulla.",
  "forecast.providers.footnote":
    "Il successo è il rapporto tra gli articoli che un server aveva e quelli che aveva o non aveva quando è stato interrogato per primo; un timeout o una connessione caduta non vengono contati a suo sfavore. Gli articoli unici sono quelli forniti da un server dopo che un altro non li aveva, quindi un server interrogato per primo che ha tutto non ne mostra alcuno.",
  "forecast.providers.table":
    "Successo del provider e contributo unico per età dell’articolo",
  "forecast.providers.drop.title": "{name} aggiunge poco in questo intervallo",
  "forecast.providers.drop.body":
    "{unique} articoli su {articles} ({share}) provenivano solo da questo server, ed è stato interrogato {lookups} volte come riserva. È un suggerimento ricavato da questi numeri, non un verdetto: potrebbe comunque proteggere articoli che non sono comparsi in questo intervallo. Se comporta un costo, può valere la pena riconsiderare se mantenerlo.",
  "forecast.providers.drop.rule":
    "Un suggerimento compare per un server attivo interrogato come riserva almeno {lookups} volte, quando i server hanno consegnato insieme almeno {articles} articoli e lui da solo ne ha forniti meno di {share}.",
  "forecast.ranking.title": "Ordina i server per successo",
  "forecast.ranking.help":
    "Ordina i server con la stessa priorità e lo stesso ruolo in base a quanto spesso avevano l’articolo, per l’età dell’articolo. Un server non supera mai un livello di priorità né un ruolo, e l’ordine configurato risolve i pareggi e vale finché non è stato misurato abbastanza. L’ordine è solo una preferenza: un articolo va al server meglio classificato che ha una connessione libera, e subito al successivo se il migliore non ne ha, così ogni connessione resta in uso e la velocità totale non cala.",
  "forecast.ranking.switch":
    "Ordina i server con la stessa priorità in base al successo misurato",
  "forecast.ranking.evidence":
    "Un server richiede {min} interrogazioni in una fascia di età prima di essere confrontato in quella fascia.",
  "forecast.ranking.error": "Impossibile modificare l’ordinamento",
} satisfies Record<keyof typeof forecast, string>;
