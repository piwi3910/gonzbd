import type { settingsB } from "../en/settingsB.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itSettingsB = {
  "settings.import.neverMigrated": "Mai migrati, per scelta",
  "settings.import.queueAndHistory": "Coda e cronologia",
  "settings.import.summaryMore": "{list}, altri {count}",
  "settings.importPage.backupMade":
    "Prima è stato eseguito un backup di nome {name}. ",
  "settings.importPage.cancel": "Annulla l’importazione",
  "settings.importPage.changeHost":
    "Cambiare in questo l’host delle app che usano l’API, così usano Gonzo.",
  "settings.importPage.check.connected": "Connesso.",
  "settings.importPage.check.failed": "Non riuscito.",
  "settings.importPage.check.ok": "Ok.",
  "settings.importPage.check.problem": "Problema.",
  "settings.importPage.check.skipped": "Saltato.",
  "settings.importPage.checks.folders": "Controlli delle cartelle",
  "settings.importPage.checks.servers": "Controlli di connessione dei server",
  "settings.importPage.chooseFile": "Scegliere prima il file sabnzbd.ini.",
  "settings.importPage.col.item": "Elemento",
  "settings.importPage.col.outcome": "Esito",
  "settings.importPage.eyebrow": "Configurazione",
  "settings.importPage.finished": "Importazione terminata.",
  "settings.importPage.imported": "Cosa è stato importato",
  "settings.importPage.kind.apiKey": "Chiave API",
  "settings.importPage.kind.category": "Categoria",
  "settings.importPage.kind.folder": "Cartella",
  "settings.importPage.kind.rssFeed": "Feed RSS",
  "settings.importPage.kind.server": "Server",
  "settings.importPage.kind.speedLimit": "Limite di velocità",
  "settings.importPage.last.noRollback":
    "Non può più essere annullata perché le impostazioni sono cambiate dopo.",
  "settings.importPage.last.sub": "Applicata {when}.",
  "settings.importPage.last.title": "Ultima importazione",
  "settings.importPage.preview": "Anteprima dell’importazione",
  "settings.importPage.progress": "Avanzamento",
  "settings.importPage.reading": "Lettura…",
  "settings.importPage.rollback": "Annulla questa importazione",
  "settings.importPage.rollbackFailed": "Impossibile annullare: {error}",
  "settings.importPage.step.apply": "Applica",
  "settings.importPage.step.mapPaths": "Associa i percorsi",
  "settings.importPage.step.review": "Rivedi",
  "settings.importPage.step.upload": "Carica sabnzbd.ini",
  "settings.importPage.sub":
    "Nulla viene salvato finché non si applica. Viene conservata una copia di ripristino delle impostazioni attuali.",
  "settings.importPage.title": "Importa da SABnzbd",
  "settings.importPage.unavailable.body":
    "L’importazione da SABnzbd non è disponibile su questo server.",
  "settings.importPage.unavailable.title": "Importazione non disponibile",
  "settings.importPage.undo":
    "Annullabile in qualsiasi momento da Impostazioni › Backup e importazione.",
  "settings.importPage.upload.aria": "Carica sabnzbd.ini",
  "settings.importPage.upload.label":
    "File di configurazione di SABnzbd (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Porta da un file sabnzbd.ini server, categorie, chiavi API, feed RSS con i relativi filtri, sorter, cartelle e il limite di velocità. La coda e la cronologia non vengono importate e nessuno script viene eseguito.",
  "settings.importPage.upload.title": "Carica la configurazione",
  "settings.importPage.wrong": "Qualcosa è andato storto",
  "settings.importReview.all.caption":
    "Ogni impostazione di SABnzbd e cosa ne accade",
  "settings.importReview.all.summary":
    "Tutte le impostazioni nel file ({count})",
  "settings.importReview.apply":
    "Applica {count, plural, one {# impostazione} other {# impostazioni}}",
  "settings.importReview.categories.aria": "Categorie nel file",
  "settings.importReview.categories.title": "Categorie",
  "settings.importReview.category.changes": "Modifica {list}",
  "settings.importReview.category.changes.fallback": "la categoria",
  "settings.importReview.category.completeFolder": "(cartella dei completati)",
  "settings.importReview.category.import.aria": "Importa la categoria {name}",
  "settings.importReview.col.action": "Azione",
  "settings.importReview.col.category": "Categoria",
  "settings.importReview.col.check": "Controllo",
  "settings.importReview.col.connections": "Connessioni",
  "settings.importReview.col.detail": "Dettaglio",
  "settings.importReview.col.feed": "Feed",
  "settings.importReview.col.folder": "Cartella",
  "settings.importReview.col.import": "Importa",
  "settings.importReview.col.key": "Chiave",
  "settings.importReview.col.mapsTo": "Associato a",
  "settings.importReview.col.result": "Risultato",
  "settings.importReview.col.rules": "Regole",
  "settings.importReview.col.sabPath": "Percorso SABnzbd",
  "settings.importReview.col.scope": "Ambito",
  "settings.importReview.col.server": "Server",
  "settings.importReview.col.setting": "Impostazione",
  "settings.importReview.col.status": "Stato",
  "settings.importReview.conflicts.title":
    "Controllare questi prima di applicare",
  "settings.importReview.count.category":
    "{count, plural, one {# categoria} other {# categorie}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# server duplicato} other {# server duplicati}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# feed RSS} other {# feed RSS}}",
  "settings.importReview.count.key":
    "{count, plural, one {# chiave} other {# chiavi}}",
  "settings.importReview.count.path":
    "{count, plural, one {# percorso} other {# percorsi}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# percorso da associare} other {# percorsi da associare}}",
  "settings.importReview.count.server":
    "{count, plural, one {# server} other {# server}}",
  "settings.importReview.dup.addSecond": "Aggiungi come seconda voce",
  "settings.importReview.dup.replace": "Sostituisci l’attuale",
  "settings.importReview.dup.skip": "Salta, mantieni l’attuale",
  "settings.importReview.endNote":
    "Prima viene eseguito un backup delle impostazioni attuali, elencato in Impostazioni › Backup e importazione. Da lì è possibile annullare in qualsiasi momento.",
  "settings.importReview.failed": "L’importazione non è riuscita",
  "settings.importReview.feed.alreadyHere": "Già presente come {name}",
  "settings.importReview.feed.alreadyHere.fallback": "un feed",
  "settings.importReview.feed.import.aria": "Importa il feed {name}",
  "settings.importReview.feed.new": "Nuovo",
  "settings.importReview.feed.newOff": "Nuovo, disattivato",
  "settings.importReview.feed.notImported": "Non importato, {reason}",
  "settings.importReview.feeds.aria": "Feed RSS nel file",
  "settings.importReview.feeds.sub":
    "Gli indirizzi sono nascosti qui perché contengono la chiave dell’indexer. I feed mantengono lo stato attivo o disattivo, e ciò che elencano ora è segnato come già visto, così nulla viene scaricato alla loro prima esecuzione.",
  "settings.importReview.feeds.title": "Feed RSS",
  "settings.importReview.importing": "Importazione…",
  "settings.importReview.item.changed": "modificato",
  "settings.importReview.item.supported": "supportato",
  "settings.importReview.key.import.aria": "Importa la chiave {scope}",
  "settings.importReview.key.replaces": "Sostituisce la chiave attuale",
  "settings.importReview.key.same": "Uguale all’attuale",
  "settings.importReview.keys.aria": "Chiavi API nel file",
  "settings.importReview.keys.sub":
    "Conservate perché le app che usano l’API continuino a funzionare dopo aver cambiato il loro host",
  "settings.importReview.keys.title": "Chiavi API",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Queste impostazioni di SABnzbd non hanno un equivalente in Gonzo o sono fuori ambito",
  "settings.importReview.notImported.title": "Non importato",
  "settings.importReview.note.noTls": "senza TLS",
  "settings.importReview.note.priority": "priorità {n}",
  "settings.importReview.note.role": "ruolo {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "utente {name}",
  "settings.importReview.nothingSelected": "Nulla selezionato",
  "settings.importReview.path.free": " · {size} liberi",
  "settings.importReview.path.mapsTo.aria": "Associazione per {path}",
  "settings.importReview.path.notMapped": "Non associato",
  "settings.importReview.path.placeholder": "Scegli una cartella",
  "settings.importReview.paths.aria": "Cartelle da associare",
  "settings.importReview.paths.sub":
    "Le cartelle di SABnzbd provengono da un’altra macchina o container. Associare ciascuna a una cartella in cui Gonzo può scrivere.",
  "settings.importReview.paths.title": "Percorsi",
  "settings.importReview.scope.main": "Accesso completo",
  "settings.importReview.scope.nzb": "Solo aggiunta",
  "settings.importReview.server.addAs": "Aggiungi come {name}",
  "settings.importReview.server.addFallback":
    "Aggiungi come riserva, priorità {n}",
  "settings.importReview.server.cannotBeImported": "non importabile",
  "settings.importReview.server.cannotImport": "Impossibile importare",
  "settings.importReview.server.changes": "Modifica {list}",
  "settings.importReview.server.duplicate.aria":
    "Azione per il duplicato {name}",
  "settings.importReview.server.import.aria": "Importa il server {name}",
  "settings.importReview.server.matches": "Corrisponde a {name}",
  "settings.importReview.server.matches.fallback": "un server",
  "settings.importReview.server.new": "Nuovo",
  "settings.importReview.servers.aria": "Server nel file",
  "settings.importReview.servers.sub":
    "Le password restano oscurate; vengono importate così come sono",
  "settings.importReview.servers.title": "Server",
  "settings.importReview.speed.apply": "Applica il limite di velocità",
  "settings.importReview.speed.noLimit": "nessun limite",
  "settings.importReview.speed.none": "nessuno",
  "settings.importReview.speed.sub":
    "Il limite di SABnzbd {raw} diventa {limit}",
  "settings.importReview.speed.subCurrent":
    "Il limite di SABnzbd {raw} diventa {limit} (attualmente {current})",
  "settings.importReview.speed.title": "Limite di velocità",
  "settings.importReview.stat.allSupported": "Tutto è supportato",
  "settings.importReview.stat.needsDecision": "Richiede una decisione",
  "settings.importReview.stat.notSupported": "Non supportato",
  "settings.importReview.stat.nothingWaits": "Nulla attende una decisione",
  "settings.importReview.stat.settings": "impostazioni",
  "settings.importReview.stat.willImport": "Verrà importato",
  "settings.importReview.stillSab.body":
    "Importare le chiavi API non le sposta. Dopo l’applicazione, cambiare in ciascuna app l’host con questo, oppure fermare SABnzbd e dare a Gonzo la sua porta.",
  "settings.importReview.stillSab.title":
    "Le app che usano l’API puntano ancora a SABnzbd",
  "settings.integrationsPane.addFolder": "Aggiungi una cartella extra",
  "settings.integrationsPane.addMapping":
    "Aggiungi un’altra associazione di percorso",
  "settings.integrationsPane.anotherPath": "Un altro percorso",
  "settings.integrationsPane.anotherPath.hint":
    "Vince il percorso Gonzo corrispondente più lungo",
  "settings.integrationsPane.clientsSeen": "Client visti",
  "settings.integrationsPane.clientsSeen.hint":
    "Strumenti che hanno chiamato l’API nelle ultime {hours} h",
  "settings.integrationsPane.description":
    "Altri strumenti raggiungono Gonzo tramite la sua API a {where}, con la chiave qui sotto.",
  "settings.integrationsPane.extraFolder": "Cartella extra",
  "settings.integrationsPane.extraFolder.n": "Cartella extra {n}",
  "settings.integrationsPane.extraFolders":
    "Cartelle extra da cui l’API può aggiungere file",
  "settings.integrationsPane.extraFolders.hint":
    "Oltre alle cartelle monitorata, dei file incompleti e dei completati; per gli strumenti che aggiungono file NZB per percorso",
  "settings.integrationsPane.gonzoPath.n": "Percorso Gonzo {n}",
  "settings.integrationsPane.host": "host {host}, porta {port}",
  "settings.integrationsPane.keysFailed": "Impossibile caricare le chiavi API",
  "settings.integrationsPane.lastSeen": "Ultima volta visto: {list}",
  "settings.integrationsPane.noClient": "Ancora nessun client visto",
  "settings.integrationsPane.noneYet": "Ancora nessuno",
  "settings.integrationsPane.pathSeen": "Percorso visto dallo strumento",
  "settings.integrationsPane.pathSeen.hint":
    "Quando il container dello strumento monta i download altrove",
  "settings.integrationsPane.pathSeen.n": "Percorso visto dallo strumento {n}",
  "settings.integrationsPane.removeFolder": "Rimuovi la cartella extra {n}",
  "settings.integrationsPane.removeMapping":
    "Rimuovi l’associazione di percorso {n}",
  "settings.integrationsPane.report": "Segnala gli errori",
  "settings.integrationsPane.report.hint":
    "I job non riusciti vengono segnalati come falliti tramite l’API, così lo strumento che li ha aggiunti può scegliere un’altra release",
  "settings.integrationsPane.save.aria": "Salva le impostazioni di accesso API",
  "settings.integrationsPane.saved": "Impostazioni di accesso API salvate",
  "settings.integrationsPane.settingsFailed":
    "Impossibile caricare queste impostazioni",
  "settings.integrationsPane.title": "Accesso API",
  "settings.kioskDialogs.copyFailed": "Impossibile copiare",
  "settings.kioskDialogs.copyFailed.body":
    "Selezionare il link e copiarlo a mano.",
  "settings.kioskDialogs.copyLink": "Copia il link",
  "settings.kioskDialogs.link.description":
    "Copiarlo ora. Viene mostrato una sola volta; Gonzo ne conserva solo un hash e non può mostrarlo di nuovo.",
  "settings.kioskDialogs.link.hint":
    "Aprirlo una volta sul display. Accede come visualizzatore e poi rimuove il token dall’indirizzo.",
  "settings.kioskDialogs.link.hintRotated":
    "Il vecchio link ha smesso di funzionare e il chiosco è stato disconnesso. Aprire questo sul display.",
  "settings.kioskDialogs.link.label": "Link di accesso",
  "settings.kioskDialogs.link.title": "Link di accesso per {username}",
  "settings.kioskDialogs.linkCopied": "Link copiato",
  "settings.kioskDialogs.newLink.title": "Nuovo link di accesso per {username}",
  "settings.kioskDialogs.revoke.action": "Revoca il token",
  "settings.kioskDialogs.revoke.body":
    "{username} viene disconnesso subito e non può accedere finché non si ruota il token per creare un nuovo link.",
  "settings.kioskDialogs.revoke.title": "Revocare il token di {username}?",
  "settings.kioskDialogs.revoked": "Il token di {username} è stato revocato",
  "settings.kioskDialogs.rotate.action": "Ruota il token",
  "settings.kioskDialogs.rotate.body":
    "Il link attuale smette di funzionare e {username} viene disconnesso subito. Si ottiene un nuovo link da aprire sul display.",
  "settings.kioskDialogs.rotate.title": "Ruotare il token di {username}?",
  "settings.mcp.access": "Accesso",
  "settings.mcp.access.hint":
    "Inviare una chiave con l’ambito MCP (Chiavi API per app) o un token personale (Token API personali) come intestazione Bearer. Nient’altro è accettato, nemmeno nell’indirizzo.",
  "settings.mcp.address": "Indirizzo",
  "settings.mcp.address.hint":
    "Fornire questo indirizzo al client MCP dell’assistente",
  "settings.mcp.claudeCode": "Claude Code: aggiungerlo da un terminale",
  "settings.mcp.claudeConfig": "Claude Code: voce mcpServers (.mcp.json)",
  "settings.mcp.description":
    "Permette a un assistente IA di leggere la coda, la cronologia e perché un job attende o non è riuscito. Legge soltanto: nulla qui può modificare la coda, e i segreti vengono rimossi da ogni risposta.",
  "settings.mcp.desktop":
    "Il file di configurazione di Claude Desktop avvia programmi locali e non ha un campo per un’intestazione, quindi collegarlo tramite un programma che inoltra a questo indirizzo. Sostituire YOUR_KEY_OR_TOKEN con la chiave o il token.",
  "settings.mcp.enable": "Attiva il server MCP",
  "settings.mcp.enable.hint":
    "Disattivato per impostazione predefinita. Finché è disattivato, l’indirizzo risponde 404.",
  "settings.mcp.generic": "Qualsiasi client: indirizzo e intestazione",
  "settings.mcp.loadFailed":
    "Impossibile caricare le impostazioni del server MCP",
  "settings.mcp.off": "Il server MCP è disattivato",
  "settings.mcp.on": "Il server MCP è attivo",
  "settings.mcp.saveFailed":
    "Impossibile salvare le impostazioni del server MCP",
  "settings.mcp.title": "Server MCP",
  "settings.mcp.tools": "Strumenti: {tools}",
  "settings.qbit.address": "Indirizzo",
  "settings.qbit.address.hint":
    "Aggiungi Gonzo come client di download qBittorrent nell'app con questi valori",
  "settings.qbit.credentials": "Accesso",
  "settings.qbit.enable": "Attiva l'API compatibile con qBittorrent",
  "settings.qbit.enable.hint":
    "Attiva per impostazione predefinita. Finché è disattivata, l'API risponde 404.",
  "settings.qbit.host": "Host",
  "settings.qbit.keys":
    "Nome utente: qualsiasi. Password: una chiave API (principale o per app; il suo ambito limita ciò che l'app può fare).",
  "settings.qbit.loadFailed":
    "Impossibile caricare le impostazioni dell'API qBittorrent",
  "settings.qbit.off": "L'API compatibile con qBittorrent è disattivata",
  "settings.qbit.on": "L'API compatibile con qBittorrent è attiva",
  "settings.qbit.port": "Porta",
  "settings.qbit.saveFailed":
    "Impossibile salvare le impostazioni dell'API qBittorrent",
  "settings.qbit.urlBase": "Base dell'URL",
  "settings.qbit.urlBase.empty": "(vuota)",
  "settings.metricsSection.description":
    "Formato Prometheus su /metrics per Grafana o qualsiasi scraper",
  "settings.metricsSection.expose": "Esponi /metrics",
  "settings.metricsSection.expose.hint":
    "Richiede la chiave delle metriche, o nessuna dalla rete attendibile",
  "settings.metricsSection.getDashboard": "Ottieni il JSON della dashboard",
  "settings.metricsSection.grafana": "Dashboard Grafana",
  "settings.metricsSection.grafana.aria": "Indirizzo di Grafana",
  "settings.metricsSection.grafana.hint": "Link mostrato in Diagnostica",
  "settings.metricsSection.grafanaCleared": "Indirizzo di Grafana cancellato",
  "settings.metricsSection.grafanaSaved": "Indirizzo di Grafana salvato",
  "settings.metricsSection.loadFailed":
    "Impossibile caricare le impostazioni delle metriche",
  "settings.metricsSection.off": "/metrics è disattivato",
  "settings.metricsSection.on": "/metrics è attivo",
  "settings.metricsSection.saveFailed":
    "Impossibile salvare le impostazioni delle metriche",
  "settings.metricsSection.title": "Metriche",
  "settings.metricsSection.trusted": "Rete attendibile",
  "settings.metricsSection.trusted.aria":
    "La rete attendibile non richiede chiave",
  "settings.metricsSection.trusted.hint":
    "Gli indirizzi locali leggono /metrics senza chiave. Dietro un proxy, elencarlo prima come proxy attendibile",
  "settings.model.noLimit": "Nessun limite",
  "settings.model.pp.downloadOnly": "Solo download",
  "settings.model.pp.repairExtract": "Ripara ed estrai",
  "settings.model.pp.repairExtractDelete":
    "Ripara, estrai, elimina gli archivi",
  "settings.model.pp.repairOnly": "Solo riparazione",
  "settings.model.ppShort.downloadOnly": "Solo download",
  "settings.model.ppShort.repairExtract": "Ripara, estrai",
  "settings.model.ppShort.repairExtractDelete": "Ripara, estrai, elimina",
  "settings.model.ppShort.repairOnly": "Solo riparazione",
  "settings.model.priority.force": "Forzata",
  "settings.model.priority.high": "Alta",
  "settings.model.priority.low": "Bassa",
  "settings.model.priority.normal": "Normale",
  "settings.networkPane.listen": "Indirizzo di ascolto",
  "settings.networkPane.listen.hint":
    "Impostato con GONZO_LISTEN; cambiarlo richiede un riavvio",
  "settings.networkPane.news.description":
    "Un proxy SOCKS5 per le connessioni ai server di news. Un server può avere il proprio proxy nelle sue impostazioni, che prevale su questo. TLS resta da un capo all’altro: il certificato del server viene controllato rispetto al nome del server di news",
  "settings.networkPane.news.footerNote":
    "I server si riconnettono subito tramite di esso",
  "settings.networkPane.news.hint":
    "socks5://, con utente:password@ quando richiede un accesso. La password è oscurata qui, il che la nasconde alla vista ma non è cifratura. Lasciare vuoto per nessuno",
  "settings.networkPane.news.removed": "Proxy dei server di news rimosso",
  "settings.networkPane.news.save": "Salva il proxy dei server di news",
  "settings.networkPane.news.saved": "Proxy dei server di news salvato",
  "settings.networkPane.news.title": "Proxy dei server di news",
  "settings.networkPane.proxyAddress": "Indirizzo del proxy",
  "settings.networkPane.publicUrl": "URL pubblico",
  "settings.networkPane.publicUrl.hint":
    "L’indirizzo con cui si raggiunge Gonzo. Le passkey ne hanno bisogno dietro un reverse proxy. Si applica dopo un riavvio",
  "settings.networkPane.publicUrl.locked":
    "Impostato con GONZO_PUBLIC_URL o con il file di configurazione; modificarlo lì",
  "settings.networkPane.restartBody":
    "I proxy attendibili e l’URL pubblico vengono letti all’avvio di Gonzo. I valori salvati differiscono da quelli in uso.",
  "settings.verifyTls.title": "Controllo dei certificati",
  "settings.verifyTls.description":
    "Ogni chiamata verifica il certificato del server. Disattivalo solo per una destinazione con certificato autofirmato di cui ti fidi; la chiamata resta cifrata ma qualsiasi certificato viene accettato.",
  "settings.verifyTls.class.indexers": "Indexer",
  "settings.verifyTls.class.webhooks": "Webhook",
  "settings.verifyTls.class.remote": "Fonti remote",
  "settings.verifyTls.hint.indexers":
    "Ricerche e download dai tuoi indexer e da Prowlarr. Riguarda solo l’indirizzo proprio dell’indexer.",
  "settings.verifyTls.hint.webhooks":
    "Chiamate ai tuoi webhook di notifica. Riguarda solo l’indirizzo proprio del webhook.",
  "settings.verifyTls.hint.remote":
    "Fonti remote FTPS, WebDAV e S3. Un certificato fissato su una fonte deve comunque corrispondere.",
  "settings.verifyTls.confirm": "Capisco il rischio",
  "settings.verifyTls.confirm.hint":
    "Le chiamate per {classes} accetteranno qualsiasi certificato: qualcuno lungo il percorso potrebbe leggerle o modificarle e vedere le chiavi che trasportano.",
  "settings.verifyTls.save": "Salva controllo dei certificati",
  "settings.verifyTls.saved": "Controllo dei certificati salvato",
  "settings.verifyTls.footerNote":
    "I servizi debrid, il controllo degli aggiornamenti, l’installazione dei plugin e le destinazioni di backup verificano sempre. Ogni modifica è registrata nel registro attività.",
  "settings.verifyTls.warning.title":
    "Il controllo dei certificati è disattivato",
  "settings.verifyTls.warning.body":
    "I certificati non vengono verificati per {classes}. {count, plural, one {Questa chiamata accetta} other {Queste chiamate accettano}} qualsiasi certificato finché non riattivi il controllo.",
  "settings.networkPane.restartTitle":
    "Riavviare Gonzo per applicare queste impostazioni",
  "settings.networkPane.reverse.description":
    "Ciò che Gonzo ritiene del proxy che lo precede",
  "settings.networkPane.reverse.footerNote":
    "Si applica dopo il riavvio di Gonzo",
  "settings.networkPane.reverse.save":
    "Salva le impostazioni del reverse proxy",
  "settings.networkPane.reverse.saved":
    "Impostazioni del reverse proxy salvate",
  "settings.networkPane.reverse.title": "Reverse proxy",
  "settings.networkPane.trusted": "Proxy attendibili",
  "settings.networkPane.trusted.hint":
    "Indirizzi o intervalli CIDR, uno per riga, di cui si considerano attendibili X-Forwarded-For e X-Forwarded-Proto. Si applica dopo un riavvio",
  "settings.networkPane.trusted.locked":
    "Impostati con GONZO_TRUSTED_PROXIES o con il file di configurazione; modificarli lì",
  "settings.networkPane.web.description":
    "Un proxy per il recupero dei link, i webhook e il controllo degli aggiornamenti. I server Usenet non vengono raggiunti tramite di esso, vedere il proxy dei server di news qui sotto",
  "settings.networkPane.web.footerNote": "Si applica subito",
  "settings.networkPane.web.hint":
    "http://, https:// o socks5://, con utente:password@ quando richiede un accesso. Lasciare vuoto per nessuno",
  "settings.networkPane.web.removed": "Proxy delle richieste web rimosso",
  "settings.networkPane.web.save": "Salva il proxy delle richieste web",
  "settings.networkPane.web.saved": "Proxy delle richieste web salvato",
  "settings.networkPane.web.title": "Proxy delle richieste web",
  "settings.networkPane.what": "le impostazioni di rete",
  "settings.notifLog.event.backupUploadFailed":
    "Caricamento del backup non riuscito",
  "settings.notifLog.event.diskLow": "Disco quasi pieno",
  "settings.notifLog.event.jobAdded": "Job aggiunto",
  "settings.notifLog.event.jobCompleted": "Job completato",
  "settings.notifLog.event.jobFailed": "Job non riuscito",
  "settings.notifLog.event.jobNotImported": "Output non importato",
  "settings.notifLog.event.jobHeld": "Job trattenuto",
  "settings.notifLog.event.queueFinished": "Coda terminata",
  "settings.notifLog.event.queuePaused": "Coda in pausa",
  "settings.notifLog.event.queueResumed": "Coda ripresa",
  "settings.notifLog.event.quotaLow": "Quota del server",
  "settings.notifLog.event.serverDown": "Server non raggiungibile",
  "settings.notifLog.event.test": "Prova",
  "settings.notifLog.event.updateAvailable": "Aggiornamento disponibile",
  "settings.notifLog.method.email": "Email",
  "settings.notifLog.method.push": "Push web",
  "settings.notifLog.result.failed": "Non riuscita",
  "settings.notifLog.result.ok": "Inviata",
  "settings.notifLog.result.retrying": "Nuovo tentativo",
  "settings.notifLog.result.skipped": "Saltata",
  "settings.notificationLog.allChannels": "Tutti i canali",
  "settings.notificationLog.allEvents": "Tutti gli eventi",
  "settings.notificationLog.allResults": "Tutti i risultati",
  "settings.notificationLog.attempt": "tentativo {n}",
  "settings.notificationLog.channel": "Canale",
  "settings.notificationLog.days":
    "{count, plural, one {# giorno} other {# giorni}}",
  "settings.notificationLog.description":
    "Ogni evento scattato e ogni tentativo di consegnarlo, dal più recente",
  "settings.notificationLog.empty":
    "Non è ancora scattato nulla. Gli eventi compaiono qui man mano che accadono.",
  "settings.notificationLog.event": "Evento",
  "settings.notificationLog.footerNote":
    "I segreti e i token negli indirizzi dei webhook non vengono mai conservati. Le voci vecchie vengono rimosse dopo il periodo di conservazione.",
  "settings.notificationLog.keepFor": "Conserva per",
  "settings.notificationLog.loadMore": "Carica altro",
  "settings.notificationLog.noChannel":
    "Nessun canale era iscritto a questo evento.",
  "settings.notificationLog.noMatch":
    "Nessun evento corrisponde a questi filtri.",
  "settings.notificationLog.queuedAgain": "In coda per un nuovo invio.",
  "settings.notificationLog.resend": "Invia di nuovo",
  "settings.notificationLog.resend.aria": "Invia di nuovo a {name}",
  "settings.notificationLog.resend.theDestination": "la destinazione",
  "settings.notificationLog.result": "Risultato",
  "settings.notificationLog.skipped": "Saltata: {reason}",
  "settings.notificationLog.title": "Registro delle notifiche",
  "settings.notificationsSection.accessToken": "Token di accesso (facoltativo)",
  "settings.notificationsSection.addChannel": "Aggiungi canale",
  "settings.notificationsSection.appriseUrl": "URL di Apprise API",
  "settings.notificationsSection.configure": "Configura",
  "settings.notificationsSection.configure.aria": "Configura {name}",
  "settings.notificationsSection.description":
    "Dove Gonzo avvisa di errori, disco quasi pieno e server non raggiungibili",
  "settings.notificationsSection.documentation": "Documentazione di {type}",
  "settings.notificationsSection.editor.addTitle": "Aggiungi un canale {type}",
  "settings.notificationsSection.editor.description":
    "Le notifiche vengono inviate da Gonzo stesso. I segreti vengono memorizzati ma mai più mostrati.",
  "settings.notificationsSection.editor.editTitle": "Modifica il canale {type}",
  "settings.notificationsSection.editor.saveFailed":
    "Impossibile salvare il canale",
  "settings.notificationsSection.empty":
    "Ancora nessun canale. Aggiungerne uno per essere avvisati di errori, disco quasi pieno e server non raggiungibili.",
  "settings.notificationsSection.enabled.aria": "{name} attivato",
  "settings.notificationsSection.failed": "Non riuscito {time}",
  "settings.notificationsSection.footerNote":
    "Gli invii vengono ritentati alcune volte; un errore compare nel registro attività.",
  "settings.notificationsSection.from": "Da",
  "settings.notificationsSection.optional": "{label} (facoltativo)",
  "settings.notificationsSection.password": "Password",
  "settings.notificationsSection.port": "Porta",
  "settings.notificationsSection.security": "Sicurezza",
  "settings.notificationsSection.security.none":
    "Nessuna (nessuna password viene inviata)",
  "settings.notificationsSection.sendFor": "Invia per",
  "settings.notificationsSection.sent": "Inviato {time}",
  "settings.notificationsSection.serverUrl": "URL del server",
  "settings.notificationsSection.signingSecret":
    "Segreto di firma (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "Host SMTP",
  "settings.notificationsSection.stored":
    "Memorizzato. Digitare un nuovo valore per sostituirlo.",
  "settings.notificationsSection.tag": "Tag (facoltativo)",
  "settings.notificationsSection.test.aria": "Invia una prova tramite {name}",
  "settings.notificationsSection.testSent":
    "Notifica di prova inviata tramite {name}.",
  "settings.notificationsSection.title": "Notifiche",
  "settings.notificationsSection.to": "A",
  "settings.notificationsSection.to.hint":
    "Separare più indirizzi con virgole.",
  "settings.notificationsSection.topic": "Argomento",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Memorizzato. Digitare un nuovo URL per sostituirlo.",
  "settings.notificationsSection.username": "Nome utente",
  "settings.postProcessSection.action.download": "Scarica comunque",
  "settings.postProcessSection.action.fail":
    "Fallisci subito e segnalalo tramite l’API",
  "settings.postProcessSection.action.pause": "Metti in pausa e chiedi",
  "settings.postProcessSection.check": "Controlla i nuovi job",
  "settings.postProcessSection.check.aria": "Controllo di integrità",
  "settings.postProcessSection.check.hint":
    "Campiona il {percent} degli articoli, almeno {min}, su ogni server attivo",
  "settings.postProcessSection.deobfuscate": "Rinomina i file offuscati",
  "settings.postProcessSection.deobfuscate.hint":
    "Dà ai file con nomi simili a hash il loro vero nome, ricavato dalle intestazioni degli archivi, dall’oggetto dell’NZB o dal tipo di file, e dà al file multimediale più grande il nome del job. Ogni rinomina è elencata nel log del job",
  "settings.postProcessSection.directUnpack":
    "Estrazione diretta per impostazione predefinita",
  "settings.postProcessSection.directUnpack.hint":
    "Estrae gli archivi mentre il resto viene scaricato; finisce prima sui job grandi, ma usa più I/O del disco",
  "settings.postProcessSection.failEarly": "Soglia di fallimento anticipato",
  "settings.postProcessSection.failEarly.hint":
    "Segnala subito l’errore tramite l’API",
  "settings.postProcessSection.hardlink":
    "Crea hard link dei file terminati durante il download",
  "settings.postProcessSection.hardlink.hint":
    "Un file completo e verificato (non un archivio né un file di ripristino) viene collegato nella cartella del job in Completati appena è pronto. L’output finale mantiene i link; se il job non riesce, vengono rimossi di nuovo. Richiede Incompleti e Completati sullo stesso filesystem.",
  "settings.postProcessSection.hardlink.notPossible":
    "Non possibile ora: {reason}",
  "settings.postProcessSection.health.description":
    "Chiede a ogni server se esiste un campione di articoli prima di spendere banda",
  "settings.postProcessSection.health.title":
    "Controllo di integrità prima del download",
  "settings.postProcessSection.healthNote":
    "Le impostazioni del controllo di integrità sono in {link}.",
  "settings.postProcessSection.healthNote.link": "Archiviazione e categorie",
  "settings.postProcessSection.incomplete": "Quando un job sembra incompleto",
  "settings.postProcessSection.incomplete.aria": "Azione per incompleto",
  "settings.postProcessSection.incomplete.hint":
    "Sotto la soglia riparabile anche con par2",
  "settings.postProcessSection.removeSamples": "Rimuovi i file di esempio",
  "settings.postProcessSection.removeSamples.hint":
    "Elimina i file chiamati sample o proof molto più piccoli del video principale, e le cartelle che restano vuote. I file che non fanno parte del job non vengono mai toccati",
  "settings.postProcessSection.sampleRateError":
    "Inserire una percentuale da 0,1% a 100%.",
  "settings.postProcessSection.sampleSize": "Dimensione del campione",
  "settings.postProcessSection.sampleSize.hint":
    "Quota degli articoli di un job su cui interrogare",
  "settings.postProcessSection.saveHealth.aria":
    "Salva il controllo di integrità",
  "settings.postProcessSection.saveUnpacking.aria": "Salva l’estrazione",
  "settings.postProcessSection.saved":
    "Impostazioni di post-elaborazione salvate",
  "settings.postProcessSection.skipExt": "Lascia stare queste estensioni",
  "settings.postProcessSection.skipExt.aria": "Estensioni da lasciare stare",
  "settings.postProcessSection.skipExt.hint":
    "I file con queste estensioni non vengono mai rinominati con il nome del job, ad esempio .iso .avi",
  "settings.postProcessSection.threshold.aria": "Soglia",
  "settings.postProcessSection.thresholdError": "Inserire da 0% a 100%.",
  "settings.postProcessSection.unpacking.description":
    "Le categorie possono sostituirla nel pannello Archiviazione e categorie",
  "settings.postProcessSection.unpacking.title": "Estrazione",
  "settings.postProcessSection.what": "le impostazioni di post-elaborazione",
  "settings.push.blocked":
    "Le notifiche sono bloccate per questo sito. Consentirle nelle impostazioni del sito del browser, poi riprovare.",
  "settings.push.needsBrowser": "Il push richiede un browser.",
  "settings.push.needsHttps":
    "Il push richiede HTTPS (o localhost). Aprire Gonzo tramite HTTPS per attivarlo.",
  "settings.push.unsupported": "Questo browser non supporta il Web Push.",
  "push.action.open": "Apri",
  "push.action.remove": "Rimuovi dalla cronologia",
  "push.action.resume": "Riprendi",
  "push.action.retry": "Riprova",
  "push.result.remove":
    "{name} è stato rimosso dalla cronologia. I suoi file sono conservati.",
  "push.result.resume": "Download ripresi.",
  "push.result.resumeJob": "{name} è ripreso.",
  "push.result.retry": "{name} è di nuovo in coda.",
  "push.result.unreachable":
    "Impossibile raggiungere Gonzo. Aprire l’app per riprovare.",
  "settings.quotaAlerts.alertAt": "Avvisa al",
  "settings.quotaAlerts.alertAt.hint":
    "Percentuale della quota di un server, separata da virgole (da 1 a 100, fino a sei)",
  "settings.quotaAlerts.description":
    "Avvisa quando la quota di un server si esaurisce",
  "settings.quotaAlerts.enabled": "Avvisa quando una quota si esaurisce",
  "settings.quotaAlerts.enabled.aria": "Avvisi di quota attivati",
  "settings.quotaAlerts.enabled.hint":
    "Disattivare per fermare ogni avviso di quota; le percentuali vengono conservate",
  "settings.quotaAlerts.footerNote":
    "Ogni avviso viene inviato una volta per periodo di quota. I canali scelgono se riceverlo con l’evento Quota del server.",
  "settings.quotaAlerts.off": "Gli avvisi di quota sono disattivati.",
  "settings.quotaAlerts.on": "Gli avvisi di quota sono attivi.",
  "settings.quotaAlerts.percentages.aria": "Percentuali di avviso",
  "settings.quotaAlerts.percentages.error":
    "Inserire percentuali intere da 1 a 100",
  "settings.quotaAlerts.saved": "Percentuali degli avvisi di quota salvate.",
  "settings.quotaAlerts.title": "Avvisi di quota",
  "settings.resetSection.clearFailed": "Impossibile cancellare la cronologia",
  "settings.resetSection.clearHistory": "Cancella la cronologia",
  "settings.resetSection.clearHistory.hint":
    "Rimuove ogni job terminato dalla Cronologia; i file scaricati restano su disco",
  "settings.resetSection.clearHistory.hintCount":
    "Rimuove {count, plural, one {# riga} other {# righe}}; i file restano su disco",
  "settings.resetSection.clearModal.all":
    "Ogni job terminato viene rimosso dalla Cronologia.",
  "settings.resetSection.clearModal.count":
    "Rimuove {count, plural, one {# riga} other {# righe}} dalla Cronologia.",
  "settings.resetSection.clearModal.files":
    "I file nella cartella dei completati non vengono toccati.",
  "settings.resetSection.clearModal.title": "Cancellare tutta la cronologia?",
  "settings.resetSection.description": "Non si possono annullare",
  "settings.resetSection.forgetModal.body":
    "Svuota i grafici delle Statistiche, azzera i contatori di ogni server e fa ripartire da zero l’apprendimento dell’ottimizzatore delle connessioni. Job, cronologia, uso delle quote e limiti manuali di connessioni restano. Non si può annullare.",
  "settings.resetSection.forgetModal.title":
    "Dimenticare le statistiche dei server?",
  "settings.resetSection.forgetStats": "Dimentica le statistiche dei server",
  "settings.resetSection.forgetStats.hint":
    "Azzera i contatori e l’apprendimento dell’ottimizzatore",
  "settings.resetSection.removed":
    "{count, plural, one {Rimossa {n} riga} other {Rimosse {n} righe}} dalla cronologia",
  "settings.resetSection.removed.body":
    "I file su disco non sono stati toccati.",
  "settings.resetSection.resetStats": "Azzera le statistiche",
  "settings.resetSection.statsFailed": "Impossibile azzerare le statistiche",
  "settings.resetSection.statsReset": "Statistiche dei server azzerate",
  "settings.resetSection.statsReset.body":
    "Aggregazioni, contatori dei server e apprendimento dell’ottimizzatore sono stati cancellati.",
  "settings.resetSection.title": "Azzeramento",
  "settings.rss.action.accept": "Accetta",
  "settings.rss.action.accept.hint":
    "Aggiunge l’elemento quando corrisponde, e si ferma",
  "settings.rss.action.reject": "Rifiuta",
  "settings.rss.action.reject.hint":
    "Salta l’elemento quando corrisponde, e si ferma",
  "settings.rss.action.require": "Richiedi",
  "settings.rss.action.require.hint":
    "Salta l’elemento a meno che non corrisponda; se corrisponde, passa alla regola successiva",
  "settings.rss.decision.accept": "Accetta · regola {rule}",
  "settings.rss.decision.ignored": "Ignorato",
  "settings.rss.decision.reject": "Rifiuta",
  "settings.rss.decision.rejectRule": "Rifiuta · regola {rule}",
  "settings.rss.interval.days": "{n} g",
  "settings.rss.interval.hours": "{n} h",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "La priorità della categoria",
  "settings.rss.priority.force": "Forzata",
  "settings.rss.priority.high": "Alta",
  "settings.rss.priority.low": "Bassa",
  "settings.rss.priority.normal": "Normale",
  "settings.rss.sets.category": "categoria {value}",
  "settings.rss.sets.paused": "aggiunto in pausa",
  "settings.rss.sets.priority": "priorità {priority}",
  "settings.rss.tests.atLeast": "almeno {size}",
  "settings.rss.tests.atMost": "al massimo {size}",
  "settings.rss.tests.category": "categoria {value}",
  "settings.rss.tests.everyItem": "ogni elemento",
  "settings.rss.tests.maxAge": "meno di {hours} h di età",
  "settings.rss.tests.sizeRange": "da {min} a {max}",
  "settings.rss.tests.title": "titolo {value}",
  "settings.rssFeedEditor.addTitle": "Aggiungi feed",
  "settings.rssFeedEditor.added": "Feed aggiunto",
  "settings.rssFeedEditor.added.body":
    "Verrà letto a breve. Ciò che elenca ora è segnato come già visto, quindi nulla viene aggiunto finché non si aggiungono regole e compare un nuovo elemento.",
  "settings.rssFeedEditor.address": "Indirizzo",
  "settings.rssFeedEditor.address.hint":
    "Mostrato senza la sua chiave. Lasciarlo per mantenere l’indirizzo memorizzato, oppure incollarne uno nuovo",
  "settings.rssFeedEditor.address.hintNew":
    "La chiave al suo interno viene memorizzata come segreto e mostrata oscurata",
  "settings.rssFeedEditor.address.hintRevealed":
    "Mostrato con la sua chiave. Il salvataggio lo mantiene così com’è",
  "settings.rssFeedEditor.answers":
    "Il feed risponde con {count, plural, one {# elemento} other {# elementi}}.",
  "settings.rssFeedEditor.backlog": "Prendi l’arretrato al primo recupero",
  "settings.rssFeedEditor.backlog.hint":
    "Se disattivato, il primo recupero segna solo come visto ciò che il feed elenca. Se attivo, gli elementi elencati vengono controllati con le regole come se fossero nuovi, fino a 100 per recupero.",
  "settings.rssFeedEditor.torrent": "Accetta torrent",
  "settings.rssFeedEditor.torrent.hint":
    "Disattivato di default. Attivalo per un feed di torrent (un feed Torznab, o qualsiasi feed con link magnet o file .torrent): un elemento che una regola accetta avvia allora un download torrent, che entra in uno swarm. Un feed senza questa impostazione non avvia mai un torrent.",
  "settings.rssFeedEditor.category": "Categoria",
  "settings.rssFeedEditor.category.hint": "Una regola può impostarne un’altra",
  "settings.rssFeedEditor.category.none":
    "Nessuna, decide la corrispondenza delle categorie",
  "settings.rssFeedEditor.check": "Controlla il feed",
  "settings.rssFeedEditor.checkEvery": "Controlla ogni",
  "settings.rssFeedEditor.deleteConfirm": "Elimina il feed e le sue regole",
  "settings.rssFeedEditor.deleted": "{name} eliminato",
  "settings.rssFeedEditor.editTitle": "Modifica feed · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexer, TV",
  "settings.rssFeedEditor.priority": "Priorità",
  "settings.rssFeedEditor.revealFailed": "Impossibile mostrare l’indirizzo",
  "settings.rssFeedEditor.saveFailed": "Impossibile salvare il feed",
  "settings.rssFeedEditor.saved": "Feed salvato",
  "settings.rssFeedEditor.showKey": "Mostra la chiave",
  "settings.rssHistory.caption": "Elementi presi dai feed",
  "settings.rssHistory.col.feed": "Feed",
  "settings.rssHistory.col.item": "Elemento",
  "settings.rssHistory.col.rule": "Regola",
  "settings.rssHistory.col.when": "Quando",
  "settings.rssHistory.couldNotAdd": "Non è stato possibile aggiungerlo",
  "settings.rssHistory.empty": "Ancora nulla è stato aggiunto da un feed.",
  "settings.rssHistory.notAdded": "Non aggiunto",
  "settings.rssHistory.sub":
    "Ogni elemento aggiunto da un feed viene ricordato, così non viene mai aggiunto due volte, anche quando il feed lo elenca di nuovo.",
  "settings.rssHistory.title": "Elementi presi",
  "settings.rssHistory.what": "gli elementi presi",
  "settings.rssPane.addFeed": "Aggiungi feed",
  "settings.rssPane.added": "{n} aggiunti",
  "settings.rssPane.changeFailed": "Impossibile modificare {name}",
  "settings.rssPane.col.actions": "Azioni",
  "settings.rssPane.col.every": "Ogni",
  "settings.rssPane.col.feed": "Feed",
  "settings.rssPane.col.lastFetch": "Ultimo recupero",
  "settings.rssPane.col.on": "Attivo",
  "settings.rssPane.col.rules": "Regole",
  "settings.rssPane.couldNotBeRead": "impossibile leggere",
  "settings.rssPane.edit.aria": "Modifica {name}",
  "settings.rssPane.empty":
    "Ancora nessun feed. Aggiungere l’indirizzo RSS di un indexer, poi dargli delle regole su cosa prendere.",
  "settings.rssPane.enable.aria": "Attiva {name}",
  "settings.rssPane.fetchAll": "Recupera tutti ora",
  "settings.rssPane.fetchFailed": "Impossibile recuperare {name}",
  "settings.rssPane.fetchNow.aria": "Recupera {name} ora",
  "settings.rssPane.fetchStartFailed": "Impossibile avviare il recupero",
  "settings.rssPane.fetchingAll": "Recupero di ogni feed",
  "settings.rssPane.fetchingAll.body":
    "I risultati compaiono nell’elenco a breve.",
  "settings.rssPane.noRules": "Nessuna",
  "settings.rssPane.notFetched": "Non ancora recuperato",
  "settings.rssPane.read": "{name} letto",
  "settings.rssPane.readResult":
    "{items, plural, one {# elemento} other {# elementi}}, {taken} aggiunti.",
  "settings.rssPane.seeded":
    "{count, plural, one {# elemento segnato come visto} other {# elementi segnati come visti}}. Tutto ciò che è nuovo da ora in poi viene controllato con le regole.",
  "settings.rssPane.status.items":
    "{count, plural, one {# elemento} other {# elementi}} · {time}",
  "settings.rssPane.statusError": "Errore",
  "settings.rssPane.sub":
    "Gonzo legge ogni feed secondo il suo intervallo e aggiunge gli elementi che le sue regole accettano. Un elemento che nessuna regola di accettazione prende viene ignorato, quindi un feed senza regole non aggiunge nulla. Il primo recupero di un feed segna come visto ciò che elenca.",
  "settings.rssPane.title": "Feed RSS",
  "settings.rssPane.unavailable": "I feed RSS non sono disponibili",
  "settings.rssPane.unreadable": "Impossibile leggere {name}",
  "settings.rssPane.what": "i feed RSS",
  "settings.rssPreview.caption": "Elementi nel feed",
  "settings.rssPreview.col.age": "Età",
  "settings.rssPreview.col.decidedBy": "Deciso da",
  "settings.rssPreview.col.fetchNow": "Un recupero ora",
  "settings.rssPreview.col.item": "Elemento",
  "settings.rssPreview.col.size": "Dimensione",
  "settings.rssPreview.empty":
    "Eseguire l’anteprima per vedere gli elementi del feed rispetto alle regole salvate.",
  "settings.rssPreview.ignored": " · Ignorati: {count}",
  "settings.rssPreview.notAdded": "Non aggiunto",
  "settings.rssPreview.remembered.failed": "Non è stato possibile aggiungerlo",
  "settings.rssPreview.remembered.seen":
    "Visto prima dell’esecuzione delle regole",
  "settings.rssPreview.remembered.taken": "Già aggiunto",
  "settings.rssPreview.rule": "Regola {n}: {count}",
  "settings.rssPreview.run": "Esegui l’anteprima",
  "settings.rssPreview.runAgain": "Esegui di nuovo",
  "settings.rssPreview.sub":
    "Legge il feed ora e mostra cosa farebbe ogni regola con ogni elemento. Nulla viene aggiunto.",
  "settings.rssPreview.summary":
    "{total, plural, one {# elemento} other {# elementi}}, {would} verrebbero aggiunti. ",
  "settings.rssPreview.title": "Anteprima",
  "settings.rssPreview.wouldAdd": "Verrebbe aggiunto",
  "settings.rssRules.accepted":
    "Cosa ottiene un elemento accettato, al posto delle impostazioni del feed. Lasciare un campo com’è per mantenerle.",
  "settings.rssRules.action": "Azione",
  "settings.rssRules.addPaused": "Aggiungi il job in pausa",
  "settings.rssRules.addRule": "Aggiungi regola",
  "settings.rssRules.addTitle": "Aggiungi una regola a {name}",
  "settings.rssRules.added": "Regola aggiunta",
  "settings.rssRules.caption": "Regole di {name}",
  "settings.rssRules.category": "Categoria",
  "settings.rssRules.category.feed": "La categoria del feed",
  "settings.rssRules.categoryMatches": "La categoria corrisponde a",
  "settings.rssRules.categoryMatches.hint":
    "La categoria propria del feed, come TV > HD. Stessa sintassi",
  "settings.rssRules.col.action": "Azione",
  "settings.rssRules.col.actions": "Azioni",
  "settings.rssRules.col.drag": "Trascina",
  "settings.rssRules.col.gets": "Ottiene",
  "settings.rssRules.col.matches": "Quando l’elemento corrisponde",
  "settings.rssRules.default":
    "Qualsiasi elemento che nessuna regola di accettazione ha preso",
  "settings.rssRules.defaultNoRules":
    "Qualsiasi elemento che nessuna regola di accettazione ha preso. Questo feed non ha regole, quindi non aggiunge nulla",
  "settings.rssRules.delete": "Elimina la regola {n}",
  "settings.rssRules.deleteFailed": "Impossibile eliminare la regola",
  "settings.rssRules.deleted": "Regola {n} eliminata",
  "settings.rssRules.editTitle": "Modifica regola",
  "settings.rssRules.hoursError": "Inserire ore intere.",
  "settings.rssRules.ignore": "Ignora",
  "settings.rssRules.largest": "Dimensione massima",
  "settings.rssRules.moveDown": "Sposta giù la regola {n}",
  "settings.rssRules.moveUp": "Sposta su la regola {n}",
  "settings.rssRules.name": "Nome (facoltativo)",
  "settings.rssRules.name.placeholder": "Episodi 1080p",
  "settings.rssRules.oldest": "Più vecchio, in ore",
  "settings.rssRules.oldest.hint": "Un elemento senza data nel feed non passa",
  "settings.rssRules.priority": "Priorità",
  "settings.rssRules.priority.feed": "La priorità del feed",
  "settings.rssRules.reorderFailed": "Impossibile riordinare le regole",
  "settings.rssRules.saveFailed": "Impossibile salvare la regola",
  "settings.rssRules.saveRule": "Salva regola",
  "settings.rssRules.saved": "Regola salvata",
  "settings.rssRules.sizeError": "Inserire una dimensione come 500 MB o 2 GB.",
  "settings.rssRules.smallest": "Dimensione minima",
  "settings.rssRules.smallest.hint":
    "Un elemento senza dimensione nel feed non supera un test di dimensione",
  "settings.rssRules.sub":
    "Le regole vengono eseguite dall’alto in basso. Decide la prima regola di accettazione o rifiuto che corrisponde. Una regola Richiedi salta l’elemento a meno che non corrisponda, e altrimenti passa alla regola successiva. Un elemento che nessuna regola di accettazione prende viene ignorato. Trascinare per riordinare.",
  "settings.rssRules.syntax":
    "Un carattere jolly (* qualsiasi testo, ? un carattere) che corrisponde all’intero valore, oppure re: e un’espressione regolare che ne corrisponde a una parte. Maiuscole e minuscole sono ignorate",
  "settings.rssRules.title": "Regole · {name}",
  "settings.rssRules.titleMatches": "Il titolo corrisponde a",
  "settings.rssRules.what": "le regole",
  "settings.settings.backUpNow": "Esegui il backup ora",
  "settings.settings.backupFailed": "Il backup non è riuscito",
  "settings.settings.backupMade": "Backup eseguito",
  "settings.settings.backupMade.body":
    "{name} è nell’elenco di Backup e importazione.",
  "settings.settings.eyebrow": "Configurazione",
  "settings.settings.importIni": "Importa sabnzbd.ini",
  "settings.settings.notBuilt": "Questo pannello non è ancora realizzato.",
  "settings.settings.sub":
    "Le modifiche si applicano al salvataggio; ogni sezione mostra cosa riguarda",
  "settings.settings.title": "Impostazioni",
  "settings.notifLog.event.debridPremium": "Premium debrid in scadenza",
  "settings.notifLog.event.seedingGoal": "Obiettivo di seeding raggiunto",
  "settings.notifLog.event.killSwitch": "Kill switch dei torrent",
  "settings.notifLog.event.sourceDown":
    "Sorgente non funzionante o ripristinata",
} satisfies Record<keyof typeof settingsB, string>;
