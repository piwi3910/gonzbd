import type { https } from "../en/https.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csHttps = {
  "https.title": "Certifikát HTTPS",
  "https.description":
    "Gonzo umí HTTPS poskytovat samo s bezplatným certifikátem od Let's Encrypt, pro nasazení bez reverzní proxy. Reverzní proxy zůstává obvyklým řešením: pokud už nějakou používáte, nechte tuto volbu vypnutou.",
  "https.enable": "Poskytovat HTTPS s certifikátem",
  "https.enable.hint":
    "Ve výchozím stavu vypnuto. Dokud je vypnuto, Gonzo neotevírá žádný další port a nikdy nekontaktuje certifikační autoritu.",
  "https.status": "Certifikát",
  "https.state.off": "Vypnuto",
  "https.state.pending": "Čeká se na certifikát",
  "https.state.issuing": "Certifikát se vyžaduje",
  "https.state.ready": "Certifikát je na místě",
  "https.state.failed": "Poslední pokus selhal",
  "https.nextAttempt": "Další pokus: {when}",
  "https.cert.names": "Jména v certifikátu",
  "https.cert.issuer": "Vydal",
  "https.cert.expires": "Vyprší",
  "https.domains": "Doménová jména",
  "https.domains.hint":
    "Jedno na řádek. Jméno jako *.example.com (zástupný znak) vyžaduje důkaz přes DNS.",
  "https.email": "E-mailová adresa (volitelné)",
  "https.email.hint":
    "Kam certifikační autorita posílá upozornění na vypršení.",
  "https.directory": "Certifikační autorita",
  "https.directory.hint":
    "Nejdřív zkuste staging: má mnohem volnější limity, ale prohlížeče jeho certifikátům nevěří.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (testovací certifikáty)",
  "https.directory.custom": "Jiná autorita: {url}",
  "https.listen": "Adresa HTTPS",
  "https.listen.hint":
    "Kde Gonzo poskytuje HTTPS, například :8443. Přesměrujte na ni veřejný port 443.",
  "https.challenge": "Důkaz domény",
  "https.challenge.hint":
    "HTTP vyžaduje, aby veřejný port 80 dosáhl na Gonzo. DNS nepotřebuje příchozí port a umožňuje i zástupná jména.",
  "https.challenge.http": "HTTP (port 80)",
  "https.challenge.dns": "DNS (bez příchozího portu)",
  "https.challengeListen": "Další adresa pro důkaz přes HTTP",
  "https.challengeListen.hint":
    "Volitelné, například :80. Prázdné odpovídá jen na hlavní adrese Gonza.",
  "https.dnsProvider": "Poskytovatel DNS",
  "https.provider.none": "Vyberte poskytovatele",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Jmenný server RFC 2136",
  "https.dnsZone": "Zóna DNS",
  "https.dnsZone.hint":
    "Zóna, která obsahuje jména, například example.com. Cloudflare ji najde, když je prázdná; RFC 2136 ji potřebuje.",
  "https.dnsServer": "Jmenný server",
  "https.dnsServer.hint":
    "Hostitel nebo hostitel:port, který přijímá aktualizace; výchozí port 53.",
  "https.dnsKeyName": "Název klíče TSIG",
  "https.dnsKeyAlgorithm": "Algoritmus TSIG",
  "https.dnsSecret.cloudflare": "API token Cloudflare",
  "https.dnsSecret.rfc2136": "Tajemství TSIG (base64)",
  "https.dnsSecret.hint":
    "Tajemství: ukládá se zvlášť, už se nezobrazí a v logech je zamaskováno. Ponechte tečky beze změny, aby zůstalo uložené.",
  "https.save": "Uložit nastavení HTTPS",
  "https.saved": "Nastavení HTTPS uloženo",
  "https.footerNote": "Změna se projeví bez restartu",
  "https.loadFailed": "Nastavení HTTPS se nepodařilo načíst",
  "https.confirm.title": "Zapnout HTTPS?",
  "https.confirm.body":
    "Gonzo požádá certifikační autoritu o certifikát pro výše uvedená jména a obnoví jej před vypršením. Platí podmínky služby autority.",
  "https.confirm.termsLink": "Přečíst podmínky služby",
  "https.confirm.customTerms":
    "Podmínky služby zveřejňuje autorita za adresou {url}.",
  "https.confirm.terms": "Souhlasím s podmínkami služby",
  "https.confirm.staging":
    "Doporučený první pokus: Let's Encrypt omezuje neúspěšné pokusy u skutečné autority. Používejte staging, dokud nebude certifikát vydán, a pak přepněte na skutečnou.",
  "https.confirm.useStaging": "Zapnout se stagingem",
  "https.confirm.turnOn": "Zapnout HTTPS",
  "https.problem.directory_unreachable":
    "Certifikační autoritu se nepodařilo kontaktovat.",
  "https.problem.account_failed":
    "Účet u certifikační autority se nepodařilo zaregistrovat.",
  "https.problem.order_failed":
    "Certifikační autorita odmítla žádost o certifikát.",
  "https.problem.challenge_failed":
    "Certifikační autorita nemohla ověřit doménu.",
  "https.problem.finalize_failed": "Certifikát nebyl vydán.",
  "https.problem.store_failed":
    "Certifikát se nepodařilo uložit do složky stavu.",
  "https.problem.rate_limited":
    "Certifikační autorita požádala o opakování později.",
  "https.problem.no_solver": "Tento druh důkazu není dostupný.",
  "https.problem.dns_provider_failed":
    "Poskytovatel DNS {provider} odmítl aktualizaci (stav {status}): {detail}",
  "https.problem.listen_failed": "Nelze naslouchat na {address}: {detail}",
  "https.problem.unknown": "Pokus selhal ({code}).",
  "https.err.terms_not_accepted":
    "Nejdřív přijměte podmínky služby certifikační autority.",
  "https.err.no_domain": "Uveďte alespoň jednu doménu.",
  "https.err.too_many_domains": "Certifikát obsahuje nejvýše 100 jmen.",
  "https.err.invalid_domain":
    "Použijte jména hostitelů jako gonzo.example.com nebo *.example.com s důkazem přes DNS.",
  "https.err.invalid_email":
    "Použijte běžnou adresu, například admin@example.com.",
  "https.err.invalid_directory":
    "Použijte production, staging nebo adresu https adresáře ACME.",
  "https.err.invalid_address": "Použijte hostitel:port nebo :port.",
  "https.err.invalid_challenge": "Vyberte HTTP nebo DNS.",
  "https.err.dns_provider_missing": "Vyberte poskytovatele DNS.",
  "https.err.invalid_dns_provider": "Vyberte Cloudflare nebo RFC 2136.",
  "https.err.invalid_dns_zone": "Použijte název zóny, například example.com.",
  "https.err.invalid_dns_server":
    "Použijte jméno hostitele nebo adresu, volitelně s portem.",
  "https.err.invalid_dns_key_name": "Použijte pro klíč platné jméno DNS.",
  "https.err.invalid_dns_key_algorithm": "Vyberte jeden z uvedených algoritmů.",
  "https.err.invalid_dns_secret": "Tajemství TSIG je text v base64.",
  "https.err.dns_secret_missing":
    "Zadejte přihlašovací údaje poskytovatele DNS.",
  "https.err.dns_server_missing": "Zadejte jmenný server.",
  "https.err.dns_key_name_missing": "Zadejte název klíče TSIG.",
  "https.err.dns_zone_missing": "Zadejte zónu DNS.",
} satisfies Record<keyof typeof https, string>;
