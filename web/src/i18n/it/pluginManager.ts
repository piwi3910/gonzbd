import type { pluginManager } from "../en/pluginManager.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itPluginManager = {
  "settings.panes.plugins": "Plugin",
  "settings.pluginMgr.what": "i plugin",
  "settings.pluginMgr.title": "Plugin",
  "settings.pluginMgr.sub":
    "Piccoli programmi che gonzbd richiama in punti fissi della vita di un job. Un plugin non fa nulla finché non viene attivato, e poi solo ciò che è stato approvato.",
  "settings.pluginMgr.install": "Installa plugin",
  "settings.pluginMgr.keys": "Chiavi attendibili",
  "settings.pluginMgr.rescan": "Riesamina la cartella",
  "settings.pluginMgr.empty":
    "Ancora nessun plugin. Installarne uno da un file, da un catalogo o dall’indirizzo di un plugin remoto.",
  "settings.pluginMgr.col.plugin": "Plugin",
  "settings.pluginMgr.col.kind": "Tipo",
  "settings.pluginMgr.col.state": "Stato",
  "settings.pluginMgr.col.source": "Origine",
  "settings.pluginMgr.col.on": "Attivo",
  "settings.pluginMgr.col.actions": "Azioni",
  "settings.pluginMgr.details.aria": "Dettagli di {name}",
  "settings.pluginMgr.enable.aria": "Attiva {name}",
  "settings.pluginMgr.failed": "Impossibile modificare {name}",
  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Remoto",
  "settings.pluginMgr.state.enabled": "In esecuzione",
  "settings.pluginMgr.state.disabled": "Off",
  "settings.pluginMgr.state.unusable": "Inutilizzabile",
  "settings.pluginMgr.state.switchedOff": "Disattivato",
  "settings.pluginMgr.state.needsApproval": "Richiede approvazione",
  "settings.pluginMgr.source.manual": "Aggiunto a mano",
  "settings.pluginMgr.source.file": "File",
  "settings.pluginMgr.source.catalogue": "Catalogo",
  "settings.pluginMgr.source.url": "Indirizzo",
  "settings.pluginMgr.sig.valid": "Firmato da {signer}",
  "settings.pluginMgr.sig.validAnon": "Firmato",
  "settings.pluginMgr.sig.unsigned": "Non firmato",
  "settings.pluginMgr.sig.unknown_key": "Chiave sconosciuta",
  "settings.pluginMgr.sig.manual": "Non verificato",
  "settings.pluginMgr.cap.events": "Ricevere eventi",
  "settings.pluginMgr.cap.events.hint":
    "Viene avvisato quando accadono gli hook a cui si è iscritto.",
  "settings.pluginMgr.cap.job.read": "Leggere i job",
  "settings.pluginMgr.cap.job.read.hint":
    "Vede nome, categoria, stato, priorità e dimensione di un job. Mai il suo NZB, la sua password o l’indirizzo completo da cui proviene: solo l’host da cui è stato scaricato e i meta tag dell’NZB, senza password, se li richiede.",
  "settings.pluginMgr.cap.job.write": "Modificare i job",
  "settings.pluginMgr.cap.job.write.hint":
    "Può rinominare un job, spostarlo in un’altra categoria, cambiarne la priorità, trattenerlo o farlo fallire.",
  "settings.pluginMgr.cap.http": "Raggiungere altri server",
  "settings.pluginMgr.cap.http.hint":
    "Effettua richieste web agli host elencati qui sotto, e solo a quelli. Può inviare loro il nome e la categoria di un job.",
  "settings.pluginMgr.cap.kv": "Conservare dati propri",
  "settings.pluginMgr.cap.kv.hint":
    "Un piccolo archivio proprio: al massimo 256 chiavi e 1 MiB.",
  "settings.pluginMgr.cap.files":
    "Elencare e rimuovere i file dell’output di un job",
  "settings.pluginMgr.cap.files.hint":
    "Poco prima che l’output di un job venga pubblicato, vede i file che contiene e può rimuoverne alcuni. Solo nella cartella di output di quel job, mai i file scaricati, e mai nulla al di fuori.",
  "settings.pluginMgr.cap.log": "Scrivere nel proprio log",
  "settings.pluginMgr.cap.log.hint":
    "Righe mostrate nella sua pagina, al massimo 200.",
  "settings.pluginMgr.detail.about": "Informazioni su {name}",
  "settings.pluginMgr.detail.asks": "Cosa può fare",
  "settings.pluginMgr.detail.source": "Da dove proviene",
  "settings.pluginMgr.detail.usage": "Uso delle risorse",
  "settings.pluginMgr.detail.log": "Log",
  "settings.pluginMgr.detail.noDescription": "Nessuna descrizione.",
  "settings.pluginMgr.detail.id": "ID",
  "settings.pluginMgr.detail.version": "Versione",
  "settings.pluginMgr.detail.kind": "Tipo",
  "settings.pluginMgr.detail.entry": "Gli eventi vanno a",
  "settings.pluginMgr.detail.limits": "Limiti per chiamata",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Ultima chiamata",
  "settings.pluginMgr.detail.never": "Mai",
  "settings.pluginMgr.detail.reason": "Perché è disattivato",
  "settings.pluginMgr.detail.error": "Perché non può essere usato",
  "settings.pluginMgr.detail.lastError": "Ultimo errore",
  "settings.pluginMgr.detail.key": "Credenziali",
  "settings.pluginMgr.detail.key.value": "Chiave {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "Ancora nessuna: vengono create quando viene attivato.",
  "settings.pluginMgr.detail.installedFrom":
    "Installato da {source}, versione {version}",
  "settings.pluginMgr.detail.signature": "Firma",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "Questo plugin è stato messo a mano nella cartella dei plugin. gonzbd non sa da dove provenga e non ne ha verificato la firma.",
  "settings.pluginMgr.detail.moreAsked":
    "I suoi file ora richiedono più di quanto approvato: {what}. Approvarlo quando si attiva il plugin.",
  "settings.pluginMgr.close": "Chiudi",
  "settings.pluginMgr.stats.calls": "Chiamate",
  "settings.pluginMgr.stats.failures": "Non riuscite",
  "settings.pluginMgr.stats.time": "Tempo impiegato",
  "settings.pluginMgr.stats.longest": "Chiamata più lunga",
  "settings.pluginMgr.stats.memory": "Memoria, massimo",
  "settings.pluginMgr.stats.memoryRemote":
    "Non misurata: gira in un processo a parte",
  "settings.pluginMgr.stats.storage": "Archiviazione",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} nel suo archivio, {files} nei file)",
  "settings.pluginMgr.stats.ms": "{n} ms",
  "settings.pluginMgr.log.refresh": "Aggiorna",
  "settings.pluginMgr.log.empty": "Ancora nulla registrato.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "plugin",
  "settings.pluginMgr.action.enable": "Attiva",
  "settings.pluginMgr.action.disable": "Disattiva",
  "settings.pluginMgr.action.update": "Aggiorna",
  "settings.pluginMgr.action.remove": "Rimuovi",
  "settings.pluginMgr.action.newKey": "Nuove credenziali",
  "settings.pluginMgr.enabled": "{name} è in esecuzione",
  "settings.pluginMgr.disabled": "{name} è disattivato",
  "settings.pluginMgr.removed": "{name} è stato rimosso",
  "settings.pluginMgr.installed": "{name} {version} è stato installato",
  "settings.pluginMgr.installedNotEnabled":
    "{name} è stato installato ma non è stato possibile attivarlo: {why}",
  "settings.pluginMgr.upToDate": "{name} è aggiornato",
  "settings.pluginMgr.updateFailed": "Impossibile aggiornare {name}",
  "settings.pluginMgr.remove.title": "Rimuovere {name}?",
  "settings.pluginMgr.remove.body":
    "Elimina i file del plugin e tutto ciò che gonzbd ha memorizzato per esso: dati, stato e credenziali. Non si può tornare indietro. I job non vengono toccati.",
  "settings.pluginMgr.remove.confirm": "Rimuovi plugin e dati",
  "settings.pluginMgr.install.title": "Installa un plugin",
  "settings.pluginMgr.install.sub":
    "Non è ancora installato nulla: prima si vede ciò che il plugin richiede.",
  "settings.pluginMgr.install.tab.file": "Da un file",
  "settings.pluginMgr.install.tab.catalogue": "Da un catalogo",
  "settings.pluginMgr.install.tab.url": "Plugin remoto",
  "settings.pluginMgr.install.file": "Pacchetto del plugin",
  "settings.pluginMgr.install.file.hint":
    "Un file .zip o .tar.gz di al massimo 32 MiB.",
  "settings.pluginMgr.install.sigFile": "File della firma (facoltativo)",
  "settings.pluginMgr.install.sigFile.hint":
    "Il file .sig del pacchetto, se l’autore lo ha fornito.",
  "settings.pluginMgr.install.chooseFile": "Scegliere prima un pacchetto.",
  "settings.pluginMgr.install.check": "Controlla il pacchetto",
  "settings.pluginMgr.install.checking": "Controllo…",
  "settings.pluginMgr.install.catalogueUrl": "Indirizzo del catalogo",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "L’indirizzo di un catalogo JSON di plugin.",
  "settings.pluginMgr.install.load": "Carica il catalogo",
  "settings.pluginMgr.install.catalogue.empty":
    "Il catalogo non elenca alcun plugin.",
  "settings.pluginMgr.install.catalogue.signed": "Firmato",
  "settings.pluginMgr.install.catalogue.unsigned": "Non firmato",
  "settings.pluginMgr.install.catalogue.installed": "Installato: {version}",
  "settings.pluginMgr.install.catalogue.update": "Aggiorna a {version}",
  "settings.pluginMgr.install.catalogue.pick": "Installa {version}",
  "settings.pluginMgr.install.catalogue.aria": "Plugin nel catalogo",
  "settings.pluginMgr.install.url": "Indirizzo del manifest",
  "settings.pluginMgr.install.url.hint":
    "Un plugin remoto gira su un’altra macchina; questo è l’indirizzo del suo gonzbd-plugin.json. Non può essere firmato.",
  "settings.pluginMgr.install.fetch": "Leggi il manifest",
  "settings.pluginMgr.install.needUrl": "Inserire prima un indirizzo.",
  "settings.pluginMgr.approve.title.install": "Installare {name} {version}?",
  "settings.pluginMgr.approve.title.update":
    "Aggiornare {name} da {from} a {version}?",
  "settings.pluginMgr.approve.title.enable": "Attivare {name}?",
  "settings.pluginMgr.approve.asks": "Richiede",
  "settings.pluginMgr.approve.new": "Nuovo",
  "settings.pluginMgr.approve.newIntro":
    "Questa versione richiede più di quanto approvato in precedenza: {what}.",
  "settings.pluginMgr.approve.nothing": "Non richiede alcuna funzionalità.",
  "settings.pluginMgr.approve.hosts": "Può raggiungere questi host",
  "settings.pluginMgr.approve.hooks": "Viene avvisato di",
  "settings.pluginMgr.approve.ui": "Aggiunge all’interfaccia",
  "settings.pluginMgr.approve.entry": "Gli eventi vengono inviati a {entry}.",
  "settings.pluginMgr.approve.check": "Approvo ciò che questo plugin richiede.",
  "settings.pluginMgr.approve.checkMore":
    "Approvo ciò che richiede questa versione, comprese le novità.",
  "settings.pluginMgr.approve.enableAfter": "Attivalo dopo l’installazione",
  "settings.pluginMgr.approve.confirmInstall": "Installa",
  "settings.pluginMgr.approve.confirmUpdate": "Aggiorna",
  "settings.pluginMgr.approve.confirmEnable": "Attiva",
  "settings.pluginMgr.approve.wasRunning":
    "È in esecuzione ora e conserva i suoi dati. Se la nuova versione non si avvia, viene rimessa la precedente.",
  "settings.pluginMgr.sigBox.valid":
    "La firma è valida: questo pacchetto è stato firmato da {signer} (chiave {id}) e non è stato modificato.",
  "settings.pluginMgr.sigBox.unsigned.title": "Questo pacchetto non è firmato",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd non può sapere chi lo ha creato né se è stato modificato lungo il percorso. Installarlo solo se ci si fida della sua provenienza.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Firmato con una chiave non attendibile",
  "settings.pluginMgr.sigBox.unknown":
    "Il pacchetto reca una firma della chiave {id}, che non è la chiave del produttore né una di quelle aggiunte. gonzbd non può verificarla. Aggiungere la chiave in Chiavi attendibili per verificarla la prossima volta.",
  "settings.pluginMgr.sigBox.accept":
    "Ho capito e voglio installarlo senza una firma verificata.",
  "settings.pluginMgr.sigBox.remote":
    "Un plugin remoto gira su un’altra macchina e non è firmato. Riceve gli eventi a cui lo si iscrive, e la chiave API che ottiene raggiunge solo ciò che le sue funzionalità consentono.",
  "settings.pluginMgr.creds.title": "Credenziali di {name}",
  "settings.pluginMgr.creds.body":
    "Copiarle ora: vengono mostrate una sola volta. Della chiave viene memorizzato solo un hash; il segreto di firma serve a verificare gli eventi che gonzbd invia.",
  "settings.pluginMgr.creds.key": "Chiave API",
  "settings.pluginMgr.creds.secret": "Segreto di firma",
  "settings.pluginMgr.keys.title": "Chiavi attendibili",
  "settings.pluginMgr.keys.sub":
    "Le firme dei plugin vengono verificate con queste chiavi pubbliche. La chiave del produttore fa parte di gonzbd; aggiungere la chiave di un autore di cui ci si fida per verificare anche i suoi plugin.",
  "settings.pluginMgr.keys.firstParty": "Produttore",
  "settings.pluginMgr.keys.id": "Chiave {id}",
  "settings.pluginMgr.keys.add": "Aggiungi una chiave",
  "settings.pluginMgr.keys.public": "Chiave pubblica",
  "settings.pluginMgr.keys.public.hint":
    "Il testo base64 della chiave pubblica da 32 byte, come stampato da `gonzbd plugin keygen`.",
  "settings.pluginMgr.keys.label": "Etichetta",
  "settings.pluginMgr.keys.label.placeholder": "A chi appartiene",
  "settings.pluginMgr.keys.added": "La chiave è stata aggiunta",
  "settings.pluginMgr.keys.removed": "La chiave è stata rimossa",
  "settings.pluginMgr.keys.remove.aria": "Smetti di fidarti di {label}",
  "settings.pluginMgr.keys.noLabel": "Chiave senza nome",
} satisfies Record<keyof typeof pluginManager, string>;
