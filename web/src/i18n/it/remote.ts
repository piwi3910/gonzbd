import type { remote } from "../en/remote.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itRemote = {
  "settings.remoteSources.title": "Sorgenti remote",
  "settings.remoteSources.description":
    "Server da cui si scaricano file e cartelle via FTP, FTPS, SFTP, WebDAV o S3. Le loro credenziali sono mostrate qui mascherate, il che non è cifratura, e sono sigillate nei backup.",
  "settings.remoteSources.add": "Aggiungi sorgente",
  "settings.remoteSources.empty": "Nessuna sorgente remota per ora.",
  "settings.remoteSources.what": "le sorgenti remote",
  "settings.remoteSources.col.source": "Sorgente",
  "settings.remoteSources.col.type": "Tipo",
  "settings.remoteSources.col.actions": "Azioni",
  "settings.remoteSources.edit": "Modifica {name}",
  "settings.remoteSources.remove": "Rimuovi {name}",
  "settings.remoteSources.removeTitle": "Rimuovere {name}?",
  "settings.remoteSources.removeBody":
    "La sorgente viene dimenticata, insieme a ciò che la sua cartella osservata ricordava. Sul server non viene toccato nulla. I download che la usano falliscono finché non viene aggiunta di nuovo.",
  "settings.remoteSources.removeButton": "Rimuovi sorgente",
  "settings.remoteSources.removed": "Sorgente remota rimossa",
  "settings.remoteSources.couldNotRemove": "Impossibile rimuovere la sorgente",
  "settings.remoteSources.addTitle": "Aggiungi sorgente remota",
  "settings.remoteSources.editTitle": "Modifica sorgente remota · {name}",
  "settings.remoteSources.added": "Sorgente remota aggiunta",
  "settings.remoteSources.saved": "Sorgente remota salvata",
  "settings.remoteSources.couldNotSave":
    "Impossibile salvare la sorgente remota",
  "settings.remoteSources.err.name": "Dai un nome alla sorgente.",
  "settings.remoteSources.root": "Cartella iniziale",
  "settings.remoteSources.root.hint":
    "I percorsi dei download partono da qui. Vuoto è la cartella di accesso.",
  "settings.remoteSources.prefix.hint":
    "I percorsi dei download partono sotto questo prefisso di chiave.",
  "settings.remoteSources.parallel": "Trasferimenti in parallelo",
  "settings.remoteSources.parallel.hint":
    "Aperti verso questo server contemporaneamente, per tutti i download (da 1 a 8).",
  "settings.remoteSources.parallel.error":
    "Inserisci un numero intero da 1 a 8.",
  "settings.remoteSources.watch.enable": "Osserva una cartella",
  "settings.remoteSources.watch.enable.hint":
    "Ogni nuovo elemento nella cartella diventa un download. Un elemento viene preso quando dimensione e data erano uguali in due controlli di fila, così un file ancora in scrittura viene lasciato stare.",
  "settings.remoteSources.watch.path": "Cartella da osservare",
  "settings.remoteSources.watch.path.hint":
    "Relativa alla cartella iniziale. Vuoto è la cartella iniziale stessa.",
  "settings.remoteSources.watch.category": "Categoria",
  "settings.remoteSources.watch.interval": "Controlla ogni (secondi)",
  "settings.remoteSources.watch.interval.error":
    "Inserisci un numero intero da 10 a 86400.",
  "settings.remoteSources.watch.delete":
    "Elimina la copia remota quando il download è pubblicato",
  "settings.remoteSources.watch.delete.hint":
    "Disattivato per impostazione predefinita. Elimina solo i file di quel download sul server, solo dopo la pubblicazione del risultato e solo finché sono invariati. Le cartelle restano al loro posto.",
  "settings.remoteSources.watch.error": "L'ultimo controllo è fallito: {error}",
  "settings.remoteSources.step.list": "Elenca la cartella iniziale",
  "settings.remoteSources.step.watch": "Elenca la cartella osservata",
  "settings.remoteSources.works": "La sorgente è raggiungibile.",
  "settings.remoteSources.limit.title": "Download di file remoti",
  "settings.remoteSources.limit.description":
    "I file delle sorgenti remote si scaricano con più trasferimenti contemporanei per sorgente. Si applica anche il limite di velocità globale.",
  "settings.remoteSources.limit.save": "Salva il limite di velocità",
  "settings.remoteSources.limit.saved": "Limite di velocità remoto salvato",
  "add.tabs.remote": "Remoto",
  "add.remote.source": "Sorgente remota",
  "add.remote.path": "Percorso",
  "add.remote.path.hint":
    "Un file o una cartella, relativi alla cartella iniziale della sorgente. Vuoto è tutto.",
  "add.remote.add": "Aggiungi all'elenco",
  "add.remote.none":
    "Nessuna sorgente remota per ora. Aggiungine una in Impostazioni, Download e scegliela qui.",
  "add.remote.loading": "Caricamento delle sorgenti remote…",
  "add.remote.loadFailed": "Impossibile caricare le sorgenti remote",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "tutto",
} satisfies Record<keyof typeof remote, string>;
