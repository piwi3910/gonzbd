import type { add } from "../en/add.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itAdd = {
  "add.toast.added":
    "{count, plural, one {# download aggiunto} other {# download aggiunti}} alla coda{paused, select, yes {, in pausa} other {}}{refused, plural, =0 {} one {; # NZB negli archivi rifiutato come duplicato} other {; # NZB negli archivi rifiutati come duplicati}}.",
  "add.priority.force": "Forzata",
  "add.priority.high": "Alta",
  "add.priority.normal": "Normale",
  "add.priority.low": "Bassa",
  "add.pp.downloadOnly": "Solo download",
  "add.pp.repairOnly": "Solo riparazione",
  "add.pp.repairExtract": "Ripara ed estrai",
  "add.pp.repairExtractDelete": "Ripara, estrai ed elimina gli archivi",
  "add.ppWords.downloadOnly": "solo download",
  "add.ppWords.repair": "ripara",
  "add.ppWords.repairExtract": "ripara, estrai",
  "add.ppWords.repairExtractDelete": "ripara, estrai, elimina",
  "add.dup.alreadyDownloaded": "Già scaricato {when}",
  "add.dup.alreadyQueued": "Già in coda",
  "add.dup.byHash": "in base all’hash dell’NZB",
  "add.dup.byName": "in base al nome",
  "add.dup.whenToday": "oggi alle {time}",
  "add.dup.whenOn": "il {date}",
  "add.dup.matchesHistory":
    "{name} corrisponde a un job completato {when} {how}.",
  "add.dup.matchesQueue": "{name} corrisponde a {job}, che è in coda ({how}).",
  "add.smart.action.refuse":
    "aggiunto normalmente, perché vengono rifiutate solo le copie esatte",
  "add.smart.action.allow": "aggiunto, con una nota che indica l’originale",
  "add.smart.action.pause": "aggiunto in pausa finché non si decide",
  "add.smart.action.fail": "non scaricato: aggiunto come non riuscito",
  "add.smart.action.backup":
    "aggiunto in pausa; parte se l’originale non riesce",
  "add.smart.inHistory": "nella cronologia",
  "add.smart.inQueue": "in coda",
  "add.smart.note":
    "Stessa release ({detail}) di {job} ({where}). Verrà {action}.",
  "add.dialog.tooMany":
    "Una richiesta accetta al massimo {max} file e URL; ne entrano ancora {room}.",
  "add.dialog.urlEmpty":
    "Inserire un link per riga: un URL http o https o un link magnet",
  "add.dialog.urlBad": "Non è un URL né un link magnet: {url}",
  "add.dialog.descriptionEmpty":
    "Aggiungi file e link di qualsiasi protocollo: Usenet, BitTorrent, web, file remoti o debrid",
  "add.dialog.checking": "Controllo dei duplicati…",
  "add.dialog.ready":
    "{count, plural, one {# file pronto} other {# file pronti}} · {size}",
  "add.dialog.categoryDefaultWith": "Predefinito della categoria: {level}",
  "add.dialog.categoryDefault": "Predefinito della categoria",
  "add.dialog.title": "Aggiungi download",
  "add.kind.unsupportedNote":
    "I download {kinds} non sono ancora supportati. Rimuoverli per aggiungere il resto.",
  "add.kind.notSupported": "Non ancora supportato",
  "add.kind.remote": "File remoto",
  "add.kind.viaDebrid": "{kind} tramite debrid",
  "add.row.debrid": "Invia a un servizio debrid",
  "add.row.debrid.hint":
    "Un servizio debrid recupera il link, il torrent o il link magnet dal suo lato, e Gonzo scarica il risultato da lì.",
  "add.row.sequential": "Scarica in ordine",
  "add.row.sequential.hint":
    "Recupera i pezzi in ordine, così un video può essere riprodotto mentre si scarica. Può essere più lento.",
  "add.form.debrid": "Account debrid",
  "add.form.debrid.byCategory": "Come dice la categoria",
  "add.form.debrid.hint":
    "L'account che recupera ciò che viene inviato a debrid. I torrent di una categoria che li invia a un account vanno lì senza chiedere.",
  "add.kind.http": "File web",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Un link a un file che non è un NZB, come un archivio, un’immagine disco o un video, parte come file web. Cambialo nella sua riga se non è corretto.",
  "add.row.webFile": "Scarica come file web",
  "add.row.webFile.hint":
    "Scarica il link così com’è, senza leggerlo come NZB.",
  "add.row.checksumFor.aria": "Checksum di {name}",
  "add.row.checksum.placeholder": "Checksum, facoltativo (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB da URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Aggiungi in pausa",
  "add.dialog.addCount":
    "{count, plural, one {Aggiungi # download} other {Aggiungi # download}}",
  "add.dialog.couldNotAdd": "Impossibile aggiungere i download",
  "add.tabs.upload": "Carica",
  "add.tabs.url": "Da URL",
  "add.tabs.paste": "Incolla NZB",
  "add.dropzone.title": "Trascinare qui file NZB, torrent o Metalink",
  "add.dropzone.or": "oppure",
  "add.dropzone.browse": "sfogliare",
  "add.dropzone.limit":
    "fino a {count, plural, one {# file} other {# file}} alla volta",
  "add.dropzone.files.aria": "File da scaricare",
  "add.url.label": "URL e link magnet",
  "add.url.hint":
    "Un link per riga: un link web, un link magnet, l’indirizzo di un file .torrent o un percorso remoto. Un torrent viene confrontato con i lavori in base all’info hash, un link web o remoto in base all’indirizzo; un link NZB solo in base al nome, perché viene scaricato all’aggiunta del lavoro.",
  "add.url.add": "Aggiungi URL",
  "add.paste.name": "Nome",
  "add.paste.name.placeholder": "incollato",
  "add.paste.document": "Documento NZB",
  "add.paste.add": "Aggiungi NZB incollato",
  "add.list.aria": "File da aggiungere",
  "add.row.couldNotCheck": "Impossibile controllare: {error}",
  "add.row.healthErrorAdd": "{error}. È comunque possibile aggiungerlo.",
  "add.row.fetchedWhenAdded": "scaricato all’aggiunta",
  "add.row.entries":
    "{count, plural, one {# NZB, un job ciascuno} other {# NZB, un job ciascuno}}",
  "add.row.checking": "controllo in corso…",
  "add.row.categoryGuess": "categoria stimata: {category}",
  "add.row.noGuess": "nessuna categoria stimata",
  "add.row.categoryFor.aria": "Categoria per {name}",
  "add.row.categorySame": "Stessa ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Priorità per {name}",
  "add.row.priorityDefault": "Predefinita",
  "add.row.entriesIn.aria": "NZB in {name}",
  "add.row.entryDuplicate": "duplicato di un job in coda o nella cronologia",
  "add.row.remove.aria": "Rimuovi il file {name}",
  "add.badge.checking": "Controllo",
  "add.badge.notNzb": "Non è un NZB",
  "add.badge.addingAgain": "Aggiunto di nuovo",
  "add.badge.repeated": "Ripetuto in questo elenco",
  "add.badge.health": "Integrità {pct}",
  "add.badge.valid": "NZB valido",
  "add.dups.title": "{count, plural, one {# duplicato} other {# duplicati}}",
  "add.dups.addAnyway": "Aggiungi comunque",
  "add.dups.twice": "{name} compare due volte in questo elenco.",
  "add.dups.skippedOne": "Verrà saltato, a meno di aggiungerlo comunque.",
  "add.dups.skippedMany": "Verranno saltati, a meno di aggiungerli comunque.",
  "add.forced.title":
    "{count, plural, one {# duplicato verrà aggiunto} other {# duplicati verranno aggiunti}}",
  "add.forced.skip": "Salta",
  "add.forced.body": "Vengono aggiunti anche se esiste già lo stesso download.",
  "add.form.category": "Categoria",
  "add.form.categoryAuto": "Auto dal nome",
  "add.form.categoryHint": "Auto usa la stima di ogni file",
  "add.form.postProcessing": "Post-elaborazione",
  "add.form.priority": "Priorità",
  "add.form.password": "Password dell’archivio",
  "add.form.password.placeholder": "Vuoto usa la password presente nell’NZB",
  "add.form.password.hint": "Letta anche da un tag {tag} nel nome del file",
  "add.advanced.title": "Avanzate",
  "add.advanced.meta": "{count, plural, one {# opzione} other {# opzioni}}",
  "add.advanced.rename": "Rinomina job",
  "add.advanced.renameMany":
    "La ridenominazione vale quando si aggiunge un solo download",
  "add.advanced.renameOne": "Lasciare vuoto per usare il nome del file",
  "add.advanced.outputDir": "Cartella di output personalizzata",
  "add.advanced.outputDir.placeholder": "La cartella della categoria",
  "add.advanced.outputDirUnder": "Sotto {dir}; vale per ogni file",
  "add.advanced.outputDirUnderComplete":
    "Sotto la cartella dei completati; vale per ogni file",
  "add.advanced.startPaused": "Avvia in pausa",
  "add.advanced.startPaused.hint":
    "I job restano in coda finché non vengono ripresi",
  "add.tabs.links": "Elenco di link",
  "add.links.label": "Link",
  "add.links.hint":
    "Un link http o https per riga, fino a {max}. Le righe vuote e quelle che iniziano con # vengono saltate. Ogni link diventa un job a sé, con le opzioni qui sotto valide per tutti.",
  "add.links.file": "Scegli un file .txt",
  "add.links.file.aria": "File di testo con i link",
  "add.links.fileTooLarge": "Il file è troppo grande per un elenco di link.",
  "add.links.fileUnreadable": "Impossibile leggere il file.",
  "add.links.count": "{count, plural, one {# link} other {# link}}",
  "add.links.tooMany":
    "{count} link; un elenco ne accetta al massimo {max}. Dividerlo in due.",
  "add.links.description.empty": "Incollare i link o scegliere un file .txt",
  "add.links.description.ready":
    "{count, plural, one {# link pronto} other {# link pronti}}",
  "add.links.description.working":
    "Recupero e controllo di {count, plural, one {# link} other {# link}}…",
  "add.links.description.done": "{added} aggiunti, {skipped} saltati",
  "add.links.addCount":
    "{count, plural, one {Aggiungi # link} other {Aggiungi # link}}",
  "add.links.adding": "Aggiunta in corso…",
  "add.links.back": "Torna all’elenco",
  "add.links.done": "Fatto",
  "add.links.result.aria": "Risultato per link",
  "add.links.summary":
    "{added, plural, =0 {Nessun job aggiunto} one {# job aggiunto} other {# job aggiunti}}; {skipped, plural, =0 {nessuna riga saltata} one {# riga saltata} other {# righe saltate}} ({duplicates} duplicati, {invalid} non validi, {unsupported} non ancora supportati).",
  "add.links.status.added": "Aggiunto",
  "add.links.status.duplicate": "Saltato, duplicato",
  "add.links.status.duplicateAdded": "Aggiunto, duplicato",
  "add.links.status.invalid": "Non valido",
  "add.links.status.unsupported": "Non ancora supportato",
  "add.links.unsupportedHint":
    "I link magnet e i file torrent richiedono il downloader di torrent o un account debrid che li accetti.",
  "add.links.dup.repeat": "Lo stesso link di una riga precedente",
  "add.links.dup.refuse": "Saltato: copia di {name}",
  "add.links.dup.allow": "Aggiunto comunque: copia di {name}",
  "add.links.dup.pause": "Aggiunto in pausa: copia di {name}",
  "add.links.dup.fail": "Aggiunto come non riuscito: copia di {name}",
  "add.links.dup.backup": "Aggiunto come backup di {name}",
  "add.share.title": "Condiviso con Gonzo",
  "add.share.body":
    "Non viene aggiunto nulla finché non si conferma qui. Controllare prima ciò che è stato condiviso.",
  "add.share.unsupported":
    "{count, plural, one {# elemento condiviso è stato escluso} other {# elementi condivisi sono stati esclusi}}: Gonzo accetta file NZB e torrent e link http, https o magnet.",
  "add.share.empty":
    "Nulla della condivisione ha potuto essere aggiunto: Gonzo accetta file NZB e torrent e link http, https o magnet.",
  "add.files.loadingFile": "Lettura dell'elenco dei file…",
  "add.files.loadingMagnet":
    "In attesa dell'elenco dei file dallo swarm. Può richiedere fino a 3 minuti.",
  "add.files.descriptionWaiting":
    "In attesa dell'elenco dei file di un torrent…",
  "add.files.skip": "Aggiungi senza scegliere i file",
  "add.files.skipped":
    "Nessuna scelta dei file: vengono presi tutti, tranne quelli esclusi dalle regole sulle estensioni indesiderate.",
  "add.files.held":
    "La rete dei torrent è inattiva ({reason}), quindi l'elenco dei file non può essere recuperato ora.",
  "add.files.timeout":
    "Dallo swarm non è arrivato in tempo alcun elenco dei file.",
  "add.files.failed": "Impossibile leggere l'elenco dei file: {error}",
  "add.files.fallback":
    "Aggiungendo vengono presi tutti i file, tranne quelli esclusi dalle regole sulle estensioni indesiderate.",
  "add.files.retry": "Riprova",
  "add.files.selectAll": "Seleziona tutto",
  "add.files.selectNone": "Deseleziona tutto",
  "add.files.summary":
    "{selected} di {total, plural, one {# file} other {# file}} selezionati · {selectedSize} di {totalSize}",
  "add.files.none": "Seleziona almeno un file per aggiungere questo torrent.",
  "add.files.unwanted.block":
    "{count, plural, one {# file è deselezionato} other {# file sono deselezionati}} perché l'estensione è nell'elenco di blocco ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# file è deselezionato} other {# file sono deselezionati}} perché l'estensione non è nell'elenco consentito ({extensions}): {names}",
  "add.files.show": "Mostra {name}",
  "add.files.hide": "Nascondi {name}",
  "add.files.select.aria": "Seleziona {name}",
  "add.files.tree.aria": "File di {name}",
  "add.dup.byInfoHash": "in base all’info hash",
  "add.dup.byUrl": "in base all’indirizzo",
  "add.badge.ready": "Pronto",
} satisfies Record<keyof typeof add, string>;
