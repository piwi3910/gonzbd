import type { https } from "../en/https.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruHttps = {
  "https.title": "Сертификат HTTPS",
  "https.description":
    "Gonzo может сам отдавать HTTPS с бесплатным сертификатом Let's Encrypt — для установки без обратного прокси. Обычный вариант по-прежнему обратный прокси: оставьте параметр выключенным, если он у вас уже есть.",
  "https.enable": "Отдавать HTTPS с сертификатом",
  "https.enable.hint":
    "По умолчанию выключено. Пока параметр выключен, Gonzo не открывает дополнительный порт и никогда не обращается к удостоверяющему центру.",
  "https.status": "Сертификат",
  "https.state.off": "Выключено",
  "https.state.pending": "Ожидание сертификата",
  "https.state.issuing": "Сертификат запрашивается",
  "https.state.ready": "Сертификат на месте",
  "https.state.failed": "Последняя попытка не удалась",
  "https.nextAttempt": "Следующая попытка: {when}",
  "https.cert.names": "Имена в сертификате",
  "https.cert.issuer": "Кем выдан",
  "https.cert.expires": "Истекает",
  "https.domains": "Доменные имена",
  "https.domains.hint":
    "По одному в строке. Имя вида *.example.com (подстановочное) требует подтверждения через DNS.",
  "https.email": "Адрес электронной почты (необязательно)",
  "https.email.hint":
    "Куда удостоверяющий центр присылает уведомления об окончании срока.",
  "https.directory": "Удостоверяющий центр",
  "https.directory.hint":
    "Сначала попробуйте staging: лимиты там гораздо мягче, но браузеры не доверяют его сертификатам.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (тестовые сертификаты)",
  "https.directory.custom": "Другой центр: {url}",
  "https.listen": "Адрес HTTPS",
  "https.listen.hint":
    "Где Gonzo отдаёт HTTPS, например :8443. Пробросьте на него публичный порт 443.",
  "https.challenge": "Подтверждение домена",
  "https.challenge.hint":
    "HTTP требует, чтобы публичный порт 80 доходил до Gonzo. DNS не требует входящего порта и позволяет подстановочные имена.",
  "https.challenge.http": "HTTP (порт 80)",
  "https.challenge.dns": "DNS (без входящего порта)",
  "https.challengeListen": "Дополнительный адрес для подтверждения по HTTP",
  "https.challengeListen.hint":
    "Необязательно, например :80. Если пусто, отвечает только основной адрес Gonzo.",
  "https.dnsProvider": "Провайдер DNS",
  "https.provider.none": "Выберите провайдера",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Сервер имён RFC 2136",
  "https.dnsZone": "Зона DNS",
  "https.dnsZone.hint":
    "Зона, содержащая имена, например example.com. Cloudflare находит её, если поле пусто; для RFC 2136 она обязательна.",
  "https.dnsServer": "Сервер имён",
  "https.dnsServer.hint":
    "Хост или хост:порт, принимающий обновления; по умолчанию порт 53.",
  "https.dnsKeyName": "Имя ключа TSIG",
  "https.dnsKeyAlgorithm": "Алгоритм TSIG",
  "https.dnsSecret.cloudflare": "Токен API Cloudflare",
  "https.dnsSecret.rfc2136": "Секрет TSIG (base64)",
  "https.dnsSecret.hint":
    "Секрет хранится отдельно, больше не показывается и скрывается в журналах. Оставьте точки как есть, чтобы сохранить записанный секрет.",
  "https.save": "Сохранить настройки HTTPS",
  "https.saved": "Настройки HTTPS сохранены",
  "https.footerNote": "Изменение вступает в силу без перезапуска",
  "https.loadFailed": "Не удалось загрузить настройки HTTPS",
  "https.confirm.title": "Включить HTTPS?",
  "https.confirm.body":
    "Gonzo запросит у удостоверяющего центра сертификат для указанных выше имён и обновит его до истечения срока. Действуют условия использования центра.",
  "https.confirm.termsLink": "Прочитать условия использования",
  "https.confirm.customTerms":
    "Условия использования публикует центр по адресу {url}.",
  "https.confirm.terms": "Я принимаю условия использования",
  "https.confirm.staging":
    "Рекомендуемая первая попытка: Let's Encrypt ограничивает неудачные попытки на настоящем центре. Используйте staging, пока сертификат не выдан, затем переключитесь на настоящий.",
  "https.confirm.useStaging": "Включить со staging",
  "https.confirm.turnOn": "Включить HTTPS",
  "https.problem.directory_unreachable":
    "Не удалось связаться с удостоверяющим центром.",
  "https.problem.account_failed":
    "Не удалось зарегистрировать учётную запись в удостоверяющем центре.",
  "https.problem.order_failed":
    "Удостоверяющий центр отклонил запрос сертификата.",
  "https.problem.challenge_failed":
    "Удостоверяющий центр не смог подтвердить домен.",
  "https.problem.finalize_failed": "Сертификат не выдан.",
  "https.problem.store_failed":
    "Не удалось сохранить сертификат в папке состояния.",
  "https.problem.rate_limited":
    "Удостоверяющий центр попросил повторить позже.",
  "https.problem.no_solver": "Этот вид подтверждения недоступен.",
  "https.problem.dns_provider_failed":
    "Провайдер DNS {provider} отклонил обновление (статус {status}): {detail}",
  "https.problem.listen_failed": "Не удаётся слушать {address}: {detail}",
  "https.problem.unknown": "Попытка не удалась ({code}).",
  "https.err.terms_not_accepted":
    "Сначала примите условия использования удостоверяющего центра.",
  "https.err.no_domain": "Укажите хотя бы один домен.",
  "https.err.too_many_domains": "Сертификат содержит не более 100 имён.",
  "https.err.invalid_domain":
    "Используйте имена хостов вида gonzo.example.com или *.example.com с подтверждением через DNS.",
  "https.err.invalid_email":
    "Используйте обычный адрес, например admin@example.com.",
  "https.err.invalid_directory":
    "Используйте production, staging или https-адрес каталога ACME.",
  "https.err.invalid_address": "Используйте хост:порт или :порт.",
  "https.err.invalid_challenge": "Выберите HTTP или DNS.",
  "https.err.dns_provider_missing": "Выберите провайдера DNS.",
  "https.err.invalid_dns_provider": "Выберите Cloudflare или RFC 2136.",
  "https.err.invalid_dns_zone": "Используйте имя зоны, например example.com.",
  "https.err.invalid_dns_server":
    "Используйте имя хоста или адрес, при необходимости с портом.",
  "https.err.invalid_dns_key_name": "Используйте для ключа допустимое DNS-имя.",
  "https.err.invalid_dns_key_algorithm":
    "Выберите один из перечисленных алгоритмов.",
  "https.err.invalid_dns_secret": "Секрет TSIG — это текст в base64.",
  "https.err.dns_secret_missing": "Введите учётные данные провайдера DNS.",
  "https.err.dns_server_missing": "Введите сервер имён.",
  "https.err.dns_key_name_missing": "Введите имя ключа TSIG.",
  "https.err.dns_zone_missing": "Введите зону DNS.",
} satisfies Record<keyof typeof https, string>;
