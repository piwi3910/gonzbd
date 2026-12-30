// HTTPS from a Let's Encrypt certificate: Settings -> Network (GONZBD-352).
export const https = {
  "https.title": "HTTPS certificate",
  "https.description":
    "Gonzo can serve HTTPS itself with a free certificate from Let's Encrypt, for a setup without a reverse proxy. A reverse proxy remains the usual setup: leave this off if you already use one.",
  "https.enable": "Serve HTTPS with a certificate",
  "https.enable.hint":
    "Off by default. While it is off, Gonzo opens no extra port and never contacts a certificate authority.",
  "https.status": "Certificate",
  "https.state.off": "Off",
  "https.state.pending": "Waiting for the certificate",
  "https.state.issuing": "Requesting the certificate",
  "https.state.ready": "Certificate in place",
  "https.state.failed": "Last attempt failed",
  "https.nextAttempt": "Next attempt: {when}",
  "https.cert.names": "Names on the certificate",
  "https.cert.issuer": "Issued by",
  "https.cert.expires": "Expires",
  "https.domains": "Domain names",
  "https.domains.hint":
    "One per line. A name such as *.example.com (a wildcard) needs the DNS proof.",
  "https.email": "Email address (optional)",
  "https.email.hint": "Where the certificate authority sends expiry notices.",
  "https.directory": "Certificate authority",
  "https.directory.hint":
    "Try staging first: it has far looser limits, but browsers do not trust its certificates.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (test certificates)",
  "https.directory.custom": "Another authority: {url}",
  "https.listen": "HTTPS address",
  "https.listen.hint":
    "Where Gonzo serves HTTPS, for example :8443. Map public port 443 to it.",
  "https.challenge": "Proof of the domain",
  "https.challenge.hint":
    "HTTP needs public port 80 to reach Gonzo. DNS needs no inbound port and also gives wildcard names.",
  "https.challenge.http": "HTTP (port 80)",
  "https.challenge.dns": "DNS (no inbound port)",
  "https.challengeListen": "Extra address for the HTTP proof",
  "https.challengeListen.hint":
    "Optional, for example :80. Empty answers on Gonzo's main address only.",
  "https.dnsProvider": "DNS provider",
  "https.provider.none": "Choose a provider",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "RFC 2136 name server",
  "https.dnsZone": "DNS zone",
  "https.dnsZone.hint":
    "The zone that holds the names, such as example.com. Cloudflare finds it when empty; RFC 2136 needs it.",
  "https.dnsServer": "Name server",
  "https.dnsServer.hint":
    "Host or host:port that takes updates; port 53 by default.",
  "https.dnsKeyName": "TSIG key name",
  "https.dnsKeyAlgorithm": "TSIG algorithm",
  "https.dnsSecret.cloudflare": "Cloudflare API token",
  "https.dnsSecret.rfc2136": "TSIG secret (base64)",
  "https.dnsSecret.hint":
    "A secret: it is stored apart, never shown again and masked in logs. Leave the dots as they are to keep the stored one.",
  "https.save": "Save HTTPS settings",
  "https.saved": "HTTPS settings saved",
  "https.footerNote": "A change applies without a restart",
  "https.loadFailed": "Could not load the HTTPS settings",
  "https.confirm.title": "Turn on HTTPS?",
  "https.confirm.body":
    "Gonzo will ask the certificate authority for a certificate for the names above and renew it before it expires. The authority's terms of service apply.",
  "https.confirm.termsLink": "Read the terms of service",
  "https.confirm.customTerms":
    "The terms of service are published by the authority behind {url}.",
  "https.confirm.terms": "I accept the terms of service",
  "https.confirm.staging":
    "Suggested first try: Let's Encrypt limits failed attempts on the real authority. Use staging until a certificate is issued, then switch to the real one.",
  "https.confirm.useStaging": "Turn on with staging",
  "https.confirm.turnOn": "Turn on HTTPS",
  "https.problem.directory_unreachable":
    "The certificate authority could not be reached.",
  "https.problem.account_failed":
    "The account with the certificate authority could not be registered.",
  "https.problem.order_failed":
    "The certificate authority refused the request for a certificate.",
  "https.problem.challenge_failed":
    "The certificate authority could not verify the domain.",
  "https.problem.finalize_failed": "The certificate was not issued.",
  "https.problem.store_failed":
    "The certificate could not be stored in the state folder.",
  "https.problem.rate_limited":
    "The certificate authority asked to try again later.",
  "https.problem.no_solver": "This kind of proof is not available.",
  "https.problem.dns_provider_failed":
    "The DNS provider {provider} refused the update (status {status}): {detail}",
  "https.problem.listen_failed": "Cannot listen on {address}: {detail}",
  "https.problem.unknown": "The attempt failed ({code}).",
  "https.err.terms_not_accepted":
    "Accept the terms of service of the certificate authority first.",
  "https.err.no_domain": "Name at least one domain.",
  "https.err.too_many_domains": "A certificate holds at most 100 names.",
  "https.err.invalid_domain":
    "Use host names such as gonzo.example.com, or *.example.com with the DNS proof.",
  "https.err.invalid_email": "Use a plain address such as admin@example.com.",
  "https.err.invalid_directory":
    "Use production, staging or the https address of an ACME directory.",
  "https.err.invalid_address": "Use host:port or :port.",
  "https.err.invalid_challenge": "Choose HTTP or DNS.",
  "https.err.dns_provider_missing": "Choose the DNS provider.",
  "https.err.invalid_dns_provider": "Choose Cloudflare or RFC 2136.",
  "https.err.invalid_dns_zone": "Use a zone name such as example.com.",
  "https.err.invalid_dns_server":
    "Use a host name or address, with an optional port.",
  "https.err.invalid_dns_key_name": "Use a valid DNS name for the key.",
  "https.err.invalid_dns_key_algorithm": "Choose one of the listed algorithms.",
  "https.err.invalid_dns_secret": "A TSIG secret is base64 text.",
  "https.err.dns_secret_missing": "Enter the credential of the DNS provider.",
  "https.err.dns_server_missing": "Enter the name server.",
  "https.err.dns_key_name_missing": "Enter the TSIG key name.",
  "https.err.dns_zone_missing": "Enter the DNS zone.",
} as const;
