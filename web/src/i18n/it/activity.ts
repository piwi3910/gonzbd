import type { activity } from "../en/activity.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itActivity = {
  "activity.hooks.loadFailed": "Impossibile caricare il registro attività",
  "activity.hooks.markFailed": "Impossibile segnare le voci come lette",
  "activity.hooks.logFailed": "Impossibile caricare il log",
  "activity.hooks.levelFailed": "Impossibile cambiare il livello del log",
  "activity.retry.added":
    "{name} non è riuscito; un'altra release è stata aggiunta come {to}",
  "activity.retry.none":
    "{name} non è riuscito; nessun'altra release è stata aggiunta",
  "activity.retry.openNew": "Apri il nuovo lavoro",
  "activity.retry.reason.no_indexers":
    "Nessun indexer è configurato per la ricerca",
  "activity.retry.reason.indexers_failed": "Nessun indexer ha risposto",
  "activity.retry.reason.no_results": "Gli indexer non hanno trovato nulla",
  "activity.retry.reason.no_match": "Nessun risultato era la stessa release",
  "activity.retry.reason.search_failed": "La ricerca non è riuscita",
  "activity.retry.reason.result_expired":
    "Il risultato è scaduto prima di poter essere aggiunto",
  "activity.retry.reason.torrents_off": "BitTorrent non è attivo qui",
  "activity.retry.reason.fetch_failed": "Impossibile recuperare il torrent",
  "activity.retry.reason.duplicate": "Quella release è già un lavoro",
  "activity.retry.reason.route_refused":
    "L'instradamento della categoria ha rifiutato il torrent",
  "activity.retry.reason.add_refused":
    "Gonzo ha rifiutato di aggiungere la release",
  "activity.retry.reason.add_failed": "L'aggiunta della release non è riuscita",
  "activity.retry.reason.interrupted": "Gonzo si è fermato durante la ricerca",
  "activity.retry.reason.shutting_down": "Gonzo si stava arrestando",
  "activity.retry.reason.protocol_tried":
    "Questa release è già stata provata in quel protocollo",
  "activity.source.all": "Tutte le origini",
  "activity.source.job": "Job",
  "activity.source.server": "Server",
  "activity.source.storage": "Archiviazione",
  "activity.source.scheduler": "Pianificatore",
  "activity.source.settings": "Impostazioni",
  "activity.source.audit": "Audit",
  "activity.source.notification": "Notifica",
  "activity.source.queue": "Coda",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Backup",
  "activity.source.plugin": "Plugin",
  "activity.day.today": "Oggi · {date}",
  "activity.day.yesterday": "Ieri · {date}",
  "activity.event.jobAdded": "Job aggiunto",
  "activity.event.jobFailed": "Job non riuscito",
  "activity.event.jobNotImported": "Output non importato",
  "activity.event.jobHeld": "Job trattenuto",
  "activity.event.jobCompleted": "Job completato",
  "activity.event.diskLow": "Disco sotto la soglia",
  "activity.event.serverDown": "Server non raggiungibile",
  "activity.event.quotaLow": "Quota del server",
  "activity.event.queueFinished": "Coda terminata",
  "activity.event.queuePaused": "Coda in pausa",
  "activity.event.queueResumed": "Coda ripresa",
  "activity.event.updateAvailable": "Aggiornamento disponibile",
  "activity.event.backupUploadFailed": "Caricamento del backup non riuscito",
  "activity.group.chat": "Chat",
  "activity.group.push": "Push",
  "activity.group.email": "Email",
  "activity.group.homeMedia": "Casa e multimedia",
  "activity.group.other": "Altro",
  "activity.channel.email": "Email (SMTP)",
  "activity.channel.ntfy": "Argomento {topic} su {host}",
  "activity.channel.webhookSigned":
    "POST JSON a qualsiasi URL, firmato con HMAC-SHA256",
  "activity.channel.webhook": "POST JSON a qualsiasi URL",
  "activity.channel.email.summary": "SMTP tramite {host}, a {to}",
  "activity.channel.apprise": "POST a un endpoint Apprise API",
  "activity.row.markRead.aria": "Segna come letto: {title}",
  "activity.tabs.all": "Tutte",
  "activity.tabs.unread": "Non lette",
  "activity.tabs.warnings": "Avvisi",
  "activity.tabs.errors": "Errori",
  "activity.tabs.audit": "Audit",
  "activity.page.eyebrow": "Sistema",
  "activity.page.title": "Registro attività",
  "activity.page.sub":
    "Tutto ciò che Gonzo ha fatto e tutto ciò che è stato fatto su di esso, dal più recente. I segreti sono oscurati",
  "activity.page.follow": "Segui in tempo reale",
  "activity.page.markAllRead": "Segna tutte come lette",
  "activity.page.export": "Esporta",
  "activity.list.aria": "Attività",
  "activity.list.loading": "Caricamento del registro attività",
  "activity.list.loadEarlier": "Carica eventi precedenti",
  "activity.filters.search": "Cerca eventi",
  "activity.filters.source": "Origine",
  "activity.empty.title": "Non è ancora successo nulla",
  "activity.empty.noMatch": "Nessuna voce corrisponde",
  "activity.empty.body":
    "Qui compaiono i job completati, i server non raggiungibili, le modifiche alle impostazioni e gli accessi.",
  "activity.empty.noMatchBody":
    "Cambiare scheda, origine o ricerca per vedere altro.",
  "activity.logs.title": "Log grezzi",
  "activity.logs.sub": "JSON strutturato, oscurato",
  "activity.logs.level": "Livello",
  "activity.logs.empty": "Ancora nessuna riga di log a questo livello.",
  "activity.logs.debugHint":
    "Le righe di debug vengono conservate solo mentre il log di debug è attivo.",
  "activity.logs.download": "Scarica i log",
  "activity.logs.debugUntil": "Debug fino alle {time} · Interrompi",
  "activity.logs.debug15": "Debug per 15 min",
  "activity.bell.label": "Notifiche",
  "activity.bell.labelUnread": "Notifiche, {count} non lette",
  "activity.bell.panel.aria": "Ultime attività",
  "activity.bell.empty": "Ancora nulla.",
  "activity.bell.list.aria": "Ultime voci",
  "activity.bell.open": "Apri il registro attività",
  "activity.bell.view": "Vedi attività",
  "activity.event.debridPremium": "Premium debrid in scadenza",
  "activity.event.seedingGoal": "Obiettivo di seeding raggiunto",
  "activity.event.killSwitch": "Kill switch dei torrent",
  "activity.coded.seedingGoal.title":
    "{name} ha raggiunto il suo obiettivo di seeding",
  "activity.coded.seedingGoal.ratio": "Rapporto {ratio} raggiunto.",
  "activity.coded.seedingGoal.time": "In seeding per {minutes} min.",
  "activity.coded.killSwitch.down":
    "Rete torrent non disponibile: i torrent sono in pausa",
  "activity.coded.killSwitch.up":
    "La rete torrent è tornata: i torrent riprendono",
  "activity.coded.killSwitch.reason.noInterface":
    "Nessuna interfaccia di rete è selezionata.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "Impossibile elencare le interfacce di rete.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "L'interfaccia {interface} è inattiva.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "L'interfaccia {interface} non ha un indirizzo.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "L'interfaccia {interface} non esiste.",
  "activity.coded.killSwitch.reason.noProxy":
    "Nessun proxy SOCKS5 è impostato.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "L'indirizzo del proxy SOCKS5 non è valido.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "Il proxy SOCKS5 non risponde.",
  "activity.coded.killSwitch.reason.unknown":
    "Il percorso di rete non è utilizzabile.",
  "activity.coded.debridPremium.ending":
    "{name}: il premium termina tra {days, plural, one {# giorno} other {# giorni}}",
  "activity.coded.debridPremium.today": "{name}: il premium termina oggi",
  "activity.coded.debridPremium.ended": "{name}: il premium è terminato",
  "activity.coded.debridPremium.detail":
    "Account {service} {name}, premium fino al {date}. Rinnovalo per far continuare i download su questo account.",
  "activity.coded.source.down":
    "{kind, select, debrid {Account debrid} remote {Sorgente remota} http {Sito} other {Sorgente}} {name}: non funziona",
  "activity.coded.source.up":
    "{kind, select, debrid {Account debrid} remote {Sorgente remota} http {Sito} other {Sorgente}} {name}: funziona di nuovo",
  "activity.coded.source.reason.tokenRefused":
    "Il servizio ha rifiutato il token API.",
  "activity.coded.source.reason.premiumExpired": "Il premium è terminato.",
  "activity.coded.source.reason.serviceDown": "Il servizio ha problemi.",
  "activity.coded.source.reason.unreachable":
    "La sorgente non è raggiungibile.",
  "activity.coded.source.reason.unknown": "Non funziona.",
  "activity.event.sourceDown": "Sorgente non funzionante o ripristinata",
} satisfies Record<keyof typeof activity, string>;
