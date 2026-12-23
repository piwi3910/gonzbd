import type { failureReasons } from "../en/failureReasons.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itFailureReasons = {
  "history.reason.intake.fetch_failed":
    "Impossibile scaricare l’NZB dal suo URL.",
  "history.reason.intake.nzb_invalid":
    "L’NZB non è valido, oppure usa qualcosa che gonzbd non supporta.",
  "history.reason.intake.nzb_empty": "L’NZB non elenca alcun file.",
  "history.reason.intake.nzb_too_large":
    "L’NZB supera il limite di dimensione.",
  "history.reason.intake.duplicate":
    "Esiste un download con lo stesso contenuto o nome: {original}.",
  "history.reason.download.articles_missing":
    "{missing} articoli su {total} mancano su ogni server e nessun dato di ripristino li copre.",
  "history.reason.download.health_check":
    "Il controllo di integrità prima del download ha trovato sui server solo circa il {percent}% degli articoli.",
  "history.reason.download.cannot_complete":
    "{missing} articoli su {total} mancano su ogni server, quindi il job non può essere completato ed è stato interrotto in anticipo.",
  "history.reason.download.nzb_gaps":
    "All’NZB mancano degli articoli, oppure dei file sono più corti di quanto dichiarato, quindi l’output avrebbe dei buchi.",
  "history.reason.download.past_retention":
    "La release è più vecchia della retention di ogni server.",
  "history.reason.download.server_auth":
    "Un server ha rifiutato il login, quindi non è stato possibile scaricare gli articoli: {servers}.",
  "history.reason.download.servers_unavailable":
    "Alcuni server non erano raggiungibili, quindi non è stato possibile scaricare gli articoli: {servers}.",
  "history.reason.download.disk_full":
    "Il disco è pieno o non è scrivibile durante il download.",
  "history.reason.download.failed":
    "Il download si è interrotto con un errore.",
  "history.reason.download.checksum_mismatch":
    "Il file scaricato non corrisponde al suo checksum, quindi non è stato pubblicato nulla.",
  "history.reason.verify.failed":
    "La verifica dei file scaricati non è riuscita.",
  "history.reason.repair.insufficient":
    "{bad} blocchi sono danneggiati o mancanti, ma esistono solo {available} blocchi di ripristino.",
  "history.reason.repair.failed": "La riparazione PAR2 non è riuscita.",
  "history.reason.repair.par2_invalid":
    "I file PAR2 non sono validi, quindi i file non possono essere verificati né riparati.",
  "history.reason.unpack.password_wrong": "La password dell’archivio è errata.",
  "history.reason.unpack.password_missing": "L’archivio richiede una password.",
  "history.reason.unpack.encrypted":
    "L’archivio è cifrato e nessuna password nota lo apre.",
  "history.reason.unpack.crc": "L’archivio è danneggiato (errore di checksum).",
  "history.reason.unpack.volume_missing":
    "Manca un volume dell’archivio: {name}.",
  "history.reason.unpack.unsupported":
    "Il formato o il metodo dell’archivio non è supportato.",
  "history.reason.unpack.limit":
    "L’archivio supera i limiti di estrazione consentiti.",
  "history.reason.unpack.no_files": "Gli archivi non contengono alcun file.",
  "history.reason.unpack.disk_full":
    "Il disco è pieno o non è scrivibile durante l’estrazione.",
  "history.reason.unpack.unwanted_extension":
    "È stato trovato un file con un’estensione indesiderata.",
  "history.reason.unpack.failed": "L’estrazione non è riuscita.",
  "history.reason.publish.nothing": "Non c’è nulla da pubblicare.",
  "history.reason.publish.plugin_refused":
    "Un plugin ha rifiutato il job prima della pubblicazione.",
  "history.reason.publish.plugin_emptied":
    "Un plugin ha rimosso tutti i file, quindi non resta nulla da pubblicare.",
  "history.reason.publish.sorter_failed":
    "Un sorter non è riuscito a collocare l’output.",
  "history.reason.publish.disk_full":
    "Il disco è pieno o non è scrivibile durante la pubblicazione.",
  "history.reason.publish.failed": "Impossibile pubblicare l’output.",
  "history.reason.plugin.job_failed": "Un plugin ha fatto fallire il job.",
  "history.reason.system.interrupted":
    "gonzbd si è fermato o riavviato mentre il job era in esecuzione.",
  "history.reason.system.unknown": "Il job non è riuscito.",
  "history.reason.user.cancelled": "Annullato dall’utente.",
} satisfies Record<keyof typeof failureReasons, string>;
