import type { statistics } from "../en/statistics.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itStatistics = {
  "statistics.model.days": "{count, plural, one {# giorno} other {# giorni}}",
  "statistics.model.overHours": ">{n} h",
  "statistics.model.hoursRange": "{from}–{to} h",
  "statistics.model.other": "Altro",
  "statistics.reason.missing_articles": "Troppi articoli mancanti",
  "statistics.reason.password": "Password dell’archivio errata o mancante",
  "statistics.reason.nzb_fetch": "Recupero dell’NZB non riuscito",
  "statistics.reason.no_space": "Spazio su disco esaurito",
  "statistics.reason.repair_failed": "Riparazione non riuscita",
  "statistics.reason.extract_failed": "Estrazione non riuscita",
  "statistics.reason.interrupted": "Interrotto da un riavvio",
  "statistics.reason.cancelled": "Annullato",
  "statistics.reason.other": "Altri motivi",
  "statistics.hooks.loadError": "Impossibile caricare le statistiche",
  "statistics.page.eyebrow": "Approfondimenti",
  "statistics.page.title": "Statistiche",
  "statistics.page.sub":
    "Cosa ha fatto gonzbd, misurato dai record dei job e dai contatori dei server",
  "statistics.page.range.aria": "Intervallo",
  "statistics.page.range.all": "Tutto",
  "statistics.page.export": "Esporta",
  "statistics.page.loadError": "Impossibile caricare le statistiche",
  "statistics.page.loading": "Caricamento delle statistiche…",
  "statistics.cards.downloaded": "Scaricato",
  "statistics.cards.fromCounters": "dai contatori dei server",
  "statistics.cards.vsPrevious": "rispetto al periodo precedente ({span})",
  "statistics.cards.jobsFinished": "Job terminati",
  "statistics.cards.noneInRange": "nessuno in questo intervallo",
  "statistics.cards.succeeded": "{rate} riusciti",
  "statistics.cards.avgSpeed": "Velocità media",
  "statistics.cards.noSamples": "ancora nessun download campionato",
  "statistics.cards.whileDownloading": "durante il download",
  "statistics.cards.savedByRepair": "Salvati dalla riparazione",
  "statistics.cards.jobsUnit": "job",
  "statistics.cards.wouldHaveFailed": "sarebbero falliti senza par2",
  "statistics.cards.fallbackUsed": "Server di riserva usato",
  "statistics.cards.noArticles": "ancora nessun articolo contato",
  "statistics.cards.fallbackShare":
    "degli articoli, {size} dai server di riserva",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (settimana): {size}",
  "statistics.volume.title": "Volume giornaliero",
  "statistics.volume.sub":
    "Volume per {per, select, day {giorno} week {settimana} other {mese}}, per {by, select, server {server} other {categoria}}",
  "statistics.volume.server": "Server",
  "statistics.volume.category": "Categoria",
  "statistics.volume.splitAria": "Suddividi il volume per",
  "statistics.volume.loadingSplit": "Caricamento della suddivisione…",
  "statistics.volume.empty":
    "In questo intervallo non è stato scaricato nulla.",
  "statistics.volume.aria":
    "Volume per {per, select, day {giorno} week {settimana} other {mese}} per {by, select, server {server} other {categoria}}, {series}",
  "statistics.missing.title": "Articoli mancanti per server",
  "statistics.missing.sub": "% degli articoli richiesti, giornaliera",
  "statistics.missing.aria":
    "Quota degli articoli richiesti segnalati come mancanti, per server",
  "statistics.missing.empty":
    "In questo intervallo non è ancora stato contato alcun risultato di articoli.",
  "statistics.category.title": "Per categoria",
  "statistics.category.col.category": "Categoria",
  "statistics.category.col.share": "Quota dei byte",
  "statistics.category.col.volume": "Volume",
  "statistics.category.col.jobs": "Job",
  "statistics.category.col.success": "Successo",
  "statistics.category.empty": "Nessun job terminato in questo intervallo.",
  "statistics.heat.title": "Quando girano i download",
  "statistics.heat.sub":
    "Velocità media per ora del giorno e giorno della settimana",
  "statistics.heat.empty":
    "Nessun campione di velocità in questo intervallo. Vengono raccolti mentre i download sono in corso.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "inattivo",
  "statistics.heat.aria": "Velocità media per giorno della settimana e ora",
  "statistics.heat.ariaOverall":
    "Velocità media per giorno della settimana e ora, {speed} in totale",
  "statistics.duration.title": "Tempo al completamento",
  "statistics.duration.sub": "Job per minuti totali dalla coda all’output",
  "statistics.duration.empty": "Nessun job completato in questo intervallo.",
  "statistics.duration.aria": "Job completati per minuti dalla coda all’output",
  "statistics.failure.title": "Perché i job sono falliti",
  "statistics.failure.sub":
    "{count, plural, one {# errore} other {# errori}} nell’intervallo",
  "statistics.failure.empty":
    "Nessun job è fallito o è stato annullato in questo intervallo.",
  "statistics.quota.title": "Previsione della quota",
  "statistics.quota.sub": "{name} al ritmo degli ultimi 7 giorni",
  "statistics.quota.subNone": "Server con una quota",
  "statistics.quota.empty":
    "Nessun server ha una quota. Impostarne una su un server per vedere quando si esaurisce.",
  "statistics.quota.used": "{used} di {total} usati",
  "statistics.quota.noTraffic":
    "Nessun traffico negli ultimi 7 giorni, quindi non c’è nulla da prevedere.",
  "statistics.quota.lasts":
    "A {rate} al giorno la quota dura circa {days}, fino a circa il {date}.",
  "statistics.quota.days": "{count, plural, one {# giorno} other {# giorni}}",
  "statistics.quota.priced":
    "Costo dei server di riserva questo mese: {amount}.",
  "statistics.quota.pricedTop":
    "Costo dei server di riserva questo mese: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "job più costoso",
  "statistics.quota.blockTip": "Minor uso dei blocchi",
  "statistics.quota.noCost": "Ancora nessun costo",
  "statistics.quota.noCostBody":
    "gonzbd registra ogni giorno i byte consegnati da ciascun server, quindi il costo compare qui appena un server ha un prezzo.",
  "statistics.users.title": "Uso per utente",
  "statistics.users.col.user": "Utente",
  "statistics.users.col.bytes": "Scaricato",
  "statistics.users.col.allowance": "Quota",
  "statistics.users.col.completed": "Completati",
  "statistics.users.col.failed": "Non riusciti",
  "statistics.users.system": "Sistema",
  "statistics.users.none": "Nessuno",
  "statistics.users.empty": "Nessun download in questo intervallo",
} satisfies Record<keyof typeof statistics, string>;
