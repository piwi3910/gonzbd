import type { dscp } from "../en/dscp.ts";

export const itDscp = {
  "dscp.title": "Marcatura del traffico (DSCP)",
  "dscp.description":
    "Contrassegna ciò che gonzbd invia con un valore DSCP per tipo di traffico, così un router che accoda per classe può dare ai download una priorità bassa senza dover riconoscere porte o indirizzi. Vengono marcati solo i pacchetti inviati da gonzbd; per marcare i dati in arrivo serve il router (vedere la documentazione).",
  "dscp.enable": "Marca il traffico",
  "dscp.enable.hint":
    "Disattivata per impostazione predefinita: finché è disattivata, gonzbd non imposta alcuna opzione del socket. Una modifica vale per le nuove connessioni, senza riavvio; quelle aperte mantengono il valore con cui sono state create. Per i download si consiglia CS1 (priorità bassa).",
  "dscp.class.usenet": "Download Usenet",
  "dscp.class.usenet.hint":
    "Ogni connessione ai server di news, endpoint alternativi inclusi. Con un proxy viene marcata solo la connessione che gonzbd apre verso il proxy.",
  "dscp.class.download": "Altri download in uscita",
  "dscp.class.download.hint":
    "Recupero di file NZB tramite indirizzo e, in futuro, le altre fonti di download.",
  "dscp.class.api": "Chiamate a indexer e integrazioni",
  "dscp.class.api.hint": "Chiamate a indexer e integrazioni, e webhook.",
  "dscp.class.web": "Interfaccia web e risposte API",
  "dscp.class.web.hint":
    "Ciò che gonzbd serve ai browser e alle app che usano le sue API.",
  "dscp.value.none": "Non marcato",
  "dscp.value.number": "Numero (da 0 a 63)",
  "dscp.number.aria": "{class}: numero DSCP da 0 a 63",
  "dscp.number.invalid": "Inserire un numero intero da 0 a 63",
  "dscp.save": "Salva la marcatura del traffico",
  "dscp.saved": "Marcatura del traffico salvata",
  "dscp.footerNote": "Le nuove connessioni usano subito una modifica",
  "dscp.loadFailed": "Impossibile caricare la marcatura del traffico",
  "dscp.status.off": "Off",
  "dscp.status.pending": "In attesa di una connessione",
  "dscp.status.ok": "Marcato",
  "dscp.status.refused": "Rifiutato dal sistema",
  "dscp.refused.detail":
    "Il sistema ha risposto: {error}. gonzbd continua a funzionare, senza marcatura.",
  "diagnostics.dscp.title": "Marcatura del traffico (DSCP)",
  "diagnostics.dscp.sub":
    "Se ogni tipo di traffico è marcato e se il sistema ha accettato la marcatura.",
  "diagnostics.dscp.off":
    "La marcatura è disattivata. Attivarla in Impostazioni, Rete.",
  "diagnostics.dscp.value": "Valore",
  "diagnostics.dscp.counts": "{marked} marcati, {refused} rifiutati",
  "diagnostics.dscp.settings": "Impostazioni",
} satisfies Record<keyof typeof dscp, string>;
