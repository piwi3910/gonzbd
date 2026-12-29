import type { https } from "../en/https.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plHttps = {
  "https.title": "Certyfikat HTTPS",
  "https.description":
    "Gonzo może samodzielnie obsługiwać HTTPS z bezpłatnym certyfikatem Let's Encrypt, w układzie bez reverse proxy. Reverse proxy pozostaje zwykłym układem: zostaw tę opcję wyłączoną, jeśli już go używasz.",
  "https.enable": "Obsługuj HTTPS z certyfikatem",
  "https.enable.hint":
    "Domyślnie wyłączone. Dopóki opcja jest wyłączona, Gonzo nie otwiera dodatkowego portu i nigdy nie łączy się z urzędem certyfikacji.",
  "https.status": "Certyfikat",
  "https.state.off": "Wyłączone",
  "https.state.pending": "Oczekiwanie na certyfikat",
  "https.state.issuing": "Trwa żądanie certyfikatu",
  "https.state.ready": "Certyfikat jest na miejscu",
  "https.state.failed": "Ostatnia próba się nie powiodła",
  "https.nextAttempt": "Następna próba: {when}",
  "https.cert.names": "Nazwy w certyfikacie",
  "https.cert.issuer": "Wystawca",
  "https.cert.expires": "Wygasa",
  "https.domains": "Nazwy domen",
  "https.domains.hint":
    "Po jednej w wierszu. Nazwa taka jak *.example.com (wildcard) wymaga potwierdzenia przez DNS.",
  "https.email": "Adres e-mail (opcjonalnie)",
  "https.email.hint":
    "Dokąd urząd certyfikacji wysyła powiadomienia o wygaśnięciu.",
  "https.directory": "Urząd certyfikacji",
  "https.directory.hint":
    "Najpierw wypróbuj staging: ma znacznie luźniejsze limity, ale przeglądarki nie ufają jego certyfikatom.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (certyfikaty testowe)",
  "https.directory.custom": "Inny urząd: {url}",
  "https.listen": "Adres HTTPS",
  "https.listen.hint":
    "Gdzie Gonzo obsługuje HTTPS, na przykład :8443. Przekieruj na niego publiczny port 443.",
  "https.challenge": "Potwierdzenie domeny",
  "https.challenge.hint":
    "HTTP wymaga, aby publiczny port 80 docierał do Gonzo. DNS nie wymaga portu przychodzącego i pozwala też na nazwy wildcard.",
  "https.challenge.http": "HTTP (port 80)",
  "https.challenge.dns": "DNS (bez portu przychodzącego)",
  "https.challengeListen": "Dodatkowy adres dla potwierdzenia HTTP",
  "https.challengeListen.hint":
    "Opcjonalnie, na przykład :80. Puste: odpowiada tylko główny adres Gonzo.",
  "https.dnsProvider": "Dostawca DNS",
  "https.provider.none": "Wybierz dostawcę",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Serwer nazw RFC 2136",
  "https.dnsZone": "Strefa DNS",
  "https.dnsZone.hint":
    "Strefa zawierająca nazwy, np. example.com. Cloudflare znajduje ją, gdy pole jest puste; RFC 2136 jej wymaga.",
  "https.dnsServer": "Serwer nazw",
  "https.dnsServer.hint":
    "Host lub host:port przyjmujący aktualizacje; domyślnie port 53.",
  "https.dnsKeyName": "Nazwa klucza TSIG",
  "https.dnsKeyAlgorithm": "Algorytm TSIG",
  "https.dnsSecret.cloudflare": "Token API Cloudflare",
  "https.dnsSecret.rfc2136": "Sekret TSIG (base64)",
  "https.dnsSecret.hint":
    "Sekret: jest przechowywany osobno, nigdy więcej nie wyświetlany i maskowany w logach. Zostaw kropki bez zmian, aby zachować zapisany.",
  "https.save": "Zapisz ustawienia HTTPS",
  "https.saved": "Zapisano ustawienia HTTPS",
  "https.footerNote": "Zmiana działa bez restartu",
  "https.loadFailed": "Nie udało się wczytać ustawień HTTPS",
  "https.confirm.title": "Włączyć HTTPS?",
  "https.confirm.body":
    "Gonzo poprosi urząd certyfikacji o certyfikat dla powyższych nazw i odnowi go przed wygaśnięciem. Obowiązują warunki korzystania z usługi urzędu.",
  "https.confirm.termsLink": "Przeczytaj warunki korzystania z usługi",
  "https.confirm.customTerms":
    "Warunki korzystania z usługi publikuje urząd działający pod adresem {url}.",
  "https.confirm.terms": "Akceptuję warunki korzystania z usługi",
  "https.confirm.staging":
    "Sugerowana pierwsza próba: Let's Encrypt ogranicza nieudane próby w prawdziwym urzędzie. Używaj stagingu, aż certyfikat zostanie wystawiony, a potem przełącz na prawdziwy.",
  "https.confirm.useStaging": "Włącz ze stagingiem",
  "https.confirm.turnOn": "Włącz HTTPS",
  "https.problem.directory_unreachable":
    "Nie udało się połączyć z urzędem certyfikacji.",
  "https.problem.account_failed":
    "Nie udało się zarejestrować konta w urzędzie certyfikacji.",
  "https.problem.order_failed":
    "Urząd certyfikacji odrzucił żądanie certyfikatu.",
  "https.problem.challenge_failed":
    "Urząd certyfikacji nie zdołał zweryfikować domeny.",
  "https.problem.finalize_failed": "Certyfikat nie został wystawiony.",
  "https.problem.store_failed":
    "Nie udało się zapisać certyfikatu w folderze stanu.",
  "https.problem.rate_limited":
    "Urząd certyfikacji poprosił o ponowienie próby później.",
  "https.problem.no_solver": "Ten rodzaj potwierdzenia jest niedostępny.",
  "https.problem.dns_provider_failed":
    "Dostawca DNS {provider} odrzucił aktualizację (status {status}): {detail}",
  "https.problem.listen_failed": "Nie można nasłuchiwać na {address}: {detail}",
  "https.problem.unknown": "Próba się nie powiodła ({code}).",
  "https.err.terms_not_accepted":
    "Najpierw zaakceptuj warunki korzystania z usługi urzędu certyfikacji.",
  "https.err.no_domain": "Podaj co najmniej jedną domenę.",
  "https.err.too_many_domains": "Certyfikat zawiera najwyżej 100 nazw.",
  "https.err.invalid_domain":
    "Użyj nazw hostów, np. gonzo.example.com, lub *.example.com z potwierdzeniem przez DNS.",
  "https.err.invalid_email": "Użyj zwykłego adresu, np. admin@example.com.",
  "https.err.invalid_directory":
    "Użyj production, staging lub adresu https katalogu ACME.",
  "https.err.invalid_address": "Użyj host:port lub :port.",
  "https.err.invalid_challenge": "Wybierz HTTP lub DNS.",
  "https.err.dns_provider_missing": "Wybierz dostawcę DNS.",
  "https.err.invalid_dns_provider": "Wybierz Cloudflare lub RFC 2136.",
  "https.err.invalid_dns_zone": "Użyj nazwy strefy, np. example.com.",
  "https.err.invalid_dns_server":
    "Użyj nazwy hosta lub adresu, z opcjonalnym portem.",
  "https.err.invalid_dns_key_name": "Użyj poprawnej nazwy DNS dla klucza.",
  "https.err.invalid_dns_key_algorithm":
    "Wybierz jeden z wymienionych algorytmów.",
  "https.err.invalid_dns_secret": "Sekret TSIG to tekst w base64.",
  "https.err.dns_secret_missing": "Wpisz dane uwierzytelniające dostawcy DNS.",
  "https.err.dns_server_missing": "Wpisz serwer nazw.",
  "https.err.dns_key_name_missing": "Wpisz nazwę klucza TSIG.",
  "https.err.dns_zone_missing": "Wpisz strefę DNS.",
} satisfies Record<keyof typeof https, string>;
