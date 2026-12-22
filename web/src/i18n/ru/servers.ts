import type { servers } from "../en/servers.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruServers = {
  "servers.page.eyebrow": "Источники",
  "servers.page.title": "Серверы",
  "servers.page.sub":
    "{servers, plural, one {# сервер} few {# сервера} many {# серверов} other {# сервера}} · допустимо соединений: {conns} · тюнер {tuner, select, on {включён} other {выключен}} · отсутствующие статьи повторно запрашиваются на резервных серверах по приоритету",
  "servers.page.import": "Импорт из SABnzbd",
  "servers.page.testAll": "Проверить все",
  "servers.page.add": "Добавить сервер",
  "servers.page.loading": "Загрузка серверов",
  "servers.page.empty.title": "Серверов пока нет",
  "servers.page.empty.description":
    "Добавьте своего провайдера Usenet, чтобы начать загрузку.",
  "servers.page.error.delete": "Не удалось удалить {name}: {error}",
  "servers.page.error.deleteAccount":
    "Не удалось удалить учётную запись {name}: {error}",
  "servers.page.error.change": "Не удалось изменить {name}: {error}",
  "servers.page.delete.server.title": "Удалить этот сервер?",
  "servers.page.delete.server.confirm": "Удалить сервер",
  "servers.page.delete.server.body":
    "будет удалён. Уже загруженные задания это не затронет.",
  "servers.page.delete.account.title": "Удалить эту учётную запись?",
  "servers.page.delete.account.confirm": "Удалить учётную запись",
  "servers.page.delete.account.bodyBefore": "Учётная запись",
  "servers.page.delete.account.bodyAfter":
    "будет удалена. Её серверы останутся, и у каждого будет свой лимит соединений.",
  "servers.serverCard.primary": "Основной",
  "servers.serverCard.fallback": "Резервный",
  "servers.serverCard.noTls": "Без TLS",
  "servers.serverCard.priority": "Приоритет {n}",
  "servers.serverCard.required": "Обязательный",
  "servers.serverCard.optional": "Необязательный",
  "servers.serverCard.group": "Группа {name}",
  "servers.serverCard.skipped": "Пропущен",
  "servers.serverCard.down": "Недоступен",
  "servers.replies.title": "Ответы сервера",
  "servers.replies.line": "Ошибки: {top} ×{count} за последний час",
  "servers.replies.lineMore":
    "Ошибки: {top} ×{count} за последний час и ещё {more, plural, one {# другой ответ} few {# других ответа} many {# других ответов} other {# другого ответа}}",
  "servers.replies.details": "Подробности",
  "servers.replies.hide": "Скрыть",
  "servers.replies.col.reply": "Ответ",
  "servers.replies.col.what": "Что это значит",
  "servers.replies.col.hour": "За час",
  "servers.replies.col.total": "С запуска",
  "servers.replies.col.last": "Последний раз",
  "servers.replies.erroring": "Ошибки",
  "servers.replies.kind.not_found": "не найдено",
  "servers.replies.kind.removed": "удалено",
  "servers.replies.kind.error": "ошибка",
  "servers.replies.kind.connection": "соединение",
  "servers.replies.explain.400":
    "Сервер завершает работу или просит повторить позже (служба временно недоступна).",
  "servers.replies.explain.411":
    "На сервере нет статьи (нет такой группы новостей или статьи).",
  "servers.replies.explain.423":
    "На сервере нет статьи (нет статьи с таким номером).",
  "servers.replies.explain.430":
    "На сервере нет статьи: срок её хранения истёк или она никогда не поступала.",
  "servers.replies.explain.451":
    "Удалено по юридическим причинам: провайдер снял статью (takedown). У другого провайдера она может сохраниться.",
  "servers.replies.explain.480":
    "Перед ответом сервер требует войти в систему.",
  "servers.replies.explain.481": "Сервер отклонил имя пользователя или пароль.",
  "servers.replies.explain.482":
    "Вход отклонён: учётная запись заблокирована или нарушена последовательность аутентификации.",
  "servers.replies.explain.502":
    "Сервер отклонил соединение или вход: слишком много соединений для учётной записи или она не допущена.",
  "servers.replies.explain.503":
    "Сервер сейчас не может обслуживать запросы (сбой программы или неподдерживаемая функция).",
  "servers.replies.explain.other":
    "Сервер ответил кодом, который gonzbd не знает; показан собственный текст сервера.",
  "servers.replies.explain.timeout": "Сервер не ответил вовремя (тайм-аут).",
  "servers.replies.explain.reset":
    "Соединение сброшено или разорвано сервером либо сетью.",
  "servers.replies.explain.refused":
    "Сервер отказал в соединении: проверьте хост и порт.",
  "servers.replies.explain.tls":
    "Не удалось установить защищённое соединение (TLS): проверьте сертификат и настройку TLS.",
  "servers.replies.explain.dns": "Не удалось определить адрес хоста.",
  "servers.replies.explain.eof": "Сервер закрыл соединение посреди ответа.",
  "servers.serverCard.healthy": "Исправен",
  "servers.serverCard.enable": "Включить {name}",
  "servers.serverCard.speed": "Скорость",
  "servers.serverCard.latency": "Задержка p95",
  "servers.serverCard.ms": "{n} мс",
  "servers.serverCard.missing": "Отсутствуют",
  "servers.serverCard.recovered": "Восстановлено",
  "servers.serverCard.articles": "{n} ст.",
  "servers.serverCard.today": "Сегодня",
  "servers.serverCard.connections": "Соединения",
  "servers.serverCard.connections.tuner": "Соединения · тюнер: {word}",
  "servers.serverCard.connections.fallback":
    "Соединения · только для отсутствующих статей",
  "servers.serverCard.quotaUsed": "Квота исчерпана.",
  "servers.serverCard.forecast":
    "{when} · осталось дней: {days} при {rate} в день",
  "servers.serverCard.forecast.renews": "Обновится до исчерпания",
  "servers.serverCard.forecast.runsOut": "Закончится {date}",
  "servers.serverCard.test.aria": "Проверить {name}",
  "servers.serverCard.edit.aria": "Изменить {name}",
  "servers.serverCard.tuningLog": "Журнал настройки",
  "servers.serverCard.tuningLog.aria": "Журнал настройки {name}",
  "servers.serverCard.more": "Ещё для {name}",
  "servers.serverCard.requiredNote":
    "Сервер обязательный: загрузки приостановлены, пока он не ответит.",
  "servers.model.cost.block": "Стоимость блока · {amount}",
  "servers.model.cost.blockFor": "Стоимость блока · {amount} за {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · использовано {used}",
  "servers.model.cost.monthly": "Стоимость в месяц · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB при полной квоте",
  "servers.model.tuner.starting": "запуск",
  "servers.model.tuner.probing": "проба",
  "servers.model.tuner.holding": "удержание",
  "servers.model.tuner.settled": "установлено",
  "servers.model.tuner.idle": "ожидание работы",
  "servers.model.tuner.pinned": "зафиксировано",
  "servers.model.tuner.at": "{word}: {n}",
  "servers.model.decision.start": "старт",
  "servers.model.decision.cap": "потолок",
  "servers.model.decision.pin": "фиксация",
  "servers.model.decision.auto": "авто",
  "servers.model.decision.grow": "рост",
  "servers.model.decision.shrink": "снижение",
  "servers.model.decision.hold": "удержание",
  "servers.model.down.retryNow": "Повтор прямо сейчас.",
  "servers.model.down.retryIn": "Следующая попытка через {time}.",
  "servers.model.down.failed": "Сбой соединения",
  "servers.model.down.askedNow": "Повторный запрос сейчас.",
  "servers.model.down.askedAt": "Повторный запрос в {at}, через {time}.",
  "servers.model.down.skipped":
    "Необязательный сервер, пропущен с {since} после {failures, plural, one {# сбоя} few {# сбоев} many {# сбоев} other {# сбоя}}. {when}",
  "servers.model.down.body":
    "Недоступен с {since} после {failures, plural, one {# сбоя} few {# сбоев} many {# сбоев} other {# сбоя}}. {retry} Проверьте имя пользователя и пароль или срок действия учётной записи.",
  "servers.model.quota.block": "Блочная квота · без сброса",
  "servers.model.quota": "Квота",
  "servers.model.quota.period":
    "{period, select, daily {Суточная квота} weekly {Недельная квота} other {Месячная квота}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Суточная квота} weekly {Недельная квота} other {Месячная квота}} · сброс {reset}",
  "servers.testAlert.dns": "Сервер не найден",
  "servers.testAlert.tcp": "Не удалось подключиться",
  "servers.testAlert.proxy": "Сбой прокси",
  "servers.testAlert.tls": "Сбой защищённого соединения",
  "servers.testAlert.auth": "Сбой аутентификации",
  "servers.testAlert.failed": "Проверка не удалась",
  "servers.testAlert.error": "Не удалось выполнить проверку",
  "servers.testAlert.testing": "Проверка соединения…",
  "servers.testAlert.connected": "Подключено",
  "servers.testAlert.connectedIn": "Подключено за {ms} мс",
  "servers.testAlert.pipelining.ok":
    "Pipelining: поддерживается (использованная глубина: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: не поддерживается (использованная глубина: {depth}).",
  "servers.endpoints.pipeline.ok": "Глубина pipelining {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining не поддерживается: глубина {depth} из {configured}. {reason}",
  "servers.testAlert.noRetention": "Сервер не сообщает срок хранения.",
  "servers.testAlert.retention":
    "Срок хранения: {days, plural, one {# день} few {# дня} many {# дней} other {# дня}}.",
  "servers.testAlert.used":
    "Использовано {family}{address}{asSet, select, yes {, как задано} other {}}",
  "servers.testAlert.familySet": "Семейство адресов задано: {family}",
  "servers.testAlert.proxyUsed": "Через прокси SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Без прокси",
  "servers.testAlert.certExpired": "сертификат истёк {date}",
  "servers.testAlert.certValid": "сертификат действителен до {date}",
  "servers.tunerCard.title": "Решения тюнера · {name}",
  "servers.tunerCard.sub":
    "Измеряется каждые {seconds} с с гистерезисом; переопределения фиксируют число",
  "servers.tunerCard.pinned.aria": "Зафиксированные соединения для {name}",
  "servers.tunerCard.set": "Задать",
  "servers.tunerCard.set.aria": "Зафиксировать для {name} столько соединений",
  "servers.tunerCard.mode.aria": "Режим настройки",
  "servers.tunerCard.mode.auto": "Авто",
  "servers.tunerCard.mode.pin": "Фикс.",
  "servers.tunerCard.error.range": "Введите целое число от 1 до {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Введите целое число от 1 до потолка",
  "servers.tunerCard.notRunning":
    "Для этого сервера адаптивная настройка не работает.",
  "servers.tunerCard.disabled":
    "Настройка приостановлена, пока этот сервер выключен.",
  "servers.tunerCard.none": "Решений тюнера пока нет.",
  "servers.tunerCard.table.aria": "Решения тюнера для {name}",
  "servers.tunerCard.col.time": "Время",
  "servers.tunerCard.col.connections": "Соединения",
  "servers.tunerCard.col.decision": "Решение",
  "servers.tunerCard.col.reason": "Причина",
  "servers.tunerCard.col.goodput": "Полезная скорость",
  "servers.tunerCard.fewer": "Показать меньше",
  "servers.tunerCard.older": "Показать более старые: {count}",
  "servers.accountsCard.title": "Общие учётные записи",
  "servers.accountsCard.sub":
    "Записи, использующие одну учётную запись провайдера, делят её лимит соединений",
  "servers.accountsCard.new": "Новая учётная запись",
  "servers.accountsCard.none":
    "Общих учётных записей нет. Чтобы две записи одной учётной записи провайдера делили один лимит, добавьте их в общую учётную запись.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "серверов пока нет",
  "servers.accountsCard.connections": "{used} / {max} соединений",
  "servers.accountsCard.edit": "Изменить учётную запись {name}",
  "servers.accountsCard.error.name": "Нужно указать имя учётной записи",
  "servers.accountsCard.error.max":
    "Для учётной записи нужен общий лимит соединений не менее 1",
  "servers.accountsCard.name": "Имя учётной записи",
  "servers.accountsCard.shared": "Общие соединения",
  "servers.accountsCard.shared.hint": "Для всех её записей вместе",
  "servers.accountsCard.members": "Серверы этой учётной записи",
  "servers.accountsCard.addFirst": "Сначала добавьте сервер.",
  "servers.accountsCard.save": "Сохранить учётную запись",
  "servers.form.error.host": "Нужно указать имя хоста",
  "servers.form.error.port": "Порт должен быть от 1 до 65535",
  "servers.form.error.maxConns": "Нужно хотя бы одно соединение",
  "servers.form.error.pipelineDepth":
    "Глубина pipelining должна быть не менее 1",
  "servers.form.error.priority": "Приоритет должен быть целым числом",
  "servers.form.error.retention": "Срок хранения не может быть отрицательным",
  "servers.form.error.providerGroup": "Имя группы — не более 64 символов",
  "servers.form.error.proxy":
    "Используйте адрес socks5://, например socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Нужно указать имя учётной записи",
  "servers.form.error.accountMax":
    "Для учётной записи нужен общий лимит соединений не менее 1",
  "servers.form.error.costNegative": "Стоимость не может быть отрицательной",
  "servers.form.error.currency":
    "Валюта должна быть трёхбуквенным кодом, например USD",
  "servers.form.error.quotaNegative": "Квота не может быть отрицательной",
  "servers.form.error.quotaPeriod":
    "Для квоты выберите суточную, недельную или месячную",
  "servers.form.error.weekday":
    "День недели должен быть от воскресенья до субботы",
  "servers.form.error.monthDay": "День месяца должен быть от 1 до 28",
  "servers.serverForm.error.save": "Не удалось сохранить сервер",
  "servers.serverForm.edit": "Изменить {name}",
  "servers.serverForm.description":
    "Сохраняется только после успешной проверки, если не выбрать «Всё равно сохранить»",
  "servers.serverForm.saveChanges": "Сохранить изменения",
  "servers.serverForm.saveServer": "Сохранить сервер",
  "servers.serverForm.saveAnyway": "Всё равно сохранить",
  "servers.serverForm.name": "Отображаемое имя",
  "servers.serverForm.host": "Хост",
  "servers.serverForm.port": "Порт",
  "servers.serverForm.tls": "TLS с проверкой сертификата",
  "servers.serverForm.username": "Имя пользователя",
  "servers.serverForm.password": "Пароль",
  "servers.serverForm.password.stored":
    "Пароль сохранён. Показать его снова нельзя. Введите новый, чтобы заменить; оставьте поле без изменений, чтобы сохранить прежний.",
  "servers.serverForm.password.hint":
    "Хранится на этом сервере и скрыт в интерфейсе; скрытие не является шифрованием.",
  "servers.serverForm.password.show": "Показать",
  "servers.serverForm.password.hide": "Скрыть",
  "servers.serverForm.maxConns": "Макс. соединений",
  "servers.serverForm.maxConns.hint":
    "Потолок; оптимальное число подберёт тюнер",
  "servers.serverForm.pipelineDepth": "Глубина pipelining",
  "servers.serverForm.ipVersion": "Семейство адресов",
  "servers.serverForm.ipVersion.hint":
    "Автоматически берётся то, что предпочитает система. Выберите одно, если у другого неисправен маршрут",
  "servers.serverForm.ipVersion.auto": "Автоматически",
  "servers.serverForm.ipVersion.v4": "Только IPv4",
  "servers.serverForm.ipVersion.v6": "Только IPv6",
  "servers.serverForm.proxy": "Прокси SOCKS5",
  "servers.serverForm.proxy.placeholder":
    "Использовать прокси новостного сервера",
  "servers.serverForm.proxy.hint":
    "socks5://[user:password@]host:port. Если пусто, используется прокси новостного сервера из настроек, если он задан. TLS остаётся сквозным",
  "servers.serverForm.role": "Роль",
  "servers.serverForm.account": "Учётная запись провайдера",
  "servers.serverForm.account.hint":
    "Делить лимит с другими записями той же учётной записи",
  "servers.serverForm.account.own": "Собственная учётная запись",
  "servers.serverForm.account.new": "Новая общая учётная запись…",
  "servers.serverForm.group": "Группа провайдера",
  "servers.serverForm.group.hint":
    "Записи с одной группой считаются одним провайдером: статья, которую одна из них считает отсутствующей, у остальных не запрашивается. Записи одной общей учётной записи уже сгруппированы.",
  "servers.serverForm.whenDown": "Если сервер недоступен",
  "servers.serverForm.whenDown.hint":
    "«Обязательный» приостанавливает загрузки, пока сервер не ответит снова. «Необязательный» пропускает его на время отката после повторных сбоев соединения.",
  "servers.serverForm.whenDown.normal": "Обходить его",
  "servers.serverForm.whenDown.required":
    "Обязательный: приостановить загрузки",
  "servers.serverForm.whenDown.optional": "Необязательный: пропустить на время",
  "servers.serverForm.quota": "Квота",
  "servers.serverForm.quota.placeholder": "Без квоты",
  "servers.serverForm.retention": "Срок хранения (дни)",
  "servers.serverForm.retention.hint":
    "Более старые статьи запрашиваются у этого сервера после остальных; 0 означает неизвестный или неограниченный срок",
  "servers.serverForm.skipRetention": "Пропускать статьи старше срока хранения",
  "servers.serverForm.skipRetention.hint":
    "Если выключено, срок хранения влияет только на порядок. Если включено, у этого сервера никогда не запрашивается статья старше его срока хранения, поэтому заведомо безуспешные запросы не отправляются. Нужен срок хранения больше 0.",
  "servers.serverForm.quotaUnit": "Единица квоты",
  "servers.serverForm.quotaPeriod": "Период квоты",
  "servers.serverForm.period.none": "Без квоты",
  "servers.serverForm.period.block": "Блок (без сброса)",
  "servers.serverForm.period.daily": "Суточная",
  "servers.serverForm.period.weekly": "Недельная",
  "servers.serverForm.period.monthly": "Месячная",
  "servers.serverForm.resetsOn": "Сброс",
  "servers.serverForm.resetsDay": "Сброс в день месяца",
  "servers.serverForm.resetsDay.hint": "От 1 до 28",
  "servers.serverForm.priority": "Приоритет",
  "servers.serverForm.priority.hint": "Меньшие числа пробуются первыми",
  "servers.serverForm.cost": "Стоимость",
  "servers.serverForm.cost.placeholder": "Без стоимости",
  "servers.serverForm.currency": "Валюта",
  "servers.serverForm.costPer": "Стоимость",
  "servers.serverForm.costPer.block": "Разово за квоту",
  "servers.serverForm.costPer.month": "Ежемесячно",
  "servers.endpoints.primaryLabel": "Метка этого адреса",
  "servers.endpoints.label": "Метка",
  "servers.endpoints.label.hint":
    "Например US или EU. Показывается рядом с адресом в статистике",
  "servers.endpoints.row": "Альтернативный адрес {n}",
  "servers.endpoints.add": "Добавить альтернативный адрес",
  "servers.endpoints.hint":
    "Другое имя хоста или порт той же учётной записи, например в другом регионе. Используется, когда этот адрес не работает или работает плохо, в пределах того же лимита соединений",
  "servers.endpoints.makePrimary": "Сделать основным",
  "servers.endpoints.makePrimary.aria":
    "Сделать основным: альтернативный адрес {n}",
  "servers.endpoints.moveUp": "Переместить альтернативный адрес {n} выше",
  "servers.endpoints.moveDown": "Переместить альтернативный адрес {n} ниже",
  "servers.endpoints.remove": "Убрать альтернативный адрес {n}",
  "servers.endpoints.mode": "Как используются адреса",
  "servers.endpoints.mode.failover": "Переключение при сбое",
  "servers.endpoints.mode.failover.hint":
    "Все соединения используют первый исправный адрес. Если он отказывает или явно работает хуже, соединения переходят на следующий и возвращаются, когда первый некоторое время отвечает на пробы",
  "servers.endpoints.mode.balance": "Балансировка нагрузки",
  "servers.endpoints.mode.balance.hint":
    "Соединения распределяются по исправным адресам в зависимости от того, что каждый отдаёт и как часто даёт ошибки. Неисправный адрес не получает соединений, пока проба не пройдёт успешно",
  "servers.endpoints.tuning": "Разрешить настройке менять порядок адресов",
  "servers.endpoints.tuning.hint":
    "Если альтернативный адрес стабильно надёжнее первого или заметно быстрее, настройка ставит его первым и записывает причину. Это можно отменить, и тогда порядок остаётся как есть",
  "servers.endpoints.spools": "Адреса хранят разные статьи",
  "servers.endpoints.spools.hint":
    "Выключите для регионов одного провайдера: статья, которую один адрес считает отсутствующей, у других не запрашивается. Включите, если это отдельные хранилища",
  "servers.endpoints.ceiling":
    "Лимит соединений и общий лимит учётной записи считаются по всем адресам вместе, в том числе когда соединения переходят между ними",
  "servers.endpoints.state.down": "Недоступен",
  "servers.endpoints.state.using": "Используется",
  "servers.endpoints.state.balancing": "В ротации",
  "servers.endpoints.state.standby": "В резерве",
  "servers.endpoints.weight": "Доля {pct}",
  "servers.endpoints.downSince":
    "Недоступен с {since}: {error}. Следующая проба {next}, успешных подряд: {ok}",
  "servers.endpoints.fig.connections": "Соединения",
  "servers.endpoints.fig.data": "Данные",
  "servers.endpoints.fig.articles": "Статьи",
  "servers.endpoints.fig.answers":
    "найдено {ok}, отсутствует {missing}, сбоев {failed}",
  "servers.endpoints.fig.articles.title": "Отсутствовало {pct} ответов",
  "servers.endpoints.fig.latency": "Задержка p95",
  "servers.endpoints.stats.aria": "Адреса {name}",
  "servers.endpoints.stats.failover": "Адреса, переключение при сбое",
  "servers.endpoints.stats.balance": "Адреса, балансировка нагрузки",
  "servers.serverCard.endpoints.failover":
    "Адресов: {n}, переключение при сбое",
  "servers.serverCard.endpoints.balance": "Адресов: {n}, балансировка",
  "servers.form.error.endpointLabel": "Метка — не более 32 символов",
  "servers.form.error.endpointTwice": "Этот адрес указан дважды",
  "servers.replies.col.endpoint": "Адрес",
  "servers.testAlert.endpoints.allOk": "Все адреса подключаются: {n}",
  "servers.testAlert.endpoints.failed": "Не подключаются адреса: {bad} из {n}",
  "servers.testAlert.endpoints.row.ok":
    "подключено за {ms} мс, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "без TLS",
  "servers.endpointTuner.title": "Порядок адресов {name}",
  "servers.endpointTuner.sub":
    "Настройка ставит адрес первым, только если он стабильно лучше первого не менее 15 минут (три замера): меньше ошибок, стабильнее или заметно выше скорость передачи. Каждое перемещение содержит свои числа",
  "servers.endpointTuner.none": "Настройка не меняла порядок адресов",
  "servers.endpointTuner.locked":
    "Порядок заблокирован: настройка его не меняет",
  "servers.endpointTuner.table.aria": "Изменения порядка адресов {name}",
  "servers.endpointTuner.col.order": "Новый порядок",
  "servers.endpointTuner.figure":
    "{name}: запросов {requests}, ошибок {errors}, {speed} на соединение, недоступен раз: {downs}",
  "servers.endpointTuner.undone": "Отменено",
  "servers.endpointTuner.undo": "Отменить",
  "servers.endpointTuner.undo.aria":
    "Отменить последнее изменение порядка адресов {name}",
  "servers.hours.title": "Часы провайдера {name}",
  "servers.hours.sub":
    "gonzbd сравнивает каждый день недели и час с остальными часами сервера за последние 4 недели. Дни недели и часы указаны в часовом поясе расписания, {zone}",
  "servers.hours.server": "Сервер",
  "servers.hours.mode.label": "Часы провайдера {name}",
  "servers.hours.mode.off": "Выкл.",
  "servers.hours.mode.suggest": "Только подсказывать",
  "servers.hours.mode.apply": "Применять",
  "servers.hours.mode.hint.off":
    "Выкл.: часы этого сервера не анализируются, ничего не меняется",
  "servers.hours.mode.hint.suggest":
    "Только подсказывать: плохие часы показываются здесь, ничего не меняется",
  "servers.hours.mode.hint.apply":
    "Применять: в плохой час приоритет этого сервера для новых статей снижается, и сначала используются другие серверы; каждое изменение записывается в журнал и может быть отменено",
  "servers.hours.hold": "Придерживать этот сервер в плохие часы",
  "servers.hours.hold.hint":
    "Вместо простого снижения приоритета. Придержанный сервер всё равно запрашивается за статьями, которых нет ни на одном другом сервере, и никогда не придерживается, если его некому заменить",
  "servers.hours.notEnough.title": "Данных пока недостаточно",
  "servers.hours.notEnough.body":
    "Пока накоплено дней истории: {days}. Прежде чем что-либо отметить, gonzbd нужно около 3 недель и не менее 6 дней недели и часов, в каждом из которых 3 или больше наблюдений",
  "servers.hours.now.none": "{day} {hour}: для этого сервера не плохой час",
  "servers.hours.now.lowered":
    "{day} {hour}: плохой час, приоритет этого сервера снижен до его окончания",
  "servers.hours.now.held":
    "{day} {hour}: плохой час, этот сервер придерживается до его окончания",
  "servers.hours.now.wouldLower":
    "{day} {hour}: плохой час. При «Применять» приоритет этого сервера был бы снижен",
  "servers.hours.now.wouldHold":
    "{day} {hour}: плохой час. При «Применять» этот сервер был бы придержан",
  "servers.hours.now.blocked":
    "{day} {hour}: плохой час, но ничего не меняется: в этот час другой сервер не может его заменить",
  "servers.hours.grid.region": "Карта дней недели по часам для {name}",
  "servers.hours.grid.aria":
    "Часы провайдера {name}, дни недели по часам в часовом поясе {zone}. Стрелки перемещают, Enter выбирает час",
  "servers.hours.corner": "День недели и час",
  "servers.hours.legend.aria": "Что означают ячейки",
  "servers.hours.kind.none": "Нет данных",
  "servers.hours.kind.ok": "Норма",
  "servers.hours.kind.slow": "Медленно",
  "servers.hours.kind.failing": "Сбои",
  "servers.hours.kind.both": "Медленно и со сбоями",
  "servers.hours.glyph.slow": "М",
  "servers.hours.glyph.failing": "С",
  "servers.hours.glyph.both": "МС",
  "servers.hours.cell.detail":
    "{speed} при типичной {typical}, сбоев среди статей: {failed}, наблюдений: {n}",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none": "Выберите час на карте, чтобы увидеть его числа",
  "servers.hours.detail.title": "{day}, с {from} до {to}",
  "servers.hours.detail.noData":
    "В этот час за последние 4 недели сервер отдал слишком мало данных, чтобы что-то утверждать",
  "servers.hours.detail.speed": "Скорость при передаче",
  "servers.hours.detail.fail": "Статьи со сбоями",
  "servers.hours.detail.obs": "Наблюдений",
  "servers.hours.detail.vs": "{value} (типично {typical})",
  "servers.hours.detail.obsValue": "{n} за 4 недели",
  "servers.hours.detail.fine":
    "Не отмечено: этот час близок к остальным часам сервера",
  "servers.hours.rule.button": "Превратить в правило планировщика",
  "servers.hours.rule.aria":
    "Превратить в правило планировщика: {day}, с {from} до {to}, {name}",
  "servers.hours.rule.hint":
    "Добавляет правило, которое отключает сервер в {day} с {from} до {to}",
  "servers.hours.rule.added":
    "Добавлено правило планировщика «{name}». Измените или удалите его в разделе «Настройки», «Расписание»",
  "servers.hours.marked.title": "Часы, отмеченные как худшие",
  "servers.hours.marked.none":
    "Ни один день недели и час не отмечен как явно худший для этого сервера",
  "servers.hours.marked.aria": "Часы, отмеченные как худшие для {name}",
  "servers.hours.col.when": "День недели и час",
  "servers.hours.col.kind": "Вид",
  "servers.hours.col.change": "Изменение",
  "servers.hours.log.title": "Изменения, сделанные настройкой",
  "servers.hours.log.none": "Настройка ничего не меняла в часах этого сервера",
  "servers.hours.log.aria": "Изменения часов провайдера {name}",
  "servers.hours.change.lower": "Приоритет снижен",
  "servers.hours.change.hold": "Придержан",
  "servers.hours.change.restore": "Завершено",
  "servers.hours.undone": "Отменено",
  "servers.hours.undo": "Отменить",
  "servers.hours.undo.aria":
    "Отменить изменение часов провайдера {name}; сервер перейдёт в режим «Только подсказывать»",
} satisfies Record<keyof typeof servers, string>;
