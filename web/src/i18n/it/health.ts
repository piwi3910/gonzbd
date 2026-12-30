import type { health } from "../en/health.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itHealth = {
  "shell.update.title": "Aggiornamento disponibile",
  "shell.update.reload": "Ricarica",
  "shell.update.body":
    "È pronta una nuova versione di Gonzo. Ricaricare per usarla; i download continuano.",
  "settings.appSection.install.installed":
    "Gonzo è installato su questo dispositivo",
  "settings.appSection.install.ios":
    "Toccare Condividi in Safari, poi scegliere Aggiungi alla schermata Home",
  "settings.appSection.install.prompt":
    "Aggiunge Gonzo alle app di questo dispositivo, con una finestra propria",
  "settings.appSection.installButton": "Installa l’app",
  "settings.appSection.install.started": "Installazione di Gonzo in corso",
  "settings.appSection.install.failed": "Impossibile installare l’app",
  "diagnostics.health.title": "Integrità del sistema",
  "diagnostics.health.sub":
    "Impostazioni in conflitto, che espongono dati o che frenano i download",
  "diagnostics.health.attention": "{count} da controllare",
  "diagnostics.health.ok": "Nessun problema",
  "diagnostics.health.checked": "Disco e orologio controllati {ago}",
  "diagnostics.health.recheck": "Controlla di nuovo",
  "diagnostics.health.checking": "Controllo in corso…",
  "diagnostics.health.findings.aria": "Rilevamenti",
  "diagnostics.health.nothing": "Nulla da correggere. Controllati: {checks}.",
  "diagnostics.health.fine": "In ordine: {checks}.",
  "diagnostics.health.pending":
    "I controlli di disco e orologio non sono ancora stati eseguiti. Terminano entro pochi secondi dall’avvio.",
  "diagnostics.health.badge":
    "{count, plural, one {# problema di integrità} other {# problemi di integrità}}",
  "diagnostics.health.badge.title":
    "Apri i controlli di integrità del sistema in Diagnostica",
  "diagnostics.health.severity.info": "Nota",
  "diagnostics.health.severity.warning": "Avviso",
  "diagnostics.health.severity.error": "Errore",
  "diagnostics.health.check.servers": "server",
  "diagnostics.health.check.servers_tls": "cifratura dei server",
  "diagnostics.health.check.servers_setup": "impostazioni dei server",
  "diagnostics.health.check.folders_writable": "cartelle scrivibili",
  "diagnostics.health.check.folders_distinct": "cartelle non sovrapposte",
  "diagnostics.health.check.disk_speed": "velocità di scrittura del disco",
  "diagnostics.health.check.folders_filesystem":
    "un solo filesystem per la pubblicazione",
  "diagnostics.health.check.hardlinks_filesystem": "hard link",
  "diagnostics.health.check.connections_for_line": "connessioni per la linea",
  "diagnostics.health.check.clock": "orologio",
  "diagnostics.health.check.tls_verify": "controllo dei certificati",
  "diagnostics.health.check.destinations_tls":
    "controlli dei certificati dei backup",
  "diagnostics.health.fix.servers": "Apri Server",
  "diagnostics.health.fix.storage": "Apri le impostazioni di archiviazione",
  "diagnostics.health.fix.pp": "Apri le impostazioni di post-elaborazione",
  "diagnostics.health.fix.backup": "Apri le destinazioni dei backup",
  "diagnostics.health.fix.general": "Apri le impostazioni generali",
  "diagnostics.health.fix.network": "Apri le impostazioni di rete",
  "diagnostics.health.fix.speed": "Esegui un test di velocità del server",
  "diagnostics.health.folder.incomplete": "cartella dei file incompleti",
  "diagnostics.health.folder.complete": "cartella dei file completati",
  "diagnostics.health.folder.temp": "cartella temporanea",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} e {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# connessione} other {# connessioni}}",
  "diagnostics.health.servers_none.title": "Nessun server configurato",
  "diagnostics.health.servers_none.detail":
    "Senza un server di news non si può scaricare nulla. Aggiungere il server del proprio provider Usenet.",
  "diagnostics.health.servers_all_off.title": "Nessun server è attivo",
  "diagnostics.health.servers_all_off.detail":
    "Ogni server è disattivato o non ha connessioni, quindi i job in coda non possono scaricare.",
  "diagnostics.health.servers_only_fallback.title":
    "Sono attivi solo server di riserva",
  "diagnostics.health.servers_only_fallback.detail":
    "I server di riserva vengono interrogati solo per gli articoli che i server primari non hanno potuto fornire. Attivare o aggiungere un server primario.",
  "diagnostics.health.servers_no_tls.title": "Non tutti i server usano TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {si connette} other {si connettono}} senza TLS, quindi nome utente, password e ogni articolo transitano sulla rete non cifrati. Attivare TLS e usare la porta TLS del provider, spesso 563.",
  "diagnostics.health.server_no_username.title": "Un server non ha nome utente",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {non ha} other {non hanno}} un nome utente. La maggior parte dei provider lo richiede; senza, la connessione di solito non riesce.",
  "diagnostics.health.server_few_connections.title":
    "Un server consente poche connessioni",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {consente} other {consentono}} meno di {limit} connessioni. È corretto per un abbonamento piccolo; con uno più ampio, aumentarle per sfruttare appieno la linea. Il massimo non è un obiettivo: è Gonzo a decidere quante usarne.",
  "diagnostics.health.server_low_retention.title":
    "Un server ha una retention bassa",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {è impostato} other {sono impostati}} su meno di {days} giorni di retention. A meno che il salto non sia attivo, il valore serve solo a ordinare i server, ma i post più vecchi hanno meno probabilità di esserci.",
  "diagnostics.health.backup_no_verify.title":
    "Una destinazione di backup non verifica il certificato",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {accetta} other {accettano}} qualsiasi certificato, quindi chiunque sul percorso potrebbe leggere o sostituire i backup inviati. Fissare l’impronta del certificato o usare un certificato di cui il sistema si fida, poi riattivare la verifica.",
  "diagnostics.health.tls_verify_off.title":
    "La verifica dei certificati è disattivata",
  "diagnostics.health.tls_verify_off.detail":
    "I certificati non vengono verificati per {names} (Impostazioni, Rete). Qualcuno lungo il percorso potrebbe leggere o sostituire queste chiamate. Fissa il certificato della destinazione o installane uno attendibile, poi riattiva la verifica.",
  "diagnostics.health.folders_overlap.title": "Cartelle sovrapposte",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: la stessa cartella, o una si trova dentro l’altra. La pulizia dell’una può allora raggiungere i file dell’altra; assegnare a ciascuna la propria cartella.",
  "diagnostics.health.folder_unwritable.title": "Una cartella non è scrivibile",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. I job non possono scaricare né pubblicare lì. Verificare che esista e che l’utente di Gonzo possa scrivervi.",
  "diagnostics.health.folder_very_slow.title":
    "Scrittura molto lenta: {folder}",
  "diagnostics.health.folder_very_slow.detail":
    "Una breve scrittura sincronizzata su {path} è avvenuta a {rate}. I download non possono essere scritti più velocemente. Puntare la cartella a un disco locale o a un SSD; una condivisione di rete o una scheda SD è la causa abituale.",
  "diagnostics.health.folder_slow.title": "Scrittura lenta: {folder}",
  "diagnostics.health.folder_slow.detail":
    "Una breve scrittura sincronizzata su {path} è avvenuta a {rate}. Se i download restano sotto la velocità della linea, eseguire il test del disco nella pagina Diagnostica.",
  "diagnostics.health.folder_slow.detailLine":
    "Una breve scrittura sincronizzata su {path} è avvenuta a {rate}, mentre la velocità misurata della linea è {line}. Se i download restano sotto la velocità della linea, eseguire il test del disco nella pagina Diagnostica.",
  "diagnostics.health.folders_split_filesystem.title":
    "Le cartelle dei file incompleti e completati sono su filesystem diversi",
  "diagnostics.health.folders_split_filesystem.detail":
    "I job terminati non possono essere spostati con una semplice rinomina. Gonzo li copia, controlla la copia e poi la pubblica, il che richiede tempo extra e circa lo spazio libero di un job in più. Mettere entrambe le cartelle su un solo filesystem per pubblicare con una rinomina.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Gli hard link sono attivi, ma le cartelle sono su filesystem diversi",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Creare hard link dei file verificati nella cartella di output richiede che entrambe le cartelle siano su un solo filesystem, quindi qui l’impostazione non ha effetto ({error}). Mettere le cartelle su un solo filesystem o disattivare gli hard link.",
  "diagnostics.health.connections_too_few.title":
    "Troppo poche connessioni per la velocità della linea",
  "diagnostics.health.connections_too_few.detail":
    "La velocità misurata della linea è {line}. Con {total} consentite e {basis}, ne servono circa {need} per saturarla. Aumentare il limite se il provider ne concede di più, oppure accettare che i download restino sotto la linea.",
  "diagnostics.health.connections_too_few.assumed":
    "ipotizzando che una connessione trasporti circa {rate} (un’ipotesi; un test di velocità del server lo misura)",
  "diagnostics.health.connections_too_few.measured":
    "un test del server ha misurato circa {rate} per connessione",
  "diagnostics.health.clock_unknown.title":
    "Impossibile confrontare l’orologio",
  "diagnostics.health.clock_unknown.detail":
    "Nessun server né indirizzo web ha risposto con la propria ora ({error}), quindi l’orologio non è stato controllato.",
  "diagnostics.health.clock_off.title": "L’orologio non è allineato",
  "diagnostics.health.clock_far_off.title": "L’orologio è molto sfasato",
  "diagnostics.health.clock.detailAhead":
    "L’orologio di questa macchina è in anticipo di {offset} rispetto a {source}. Certificati, pianificazioni e date degli elementi RSS dipendono da esso; configurare la sincronizzazione dell’ora (NTP) sull’host.",
  "diagnostics.health.clock.detailBehind":
    "L’orologio di questa macchina è in ritardo di {offset} rispetto a {source}. Certificati, pianificazioni e date degli elementi RSS dipendono da esso; configurare la sincronizzazione dell’ora (NTP) sull’host.",
  "diagnostics.speed.title": "Test di velocità",
  "diagnostics.speed.sub":
    "Misurano su richiesta un server, i dischi e la rete. Un test alla volta, ciascuno limitato nel tempo e nei byte, e ciascuno annullabile.",
  "diagnostics.speed.running": "In esecuzione",
  "diagnostics.speed.idle": "Inattivo",
  "diagnostics.speed.cancel": "Annulla il test",
  "diagnostics.speed.pause": "Metti in pausa i download durante il test",
  "diagnostics.speed.pause.hint":
    "I download riprendono al termine. Se disattivato, nulla viene messo in pausa e i valori includono ciò che usano i download in corso.",
  "diagnostics.speed.running.server": "Download di articoli dal server…",
  "diagnostics.speed.running.disk": "Scrittura nelle cartelle…",
  "diagnostics.speed.running.network": "Download del file di test…",
  "diagnostics.speed.running.serverPaused":
    "Download di articoli dal server (download in pausa)…",
  "diagnostics.speed.running.diskPaused":
    "Scrittura nelle cartelle (download in pausa)…",
  "diagnostics.speed.running.networkPaused":
    "Download del file di test (download in pausa)…",
  "diagnostics.speed.server.title": "Server di news",
  "diagnostics.speed.server.note":
    "Si connette come il test di connessione, poi scarica fino a 40 articoli di un job recente su un massimo di 4 connessioni, per al massimo 10 secondi.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (off)",
  "diagnostics.speed.server.test": "Prova il server",
  "diagnostics.speed.disk.title": "Dischi",
  "diagnostics.speed.disk.note":
    "Scrive e sincronizza fino a 32 MB in un file temporaneo nella cartella dei file incompleti e in quella dei completati, poi lo elimina.",
  "diagnostics.speed.disk.test": "Prova i dischi",
  "diagnostics.speed.network.title": "Rete",
  "diagnostics.speed.network.note":
    "Scarica un file di test pubblico tramite il proxy in uscita, al massimo 64 MB. Lasciare vuoto l’indirizzo per saltare questo test.",
  "diagnostics.speed.network.url": "Indirizzo del file di test",
  "diagnostics.speed.network.url.none":
    "Nessun indirizzo impostato: il test di rete viene saltato.",
  "diagnostics.speed.network.test": "Prova la rete",
  "diagnostics.speed.network.skipped":
    "Nessun indirizzo del file di test impostato, quindi il test di rete è stato saltato. Inserire l’indirizzo di un file da scaricare, oppure escludere il test.",
  "diagnostics.speed.state.done": "Completato",
  "diagnostics.speed.state.failed": "Non riuscito",
  "diagnostics.speed.state.cancelled": "Annullato",
  "diagnostics.speed.state.skipped": "Saltato",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, i download erano in pausa",
  "diagnostics.speed.kv.download": "Download",
  "diagnostics.speed.kv.perConnection": "Per connessione ({count})",
  "diagnostics.speed.kv.articles": "Articoli",
  "diagnostics.speed.kv.articlesValue": "{articles} in {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} in {seconds}, {size}, {missing} mancanti",
  "diagnostics.speed.kv.connect": "Connessione e accesso",
  "diagnostics.speed.kv.write": "Scrittura, {folder}",
  "diagnostics.speed.kv.writeError": "impossibile scrivere: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, sync {ms} ms",
  "diagnostics.speed.kv.firstByte": "Primo byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, tramite {proxy}",
  "diagnostics.speed.kv.transferred": "Trasferito",
  "diagnostics.speed.kv.transferredValue": "{size} in {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} in {seconds} (interrotto al limite)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Recupero dell'indirizzo…",
  "diagnostics.speed.running.httpPaused":
    "Recupero dell'indirizzo (download in pausa)…",
  "diagnostics.speed.running.remote": "Lettura dalla sorgente remota…",
  "diagnostics.speed.running.remotePaused":
    "Lettura dalla sorgente remota (download in pausa)…",
  "diagnostics.speed.http.title": "Indirizzo web",
  "diagnostics.speed.http.note":
    "Recupera l’indirizzo inserito come fa un download web: tramite il suo proxy, le regole sugli indirizzi e gli accessi salvati. Legge al massimo 64 MB in 15 secondi, non scrive nulla e non viene conteggiato nelle statistiche. Nessun indirizzo viene scelto al posto tuo.",
  "diagnostics.speed.http.url": "Indirizzo da recuperare",
  "diagnostics.speed.http.test": "Prova l’indirizzo",
  "diagnostics.speed.remote.title": "Sorgente remota",
  "diagnostics.speed.remote.note":
    "Legge il file più grande nella cartella della sorgente, al massimo 64 MB in 15 secondi, usando uno dei trasferimenti della sorgente. Non viene scritto nulla e nulla viene conteggiato nelle statistiche.",
  "diagnostics.speed.remote.none": "Nessuna sorgente remota configurata.",
  "diagnostics.speed.remote.pick": "Sorgente remota",
  "diagnostics.speed.remote.test": "Prova la sorgente",
  "diagnostics.speed.unsupported":
    "I servizi debrid e BitTorrent non hanno un test di velocità: un valore onesto richiede un file o uno swarm scelti da te.",
  "diagnostics.speed.kv.target": "Testato",
  "diagnostics.speed.note.no_articles":
    "Non c’erano articoli da scaricare; è stata misurata solo la connessione.",
  "diagnostics.speed.note.no_job":
    "Nella cronologia non c’è ancora alcun lavoro con articoli, quindi è stata misurata solo la connessione. Aggiungi un lavoro e ripeti il test.",
  "diagnostics.speed.code.not_supported":
    "Non esiste un test di velocità per {protocol}.",
  "diagnostics.speed.code.target_required": "Scegli cosa provare.",
  "diagnostics.speed.code.target_invalid":
    "L’indirizzo deve essere http o https.",
  "diagnostics.speed.code.no_such_target":
    "Quel server o quella sorgente non esiste più.",
  "diagnostics.speed.code.invalid": "La richiesta non può essere eseguita.",
  "diagnostics.speed.code.busy":
    "Un test di velocità è già in corso. Attendi che finisca o annullalo.",
  "diagnostics.speed.code.slots_busy":
    "I download stanno usando tutte le connessioni consentite da questo protocollo, quindi il test non è stato eseguito. Riprova quando saranno finiti.",
  "diagnostics.speed.code.unavailable": "Questo test non è disponibile.",
  "diagnostics.speed.code.connect_failed": "Impossibile connettersi: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Non è stato possibile scaricare alcun articolo: {reason}.",
  "diagnostics.speed.code.fetch_failed":
    "Il recupero non è riuscito: {reason}.",
  "diagnostics.speed.code.http_status": "Il server ha risposto {status}.",
  "diagnostics.speed.code.empty": "Non è stato ricevuto nulla.",
  "diagnostics.speed.code.no_file":
    "La sorgente remota non contiene file da leggere.",
  "diagnostics.speed.code.failed": "Il test non è riuscito.",
  "diagnostics.speed.reason.timeout": "la connessione è scaduta",
  "diagnostics.speed.reason.dns_failed": "il nome host non è stato trovato",
  "diagnostics.speed.reason.connection_refused":
    "la connessione è stata rifiutata",
  "diagnostics.speed.reason.tls_failed": "la connessione sicura non è riuscita",
  "diagnostics.speed.reason.connection_lost": "la connessione è stata persa",
  "diagnostics.speed.reason.auth_failed": "l’accesso è stato rifiutato",
  "diagnostics.speed.reason.blocked_address":
    "gli indirizzi privati sono bloccati (vedi le impostazioni dei download web)",
  "diagnostics.speed.reason.articles_missing":
    "il server non ha più gli articoli",
  "diagnostics.speed.reason.failed": "si è verificato un errore",
} satisfies Record<keyof typeof health, string>;
