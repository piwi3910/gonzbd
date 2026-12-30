import type { https } from "../en/https.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itHttps = {
  "https.title": "Certificato HTTPS",
  "https.description":
    "Gonzo può servire HTTPS da solo con un certificato gratuito di Let's Encrypt, per una configurazione senza reverse proxy. Un reverse proxy resta la configurazione abituale: lasci disattivato se ne usa già uno.",
  "https.enable": "Servire HTTPS con un certificato",
  "https.enable.hint":
    "Disattivato per impostazione predefinita. Finché è disattivato, Gonzo non apre porte aggiuntive e non contatta mai un'autorità di certificazione.",
  "https.status": "Certificato",
  "https.state.off": "Disattivato",
  "https.state.pending": "In attesa del certificato",
  "https.state.issuing": "Richiesta del certificato in corso",
  "https.state.ready": "Certificato presente",
  "https.state.failed": "L'ultimo tentativo non è riuscito",
  "https.nextAttempt": "Prossimo tentativo: {when}",
  "https.cert.names": "Nomi nel certificato",
  "https.cert.issuer": "Emesso da",
  "https.cert.expires": "Scade il",
  "https.domains": "Nomi di dominio",
  "https.domains.hint":
    "Uno per riga. Un nome come *.example.com (un jolly) richiede la prova tramite DNS.",
  "https.email": "Indirizzo e-mail (facoltativo)",
  "https.email.hint":
    "Dove l'autorità di certificazione invia gli avvisi di scadenza.",
  "https.directory": "Autorità di certificazione",
  "https.directory.hint":
    "Provi prima lo staging: ha limiti molto più ampi, ma i browser non si fidano dei suoi certificati.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (certificati di prova)",
  "https.directory.custom": "Altra autorità: {url}",
  "https.listen": "Indirizzo HTTPS",
  "https.listen.hint":
    "Dove Gonzo serve HTTPS, ad esempio :8443. Inoltri la porta pubblica 443 a questo indirizzo.",
  "https.challenge": "Prova del dominio",
  "https.challenge.hint":
    "HTTP richiede che la porta pubblica 80 raggiunga Gonzo. DNS non richiede alcuna porta in ingresso e consente anche nomi con jolly.",
  "https.challenge.http": "HTTP (porta 80)",
  "https.challenge.dns": "DNS (nessuna porta in ingresso)",
  "https.challengeListen": "Indirizzo aggiuntivo per la prova HTTP",
  "https.challengeListen.hint":
    "Facoltativo, ad esempio :80. Se vuoto, risponde solo l'indirizzo principale di Gonzo.",
  "https.dnsProvider": "Provider DNS",
  "https.provider.none": "Scelga un provider",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Name server RFC 2136",
  "https.dnsZone": "Zona DNS",
  "https.dnsZone.hint":
    "La zona che contiene i nomi, ad esempio example.com. Cloudflare la trova se è vuota; RFC 2136 la richiede.",
  "https.dnsServer": "Name server",
  "https.dnsServer.hint":
    "Host o host:porta che accetta aggiornamenti; porta 53 per impostazione predefinita.",
  "https.dnsKeyName": "Nome della chiave TSIG",
  "https.dnsKeyAlgorithm": "Algoritmo TSIG",
  "https.dnsSecret.cloudflare": "Token API di Cloudflare",
  "https.dnsSecret.rfc2136": "Segreto TSIG (base64)",
  "https.dnsSecret.hint":
    "Un segreto: viene salvato a parte, non viene più mostrato ed è mascherato nei log. Lasci i puntini invariati per conservare quello salvato.",
  "https.save": "Salva le impostazioni HTTPS",
  "https.saved": "Impostazioni HTTPS salvate",
  "https.footerNote": "Una modifica si applica senza riavvio",
  "https.loadFailed": "Impossibile caricare le impostazioni HTTPS",
  "https.confirm.title": "Attivare HTTPS?",
  "https.confirm.body":
    "Gonzo chiederà all'autorità di certificazione un certificato per i nomi sopra e lo rinnoverà prima della scadenza. Si applicano i termini di servizio dell'autorità.",
  "https.confirm.termsLink": "Leggi i termini di servizio",
  "https.confirm.customTerms":
    "I termini di servizio sono pubblicati dall'autorità dietro {url}.",
  "https.confirm.terms": "Accetto i termini di servizio",
  "https.confirm.staging":
    "Primo tentativo consigliato: Let's Encrypt limita i tentativi falliti sull'autorità reale. Usi lo staging finché non viene emesso un certificato, poi passi a quella reale.",
  "https.confirm.useStaging": "Attiva con lo staging",
  "https.confirm.turnOn": "Attiva HTTPS",
  "https.problem.directory_unreachable":
    "Impossibile raggiungere l'autorità di certificazione.",
  "https.problem.account_failed":
    "Impossibile registrare l'account presso l'autorità di certificazione.",
  "https.problem.order_failed":
    "L'autorità di certificazione ha rifiutato la richiesta del certificato.",
  "https.problem.challenge_failed":
    "L'autorità di certificazione non ha potuto verificare il dominio.",
  "https.problem.finalize_failed": "Il certificato non è stato emesso.",
  "https.problem.store_failed":
    "Impossibile salvare il certificato nella cartella di stato.",
  "https.problem.rate_limited":
    "L'autorità di certificazione ha chiesto di riprovare più tardi.",
  "https.problem.no_solver": "Questo tipo di prova non è disponibile.",
  "https.problem.dns_provider_failed":
    "Il provider DNS {provider} ha rifiutato l'aggiornamento (stato {status}): {detail}",
  "https.problem.listen_failed":
    "Impossibile mettersi in ascolto su {address}: {detail}",
  "https.problem.unknown": "Il tentativo non è riuscito ({code}).",
  "https.err.terms_not_accepted":
    "Accetti prima i termini di servizio dell'autorità di certificazione.",
  "https.err.no_domain": "Indichi almeno un dominio.",
  "https.err.too_many_domains": "Un certificato contiene al massimo 100 nomi.",
  "https.err.invalid_domain":
    "Usi nomi host come gonzo.example.com, oppure *.example.com con la prova tramite DNS.",
  "https.err.invalid_email":
    "Usi un indirizzo semplice come admin@example.com.",
  "https.err.invalid_directory":
    "Usi production, staging o l'indirizzo https di una directory ACME.",
  "https.err.invalid_address": "Usi host:porta o :porta.",
  "https.err.invalid_challenge": "Scelga HTTP o DNS.",
  "https.err.dns_provider_missing": "Scelga il provider DNS.",
  "https.err.invalid_dns_provider": "Scelga Cloudflare o RFC 2136.",
  "https.err.invalid_dns_zone": "Usi un nome di zona come example.com.",
  "https.err.invalid_dns_server":
    "Usi un nome host o un indirizzo, con una porta facoltativa.",
  "https.err.invalid_dns_key_name": "Usi un nome DNS valido per la chiave.",
  "https.err.invalid_dns_key_algorithm": "Scelga uno degli algoritmi elencati.",
  "https.err.invalid_dns_secret": "Un segreto TSIG è testo in base64.",
  "https.err.dns_secret_missing": "Inserisca le credenziali del provider DNS.",
  "https.err.dns_server_missing": "Inserisca il name server.",
  "https.err.dns_key_name_missing": "Inserisca il nome della chiave TSIG.",
  "https.err.dns_zone_missing": "Inserisca la zona DNS.",
} satisfies Record<keyof typeof https, string>;
