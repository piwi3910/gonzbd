import type { settingsC } from "../en/settingsC.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itSettingsC = {
  "settings.signInBox.idle.1d": "1 giorno",
  "settings.signInBox.idle.7d": "7 giorni",
  "settings.signInBox.idle.30d": "30 giorni",
  "settings.signInBox.idle.never": "Mai",
  "settings.signInBox.idleSaved": "Timeout di inattività salvato",
  "settings.signInBox.idleFailed":
    "Impossibile salvare il timeout di inattività",
  "settings.signInBox.signedOut": "{device} disconnesso",
  "settings.signInBox.signOutFailed":
    "Impossibile disconnettere quella sessione",
  "settings.signInBox.title": "Il proprio accesso",
  "settings.signInBox.description":
    "Le passkey funzionano con Touch ID, Windows Hello e i telefoni",
  "settings.signInBox.passkeys": "Passkey",
  "settings.signInBox.noPasskeys": "Ancora nessuna passkey",
  "settings.signInBox.needPublicUrl":
    "Impostare GONZO_PUBLIC_URL per attivare le passkey",
  "settings.signInBox.removePasskey": "Rimuovi la passkey {name}",
  "settings.signInBox.addPasskey": "Aggiungi passkey",
  "settings.signInBox.password": "Password",
  "settings.signInBox.passwordHint":
    "{changed}; necessaria solo senza una passkey",
  "settings.signInBox.change": "Cambia",
  "settings.signInBox.twoFactor": "Codice a due fattori",
  "settings.signInBox.twoFactorHint":
    "Richiesto dopo una password, mai dopo una passkey",
  "settings.signInBox.twoFactor.aria": "Due fattori",
  "settings.signInBox.idleLabel": "Disconnetti le sessioni inattive dopo",
  "settings.signInBox.idle.aria": "Timeout di inattività",
  "settings.signInBox.activeSessions": "Sessioni attive",
  "settings.signInBox.thisSession": "Questa sessione",
  "settings.signInBox.current": "Attuale",
  "settings.signInBox.signOutAria": "Disconnetti {device}",
  "settings.signInBox.signOut": "Disconnetti",
  "settings.signInBox.passkeyAdded": "La passkey {name} è stata aggiunta",
  "settings.signInBox.passkeyRemoved": "La passkey {name} è stata rimossa",
  "settings.signInBox.passwordChanged": "La password è stata cambiata",
  "settings.signInBox.twoFactorOff": "I due fattori sono disattivati",
  "settings.users.scope.full.label": "Accesso completo",
  "settings.users.scope.full.can":
    "Completo: aggiungere, coda, cronologia, rimuovere",
  "settings.users.scope.addOnly.label": "Solo aggiunta",
  "settings.users.scope.addOnly.can": "Solo aggiunta",
  "settings.users.scope.readOnly.label": "Sola lettura",
  "settings.users.scope.readOnly.can": "Sola lettura",
  "settings.users.scope.ownJobs.label": "Aggiunge e legge i propri job",
  "settings.users.scope.ownJobs.can": "Solo aggiunta e lettura",
  "settings.users.scope.metrics.label": "Solo metriche (Prometheus)",
  "settings.users.scope.metrics.can": "Legge solo /metrics",
  "settings.users.scope.mcp.label": "MCP (sola lettura)",
  "settings.users.scope.mcp.can": "Legge solo tramite il server MCP",
  "settings.users.scope.stream.label": "Solo riproduzione di contenuti",
  "settings.users.scope.stream.can":
    "Riproduce i file multimediali dei job, nient’altro",
  "settings.users.scope.widget.label": "Widget della dashboard",
  "settings.users.scope.widget.can":
    "Legge il riepilogo del widget e gli elenchi di coda e cronologia, nient’altro",
  "settings.users.ago.never": "mai",
  "settings.users.ago.now": "ora",
  "settings.users.ago.minutes": "{n} min fa",
  "settings.users.ago.yesterday": "ieri",
  "settings.users.ago.days": "{n} g fa",
  "settings.users.signIn.tokenOnly": "Solo token",
  "settings.users.signIn.passkey":
    "Passkey · {count, plural, one {# dispositivo} other {# dispositivi}}",
  "settings.users.signIn.passwordTotp": "Password + TOTP",
  "settings.users.signIn.password": "Password",
  "settings.users.changed.never": "Mai cambiata",
  "settings.users.changed.today": "Cambiata oggi",
  "settings.users.changed.days":
    "Cambiata {count, plural, one {# giorno} other {# giorni}} fa",
  "settings.signInDialogs.currentPassword": "Password attuale",
  "settings.signInDialogs.twoFactorCode": "Codice a due fattori",
  "settings.signInDialogs.addPasskey.title": "Aggiungi una passkey",
  "settings.signInDialogs.addPasskey.description":
    "Il dispositivo chiede Touch ID, Windows Hello, un PIN o una chiave di sicurezza.",
  "settings.signInDialogs.createPasskey": "Crea passkey",
  "settings.signInDialogs.name": "Nome",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Per distinguere le passkey. Facoltativo.",
  "settings.signInDialogs.removePasskey.title": "Rimuovere la passkey {name}?",
  "settings.signInDialogs.removePasskey.description":
    "Inserire la password per confermare. Non sarà più possibile accedere con essa.",
  "settings.signInDialogs.removePasskey": "Rimuovi passkey",
  "settings.signInDialogs.password.tooShort":
    "La nuova password deve contenere almeno 8 caratteri",
  "settings.signInDialogs.password.mismatch":
    "Le nuove password non corrispondono",
  "settings.signInDialogs.changePassword": "Cambia password",
  "settings.signInDialogs.newPassword": "Nuova password",
  "settings.signInDialogs.confirmPassword": "Conferma la nuova password",
  "settings.signInDialogs.codesCopied": "Codici di recupero copiati",
  "settings.signInDialogs.codesCopyFailed":
    "Impossibile copiare i codici di recupero",
  "settings.signInDialogs.recovery.title": "Salvare i codici di recupero",
  "settings.signInDialogs.recovery.description":
    "Ogni codice consente un accesso se si perde l’app di autenticazione. Vengono mostrati solo ora.",
  "settings.signInDialogs.recovery.copy": "Copia i codici",
  "settings.signInDialogs.recovery.saved": "Li ho salvati",
  "settings.signInDialogs.recovery.aria": "Codici di recupero",
  "settings.signInDialogs.enrol.title": "Attiva i due fattori",
  "settings.signInDialogs.enrol.description":
    "Aggiungere questo account a un’app di autenticazione, poi inserire il codice che mostra.",
  "settings.signInDialogs.enrol.confirm": "Conferma il codice",
  "settings.signInDialogs.enrol.start": "Avvia",
  "settings.signInDialogs.enrol.secret": "Segreto",
  "settings.signInDialogs.enrol.secret.hint":
    "Digitarlo nell’app di autenticazione se non si riesce ad aprire il link qui sotto.",
  "settings.signInDialogs.enrol.link": "Link di configurazione (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Codice dell’app",
  "settings.signInDialogs.enrol.note":
    "Dopo una password, l’accesso richiede un codice a 6 cifre. Una passkey non lo richiede mai.",
  "settings.signInDialogs.disable.title": "Disattivare i due fattori?",
  "settings.signInDialogs.disable.description":
    "Inserire la password per confermare. I codici di recupero smettono di funzionare.",
  "settings.signInDialogs.disable.button": "Disattiva",
  "settings.signInDialogs.password": "Password",
  "settings.usersBox.signIn.password": "Password",
  "settings.usersBox.signIn.token":
    "Solo token: un link per un display a parete",
  "settings.usersBox.role.admin": "Amministratore: modifica tutto",
  "settings.usersBox.role.viewer": "Visualizzatore: vede, non può modificare",
  "settings.usersBox.enterUsername": "Inserire un nome utente",
  "settings.usersBox.passwordTooShort":
    "La password deve contenere almeno 8 caratteri",
  "settings.usersBox.invite.title": "Invita utente",
  "settings.usersBox.invite.descriptionToken":
    "Un visualizzatore che accede con un link, non con una password: per un display a parete. Il link si ottiene una sola volta, dopo averlo creato.",
  "settings.usersBox.invite.descriptionPassword":
    "Accede con questa password, poi può aggiungere una passkey propria.",
  "settings.usersBox.invite.createKiosk": "Crea chiosco",
  "settings.usersBox.invite.createUser": "Crea utente",
  "settings.usersBox.username": "Nome utente",
  "settings.usersBox.email": "Email",
  "settings.usersBox.email.optional": "Facoltativo",
  "settings.usersBox.signInField": "Accesso",
  "settings.usersBox.role": "Ruolo",
  "settings.usersBox.role.tokenHint":
    "Un account solo token è sempre un visualizzatore",
  "settings.usersBox.initialPassword": "Password iniziale",
  "settings.usersBox.updated": "{name} è stato aggiornato",
  "settings.usersBox.edit.title": "Modifica {name}",
  "settings.usersBox.resetPassword": "Reimposta la password",
  "settings.usersBox.resetPassword.hint":
    "Lasciare vuoto per mantenere la password attuale. Tutte le sue sessioni terminano.",
  "settings.usersBox.resetTotp": "Reimposta i due fattori",
  "settings.usersBox.resetTotp.hint":
    "Rimuove l’app di autenticazione e i codici di recupero; può registrarsi di nuovo.",
  "settings.usersBox.deleted": "{name} è stato eliminato",
  "settings.usersBox.title": "Utenti",
  "settings.usersBox.sub":
    "I visualizzatori vedono tutto e non modificano nulla: niente pausa, aggiunta o eliminazione",
  "settings.usersBox.inviteButton": "Invita utente",
  "settings.usersBox.what": "gli utenti",
  "settings.usersBox.col.user": "Utente",
  "settings.usersBox.col.role": "Ruolo",
  "settings.usersBox.col.signIn": "Accesso",
  "settings.usersBox.col.lastActive": "Ultima attività",
  "settings.usersBox.col.actions": "Azioni",
  "settings.usersBox.badge.admin": "Amministratore",
  "settings.usersBox.badge.viewer": "Visualizzatore",
  "settings.usersBox.revoked": " · revocato",
  "settings.usersBox.now": "ora",
  "settings.usersBox.editAria": "Modifica {name}",
  "settings.usersBox.moreAria": "Altro per {name}",
  "settings.usersBox.rotateToken": "Ruota il token",
  "settings.usersBox.revokeToken": "Revoca il token",
  "settings.usersBox.deleteUser": "Elimina utente",
  "settings.usersBox.invited": "{name} è stato invitato",
  "settings.usersBox.delete.title": "Eliminare {name}?",
  "settings.usersBox.delete.body":
    "Non potrà più accedere e le sue sessioni e passkey terminano subito.",
  "settings.storageSection.check.checking": "Controllo",
  "settings.storageSection.check.missing": "Mancante",
  "settings.storageSection.check.notFolder": "Non è una cartella",
  "settings.storageSection.check.notWritable": "Non scrivibile",
  "settings.storageSection.check.writable": "Scrivibile",
  "settings.storageSection.hint.free": "{size} liberi",
  "settings.storageSection.hint.sameAsComplete": "stesso disco dei completati",
  "settings.storageSection.hint.differentFromComplete":
    "disco diverso dai completati",
  "settings.storageSection.hint.sameAsIncomplete":
    "stesso disco degli incompleti",
  "settings.storageSection.hint.differentFromIncomplete":
    "disco diverso dagli incompleti",
  "settings.storageSection.thresholdRule":
    "Inserire una percentuale come 8% o una dimensione come 20 GB, oppure Off.",
  "settings.storageSection.factorRule":
    "Inserire un fattore da 1 a 10, ad esempio 1,1.",
  "settings.storageSection.saved": "Impostazioni di archiviazione salvate",
  "settings.storageSection.savedWithNote": "Salvato, con una nota",
  "settings.storageSection.what": "le impostazioni di archiviazione",
  "settings.storageSection.sameDisk":
    "Stesso disco: i job terminati vengono spostati al loro posto",
  "settings.storageSection.differentDisk":
    "Disco diverso: i job terminati vengono copiati, controllati, poi pubblicati",
  "settings.storageSection.runningKeep":
    "I job in corso mantengono {dirs} fino al termine",
  "settings.storageSection.belowMinimum":
    "Sotto il minimo: i download in corso attendono spazio.",
  "settings.storageSection.lastScanFound":
    " L’ultima scansione ha trovato {count, plural, one {# elemento} other {# elementi}}, {size}.",
  "settings.storageSection.lastScanNothing":
    " L’ultima scansione non ha trovato nulla.",
  "settings.storageSection.title": "Archiviazione",
  "settings.storageSection.description":
    "Ogni cartella viene controllata per permessi e spazio libero al salvataggio",
  "settings.storageSection.save.aria": "Salva l’archiviazione",
  "settings.storageSection.incomplete": "Cartella dei file incompleti",
  "settings.storageSection.incomplete.hint":
    "Download parziali e lavoro di riparazione",
  "settings.storageSection.complete": "Cartella dei file completati",
  "settings.storageSection.complete.hint": "Download terminati",
  "settings.storageSection.pause": "Sospendi l’acquisizione sotto",
  "settings.storageSection.pause.hint":
    "Sulla cartella dei file incompleti; i job attendono invece di fallire",
  "settings.storageSection.pause.aria": "Soglia di pausa",
  "settings.storageSection.reserve": "Riserva per l’estrazione",
  "settings.storageSection.reserve.hint":
    "Stimata dalle dimensioni degli archivi; le dimensioni sconosciute contano {factor}×",
  "settings.storageSection.reserve.aria": "Riserva per l’estrazione",
  "settings.storageSection.orphans": "Pulisci i file orfani",
  "settings.storageSection.orphans.hint":
    "File che nessun job possiede, controllati ogni settimana; mostrati prima della rimozione",
  "settings.storageSection.orphans.auto":
    "Rimuovi ciò che la scansione trova senza chiedere",
  "settings.storageSection.unimported":
    "Avvisa degli output che nessuno ha importato",
  "settings.storageSection.unimported.hint":
    "Minuti per cui un download terminato può restare nella sua cartella prima di essere segnato Non importato e di essere avvisati; 0 è disattivato. Contano solo i download aggiunti da un’altra app.",
  "settings.storageSection.unimported.aria":
    "Minuti prima che un output sia considerato non importato",
  "settings.storageSection.unimported.rule":
    "Usare un numero intero di minuti da 0 a 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# download} other {# download}} ({size}) non importati.",
  "settings.storageSection.unimported.show": "Mostra nella Cronologia",
  "settings.storageSection.owner": "Proprietà dei file",
  "settings.storageSection.owner.hint":
    "Proprietario e modalità dei file pubblicati",
  "settings.storageSection.owner.cannotChange":
    "Il proprietario non può essere cambiato da questo processo; viene applicata solo la modalità.",
  "settings.storageSection.owner.aria": "Proprietario dei file",
  "settings.storageSection.mode.aria": "Modalità dei file",
  "settings.storageSettings.off": "Off",
  "settings.storageSettings.offWord": "off",
  "settings.watchSection.lastScan.never": "Non ancora analizzata",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# file aggiunto} other {# file aggiunti}} alle {time}",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# file aggiunto} other {# file aggiunti}} alle {time}, {failed, plural, one {# file rifiutato} other {# file rifiutati}}",
  "settings.watchSection.what": "la cartella monitorata",
  "settings.watchSection.intervalRule": "Inserire secondi interi da 1 a 3600.",
  "settings.watchSection.saved": "Cartella monitorata salvata",
  "settings.watchSection.turnedOff": "Cartella monitorata disattivata",
  "settings.watchSection.scan.added":
    "{count, plural, one {# file aggiunto} other {# file aggiunti}}",
  "settings.watchSection.scan.failed":
    "{count, plural, one {# file non ha potuto essere aggiunto} other {# file non hanno potuto essere aggiunti}}.",
  "settings.watchSection.scan.error": "La scansione non è riuscita",
  "settings.watchSection.title": "Cartella monitorata",
  "settings.watchSection.description":
    "Da questa cartella vengono presi i file NZB (anche compressi), i file torrent, i file .magnet, i Metalink e i file di link (.url o .txt, un indirizzo per riga): vengono aggiunti e poi spostati in processed/. Un file che non si può aggiungere viene spostato in failed/ con il motivo. Gli altri file restano dove sono",
  "settings.watchSection.save.aria": "Salva la cartella monitorata",
  "settings.watchSection.fromConfig":
    "La cartella proviene dalla configurazione del container finché non se ne salva una qui",
  "settings.watchSection.folder": "Cartella",
  "settings.watchSection.folder.hint":
    "Analizzata ogni {seconds} s. Lasciare vuoto per disattivare il monitoraggio",
  "settings.watchSection.folder.aria": "Cartella monitorata",
  "settings.watchSection.interval": "Intervallo di scansione",
  "settings.watchSection.interval.hint":
    "Secondi tra le scansioni, da 1 a 3600",
  "settings.watchSection.interval.aria": "Intervallo di scansione in secondi",
  "settings.watchSection.sub": "Categoria dalla sottocartella",
  "settings.watchSection.sub.hint": "/watch/tv/x.torrent va nella categoria tv",
  "settings.watchSection.lastScan": "Ultima scansione",
  "settings.watchSection.scanNow": "Analizza ora",
  "settings.timeZoneField.currentTime": "Ora attuale",
  "settings.timeZoneField.label": "Fuso orario",
  "settings.timeZoneField.choices": "Scelte di {label}",
  "settings.timeZoneField.none": "Nessun fuso corrisponde",
  "settings.tokens.scope.stream.label": "Riproduci contenuti",
  "settings.tokens.scope.stream.can":
    "Riproduce i file multimediali dei job, nient’altro",
  "settings.tokens.scope.read.label": "Lettura",
  "settings.tokens.scope.read.can": "Sola lettura",
  "settings.tokens.scope.write.label": "Lettura e controllo",
  "settings.tokens.scope.write.can": "Legge, aggiunge e controlla i job",
  "settings.tokens.scope.admin.label": "Tutto ciò che posso fare",
  "settings.tokens.scope.admin.can": "Tutto ciò che si può fare",
  "settings.tokens.expiry.never": "Mai",
  "settings.tokens.expiry.30": "Tra 30 giorni",
  "settings.tokens.expiry.90": "Tra 90 giorni",
  "settings.tokens.expiry.365": "Tra un anno",
  "settings.unpackingPolicy.enc.fail": "Fai fallire il job",
  "settings.unpackingPolicy.enc.pause": "Metti in pausa e chiedi",
  "settings.unpackingPolicy.enc.continue":
    "Continua, pubblica l’archivio così com’è",
  "settings.unpackingPolicy.dup.refuse":
    "Rifiuta una copia esatta, aggiungi una release simile",
  "settings.unpackingPolicy.dup.allow": "Aggiungilo con una nota",
  "settings.unpackingPolicy.dup.pause": "Aggiungilo in pausa e chiedi",
  "settings.unpackingPolicy.dup.fail": "Aggiungilo come non riuscito",
  "settings.unpackingPolicy.dup.backup": "Mantienilo come backup",
  "settings.unpackingPolicy.mode.off": "Off",
  "settings.unpackingPolicy.mode.block": "Blocca le estensioni elencate",
  "settings.unpackingPolicy.mode.allow": "Consenti solo le estensioni elencate",
  "settings.unpackingPolicy.what": "le impostazioni di estrazione",
  "settings.unpackingPolicy.revealFailed": "Impossibile mostrare l’elenco",
  "settings.unpackingPolicy.attemptsRule": "Inserire un numero da 1 a 100.",
  "settings.unpackingPolicy.saved.passwords":
    "Impostazioni delle password salvate",
  "settings.unpackingPolicy.saved.duplicates": "Gestione dei duplicati salvata",
  "settings.unpackingPolicy.saved.unwanted":
    "Impostazioni dei file indesiderati salvate",
  "settings.unpackingPolicy.save.aria": "Salva {what}",
  "settings.unpackingPolicy.section.passwords":
    "le impostazioni degli archivi cifrati",
  "settings.unpackingPolicy.section.unwanted":
    "le impostazioni dei file indesiderati",
  "settings.unpackingPolicy.section.duplicates": "la gestione dei duplicati",
  "settings.unpackingPolicy.enc.title": "Archivi cifrati",
  "settings.unpackingPolicy.enc.description":
    "Le password del job, poi quelle dell’elenco, vengono provate in ordine; quella che funziona viene conservata nel job",
  "settings.unpackingPolicy.list": "Elenco di password",
  "settings.unpackingPolicy.list.none":
    "Nessuna password memorizzata. Una per riga; memorizzate come segreto e cifrate nei backup",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# password} other {# password}} memorizzate come segreto e cifrate nei backup; mostrare l’elenco viene registrato nel registro di audit",
  "settings.unpackingPolicy.list.show": "Mostra e modifica",
  "settings.unpackingPolicy.list.label": "Password, una per riga",
  "settings.unpackingPolicy.list.aria": "Password",
  "settings.unpackingPolicy.tries": "Password provate per archivio",
  "settings.unpackingPolicy.tries.hint":
    "Si ferma dopo questo numero tra l’elenco proprio e quelli sottoscritti insieme, che concorrono al limite; la password propria del job non conta",
  "settings.passwordSources.what": "le fonti degli elenchi di password",
  "settings.passwordSources.title": "Fonti degli elenchi di password",
  "settings.passwordSources.sub":
    "Elenchi di password di archivi che Gonzo scarica e prova dopo l’elenco proprio. Testo semplice, una password per riga, # per i commenti, fino a {entries} password. Concorrono alle password provate per archivio",
  "settings.passwordSources.viewer":
    "Solo gli amministratori possono vedere o modificare le fonti degli elenchi di password.",
  "settings.passwordSources.empty":
    "Nessuna fonte. Gonzo non include alcun elenco; aggiungere un indirizzo https o un file nella cartella di configurazione",
  "settings.passwordSources.add": "Aggiungi fonte",
  "settings.passwordSources.refreshAll": "Aggiorna tutte",
  "settings.passwordSources.refreshedAll": "Elenchi di password aggiornati",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# fonte aggiornata} other {# fonti aggiornate}}, {failed} non riuscite, {added, plural, one {# nuova password} other {# nuove password}}",
  "settings.passwordSources.refreshAllFailed":
    "Impossibile aggiornare gli elenchi di password",
  "settings.passwordSources.col.source": "Fonte",
  "settings.passwordSources.col.interval": "Aggiornamento",
  "settings.passwordSources.col.passwords": "Password",
  "settings.passwordSources.col.lastFetch": "Ultimo recupero",
  "settings.passwordSources.col.on": "Attiva",
  "settings.passwordSources.col.actions": "Azioni",
  "settings.passwordSources.kind": "Tipo di fonte",
  "settings.passwordSources.kind.url": "Indirizzo web",
  "settings.passwordSources.kind.file": "File nella cartella di configurazione",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "file",
  "settings.passwordSources.interval": "Aggiornamento",
  "settings.passwordSources.interval.hourly": "Ogni ora",
  "settings.passwordSources.interval.6h": "Ogni 6 ore",
  "settings.passwordSources.interval.daily": "Ogni giorno",
  "settings.passwordSources.interval.weekly": "Ogni settimana",
  "settings.passwordSources.entries":
    "{count, plural, one {# password} other {# password}}",
  "settings.passwordSources.never": "Non ancora recuperato",
  "settings.passwordSources.failed": "Non riuscito",
  "settings.passwordSources.enable.aria": "Usa {name}",
  "settings.passwordSources.refreshNow.aria": "Aggiorna {name} ora",
  "settings.passwordSources.edit.aria": "Modifica {name}",
  "settings.passwordSources.refreshed": "{name} aggiornato",
  "settings.passwordSources.refreshFailed": "{name} non è stato aggiornato",
  "settings.passwordSources.changeFailed": "Impossibile modificare {name}",
  "settings.passwordSources.retry":
    "Riprova i job non riusciti quando un aggiornamento aggiunge password",
  "settings.passwordSources.retry.hint":
    "Disattivato per impostazione predefinita. Dopo un aggiornamento che ha aggiunto password, i job non riusciti negli ultimi 7 giorni perché un archivio richiedeva una password, e che hanno ancora i loro file, vengono riprovati una volta",
  "settings.passwordSources.addTitle":
    "Aggiungi una fonte di elenchi di password",
  "settings.passwordSources.editTitle": "Modifica {name}",
  "settings.passwordSources.name.placeholder": "Il mio elenco di password",
  "settings.passwordSources.address": "Indirizzo",
  "settings.passwordSources.address.hint":
    "Solo https. La query string viene conservata come segreto e mai registrata nei log",
  "settings.passwordSources.address.hintStored":
    "L’indirizzo memorizzato è nascosto. Inserire l’indirizzo completo, con la query string, per cambiarlo",
  "settings.passwordSources.headerName": "Nome dell’intestazione",
  "settings.passwordSources.headerName.hint":
    "Facoltativo, ad esempio Authorization o X-Token",
  "settings.passwordSources.headerValue": "Valore dell’intestazione",
  "settings.passwordSources.headerValue.hint":
    "Memorizzato come segreto e cifrato nei backup. L’oscuramento qui non è cifratura",
  "settings.passwordSources.headerValue.hintStored":
    "Un valore è memorizzato. Digitarne uno nuovo per sostituirlo",
  "settings.passwordSources.file": "File",
  "settings.passwordSources.file.hint":
    "Relativo alla cartella di configurazione ({dir}), oppure un percorso assoluto al suo interno. Sfoglia sceglie una cartella; aggiungere il nome del file",
  "settings.passwordSources.added": "Fonte aggiunta",
  "settings.passwordSources.saved": "Fonte salvata",
  "settings.passwordSources.deleted": "{name} rimossa",
  "settings.passwordSources.deleteConfirm":
    "Rimuovi e dimentica le sue password",
  "settings.passwordSources.saveFailed": "Impossibile salvare la fonte",
  "settings.unpackingPolicy.enc.when":
    "Quando nessuna password apre un archivio",
  "settings.unpackingPolicy.enc.when.hint":
    "Le categorie possono scegliere la propria nel pannello Archiviazione e categorie. I job non riusciti ricevono il motivo encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Azione per archivio cifrato",
  "settings.unpackingPolicy.unw.title": "File indesiderati",
  "settings.unpackingPolicy.unw.description":
    "Controllati rispetto ai nomi dei file di un NZB quando il job viene aggiunto, e di nuovo rispetto a tutto ciò che viene estratto dai suoi archivi",
  "settings.unpackingPolicy.unw.list": "Elenco delle estensioni",
  "settings.unpackingPolicy.unw.list.hint":
    "Blocca rifiuta i file con un’estensione elencata; consenti rifiuta ogni file che non ne ha una",
  "settings.unpackingPolicy.unw.mode.aria":
    "Modalità delle estensioni indesiderate",
  "settings.unpackingPolicy.unw.extensions": "Estensioni",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Senza il punto, maiuscole e minuscole indifferenti; * e ? sono caratteri jolly, come exe, scr o r??. I file di ripristino non vengono mai controllati",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Quando un file è indesiderato",
  "settings.unpackingPolicy.unw.when.off":
    "Non ha effetto finché l’elenco è disattivato",
  "settings.unpackingPolicy.unw.when.on":
    "Il motivo compare sul job. Riprendere un job in pausa accetta il file",
  "settings.unpackingPolicy.unw.action.aria": "Azione per file indesiderato",
  "settings.unpackingPolicy.dup.title": "Duplicati",
  "settings.unpackingPolicy.dup.description":
    "Un lavoro è un duplicato di uno non fallito né annullato quando è lo stesso download (lo stesso NZB, lo stesso torrent per info hash, o lo stesso indirizzo web o remoto) oppure lo stesso nome e dimensione e, se non rifiutato, quando è lo stesso film (titolo e anno) o episodio (serie, stagione ed episodio, o data di messa in onda). Un PROPER o REPACK passa una volta",
  "settings.unpackingPolicy.dup.when": "Quando un job è un duplicato",
  "settings.unpackingPolicy.dup.when.hint":
    "Le categorie possono scegliere la propria nel pannello Archiviazione e categorie. Il motivo e l’originale compaiono sul job. Un backup parte quando l’originale non riesce. Le app che aggiungono job tramite l’API SABnzbd ricevono lo stesso trattamento",
  "settings.unpackingPolicy.dup.aria": "Azione per duplicato",
  "settings.qr.tooLong":
    "Il testo è troppo lungo per un codice QR ({max} byte).",
  "settings.webhooks.event.jobAdded": "Job aggiunto",
  "settings.webhooks.event.jobCompleted": "Job completato",
  "settings.webhooks.event.jobFailed": "Job non riuscito",
  "settings.webhooks.event.jobNotImported": "Output non importato",
  "settings.webhooks.event.jobHeld": "Job trattenuto",
  "settings.webhooks.event.diskLow": "Disco quasi pieno",
  "settings.webhooks.event.serverDown": "Server non raggiungibile",
  "settings.webhooks.event.quotaLow": "Quota del server",
  "settings.webhooks.event.queueFinished": "Coda terminata",
  "settings.webhooks.event.queuePaused": "Coda in pausa",
  "settings.webhooks.event.queueResumed": "Coda ripresa",
  "settings.webhooks.event.updateAvailable": "Aggiornamento disponibile",
  "settings.webhooks.event.backupUploadFailed":
    "Caricamento del backup non riuscito",
  "settings.webhooks.noEvents": "Nessun evento",
  "settings.webhooks.notAHeader":
    "“{line}” non è un’intestazione; scriverla come Nome: valore.",
  "settings.webhooks.quietRule": "Usare orari a 24 ore, come 23:00–07:00.",
  "settings.webhooks.device.browser": "Browser",
  "settings.webhooks.device.on": "{browser} su {os}",
  "settings.thirdParty.group.mediaServers": "Media server",
  "settings.thirdParty.group.arr": "App *arr",
  "settings.thirdParty.group.homeAutomation": "Domotica",
  "settings.thirdParty.group.custom": "Personalizzate",
  "settings.thirdParty.trigger.test": "Prova",
  "settings.thirdParty.noTriggers": "Nessun trigger",
  "settings.mqtt.summary":
    "Pubblica lo stato su un broker MQTT, con il rilevamento di Home Assistant, e accetta i comandi di pausa, ripresa e limite di velocità",
  "settings.mqtt.does": "Pubblica lo stato, accetta comandi",
  "settings.mqtt.connectedAt": "Connesso {at}",
  "settings.mqtt.lostAt": "Non connesso {at}",
  "settings.mqtt.editor.hint":
    "Gonzo mantiene una connessione al broker e pubblica lo stato all’intervallo impostato, e subito quando passa tra download, pausa e inattività. I comandi arrivano sui topic dei comandi del topic di base; la cronologia elenca ciascuno.",
  "settings.mqtt.test.hint":
    "Si connette al broker con un ID client proprio e non pubblica nulla.",
  "settings.mqtt.trigger.connection": "Connessione",
  "settings.mqtt.trigger.command": "Comando",
  "settings.mqtt.action.connected": "Connesso",
  "settings.mqtt.action.disconnected": "Non connesso",
  "settings.mqtt.action.pause": "Pausa (pulsante)",
  "settings.mqtt.action.resume": "Riprendi (pulsante)",
  "settings.mqtt.action.downloads": "Interruttore dei download",
  "settings.mqtt.action.limit": "Limite di velocità (KiB/s)",
  "settings.mqtt.action.limitPercent": "Limite di velocità (quota della linea)",
  "settings.mqtt.field.url.label": "Indirizzo del broker",
  "settings.mqtt.field.url.help":
    "Lo schema è mqtt, mqtts (TLS), ws o wss. La porta predefinita è 1883 per mqtt, 8883 per mqtts, 80 per ws e 443 per wss.",
  "settings.mqtt.field.username.label": "Nome utente",
  "settings.mqtt.field.password.label": "Password",
  "settings.mqtt.field.password.help":
    "Memorizzata cifrata; non viene più mostrata.",
  "settings.mqtt.field.clientId.label": "ID client",
  "settings.mqtt.field.clientId.help": "Deve essere univoco sul broker.",
  "settings.mqtt.field.baseTopic.label": "Topic di base",
  "settings.mqtt.field.baseTopic.help":
    "Lo stato va a <base>/state, i comandi a <base>/command/..., la disponibilità a <base>/availability.",
  "settings.mqtt.field.discovery.label": "Messaggi di discovery",
  "settings.mqtt.field.discovery.help":
    "Pubblica configurazioni di entità retained nel formato di discovery MQTT, così un sistema di domotica trova da sé i sensori, l’interruttore e il limite di velocità.",
  "settings.mqtt.field.discoveryPrefix.label": "Prefisso di discovery",
  "settings.mqtt.field.discoveryPrefix.help":
    "Il prefisso di discovery del proprio sistema di domotica.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Conserva i messaggi di stato",
  "settings.mqtt.field.retain.help":
    "Mantiene l’ultimo stato sul broker così un nuovo sottoscrittore lo vede subito.",
  "settings.mqtt.field.interval.label": "Pubblica ogni",
  "settings.mqtt.field.interval.help":
    "Lo stato viene pubblicato anche subito quando passa tra download, pausa e inattività.",
  "settings.mqtt.field.tlsVerify.label": "Controllo del certificato TLS",
  "settings.mqtt.field.tlsVerify.help": "Si applica a mqtts:// e wss://.",
  "settings.mqtt.field.tlsCaFile.label": "File del certificato CA",
  "settings.mqtt.field.tlsCaFile.help":
    "Solo per un broker il cui certificato è firmato da un’autorità privata: un file PEM con il certificato di quell’autorità.",
  "settings.mqtt.option.yes": "Sì",
  "settings.mqtt.option.no": "No",
  "settings.mqtt.option.qos0": "0, al massimo una volta",
  "settings.mqtt.option.qos1": "1, almeno una volta",
  "settings.mqtt.option.qos2": "2, esattamente una volta",
  "settings.mqtt.option.interval5": "5 secondi",
  "settings.mqtt.option.interval10": "10 secondi",
  "settings.mqtt.option.interval30": "30 secondi",
  "settings.mqtt.option.interval60": "60 secondi",
  "settings.mqtt.option.verify": "Verifica il certificato e il nome host",
  "settings.mqtt.option.insecure": "Non verificare (sconsigliato)",
  "settings.thirdParty.rule": "{action} quando {trigger}",
  "settings.thirdPartyCard.never": "Mai",
  "settings.thirdPartyCard.error": "errore",
  "settings.thirdPartyCard.retrying": "{code} · nuovo tentativo {at}",
  "settings.thirdPartyCard.failed": "{code} · non riuscito {at}",
  "settings.thirdPartyCard.add.title": "Aggiungi un’integrazione",
  "settings.thirdPartyCard.add.description":
    "Scegliere l’app con cui Gonzo deve comunicare.",
  "settings.thirdPartyCard.toggleFailed": "Impossibile modificare {name}",
  "settings.thirdPartyCard.test.reachable": "{name} è raggiungibile",
  "settings.thirdPartyCard.test.reachableInfo":
    "{name} è raggiungibile: {info}",
  "settings.thirdPartyCard.test.sent": "Evento di prova inviato a {name}",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. È nella cronologia delle esecuzioni.",
  "settings.thirdPartyCard.test.failed": "Prova di {name} non riuscita",
  "settings.thirdPartyCard.test.noAnswer": "Nessuna risposta.",
  "settings.thirdPartyCard.test.error": "Impossibile provare {name}",
  "settings.thirdPartyCard.what": "le integrazioni",
  "settings.thirdPartyCard.title": "Integrazioni di terze parti",
  "settings.thirdPartyCard.sub":
    "Collega le app attorno a Gonzo: le avvisa quando un download è pronto, o chiama qualsiasi URL. Gonzo chiama la loro API; non esegue mai codice.",
  "settings.thirdPartyCard.add": "Aggiungi integrazione",
  "settings.thirdPartyCard.empty":
    "Ancora nessuna integrazione. Aggiungere Sonarr, Plex, Jellyfin, Home Assistant o un webhook personalizzato perché un’app agisca quando un job termina.",
  "settings.thirdPartyCard.caption": "Integrazioni",
  "settings.thirdPartyCard.col.name": "Nome",
  "settings.thirdPartyCard.col.does": "Cosa fa",
  "settings.thirdPartyCard.col.last": "Ultima esecuzione",
  "settings.thirdPartyCard.col.on": "Attiva",
  "settings.thirdPartyCard.col.actions": "Azioni",
  "settings.thirdPartyCard.enableAria": "Attiva {name}",
  "settings.thirdPartyCard.testAria": "Prova {name}",
  "settings.thirdPartyCard.editAria": "Modifica {name}",
  "settings.thirdPartyRuns.queued": "In coda per una nuova esecuzione.",
  "settings.thirdPartyRuns.connectionTest": "Prova di connessione",
  "settings.thirdPartyRuns.title": "Cronologia delle consegne",
  "settings.thirdPartyRuns.description":
    "Ogni esecuzione di un’azione, una riga per tentativo, dalla più recente",
  "settings.thirdPartyRuns.footerNote":
    "Gli indirizzi mostrano solo host e percorso; token, parametri della query e segreti non vengono mai conservati.",
  "settings.thirdPartyRuns.filter.integration": "Integrazione",
  "settings.thirdPartyRuns.filter.allIntegrations": "Tutte le integrazioni",
  "settings.thirdPartyRuns.filter.trigger": "Trigger",
  "settings.thirdPartyRuns.filter.allTriggers": "Tutti i trigger",
  "settings.thirdPartyRuns.filter.result": "Risultato",
  "settings.thirdPartyRuns.filter.allResults": "Tutti i risultati",
  "settings.thirdPartyRuns.empty.filtered":
    "Nessuna esecuzione corrisponde a questi filtri.",
  "settings.thirdPartyRuns.empty.none":
    "Nessuna integrazione è ancora stata eseguita.",
  "settings.thirdPartyRuns.caption": "Esecuzioni delle integrazioni",
  "settings.thirdPartyRuns.col.when": "Quando",
  "settings.thirdPartyRuns.col.app": "App",
  "settings.thirdPartyRuns.col.trigger": "Trigger",
  "settings.thirdPartyRuns.col.action": "Azione",
  "settings.thirdPartyRuns.col.request": "Richiesta",
  "settings.thirdPartyRuns.col.result": "Risultato",
  "settings.thirdPartyRuns.col.took": "Durata",
  "settings.thirdPartyRuns.col.attempt": "Tentativo",
  "settings.thirdPartyRuns.col.actions": "Azioni",
  "settings.thirdPartyRuns.signed": "firmata",
  "settings.thirdPartyRuns.detailsAria":
    "Dettagli dell’esecuzione delle {time}",
  "settings.thirdPartyRuns.details": "Dettagli",
  "settings.thirdPartyRuns.rerunAria": "Esegui di nuovo per {name}",
  "settings.thirdPartyRuns.rerun": "Esegui di nuovo",
  "settings.thirdPartyRuns.requestBody": "Corpo della richiesta",
  "settings.thirdPartyRuns.response": "Risposta",
  "settings.thirdPartyRuns.none": "(nessuno)",
  "settings.thirdPartyRuns.loadMore": "Carica altro",
  "settings.keys.main.label": "Chiave API completa",
  "settings.keys.main.what":
    "Accesso completo: coda, cronologia, aggiunta, rimozione",
  "settings.keys.main.aria": "Chiave API",
  "settings.keys.nzb.label": "Chiave NZB",
  "settings.keys.nzb.what":
    "Solo aggiunta; sicura per indexer ed estensioni del browser",
  "settings.keys.nzb.aria": "Chiave NZB",
  "settings.keys.showFailed": "Impossibile mostrare la chiave {scope}",
  "settings.keys.copied": "Chiave copiata",
  "settings.keys.copyFailed": "Impossibile copiare",
  "settings.keys.copyFailed.body": "Mostrare la chiave e copiarla a mano.",
  "settings.keys.regenerated": "{label}: rigenerata",
  "settings.keys.regenerated.body":
    "Aggiornare ogni strumento che usava la vecchia.",
  "settings.keys.regenerateFailed": "Impossibile rigenerare la chiave",
  "settings.keys.regenerate.title": "Rigenerare: {label}?",
  "settings.keys.regenerate.button": "Rigenera la chiave",
  "settings.keys.regenerate.body":
    "La chiave attuale smette subito di funzionare. A ogni strumento che la usa va fornita la nuova chiave.",
  "settings.keys.unknownLabel": "Chiave {scope}",
  "settings.keys.reveal": "Mostra {name}",
  "settings.keys.hide": "Nascondi {name}",
  "settings.keys.copy": "Copia {name}",
  "settings.keys.regenerate": "Rigenera {name}",
  "settings.thirdPartyEditor.secret.stored": "Segreto {name} memorizzato",
  "settings.thirdPartyEditor.secret.stored.body":
    "Richiamarlo in un’intestazione come {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "Impossibile eliminare {name}",
  "settings.thirdPartyEditor.secret.legend": "Segreti per le intestazioni",
  "settings.thirdPartyEditor.secret.hint":
    "Richiamarne uno in un’intestazione come {ref}. I valori vengono memorizzati e mai più mostrati.",
  "settings.thirdPartyEditor.secret.usedHere": "usato da questo webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "usato da {count, plural, one {# webhook} other {# webhook}}",
  "settings.thirdPartyEditor.secret.unused": "non usato",
  "settings.thirdPartyEditor.secret.deleteAria": "Elimina il segreto {name}",
  "settings.thirdPartyEditor.secret.name": "Nome del segreto",
  "settings.thirdPartyEditor.secret.value": "Valore del segreto",
  "settings.thirdPartyEditor.secret.store": "Memorizza il segreto",
  "settings.thirdPartyEditor.field.stored":
    "Memorizzato. Digitare un nuovo valore per sostituirlo.",
  "settings.thirdPartyEditor.field.optional": "Facoltativo.",
  "settings.thirdPartyEditor.title.add": "Aggiungi {app}",
  "settings.thirdPartyEditor.title.edit": "Modifica {app} · {name}",
  "settings.thirdPartyEditor.added": "Integrazione aggiunta",
  "settings.thirdPartyEditor.saved": "Integrazione salvata",
  "settings.thirdPartyEditor.deleted": "{name} eliminato",
  "settings.thirdPartyEditor.saveFailed": "Impossibile salvare l’integrazione",
  "settings.thirdPartyEditor.name": "Nome",
  "settings.thirdPartyEditor.method": "Metodo",
  "settings.thirdPartyEditor.method.get":
    "Invia i campi del payload come parametri della query",
  "settings.thirdPartyEditor.signing": "Segreto di firma (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Inviato come X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Solo queste categorie",
  "settings.thirdPartyEditor.categories.hint":
    "Lasciare vuoto per ogni categoria.",
  "settings.thirdPartyEditor.triggers": "Trigger",
  "settings.thirdPartyEditor.rules.legend": "Quando succede questo, fai questo",
  "settings.thirdPartyEditor.rules.none":
    "Nessun trigger. Aggiungerne uno perché {app} faccia qualcosa.",
  "settings.thirdPartyEditor.rules.action": "Azione {n}",
  "settings.thirdPartyEditor.rules.trigger": "Trigger {n}",
  "settings.thirdPartyEditor.rules.remove": "Rimuovi la regola {n}",
  "settings.thirdPartyEditor.rules.calls": "Chiama",
  "settings.thirdPartyEditor.rules.add": "Aggiungi un trigger",
  "settings.thirdPartyEditor.headers": "Intestazioni",
  "settings.thirdPartyEditor.headers.hint":
    "Una per riga, Nome: valore. Un valore può essere {ref}.",
  "settings.thirdPartyEditor.payload": "Modello del payload (facoltativo)",
  "settings.thirdPartyEditor.payload.hint":
    "Lasciare vuoto per inviare il JSON predefinito mostrato qui sotto.",
  "settings.thirdPartyEditor.payload.title": "payload · {event}",
  "settings.thirdPartyEditor.testConnection": "Prova la connessione",
  "settings.thirdPartyEditor.test.custom": "Invia un evento di esempio.",
  "settings.thirdPartyEditor.test.reads": "Legge {call}; non modifica nulla.",
  "settings.thirdPartyEditor.docs": "Documentazione API di {app}",
  "settings.thirdPartyEditor.result.connected": "Connesso",
  "settings.thirdPartyEditor.result.connectedInfo": "Connesso · {info}",
  "settings.thirdPartyEditor.result.sent": "Inviato",
  "settings.thirdPartyEditor.result.failed": "La prova non è riuscita",
  "settings.thirdPartyEditor.result.works":
    "L’indirizzo e le credenziali funzionano.",
  "settings.thirdPartyEditor.result.eventSent":
    "Un evento di prova è stato inviato.",
  "settings.usersBox.role.user":
    "Utente: aggiunge e gestisce i propri download",
  "settings.usersBox.badge.user": "Utente",
  "settings.usersBox.categories": "Categorie che può usare",
  "settings.usersBox.categories.hint":
    "I download vanno nella cartella della loro categoria, così si decide dove finiscono i file di un utente.",
  "settings.usersBox.categories.default":
    "Nessuna categoria (quella predefinita)",
  "settings.usersBox.categories.none":
    "Senza nessuna spuntata, questo utente non può aggiungere un download.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Nessuna categoria} one {# categoria} other {# categorie}}",
  "settings.quota.title": "Quota di download",
  "settings.quota.sub":
    "Byte che un utente può scaricare in un giorno, una settimana o un mese, conteggiati in {zone}. Un job che non ci starebbe resta in coda ed è trattenuto con il motivo; parte quando la quota si rinnova o quando si toglie il blocco. Il peso stabilisce la quota di turni di un utente quando l’ordine della coda è per utente.",
  "settings.quota.what": "le quote di download",
  "settings.quota.mine": "La propria quota di download",
  "settings.quota.mineSub":
    "Ciò che si è scaricato in questo periodo. I propri job vengono trattenuti quando è esaurita.",
  "settings.quota.mineFigures":
    "Peso di priorità {weight}, job contemporanei: {jobs}.",
  "settings.quota.daysAria":
    "Byte scaricati in ciascuno degli ultimi 30 giorni",
  "settings.quota.period": "Si rinnova ogni",
  "settings.quota.period.day": "Giorno",
  "settings.quota.period.week": "Settimana",
  "settings.quota.period.month": "Mese",
  "settings.quota.per.day": "al giorno",
  "settings.quota.per.week": "a settimana",
  "settings.quota.per.month": "al mese",
  "settings.quota.allowanceGb": "Quota (GB)",
  "settings.quota.jobsAtOnce": "Job contemporanei",
  "settings.quota.weight": "Peso di priorità (da 1 a 100)",
  "settings.quota.none": "Nessuna",
  "settings.quota.noLimit": "Nessun limite",
  "settings.quota.noAllowance": "Nessuna quota: i download non sono limitati.",
  "settings.quota.usedOf": "{used} di {total} {per}",
  "settings.quota.renews": "Si rinnova {when}.",
  "settings.quota.held": "Trattenuto",
  "settings.quota.lifted": "Blocco tolto",
  "settings.quota.badAllowance":
    "Inserire la quota come numero di gigabyte, oppure lasciare vuoto per nessuna.",
  "settings.quota.badJobs": "Inserire un numero di job da 0 a 1000.",
  "settings.quota.badWeight": "Inserire un peso da 1 a 100.",
  "settings.quota.saved": "Quota di {name} salvata",
  "settings.quota.liftedToast": "Blocco di {name} tolto per questo periodo",
  "settings.quota.restoredToast": "Blocco di {name} ripristinato",
  "settings.quota.groupFor": "Quota di download di {name}",
  "settings.quota.save": "Salva {name}",
  "settings.quota.lift": "Togli il blocco di {name}",
  "settings.quota.restore": "Ripristina il blocco di {name}",
  "settings.quota.remove": "Rimuovi i limiti di {name}",
  "settings.webhooks.event.debridPremium": "Premium debrid in scadenza",
  "settings.webhooks.event.seedingGoal": "Obiettivo di seeding raggiunto",
  "settings.webhooks.event.killSwitch": "Kill switch dei torrent",
  "settings.webhooks.event.sourceDown":
    "Sorgente non funzionante o ripristinata",
} satisfies Record<keyof typeof settingsC, string>;
