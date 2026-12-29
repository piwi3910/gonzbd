import type { https } from "../en/https.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlHttps = {
  "https.title": "HTTPS-certificaat",
  "https.description":
    "Gonzo kan zelf HTTPS aanbieden met een gratis certificaat van Let's Encrypt, voor een opstelling zonder reverse proxy. Een reverse proxy blijft de gebruikelijke opstelling: laat dit uit als u er al een gebruikt.",
  "https.enable": "HTTPS aanbieden met een certificaat",
  "https.enable.hint":
    "Standaard uit. Zolang het uit staat, opent Gonzo geen extra poort en neemt het nooit contact op met een certificeringsinstantie.",
  "https.status": "Certificaat",
  "https.state.off": "Uit",
  "https.state.pending": "Wachten op het certificaat",
  "https.state.issuing": "Certificaat wordt aangevraagd",
  "https.state.ready": "Certificaat aanwezig",
  "https.state.failed": "Laatste poging mislukt",
  "https.nextAttempt": "Volgende poging: {when}",
  "https.cert.names": "Namen op het certificaat",
  "https.cert.issuer": "Uitgegeven door",
  "https.cert.expires": "Verloopt op",
  "https.domains": "Domeinnamen",
  "https.domains.hint":
    "Eén per regel. Een naam als *.example.com (een wildcard) vereist het DNS-bewijs.",
  "https.email": "E-mailadres (optioneel)",
  "https.email.hint":
    "Waar de certificeringsinstantie meldingen over het verlopen naartoe stuurt.",
  "https.directory": "Certificeringsinstantie",
  "https.directory.hint":
    "Probeer eerst staging: die heeft veel ruimere limieten, maar browsers vertrouwen de certificaten ervan niet.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (testcertificaten)",
  "https.directory.custom": "Andere instantie: {url}",
  "https.listen": "HTTPS-adres",
  "https.listen.hint":
    "Waar Gonzo HTTPS aanbiedt, bijvoorbeeld :8443. Wijs publieke poort 443 hiernaar door.",
  "https.challenge": "Bewijs van het domein",
  "https.challenge.hint":
    "HTTP vereist dat publieke poort 80 Gonzo bereikt. DNS vereist geen inkomende poort en geeft ook wildcardnamen.",
  "https.challenge.http": "HTTP (poort 80)",
  "https.challenge.dns": "DNS (geen inkomende poort)",
  "https.challengeListen": "Extra adres voor het HTTP-bewijs",
  "https.challengeListen.hint":
    "Optioneel, bijvoorbeeld :80. Leeg beantwoordt het alleen op het hoofdadres van Gonzo.",
  "https.dnsProvider": "DNS-provider",
  "https.provider.none": "Kies een provider",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "RFC 2136-nameserver",
  "https.dnsZone": "DNS-zone",
  "https.dnsZone.hint":
    "De zone die de namen bevat, zoals example.com. Cloudflare vindt hem als hij leeg is; RFC 2136 heeft hem nodig.",
  "https.dnsServer": "Nameserver",
  "https.dnsServer.hint":
    "Host of host:poort die updates aanneemt; standaard poort 53.",
  "https.dnsKeyName": "Naam van de TSIG-sleutel",
  "https.dnsKeyAlgorithm": "TSIG-algoritme",
  "https.dnsSecret.cloudflare": "Cloudflare-API-token",
  "https.dnsSecret.rfc2136": "TSIG-geheim (base64)",
  "https.dnsSecret.hint":
    "Een geheim: het wordt apart opgeslagen, nooit meer getoond en in logs gemaskeerd. Laat de puntjes staan om het opgeslagen geheim te behouden.",
  "https.save": "HTTPS-instellingen opslaan",
  "https.saved": "HTTPS-instellingen opgeslagen",
  "https.footerNote": "Een wijziging geldt direct, zonder herstart",
  "https.loadFailed": "De HTTPS-instellingen konden niet worden geladen",
  "https.confirm.title": "HTTPS inschakelen?",
  "https.confirm.body":
    "Gonzo vraagt de certificeringsinstantie om een certificaat voor de namen hierboven en vernieuwt het voordat het verloopt. De gebruiksvoorwaarden van de instantie zijn van toepassing.",
  "https.confirm.termsLink": "Lees de gebruiksvoorwaarden",
  "https.confirm.customTerms":
    "De gebruiksvoorwaarden worden gepubliceerd door de instantie achter {url}.",
  "https.confirm.terms": "Ik ga akkoord met de gebruiksvoorwaarden",
  "https.confirm.staging":
    "Aanbevolen eerste poging: Let's Encrypt beperkt mislukte pogingen bij de echte instantie. Gebruik staging tot er een certificaat is uitgegeven en schakel dan over op de echte.",
  "https.confirm.useStaging": "Inschakelen met staging",
  "https.confirm.turnOn": "HTTPS inschakelen",
  "https.problem.directory_unreachable":
    "De certificeringsinstantie kon niet worden bereikt.",
  "https.problem.account_failed":
    "Het account bij de certificeringsinstantie kon niet worden geregistreerd.",
  "https.problem.order_failed":
    "De certificeringsinstantie weigerde de aanvraag voor een certificaat.",
  "https.problem.challenge_failed":
    "De certificeringsinstantie kon het domein niet verifiëren.",
  "https.problem.finalize_failed": "Het certificaat is niet uitgegeven.",
  "https.problem.store_failed":
    "Het certificaat kon niet worden opgeslagen in de statusmap.",
  "https.problem.rate_limited":
    "De certificeringsinstantie vroeg om het later opnieuw te proberen.",
  "https.problem.no_solver": "Deze soort bewijs is niet beschikbaar.",
  "https.problem.dns_provider_failed":
    "De DNS-provider {provider} weigerde de update (status {status}): {detail}",
  "https.problem.listen_failed": "Kan niet luisteren op {address}: {detail}",
  "https.problem.unknown": "De poging is mislukt ({code}).",
  "https.err.terms_not_accepted":
    "Ga eerst akkoord met de gebruiksvoorwaarden van de certificeringsinstantie.",
  "https.err.no_domain": "Noem minstens één domein.",
  "https.err.too_many_domains": "Een certificaat bevat hooguit 100 namen.",
  "https.err.invalid_domain":
    "Gebruik hostnamen zoals gonzo.example.com, of *.example.com met het DNS-bewijs.",
  "https.err.invalid_email":
    "Gebruik een gewoon adres zoals admin@example.com.",
  "https.err.invalid_directory":
    "Gebruik production, staging of het https-adres van een ACME-directory.",
  "https.err.invalid_address": "Gebruik host:poort of :poort.",
  "https.err.invalid_challenge": "Kies HTTP of DNS.",
  "https.err.dns_provider_missing": "Kies de DNS-provider.",
  "https.err.invalid_dns_provider": "Kies Cloudflare of RFC 2136.",
  "https.err.invalid_dns_zone": "Gebruik een zonenaam zoals example.com.",
  "https.err.invalid_dns_server":
    "Gebruik een hostnaam of adres, met een optionele poort.",
  "https.err.invalid_dns_key_name":
    "Gebruik een geldige DNS-naam voor de sleutel.",
  "https.err.invalid_dns_key_algorithm": "Kies een van de genoemde algoritmen.",
  "https.err.invalid_dns_secret": "Een TSIG-geheim is base64-tekst.",
  "https.err.dns_secret_missing":
    "Voer de inloggegevens van de DNS-provider in.",
  "https.err.dns_server_missing": "Voer de nameserver in.",
  "https.err.dns_key_name_missing": "Voer de naam van de TSIG-sleutel in.",
  "https.err.dns_zone_missing": "Voer de DNS-zone in.",
} satisfies Record<keyof typeof https, string>;
