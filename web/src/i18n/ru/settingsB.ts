import type { settingsB } from "../en/settingsB.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruSettingsB = {
  "settings.import.neverMigrated": "Намеренно не переносится никогда",
  "settings.import.queueAndHistory": "Очередь и история",
  "settings.import.summaryMore": "{list}, ещё {count}",
  "settings.importPage.backupMade": "Сначала создана резервная копия {name}. ",
  "settings.importPage.cancel": "Отменить импорт",
  "settings.importPage.changeHost":
    "Укажите этот хост в приложениях, которые используют API, чтобы они работали с Gonzo.",
  "settings.importPage.check.connected": "Соединение установлено.",
  "settings.importPage.check.failed": "Сбой.",
  "settings.importPage.check.ok": "Хорошо.",
  "settings.importPage.check.problem": "Проблема.",
  "settings.importPage.check.skipped": "Пропущено.",
  "settings.importPage.checks.folders": "Проверка папок",
  "settings.importPage.checks.servers": "Проверка соединения с серверами",
  "settings.importPage.chooseFile": "Сначала выберите файл sabnzbd.ini.",
  "settings.importPage.col.item": "Элемент",
  "settings.importPage.col.outcome": "Результат",
  "settings.importPage.eyebrow": "Конфигурация",
  "settings.importPage.finished": "Импорт завершён.",
  "settings.importPage.imported": "Что импортировано",
  "settings.importPage.kind.apiKey": "Ключ API",
  "settings.importPage.kind.category": "Категория",
  "settings.importPage.kind.folder": "Папка",
  "settings.importPage.kind.rssFeed": "RSS-лента",
  "settings.importPage.kind.server": "Сервер",
  "settings.importPage.kind.speedLimit": "Лимит скорости",
  "settings.importPage.last.noRollback":
    "Откатить уже нельзя, так как после этого настройки изменились.",
  "settings.importPage.last.sub": "Применено {when}.",
  "settings.importPage.last.title": "Последний импорт",
  "settings.importPage.preview": "Предпросмотр импорта",
  "settings.importPage.progress": "Ход выполнения",
  "settings.importPage.reading": "Чтение…",
  "settings.importPage.rollback": "Откатить этот импорт",
  "settings.importPage.rollbackFailed": "Не удалось откатить: {error}",
  "settings.importPage.step.apply": "Применение",
  "settings.importPage.step.mapPaths": "Сопоставление путей",
  "settings.importPage.step.review": "Проверка",
  "settings.importPage.step.upload": "Загрузка sabnzbd.ini",
  "settings.importPage.sub":
    "Ничего не сохраняется, пока вы не примените импорт. Копия ваших текущих настроек для отката сохраняется.",
  "settings.importPage.title": "Импорт из SABnzbd",
  "settings.importPage.unavailable.body":
    "Импорт из SABnzbd недоступен на этом сервере.",
  "settings.importPage.unavailable.title": "Импорт недоступен",
  "settings.importPage.undo":
    "Отменить можно в любой момент в разделе Настройки › Резервные копии и импорт.",
  "settings.importPage.upload.aria": "Загрузить sabnzbd.ini",
  "settings.importPage.upload.label": "Файл конфигурации SABnzbd (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Переносит из файла sabnzbd.ini серверы, категории, ключи API, RSS-ленты с их фильтрами, правила сортировки, папки и лимит скорости. Очередь и история не импортируются, скрипты не запускаются.",
  "settings.importPage.upload.title": "Загрузите свою конфигурацию",
  "settings.importPage.wrong": "Что-то пошло не так",
  "settings.importReview.all.caption":
    "Все настройки SABnzbd и что с ними происходит",
  "settings.importReview.all.summary": "Все настройки в файле ({count})",
  "settings.importReview.apply":
    "Применить {count, plural, one {# настройку} few {# настройки} many {# настроек} other {# настройки}}",
  "settings.importReview.categories.aria": "Категории в файле",
  "settings.importReview.categories.title": "Категории",
  "settings.importReview.category.changes": "Изменяет {list}",
  "settings.importReview.category.changes.fallback": "категорию",
  "settings.importReview.category.completeFolder": "(папка завершённых)",
  "settings.importReview.category.import.aria":
    "Импортировать категорию {name}",
  "settings.importReview.col.action": "Действие",
  "settings.importReview.col.category": "Категория",
  "settings.importReview.col.check": "Проверка",
  "settings.importReview.col.connections": "Соединения",
  "settings.importReview.col.detail": "Подробности",
  "settings.importReview.col.feed": "Лента",
  "settings.importReview.col.folder": "Папка",
  "settings.importReview.col.import": "Импорт",
  "settings.importReview.col.key": "Ключ",
  "settings.importReview.col.mapsTo": "Сопоставляется с",
  "settings.importReview.col.result": "Результат",
  "settings.importReview.col.rules": "Правила",
  "settings.importReview.col.sabPath": "Путь SABnzbd",
  "settings.importReview.col.scope": "Область",
  "settings.importReview.col.server": "Сервер",
  "settings.importReview.col.setting": "Настройка",
  "settings.importReview.col.status": "Статус",
  "settings.importReview.conflicts.title": "Проверьте это перед применением",
  "settings.importReview.count.category":
    "{count, plural, one {# категория} few {# категории} many {# категорий} other {# категории}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# дублирующий сервер} few {# дублирующих сервера} many {# дублирующих серверов} other {# дублирующего сервера}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# RSS-лента} few {# RSS-ленты} many {# RSS-лент} other {# RSS-ленты}}",
  "settings.importReview.count.key":
    "{count, plural, one {# ключ} few {# ключа} many {# ключей} other {# ключа}}",
  "settings.importReview.count.path":
    "{count, plural, one {# путь} few {# пути} many {# путей} other {# пути}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# путь для сопоставления} few {# пути для сопоставления} many {# путей для сопоставления} other {# пути для сопоставления}}",
  "settings.importReview.count.server":
    "{count, plural, one {# сервер} few {# сервера} many {# серверов} other {# сервера}}",
  "settings.importReview.dup.addSecond": "Добавить второй записью",
  "settings.importReview.dup.replace": "Заменить текущий",
  "settings.importReview.dup.skip": "Пропустить, оставить текущий",
  "settings.importReview.endNote":
    "Сначала создаётся резервная копия ваших текущих настроек; она появится в разделе Настройки › Резервные копии и импорт. Отменить импорт можно там в любой момент.",
  "settings.importReview.failed": "Импорт не удался",
  "settings.importReview.feed.alreadyHere": "Уже есть как {name}",
  "settings.importReview.feed.alreadyHere.fallback": "лента",
  "settings.importReview.feed.import.aria": "Импортировать ленту {name}",
  "settings.importReview.feed.new": "Новая",
  "settings.importReview.feed.newOff": "Новая, выключена",
  "settings.importReview.feed.notImported": "Не импортируется, {reason}",
  "settings.importReview.feeds.aria": "RSS-ленты в файле",
  "settings.importReview.feeds.sub":
    "Адреса скрыты, так как содержат ключ вашего индексатора. Ленты сохраняют состояние «включена» или «выключена», а то, что в них есть сейчас, отмечается как просмотренное, поэтому при первом запуске ничего не загружается.",
  "settings.importReview.feeds.title": "RSS-ленты",
  "settings.importReview.importing": "Импорт…",
  "settings.importReview.item.changed": "изменено",
  "settings.importReview.item.supported": "поддерживается",
  "settings.importReview.key.import.aria": "Импортировать ключ ({scope})",
  "settings.importReview.key.replaces": "Заменяет текущий ключ",
  "settings.importReview.key.same": "Совпадает с текущим",
  "settings.importReview.keys.aria": "Ключи API в файле",
  "settings.importReview.keys.sub":
    "Сохраняются, чтобы приложения, использующие API, продолжили работать после смены хоста",
  "settings.importReview.keys.title": "Ключи API",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Этим настройкам SABnzbd нет аналога в Gonzo, либо они вне рамок импорта",
  "settings.importReview.notImported.title": "Не импортируется",
  "settings.importReview.note.noTls": "без TLS",
  "settings.importReview.note.priority": "приоритет {n}",
  "settings.importReview.note.role": "роль: {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "пользователь {name}",
  "settings.importReview.nothingSelected": "Ничего не выбрано",
  "settings.importReview.path.free": " · свободно {size}",
  "settings.importReview.path.mapsTo.aria": "Сопоставление для {path}",
  "settings.importReview.path.notMapped": "Не сопоставлено",
  "settings.importReview.path.placeholder": "Выберите папку",
  "settings.importReview.paths.aria": "Папки для сопоставления",
  "settings.importReview.paths.sub":
    "Папки SABnzbd находятся на другом компьютере или в другом контейнере. Сопоставьте каждую с папкой, в которую Gonzo может писать.",
  "settings.importReview.paths.title": "Пути",
  "settings.importReview.scope.main": "Полный доступ",
  "settings.importReview.scope.nzb": "Только добавление",
  "settings.importReview.server.addAs": "Добавить как {name}",
  "settings.importReview.server.addFallback":
    "Добавить как резервный, приоритет {n}",
  "settings.importReview.server.cannotBeImported": "не может быть импортирован",
  "settings.importReview.server.cannotImport": "Нельзя импортировать",
  "settings.importReview.server.changes": "Изменяет {list}",
  "settings.importReview.server.duplicate.aria":
    "Действие для дубликата {name}",
  "settings.importReview.server.import.aria": "Импортировать сервер {name}",
  "settings.importReview.server.matches": "Совпадает с {name}",
  "settings.importReview.server.matches.fallback": "сервер",
  "settings.importReview.server.new": "Новый",
  "settings.importReview.servers.aria": "Серверы в файле",
  "settings.importReview.servers.sub":
    "Пароли остаются скрытыми; они импортируются как есть",
  "settings.importReview.servers.title": "Серверы",
  "settings.importReview.speed.apply": "Применить лимит скорости",
  "settings.importReview.speed.noLimit": "без лимита",
  "settings.importReview.speed.none": "нет",
  "settings.importReview.speed.sub": "Лимит SABnzbd {raw} станет {limit}",
  "settings.importReview.speed.subCurrent":
    "Лимит SABnzbd {raw} станет {limit} (сейчас {current})",
  "settings.importReview.speed.title": "Лимит скорости",
  "settings.importReview.stat.allSupported": "Всё поддерживается",
  "settings.importReview.stat.needsDecision": "Нужно решение",
  "settings.importReview.stat.notSupported": "Не поддерживается",
  "settings.importReview.stat.nothingWaits": "Ничего не ждёт вашего решения",
  "settings.importReview.stat.settings": "настроек",
  "settings.importReview.stat.willImport": "Будет импортировано",
  "settings.importReview.stillSab.body":
    "Импорт ключей API не переносит сами приложения. После применения укажите в каждом приложении этот хост либо остановите SABnzbd и отдайте Gonzo его порт.",
  "settings.importReview.stillSab.title":
    "Приложения, использующие API, всё ещё обращаются к SABnzbd",
  "settings.integrationsPane.addFolder": "Добавить папку",
  "settings.integrationsPane.addMapping":
    "Добавить ещё одно сопоставление путей",
  "settings.integrationsPane.anotherPath": "Другой путь",
  "settings.integrationsPane.anotherPath.hint":
    "Побеждает самый длинный совпадающий путь Gonzo",
  "settings.integrationsPane.clientsSeen": "Замеченные клиенты",
  "settings.integrationsPane.clientsSeen.hint":
    "Инструменты, обращавшиеся к API за последние {hours} ч",
  "settings.integrationsPane.description":
    "Другие инструменты обращаются к Gonzo через его API по адресу {where} с ключом ниже.",
  "settings.integrationsPane.extraFolder": "Дополнительная папка",
  "settings.integrationsPane.extraFolder.n": "Дополнительная папка {n}",
  "settings.integrationsPane.extraFolders":
    "Дополнительные папки, из которых API может добавлять файлы",
  "settings.integrationsPane.extraFolders.hint":
    "Помимо папок наблюдения, незавершённых и завершённых; для инструментов, которые добавляют файлы NZB по пути",
  "settings.integrationsPane.gonzoPath.n": "Путь Gonzo {n}",
  "settings.integrationsPane.host": "хост {host}, порт {port}",
  "settings.integrationsPane.keysFailed": "Не удалось загрузить ключи API",
  "settings.integrationsPane.lastSeen": "Последние обращения: {list}",
  "settings.integrationsPane.noClient": "Клиентов пока не было",
  "settings.integrationsPane.noneYet": "Пока нет",
  "settings.integrationsPane.pathSeen": "Путь, который видит инструмент",
  "settings.integrationsPane.pathSeen.hint":
    "Если контейнер инструмента монтирует загрузки в другое место",
  "settings.integrationsPane.pathSeen.n": "Путь, который видит инструмент {n}",
  "settings.integrationsPane.removeFolder": "Убрать дополнительную папку {n}",
  "settings.integrationsPane.removeMapping": "Убрать сопоставление путей {n}",
  "settings.integrationsPane.report": "Сообщать об ошибках",
  "settings.integrationsPane.report.hint":
    "Неудавшиеся задания сообщаются через API как неудавшиеся, чтобы добавивший их инструмент мог выбрать другой релиз",
  "settings.integrationsPane.save.aria": "Сохранить настройки доступа к API",
  "settings.integrationsPane.saved": "Настройки доступа к API сохранены",
  "settings.integrationsPane.settingsFailed":
    "Не удалось загрузить эти настройки",
  "settings.integrationsPane.title": "Доступ к API",
  "settings.kioskDialogs.copyFailed": "Не удалось скопировать",
  "settings.kioskDialogs.copyFailed.body":
    "Выделите ссылку и скопируйте её вручную.",
  "settings.kioskDialogs.copyLink": "Копировать ссылку",
  "settings.kioskDialogs.link.description":
    "Скопируйте её сейчас. Она показывается только один раз; Gonzo хранит лишь хеш и не сможет показать её снова.",
  "settings.kioskDialogs.link.hint":
    "Откройте её один раз на дисплее. Она выполнит вход как наблюдатель, после чего уберёт токен из адреса.",
  "settings.kioskDialogs.link.hintRotated":
    "Старая ссылка перестала работать, киоск вышел из системы. Откройте эту ссылку на дисплее.",
  "settings.kioskDialogs.link.label": "Ссылка для входа",
  "settings.kioskDialogs.link.title": "Ссылка для входа для {username}",
  "settings.kioskDialogs.linkCopied": "Ссылка скопирована",
  "settings.kioskDialogs.newLink.title":
    "Новая ссылка для входа для {username}",
  "settings.kioskDialogs.revoke.action": "Отозвать токен",
  "settings.kioskDialogs.revoke.body":
    "Пользователь {username} сразу выходит из системы и не сможет войти, пока вы не обновите токен и не получите новую ссылку.",
  "settings.kioskDialogs.revoke.title":
    "Отозвать токен пользователя {username}?",
  "settings.kioskDialogs.revoked": "Токен пользователя {username} отозван",
  "settings.kioskDialogs.rotate.action": "Обновить токен",
  "settings.kioskDialogs.rotate.body":
    "Текущая ссылка перестанет работать, а пользователь {username} сразу выйдет из системы. Вы получите новую ссылку, чтобы открыть её на дисплее.",
  "settings.kioskDialogs.rotate.title":
    "Обновить токен пользователя {username}?",
  "settings.mcp.access": "Доступ",
  "settings.mcp.access.hint":
    "Передавайте ключ с областью MCP (ключи API для приложений) или персональный токен (персональные токены API) в заголовке Bearer. Ничего другого не принимается, даже в адресе.",
  "settings.mcp.address": "Адрес",
  "settings.mcp.address.hint": "Передайте этот адрес MCP-клиенту ассистента",
  "settings.mcp.claudeCode": "Claude Code: добавьте из терминала",
  "settings.mcp.claudeConfig": "Claude Code: запись mcpServers (.mcp.json)",
  "settings.mcp.description":
    "Позволяет ИИ-ассистенту читать очередь, историю и причины, по которым задание ждёт или завершилось ошибкой. Только чтение: ничего здесь не может изменить очередь, а секреты удаляются из каждого ответа.",
  "settings.mcp.desktop":
    "Файл конфигурации Claude Desktop запускает локальные программы и не имеет поля для заголовка, поэтому подключайте его через программу, которая пересылает запросы на этот адрес. Замените YOUR_KEY_OR_TOKEN на ключ или токен.",
  "settings.mcp.enable": "Включить MCP-сервер",
  "settings.mcp.enable.hint":
    "По умолчанию выключено. Пока выключено, адрес отвечает 404.",
  "settings.mcp.generic": "Любой клиент: адрес и заголовок",
  "settings.mcp.loadFailed": "Не удалось загрузить настройки MCP-сервера",
  "settings.mcp.off": "MCP-сервер выключен",
  "settings.mcp.on": "MCP-сервер включён",
  "settings.mcp.saveFailed": "Не удалось сохранить настройки MCP-сервера",
  "settings.mcp.title": "MCP-сервер",
  "settings.mcp.tools": "Инструменты: {tools}",
  "settings.qbit.address": "Адрес",
  "settings.qbit.address.hint":
    "Добавьте Gonzo как клиент загрузки qBittorrent в приложении с этими значениями",
  "settings.qbit.credentials": "Вход",
  "settings.qbit.enable": "Включить API, совместимый с qBittorrent",
  "settings.qbit.enable.hint":
    "По умолчанию включено. Пока выключено, API отвечает 404.",
  "settings.qbit.host": "Хост",
  "settings.qbit.keys":
    "Имя пользователя: любое. Пароль: ключ API (основной или для приложения; его область определяет, что приложению разрешено).",
  "settings.qbit.loadFailed": "Не удалось загрузить настройки API qBittorrent",
  "settings.qbit.off": "API, совместимый с qBittorrent, выключен",
  "settings.qbit.on": "API, совместимый с qBittorrent, включён",
  "settings.qbit.port": "Порт",
  "settings.qbit.saveFailed": "Не удалось сохранить настройки API qBittorrent",
  "settings.qbit.urlBase": "Базовый путь URL",
  "settings.qbit.urlBase.empty": "(пусто)",
  "settings.metricsSection.description":
    "Формат Prometheus по адресу /metrics для Grafana или любого сборщика",
  "settings.metricsSection.expose": "Открыть /metrics",
  "settings.metricsSection.expose.hint":
    "Нужен ключ метрик, либо без ключа из доверенной сети",
  "settings.metricsSection.getDashboard": "Получить JSON панели",
  "settings.metricsSection.grafana": "Панель Grafana",
  "settings.metricsSection.grafana.aria": "Адрес Grafana",
  "settings.metricsSection.grafana.hint": "Ссылка показывается в диагностике",
  "settings.metricsSection.grafanaCleared": "Адрес Grafana очищен",
  "settings.metricsSection.grafanaSaved": "Адрес Grafana сохранён",
  "settings.metricsSection.loadFailed": "Не удалось загрузить настройки метрик",
  "settings.metricsSection.off": "/metrics выключен",
  "settings.metricsSection.on": "/metrics включён",
  "settings.metricsSection.saveFailed": "Не удалось сохранить настройки метрик",
  "settings.metricsSection.title": "Метрики",
  "settings.metricsSection.trusted": "Доверенная сеть",
  "settings.metricsSection.trusted.aria": "Доверенной сети ключ не нужен",
  "settings.metricsSection.trusted.hint":
    "Локальные адреса читают /metrics без ключа. За прокси сначала укажите его как доверенный прокси",
  "settings.model.noLimit": "Без лимита",
  "settings.model.pp.downloadOnly": "Только загрузка",
  "settings.model.pp.repairExtract": "Восстановление и распаковка",
  "settings.model.pp.repairExtractDelete":
    "Восстановление, распаковка, удаление архивов",
  "settings.model.pp.repairOnly": "Только восстановление",
  "settings.model.ppShort.downloadOnly": "Только загрузка",
  "settings.model.ppShort.repairExtract": "Восстановление, распаковка",
  "settings.model.ppShort.repairExtractDelete":
    "Восстановление, распаковка, удаление",
  "settings.model.ppShort.repairOnly": "Только восстановление",
  "settings.model.priority.force": "Принудительный",
  "settings.model.priority.high": "Высокий",
  "settings.model.priority.low": "Низкий",
  "settings.model.priority.normal": "Обычный",
  "settings.networkPane.listen": "Адрес прослушивания",
  "settings.networkPane.listen.hint":
    "Задаётся через GONZO_LISTEN; для изменения нужен перезапуск",
  "settings.networkPane.news.description":
    "Прокси SOCKS5 для соединений с серверами новостей. У сервера может быть собственный прокси в его настройках, он приоритетнее этого. TLS остаётся сквозным: сертификат сервера проверяется по имени сервера новостей",
  "settings.networkPane.news.footerNote":
    "Серверы сразу переподключатся через него",
  "settings.networkPane.news.hint":
    "socks5://, с user:password@, если требуется вход. Пароль здесь скрыт: это прячет его от глаз, но не является шифрованием. Оставьте пустым, чтобы не использовать",
  "settings.networkPane.news.removed": "Прокси серверов новостей удалён",
  "settings.networkPane.news.save": "Сохранить прокси серверов новостей",
  "settings.networkPane.news.saved": "Прокси серверов новостей сохранён",
  "settings.networkPane.news.title": "Прокси серверов новостей",
  "settings.networkPane.proxyAddress": "Адрес прокси",
  "settings.networkPane.publicUrl": "Публичный URL",
  "settings.networkPane.publicUrl.hint":
    "Адрес, по которому пользователи открывают Gonzo. Нужен для ключей доступа за обратным прокси. Применяется после перезапуска",
  "settings.networkPane.publicUrl.locked":
    "Задаётся через GONZO_PUBLIC_URL или файл конфигурации; меняйте его там",
  "settings.networkPane.restartBody":
    "Доверенные прокси и публичный URL читаются при запуске Gonzo. Сохранённые значения отличаются от используемых.",
  "settings.verifyTls.title": "Проверка сертификатов",
  "settings.verifyTls.description":
    "Каждый вызов проверяет сертификат сервера. Отключайте это только для цели с самоподписанным сертификатом, которому вы доверяете; вызов остаётся зашифрованным, но принимается любой сертификат.",
  "settings.verifyTls.class.indexers": "Индексаторы",
  "settings.verifyTls.class.webhooks": "Вебхуки",
  "settings.verifyTls.class.remote": "Удалённые источники",
  "settings.verifyTls.hint.indexers":
    "Поиск и загрузки с ваших индексаторов и Prowlarr. Затрагивается только собственный адрес индексатора.",
  "settings.verifyTls.hint.webhooks":
    "Вызовы ваших вебхуков уведомлений. Затрагивается только собственный адрес вебхука.",
  "settings.verifyTls.hint.remote":
    "Удалённые источники по FTPS, WebDAV и S3. Сертификат, закреплённый за источником, по-прежнему должен совпадать.",
  "settings.verifyTls.confirm": "Я понимаю риск",
  "settings.verifyTls.confirm.hint":
    "Вызовы для {classes} будут принимать любой сертификат, поэтому кто-то на пути сможет прочитать или изменить их и увидеть передаваемые ключи.",
  "settings.verifyTls.save": "Сохранить проверку сертификатов",
  "settings.verifyTls.saved": "Проверка сертификатов сохранена",
  "settings.verifyTls.footerNote":
    "Сервисы debrid, проверка обновлений, установка плагинов и места назначения резервных копий всегда проверяют сертификаты. Каждое изменение записывается в журнал активности.",
  "settings.verifyTls.warning.title": "Проверка сертификатов отключена",
  "settings.verifyTls.warning.body":
    "Сертификаты не проверяются для {classes}. {count, plural, other {Эти вызовы принимают любой сертификат, пока вы снова не включите проверку.}}",
  "settings.networkPane.restartTitle":
    "Перезапустите Gonzo, чтобы применить эти настройки",
  "settings.networkPane.reverse.description":
    "Что Gonzo считает верным о прокси перед ним",
  "settings.networkPane.reverse.footerNote":
    "Применяется после перезапуска Gonzo",
  "settings.networkPane.reverse.save": "Сохранить настройки обратного прокси",
  "settings.networkPane.reverse.saved": "Настройки обратного прокси сохранены",
  "settings.networkPane.reverse.title": "Обратный прокси",
  "settings.networkPane.trusted": "Доверенные прокси",
  "settings.networkPane.trusted.hint":
    "Адреса или диапазоны CIDR, по одному в строке, чьим заголовкам X-Forwarded-For и X-Forwarded-Proto доверяют. Применяется после перезапуска",
  "settings.networkPane.trusted.locked":
    "Задаются через GONZO_TRUSTED_PROXIES или файл конфигурации; меняйте их там",
  "settings.networkPane.web.description":
    "Прокси для загрузки ссылок, вебхуков и проверки обновлений. К серверам Usenet через него не подключаются, см. прокси серверов новостей ниже",
  "settings.networkPane.web.footerNote": "Применяется сразу",
  "settings.networkPane.web.hint":
    "http://, https:// или socks5://, с user:password@, если требуется вход. Оставьте пустым, чтобы не использовать",
  "settings.networkPane.web.removed": "Прокси веб-запросов удалён",
  "settings.networkPane.web.save": "Сохранить прокси веб-запросов",
  "settings.networkPane.web.saved": "Прокси веб-запросов сохранён",
  "settings.networkPane.web.title": "Прокси веб-запросов",
  "settings.networkPane.what": "сетевые настройки",
  "settings.notifLog.event.backupUploadFailed": "Сбой выгрузки резервной копии",
  "settings.notifLog.event.diskLow": "Мало места на диске",
  "settings.notifLog.event.jobAdded": "Задание добавлено",
  "settings.notifLog.event.jobCompleted": "Задание завершено",
  "settings.notifLog.event.jobFailed": "Задание не удалось",
  "settings.notifLog.event.jobNotImported": "Результат не импортирован",
  "settings.notifLog.event.jobHeld": "Задание удержано",
  "settings.notifLog.event.queueFinished": "Очередь завершена",
  "settings.notifLog.event.queuePaused": "Очередь приостановлена",
  "settings.notifLog.event.queueResumed": "Очередь возобновлена",
  "settings.notifLog.event.quotaLow": "Квота сервера",
  "settings.notifLog.event.serverDown": "Сервер недоступен",
  "settings.notifLog.event.test": "Тест",
  "settings.notifLog.event.updateAvailable": "Доступно обновление",
  "settings.notifLog.method.email": "Эл. почта",
  "settings.notifLog.method.push": "Web Push",
  "settings.notifLog.result.failed": "Сбой",
  "settings.notifLog.result.ok": "Отправлено",
  "settings.notifLog.result.retrying": "Повтор",
  "settings.notifLog.result.skipped": "Пропущено",
  "settings.notificationLog.allChannels": "Все каналы",
  "settings.notificationLog.allEvents": "Все события",
  "settings.notificationLog.allResults": "Все результаты",
  "settings.notificationLog.attempt": "попытка {n}",
  "settings.notificationLog.channel": "Канал",
  "settings.notificationLog.days":
    "{count, plural, one {# день} few {# дня} many {# дней} other {# дня}}",
  "settings.notificationLog.description":
    "Каждое сработавшее событие и каждая попытка его доставки, сначала новые",
  "settings.notificationLog.empty":
    "Пока ничего не сработало. События появятся здесь по мере возникновения.",
  "settings.notificationLog.event": "Событие",
  "settings.notificationLog.footerNote":
    "Секреты и токены в адресах вебхуков никогда не сохраняются. Старые записи удаляются по истечении срока хранения.",
  "settings.notificationLog.keepFor": "Хранить",
  "settings.notificationLog.loadMore": "Загрузить ещё",
  "settings.notificationLog.noChannel":
    "Ни один канал не подписан на это событие.",
  "settings.notificationLog.noMatch":
    "Ни одно событие не подходит под эти фильтры.",
  "settings.notificationLog.queuedAgain":
    "Поставлено в очередь на повторную отправку.",
  "settings.notificationLog.resend": "Отправить снова",
  "settings.notificationLog.resend.aria": "Отправить снова: {name}",
  "settings.notificationLog.resend.theDestination": "получатель",
  "settings.notificationLog.result": "Результат",
  "settings.notificationLog.skipped": "Пропущено: {reason}",
  "settings.notificationLog.title": "Журнал уведомлений",
  "settings.notificationsSection.accessToken": "Токен доступа (необязательно)",
  "settings.notificationsSection.addChannel": "Добавить канал",
  "settings.notificationsSection.appriseUrl": "URL Apprise API",
  "settings.notificationsSection.configure": "Настроить",
  "settings.notificationsSection.configure.aria": "Настроить {name}",
  "settings.notificationsSection.description":
    "Куда Gonzo сообщает об ошибках, нехватке места на диске и недоступности серверов",
  "settings.notificationsSection.documentation": "Документация {type}",
  "settings.notificationsSection.editor.addTitle": "Добавить канал {type}",
  "settings.notificationsSection.editor.description":
    "Уведомления отправляет сам Gonzo. Секреты сохраняются, но больше не показываются.",
  "settings.notificationsSection.editor.editTitle": "Изменить канал {type}",
  "settings.notificationsSection.editor.saveFailed":
    "Не удалось сохранить канал",
  "settings.notificationsSection.empty":
    "Каналов пока нет. Добавьте один, чтобы получать сообщения об ошибках, нехватке места и недоступности серверов.",
  "settings.notificationsSection.enabled.aria": "{name}: включено",
  "settings.notificationsSection.failed": "Сбой {time}",
  "settings.notificationsSection.footerNote":
    "Доставка повторяется несколько раз; сбой отображается в журнале активности.",
  "settings.notificationsSection.from": "От",
  "settings.notificationsSection.optional": "{label} (необязательно)",
  "settings.notificationsSection.password": "Пароль",
  "settings.notificationsSection.port": "Порт",
  "settings.notificationsSection.security": "Защита",
  "settings.notificationsSection.security.none": "Нет (пароль не отправляется)",
  "settings.notificationsSection.sendFor": "Отправлять для",
  "settings.notificationsSection.sent": "Отправлено {time}",
  "settings.notificationsSection.serverUrl": "URL сервера",
  "settings.notificationsSection.signingSecret": "Секрет подписи (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "Хост SMTP",
  "settings.notificationsSection.stored":
    "Сохранено. Введите новое значение, чтобы заменить.",
  "settings.notificationsSection.tag": "Тег (необязательно)",
  "settings.notificationsSection.test.aria": "Отправить тест через {name}",
  "settings.notificationsSection.testSent":
    "Тестовое уведомление отправлено через {name}.",
  "settings.notificationsSection.title": "Уведомления",
  "settings.notificationsSection.to": "Кому",
  "settings.notificationsSection.to.hint":
    "Несколько адресов разделяйте запятыми.",
  "settings.notificationsSection.topic": "Тема",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Сохранён. Введите новый URL, чтобы заменить.",
  "settings.notificationsSection.username": "Имя пользователя",
  "settings.postProcessSection.action.download": "Всё равно загрузить",
  "settings.postProcessSection.action.fail":
    "Завершить с ошибкой раньше и сообщить через API",
  "settings.postProcessSection.action.pause": "Приостановить и спросить меня",
  "settings.postProcessSection.check": "Проверять новые задания",
  "settings.postProcessSection.check.aria": "Проверка состояния",
  "settings.postProcessSection.check.hint":
    "Проверяет {percent} статей, не менее {min}, на каждом включённом сервере",
  "settings.postProcessSection.deobfuscate":
    "Переименовывать обфусцированные файлы",
  "settings.postProcessSection.deobfuscate.hint":
    "Возвращает файлам с хеш-подобными именами настоящее имя по заголовкам архива, теме NZB или типу файла и называет самый большой медиафайл по имени задания. Каждое переименование записывается в журнал задания",
  "settings.postProcessSection.directUnpack": "Прямая распаковка по умолчанию",
  "settings.postProcessSection.directUnpack.hint":
    "Распаковывать архивы, пока загружается остальное; большие задания завершаются раньше, но диск нагружается сильнее",
  "settings.postProcessSection.failEarly": "Порог раннего сбоя",
  "settings.postProcessSection.failEarly.hint":
    "Сразу сообщать о сбое через API",
  "settings.postProcessSection.hardlink":
    "Создавать жёсткие ссылки на готовые файлы во время загрузки",
  "settings.postProcessSection.hardlink.hint":
    "Файл, который полностью загружен и проверен (не архив и не файл восстановления), сразу связывается жёсткой ссылкой с папкой задания в папке завершённых. Итоговый результат сохраняет ссылки; если задание не удалось, они снова удаляются. Незавершённые и завершённые должны быть в одной файловой системе.",
  "settings.postProcessSection.hardlink.notPossible":
    "Сейчас невозможно: {reason}",
  "settings.postProcessSection.health.description":
    "Спрашивает у каждого сервера, есть ли выборка статей, прежде чем тратить трафик",
  "settings.postProcessSection.health.title":
    "Проверка состояния перед загрузкой",
  "settings.postProcessSection.healthNote":
    "Настройки проверки состояния находятся в разделе {link}.",
  "settings.postProcessSection.healthNote.link": "Хранилище и категории",
  "settings.postProcessSection.incomplete": "Если задание выглядит неполным",
  "settings.postProcessSection.incomplete.aria":
    "Действие при неполном задании",
  "settings.postProcessSection.incomplete.hint":
    "Ниже порога восстановимости даже с par2",
  "settings.postProcessSection.removeSamples": "Удалять файлы-образцы",
  "settings.postProcessSection.removeSamples.hint":
    "Удаляет файлы с именами sample или proof, которые намного меньше основного видео, и оставшиеся пустыми папки. Файлы, не относящиеся к заданию, не затрагиваются никогда",
  "settings.postProcessSection.sampleRateError":
    "Введите долю от 0,1% до 100%.",
  "settings.postProcessSection.sampleSize": "Размер выборки",
  "settings.postProcessSection.sampleSize.hint":
    "Доля статей задания, о которых нужно спросить",
  "settings.postProcessSection.saveHealth.aria": "Сохранить проверку состояния",
  "settings.postProcessSection.saveUnpacking.aria": "Сохранить распаковку",
  "settings.postProcessSection.saved": "Настройки постобработки сохранены",
  "settings.postProcessSection.skipExt": "Не трогать эти расширения",
  "settings.postProcessSection.skipExt.aria": "Расширения, которые не трогать",
  "settings.postProcessSection.skipExt.hint":
    "Файлы с этими расширениями никогда не переименовываются в имя задания, например .iso .avi",
  "settings.postProcessSection.threshold.aria": "Порог",
  "settings.postProcessSection.thresholdError": "Введите от 0% до 100%.",
  "settings.postProcessSection.unpacking.description":
    "Категории могут переопределять это в разделе «Хранилище и категории»",
  "settings.postProcessSection.unpacking.title": "Распаковка",
  "settings.postProcessSection.what": "настройки постобработки",
  "settings.push.blocked":
    "Уведомления для этого сайта заблокированы. Разрешите их в настройках сайта в браузере и повторите попытку.",
  "settings.push.needsBrowser": "Для Push нужен браузер.",
  "settings.push.needsHttps":
    "Для Push нужен HTTPS (или localhost). Откройте Gonzo по HTTPS, чтобы включить его.",
  "settings.push.unsupported": "Этот браузер не поддерживает Web Push.",
  "push.action.open": "Открыть",
  "push.action.remove": "Удалить из истории",
  "push.action.resume": "Продолжить",
  "push.action.retry": "Повторить",
  "push.result.remove": "{name} удалено из истории. Файлы сохранены.",
  "push.result.resume": "Загрузки возобновлены.",
  "push.result.resumeJob": "{name} возобновлено.",
  "push.result.retry": "{name} снова поставлено в очередь.",
  "push.result.unreachable":
    "Не удалось связаться с Gonzo. Откройте приложение и повторите попытку.",
  "settings.quotaAlerts.alertAt": "Оповещать при",
  "settings.quotaAlerts.alertAt.hint":
    "Процент квоты сервера, через запятую (от 1 до 100, до шести)",
  "settings.quotaAlerts.description":
    "Сообщать, когда квота сервера заканчивается",
  "settings.quotaAlerts.enabled": "Оповещать по мере расходования квоты",
  "settings.quotaAlerts.enabled.aria": "Оповещения о квоте включены",
  "settings.quotaAlerts.enabled.hint":
    "Выключите, чтобы отключить все оповещения о квоте; проценты сохраняются",
  "settings.quotaAlerts.footerNote":
    "Каждое оповещение отправляется один раз за период квоты. Каналы сами выбирают, получать ли его, через событие «Квота сервера».",
  "settings.quotaAlerts.off": "Оповещения о квоте выключены.",
  "settings.quotaAlerts.on": "Оповещения о квоте включены.",
  "settings.quotaAlerts.percentages.aria": "Проценты оповещений",
  "settings.quotaAlerts.percentages.error":
    "Введите целые проценты от 1 до 100",
  "settings.quotaAlerts.saved": "Проценты оповещений о квоте сохранены.",
  "settings.quotaAlerts.title": "Оповещения о квоте",
  "settings.resetSection.clearFailed": "Не удалось очистить историю",
  "settings.resetSection.clearHistory": "Очистить историю",
  "settings.resetSection.clearHistory.hint":
    "Удаляет из истории все завершённые задания; загруженные файлы остаются на диске",
  "settings.resetSection.clearHistory.hintCount":
    "Удаляет {count, plural, one {# запись} few {# записи} many {# записей} other {# записи}}; файлы остаются на диске",
  "settings.resetSection.clearModal.all":
    "Все завершённые задания будут удалены из истории.",
  "settings.resetSection.clearModal.count":
    "Удаляет из истории {count, plural, one {# запись} few {# записи} many {# записей} other {# записи}}.",
  "settings.resetSection.clearModal.files":
    "Файлы в папке завершённых не затрагиваются.",
  "settings.resetSection.clearModal.title": "Очистить всю историю?",
  "settings.resetSection.description": "Это нельзя отменить",
  "settings.resetSection.forgetModal.body":
    "Это очистит графики статистики, обнулит счётчики каждого сервера и заставит настройщик соединений учиться с нуля. Задания, история, использование квоты и ручные лимиты соединений сохранятся. Отменить это нельзя.",
  "settings.resetSection.forgetModal.title": "Забыть статистику серверов?",
  "settings.resetSection.forgetStats": "Забыть статистику серверов",
  "settings.resetSection.forgetStats.hint":
    "Сбрасывает счётчики и обучение настройщика",
  "settings.resetSection.removed":
    "Из истории {count, plural, one {удалена} few {удалены} many {удалено} other {удалено}} {n} {count, plural, one {запись} few {записи} many {записей} other {записи}}",
  "settings.resetSection.removed.body": "Файлы на диске не тронуты.",
  "settings.resetSection.resetStats": "Сбросить статистику",
  "settings.resetSection.statsFailed": "Не удалось сбросить статистику",
  "settings.resetSection.statsReset": "Статистика серверов сброшена",
  "settings.resetSection.statsReset.body":
    "Сводки, счётчики серверов и обучение настройщика очищены.",
  "settings.resetSection.title": "Сброс",
  "settings.rss.action.accept": "Принять",
  "settings.rss.action.accept.hint":
    "Добавить элемент при совпадении и остановиться",
  "settings.rss.action.reject": "Отклонить",
  "settings.rss.action.reject.hint":
    "Пропустить элемент при совпадении и остановиться",
  "settings.rss.action.require": "Требовать",
  "settings.rss.action.require.hint":
    "Пропустить элемент, если нет совпадения; если есть, перейти к следующему правилу",
  "settings.rss.decision.accept": "Принять · правило {rule}",
  "settings.rss.decision.ignored": "Игнорируется",
  "settings.rss.decision.reject": "Отклонить",
  "settings.rss.decision.rejectRule": "Отклонить · правило {rule}",
  "settings.rss.interval.days": "{n} д",
  "settings.rss.interval.hours": "{n} ч",
  "settings.rss.interval.minutes": "{n} мин",
  "settings.rss.priority.category": "Приоритет категории",
  "settings.rss.priority.force": "Принудительный",
  "settings.rss.priority.high": "Высокий",
  "settings.rss.priority.low": "Низкий",
  "settings.rss.priority.normal": "Обычный",
  "settings.rss.sets.category": "категория {value}",
  "settings.rss.sets.paused": "добавлено приостановленным",
  "settings.rss.sets.priority": "приоритет: {priority}",
  "settings.rss.tests.atLeast": "не менее {size}",
  "settings.rss.tests.atMost": "не более {size}",
  "settings.rss.tests.category": "категория {value}",
  "settings.rss.tests.everyItem": "каждый элемент",
  "settings.rss.tests.maxAge": "младше {hours} ч",
  "settings.rss.tests.sizeRange": "от {min} до {max}",
  "settings.rss.tests.title": "заголовок {value}",
  "settings.rssFeedEditor.addTitle": "Добавить ленту",
  "settings.rssFeedEditor.added": "Лента добавлена",
  "settings.rssFeedEditor.added.body":
    "Она будет прочитана через мгновение. То, что в ней есть сейчас, отмечается как просмотренное, поэтому ничего не добавится, пока вы не создадите правила и не появится новый элемент.",
  "settings.rssFeedEditor.address": "Адрес",
  "settings.rssFeedEditor.address.hint":
    "Показан без ключа. Оставьте как есть, чтобы сохранить прежний адрес, или вставьте новый",
  "settings.rssFeedEditor.address.hintNew":
    "Ключ в нём хранится как секрет и показывается скрытым",
  "settings.rssFeedEditor.address.hintRevealed":
    "Показан с ключом. При сохранении остаётся без изменений",
  "settings.rssFeedEditor.answers":
    "Лента отвечает: {count, plural, one {# элемент} few {# элемента} many {# элементов} other {# элемента}}.",
  "settings.rssFeedEditor.backlog": "Взять накопившееся при первой загрузке",
  "settings.rssFeedEditor.backlog.hint":
    "Выключено: при первой загрузке всё, что есть в ленте, лишь отмечается как просмотренное. Включено: эти элементы проверяются по правилам как новые, до 100 за загрузку.",
  "settings.rssFeedEditor.torrent": "Принимать торренты",
  "settings.rssFeedEditor.torrent.hint":
    "По умолчанию выключено. Включите для ленты с торрентами (лента Torznab или любая лента со ссылками magnet или файлами .torrent): элемент, принятый правилом, запускает загрузку торрента, которая подключается к раздаче. Лента без этой настройки никогда не запускает торрент.",
  "settings.rssFeedEditor.category": "Категория",
  "settings.rssFeedEditor.category.hint": "Правило может задать другую",
  "settings.rssFeedEditor.category.none":
    "Нет, пусть решает сопоставление категорий",
  "settings.rssFeedEditor.check": "Проверить ленту",
  "settings.rssFeedEditor.checkEvery": "Проверять каждые",
  "settings.rssFeedEditor.deleteConfirm": "Удалить ленту и её правила",
  "settings.rssFeedEditor.deleted": "{name} удалена",
  "settings.rssFeedEditor.editTitle": "Изменить ленту · {name}",
  "settings.rssFeedEditor.name.placeholder": "Индексатор, ТВ",
  "settings.rssFeedEditor.priority": "Приоритет",
  "settings.rssFeedEditor.revealFailed": "Не удалось показать адрес",
  "settings.rssFeedEditor.saveFailed": "Не удалось сохранить ленту",
  "settings.rssFeedEditor.saved": "Лента сохранена",
  "settings.rssFeedEditor.showKey": "Показать ключ",
  "settings.rssHistory.caption": "Элементы, взятые из лент",
  "settings.rssHistory.col.feed": "Лента",
  "settings.rssHistory.col.item": "Элемент",
  "settings.rssHistory.col.rule": "Правило",
  "settings.rssHistory.col.when": "Когда",
  "settings.rssHistory.couldNotAdd": "Не удалось добавить",
  "settings.rssHistory.empty": "Из лент пока ничего не добавлено.",
  "settings.rssHistory.notAdded": "Не добавлено",
  "settings.rssHistory.sub":
    "Каждый добавленный из ленты элемент запоминается, поэтому он никогда не добавляется дважды, даже если лента снова его перечисляет.",
  "settings.rssHistory.title": "Взятые элементы",
  "settings.rssHistory.what": "взятые элементы",
  "settings.rssPane.addFeed": "Добавить ленту",
  "settings.rssPane.added": "Добавлено: {n}",
  "settings.rssPane.changeFailed": "Не удалось изменить {name}",
  "settings.rssPane.col.actions": "Действия",
  "settings.rssPane.col.every": "Каждые",
  "settings.rssPane.col.feed": "Лента",
  "settings.rssPane.col.lastFetch": "Последняя загрузка",
  "settings.rssPane.col.on": "Вкл.",
  "settings.rssPane.col.rules": "Правила",
  "settings.rssPane.couldNotBeRead": "не удалось прочитать",
  "settings.rssPane.edit.aria": "Изменить {name}",
  "settings.rssPane.empty":
    "Лент пока нет. Добавьте RSS-адрес индексатора, затем задайте правила, что брать.",
  "settings.rssPane.enable.aria": "Включить {name}",
  "settings.rssPane.fetchAll": "Загрузить все сейчас",
  "settings.rssPane.fetchFailed": "Не удалось загрузить {name}",
  "settings.rssPane.fetchNow.aria": "Загрузить {name} сейчас",
  "settings.rssPane.fetchStartFailed": "Не удалось начать загрузку",
  "settings.rssPane.fetchingAll": "Загрузка всех лент",
  "settings.rssPane.fetchingAll.body":
    "Результаты появятся в списке через мгновение.",
  "settings.rssPane.noRules": "Нет",
  "settings.rssPane.notFetched": "Ещё не загружалась",
  "settings.rssPane.read": "{name}: прочитано",
  "settings.rssPane.readResult":
    "{items, plural, one {# элемент} few {# элемента} many {# элементов} other {# элемента}}, добавлено: {taken}.",
  "settings.rssPane.seeded":
    "{count, plural, one {# элемент отмечен} few {# элемента отмечено} many {# элементов отмечено} other {# элемента отмечено}} как просмотренные. Всё новое с этого момента проверяется по правилам.",
  "settings.rssPane.status.items":
    "{count, plural, one {# элемент} few {# элемента} many {# элементов} other {# элемента}} · {time}",
  "settings.rssPane.statusError": "Ошибка",
  "settings.rssPane.sub":
    "Gonzo читает каждую ленту с её интервалом и добавляет элементы, которые принимают её правила. Элемент, который не принимает ни одно правило «Принять», игнорируется, поэтому лента без правил ничего не добавляет. Первая загрузка ленты отмечает всё, что в ней есть, как просмотренное.",
  "settings.rssPane.title": "RSS-ленты",
  "settings.rssPane.unavailable": "RSS-ленты недоступны",
  "settings.rssPane.unreadable": "Не удалось прочитать {name}",
  "settings.rssPane.what": "RSS-ленты",
  "settings.rssPreview.caption": "Элементы в ленте",
  "settings.rssPreview.col.age": "Возраст",
  "settings.rssPreview.col.decidedBy": "Решает",
  "settings.rssPreview.col.fetchNow": "Загрузка сейчас",
  "settings.rssPreview.col.item": "Элемент",
  "settings.rssPreview.col.size": "Размер",
  "settings.rssPreview.empty":
    "Запустите предпросмотр, чтобы увидеть элементы ленты в свете сохранённых правил.",
  "settings.rssPreview.ignored": " · Игнорируется: {count}",
  "settings.rssPreview.notAdded": "Не добавлено",
  "settings.rssPreview.remembered.failed": "Не удалось добавить",
  "settings.rssPreview.remembered.seen": "Просмотрено до запуска правил",
  "settings.rssPreview.remembered.taken": "Уже добавлено",
  "settings.rssPreview.rule": "Правило {n}: {count}",
  "settings.rssPreview.run": "Запустить предпросмотр",
  "settings.rssPreview.runAgain": "Запустить снова",
  "settings.rssPreview.sub":
    "Читает ленту сейчас и показывает, что каждое правило сделало бы с каждым элементом. Ничего не добавляется.",
  "settings.rssPreview.summary":
    "{total, plural, one {# элемент} few {# элемента} many {# элементов} other {# элемента}}, будет добавлено: {would}. ",
  "settings.rssPreview.title": "Предпросмотр",
  "settings.rssPreview.wouldAdd": "Будет добавлено",
  "settings.rssRules.accepted":
    "Что получает принятый элемент вместо собственных настроек ленты. Оставьте поле нетронутым, чтобы сохранить их.",
  "settings.rssRules.action": "Действие",
  "settings.rssRules.addPaused": "Добавлять задание приостановленным",
  "settings.rssRules.addRule": "Добавить правило",
  "settings.rssRules.addTitle": "Добавить правило в {name}",
  "settings.rssRules.added": "Правило добавлено",
  "settings.rssRules.caption": "Правила ленты {name}",
  "settings.rssRules.category": "Категория",
  "settings.rssRules.category.feed": "Категория ленты",
  "settings.rssRules.categoryMatches": "Категория соответствует",
  "settings.rssRules.categoryMatches.hint":
    "Собственная категория ленты, например TV > HD. Тот же синтаксис",
  "settings.rssRules.col.action": "Действие",
  "settings.rssRules.col.actions": "Действия",
  "settings.rssRules.col.drag": "Перетащить",
  "settings.rssRules.col.gets": "Получает",
  "settings.rssRules.col.matches": "Когда элемент соответствует",
  "settings.rssRules.default": "Любой элемент, не принятый правилами «Принять»",
  "settings.rssRules.defaultNoRules":
    "Любой элемент, не принятый правилами «Принять». В этой ленте нет правил, поэтому она ничего не добавляет",
  "settings.rssRules.delete": "Удалить правило {n}",
  "settings.rssRules.deleteFailed": "Не удалось удалить правило",
  "settings.rssRules.deleted": "Правило {n} удалено",
  "settings.rssRules.editTitle": "Изменить правило",
  "settings.rssRules.hoursError": "Введите целое число часов.",
  "settings.rssRules.ignore": "Игнорировать",
  "settings.rssRules.largest": "Наибольший размер",
  "settings.rssRules.moveDown": "Переместить правило {n} вниз",
  "settings.rssRules.moveUp": "Переместить правило {n} вверх",
  "settings.rssRules.name": "Название (необязательно)",
  "settings.rssRules.name.placeholder": "Серии 1080p",
  "settings.rssRules.oldest": "Самый старый, в часах",
  "settings.rssRules.oldest.hint": "Элемент без даты в ленте не проходит",
  "settings.rssRules.priority": "Приоритет",
  "settings.rssRules.priority.feed": "Приоритет ленты",
  "settings.rssRules.reorderFailed": "Не удалось изменить порядок правил",
  "settings.rssRules.saveFailed": "Не удалось сохранить правило",
  "settings.rssRules.saveRule": "Сохранить правило",
  "settings.rssRules.saved": "Правило сохранено",
  "settings.rssRules.sizeError": "Введите размер, например 500 MB или 2 GB.",
  "settings.rssRules.smallest": "Наименьший размер",
  "settings.rssRules.smallest.hint":
    "Элемент без размера в ленте не проходит проверку размера",
  "settings.rssRules.sub":
    "Правила выполняются сверху вниз. Решает первое подходящее правило «Принять» или «Отклонить». Правило «Требовать» пропускает элемент, если нет совпадения, иначе переходит к следующему правилу. Элемент, который не принимает ни одно правило «Принять», игнорируется. Перетащите, чтобы изменить порядок.",
  "settings.rssRules.syntax":
    "Шаблон (* любой текст, ? один символ), совпадающий со всем значением, либо re: и регулярное выражение, совпадающее с его частью. Регистр не учитывается",
  "settings.rssRules.title": "Правила · {name}",
  "settings.rssRules.titleMatches": "Заголовок соответствует",
  "settings.rssRules.what": "правила",
  "settings.settings.backUpNow": "Создать копию сейчас",
  "settings.settings.backupFailed": "Не удалось создать резервную копию",
  "settings.settings.backupMade": "Резервная копия создана",
  "settings.settings.backupMade.body":
    "{name} есть в списке в разделе «Резервные копии и импорт».",
  "settings.settings.eyebrow": "Конфигурация",
  "settings.settings.importIni": "Импорт sabnzbd.ini",
  "settings.settings.notBuilt": "Этот раздел ещё не готов.",
  "settings.settings.sub":
    "Изменения применяются при сохранении; каждый раздел показывает, на что он влияет",
  "settings.settings.title": "Настройки",
  "settings.notifLog.event.debridPremium": "Премиум debrid заканчивается",
  "settings.notifLog.event.seedingGoal": "Цель раздачи достигнута",
  "settings.notifLog.event.killSwitch": "Аварийный выключатель торрентов",
  "settings.notifLog.event.sourceDown": "Источник не работает или восстановлен",
} satisfies Record<keyof typeof settingsB, string>;
