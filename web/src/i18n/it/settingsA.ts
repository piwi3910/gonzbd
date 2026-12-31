import type { settingsA } from "../en/settingsA.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itSettingsA = {
  "settings.general.title": "Generali",
  "settings.general.description":
    "Come questa installazione si chiama e come legge l’ora",
  "settings.general.what": "le impostazioni generali",
  "settings.general.save": "Salva le impostazioni generali",
  "settings.general.saved": "Impostazioni generali salvate",
  "settings.general.baseUrlRestart":
    "L’URL di base si applica dopo il riavvio di Gonzo",
  "settings.general.restartTitle":
    "Riavviare Gonzo per applicare l’URL di base",
  "settings.general.restartBody":
    "Gonzo è servito ora sotto {running}; l’URL di base salvato è {saved}.",
  "settings.general.instanceName": "Nome dell’istanza",
  "settings.general.instanceName.hint":
    "Mostrato nel titolo della scheda del browser",
  "settings.general.timeZone": "Fuso orario",
  "settings.general.timeZone.hint":
    "Il fuso orario del Pianificatore: lo usano anche le regole di pianificazione, le vacanze e il backup notturno. Si applica subito",
  "settings.general.timeZone.now": "Ora attuale nel fuso orario",
  "settings.general.useHost": "Usa il fuso orario dell’host del container",
  "settings.general.useHost.hint":
    "Segue il fuso dell’host o del container (la variabile TZ, altrimenti /etc/localtime) invece di sceglierne uno. Ora è {zone}",
  "settings.general.startPaused": "Avvia i nuovi download in pausa",
  "settings.general.startPaused.hint":
    "I download aggiunti dall'app web, dall'estensione del browser o dall'API nativa restano in coda finché non li riprendi, a meno che la richiesta non indichi altro. I download aggiunti tramite le API compatibili con SABnzbd e qBittorrent, i feed RSS e la cartella monitorata partono comunque subito",
  "settings.general.allowUnsignedPlugins": "Consenti plugin non firmati",
  "settings.general.allowUnsignedPlugins.hint":
    "Disattivato: un plugin può essere installato o aggiornato solo da un pacchetto firmato con una chiave attendibile. I plugin già installati continuano a funzionare",
  "settings.general.baseUrl": "URL di base",
  "settings.general.baseUrl.provisioned":
    "Impostato con GONZO_BASE_URL o con il file di configurazione; modificarlo lì",
  "settings.general.baseUrl.hint":
    "Il percorso sotto cui è servito Gonzo, ad esempio /gonzo. Se vuoto, è servito alla radice. Si applica dopo un riavvio",
  "settings.general.speedUnits": "Unità di velocità",
  "settings.general.speedUnits.hint":
    "Ogni velocità è mostrata e digitata in byte (KiB/s, MiB/s, GiB/s) o in bit (Kbit/s, Mbit/s, Gbit/s), a seconda di come è venduta la linea. 1 Mbit/s equivale a 1.000.000 di bit al secondo. Scelta personale, salvata appena la si seleziona",
  "settings.general.speedUnits.bytes": "Byte (MiB/s)",
  "settings.general.speedUnits.bits": "Bit (Mbit/s)",
  "settings.general.speedUnits.saved": "Unità di velocità salvate",
  "settings.general.language": "Lingua",
  "settings.general.language.hint":
    "La lingua dell’interfaccia. Automatica segue il browser. Scelta personale, salvata appena la si seleziona. I messaggi scritti dal server, come il motivo dettagliato di un job non riuscito, restano in inglese",
  "settings.general.language.auto": "Automatica (browser)",
  "settings.general.language.saved": "Lingua salvata",
  "settings.panes.general": "Generali",
  "settings.panes.downloads": "Download",
  "settings.panes.storage": "Archiviazione e categorie",
  "settings.panes.pp": "Post-elaborazione",
  "settings.panes.integrations": "Accesso API",
  "settings.panes.notifications": "Notifiche",
  "settings.panes.webhooks": "Integrazioni di terze parti",
  "settings.panes.app": "App per telefono e desktop",
  "settings.panes.metrics": "Metriche",
  "settings.panes.watch": "Cartella monitorata",
  "settings.panes.rss": "Feed RSS",
  "settings.panes.users": "Utenti",
  "settings.panes.network": "Rete e proxy",
  "settings.panes.backup": "Backup e importazione",
  "settings.panes.appearance": "Aspetto",
  "settings.panes.about": "Informazioni e aggiornamenti",
  "settings.panes.settings": "Impostazioni",
  "settings.panes.group.core": "Base",
  "settings.panes.group.connect": "Connessioni",
  "settings.panes.group.security": "Sicurezza",
  "settings.panes.group.system": "Sistema",
  "settings.common.loadingWhat": "Caricamento di {what}",
  "settings.common.couldNotLoad": "Impossibile caricare {what}",
  "settings.common.notAvailableYet": "{title} non è ancora disponibile",
  "settings.aboutPane.checkOff": "Il controllo è disattivato",
  "settings.aboutPane.notChecked": "Non ancora controllato",
  "settings.aboutPane.firstCheck": "Il primo controllo parte a breve",
  "settings.aboutPane.available": "La versione {latest} è disponibile",
  "settings.aboutPane.upToDate": "Si è aggiornati ({version})",
  "settings.aboutPane.noInfo": "Ancora nessuna informazione sulle release",
  "settings.aboutPane.releaseNotes": "Note di rilascio",
  "settings.aboutPane.lastChecked": "Ultimo controllo {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Ultimo controllo {when}; il server delle release non è raggiungibile",
  "settings.aboutPane.what": "i dettagli della versione",
  "settings.aboutPane.checkOn": "Controllo degli aggiornamenti attivato",
  "settings.aboutPane.checkTurnedOff":
    "Controllo degli aggiornamenti disattivato",
  "settings.aboutPane.alertTitle": "Gonzo {latest} è disponibile",
  "settings.aboutPane.alertBody": "È in esecuzione la {version}.",
  "settings.aboutPane.backUpNow": "Esegui backup ora",
  "settings.aboutPane.backUpPassphrase": "Backup con passphrase",
  "settings.aboutPane.installsNothing":
    "Gonzo non installa nulla da solo. Esegui prima un backup, poi ridistribuisci tu la nuova immagine.",
  "settings.aboutPane.version.title": "Versione",
  "settings.aboutPane.version.description": "La build in esecuzione ora",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Data della build",
  "settings.aboutPane.goVersion": "Versione di Go",
  "settings.aboutPane.platform": "Piattaforma",
  "settings.aboutPane.data.title": "Crediti dei dati",
  "settings.aboutPane.data.description":
    "Dati forniti con Gonzo, con l'attribuzione richiesta dalla loro licenza.",
  "settings.aboutPane.geoCredit": "Geolocalizzazione IP di {source}",
  "settings.aboutPane.geo": "IP verso paese",
  "settings.aboutPane.geo.hint":
    "Colloca i peer torrent in un paese senza interrogare un servizio esterno. Licenza CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Database di {month}",
  "settings.aboutPane.geoMissing": "Non presente in questa build",
  "settings.aboutPane.updates.title": "Aggiornamenti",
  "settings.aboutPane.updates.description":
    "Scoprire quando viene pubblicata una nuova release",
  "settings.aboutPane.check": "Controlla le nuove release",
  "settings.aboutPane.check.hint":
    "Disattivato per impostazione predefinita. Se attivo, Gonzo interroga le release GitHub del progetto una volta al giorno, tramite il proxy in uscita se impostato. La richiesta contiene solo gonzo/<version>; nulla su di voi o su questa installazione. Attivare l’evento Aggiornamento disponibile in Notifiche per essere avvisati",
  "settings.aboutPane.latest": "Ultima release",
  "settings.appearancePane.theme.system": "Sistema",
  "settings.appearancePane.theme.light": "Chiaro",
  "settings.appearancePane.theme.dark": "Scuro",
  "settings.appearancePane.density.comfortable": "Comoda",
  "settings.appearancePane.density.compact": "Compatta",
  "settings.appearancePane.saved": "Aspetto salvato",
  "settings.appearancePane.title": "Aspetto",
  "settings.appearancePane.description":
    "Come appare Gonzo. Ogni utente mantiene il proprio",
  "settings.appearancePane.save": "Salva l’aspetto",
  "settings.appearancePane.footerNote": "Salvato con il proprio account",
  "settings.appearancePane.theme": "Tema",
  "settings.appearancePane.theme.hint":
    "Sistema segue l’impostazione chiaro o scuro di questo dispositivo",
  "settings.appearancePane.density": "Densità",
  "settings.appearancePane.density.hint":
    "Compatta mostra più righe in una schermata",
  "settings.appearancePane.showResources":
    "Mostra CPU e memoria nella barra superiore",
  "settings.appearancePane.showResources.hint":
    "Accanto alla velocità di download, sugli schermi larghi; apre Diagnostica",
  "settings.appearancePane.showTorrentFiles":
    "Scegli i file quando aggiungi un torrent",
  "settings.appearancePane.showTorrentFiles.hint":
    "La finestra Aggiungi download mostra i file di un torrent, o di un link magnet appena arrivano i suoi metadati. Disattivato, vengono aggiunti tutti i file, tranne quelli esclusi dalle regole sulle estensioni indesiderate, come fa un'aggiunta tramite l'API.",
  "settings.appSection.qrTooLong":
    "L’indirizzo è troppo lungo per un codice QR.",
  "settings.appSection.loadFailed": "Impossibile caricare le impostazioni push",
  "settings.appSection.pushOn": "Il push è attivo per questo dispositivo",
  "settings.appSection.pushOnBody": "{device} riceverà le notifiche.",
  "settings.appSection.pushOff": "Il push è disattivato per questo dispositivo",
  "settings.appSection.turnOnFailed": "Impossibile attivare il push",
  "settings.appSection.turnOffFailed": "Impossibile disattivare il push",
  "settings.appSection.testSent":
    "Prova inviata a {count, plural, one {# dispositivo} other {# dispositivi}}",
  "settings.appSection.testPartial":
    "La prova ha raggiunto {sent} dispositivi su {total}",
  "settings.appSection.testPartialBody":
    "Un dispositivo che resta irraggiungibile viene rimosso quando il suo servizio push segnala che è scaduto.",
  "settings.appSection.testFailed": "Il push di prova non è riuscito",
  "settings.appSection.removed": "{device} rimosso",
  "settings.appSection.removeFailed": "Impossibile rimuovere {device}",
  "settings.appSection.quietSaved": "Ore di silenzio salvate",
  "settings.appSection.quietOff": "Ore di silenzio disattivate",
  "settings.appSection.noDevice":
    "Nessun dispositivo è iscritto. Attivarlo per ricevere qui le notifiche.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# dispositivo iscritto} other {# dispositivi iscritti}} · {names}",
  "settings.appSection.title": "App per telefono e desktop",
  "settings.appSection.description":
    "Installare Gonzo dal browser; senza app store",
  "settings.appSection.install": "Installa come app",
  "settings.appSection.install.hint":
    "Aprire questa pagina sul telefono e scegliere Aggiungi alla schermata Home",
  "settings.appSection.showQr": "Mostra il codice QR",
  "settings.appSection.push": "Notifiche push",
  "settings.appSection.sendTest": "Invia prova",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Ore di silenzio",
  "settings.appSection.quiet.hint":
    "Nessun push tra questi orari, tranne per gli errori",
  "settings.appSection.thisDevice": "{device} (questo dispositivo)",
  "settings.appSection.lastPush": "ultimo push {time}",
  "settings.appSection.lastPushFailed": "ultimo push non riuscito: {error}",
  "settings.appSection.noAnswer": "nessuna risposta",
  "settings.appSection.noPushYet": "nessun push ancora inviato",
  "settings.appSection.removeDevice": "Rimuovi {device}",
  "settings.appSection.qr.description":
    "Inquadrarlo con la fotocamera del telefono, poi scegliere Aggiungi alla schermata Home.",
  "settings.appSection.qr.aria": "Codice QR per {address}",
  "settings.appSection.notHttps":
    "Questo indirizzo non è HTTPS, quindi un telefono lo installa come segnalibro e non può ricevere push. Aprire Gonzo tramite HTTPS per l’app completa.",
  "settings.backupKeyCard.copied": "Chiave di backup copiata",
  "settings.backupKeyCard.couldNotCopy": "Impossibile copiare",
  "settings.backupKeyCard.couldNotShow":
    "Impossibile mostrare la chiave di backup",
  "settings.backupKeyCard.copyByHand":
    "Selezionare la chiave e copiarla a mano.",
  "settings.backupKeyCard.title": "Chiave di backup",
  "settings.backupKeyCard.keyId": "ID chiave {id}",
  "settings.backupKeyCard.download": "Scarica",
  "settings.backupKeyCard.keepCopy": "Conservare una copia altrove",
  "settings.backupKeyCard.keepCopy.body":
    "Conservare questa chiave fuori da questo server, ad esempio in un gestore di password. I backup cifrati con essa non possono essere ripristinati su un’altra macchina, né dopo la perdita della cartella di stato, senza di essa.",
  "settings.backupKeyCard.sub":
    "Ogni backup contiene i segreti, cifrati con la chiave di backup di questa istanza",
  "settings.backupKeyCard.showButton": "Mostra la chiave di backup",
  "settings.backupKeyCard.keyIdNote": "ID chiave",
  "settings.backupKeyCard.note":
    "Conservare una copia della chiave altrove rispetto a questo server. Senza di essa, i segreti di un backup non possono essere ripristinati su un’altra macchina, né dopo la perdita della cartella di stato. Un backup cifrato con una passphrase richiede invece quella passphrase.",
  "settings.backup.kind.manual": "Manuale",
  "settings.backup.kind.nightly": "Notturno",
  "settings.backup.kind.before_upgrade": "Prima dell’aggiornamento",
  "settings.backup.kind.before_import": "Prima dell’importazione",
  "settings.backup.kind.before_restore": "Prima del ripristino",
  "settings.backup.today": "Oggi {time}",
  "settings.backup.yesterday": "Ieri {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} e altri {count}",
  "settings.backup.cmp.counts": "{backup} nel backup · {now} ora",
  "settings.backup.cmp.wouldBeRemoved": "{names} verrebbero rimossi",
  "settings.backup.cmp.wouldComeBack": "{names} tornerebbero",
  "settings.backup.cmp.keysChanged":
    "{backup} nel backup · {now} ora: {changed} cambierebbero",
  "settings.backup.cmp.catsChanged":
    "{backup} nel backup · {now} ora, {changed} modificati",
  "settings.backup.cmp.history": "{backup} righe nel backup · {now} ora",
  "settings.backup.cmp.servers": "Server",
  "settings.backup.cmp.categories": "Categorie",
  "settings.backup.cmp.apiKeys": "Chiavi API",
  "settings.backup.cmp.historyLabel": "Cronologia",
  "settings.backupPane.step.check": "Controlla il file",
  "settings.backupPane.step.compare": "Confronta",
  "settings.backupPane.step.restore": "Ripristina",
  "settings.backupPane.step.recheck": "Ricontrolla la coda",
  "settings.backupPane.passphrase.tooShort": "Usare almeno {min} caratteri.",
  "settings.backupPane.passphrase.mismatch":
    "Le due passphrase non coincidono.",
  "settings.backupPane.passphrase.title": "Cifra con una passphrase",
  "settings.backupPane.passphrase.confirm": "Esegui il backup con passphrase",
  "settings.backupPane.passphrase.note":
    "Le password dei server e le chiavi API di questo backup sono cifrate con una chiave derivata da questa passphrase, al posto della chiave di backup di questa istanza, così il backup può essere ripristinato su un’altra macchina. Gonzo non la memorizza: senza di essa quei segreti non possono essere recuperati. Tutto il resto del backup non è cifrato.",
  "settings.backupPane.passphrase": "Passphrase",
  "settings.backupPane.passphrase.repeat": "Ripetere la passphrase",
  "settings.backupPane.made": "Backup eseguito",
  "settings.backupPane.madeSealed":
    "{name} (segreti cifrati con la passphrase)",
  "settings.backupPane.failed": "Il backup non è riuscito",
  "settings.backupPane.couldNotDownload": "Impossibile scaricare",
  "settings.backupPane.deleted": "Backup eliminato",
  "settings.backupPane.couldNotDelete": "Impossibile eliminare",
  "settings.backupPane.restored": "Backup ripristinato",
  "settings.backupPane.title": "Backup",
  "settings.backupPane.sub":
    "Impostazioni, server, chiavi, categorie, pianificazioni e cronologia, con i segreti cifrati dalla chiave di backup di questa istanza. Mai i download stessi.",
  "settings.backupPane.sealInstead": "Cifra invece con una passphrase",
  "settings.backupPane.backUpNow": "Esegui il backup ora",
  "settings.backupPane.what": "i backup",
  "settings.backupPane.empty":
    "Ancora nessun backup. Esegui il backup ora crea il primo.",
  "settings.backupPane.newestFirst": "Backup, dal più recente",
  "settings.backupPane.col.file": "File",
  "settings.backupPane.col.made": "Eseguito",
  "settings.backupPane.col.size": "Dimensione",
  "settings.backupPane.col.kind": "Tipo",
  "settings.backupPane.col.actions": "Azioni",
  "settings.backupPane.downloadFile": "Scarica {name}",
  "settings.backupPane.restoreFile": "Ripristina {name}",
  "settings.backupPane.deleteFile": "Elimina {name}",
  "settings.backupPane.restoreTitle": "Ripristinare {name}?",
  "settings.backupPane.restoreMeta": "Eseguito {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Ripristina",
  "settings.backupPane.checking": "Controllo del file…",
  "settings.backupPane.cannotRestore":
    "Questo backup non può essere ripristinato",
  "settings.backupPane.pauseTitle":
    "I download si fermano durante il ripristino",
  "settings.backupPane.pauseBody":
    "Circa {seconds} secondi. I job ora in coda vengono mantenuti e ricontrollati in seguito; i file su disco non vengono toccati. Prima viene eseguito un backup dello stato attuale.",
  "settings.backupPane.plainTitle": "Questo backup contiene segreti",
  "settings.backupPane.plainBody":
    "Le password dei server e le chiavi API sono nel file come testo semplice, non cifrate. È stato creato da una versione precedente di Gonzo. Il ripristino sostituisce quelle in uso ora.",
  "settings.backupPane.secretsBackTitle": "Tornano anche i segreti",
  "settings.backupPane.secretsBackBody":
    "Sono cifrati con la chiave di backup di questa istanza, quindi le password dei server e le chiavi API vengono ripristinate senza chiedere nulla.",
  "settings.backupPane.keyForSecrets": "Chiave di backup per i segreti",
  "settings.backupPane.keyForSecrets.placeholder":
    "Incollare la chiave di backup, oppure lasciare vuoto per ripristinare tutto tranne i segreti",
  "settings.backupPane.passForSecrets": "Passphrase per i segreti",
  "settings.backupPane.passForSecrets.placeholder":
    "Lasciare vuoto per ripristinare tutto tranne i segreti",
  "settings.backupPane.restoring":
    "Ripristino in corso. I download restano in pausa fino al termine.",
  "settings.backupPane.doneTitle": "Ripristinato",
  "settings.backupPane.doneBody":
    "Un backup dello stato precedente è {previous}. {count, plural, one {# job in coda è stato ricontrollato} other {# job in coda sono stati ricontrollati}}{pause, select, paused {; i download restano in pausa com’erano.} resumed {; i download sono ripresi.} other {.}}{secrets, select, restored { Le password dei server e le chiavi API sono state ripristinate dal backup.} kept { Le password dei server e le chiavi API in uso prima sono state mantenute.} other {}}",
  "settings.backupPane.keptWord": "mantenuto",
  "settings.backupPane.deleteTitle": "Eliminare {name}?",
  "settings.backupPane.deleteButton": "Elimina il backup",
  "settings.backupPane.deleteBody":
    "L’archivio viene rimosso da questo server. I file scaricati non sono interessati.",
  "settings.backupPane.auto.what": "le impostazioni dei backup automatici",
  "settings.backupPane.auto.timeError":
    "Usare il formato 24 ore HH:MM, ad esempio 12:00.",
  "settings.backupPane.auto.daysError":
    "Inserire un numero intero di giorni, 1 o più.",
  "settings.backupPane.auto.folderError":
    "Usare un percorso assoluto, che inizia con /.",
  "settings.backupPane.auto.saved": "Backup automatici salvati",
  "settings.backupPane.auto.title": "Backup automatici",
  "settings.backupPane.auto.saveAria": "Salva i backup automatici",
  "settings.backupPane.auto.nightly": "Ogni notte alle",
  "settings.backupPane.auto.nightly.hint":
    "Lasciare vuoto per nessun backup notturno. Eseguito anche prima di ogni importazione e ripristino",
  "settings.backupPane.auto.timeAria": "Ora del backup",
  "settings.backupPane.auto.keep": "Conserva per",
  "settings.backupPane.auto.keep.hint":
    "Giorni di conservazione di un backup notturno; i backup manuali restano finché non vengono eliminati",
  "settings.backupPane.auto.daysAria": "Giorni di conservazione",
  "settings.backupPane.auto.folder": "Cartella",
  "settings.backupPane.auto.folder.hint":
    "Sul volume di stato, a meno di sceglierne un altro",
  "settings.backupPane.auto.folderAria": "Cartella dei backup",
  "settings.backupPane.import.none": "Ancora nessuna importazione.",
  "settings.backupPane.import.rolledBack": "annullata",
  "settings.backupPane.import.rollbackKept": "copia di ripristino conservata",
  "settings.backupPane.import.noRollback": "non può più essere annullata",
  "settings.backupPane.import.last":
    "Ultima importazione {when} · {servers} server, {keys} chiavi, {categories} categorie · {state}",
  "settings.backupPane.import.loadFailed":
    "Impossibile caricare l’ultima importazione.",
  "settings.backupPane.import.title": "Importa da SABnzbd",
  "settings.backupPane.import.sub":
    "Server, chiavi, categorie e percorsi; mai la coda o la cronologia",
  "settings.backupPane.import.open": "Apri l’importazione",
  "settings.categoriesCard.noCap": "Nessun tetto",
  "settings.categoriesCard.custom": "Personalizzato…",
  "settings.categoriesCard.aliases.tooMany":
    "Una categoria accetta al massimo 50 alias.",
  "settings.categoriesCard.aliases.tooLong":
    "“{alias}…” supera i 100 caratteri.",
  "settings.categoriesCard.aliases.twice": "“{alias}” è elencato due volte.",
  "settings.categoriesCard.couldNotReorder": "Impossibile riordinare",
  "settings.categoriesCard.nameRequired":
    "Inserire un nome per la categoria, come tv o movies.",
  "settings.categoriesCard.nameExists":
    "Esiste già una categoria con questo nome. Modificarla dall’elenco.",
  "settings.categoriesCard.capError":
    "Inserire una velocità in {unit}, ad esempio {example}.",
  "settings.categoriesCard.saved": "Categoria {name} salvata",
  "settings.categoriesCard.deleted": "Categoria {name} eliminata",
  "settings.categoriesCard.moved":
    "{count, plural, one {# job spostato} other {# job spostati}} in {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# job spostato} other {# job spostati}} nella categoria predefinita.",
  "settings.categoriesCard.couldNotDelete": "Impossibile eliminare {name}",
  "settings.categoriesCard.what": "le categorie",
  "settings.categoriesCard.title": "Categorie",
  "settings.categoriesCard.sub":
    "L’ordine stabilisce la precedenza quando un job ne corrisponde a più; trascinare per riordinare. Le app che usano l’API scelgono una categoria per nome.",
  "settings.categoriesCard.add": "Aggiungi categoria",
  "settings.categoriesCard.byPrecedence": "Categorie in ordine di precedenza",
  "settings.categoriesCard.col.order": "Ordine",
  "settings.categoriesCard.col.category": "Categoria",
  "settings.categoriesCard.col.folder": "Cartella",
  "settings.categoriesCard.col.priority": "Priorità",
  "settings.categoriesCard.col.pp": "Post-elaborazione",
  "settings.categoriesCard.col.cap": "Tetto di velocità",
  "settings.categoriesCard.col.unpack": "Estrazione",
  "settings.categoriesCard.col.actions": "Azioni",
  "settings.categoriesCard.defaultChip": "* predefinita",
  "settings.categoriesCard.completeFolder": "(cartella dei completati)",
  "settings.categoriesCard.directUnpack": "Estrazione diretta",
  "settings.categoriesCard.editCategory": "Modifica la categoria {name}",
  "settings.categoriesCard.deleteCategory": "Elimina la categoria {name}",
  "settings.categoriesCard.newCategory": "Nuova categoria",
  "settings.categoriesCard.editTitle": "Modifica categoria · {name}",
  "settings.categoriesCard.defaultWord": "predefinita",
  "settings.categoriesCard.editor.description":
    "Si applica ai nuovi job; i job in corso mantengono le loro impostazioni",
  "settings.categoriesCard.moveUp": "Sposta su",
  "settings.categoriesCard.moveDown": "Sposta giù",
  "settings.categoriesCard.saveAria": "Salva la categoria",
  "settings.categoriesCard.name": "Nome",
  "settings.categoriesCard.name.defaultHint":
    "La categoria predefinita non può essere rinominata né eliminata",
  "settings.categoriesCard.name.hint":
    "Una categoria non può essere rinominata; eliminarla e aggiungerne una nuova",
  "settings.categoriesCard.outputFolder": "Cartella di output",
  "settings.categoriesCard.outputFolder.hint":
    "All’interno della cartella dei completati",
  "settings.categoriesCard.defaultPriority": "Priorità predefinita",
  "settings.categoriesCard.capLabel": "Tetto di velocità per questa categoria",
  "settings.categoriesCard.capHint": "Il limite globale continua ad applicarsi",
  "settings.categoriesCard.customCap":
    "Tetto di velocità personalizzato ({unit})",
  "settings.categoriesCard.pp": "Post-elaborazione",
  "settings.categoriesCard.encrypted": "Archivi cifrati",
  "settings.categoriesCard.duplicates": "Duplicati",
  "settings.categoriesCard.followDefault": "Segui il predefinito ({value})",
  "settings.categoriesCard.debrid": "Invia i torrent a debrid",
  "settings.categoriesCard.debrid.none": "Non usare debrid",
  "settings.categoriesCard.debrid.hint":
    "I torrent e i link magnet di questa categoria vanno a questo account debrid invece di essere rifiutati.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Invia l'NZB e il suo nome a TorBox, che lo scarica e rende disponibili i file via HTTPS. Il ripiego lo fa solo quando i tuoi server non riescono a completare il lavoro, o non ne è configurato nessuno.",
  "settings.categoriesCard.torbox.off": "Disattivato",
  "settings.categoriesCard.torbox.fallback": "Ripiego",
  "settings.categoriesCard.torbox.always": "Sempre",
  "settings.categoriesCard.torboxAccount": "Account TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automatico",
  "settings.categoriesCard.debridUncached": "Se non è in cache",
  "settings.categoriesCard.debridUncached.hint":
    "Cosa succede a un torrent di questa categoria quando il servizio debrid non lo ha in cache.",
  "settings.categoriesCard.debridUnknown": "Se il servizio non sa dirlo",
  "settings.categoriesCard.debridUnknown.hint":
    "Lo stesso quando il servizio non ha un controllo della cache (Real-Debrid, AllDebrid), il controllo fallisce o il torrent non ha un hash informativo. Non trattiene mai il download.",
  "settings.categoriesCard.debridPolicy.debrid": "Invia comunque a debrid",
  "settings.categoriesCard.debridPolicy.torrent":
    "Scarica con il client BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Rifiuta",
  "settings.categoriesCard.debridPolicy.asUncached": "Tratta come non in cache",
  "settings.categoriesCard.debridPolicy.custom":
    "Ordine personalizzato (impostato tramite l'API)",
  "settings.categoriesCard.matchNames": "Nomi corrispondenti",
  "settings.categoriesCard.matchNames.hint":
    "Usati quando un job arriva senza categoria",
  "settings.categoriesCard.aliasesLabel": "Alias",
  "settings.categoriesCard.aliases.hint":
    "Altri nomi per questa categoria, come la categoria o il numero di un indexer. Usare * per qualsiasi testo e ? per un carattere; maiuscole e minuscole sono ignorate. Vince il nome esatto della categoria, poi la prima categoria dell’elenco con un alias corrispondente.",
  "settings.categoriesCard.direct": "Estrazione diretta",
  "settings.categoriesCard.direct.hint":
    "Estrae gli archivi mentre il resto viene scaricato; finisce prima sui job grandi, ma usa più I/O del disco",
  "settings.categoriesCard.direct.followHint":
    "Segue il predefinito del pannello Post-elaborazione. Estrae gli archivi mentre il resto viene scaricato; finisce prima sui job grandi, ma usa più I/O del disco",
  "settings.categoriesCard.deobfuscate": "Rinomina i file offuscati",
  "settings.categoriesCard.deobfuscate.hint":
    "Ripristina i nomi reali dalle intestazioni degli archivi, dall’oggetto dell’NZB e dal tipo di file",
  "settings.categoriesCard.deobfuscate.followHint":
    "Segue il predefinito del pannello Post-elaborazione. Ripristina i nomi reali dalle intestazioni degli archivi, dall’oggetto dell’NZB e dal tipo di file",
  "settings.categoriesCard.samples": "Rimuovi i file di esempio",
  "settings.categoriesCard.samples.hint":
    "Elimina i file sample e proof molto più piccoli del video principale",
  "settings.categoriesCard.samples.followHint":
    "Segue il predefinito del pannello Post-elaborazione. Elimina i file sample e proof molto più piccoli del video principale",
  "settings.categoriesCard.hardlink":
    "Crea hard link dei file terminati durante il download",
  "settings.categoriesCard.hardlink.notPossible": "Non possibile ora: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Collega i file verificati che non sono archivi nella cartella del job in Completati mentre il resto viene scaricato; rimossi di nuovo se il job non riesce",
  "settings.categoriesCard.hardlink.followHint":
    "Segue il predefinito del pannello Post-elaborazione. Collega i file verificati che non sono archivi nella cartella del job in Completati mentre il resto viene scaricato; rimossi di nuovo se il job non riesce",
  "settings.categoriesCard.sbl":
    "Parti sempre prima delle categorie a priorità più bassa",
  "settings.categoriesCard.deleteTitle": "Eliminare la categoria {name}?",
  "settings.categoriesCard.deleteButton": "Elimina categoria",
  "settings.categoriesCard.deleteBody":
    "I download già terminati non vengono toccati. I download in coda o attivi di questa categoria passano a:",
  "settings.categoriesCard.moveTo": "Sposta i download in coda in",
  "settings.categoriesCard.defaultCategory": "Categoria predefinita",
  "settings.clientKeysBox.couldNotCopy": "Impossibile copiare",
  "settings.clientKeysBox.copied": "Chiave copiata",
  "settings.clientKeysBox.copyByHand":
    "Selezionare la chiave e copiarla a mano.",
  "settings.clientKeysBox.newKeyFor": "Nuova chiave per {name}",
  "settings.clientKeysBox.keyFor": "Chiave per {name}",
  "settings.clientKeysBox.shownOnce":
    "Copiarla ora. Viene mostrata una sola volta; Gonzo ne conserva solo un hash e non può mostrarla di nuovo.",
  "settings.clientKeysBox.copyKey": "Copia la chiave",
  "settings.clientKeysBox.apiKey": "Chiave API",
  "settings.clientKeysBox.rotatedHint":
    "La vecchia chiave ha smesso di funzionare. Fornire questa all’app.",
  "settings.clientKeysBox.newHint":
    "Fornire questa chiave all’app come chiave API.",
  "settings.clientKeysBox.nameRequired":
    "Dare un nome all’app che userà questa chiave",
  "settings.clientKeysBox.new.title": "Nuova chiave",
  "settings.clientKeysBox.new.description":
    "Una chiave per app, così ognuna può essere disattivata o ruotata separatamente.",
  "settings.clientKeysBox.create": "Crea chiave",
  "settings.clientKeysBox.app": "App",
  "settings.clientKeysBox.app.placeholder": "Strumento o app",
  "settings.clientKeysBox.can": "Può",
  "settings.clientKeysBox.couldNotEnable": "Impossibile attivare {name}",
  "settings.clientKeysBox.couldNotDisable": "Impossibile disattivare {name}",
  "settings.clientKeysBox.revokedToast": "La chiave di {name} è stata revocata",
  "settings.clientKeysBox.title": "Chiavi API per app",
  "settings.clientKeysBox.sub":
    "Una chiave per client, così un’app non può mai rimuovere ciò che ha aggiunto un’altra. Ogni chiave vede e modifica solo i propri job, a meno che non abbia accesso completo.",
  "settings.clientKeysBox.newKey": "Nuova chiave",
  "settings.clientKeysBox.what": "le chiavi API",
  "settings.clientKeysBox.empty":
    "Ancora nessuna chiave per app. Nuova chiave crea la prima.",
  "settings.clientKeysBox.col.app": "App",
  "settings.clientKeysBox.col.key": "Chiave",
  "settings.clientKeysBox.col.can": "Può",
  "settings.clientKeysBox.col.lastUsed": "Ultimo uso",
  "settings.clientKeysBox.col.on": "Attiva",
  "settings.clientKeysBox.col.actions": "Azioni",
  "settings.clientKeysBox.neverUsed": "mai usata",
  "settings.clientKeysBox.enable": "Attiva {name}",
  "settings.clientKeysBox.rotate": "Ruota {name}",
  "settings.clientKeysBox.revoke": "Revoca {name}",
  "settings.clientKeysBox.rotateTitle": "Ruotare la chiave di {name}?",
  "settings.clientKeysBox.rotateButton": "Ruota la chiave",
  "settings.clientKeysBox.rotateBody":
    "La chiave attuale smette subito di funzionare. A {name} va fornita quella nuova.",
  "settings.clientKeysBox.revokeTitle": "Revocare la chiave di {name}?",
  "settings.clientKeysBox.revokeButton": "Revoca la chiave",
  "settings.clientKeysBox.revokeBody":
    "La chiave smette subito di funzionare e non può essere ripristinata; creare una nuova chiave se {name} ha di nuovo bisogno di accesso.",
  "settings.apiTokensBox.copied": "{what} copiato",
  "settings.apiTokensBox.couldNotCopy": "Impossibile copiare",
  "settings.apiTokensBox.copyByHand":
    "Selezionare il {what} e copiarlo a mano.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Copiarlo ora. Viene mostrato una sola volta; Gonzo ne conserva solo un hash e non può mostrarlo di nuovo.",
  "settings.apiTokensBox.copyToken": "Copia il token",
  "settings.apiTokensBox.apiToken": "Token API",
  "settings.apiTokensBox.bearerHint":
    "Inviarlo come Authorization: Bearer, mai nell’indirizzo.",
  "settings.apiTokensBox.tryIt": "Provalo",
  "settings.apiTokensBox.nameRequired":
    "Dare un nome a ciò che userà questo token",
  "settings.apiTokensBox.new.title": "Nuovo token",
  "settings.apiTokensBox.new.description":
    "Un token agisce a nome dell’utente e non fa mai più di quanto consenta il suo ruolo.",
  "settings.apiTokensBox.create": "Crea token",
  "settings.apiTokensBox.name": "Nome",
  "settings.apiTokensBox.name.placeholder": "Script o strumento",
  "settings.apiTokensBox.can": "Può",
  "settings.apiTokensBox.viewerHint":
    "Un visualizzatore può creare solo token di lettura.",
  "settings.apiTokensBox.expires": "Scade",
  "settings.apiTokensBox.revokedToast": "Il token {name} è stato revocato",
  "settings.apiTokensBox.title": "Token API personali",
  "settings.apiTokensBox.sub":
    "Per script e strumenti che chiamano l’API nativa a proprio nome. Ogni token ha un ambito e può essere revocato separatamente.",
  "settings.apiTokensBox.everyone": "Token di tutti",
  "settings.apiTokensBox.newToken": "Nuovo token",
  "settings.apiTokensBox.what": "i token API",
  "settings.apiTokensBox.emptyEveryone":
    "Nessuno ha ancora creato un token. Nuovo token crea il primo.",
  "settings.apiTokensBox.emptyMine":
    "Ancora nessun token. Nuovo token crea il primo.",
  "settings.apiTokensBox.col.name": "Nome",
  "settings.apiTokensBox.col.user": "Utente",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Può",
  "settings.apiTokensBox.col.lastUsed": "Ultimo uso",
  "settings.apiTokensBox.col.expires": "Scade",
  "settings.apiTokensBox.col.actions": "Azioni",
  "settings.apiTokensBox.limitedTo": "limitato a {scope}",
  "settings.apiTokensBox.neverUsed": "mai usato",
  "settings.apiTokensBox.expired": "scaduto",
  "settings.apiTokensBox.revoke": "Revoca {name}",
  "settings.apiTokensBox.revokeTitle": "Revocare {name}?",
  "settings.apiTokensBox.revokeButton": "Revoca il token",
  "settings.apiTokensBox.revokeBody":
    "Il token smette subito di funzionare, e così ogni flusso di eventi che ha aperto. Non può essere ripristinato; creare un nuovo token se qualcosa ha ancora bisogno di accesso.",
  "settings.destinations.kind.folder": "Cartella o mount",
  "settings.destinations.kind.folder.hint":
    "Una cartella in cui Gonzo può scrivere: un disco locale, oppure una condivisione NFS o SMB montata nel container",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Trasferimento file SSH, chiave host fissata",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "FTP semplice, oppure FTP su TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Una condivisione Windows o Samba, SMB 2 e 3",
  "settings.destinations.kind.s3": "Archiviazione S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 e altri archivi compatibili con S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Una raccolta WebDAV su http o https",
  "settings.destinations.err.name": "Dare un nome alla destinazione.",
  "settings.destinations.err.number":
    "Inserire un numero intero, oppure lasciare vuoto per nessun limite.",
  "settings.destinations.err.path":
    "Usare un percorso assoluto, che inizia con /.",
  "settings.destinations.err.bucket": "Inserire il nome del bucket.",
  "settings.destinations.err.accessKey": "Inserire la chiave di accesso.",
  "settings.destinations.err.secretKey": "Inserire la chiave segreta.",
  "settings.destinations.err.url":
    "Inserire l’indirizzo, ad esempio https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Inserire il nome host o l’indirizzo del server.",
  "settings.destinations.err.port": "La porta è compresa tra 1 e 65535.",
  "settings.destinations.err.share": "Inserire il nome della condivisione.",
  "settings.destinations.err.username": "Inserire il nome utente.",
  "settings.destinations.err.password":
    "Inserire la password, oppure usare una chiave privata.",
  "settings.destinations.err.privateKey": "Incollare la chiave privata.",
  "settings.destinations.keepsBoth":
    "Conserva gli ultimi {count} o più recenti di {days} giorni",
  "settings.destinations.keepsCount": "Conserva gli ultimi {count}",
  "settings.destinations.keepsDays": "Conserva i più recenti di {days} giorni",
  "settings.destinations.keepsAll": "Conserva tutto",
  "settings.destinations.notUploaded": "Non ancora caricato",
  "settings.destinations.uploaded": "Caricato",
  "settings.destinations.failed": "Non riuscito",
  "settings.destinationsCard.fetched": "Backup scaricato",
  "settings.destinationsCard.fetchedBody":
    "{name} è nell’elenco dei backup; controllarlo e ripristinarlo.",
  "settings.destinationsCard.couldNotDownload": "Impossibile scaricare",
  "settings.destinationsCard.remote.title": "Backup su {name}",
  "settings.destinationsCard.remote.description":
    "Scaricarne uno nell’elenco dei backup, poi ripristinarlo come di consueto.",
  "settings.destinationsCard.couldNotList":
    "Impossibile elencare i backup presenti",
  "settings.destinationsCard.connecting": "Connessione a {name}…",
  "settings.destinationsCard.noneStored":
    "Su questa destinazione non è ancora memorizzato alcun backup di Gonzo.",
  "settings.destinationsCard.remote.newestFirst":
    "Backup su {name}, dal più recente",
  "settings.destinationsCard.col.file": "File",
  "settings.destinationsCard.col.made": "Eseguito",
  "settings.destinationsCard.col.size": "Dimensione",
  "settings.destinationsCard.col.kind": "Tipo",
  "settings.destinationsCard.col.actions": "Azioni",
  "settings.destinationsCard.restore": "Ripristina",
  "settings.destinationsCard.download": "Scarica",
  "settings.destinationsCard.restoreFile": "Ripristina {name}",
  "settings.destinationsCard.downloadFile": "Scarica {name}",
  "settings.destinationsCard.uploadStarted": "Caricamento avviato",
  "settings.destinationsCard.uploadStartedBody":
    "L’ultimo backup viene copiato su {name}.",
  "settings.destinationsCard.couldNotUpload": "Impossibile caricare",
  "settings.destinationsCard.removed": "Destinazione rimossa",
  "settings.destinationsCard.couldNotRemove": "Impossibile rimuovere",
  "settings.destinationsCard.title": "Destinazioni remote",
  "settings.destinationsCard.sub":
    "Ogni backup viene copiato qui dopo essere stato scritto, così la perdita di un disco non porta via anche i backup.",
  "settings.destinationsCard.add": "Aggiungi destinazione",
  "settings.destinationsCard.what": "le destinazioni",
  "settings.destinationsCard.empty":
    "Nessuna destinazione remota. Aggiungere una destinazione SFTP, FTP, SMB, S3, WebDAV o una cartella montata per tenere copie fuori da questo server.",
  "settings.destinationsCard.col.destination": "Destinazione",
  "settings.destinationsCard.col.type": "Tipo",
  "settings.destinationsCard.col.lastUpload": "Ultimo caricamento",
  "settings.destinationsCard.off": "Off",
  "settings.destinationsCard.uploadNewest": "Carica l’ultimo backup su {name}",
  "settings.destinationsCard.backupsOn": "Backup su {name}",
  "settings.destinationsCard.edit": "Modifica {name}",
  "settings.destinationsCard.remove": "Rimuovi {name}",
  "settings.destinationsCard.removeTitle": "Rimuovere {name}?",
  "settings.destinationsCard.removeButton": "Rimuovi destinazione",
  "settings.destinationsCard.removeBody":
    "Gonzo smette di copiarvi i backup. I backup già memorizzati sulla destinazione non vengono eliminati.",
  "settings.destinationEditor.step.connect": "Connessione e accesso",
  "settings.destinationEditor.step.write": "Scrittura di un file di prova",
  "settings.destinationEditor.step.read": "Rilettura",
  "settings.destinationEditor.step.delete": "Eliminazione",
  "settings.destinationEditor.hostKeyFirst":
    "Provare prima la connessione: la chiave host che mostra viene fissata.",
  "settings.destinationEditor.added": "Destinazione aggiunta",
  "settings.destinationEditor.savedToast": "Destinazione salvata",
  "settings.destinationEditor.addTitle": "Aggiungi destinazione",
  "settings.destinationEditor.editTitle": "Modifica destinazione · {name}",
  "settings.destinationEditor.couldNotSave":
    "Impossibile salvare la destinazione",
  "settings.destinationEditor.name": "Nome",
  "settings.destinationEditor.name.placeholder": "NAS, bucket esterno",
  "settings.destinationEditor.type": "Tipo",
  "settings.destinationEditor.folder": "Cartella",
  "settings.destinationEditor.folder.hint":
    "Per NFS, montare l’export nel container (un volume Docker o un volume Kubernetes) e scegliere qui il mount",
  "settings.destinationEditor.host": "Host",
  "settings.destinationEditor.port": "Porta",
  "settings.destinationEditor.share": "Condivisione",
  "settings.destinationEditor.domain": "Dominio",
  "settings.destinationEditor.optional": "Facoltativo",
  "settings.destinationEditor.userName": "Nome utente",
  "settings.destinationEditor.userName.ftpHint": "Vuoto per un accesso anonimo",
  "settings.destinationEditor.dirInShare": "Directory nella condivisione",
  "settings.destinationEditor.dir": "Directory",
  "settings.destinationEditor.dir.hint": "Creata se non esiste",
  "settings.destinationEditor.signInWith": "Accedi con",
  "settings.destinationEditor.auth.password": "Password",
  "settings.destinationEditor.auth.key": "Chiave privata",
  "settings.destinationEditor.password": "Password",
  "settings.destinationEditor.password.stored":
    "Memorizzata; digitarne una nuova per sostituirla",
  "settings.destinationEditor.keyPassphrase": "Passphrase della chiave",
  "settings.destinationEditor.keyPassphrase.hint":
    "Solo se la chiave è cifrata",
  "settings.destinationEditor.privateKey": "Chiave privata",
  "settings.destinationEditor.privateKey.stored":
    "Memorizzata; incollare una nuova chiave per sostituirla",
  "settings.destinationEditor.privateKey.hint":
    "Memorizzata come segreto e mai più mostrata",
  "settings.destinationEditor.pinned": "Chiave host fissata",
  "settings.destinationEditor.forget": "Dimentica",
  "settings.destinationEditor.notPinned":
    "Non ancora fissata. Provare la connessione: la chiave mostrata dal server viene fissata, e una chiave diversa viene rifiutata da quel momento.",
  "settings.destinationEditor.security": "Sicurezza",
  "settings.destinationEditor.tls.none": "Nessuna (FTP semplice)",
  "settings.destinationEditor.tls.explicit": "TLS esplicito (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "TLS implicito (FTPS, porta 990)",
  "settings.destinationEditor.tls.plainHint":
    "L’FTP semplice invia la password non cifrata",
  "settings.destinationEditor.tls.checkedHint":
    "Il certificato viene controllato rispetto alle radici di sistema",
  "settings.destinationEditor.endpoint": "Endpoint",
  "settings.destinationEditor.endpoint.hint":
    "Vuoto per AWS. MinIO, Backblaze B2, Wasabi e Cloudflare R2 hanno il proprio",
  "settings.destinationEditor.region": "Regione",
  "settings.destinationEditor.region.hint": "auto per Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Prefisso",
  "settings.destinationEditor.prefix.hint":
    "I backup vanno sotto questo prefisso di chiave",
  "settings.destinationEditor.accessKey": "Chiave di accesso",
  "settings.destinationEditor.secretKey": "Chiave segreta",
  "settings.destinationEditor.pathStyle": "Indirizzamento in stile percorso",
  "settings.destinationEditor.address": "Indirizzo",
  "settings.destinationEditor.address.hint":
    "La raccolta in cui vengono conservati i backup; creata se manca",
  "settings.destinationEditor.certPin": "Certificato fissato",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 del certificato del server",
  "settings.destinationEditor.certPin.hint":
    "Facoltativo: considera attendibile solo questo certificato, per un server con uno autofirmato",
  "settings.destinationEditor.skipVerify": "Non verificare il certificato",
  "settings.destinationEditor.skipVerify.hint":
    "Chiunque sulla rete può allora leggere il traffico",
  "settings.destinationEditor.keepNewest": "Conserva gli ultimi",
  "settings.destinationEditor.noLimit": "Nessun limite",
  "settings.destinationEditor.keepNewest.hint": "Backup",
  "settings.destinationEditor.keepFor": "Conserva per",
  "settings.destinationEditor.keepFor.hint":
    "Giorni. Con entrambi impostati, un backup viene conservato se lo conserva uno dei due",
  "settings.destinationEditor.retention.proxy":
    "La retention elimina solo i file di backup di Gonzo presenti lì, mai il più recente né il backup eseguito prima di un aggiornamento. Questa destinazione passa dal proxy in uscita.",
  "settings.destinationEditor.retention.folder":
    "La retention elimina solo i file di backup di Gonzo presenti lì, mai il più recente né il backup eseguito prima di un aggiornamento. Una cartella viene scritta direttamente.",
  "settings.destinationEditor.retention.direct":
    "La retention elimina solo i file di backup di Gonzo presenti lì, mai il più recente né il backup eseguito prima di un aggiornamento. Questa destinazione si connette direttamente; il proxy in uscita non si applica.",
  "settings.destinationEditor.enabled": "Attivata",
  "settings.destinationEditor.beforeUpgrade":
    "Carica anche il backup eseguito prima di un aggiornamento",
  "settings.destinationEditor.testing": "Prova in corso…",
  "settings.destinationEditor.testConnection": "Prova la connessione",
  "settings.destinationEditor.testResult":
    "Risultato della prova di connessione",
  "settings.destinationEditor.works":
    "La destinazione funziona: un file di prova è stato scritto, riletto ed eliminato.",
  "settings.destinationEditor.hostKeyPinned": "La chiave host {key} è fissata.",
  "settings.destinationEditor.hostKeyShown": "Chiave host {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "La chiave host del server è cambiata",
  "settings.destinationEditor.hostKeyChanged.body":
    "Ha presentato una chiave diversa da quella fissata. Se il server è stato reinstallato, fissare la nuova chiave; altrimenti qualcuno potrebbe intercettare la connessione.",
  "settings.destinationEditor.pinNewKey": "Fissa la nuova chiave",
  "settings.destinationEditor.certNotTrusted": "Certificato non attendibile",
  "settings.destinationEditor.certNotTrusted.body":
    "Il certificato del server ha SHA-256 {fingerprint}. Se è quello atteso, fissarlo per considerarlo attendibile.",
  "settings.destinationEditor.pinCert": "Fissa questo certificato",
  "settings.downloadsPane.couldNotLoad": "Impossibile caricare",
  "settings.downloadsPane.couldNotLoadLimit": "Impossibile caricare il limite",
  "settings.downloadsPane.limitError":
    "Inserire un numero, 0 o più. 0 significa nessun limite.",
  "settings.downloadsPane.limitRemoved": "Limite di banda rimosso",
  "settings.downloadsPane.limitSaved": "Limite di banda salvato",
  "settings.downloadsPane.bandwidth.title": "Limite di banda",
  "settings.downloadsPane.bandwidth.description":
    "Il massimo che tutti i download insieme possono usare. Una regola di pianificazione o il pulsante di pausa lo cambia per un po’; la pianificazione riprende il controllo all’ora successiva.",
  "settings.downloadsPane.bandwidth.save": "Salva il limite di banda",
  "settings.speedLimits.title": "Limiti per protocollo",
  "settings.speedLimits.description":
    "Ogni protocollo può avere un limite sotto il limite globale qui sopra, che vale per tutti insieme: un limite più alto viene abbassato a quel valore e un protocollo senza limite ne è vincolato. L'upload BitTorrent non è un download, quindi il limite globale non lo restringe. 0 significa nessun limite.",
  "settings.speedLimits.alt": "{name}, alternativa",
  "settings.speedLimits.altGlobal": "Limite globale, alternativa",
  "settings.speedLimits.altOn": "Velocità alternative",
  "settings.speedLimits.altOn.hint":
    "Quando sono attive, i valori alternativi sostituiscono quelli normali dove sono impostati (sopra 0). Una regola della pianificazione può attivarle in una fascia oraria.",
  "settings.speedLimits.hint": "Vale per ogni valore qui sopra.",
  "settings.speedLimits.save": "Salva i limiti per protocollo",
  "settings.speedLimits.saved": "Limiti per protocollo salvati",
  "settings.speedLimits.couldNotLoad":
    "Impossibile caricare i limiti per protocollo",
  "settings.downloadsPane.limit": "Limite",
  "settings.downloadsPane.limit.hint": "0 significa nessun limite.",
  "settings.downloadsPane.unit": "Unità",
  "settings.downloadsPane.cancelSaved":
    "Comportamento all’annullamento salvato",
  "settings.downloadsPane.cancel.title": "Quando un download viene annullato",
  "settings.downloadsPane.cancel.save":
    "Salva il comportamento all’annullamento",
  "settings.downloadsPane.files": "File scaricati",
  "settings.downloadsPane.files.hint":
    "Si applica quando la richiesta di annullamento non sceglie. I download terminati non vengono mai toccati.",
  "settings.downloadsPane.files.retain": "Mantieni i file già scaricati",
  "settings.downloadsPane.files.delete": "Elimina i file già scaricati",
  "settings.downloadsPane.delayError":
    "Inserire un numero intero di minuti, da 0 a 1440.",
  "settings.downloadsPane.delayOff":
    "I post molto recenti non vengono più trattenuti",
  "settings.downloadsPane.delaySaved": "Ritardo di propagazione salvato",
  "settings.downloadsPane.delay.title": "Trattieni i post molto recenti",
  "settings.downloadsPane.delay.description":
    "Un job il cui articolo più recente è stato pubblicato da meno di questo tempo attende in coda, così ogni server lo ha prima che inizi il download. La coda mostra quando parte. La priorità Forzata e l’avvio forzato saltano l’attesa.",
  "settings.downloadsPane.delay.save": "Salva il ritardo di propagazione",
  "settings.downloadsPane.delay": "Ritardo di propagazione (minuti)",
  "settings.downloadsPane.delay.hint": "0 non trattiene nulla",
  "settings.downloadsPane.jobsError": "Inserire un numero intero da 1 a 8.",
  "settings.downloadsPane.jobsSaved":
    "Job scaricati contemporaneamente salvati",
  "settings.downloadsPane.jobs.title": "Job scaricati contemporaneamente",
  "settings.downloadsPane.jobs.description":
    "Quanti job vengono scaricati contemporaneamente, nell’ordine della coda. Contano solo i job che usano connessioni: un job che da alcuni secondi non ha ricevuto alcun dato è bloccato e smette di contare finché non riprende, così ci sono sempre fino a questo numero di job produttivi. Qualunque sia il numero, il job successivo parte anche da solo quando le connessioni di un server restano inattive per alcuni secondi perché i job in corso non hanno più nulla da richiedergli, così un job lento o bloccato non blocca mai la coda. I limiti di connessioni dei server valgono per tutti i job insieme, e il job più avanti in coda ottiene le connessioni per primo.",
  "settings.downloadsPane.jobs.save": "Salva i job contemporanei",
  "settings.downloadsPane.jobs": "Job scaricati contemporaneamente",
  "settings.downloadsPane.jobs.hint": "Da 1 a 8; 1 è il valore predefinito",
  "settings.downloadsPane.hopelessSaved": "Salvato",
  "settings.downloadsPane.hopeless.title":
    "Job che non possono essere completati",
  "settings.downloadsPane.hopeless.description":
    "Quando mancano su ogni server più articoli di quanti i dati di ripristino del job possano riparare, il job viene fermato e fallisce subito invece di scaricare il resto. I file scaricati finora vengono conservati per un nuovo tentativo.",
  "settings.downloadsPane.hopeless":
    "Fai fallire i job che non possono essere completati",
  "settings.downloadsPane.hopeless.hint":
    "Attivo per impostazione predefinita, come fail_hopeless_jobs di SABnzbd. Fino a 5 articoli mancanti non fermano mai un job.",
  "settings.downloadsPane.wholeError": "Inserire un numero intero, 0 o più.",
  "settings.downloadsPane.retentionSaved":
    "Conservazione della cronologia salvata",
  "settings.downloadsPane.retention.title": "Conservazione della cronologia",
  "settings.downloadsPane.retention.description":
    "Le voci vecchie vengono rimosse automaticamente dalla Cronologia. I file scaricati nella cartella dei completati non vengono mai eliminati. 0 conserva tutto.",
  "settings.downloadsPane.retention.save":
    "Salva la conservazione della cronologia",
  "settings.downloadsPane.keepDays": "Conserva le voci per (giorni)",
  "settings.downloadsPane.keepDays.hint":
    "Le voci più vecchie vengono eliminate",
  "settings.downloadsPane.keepCount": "Conserva al massimo (voci)",
  "settings.downloadsPane.keepCount.hint":
    "Le voci più vecchie vengono eliminate per prime",
  "settings.downloadsPane.web.title": "Download di file web",
  "settings.downloadsPane.web.description":
    "I link aggiunti come file web vengono scaricati via HTTP o HTTPS, in più parti contemporaneamente quando il server lo consente. Il limite di banda qui sopra vale anche per questi download.",
  "settings.downloadsPane.web.save": "Salva le impostazioni dei file web",
  "settings.downloadsPane.web.saved": "Impostazioni dei file web salvate",
  "settings.downloadsPane.web.conns": "Connessioni per host",
  "settings.downloadsPane.web.conns.hint":
    "Aperte contemporaneamente verso un host, per tutti i job.",
  "settings.downloadsPane.web.connsError":
    "Inserisci un numero intero da 1 a 16.",
  "settings.downloadsPane.sites.title": "Credenziali dei siti di file web",
  "settings.downloadsPane.sites.description":
    "Intestazioni e un cookie inviati a un sito quando da esso si scarica un file web, per esempio un’intestazione Authorization. Vanno solo a quel sito. Qui sono mostrati mascherati; mascherare non è cifrare.",
  "settings.downloadsPane.sites.none": "Nessun sito ha credenziali.",
  "settings.downloadsPane.sites.summary":
    "Intestazioni: {headers} · Cookie: {cookie, select, yes {impostato} other {nessuno}}",
  "settings.downloadsPane.sites.remove": "Rimuovi",
  "settings.downloadsPane.sites.removeAria": "Rimuovi le credenziali di {host}",
  "settings.downloadsPane.sites.removed": "Credenziali rimosse",
  "settings.downloadsPane.sites.saved": "Credenziali salvate",
  "settings.downloadsPane.sites.host": "Sito",
  "settings.downloadsPane.sites.host.hint":
    "Un nome host come files.example.org, con la porta se non è quella predefinita. Salvare di nuovo un sito ne sostituisce le credenziali.",
  "settings.downloadsPane.sites.hostError": "Inserisci il nome host del sito.",
  "settings.downloadsPane.sites.headers": "Intestazioni",
  "settings.downloadsPane.sites.headers.hint":
    "Una per riga, come Nome: valore",
  "settings.downloadsPane.sites.headerError":
    "Scrivi ogni intestazione come Nome: valore.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Per esempio session=abc123",
  "settings.downloadsPane.sites.save": "Salva credenziali",
  "settings.debridRules.title": "Regole di instradamento",
  "settings.debridRules.description":
    "Le regole decidono, in ordine, dove va un download. Vale la prima regola che corrisponde; un download che nessuna regola riguarda segue l'impostazione della sua categoria.",
  "settings.debridRules.none":
    "Ancora nessuna regola. Ogni download segue l'impostazione della sua categoria.",
  "settings.debridRules.matchesAll": "Corrisponde a ogni download",
  "settings.debridRules.off": "disattiva",
  "settings.debridRules.up": "Su",
  "settings.debridRules.down": "Giù",
  "settings.debridRules.edit": "Modifica",
  "settings.debridRules.remove": "Rimuovi",
  "settings.debridRules.upAria": "Sposta su la regola {name}",
  "settings.debridRules.downAria": "Sposta giù la regola {name}",
  "settings.debridRules.editAria": "Modifica la regola {name}",
  "settings.debridRules.removeAria": "Rimuovi la regola {name}",
  "settings.debridRules.add": "Aggiungi una regola",
  "settings.debridRules.formAria": "Regola di instradamento",
  "settings.debridRules.name": "Nome",
  "settings.debridRules.nameError": "Dai un nome alla regola.",
  "settings.debridRules.numberError":
    "Dimensioni e attese sono numeri da 0 in su.",
  "settings.debridRules.enabled": "La regola è attiva",
  "settings.debridRules.categories": "Categorie",
  "settings.debridRules.list.hint":
    "Separati da virgole. Vuoto corrisponde a tutto.",
  "settings.debridRules.minSize": "Dimensione minima (GiB)",
  "settings.debridRules.maxSize": "Dimensione massima (GiB)",
  "settings.debridRules.size.hint":
    "Vuoto o 0 significa nessun limite. Un download di dimensione sconosciuta non corrisponde a un limite di dimensione.",
  "settings.debridRules.indexers": "Indexer o feed",
  "settings.debridRules.trackers": "Tracker",
  "settings.debridRules.trackers.hint":
    "Nomi host separati da virgole; corrisponde anche un sottodominio.",
  "settings.debridRules.kinds": "Tipo di download",
  "settings.debridRules.kind.torrent_file": "File .torrent",
  "settings.debridRules.kind.magnet": "Link magnet",
  "settings.debridRules.kind.hoster_link": "Link a un file hoster",
  "settings.debridRules.send": "Invia a",
  "settings.debridRules.send.follow": "L'account della categoria",
  "settings.debridRules.send.accounts": "Questi account debrid",
  "settings.debridRules.send.direct": "Nessun account debrid (diretto)",
  "settings.debridRules.account": "Account {n}",
  "settings.debridRules.noAccount": "Nessuno",
  "settings.debridRules.onlyCached": "Solo se in cache",
  "settings.debridRules.onlyCached.hint":
    "Usa l'account solo per ciò che il servizio ha in cache; il resto segue i passaggi qui sotto o il client BitTorrent.",
  "settings.debridRules.routes": "Passaggi",
  "settings.debridRules.routes.follow": "I passaggi della categoria",
  "settings.debridRules.wait":
    "Attesa massima per un elemento non in cache (minuti)",
  "settings.debridRules.wait.hint":
    "Trascorsa l'attesa il job passa al passaggio successivo, oppure fallisce se non ne restano. Con 0 vale il valore predefinito qui sotto.",
  "settings.debridRules.saveRule": "Salva la regola",
  "settings.debridRules.cancel": "Annulla",
  "settings.debridRules.saved": "Regole di instradamento salvate",
  "settings.debridRules.defaultWait": "Attesa massima predefinita (minuti)",
  "settings.debridRules.defaultWait.hint":
    "Per un elemento che il servizio deve scaricare da sé. Con 0 attende quanto serve al servizio.",
  "settings.debridRules.saveWait": "Salva l'attesa predefinita",
  "settings.debridRules.testTitle": "Prova un download di esempio",
  "settings.debridRules.sample.category": "Categoria di esempio",
  "settings.debridRules.sample.size": "Dimensione di esempio (GiB)",
  "settings.debridRules.sample.indexer": "Indexer di esempio",
  "settings.debridRules.sample.tracker": "Tracker di esempio",
  "settings.debridRules.test": "Prova le regole",
  "settings.debridRules.testBad": "Impossibile provare le regole",
  "settings.debridRules.result.rule": "Regola {position}: {name}",
  "settings.debridRules.result.category":
    "Nessuna regola corrisponde: vale l'impostazione della categoria.",
  "settings.debridRules.result.none":
    "Nessuna regola corrisponde e non si applica alcun account debrid.",
  "settings.debridRules.result.accounts": "Account: {list}",
  "settings.debridRules.result.wait": "attende al massimo {minutes} min",
  "settings.debridRules.cache.any": "Qualsiasi",
  "settings.debridRules.cache.cached": "In cache",
  "settings.debridRules.cache.not_cached": "Non in cache",
  "settings.debridRules.cache.unknown": "Non determinabile",
  "settings.debridRules.route.debrid": "inviato al servizio debrid",
  "settings.debridRules.route.torrent": "Client BitTorrent",
  "settings.debridRules.route.refuse": "rifiutato",
  "settings.debrid.title": "Account debrid",
  "settings.debrid.description":
    "Un servizio debrid recupera un torrent, un link magnet o un link di hosting dal suo lato e dà a Gonzo link HTTPS da scaricare. Non serve alcuna porta in ingresso e i peer non vedono mai il tuo indirizzo. Ciò che scarichi è sotto la tua responsabilità ed è soggetto alle condizioni di ciascun servizio.",
  "settings.debrid.none": "Nessun account debrid per ora.",
  "settings.debrid.name": "Nome",
  "settings.debrid.service": "Servizio",
  "settings.debrid.token": "Token API",
  "settings.debrid.token.hint":
    "Copialo dalla pagina dell'account del servizio. Viene conservato come segreto: mostrato mascherato, tenuto fuori da log e diagnostica e incluso in un backup solo nella sua voce sigillata.",
  "settings.debrid.nameError": "Inserisci un nome per l'account.",
  "settings.debrid.tokenError": "Inserisci il token API.",
  "settings.debrid.save": "Aggiungi account",
  "settings.debrid.saved": "Account debrid aggiunto",
  "settings.debrid.removed": "Account debrid rimosso",
  "settings.debrid.remove": "Rimuovi",
  "settings.debrid.removeAria": "Rimuovi l'account debrid {name}",
  "settings.debrid.test": "Prova",
  "settings.debrid.testAria": "Prova l'account debrid {name}",
  "settings.debrid.testToken": "Prova il token",
  "settings.debrid.testOk": "{service} ha accettato il token",
  "settings.debrid.testBody": "Account {user}. {plan}",
  "settings.debrid.testPremium": "Premium fino al {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Nessun abbonamento premium attivo.",
  "settings.debrid.testBad": "Il token non è stato accettato",
  "settings.clientKeysBox.owner": "Appartiene a",
  "settings.clientKeysBox.owner.none": "Nessuno: una chiave globale",
  "settings.clientKeysBox.owner.hint":
    "I job che questa chiave aggiunge sono suoi, e vede solo i suoi job.",
  "settings.clientKeysBox.owner.noneHint":
    "Una chiave globale vede ogni job e aggiunge job del sistema.",
  "settings.clientKeysBox.ownedBy": "Appartiene a {name}",
  "settings.torrentNet.title": "Rete dei torrent",
  "settings.torrentNet.description":
    "Da dove esce il traffico dei torrent. Peer e tracker vedono l'indirizzo da cui arriva. Vincolalo a un'interfaccia VPN o a un proxy SOCKS5 per tenere il tuo indirizzo fuori dallo swarm; se quel percorso cade, i torrent si fermano subito (kill switch).",
  "settings.torrentNet.mode": "Percorso",
  "settings.torrentNet.mode.direct": "Route predefinita (indirizzo esposto)",
  "settings.torrentNet.mode.interface": "Interfaccia di rete (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "Il traffico dei torrent usa la route predefinita di questa macchina ed espone il suo indirizzo a ogni peer e tracker. Scegli un'interfaccia o un proxy, oppure esegui Gonzo dietro un container VPN.",
  "settings.torrentNet.interface": "Interfaccia",
  "settings.torrentNet.interface.choose": "Scegli un'interfaccia",
  "settings.torrentNet.interface.up": "attiva",
  "settings.torrentNet.interface.down": "inattiva",
  "settings.torrentNet.interface.saved": "{name} (non trovata qui)",
  "settings.torrentNet.interface.hint":
    "Socket, connessioni ai peer, DHT e tracker sono vincolati all'indirizzo di questa interfaccia. Se cade o perde l'indirizzo, i torrent si fermano.",
  "settings.torrentNet.proxy": "Indirizzo SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Peer e tracker HTTP passano dal proxy. DHT, uTP e tracker UDP sono disattivati e in questa modalità nulla ascolta le connessioni in ingresso. La password è salvata come segreto e mostrata mascherata.",
  "settings.torrentNet.status.direct":
    "Il traffico dei torrent usa la route predefinita (indirizzo esposto).",
  "settings.torrentNet.status.up": "Vincolato a {route}.",
  "settings.torrentNet.status.down":
    "Kill switch attivo: i torrent sono in pausa. {reason}. Riprendono da soli quando il percorso torna.",
  "settings.torrentNet.port": "Porta di ascolto",
  "settings.torrentNet.port.hint":
    "TCP e UDP, da 1024 a 65535. Inoltrala tu sul router o sulla VPN, oppure attiva sotto la mappatura automatica.",
  "settings.torrentNet.port.provisioned":
    "Impostata da GONZO_TORRENT_PORT nel container. Pubblica questa porta su entrambi i lati della mappatura, TCP e UDP (ad esempio 51413:51413 e 51413:51413/udp); modificala lì.",
  "settings.torrentNet.portMapping": "Mappa la porta con UPnP e NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Disattivato per impostazione predefinita. Solo per la route predefinita; con interfaccia o proxy non ha effetto.",
  "settings.torrentNet.checkPort": "Controlla la porta",
  "settings.torrentNet.check.listening":
    "La porta {port} è aperta su questa macchina: il client torrent è in ascolto.",
  "settings.torrentNet.check.free":
    "La porta {port} è libera e può essere usata. Il client parte con il primo torrent.",
  "settings.torrentNet.check.in_use":
    "La porta {port} è usata da un altro programma.",
  "settings.torrentNet.check.no_listener":
    "In modalità SOCKS5 nulla è in ascolto, quindi non c'è una porta da controllare.",
  "settings.torrentNet.check.path_down":
    "Il percorso di rete è caduto, quindi nulla è vincolato.",
  "settings.torrentNet.check.cannot_bind":
    "La porta {port} non può essere vincolata qui.",
  "settings.torrentNet.check.external":
    "Questo controllo non chiama alcun servizio esterno, quindi non può dire se la porta è aperta da internet. Per questo usa la verifica da internet.",
  "settings.torrentNet.check.inbound":
    "Sono state viste {count} connessioni in ingresso di peer.",
  "settings.torrentNet.external": "Verifica da internet",
  "settings.torrentNet.external.hint":
    "Chiede a un servizio esterno di connettersi alla tua porta. Non viene inviato nulla finché non premi il pulsante.",
  "settings.torrentNet.external.socks5":
    "Non disponibile in modalità SOCKS5: nulla è in ascolto.",
  "settings.torrentNet.external.service": "Servizio per il test della porta",
  "settings.torrentNet.external.service.hint":
    "Indirizzo di un servizio esterno che si connette alla tua porta. {placeholder} indica dove va la porta. Vuoto usa il valore predefinito.",
  "settings.torrentNet.external.confirm.title":
    "Verificare la porta da internet?",
  "settings.torrentNet.external.confirm.body":
    "Per verificare la porta, Gonzo chiede a {host}, un servizio esterno, di connettersi al tuo indirizzo pubblico sulla porta {port}. {host} viene a conoscere il tuo indirizzo pubblico e quella porta. La richiesta esce dallo stesso percorso del traffico torrent. Non viene inviato nulla prima della tua conferma, e te lo chiederemo di nuovo se il servizio cambia.",
  "settings.torrentNet.external.confirm.ok": "Verifica con {host}",
  "settings.torrentNet.external.open":
    "La porta {port} è aperta da internet. Indirizzo verificato: {address}.",
  "settings.torrentNet.external.closed":
    "La porta {port} è chiusa da internet. Indirizzo verificato: {address}. Controlla l'inoltro della porta sul router o sulla VPN.",
  "settings.torrentNet.external.notTested": "Impossibile verificare: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "in modalità SOCKS5 nulla è in ascolto.",
  "settings.torrentNet.external.reason.path_down":
    "il percorso di rete è caduto ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "nessun torrent è in esecuzione, quindi nulla occupa la porta. Avvia un torrent e riprova.",
  "settings.torrentNet.external.reason.bad_url":
    "l'indirizzo del servizio non è utilizzabile.",
  "settings.torrentNet.external.reason.unreached":
    "{host} non è raggiungibile.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} ha dato una risposta che Gonzo non comprende.",
  "settings.torrentNet.save": "Salva la rete dei torrent",
  "settings.torrentNet.saved": "Rete dei torrent salvata",
  "settings.categoriesCard.seedRatio": "Limite di rapporto del seeding",
  "settings.categoriesCard.seedRatio.hint":
    "I torrent completati di questa categoria smettono il seeding a questo rapporto (caricato / dimensione) e la loro copia di seeding viene rimossa. 0 significa nessun limite; vuoto segue l'impostazione di Download.",
  "settings.categoriesCard.seedRatio.error":
    "Inserisci un rapporto da 0 a 1000, oppure lascia vuoto",
  "settings.categoriesCard.seedMinutes": "Limite di tempo di seeding (minuti)",
  "settings.categoriesCard.seedMinutes.hint":
    "I torrent completati di questa categoria smettono il seeding dopo questo tempo dalla pubblicazione. 0 significa nessun limite; vuoto segue l'impostazione di Download.",
  "settings.categoriesCard.seedMinutes.error":
    "Inserisci minuti interi, oppure lascia vuoto",
  "settings.categoriesCard.seedFollow": "Impostazione di Download",
  "settings.downloadsPane.seeding.title": "Seeding dei torrent",
  "settings.downloadsPane.seeding.description":
    "Un torrent completato viene pubblicato come qualsiasi download e continua a caricare dai propri file finché non raggiunge un limite; poi quei file vengono rimossi. La copia pubblicata non viene mai toccata. Una categoria può impostare limiti propri.",
  "settings.downloadsPane.seeding.enabled":
    "Mantieni in seeding i torrent completati",
  "settings.downloadsPane.seeding.enabled.hint":
    "Disattivato: un torrent completato viene pubblicato e fermato.",
  "settings.downloadsPane.seeding.ratio": "Limite di rapporto",
  "settings.downloadsPane.seeding.ratio.hint":
    "Ferma a questo rapporto (caricato / dimensione). 0 significa nessun limite.",
  "settings.downloadsPane.seeding.minutes":
    "Limite di tempo di seeding (minuti)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Ferma dopo questo tempo dalla pubblicazione. 0 significa nessun limite.",
  "settings.downloadsPane.seeding.save": "Salva le impostazioni di seeding",
  "settings.downloadsPane.seeding.saved": "Impostazioni di seeding salvate",
  "settings.downloadsPane.seeding.ratioError":
    "Inserisci un rapporto da 0 a 1000",
  "settings.downloadsPane.seeding.minutesError": "Inserisci minuti interi",
  "settings.debrid.state.ok": "Funziona",
  "settings.debrid.state.unknown": "Non ancora verificato",
  "settings.debrid.state.refused": "Token rifiutato",
  "settings.debrid.state.expired": "Nessun premium",
  "settings.debrid.state.down": "Servizio in errore",
  "settings.debrid.state.rateLimited": "Limite di richieste",
  "settings.debrid.state.full": "Tutti gli slot in uso",
  "settings.debrid.premiumUntil":
    "Premium fino al {date}: {days, plural, one {manca # giorno} other {mancano # giorni}}.",
  "settings.debrid.premiumEnded": "Premium scaduto il {date}.",
  "settings.debrid.premiumNone": "Nessun premium attivo.",
  "settings.debrid.premiumSoon": "Il premium scade presto",
  "settings.debrid.slotsUsed": "{used} slot su {slots} in uso",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# attività in corso} other {# attività in corso}} su questo account",
  "settings.debrid.backoff": "Gonzo riproverà questo account alle {time}.",
  "settings.debrid.errors": "Errori recenti",
  "settings.debrid.slots": "Slot",
  "settings.debrid.slots.hint":
    "Quante attività possono girare contemporaneamente su questo account; 0 non imposta alcun limite di Gonzo. Un account pieno viene saltato quando una categoria con più account ne sceglie uno.",
  "settings.debrid.slotsAria": "Slot dell'account debrid {name}",
  "settings.debrid.slotsError": "Inserisci un numero intero da 0 a 1000.",
  "settings.categoriesCard.debrid.fallback": "Account di riserva {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Un'attività va al primo account che funziona e ha uno slot libero. Se un account fallisce prima dell'inizio del download, l'attività passa al successivo.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Rimuovi questo account di riserva",
  "settings.categoriesCard.debrid.fallback.add":
    "Aggiungi un account di riserva",
  "settings.categoriesCard.debrid.fallback.pick": "Scegli un account",
  "settings.debrid.premiumUnknown":
    "Il servizio non indica quando termina il premium.",
  "settings.panes.protocols": "Protocolli",
  "settings.panes.arr": "Sonarr e Radarr",
  "settings.panes.notify": "Notifiche e webhook",
} satisfies Record<keyof typeof settingsA, string>;
