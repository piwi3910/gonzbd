import type { https } from "../en/https.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svHttps = {
  "https.title": "HTTPS-certifikat",
  "https.description":
    "Gonzo kan själv leverera HTTPS med ett gratis certifikat från Let's Encrypt, för en uppsättning utan omvänd proxy. En omvänd proxy är fortfarande det vanliga: lämna detta avstängt om du redan använder en.",
  "https.enable": "Leverera HTTPS med ett certifikat",
  "https.enable.hint":
    "Avstängt som standard. Så länge det är avstängt öppnar Gonzo ingen extra port och kontaktar aldrig någon certifikatutfärdare.",
  "https.status": "Certifikat",
  "https.state.off": "Av",
  "https.state.pending": "Väntar på certifikatet",
  "https.state.issuing": "Begär certifikatet",
  "https.state.ready": "Certifikat på plats",
  "https.state.failed": "Senaste försöket misslyckades",
  "https.nextAttempt": "Nästa försök: {when}",
  "https.cert.names": "Namn i certifikatet",
  "https.cert.issuer": "Utfärdat av",
  "https.cert.expires": "Går ut",
  "https.domains": "Domännamn",
  "https.domains.hint":
    "Ett per rad. Ett namn som *.example.com (ett jokertecken) kräver DNS-beviset.",
  "https.email": "E-postadress (valfritt)",
  "https.email.hint": "Dit certifikatutfärdaren skickar meddelanden om utgång.",
  "https.directory": "Certifikatutfärdare",
  "https.directory.hint":
    "Prova staging först: den har mycket generösare gränser, men webbläsare litar inte på dess certifikat.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (testcertifikat)",
  "https.directory.custom": "Annan utfärdare: {url}",
  "https.listen": "HTTPS-adress",
  "https.listen.hint":
    "Där Gonzo levererar HTTPS, till exempel :8443. Vidarebefordra publik port 443 dit.",
  "https.challenge": "Bevis för domänen",
  "https.challenge.hint":
    "HTTP kräver att publik port 80 når Gonzo. DNS kräver ingen inkommande port och ger också jokernamn.",
  "https.challenge.http": "HTTP (port 80)",
  "https.challenge.dns": "DNS (ingen inkommande port)",
  "https.challengeListen": "Extra adress för HTTP-beviset",
  "https.challengeListen.hint":
    "Valfritt, till exempel :80. Tomt svarar bara på Gonzos huvudadress.",
  "https.dnsProvider": "DNS-leverantör",
  "https.provider.none": "Välj en leverantör",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "RFC 2136-namnserver",
  "https.dnsZone": "DNS-zon",
  "https.dnsZone.hint":
    "Zonen som innehåller namnen, som example.com. Cloudflare hittar den när fältet är tomt; RFC 2136 behöver den.",
  "https.dnsServer": "Namnserver",
  "https.dnsServer.hint":
    "Värd eller värd:port som tar emot uppdateringar; port 53 som standard.",
  "https.dnsKeyName": "TSIG-nyckelns namn",
  "https.dnsKeyAlgorithm": "TSIG-algoritm",
  "https.dnsSecret.cloudflare": "Cloudflare API-token",
  "https.dnsSecret.rfc2136": "TSIG-hemlighet (base64)",
  "https.dnsSecret.hint":
    "En hemlighet: den lagras separat, visas aldrig igen och maskas i loggar. Låt punkterna vara för att behålla den lagrade.",
  "https.save": "Spara HTTPS-inställningar",
  "https.saved": "HTTPS-inställningarna sparades",
  "https.footerNote": "En ändring gäller utan omstart",
  "https.loadFailed": "Det gick inte att läsa in HTTPS-inställningarna",
  "https.confirm.title": "Slå på HTTPS?",
  "https.confirm.body":
    "Gonzo ber certifikatutfärdaren om ett certifikat för namnen ovan och förnyar det innan det går ut. Utfärdarens användarvillkor gäller.",
  "https.confirm.termsLink": "Läs användarvillkoren",
  "https.confirm.customTerms":
    "Användarvillkoren publiceras av utfärdaren bakom {url}.",
  "https.confirm.terms": "Jag godkänner användarvillkoren",
  "https.confirm.staging":
    "Föreslaget första försök: Let's Encrypt begränsar misslyckade försök hos den riktiga utfärdaren. Använd staging tills ett certifikat har utfärdats och byt sedan till den riktiga.",
  "https.confirm.useStaging": "Slå på med staging",
  "https.confirm.turnOn": "Slå på HTTPS",
  "https.problem.directory_unreachable": "Certifikatutfärdaren kunde inte nås.",
  "https.problem.account_failed":
    "Kontot hos certifikatutfärdaren kunde inte registreras.",
  "https.problem.order_failed":
    "Certifikatutfärdaren avvisade begäran om certifikat.",
  "https.problem.challenge_failed":
    "Certifikatutfärdaren kunde inte verifiera domänen.",
  "https.problem.finalize_failed": "Certifikatet utfärdades inte.",
  "https.problem.store_failed":
    "Certifikatet kunde inte sparas i tillståndsmappen.",
  "https.problem.rate_limited":
    "Certifikatutfärdaren bad om att försöka igen senare.",
  "https.problem.no_solver": "Den här sortens bevis är inte tillgängligt.",
  "https.problem.dns_provider_failed":
    "DNS-leverantören {provider} avvisade uppdateringen (status {status}): {detail}",
  "https.problem.listen_failed":
    "Det går inte att lyssna på {address}: {detail}",
  "https.problem.unknown": "Försöket misslyckades ({code}).",
  "https.err.terms_not_accepted":
    "Godkänn först certifikatutfärdarens användarvillkor.",
  "https.err.no_domain": "Ange minst en domän.",
  "https.err.too_many_domains": "Ett certifikat innehåller högst 100 namn.",
  "https.err.invalid_domain":
    "Använd värdnamn som gonzo.example.com, eller *.example.com med DNS-beviset.",
  "https.err.invalid_email": "Använd en vanlig adress som admin@example.com.",
  "https.err.invalid_directory":
    "Använd production, staging eller https-adressen till en ACME-katalog.",
  "https.err.invalid_address": "Använd värd:port eller :port.",
  "https.err.invalid_challenge": "Välj HTTP eller DNS.",
  "https.err.dns_provider_missing": "Välj DNS-leverantör.",
  "https.err.invalid_dns_provider": "Välj Cloudflare eller RFC 2136.",
  "https.err.invalid_dns_zone": "Använd ett zonnamn som example.com.",
  "https.err.invalid_dns_server":
    "Använd ett värdnamn eller en adress, med valfri port.",
  "https.err.invalid_dns_key_name": "Använd ett giltigt DNS-namn för nyckeln.",
  "https.err.invalid_dns_key_algorithm": "Välj en av de angivna algoritmerna.",
  "https.err.invalid_dns_secret": "En TSIG-hemlighet är base64-text.",
  "https.err.dns_secret_missing":
    "Ange DNS-leverantörens inloggningsuppgifter.",
  "https.err.dns_server_missing": "Ange namnservern.",
  "https.err.dns_key_name_missing": "Ange TSIG-nyckelns namn.",
  "https.err.dns_zone_missing": "Ange DNS-zonen.",
} satisfies Record<keyof typeof https, string>;
