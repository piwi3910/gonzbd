import type { https } from "../en/https.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deHttps = {
  "https.title": "HTTPS-Zertifikat",
  "https.description":
    "Gonzo kann HTTPS selbst mit einem kostenlosen Zertifikat von Let's Encrypt ausliefern, für einen Aufbau ohne Reverse-Proxy. Ein Reverse-Proxy bleibt der übliche Aufbau: Lassen Sie dies aus, wenn Sie bereits einen verwenden.",
  "https.enable": "HTTPS mit einem Zertifikat ausliefern",
  "https.enable.hint":
    "Standardmäßig aus. Solange es aus ist, öffnet Gonzo keinen zusätzlichen Port und kontaktiert nie eine Zertifizierungsstelle.",
  "https.status": "Zertifikat",
  "https.state.off": "Aus",
  "https.state.pending": "Warten auf das Zertifikat",
  "https.state.issuing": "Zertifikat wird angefordert",
  "https.state.ready": "Zertifikat vorhanden",
  "https.state.failed": "Letzter Versuch fehlgeschlagen",
  "https.nextAttempt": "Nächster Versuch: {when}",
  "https.cert.names": "Namen im Zertifikat",
  "https.cert.issuer": "Ausgestellt von",
  "https.cert.expires": "Läuft ab am",
  "https.domains": "Domainnamen",
  "https.domains.hint":
    "Einer pro Zeile. Ein Name wie *.example.com (ein Wildcard) erfordert den DNS-Nachweis.",
  "https.email": "E-Mail-Adresse (optional)",
  "https.email.hint":
    "Wohin die Zertifizierungsstelle Hinweise zum Ablauf sendet.",
  "https.directory": "Zertifizierungsstelle",
  "https.directory.hint":
    "Versuchen Sie zuerst Staging: Es hat deutlich großzügigere Limits, aber Browser vertrauen seinen Zertifikaten nicht.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt Staging (Testzertifikate)",
  "https.directory.custom": "Andere Stelle: {url}",
  "https.listen": "HTTPS-Adresse",
  "https.listen.hint":
    "Wo Gonzo HTTPS ausliefert, zum Beispiel :8443. Leiten Sie den öffentlichen Port 443 dorthin weiter.",
  "https.challenge": "Nachweis der Domain",
  "https.challenge.hint":
    "HTTP erfordert, dass der öffentliche Port 80 Gonzo erreicht. DNS braucht keinen eingehenden Port und ermöglicht auch Wildcard-Namen.",
  "https.challenge.http": "HTTP (Port 80)",
  "https.challenge.dns": "DNS (kein eingehender Port)",
  "https.challengeListen": "Zusätzliche Adresse für den HTTP-Nachweis",
  "https.challengeListen.hint":
    "Optional, zum Beispiel :80. Leer wird nur auf der Hauptadresse von Gonzo geantwortet.",
  "https.dnsProvider": "DNS-Anbieter",
  "https.provider.none": "Anbieter wählen",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "RFC-2136-Nameserver",
  "https.dnsZone": "DNS-Zone",
  "https.dnsZone.hint":
    "Die Zone, die die Namen enthält, etwa example.com. Cloudflare findet sie, wenn das Feld leer ist; RFC 2136 braucht sie.",
  "https.dnsServer": "Nameserver",
  "https.dnsServer.hint":
    "Host oder Host:Port, der Updates annimmt; Standard ist Port 53.",
  "https.dnsKeyName": "Name des TSIG-Schlüssels",
  "https.dnsKeyAlgorithm": "TSIG-Algorithmus",
  "https.dnsSecret.cloudflare": "Cloudflare-API-Token",
  "https.dnsSecret.rfc2136": "TSIG-Geheimnis (Base64)",
  "https.dnsSecret.hint":
    "Ein Geheimnis: Es wird getrennt gespeichert, nie wieder angezeigt und in Logs maskiert. Lassen Sie die Punkte stehen, um das gespeicherte zu behalten.",
  "https.save": "HTTPS-Einstellungen speichern",
  "https.saved": "HTTPS-Einstellungen gespeichert",
  "https.footerNote": "Eine Änderung gilt ohne Neustart",
  "https.loadFailed": "Die HTTPS-Einstellungen konnten nicht geladen werden",
  "https.confirm.title": "HTTPS einschalten?",
  "https.confirm.body":
    "Gonzo fordert bei der Zertifizierungsstelle ein Zertifikat für die obigen Namen an und erneuert es vor Ablauf. Es gelten die Nutzungsbedingungen der Stelle.",
  "https.confirm.termsLink": "Nutzungsbedingungen lesen",
  "https.confirm.customTerms":
    "Die Nutzungsbedingungen werden von der Stelle hinter {url} veröffentlicht.",
  "https.confirm.terms": "Ich akzeptiere die Nutzungsbedingungen",
  "https.confirm.staging":
    "Empfohlener erster Versuch: Let's Encrypt begrenzt fehlgeschlagene Versuche bei der echten Stelle. Verwenden Sie Staging, bis ein Zertifikat ausgestellt ist, und wechseln Sie dann zur echten.",
  "https.confirm.useStaging": "Mit Staging einschalten",
  "https.confirm.turnOn": "HTTPS einschalten",
  "https.problem.directory_unreachable":
    "Die Zertifizierungsstelle war nicht erreichbar.",
  "https.problem.account_failed":
    "Das Konto bei der Zertifizierungsstelle konnte nicht registriert werden.",
  "https.problem.order_failed":
    "Die Zertifizierungsstelle hat die Anforderung eines Zertifikats abgelehnt.",
  "https.problem.challenge_failed":
    "Die Zertifizierungsstelle konnte die Domain nicht überprüfen.",
  "https.problem.finalize_failed": "Das Zertifikat wurde nicht ausgestellt.",
  "https.problem.store_failed":
    "Das Zertifikat konnte nicht im Statusordner gespeichert werden.",
  "https.problem.rate_limited":
    "Die Zertifizierungsstelle bat darum, es später erneut zu versuchen.",
  "https.problem.no_solver": "Diese Art von Nachweis ist nicht verfügbar.",
  "https.problem.dns_provider_failed":
    "Der DNS-Anbieter {provider} hat das Update abgelehnt (Status {status}): {detail}",
  "https.problem.listen_failed":
    "Auf {address} kann nicht gelauscht werden: {detail}",
  "https.problem.unknown": "Der Versuch ist fehlgeschlagen ({code}).",
  "https.err.terms_not_accepted":
    "Akzeptieren Sie zuerst die Nutzungsbedingungen der Zertifizierungsstelle.",
  "https.err.no_domain": "Nennen Sie mindestens eine Domain.",
  "https.err.too_many_domains": "Ein Zertifikat enthält höchstens 100 Namen.",
  "https.err.invalid_domain":
    "Verwenden Sie Hostnamen wie gonzo.example.com oder *.example.com mit dem DNS-Nachweis.",
  "https.err.invalid_email":
    "Verwenden Sie eine einfache Adresse wie admin@example.com.",
  "https.err.invalid_directory":
    "Verwenden Sie production, staging oder die https-Adresse eines ACME-Verzeichnisses.",
  "https.err.invalid_address": "Verwenden Sie Host:Port oder :Port.",
  "https.err.invalid_challenge": "Wählen Sie HTTP oder DNS.",
  "https.err.dns_provider_missing": "Wählen Sie den DNS-Anbieter.",
  "https.err.invalid_dns_provider": "Wählen Sie Cloudflare oder RFC 2136.",
  "https.err.invalid_dns_zone":
    "Verwenden Sie einen Zonennamen wie example.com.",
  "https.err.invalid_dns_server":
    "Verwenden Sie einen Hostnamen oder eine Adresse, optional mit Port.",
  "https.err.invalid_dns_key_name":
    "Verwenden Sie einen gültigen DNS-Namen für den Schlüssel.",
  "https.err.invalid_dns_key_algorithm":
    "Wählen Sie einen der aufgeführten Algorithmen.",
  "https.err.invalid_dns_secret": "Ein TSIG-Geheimnis ist Base64-Text.",
  "https.err.dns_secret_missing":
    "Geben Sie die Zugangsdaten des DNS-Anbieters ein.",
  "https.err.dns_server_missing": "Geben Sie den Nameserver ein.",
  "https.err.dns_key_name_missing":
    "Geben Sie den Namen des TSIG-Schlüssels ein.",
  "https.err.dns_zone_missing": "Geben Sie die DNS-Zone ein.",
} satisfies Record<keyof typeof https, string>;
