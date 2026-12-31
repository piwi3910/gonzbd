import type { v2Settings } from "../en/v2Settings.ts";

// it. Typed against the English keys: a key missing here fails tsc.
export const itV2Settings = {
  "settings.v2.sub.general":
    "Lingua, aspetto, controllo dei duplicati e comportamento dei nuovi download",
  "settings.v2.sub.protocols":
    "Attiva o disattiva ogni protocollo, imposta il limite di velocità e gli obiettivi di seeding",
  "settings.v2.sub.storage":
    "Cartelle, categorie, regole di ordinamento, la cartella monitorata e cosa viene ripulito",
  "settings.v2.sub.pp":
    "Cosa succede a un download terminato: riparazione, estrazione e password",
  "settings.v2.sub.arr":
    "Collega le tue app multimediali tramite le API SABnzbd e qBittorrent",
  "settings.v2.sub.notify":
    "Dove Gonzo ti avvisa: canali, eventi, avvisi di quota, webhook e notifiche push",
  "settings.v2.sub.plugins":
    "Installa plugin, controlla cosa può fare ciascuno e decidi di chi fidarti",
  "settings.v2.sub.rss": "Feed che aggiungono download da soli",
  "settings.v2.sub.users": "Account, quote, chiavi API e token",
  "settings.v2.sub.network":
    "DNS, proxy, certificati, porte e gli endpoint delle metriche",
  "settings.v2.sub.backup":
    "Esegui il backup e ripristina la configurazione, oppure portala da un altro client",
  "settings.v2.sub.about":
    "La versione in uso e se ne è uscita una più recente",
  "settings.v2.sub.plugin": "Le impostazioni di questo plugin",
  "settings.v2.unsaved.title": "Modifiche non salvate",
  "settings.v2.unsaved.save": "Salva le modifiche",
  "settings.v2.unsaved.discard": "Annulla le modifiche",
  "settings.v2.unsaved.section": "Questa sezione",
  "settings.v2.leave.title": "Uscire senza salvare?",
  "settings.v2.leave.body": "Queste hanno modifiche non salvate: {names}.",
  "settings.v2.leave.stay": "Resta qui",
  "settings.v2.leave.leave": "Esci senza salvare",
  "settings.v2.protocols.title": "Protocolli",
  "settings.v2.protocols.sub":
    "Un protocollo disattivato non accetta nuovi lavori e i suoi lavori in coda restano in attesa",
  "settings.v2.protocols.col.protocol": "Protocollo",
  "settings.v2.protocols.col.limit": "Limite di velocità attuale",
  "settings.v2.protocols.col.state": "Stato",
  "settings.v2.protocols.use": "Usa {name}",
  "settings.v2.protocols.switchedOn": "{name} attivato",
  "settings.v2.protocols.switchedOff":
    "{name} disattivato, i suoi lavori in coda sono in pausa",
  "settings.v2.protocols.loadError": "Impossibile caricare i protocolli",
  "settings.v2.orphans.title": "File rimasti",
  "settings.v2.orphans.sub": "File che nessun lavoro possiede",
  "settings.v2.orphans.find": "Cerca i resti",
  "settings.v2.orphans.body":
    "Una prova a vuoto elenca i file nelle cartelle degli incompleti e dei temporanei e nelle cartelle di pubblicazione interrotta che nessun lavoro possiede. Non viene rimosso nulla finché non lo selezioni e confermi.",
} satisfies Record<keyof typeof v2Settings, string>;
