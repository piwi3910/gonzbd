import type { servers } from "../en/servers.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itServers = {
  "servers.page.sub":
    "{servers, plural, one {# server} other {# server}} · {conns} connessioni consentite · ottimizzatore {tuner, select, on {attivo} other {disattivo}} · gli articoli mancanti vengono richiesti ai server di riserva per priorità",
  "servers.page.import": "Importa da SABnzbd",
  "servers.page.testAll": "Prova tutti",
  "servers.page.add": "Aggiungi server",
  "servers.page.empty.title": "Ancora nessun server",
  "servers.page.empty.description":
    "Aggiungere il proprio provider Usenet per iniziare a scaricare.",
  "servers.page.error.delete": "Impossibile eliminare {name}: {error}",
  "servers.page.error.deleteAccount":
    "Impossibile eliminare l’account {name}: {error}",
  "servers.page.error.change": "Impossibile modificare {name}: {error}",
  "servers.page.delete.server.title": "Eliminare questo server?",
  "servers.page.delete.server.confirm": "Elimina server",
  "servers.page.delete.server.body":
    "verrà rimosso. I job già scaricati non sono interessati.",
  "servers.page.delete.account.title": "Eliminare questo account?",
  "servers.page.delete.account.confirm": "Elimina account",
  "servers.page.delete.account.bodyBefore": "L’account",
  "servers.page.delete.account.bodyAfter":
    "viene rimosso. I suoi server restano e ciascuno usa il proprio limite di connessioni.",
  "servers.serverCard.primary": "Primario",
  "servers.serverCard.fallback": "Di riserva",
  "servers.serverCard.noTls": "Senza TLS",
  "servers.serverCard.priority": "Priorità {n}",
  "servers.serverCard.required": "Obbligatorio",
  "servers.serverCard.optional": "Facoltativo",
  "servers.serverCard.group": "Gruppo {name}",
  "servers.serverCard.skipped": "Saltato",
  "servers.serverCard.down": "Non raggiungibile",
  "servers.replies.title": "Risposte del server",
  "servers.replies.line": "Errori: {top} ×{count} nell’ultima ora",
  "servers.replies.lineMore":
    "Errori: {top} ×{count} nell’ultima ora, e {more, plural, one {# altra risposta} other {# altre risposte}}",
  "servers.replies.details": "Dettagli",
  "servers.replies.hide": "Nascondi",
  "servers.replies.col.reply": "Risposta",
  "servers.replies.col.what": "Cosa significa",
  "servers.replies.col.hour": "Ultima ora",
  "servers.replies.col.total": "Dall’avvio",
  "servers.replies.col.last": "Ultima volta",
  "servers.replies.erroring": "Errori",
  "servers.replies.kind.not_found": "non trovato",
  "servers.replies.kind.removed": "rimosso",
  "servers.replies.kind.error": "errore",
  "servers.replies.kind.connection": "connessione",
  "servers.replies.explain.400":
    "Il server si sta spegnendo o chiede di riprovare più tardi (servizio temporaneamente non disponibile).",
  "servers.replies.explain.411":
    "Il server non ha l’articolo (nessun newsgroup o articolo di questo tipo).",
  "servers.replies.explain.423":
    "Il server non ha l’articolo (nessun articolo con quel numero).",
  "servers.replies.explain.430":
    "Il server non ha l’articolo: è scaduto o non è mai stato ricevuto.",
  "servers.replies.explain.451":
    "Rimosso per motivi legali: il provider ha eliminato l’articolo (un takedown). Un altro provider potrebbe averlo ancora.",
  "servers.replies.explain.480":
    "Il server chiede un accesso prima di rispondere.",
  "servers.replies.explain.481":
    "Il server ha rifiutato il nome utente o la password.",
  "servers.replies.explain.482":
    "L’accesso è stato rifiutato: l’account è bloccato oppure l’autenticazione è fuori sequenza.",
  "servers.replies.explain.502":
    "Il server ha rifiutato la connessione o l’accesso: troppe connessioni per l’account, oppure l’account non è autorizzato.",
  "servers.replies.explain.503":
    "Il server non può servire al momento (errore del programma o una funzione che non supporta).",
  "servers.replies.explain.other":
    "Il server ha risposto con un codice che Gonzo non conosce; viene mostrato il suo testo.",
  "servers.replies.explain.timeout":
    "Il server non ha risposto in tempo (timeout).",
  "servers.replies.explain.reset":
    "La connessione è stata reimpostata o interrotta dal server o dalla rete.",
  "servers.replies.explain.refused":
    "Il server ha rifiutato la connessione: controllare host e porta.",
  "servers.replies.explain.tls":
    "La connessione sicura (TLS) non è riuscita: controllare il certificato e l’impostazione TLS.",
  "servers.replies.explain.dns": "Impossibile risolvere il nome host.",
  "servers.replies.explain.eof":
    "Il server ha chiuso la connessione nel mezzo di una risposta.",
  "servers.serverCard.healthy": "In salute",
  "servers.serverCard.enable": "Attiva {name}",
  "servers.serverCard.speed": "Velocità",
  "servers.serverCard.latency": "Latenza p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Mancanti",
  "servers.serverCard.recovered": "Recuperati",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Oggi",
  "servers.serverCard.connections": "Connessioni",
  "servers.serverCard.connections.tuner": "Connessioni · ottimizzatore: {word}",
  "servers.serverCard.connections.fallback":
    "Connessioni · usato solo per gli articoli mancanti",
  "servers.serverCard.quotaUsed": "La quota è esaurita.",
  "servers.serverCard.forecast":
    "{when} · {days} giorni rimanenti a {rate} al giorno",
  "servers.serverCard.forecast.renews": "Si rinnova prima di esaurirsi",
  "servers.serverCard.forecast.runsOut": "Si esaurisce {date}",
  "servers.serverCard.test.aria": "Prova {name}",
  "servers.serverCard.edit.aria": "Modifica {name}",
  "servers.serverCard.tuningLog": "Log di ottimizzazione",
  "servers.serverCard.tuningLog.aria": "Log di ottimizzazione di {name}",
  "servers.serverCard.more": "Altro per {name}",
  "servers.serverCard.requiredNote":
    "È obbligatorio: i download restano in pausa finché non risponde.",
  "servers.model.cost.block": "Costo del blocco · {amount}",
  "servers.model.cost.blockFor": "Costo del blocco · {amount} per {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} usati",
  "servers.model.cost.monthly": "Costo mensile · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB a quota piena",
  "servers.model.tuner.starting": "in avvio",
  "servers.model.tuner.probing": "in sondaggio",
  "servers.model.tuner.holding": "in mantenimento",
  "servers.model.tuner.settled": "stabilizzato",
  "servers.model.tuner.idle": "in attesa di lavoro",
  "servers.model.tuner.pinned": "fissato",
  "servers.model.tuner.at": "{word} a {n}",
  "servers.model.decision.start": "avvio",
  "servers.model.decision.cap": "tetto",
  "servers.model.decision.pin": "fissa",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "aumenta",
  "servers.model.decision.shrink": "riduci",
  "servers.model.decision.hold": "mantieni",
  "servers.model.down.retryNow": "Nuovo tentativo in corso.",
  "servers.model.down.retryIn": "Prossimo tentativo tra {time}.",
  "servers.model.down.failed": "Connessione non riuscita",
  "servers.model.down.askedNow": "Interrogato di nuovo ora.",
  "servers.model.down.askedAt": "Interrogato di nuovo alle {at}, tra {time}.",
  "servers.model.down.skipped":
    "Server facoltativo, saltato dalle {since} dopo {failures, plural, one {# errore} other {# errori}}. {when}",
  "servers.model.down.body":
    "Non raggiungibile dalle {since} dopo {failures, plural, one {# errore} other {# errori}}. {retry} Controllare nome utente e password, o la scadenza dell’account.",
  "servers.model.quota.block": "Quota a blocchi · nessun azzeramento",
  "servers.model.quota": "Quota",
  "servers.model.quota.period":
    "{period, select, daily {Quota giornaliera} weekly {Quota settimanale} other {Quota mensile}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Quota giornaliera} weekly {Quota settimanale} other {Quota mensile}} · si azzera {reset}",
  "servers.testAlert.dns": "Server non trovato",
  "servers.testAlert.tcp": "Impossibile connettersi",
  "servers.testAlert.proxy": "Proxy non riuscito",
  "servers.testAlert.tls": "Connessione sicura non riuscita",
  "servers.testAlert.auth": "Autenticazione non riuscita",
  "servers.testAlert.failed": "La prova non è riuscita",
  "servers.testAlert.error": "Impossibile eseguire la prova",
  "servers.testAlert.testing": "Prova della connessione…",
  "servers.testAlert.connected": "Connesso",
  "servers.testAlert.connectedIn": "Connesso in {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: supportato (profondità usata: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: non supportato (profondità usata: {depth}).",
  "servers.endpoints.pipeline.ok": "Profondità del pipelining {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining non supportato: profondità {depth} su {configured}. {reason}",
  "servers.testAlert.noRetention": "Il server non comunica la sua retention.",
  "servers.testAlert.retention":
    "Retention: {days, plural, one {# giorno} other {# giorni}}.",
  "servers.testAlert.used":
    "Usato {family}{address}{asSet, select, yes {, come impostato} other {}}",
  "servers.testAlert.familySet": "Famiglia di indirizzi impostata su {family}",
  "servers.testAlert.proxyUsed": "Tramite il proxy SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Nessun proxy",
  "servers.testAlert.certExpired": "certificato scaduto il {date}",
  "servers.testAlert.certValid": "certificato valido fino al {date}",
  "servers.tunerCard.title": "Decisioni dell’ottimizzatore · {name}",
  "servers.tunerCard.sub":
    "Misurato ogni {seconds} s con isteresi; le sostituzioni fissano il numero",
  "servers.tunerCard.pinned.aria": "Connessioni fissate per {name}",
  "servers.tunerCard.set": "Imposta",
  "servers.tunerCard.set.aria": "Fissa {name} a questo numero di connessioni",
  "servers.tunerCard.mode.aria": "Modalità di ottimizzazione",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Fissa",
  "servers.tunerCard.error.range": "Inserire un numero intero da 1 a {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Inserire un numero intero da 1 al massimo",
  "servers.tunerCard.notRunning":
    "L’ottimizzazione adattiva non è attiva per questo server.",
  "servers.tunerCard.disabled":
    "L’ottimizzazione è sospesa finché questo server è disattivato.",
  "servers.tunerCard.none": "Ancora nessuna decisione di ottimizzazione.",
  "servers.tunerCard.table.aria": "Decisioni di ottimizzazione di {name}",
  "servers.tunerCard.col.time": "Ora",
  "servers.tunerCard.col.connections": "Connessioni",
  "servers.tunerCard.col.decision": "Decisione",
  "servers.tunerCard.col.reason": "Motivo",
  "servers.tunerCard.col.goodput": "Goodput",
  "servers.tunerCard.fewer": "Mostra meno",
  "servers.tunerCard.older": "Mostra {count} più vecchie",
  "servers.accountsCard.title": "Account condivisi",
  "servers.accountsCard.sub":
    "Le voci che condividono un account del provider si dividono il suo limite di connessioni",
  "servers.accountsCard.new": "Nuovo account",
  "servers.accountsCard.none":
    "Nessun account condiviso. Per dare lo stesso limite a due voci di un account del provider, aggiungerle a un account.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "ancora nessun server",
  "servers.accountsCard.connections": "{used} / {max} connessioni",
  "servers.accountsCard.edit": "Modifica l’account {name}",
  "servers.accountsCard.error.name": "Il nome dell’account è obbligatorio",
  "servers.accountsCard.error.max":
    "Un account richiede un limite di connessioni condiviso di almeno 1",
  "servers.accountsCard.name": "Nome dell’account",
  "servers.accountsCard.shared": "Connessioni condivise",
  "servers.accountsCard.shared.hint": "Tutte le sue voci insieme",
  "servers.accountsCard.members": "Server di questo account",
  "servers.accountsCard.addFirst": "Aggiungere prima un server.",
  "servers.accountsCard.save": "Salva account",
  "servers.form.error.host": "Il nome host è obbligatorio",
  "servers.form.error.port": "La porta deve essere compresa tra 1 e 65535",
  "servers.form.error.maxConns": "È richiesta almeno una connessione",
  "servers.form.error.pipelineDepth":
    "La profondità della pipeline deve essere almeno 1",
  "servers.form.error.priority": "La priorità deve essere un numero intero",
  "servers.form.error.retention": "La retention non può essere negativa",
  "servers.form.error.providerGroup":
    "Il nome del gruppo può avere al massimo 64 caratteri",
  "servers.form.error.proxy":
    "Usare un indirizzo socks5://, ad esempio socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Il nome dell’account è obbligatorio",
  "servers.form.error.accountMax":
    "Un account richiede un limite di connessioni condiviso di almeno 1",
  "servers.form.error.costNegative": "Il costo non può essere negativo",
  "servers.form.error.currency":
    "La valuta deve essere un codice di tre lettere come USD",
  "servers.form.error.quotaNegative": "La quota non può essere negativa",
  "servers.form.error.quotaPeriod":
    "Scegliere giornaliera, settimanale o mensile per una quota",
  "servers.form.error.weekday":
    "Il giorno della settimana deve essere da domenica a sabato",
  "servers.form.error.monthDay":
    "Il giorno del mese deve essere compreso tra 1 e 28",
  "servers.serverForm.error.save": "Impossibile salvare il server",
  "servers.serverForm.edit": "Modifica {name}",
  "servers.serverForm.description":
    "Salvato solo dopo una prova riuscita, a meno di salvare comunque",
  "servers.serverForm.saveChanges": "Salva le modifiche",
  "servers.serverForm.saveServer": "Salva server",
  "servers.serverForm.saveAnyway": "Salva comunque",
  "servers.serverForm.name": "Nome visualizzato",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Porta",
  "servers.serverForm.tls": "TLS con convalida del certificato",
  "servers.serverForm.username": "Nome utente",
  "servers.serverForm.password": "Password",
  "servers.serverForm.password.stored":
    "Una password è salvata. Non può essere mostrata di nuovo. Digitarne una nuova per sostituirla; lasciare invariato per mantenerla.",
  "servers.serverForm.password.hint":
    "Memorizzata su questo server e oscurata nell’interfaccia; l’oscuramento non è cifratura.",
  "servers.serverForm.password.show": "Mostra",
  "servers.serverForm.password.hide": "Nascondi",
  "servers.serverForm.maxConns": "Connessioni massime",
  "servers.serverForm.maxConns.hint":
    "Un massimo; l’ottimizzatore trova il numero migliore",
  "servers.serverForm.pipelineDepth": "Profondità della pipeline",
  "servers.serverForm.ipVersion": "Famiglia di indirizzi",
  "servers.serverForm.ipVersion.hint":
    "Automatica sceglie quella preferita dal sistema. Sceglierne una quando l’altra ha un percorso difettoso",
  "servers.serverForm.ipVersion.auto": "Automatica",
  "servers.serverForm.ipVersion.v4": "Solo IPv4",
  "servers.serverForm.ipVersion.v6": "Solo IPv6",
  "servers.serverForm.proxy": "Proxy SOCKS5",
  "servers.serverForm.proxy.placeholder": "Usa il proxy dei server di news",
  "servers.serverForm.proxy.hint":
    "socks5://[utente:password@]host:porta. Se vuoto usa il proxy dei server di news di Impostazioni, se impostato. TLS resta da un capo all’altro",
  "servers.serverForm.role": "Ruolo",
  "servers.serverForm.account": "Account del provider",
  "servers.serverForm.account.hint":
    "Condivide un limite con altre voci dello stesso account",
  "servers.serverForm.account.own": "Un account proprio",
  "servers.serverForm.account.new": "Nuovo account condiviso…",
  "servers.serverForm.group": "Gruppo del provider",
  "servers.serverForm.group.hint":
    "Le voci con lo stesso gruppo sono un unico provider: un articolo che una di esse segnala come mancante non viene richiesto alle altre. Le voci di un account condiviso sono già raggruppate.",
  "servers.serverForm.whenDown": "Quando non è raggiungibile",
  "servers.serverForm.whenDown.hint":
    "Obbligatorio mette in pausa i download finché non risponde di nuovo. Facoltativo lo salta per un periodo di attesa dopo ripetuti errori di connessione.",
  "servers.serverForm.whenDown.normal": "Aggira il server",
  "servers.serverForm.whenDown.required":
    "Obbligatorio: metti in pausa i download",
  "servers.serverForm.whenDown.optional": "Facoltativo: saltalo per un po’",
  "servers.serverForm.quota": "Quota",
  "servers.serverForm.quota.placeholder": "Nessuna quota",
  "servers.serverForm.retention": "Retention (giorni)",
  "servers.serverForm.retention.hint":
    "Gli articoli più vecchi vengono richiesti a questo server dopo gli altri; 0 significa sconosciuta o illimitata",
  "servers.serverForm.skipRetention":
    "Salta gli articoli più vecchi della retention",
  "servers.serverForm.skipRetention.hint":
    "Se disattivato, la retention decide solo l’ordine. Se attivo, a questo server non viene mai richiesto un articolo più vecchio della sua retention, così non si fanno richieste destinate a fallire. Richiede una retention superiore a 0.",
  "servers.serverForm.quotaUnit": "Unità della quota",
  "servers.serverForm.quotaPeriod": "Periodo della quota",
  "servers.serverForm.period.none": "Nessuna quota",
  "servers.serverForm.period.block": "A blocchi (senza azzeramento)",
  "servers.serverForm.period.daily": "Giornaliera",
  "servers.serverForm.period.weekly": "Settimanale",
  "servers.serverForm.period.monthly": "Mensile",
  "servers.serverForm.resetsOn": "Si azzera il",
  "servers.serverForm.resetsDay": "Si azzera il giorno del mese",
  "servers.serverForm.resetsDay.hint": "Da 1 a 28",
  "servers.serverForm.priority": "Priorità",
  "servers.serverForm.priority.hint":
    "I numeri più bassi vengono provati per primi",
  "servers.serverForm.cost": "Costo",
  "servers.serverForm.cost.placeholder": "Nessun costo",
  "servers.serverForm.currency": "Valuta",
  "servers.serverForm.costPer": "Il costo è",
  "servers.serverForm.costPer.block": "Pagato una volta per la quota",
  "servers.serverForm.costPer.month": "Pagato ogni mese",
  "servers.endpoints.primaryLabel": "Etichetta di questo indirizzo",
  "servers.endpoints.label": "Etichetta",
  "servers.endpoints.label.hint":
    "Ad esempio US o EU. Mostrata accanto all’indirizzo nelle statistiche",
  "servers.endpoints.row": "Indirizzo alternativo {n}",
  "servers.endpoints.add": "Aggiungi un indirizzo alternativo",
  "servers.endpoints.hint":
    "Un altro nome host o porta dello stesso account, ad esempio l’altra regione. Usato quando questo non funziona o va male, entro lo stesso limite di connessioni",
  "servers.endpoints.makePrimary": "Rendi primario",
  "servers.endpoints.makePrimary.aria":
    "Rendi primario: indirizzo alternativo {n}",
  "servers.endpoints.moveUp": "Sposta su l’indirizzo alternativo {n}",
  "servers.endpoints.moveDown": "Sposta giù l’indirizzo alternativo {n}",
  "servers.endpoints.remove": "Rimuovi l’indirizzo alternativo {n}",
  "servers.endpoints.mode": "Come vengono usati gli indirizzi",
  "servers.endpoints.mode.failover": "Failover",
  "servers.endpoints.mode.failover.hint":
    "Ogni connessione usa il primo indirizzo funzionante. Quando questo fallisce o va chiaramente peggio, le connessioni passano al successivo, e tornano indietro dopo che il primo ha risposto ai sondaggi per un po’",
  "servers.endpoints.mode.balance": "Bilanciamento del carico",
  "servers.endpoints.mode.balance.hint":
    "Le connessioni sono distribuite sugli indirizzi funzionanti in base a ciò che ciascuno consegna e a quanto spesso sbaglia. Un indirizzo non funzionante non ne riceve finché un sondaggio non riesce",
  "servers.endpoints.tuning":
    "Lascia che l’ottimizzazione riordini gli indirizzi",
  "servers.endpoints.tuning.hint":
    "Quando un’alternativa è stata costantemente più stabile del primo indirizzo o ha una velocità di trasferimento chiaramente maggiore, l’ottimizzazione la sposta in testa e ne registra il motivo. Si può annullare, e così l’ordine resta com’è",
  "servers.endpoints.spools": "Gli indirizzi contengono articoli diversi",
  "servers.endpoints.spools.hint":
    "Disattivato per le regioni di un provider: un articolo che un indirizzo dice mancante non viene richiesto agli altri. Attivare quando sono archivi separati",
  "servers.endpoints.ceiling":
    "Il limite di connessioni e il limite condiviso dell’account contano tutti gli indirizzi insieme, anche mentre le connessioni passano dall’uno all’altro",
  "servers.endpoints.state.down": "Non raggiungibile",
  "servers.endpoints.state.using": "In uso",
  "servers.endpoints.state.balancing": "In rotazione",
  "servers.endpoints.state.standby": "In attesa",
  "servers.endpoints.weight": "Quota {pct}",
  "servers.endpoints.downSince":
    "Non raggiungibile dalle {since}: {error}. Prossimo sondaggio {next}, {ok} riusciti di fila",
  "servers.endpoints.fig.connections": "Connessioni",
  "servers.endpoints.fig.data": "Dati",
  "servers.endpoints.fig.articles": "Articoli",
  "servers.endpoints.fig.answers":
    "{ok} trovati, {missing} mancanti, {failed} non riusciti",
  "servers.endpoints.fig.articles.title": "{pct} delle risposte erano mancanti",
  "servers.endpoints.fig.latency": "Latenza p95",
  "servers.endpoints.stats.aria": "Indirizzi di {name}",
  "servers.endpoints.stats.failover": "Indirizzi, failover",
  "servers.endpoints.stats.balance": "Indirizzi, bilanciamento del carico",
  "servers.serverCard.endpoints.failover": "{n} indirizzi, failover",
  "servers.serverCard.endpoints.balance": "{n} indirizzi, bilanciati",
  "servers.form.error.endpointLabel":
    "L’etichetta può avere al massimo 32 caratteri",
  "servers.form.error.endpointTwice": "Questo indirizzo è elencato due volte",
  "servers.replies.col.endpoint": "Indirizzo",
  "servers.testAlert.endpoints.allOk": "Tutti i {n} indirizzi si connettono",
  "servers.testAlert.endpoints.failed":
    "{bad} indirizzi su {n} non si connettono",
  "servers.testAlert.endpoints.row.ok": "connesso in {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "senza TLS",
  "servers.endpointTuner.title": "Ordine degli indirizzi di {name}",
  "servers.endpointTuner.sub":
    "L’ottimizzazione sposta un indirizzo in testa solo dopo che è stato costantemente migliore del primo per almeno 15 minuti (tre campioni): meno errori, più stabile, o una velocità di trasferimento chiaramente maggiore. Ogni spostamento riporta i suoi numeri",
  "servers.endpointTuner.none":
    "L’ottimizzazione non ha cambiato l’ordine degli indirizzi",
  "servers.endpointTuner.locked":
    "L’ordine è bloccato: l’ottimizzazione lo lascia com’è",
  "servers.endpointTuner.table.aria":
    "Modifiche all’ordine degli indirizzi di {name}",
  "servers.endpointTuner.col.order": "Nuovo ordine",
  "servers.endpointTuner.figure":
    "{name}: {requests} richieste, {errors} errori, {speed} per connessione, non raggiungibile {downs} volte",
  "servers.endpointTuner.undone": "Annullato",
  "servers.endpointTuner.undo": "Annulla",
  "servers.endpointTuner.undo.aria":
    "Annulla l’ultimo riordino degli indirizzi di {name}",
  "servers.hours.title": "Orari del provider di {name}",
  "servers.hours.sub":
    "Gonzo confronta ogni giorno della settimana e ora con le altre ore del server nelle ultime 4 settimane. Giorni e ore sono nel fuso orario della pianificazione, {zone}",
  "servers.hours.server": "Server",
  "servers.hours.mode.label": "Orari del provider di {name}",
  "servers.hours.mode.off": "Off",
  "servers.hours.mode.suggest": "Solo suggerimenti",
  "servers.hours.mode.apply": "Applica",
  "servers.hours.mode.hint.off":
    "Off: le ore di questo server non vengono considerate e nulla viene modificato",
  "servers.hours.mode.hint.suggest":
    "Solo suggerimenti: le ore sfavorevoli vengono mostrate qui e nulla viene modificato",
  "servers.hours.mode.hint.apply":
    "Applica: in un’ora sfavorevole questo server perde priorità per i nuovi articoli e si usano prima gli altri; ogni modifica viene registrata e può essere annullata",
  "servers.hours.hold": "Trattieni questo server nelle ore sfavorevoli",
  "servers.hours.hold.hint":
    "Invece di abbassarne soltanto la priorità. Un server trattenuto viene comunque interrogato per gli articoli che nessun altro server ha, e non viene mai trattenuto se nessun altro server può prenderne il posto",
  "servers.hours.notEnough.title": "Dati ancora insufficienti",
  "servers.hours.notEnough.body":
    "{days} giorni di cronologia finora. Gonzo ne richiede circa 3 settimane, e almeno 6 giorni della settimana e ore con 3 o più osservazioni ciascuno, prima di segnalare qualcosa",
  "servers.hours.now.none":
    "{day} {hour} non è un’ora sfavorevole per questo server",
  "servers.hours.now.lowered":
    "{day} {hour} è un’ora sfavorevole: questo server ha priorità ridotta fino al termine",
  "servers.hours.now.held":
    "{day} {hour} è un’ora sfavorevole: questo server è trattenuto fino al termine",
  "servers.hours.now.wouldLower":
    "{day} {hour} è un’ora sfavorevole. Con Applica la priorità di questo server verrebbe ridotta",
  "servers.hours.now.wouldHold":
    "{day} {hour} è un’ora sfavorevole. Con Applica questo server verrebbe trattenuto",
  "servers.hours.now.blocked":
    "{day} {hour} è un’ora sfavorevole, ma nulla viene modificato: nessun altro server potrebbe subentrare in quest’ora",
  "servers.hours.grid.region": "Mappa giorno della settimana per ora di {name}",
  "servers.hours.grid.aria":
    "Orari del provider di {name}, giorno della settimana per ora in {zone}. I tasti freccia spostano, Invio seleziona un’ora",
  "servers.hours.corner": "Giorno e ora",
  "servers.hours.legend.aria": "Significato delle celle",
  "servers.hours.kind.none": "Nessun dato",
  "servers.hours.kind.ok": "Normale",
  "servers.hours.kind.slow": "Lento",
  "servers.hours.kind.failing": "Con errori",
  "servers.hours.kind.both": "Lento e con errori",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "E",
  "servers.hours.glyph.both": "LE",
  "servers.hours.cell.detail":
    "{speed} contro una media di {typical}, {failed} degli articoli non riusciti, osservato {n} volte",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Selezionare un’ora nella mappa per vederne i numeri",
  "servers.hours.detail.title": "{day}, da {from} a {to}",
  "servers.hours.detail.noData":
    "Il server ha consegnato troppo poco in quest’ora, nelle ultime 4 settimane, per poter dire qualcosa",
  "servers.hours.detail.speed": "Velocità durante il trasferimento",
  "servers.hours.detail.fail": "Articoli non riusciti",
  "servers.hours.detail.obs": "Osservato",
  "servers.hours.detail.vs": "{value} (media {typical})",
  "servers.hours.detail.obsValue": "{n} volte in 4 settimane",
  "servers.hours.detail.fine":
    "Non segnalata: quest’ora è vicina alle altre ore del server",
  "servers.hours.rule.button": "Trasforma in regola del pianificatore",
  "servers.hours.rule.aria":
    "Trasforma in regola del pianificatore: {day}, da {from} a {to} di {name}",
  "servers.hours.rule.hint":
    "Aggiunge una regola che spegne il server il {day}, da {from} a {to}",
  "servers.hours.rule.added":
    "Regola del pianificatore “{name}” aggiunta. Modificarla o rimuoverla in Impostazioni, Pianificazione",
  "servers.hours.marked.title": "Ore segnalate come peggiori",
  "servers.hours.marked.none":
    "Nessun giorno e ora è segnalato come chiaramente peggiore per questo server",
  "servers.hours.marked.aria": "Ore segnalate come peggiori per {name}",
  "servers.hours.col.when": "Giorno e ora",
  "servers.hours.col.kind": "Tipo",
  "servers.hours.col.change": "Modifica",
  "servers.hours.log.title": "Modifiche fatte dall’ottimizzazione",
  "servers.hours.log.none":
    "L’ottimizzazione non ha cambiato nulla per gli orari di questo server",
  "servers.hours.log.aria": "Modifiche agli orari del provider di {name}",
  "servers.hours.change.lower": "Priorità ridotta",
  "servers.hours.change.hold": "Trattenuto",
  "servers.hours.change.restore": "Terminato",
  "servers.hours.undone": "Annullato",
  "servers.hours.undo": "Annulla",
  "servers.hours.undo.aria":
    "Annulla la modifica agli orari del provider di {name}; il server passa a solo suggerimenti",
  "sources.add": "Aggiungi fonte",
  "sources.add.nzb": "Server Usenet",
  "sources.add.debrid": "Account Debrid",
  "sources.add.remote": "Fonte remota",
  "sources.add.http": "Accesso a un sito web",
  "sources.col.source": "Fonte",
  "sources.col.kind": "Protocollo",
  "sources.col.state": "Stato",
  "sources.col.speed": "Velocità",
  "sources.col.conns": "Connessioni o peer",
  "sources.col.quota": "Quota",
  "sources.col.error": "Ultimo errore",
  "sources.col.enabled": "Attiva",
  "sources.detail": "Fonte selezionata",
  "sources.empty.title": "Ancora nessuna fonte",
  "sources.empty.description":
    "Aggiungi un server Usenet, un account Debrid o una fonte remota, così Gonzo ha da dove scaricare.",
  "sources.empty.filtered": "Nessuna fonte corrisponde a questi filtri",
  "sources.filter.all": "Tutte",
  "sources.filter.kind": "Protocollo",
  "sources.filter.state": "Stato",
  "sources.quota.bytes": "{used} di {limit}",
  "sources.quota.slots": "{used} di {limit} slot",
  "sources.rename": "Rinomina",
  "sources.rename.invalid": "Il nome è vuoto o troppo lungo.",
  "sources.rename.label": "Nome",
  "sources.settings.title": "Impostazioni del protocollo",
  "sources.settings.sub":
    "Limiti condivisi, ordine e regole di un intero protocollo",
  "sources.stat.of": "su {total} funzionano",
  "sources.stat.peers": "{n} peer",
  "sources.stat.problems": "{slow} lente · {down} non attive",
  "sources.stat.remote": "Remote e web",
  "sources.stat.servers": "{n} server · {conns} connessioni",
  "sources.stat.sources": "Fonti",
  "sources.stat.working": "{n} funzionano",
  "sources.sub": "{up} fonti su {total} funzionano",
  "sources.switch": "Attiva o disattiva {name}",
  "sources.table": "Fonti",
  "sources.torrentNetwork": "Rete torrent",
  "sources.reason.switched_off": "Disattivata",
  "sources.reason.unavailable":
    "Questa versione non ha un client per questo protocollo",
  "sources.reason.server_down":
    "Non attivo dopo {failures} errori, nuovo tentativo alle {time}",
  "sources.reason.erroring": "{n} errori nell’ultima ora",
  "sources.reason.high_latency": "Risposte lente (p95 {ms} ms)",
  "sources.reason.other": "Vedi la fonte per i dettagli",
  "sources.reason.path_down":
    "Il percorso di rete è interrotto, i torrent sono trattenuti",
  "sources.reason.premium_expired": "Il premium è scaduto",
  "sources.reason.protocol_disabled":
    "{protocol} è disattivato nelle impostazioni dei protocolli",
  "sources.reason.rate_limited": "Limitata fino alle {time}",
  "sources.reason.service_down":
    "Il servizio non risponde, nuovo tentativo alle {time}",
  "sources.reason.slots_full": "{used} di {limit} slot in uso",
  "sources.reason.token_refused": "Il servizio ha rifiutato il token",
  "sources.reason.unreachable": "Non raggiungibile",
  "sources.error.auth_failed": "Accesso rifiutato",
  "sources.error.connection_lost": "Connessione persa",
  "sources.error.connection_refused": "Connessione rifiutata",
  "sources.error.dns_failed": "Risoluzione del nome non riuscita",
  "sources.error.failed": "Non riuscito",
  "sources.error.path_down": "Percorso di rete interrotto",
  "sources.error.rate_limited": "Velocità limitata",
  "sources.error.timeout": "Tempo scaduto",
  "sources.error.tls_failed": "TLS non riuscito",
} satisfies Record<keyof typeof servers, string>;
