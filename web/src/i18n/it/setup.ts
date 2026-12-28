import type { setup } from "../en/setup.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itSetup = {
  "setup.pill.account": "Account",
  "setup.pill.storage": "Archiviazione",
  "setup.pill.apps": "App",
  "setup.pill.done": "Fine",
  "setup.loadFailed": "Impossibile caricare la configurazione",
  "setup.continue": "Continua",
  "setup.skipForNow": "Salta per ora",
  "setup.server.import.title": "Si proviene da SABnzbd?",
  "setup.server.import.body":
    "Caricare sabnzbd.ini per importare ogni server con le sue credenziali. Prima di salvare qualsiasi cosa si vedrà un’anteprima.",
  "setup.server.import.upload": "Carica sabnzbd.ini",
  "setup.server.host": "Host",
  "setup.server.port": "Porta",
  "setup.server.username": "Nome utente",
  "setup.server.password": "Password",
  "setup.server.maxConns": "Connessioni massime",
  "setup.server.maxConns.hint":
    "Il limite del proprio abbonamento; l’ottimizzatore trova il numero migliore",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Convalida il certificato",
  "setup.server.added": "Un server è stato aggiunto e provato",
  "setup.server.addedHint":
    "Altri server, server di riserva e account a blocchi si possono aggiungere nella schermata Server.",
  "setup.server.testing": "Prova in corso…",
  "setup.server.testContinue": "Prova e continua",
  "setup.storage.categoryNameRequired": "Dare un nome alla categoria.",
  "setup.storage.incomplete": "Cartella dei file incompleti",
  "setup.storage.complete": "Cartella dei file completati",
  "setup.storage.lead":
    "Gonzo controlla di poter scrivere in entrambe le cartelle e quanto spazio hanno. Il controllo non crea né scrive nulla.",
  "setup.storage.checkFailed": "Impossibile controllare le cartelle",
  "setup.storage.categories": "Categorie",
  "setup.storage.categoriesLead":
    "Una categoria archivia i download terminati nella propria cartella. L’app che aggiunge i download ne invia una propria, quindi aggiungere quelle che si usano, ad esempio tv e movies.",
  "setup.storage.noCategory": "Ancora nessuna categoria.",
  "setup.storage.category": "Categoria",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Cartella",
  "setup.apps.lead":
    "Altri strumenti raggiungono Gonzo tramite la sua API. Nello strumento, aggiungere un client di download con i valori seguenti. Questa pagina rileva da sola la prima chiamata.",
  "setup.apps.hostPort": "Host e porta",
  "setup.apps.apiKey": "Chiave API",
  "setup.apps.showKey": "Mostra la chiave API",
  "setup.apps.connected": "Un client è connesso",
  "setup.apps.connectedBody":
    "{client} ha chiamato l’API con la chiave API completa.",
  "setup.apps.waiting":
    "In attesa della prima chiamata all’API. Questa pagina se ne accorge da sola.",
  "setup.done.ready":
    "Tutto pronto per scaricare. Tutto ciò che è qui si può cambiare in seguito in Impostazioni.",
  "setup.done.readyNamed":
    "{username}, tutto pronto per scaricare. Tutto ciò che è qui si può cambiare in seguito in Impostazioni.",
  "setup.done.stepDone": "Fatto",
  "setup.done.stepSkipped": "Saltato",
  "setup.done.stepNotDone": "Non fatto",
  "setup.done.open": "Apri la dashboard",
  "setup.account.exists": "L’account amministratore esiste",
  "setup.account.signedInAs": "Si è effettuato l’accesso come {username}.",
  "setup.account.body": "Le chiavi si gestiscono in Impostazioni, Utenti.",
  "setup.title.account": "Il proprio account amministratore",
  "setup.title.server": "Aggiungi il primo server Usenet",
  "setup.title.storage": "Controlla le cartelle e aggiungi le categorie",
  "setup.title.apps": "Collega un’app",
  "setup.title.done": "È tutto pronto",
  "setup.main.free": "{size} liberi",
  "setup.main.firstRun": "Primo avvio",
  "setup.main.heading": "Configura Gonzo in circa due minuti",
  "setup.main.intro":
    "Scegliere i protocolli che si useranno e Gonzo guida in ciascuno. Portando una configurazione SABnzbd, server, chiavi, categorie e percorsi si compilano da soli. Code e cronologia non vengono importate.",
  "setup.main.stateFolder": "Cartella di stato",
  "setup.main.step": "Passo {step} di {total}",
  "setup.main.skipSetup": "Salta la configurazione",
  "setup.main.loading": "Caricamento della configurazione…",
  "setup.pill.protocols": "Protocolli",
  "setup.apps.sab.title": "API SABnzbd",
  "setup.apps.sab.lead":
    "Per i download Usenet. Scegliere SABnzbd come tipo di client di download e usare la propria chiave API completa (si trova nel pannello Accesso API delle Impostazioni).",
  "setup.apps.copy": "Copia {what}",
  "setup.apps.copied": "Copiato",
  "setup.apps.copyFailed": "Impossibile copiare",
  "setup.apps.qbit.title": "API qBittorrent",
  "setup.apps.qbit.lead":
    "Per i torrent. Nell'altro strumento scegliere qBittorrent come tipo di client di download e inserire questi valori.",
  "setup.apps.qbit.off": "L'API compatibile con qBittorrent è disattivata.",
  "setup.apps.qbit.open": "Attivarla in Integrazioni",
  "setup.apps.qbit.password":
    "Password: una chiave API (principale o per app) oppure la password impostata in Integrazioni. Con una chiave il nome utente viene ignorato.",
  "setup.title.protocols": "Scegliere cosa scaricare",
  "setup.title.torrent": "Configurare BitTorrent",
  "setup.title.debrid": "Aggiungere un account debrid",
  "setup.title.remote": "Aggiungere una fonte remota",
  "setup.title.web": "Configurare i siti web",
  "setup.protocols.lead":
    "Scegliere ogni protocollo che si userà. Ognuno ha un passaggio proprio e gli altri non intralciano. Se ne potrà configurare un altro in seguito dalla sua pagina.",
  "setup.protocols.legend": "Protocolli",
  "setup.protocols.none":
    "Scegliere almeno un protocollo oppure saltare questo passaggio.",
  "setup.protocols.hint.nzb":
    "File NZB, scaricati dal proprio provider Usenet.",
  "setup.protocols.hint.torrent":
    "File torrent e link magnet, con VPN o proxy facoltativi.",
  "setup.protocols.hint.debrid":
    "Un servizio debrid recupera per voi torrent e link degli host.",
  "setup.protocols.hint.remote": "File su server FTP, SFTP, WebDAV o S3.",
  "setup.protocols.hint.http": "Link a file sul web.",
  "setup.protocol.ready": "Questo passaggio è completato",
  "setup.protocol.lead.torrent":
    "Scegliere da dove esce il traffico dei torrent. Diretto mostra il proprio indirizzo ai peer; un'interfaccia VPN o un proxy SOCKS5 lo nasconde. Indicizzatori e seeding sono nella pagina BitTorrent. Continua mantiene quanto mostrato qui.",
  "setup.protocol.lead.debrid":
    "Aggiungere il token API di un servizio debrid. Viene salvato come segreto e si può provare prima di continuare.",
  "setup.protocol.lead.remote":
    "Aggiungere una posizione FTP, SFTP, WebDAV o S3. Gonzo ne elenca i file e li scarica.",
  "setup.protocol.lead.web":
    "I file web si scaricano senza configurazione. Aggiungere un sito solo se richiede un cookie di accesso o un'intestazione, oppure continuare.",
} satisfies Record<keyof typeof setup, string>;
