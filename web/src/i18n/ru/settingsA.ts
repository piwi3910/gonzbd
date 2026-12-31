import type { settingsA } from "../en/settingsA.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruSettingsA = {
  "settings.general.title": "Основные",
  "settings.general.description":
    "Как эта установка называет себя и определяет время",
  "settings.general.what": "основные настройки",
  "settings.general.save": "Сохранить основные настройки",
  "settings.general.saved": "Основные настройки сохранены",
  "settings.general.baseUrlRestart":
    "Базовый URL применится после перезапуска Gonzo",
  "settings.general.restartTitle":
    "Перезапустите Gonzo, чтобы применить базовый URL",
  "settings.general.restartBody":
    "Сейчас Gonzo работает по адресу {running}; сохранённый базовый URL: {saved}.",
  "settings.general.instanceName": "Имя экземпляра",
  "settings.general.instanceName.hint":
    "Показывается в заголовке вкладки браузера",
  "settings.general.timeZone": "Часовой пояс",
  "settings.general.timeZone.hint":
    "Часовой пояс планировщика: его используют также правила расписания, отпуска и ночная резервная копия. Применяется сразу",
  "settings.general.timeZone.now": "Текущее время в этом часовом поясе",
  "settings.general.useHost": "Использовать часовой пояс хоста контейнера",
  "settings.general.useHost.hint":
    "Следовать поясу хоста или контейнера (переменная TZ, иначе /etc/localtime) вместо выбора вручную. Сейчас это {zone}",
  "settings.general.startPaused": "Запускать новые загрузки на паузе",
  "settings.general.startPaused.hint":
    "Загрузки, добавленные из веб-приложения, расширения браузера или нативного API, ждут в очереди, пока вы их не возобновите, если запрос не указывает иное. Загрузки, добавленные через API, совместимые с SABnzbd и qBittorrent, RSS-ленты и отслеживаемая папка по-прежнему стартуют сразу",
  "settings.general.allowUnsignedPlugins": "Разрешить неподписанные плагины",
  "settings.general.allowUnsignedPlugins.hint":
    "Выкл.: плагин можно установить или обновить только из пакета, подписанного доверенным ключом. Уже установленные плагины продолжают работать",
  "settings.general.baseUrl": "Базовый URL",
  "settings.general.baseUrl.provisioned":
    "Задан через GONZO_BASE_URL или файл конфигурации; меняйте его там",
  "settings.general.baseUrl.hint":
    "Путь, по которому доступен Gonzo, например /gonzo. Пусто: работает из корня. Применяется после перезапуска",
  "settings.general.speedUnits": "Единицы скорости",
  "settings.general.speedUnits.hint":
    "Все скорости показываются и вводятся в байтах (KiB/s, MiB/s, GiB/s) или в битах (Kbit/s, Mbit/s, Gbit/s), в зависимости от того, как продаётся ваш канал. 1 Mbit/s — это 1 000 000 бит в секунду. Это ваш личный выбор, он сохраняется сразу",
  "settings.general.speedUnits.bytes": "Байты (MiB/s)",
  "settings.general.speedUnits.bits": "Биты (Mbit/s)",
  "settings.general.speedUnits.saved": "Единицы скорости сохранены",
  "settings.general.language": "Язык",
  "settings.general.language.hint":
    "Язык интерфейса. Автоматически: как в браузере. Это ваш личный выбор, он сохраняется сразу. Сообщения, которые пишет сервер, например подробная причина сбоя задания, остаются на английском",
  "settings.general.language.auto": "Автоматически (браузер)",
  "settings.general.language.saved": "Язык сохранён",
  "settings.panes.general": "Основные",
  "settings.panes.downloads": "Загрузки",
  "settings.panes.storage": "Хранилище и категории",
  "settings.panes.pp": "Постобработка",
  "settings.panes.integrations": "Доступ к API",
  "settings.panes.notifications": "Уведомления",
  "settings.panes.webhooks": "Сторонние интеграции",
  "settings.panes.app": "Приложение для телефона и ПК",
  "settings.panes.metrics": "Метрики",
  "settings.panes.watch": "Отслеживаемая папка",
  "settings.panes.rss": "RSS-ленты",
  "settings.panes.users": "Пользователи",
  "settings.panes.network": "Сеть и прокси",
  "settings.panes.backup": "Резервные копии и импорт",
  "settings.panes.appearance": "Внешний вид",
  "settings.panes.about": "О программе и обновления",
  "settings.panes.settings": "Настройки",
  "settings.panes.group.core": "Основное",
  "settings.panes.group.connect": "Подключение",
  "settings.panes.group.security": "Безопасность",
  "settings.panes.group.system": "Система",
  "settings.common.loadingWhat": "Загрузка: {what}",
  "settings.common.couldNotLoad": "Не удалось загрузить: {what}",
  "settings.common.notAvailableYet": "{title}: пока недоступно",
  "settings.aboutPane.checkOff": "Проверка выключена",
  "settings.aboutPane.notChecked": "Ещё не проверялось",
  "settings.aboutPane.firstCheck": "Первая проверка скоро начнётся",
  "settings.aboutPane.available": "Доступна версия {latest}",
  "settings.aboutPane.upToDate": "У вас последняя версия ({version})",
  "settings.aboutPane.noInfo": "Сведений о релизах пока нет",
  "settings.aboutPane.releaseNotes": "Примечания к выпуску",
  "settings.aboutPane.lastChecked": "Последняя проверка: {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Последняя проверка: {when}; сервер релизов недоступен",
  "settings.aboutPane.what": "сведения о версии",
  "settings.aboutPane.checkOn": "Проверка обновлений включена",
  "settings.aboutPane.checkTurnedOff": "Проверка обновлений выключена",
  "settings.aboutPane.alertTitle": "Доступен Gonzo {latest}",
  "settings.aboutPane.alertBody": "Сейчас у вас версия {version}.",
  "settings.aboutPane.backUpNow": "Создать копию сейчас",
  "settings.aboutPane.backUpPassphrase": "Копия с парольной фразой",
  "settings.aboutPane.installsNothing":
    "Gonzo ничего не устанавливает сам. Сначала сделайте резервную копию, затем сами разверните новый образ.",
  "settings.aboutPane.version.title": "Версия",
  "settings.aboutPane.version.description": "Сборка, которая работает сейчас",
  "settings.aboutPane.commit": "Коммит",
  "settings.aboutPane.buildDate": "Дата сборки",
  "settings.aboutPane.goVersion": "Версия Go",
  "settings.aboutPane.platform": "Платформа",
  "settings.aboutPane.data.title": "Источники данных",
  "settings.aboutPane.data.description":
    "Данные, поставляемые с Gonzo, и указание авторства, которого требует их лицензия.",
  "settings.aboutPane.geoCredit": "Геолокация IP от {source}",
  "settings.aboutPane.geo": "IP в страну",
  "settings.aboutPane.geo.hint":
    "Определяет страну торрент-пиров без запросов к внешнему сервису. Лицензия CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "База за {month}",
  "settings.aboutPane.geoMissing": "Отсутствует в этой сборке",
  "settings.aboutPane.updates.title": "Обновления",
  "settings.aboutPane.updates.description":
    "Узнавайте, когда выходит новый релиз",
  "settings.aboutPane.check": "Проверять новые релизы",
  "settings.aboutPane.check.hint":
    "По умолчанию выключено. Если включить, Gonzo раз в сутки обращается к релизам проекта на GitHub, через исходящий прокси, если он задан. Запрос содержит только gonzo/<version>; ничего о вас и об этой установке. Чтобы получать оповещения, включите событие «Доступно обновление» в разделе «Уведомления»",
  "settings.aboutPane.latest": "Последний релиз",
  "settings.appearancePane.theme.system": "Системная",
  "settings.appearancePane.theme.light": "Светлая",
  "settings.appearancePane.theme.dark": "Тёмная",
  "settings.appearancePane.density.comfortable": "Свободная",
  "settings.appearancePane.density.compact": "Компактная",
  "settings.appearancePane.saved": "Внешний вид сохранён",
  "settings.appearancePane.title": "Внешний вид",
  "settings.appearancePane.description":
    "Как Gonzo выглядит для вас. У каждого пользователя свои настройки",
  "settings.appearancePane.save": "Сохранить внешний вид",
  "settings.appearancePane.footerNote": "Сохраняется в вашей учётной записи",
  "settings.appearancePane.theme": "Тема",
  "settings.appearancePane.theme.hint":
    "Системная следует светлой или тёмной теме этого устройства",
  "settings.appearancePane.density": "Плотность",
  "settings.appearancePane.density.hint":
    "Компактная вмещает больше строк на экране",
  "settings.appearancePane.showResources":
    "Показывать CPU и память в верхней панели",
  "settings.appearancePane.showResources.hint":
    "Рядом со скоростью загрузки, на широких экранах; открывает «Диагностику»",
  "settings.appearancePane.showTorrentFiles":
    "Выбирать файлы при добавлении торрента",
  "settings.appearancePane.showTorrentFiles.hint":
    "В окне «Добавить загрузку» показываются файлы торрента или magnet-ссылки, как только приходят её метаданные. Если выключено, добавляются все файлы, кроме тех, которые исключают правила нежелательных расширений, как при добавлении через API.",
  "settings.appSection.qrTooLong": "Адрес слишком длинный для QR-кода.",
  "settings.appSection.loadFailed": "Не удалось загрузить настройки push",
  "settings.appSection.pushOn": "Push включены для этого устройства",
  "settings.appSection.pushOnBody": "{device} будет получать уведомления.",
  "settings.appSection.pushOff": "Push выключены для этого устройства",
  "settings.appSection.turnOnFailed": "Не удалось включить push",
  "settings.appSection.turnOffFailed": "Не удалось выключить push",
  "settings.appSection.testSent":
    "Тест отправлен: {count, plural, one {# устройство} few {# устройства} many {# устройств} other {# устройства}}",
  "settings.appSection.testPartial":
    "Тест дошёл до {sent} из {total} устройств",
  "settings.appSection.testPartialBody":
    "Устройство, которое остаётся недоступным, удаляется, как только его push-служба сообщит, что подписка истекла.",
  "settings.appSection.testFailed": "Тестовый push не удался",
  "settings.appSection.removed": "{device}: удалено",
  "settings.appSection.removeFailed": "Не удалось удалить {device}",
  "settings.appSection.quietSaved": "Тихие часы сохранены",
  "settings.appSection.quietOff": "Тихие часы выключены",
  "settings.appSection.noDevice":
    "Ни одно устройство не подписано. Включите push, чтобы получать уведомления здесь.",
  "settings.appSection.devicesSubscribed":
    "Подписано: {count, plural, one {# устройство} few {# устройства} many {# устройств} other {# устройства}} · {names}",
  "settings.appSection.title": "Приложение для телефона и ПК",
  "settings.appSection.description":
    "Установите Gonzo из браузера; магазин приложений не нужен",
  "settings.appSection.install": "Установить как приложение",
  "settings.appSection.install.hint":
    "Откройте эту страницу на телефоне и выберите «На экран Домой»",
  "settings.appSection.showQr": "Показать QR-код",
  "settings.appSection.push": "Push-уведомления",
  "settings.appSection.sendTest": "Отправить тест",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Тихие часы",
  "settings.appSection.quiet.hint": "Без push в это время, кроме сбоев",
  "settings.appSection.thisDevice": "{device} (это устройство)",
  "settings.appSection.lastPush": "последний push: {time}",
  "settings.appSection.lastPushFailed": "последний push не удался: {error}",
  "settings.appSection.noAnswer": "нет ответа",
  "settings.appSection.noPushYet": "push ещё не отправлялись",
  "settings.appSection.removeDevice": "Удалить {device}",
  "settings.appSection.qr.description":
    "Отсканируйте камерой телефона, затем выберите «На экран Домой».",
  "settings.appSection.qr.aria": "QR-код для {address}",
  "settings.appSection.notHttps":
    "Этот адрес не HTTPS, поэтому телефон установит его как закладку и не сможет получать push. Откройте Gonzo по HTTPS, чтобы получить полноценное приложение.",
  "settings.backupKeyCard.copied": "Ключ резервных копий скопирован",
  "settings.backupKeyCard.couldNotCopy": "Не удалось скопировать",
  "settings.backupKeyCard.couldNotShow":
    "Не удалось показать ключ резервной копии",
  "settings.backupKeyCard.copyByHand":
    "Выделите ключ и скопируйте его вручную.",
  "settings.backupKeyCard.title": "Ключ резервных копий",
  "settings.backupKeyCard.keyId": "ID ключа {id}",
  "settings.backupKeyCard.download": "Скачать",
  "settings.backupKeyCard.keepCopy": "Храните копию в другом месте",
  "settings.backupKeyCard.keepCopy.body":
    "Сохраните этот ключ вне сервера, например в менеджере паролей. Без него резервные копии, зашифрованные этим ключом, нельзя восстановить на другой машине или после потери папки состояния.",
  "settings.backupKeyCard.sub":
    "Каждая резервная копия содержит секреты, зашифрованные ключом резервных копий этого экземпляра",
  "settings.backupKeyCard.showButton": "Показать ключ резервных копий",
  "settings.backupKeyCard.keyIdNote": "ID ключа",
  "settings.backupKeyCard.note":
    "Храните копию ключа не на этом сервере. Без него секреты из резервной копии нельзя восстановить на другой машине или после потери папки состояния. Копии, защищённые парольной фразой, требуют вместо этого её.",
  "settings.backup.kind.manual": "Вручную",
  "settings.backup.kind.nightly": "Ночная",
  "settings.backup.kind.before_upgrade": "Перед обновлением",
  "settings.backup.kind.before_import": "Перед импортом",
  "settings.backup.kind.before_restore": "Перед восстановлением",
  "settings.backup.today": "Сегодня, {time}",
  "settings.backup.yesterday": "Вчера, {time}",
  "settings.backup.dayTime": "{date}, {time}",
  "settings.backup.andMore": "{shown} и ещё {count}",
  "settings.backup.cmp.counts": "{backup} в копии · {now} сейчас",
  "settings.backup.cmp.wouldBeRemoved": "Будут удалены: {names}",
  "settings.backup.cmp.wouldComeBack": "Будут возвращены: {names}",
  "settings.backup.cmp.keysChanged":
    "{backup} в копии · {now} сейчас: изменится {changed}",
  "settings.backup.cmp.catsChanged":
    "{backup} в копии · {now} сейчас, изменено {changed}",
  "settings.backup.cmp.history": "{backup} строк в копии · {now} сейчас",
  "settings.backup.cmp.servers": "Серверы",
  "settings.backup.cmp.categories": "Категории",
  "settings.backup.cmp.apiKeys": "Ключи API",
  "settings.backup.cmp.historyLabel": "История",
  "settings.backupPane.step.check": "Проверка файла",
  "settings.backupPane.step.compare": "Сравнение",
  "settings.backupPane.step.restore": "Восстановление",
  "settings.backupPane.step.recheck": "Перепроверка очереди",
  "settings.backupPane.passphrase.tooShort":
    "Используйте не менее {min} символов.",
  "settings.backupPane.passphrase.mismatch": "Парольные фразы не совпадают.",
  "settings.backupPane.passphrase.title": "Защитить парольной фразой",
  "settings.backupPane.passphrase.confirm": "Создать копию с парольной фразой",
  "settings.backupPane.passphrase.note":
    "Пароли серверов и ключи API в этой копии шифруются ключом, полученным из парольной фразы, а не ключом резервных копий этого экземпляра, поэтому копию можно восстановить на другой машине. Gonzo её не хранит: без неё эти секреты не восстановить. Всё остальное в копии не шифруется.",
  "settings.backupPane.passphrase": "Парольная фраза",
  "settings.backupPane.passphrase.repeat": "Повторите парольную фразу",
  "settings.backupPane.made": "Резервная копия создана",
  "settings.backupPane.madeSealed":
    "{name} (секреты защищены вашей парольной фразой)",
  "settings.backupPane.failed": "Не удалось создать резервную копию",
  "settings.backupPane.couldNotDownload": "Не удалось скачать",
  "settings.backupPane.deleted": "Резервная копия удалена",
  "settings.backupPane.couldNotDelete": "Не удалось удалить",
  "settings.backupPane.restored": "Резервная копия восстановлена",
  "settings.backupPane.title": "Резервные копии",
  "settings.backupPane.sub":
    "Настройки, серверы, ключи, категории, расписания и история; секреты шифруются ключом резервных копий этого экземпляра. Сами загрузки не включаются.",
  "settings.backupPane.sealInstead": "Лучше защитить парольной фразой",
  "settings.backupPane.backUpNow": "Создать копию сейчас",
  "settings.backupPane.what": "резервные копии",
  "settings.backupPane.empty":
    "Резервных копий пока нет. Кнопка «Создать копию сейчас» создаст первую.",
  "settings.backupPane.newestFirst": "Резервные копии, сначала новые",
  "settings.backupPane.col.file": "Файл",
  "settings.backupPane.col.made": "Создана",
  "settings.backupPane.col.size": "Размер",
  "settings.backupPane.col.kind": "Тип",
  "settings.backupPane.col.actions": "Действия",
  "settings.backupPane.downloadFile": "Скачать {name}",
  "settings.backupPane.restoreFile": "Восстановить {name}",
  "settings.backupPane.deleteFile": "Удалить {name}",
  "settings.backupPane.restoreTitle": "Восстановить {name}?",
  "settings.backupPane.restoreMeta": "Создана {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Восстановить",
  "settings.backupPane.checking": "Проверка файла…",
  "settings.backupPane.cannotRestore":
    "Эту резервную копию нельзя восстановить",
  "settings.backupPane.pauseTitle":
    "На время восстановления загрузки приостанавливаются",
  "settings.backupPane.pauseBody":
    "Примерно {seconds} с. Задания, которые сейчас в очереди, сохраняются и затем перепроверяются; файлы на диске не затрагиваются. Сначала создаётся копия текущего состояния.",
  "settings.backupPane.plainTitle": "В этой копии есть секреты",
  "settings.backupPane.plainBody":
    "Пароли серверов и ключи API лежат в файле открытым текстом, без шифрования. Копию создала более старая версия Gonzo. Восстановление заменит используемые сейчас.",
  "settings.backupPane.secretsBackTitle": "Секреты тоже вернутся",
  "settings.backupPane.secretsBackBody":
    "Они зашифрованы ключом резервных копий этого экземпляра, поэтому пароли серверов и ключи API восстанавливаются без запроса.",
  "settings.backupPane.keyForSecrets": "Ключ резервных копий для секретов",
  "settings.backupPane.keyForSecrets.placeholder":
    "Вставьте ключ резервных копий или оставьте пустым, чтобы восстановить всё, кроме секретов",
  "settings.backupPane.passForSecrets": "Парольная фраза для секретов",
  "settings.backupPane.passForSecrets.placeholder":
    "Оставьте пустым, чтобы восстановить всё, кроме секретов",
  "settings.backupPane.restoring":
    "Идёт восстановление. Загрузки приостановлены до его завершения.",
  "settings.backupPane.doneTitle": "Восстановлено",
  "settings.backupPane.doneBody":
    "Копия предыдущего состояния: {previous}. Перепроверено: {count, plural, one {# задание в очереди} few {# задания в очереди} many {# заданий в очереди} other {# задания в очереди}}{pause, select, paused {; загрузки остаются приостановленными, как и были.} resumed {; загрузки возобновлены.} other {.}}{secrets, select, restored { Пароли серверов и ключи API восстановлены из копии.} kept { Пароли серверов и ключи API, которые использовались до этого, сохранены.} other {}}",
  "settings.backupPane.keptWord": "сохранён",
  "settings.backupPane.deleteTitle": "Удалить {name}?",
  "settings.backupPane.deleteButton": "Удалить копию",
  "settings.backupPane.deleteBody":
    "Архив будет удалён с этого сервера. Загруженные файлы не затрагиваются.",
  "settings.backupPane.auto.what": "настройки автоматических копий",
  "settings.backupPane.auto.timeError":
    "Используйте 24-часовой формат ЧЧ:ММ, например 12:00.",
  "settings.backupPane.auto.daysError":
    "Введите целое число дней, 1 или больше.",
  "settings.backupPane.auto.folderError":
    "Используйте абсолютный путь, начинающийся с /.",
  "settings.backupPane.auto.saved": "Автоматические копии сохранены",
  "settings.backupPane.auto.title": "Автоматические копии",
  "settings.backupPane.auto.saveAria": "Сохранить автоматические копии",
  "settings.backupPane.auto.nightly": "Ночью в",
  "settings.backupPane.auto.nightly.hint":
    "Оставьте пустым, чтобы не делать ночных копий. Копия также создаётся перед каждым импортом и восстановлением",
  "settings.backupPane.auto.timeAria": "Время копии",
  "settings.backupPane.auto.keep": "Хранить",
  "settings.backupPane.auto.keep.hint":
    "Сколько дней хранится ночная копия; ручные копии остаются, пока вы их не удалите",
  "settings.backupPane.auto.daysAria": "Дней хранения",
  "settings.backupPane.auto.folder": "Папка",
  "settings.backupPane.auto.folder.hint":
    "На томе состояния, если не выбрать другую",
  "settings.backupPane.auto.folderAria": "Папка резервных копий",
  "settings.backupPane.import.none": "Импортов ещё не было.",
  "settings.backupPane.import.rolledBack": "откат выполнен",
  "settings.backupPane.import.rollbackKept": "копия для отката сохранена",
  "settings.backupPane.import.noRollback": "откат больше невозможен",
  "settings.backupPane.import.last":
    "Последний импорт {when} · серверов: {servers}, ключей: {keys}, категорий: {categories} · {state}",
  "settings.backupPane.import.loadFailed":
    "Не удалось загрузить последний импорт.",
  "settings.backupPane.import.title": "Импорт из SABnzbd",
  "settings.backupPane.import.sub":
    "Серверы, ключи, категории и пути; очередь и история не переносятся",
  "settings.backupPane.import.open": "Открыть импорт",
  "settings.categoriesCard.noCap": "Без ограничения",
  "settings.categoriesCard.custom": "Своё…",
  "settings.categoriesCard.aliases.tooMany":
    "У категории может быть не более 50 псевдонимов.",
  "settings.categoriesCard.aliases.tooLong": "«{alias}…» длиннее 100 символов.",
  "settings.categoriesCard.aliases.twice": "«{alias}» указан дважды.",
  "settings.categoriesCard.couldNotReorder": "Не удалось изменить порядок",
  "settings.categoriesCard.nameRequired":
    "Введите название категории, например tv или movies.",
  "settings.categoriesCard.nameExists":
    "Категория с таким названием уже есть. Измените её в списке.",
  "settings.categoriesCard.capError":
    "Введите скорость в {unit}, например {example}.",
  "settings.categoriesCard.saved": "Категория {name} сохранена",
  "settings.categoriesCard.deleted": "Категория {name} удалена",
  "settings.categoriesCard.moved":
    "Перенесено в {target}: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}.",
  "settings.categoriesCard.movedDefault":
    "Перенесено в категорию по умолчанию: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}.",
  "settings.categoriesCard.couldNotDelete": "Не удалось удалить {name}",
  "settings.categoriesCard.what": "категории",
  "settings.categoriesCard.title": "Категории",
  "settings.categoriesCard.sub":
    "Порядок задаёт приоритет, если задание подходит под несколько категорий; перетащите, чтобы изменить. Приложения, использующие API, выбирают категорию по названию.",
  "settings.categoriesCard.add": "Добавить категорию",
  "settings.categoriesCard.byPrecedence": "Категории в порядке приоритета",
  "settings.categoriesCard.col.order": "Порядок",
  "settings.categoriesCard.col.category": "Категория",
  "settings.categoriesCard.col.folder": "Папка",
  "settings.categoriesCard.col.priority": "Приоритет",
  "settings.categoriesCard.col.pp": "Постобработка",
  "settings.categoriesCard.col.cap": "Лимит скорости",
  "settings.categoriesCard.col.unpack": "Распаковка",
  "settings.categoriesCard.col.actions": "Действия",
  "settings.categoriesCard.defaultChip": "* по умолчанию",
  "settings.categoriesCard.completeFolder": "(папка завершённых)",
  "settings.categoriesCard.directUnpack": "Прямая распаковка",
  "settings.categoriesCard.editCategory": "Изменить категорию {name}",
  "settings.categoriesCard.deleteCategory": "Удалить категорию {name}",
  "settings.categoriesCard.newCategory": "Новая категория",
  "settings.categoriesCard.editTitle": "Изменение категории · {name}",
  "settings.categoriesCard.defaultWord": "по умолчанию",
  "settings.categoriesCard.editor.description":
    "Применяется к новым заданиям; выполняющиеся задания сохраняют свои настройки",
  "settings.categoriesCard.moveUp": "Вверх",
  "settings.categoriesCard.moveDown": "Вниз",
  "settings.categoriesCard.saveAria": "Сохранить категорию",
  "settings.categoriesCard.name": "Название",
  "settings.categoriesCard.name.defaultHint":
    "Категорию по умолчанию нельзя переименовать или удалить",
  "settings.categoriesCard.name.hint":
    "Категорию нельзя переименовать; удалите её и добавьте новую",
  "settings.categoriesCard.outputFolder": "Папка результата",
  "settings.categoriesCard.outputFolder.hint": "Внутри папки завершённых",
  "settings.categoriesCard.defaultPriority": "Приоритет по умолчанию",
  "settings.categoriesCard.capLabel": "Лимит скорости для этой категории",
  "settings.categoriesCard.capHint": "Общий лимит по-прежнему действует",
  "settings.categoriesCard.customCap": "Свой лимит скорости ({unit})",
  "settings.categoriesCard.pp": "Постобработка",
  "settings.categoriesCard.encrypted": "Зашифрованные архивы",
  "settings.categoriesCard.duplicates": "Дубликаты",
  "settings.categoriesCard.followDefault": "Как по умолчанию ({value})",
  "settings.categoriesCard.debrid": "Отправлять торренты в debrid",
  "settings.categoriesCard.debrid.none": "Не использовать debrid",
  "settings.categoriesCard.debrid.hint":
    "Торренты и magnet-ссылки этой категории идут на этот аккаунт debrid вместо того, чтобы быть отклонёнными.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Отправляет NZB и его имя в TorBox, который загружает его и отдаёт файлы по HTTPS. Резервный режим делает это только тогда, когда собственные серверы не могут завершить задание или ни один не настроен.",
  "settings.categoriesCard.torbox.off": "Выкл.",
  "settings.categoriesCard.torbox.fallback": "Резервный",
  "settings.categoriesCard.torbox.always": "Всегда",
  "settings.categoriesCard.torboxAccount": "Аккаунт TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Автоматически",
  "settings.categoriesCard.debridUncached": "Если его нет в кэше",
  "settings.categoriesCard.debridUncached.hint":
    "Что происходит с торрентом этой категории, когда у сервиса debrid его нет в кэше.",
  "settings.categoriesCard.debridUnknown": "Если сервис не может ответить",
  "settings.categoriesCard.debridUnknown.hint":
    "То же, когда у сервиса нет проверки кэша (Real-Debrid, AllDebrid), проверка не удалась или у торрента нет инфо-хэша. Загрузку это никогда не задерживает.",
  "settings.categoriesCard.debridPolicy.debrid": "Всё равно отправить в debrid",
  "settings.categoriesCard.debridPolicy.torrent":
    "Загрузить клиентом BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Отклонить",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Считать, что его нет в кэше",
  "settings.categoriesCard.debridPolicy.custom":
    "Свой порядок (задан через API)",
  "settings.categoriesCard.matchNames": "Сопоставлять названия",
  "settings.categoriesCard.matchNames.hint":
    "Используется, если задание пришло без категории",
  "settings.categoriesCard.aliasesLabel": "Псевдонимы",
  "settings.categoriesCard.aliases.hint":
    "Другие названия этой категории, например категория или номер у индексатора. * заменяет любой текст, ? — один символ; регистр не учитывается. Точное название категории имеет приоритет, затем первая в списке категория с подходящим псевдонимом.",
  "settings.categoriesCard.direct": "Прямая распаковка",
  "settings.categoriesCard.direct.hint":
    "Распаковывать архивы, пока загружается остальное; большие задания завершаются быстрее, но нагрузка на диск выше",
  "settings.categoriesCard.direct.followHint":
    "Как по умолчанию на странице «Постобработка». Распаковывать архивы, пока загружается остальное; большие задания завершаются быстрее, но нагрузка на диск выше",
  "settings.categoriesCard.deobfuscate":
    "Переименовывать обфусцированные файлы",
  "settings.categoriesCard.deobfuscate.hint":
    "Восстанавливает настоящие имена по заголовкам архивов, теме NZB и типу файла",
  "settings.categoriesCard.deobfuscate.followHint":
    "Как по умолчанию на странице «Постобработка». Восстанавливает настоящие имена по заголовкам архивов, теме NZB и типу файла",
  "settings.categoriesCard.samples": "Удалять файлы-образцы",
  "settings.categoriesCard.samples.hint":
    "Удаляет файлы sample и proof, намного меньше основного видео",
  "settings.categoriesCard.samples.followHint":
    "Как по умолчанию на странице «Постобработка». Удаляет файлы sample и proof, намного меньше основного видео",
  "settings.categoriesCard.hardlink":
    "Создавать жёсткие ссылки на готовые файлы во время загрузки",
  "settings.categoriesCard.hardlink.notPossible": "Сейчас невозможно: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Пока загружается остальное, проверенные файлы, не являющиеся архивами, связываются жёсткими ссылками с папкой задания в папке завершённых; при сбое задания ссылки удаляются",
  "settings.categoriesCard.hardlink.followHint":
    "Как по умолчанию на странице «Постобработка». Пока загружается остальное, проверенные файлы, не являющиеся архивами, связываются жёсткими ссылками с папкой задания в папке завершённых; при сбое задания ссылки удаляются",
  "settings.categoriesCard.sbl":
    "Всегда начинать раньше категорий с меньшим приоритетом",
  "settings.categoriesCard.deleteTitle": "Удалить категорию {name}?",
  "settings.categoriesCard.deleteButton": "Удалить категорию",
  "settings.categoriesCard.deleteBody":
    "Уже завершённые загрузки не затрагиваются. Загрузки этой категории, ожидающие в очереди или активные, будут перенесены в:",
  "settings.categoriesCard.moveTo": "Перенести загрузки из очереди в",
  "settings.categoriesCard.defaultCategory": "Категория по умолчанию",
  "settings.clientKeysBox.couldNotCopy": "Не удалось скопировать",
  "settings.clientKeysBox.copied": "Ключ скопирован",
  "settings.clientKeysBox.copyByHand":
    "Выделите ключ и скопируйте его вручную.",
  "settings.clientKeysBox.newKeyFor": "Новый ключ для {name}",
  "settings.clientKeysBox.keyFor": "Ключ для {name}",
  "settings.clientKeysBox.shownOnce":
    "Скопируйте его сейчас. Он показывается только один раз; Gonzo хранит лишь хеш и не сможет показать его снова.",
  "settings.clientKeysBox.copyKey": "Копировать ключ",
  "settings.clientKeysBox.apiKey": "Ключ API",
  "settings.clientKeysBox.rotatedHint":
    "Старый ключ перестал работать. Передайте этот приложению.",
  "settings.clientKeysBox.newHint":
    "Передайте этот ключ приложению как его ключ API.",
  "settings.clientKeysBox.nameRequired":
    "Укажите приложение, которое будет использовать этот ключ",
  "settings.clientKeysBox.new.title": "Новый ключ",
  "settings.clientKeysBox.new.description":
    "Один ключ на приложение, чтобы каждый можно было отключить или заменить отдельно.",
  "settings.clientKeysBox.create": "Создать ключ",
  "settings.clientKeysBox.app": "Приложение",
  "settings.clientKeysBox.app.placeholder": "Инструмент или приложение",
  "settings.clientKeysBox.can": "Права",
  "settings.clientKeysBox.couldNotEnable": "Не удалось включить {name}",
  "settings.clientKeysBox.couldNotDisable": "Не удалось выключить {name}",
  "settings.clientKeysBox.revokedToast": "Ключ для {name} отозван",
  "settings.clientKeysBox.title": "Ключи API по приложениям",
  "settings.clientKeysBox.sub":
    "Один ключ на клиент, чтобы одно приложение никогда не могло удалить то, что добавило другое. Каждый ключ видит и изменяет только свои задания, если у него нет полного доступа.",
  "settings.clientKeysBox.newKey": "Новый ключ",
  "settings.clientKeysBox.what": "ключи API",
  "settings.clientKeysBox.empty":
    "Ключей для приложений пока нет. Кнопка «Новый ключ» создаст первый.",
  "settings.clientKeysBox.col.app": "Приложение",
  "settings.clientKeysBox.col.key": "Ключ",
  "settings.clientKeysBox.col.can": "Права",
  "settings.clientKeysBox.col.lastUsed": "Последнее использование",
  "settings.clientKeysBox.col.on": "Вкл.",
  "settings.clientKeysBox.col.actions": "Действия",
  "settings.clientKeysBox.neverUsed": "не использовался",
  "settings.clientKeysBox.enable": "Включить {name}",
  "settings.clientKeysBox.rotate": "Заменить ключ {name}",
  "settings.clientKeysBox.revoke": "Отозвать ключ {name}",
  "settings.clientKeysBox.rotateTitle": "Заменить ключ для {name}?",
  "settings.clientKeysBox.rotateButton": "Заменить ключ",
  "settings.clientKeysBox.rotateBody":
    "Текущий ключ перестанет работать сразу. {name} нужно передать новый.",
  "settings.clientKeysBox.revokeTitle": "Отозвать ключ для {name}?",
  "settings.clientKeysBox.revokeButton": "Отозвать ключ",
  "settings.clientKeysBox.revokeBody":
    "Ключ перестанет работать сразу и не может быть восстановлен; создайте новый ключ, если {name} снова понадобится доступ.",
  "settings.apiTokensBox.copied": "{what}: скопировано",
  "settings.apiTokensBox.couldNotCopy": "Не удалось скопировать",
  "settings.apiTokensBox.copyByHand": "Выделите {what} и скопируйте вручную.",
  "settings.apiTokensBox.whatToken": "Токен",
  "settings.apiTokensBox.whatTokenLower": "токен",
  "settings.apiTokensBox.tokenTitle": "Токен {name}",
  "settings.apiTokensBox.shownOnce":
    "Скопируйте его сейчас. Он показывается только один раз; Gonzo хранит лишь хеш и не сможет показать его снова.",
  "settings.apiTokensBox.copyToken": "Копировать токен",
  "settings.apiTokensBox.apiToken": "Токен API",
  "settings.apiTokensBox.bearerHint":
    "Передавайте его как Authorization: Bearer, но не в адресе.",
  "settings.apiTokensBox.tryIt": "Попробовать",
  "settings.apiTokensBox.nameRequired":
    "Укажите, что будет использовать этот токен",
  "settings.apiTokensBox.new.title": "Новый токен",
  "settings.apiTokensBox.new.description":
    "Токен действует от вашего имени и никогда не даёт больше, чем разрешает ваша роль.",
  "settings.apiTokensBox.create": "Создать токен",
  "settings.apiTokensBox.name": "Название",
  "settings.apiTokensBox.name.placeholder": "Скрипт или инструмент",
  "settings.apiTokensBox.can": "Права",
  "settings.apiTokensBox.viewerHint":
    "Наблюдатель может создавать только токены для чтения.",
  "settings.apiTokensBox.expires": "Истекает",
  "settings.apiTokensBox.revokedToast": "Токен {name} отозван",
  "settings.apiTokensBox.title": "Личные токены API",
  "settings.apiTokensBox.sub":
    "Для скриптов и инструментов, которые обращаются к нативному API от вашего имени. У каждого токена своя область действия, и его можно отозвать отдельно.",
  "settings.apiTokensBox.everyone": "Токены всех пользователей",
  "settings.apiTokensBox.newToken": "Новый токен",
  "settings.apiTokensBox.what": "токены API",
  "settings.apiTokensBox.emptyEveryone":
    "Ни у кого пока нет токенов. Кнопка «Новый токен» создаст первый.",
  "settings.apiTokensBox.emptyMine":
    "У вас пока нет токенов. Кнопка «Новый токен» создаст первый.",
  "settings.apiTokensBox.col.name": "Название",
  "settings.apiTokensBox.col.user": "Пользователь",
  "settings.apiTokensBox.col.token": "Токен",
  "settings.apiTokensBox.col.can": "Права",
  "settings.apiTokensBox.col.lastUsed": "Последнее использование",
  "settings.apiTokensBox.col.expires": "Истекает",
  "settings.apiTokensBox.col.actions": "Действия",
  "settings.apiTokensBox.limitedTo": "ограничен: {scope}",
  "settings.apiTokensBox.neverUsed": "не использовался",
  "settings.apiTokensBox.expired": "истёк",
  "settings.apiTokensBox.revoke": "Отозвать {name}",
  "settings.apiTokensBox.revokeTitle": "Отозвать {name}?",
  "settings.apiTokensBox.revokeButton": "Отозвать токен",
  "settings.apiTokensBox.revokeBody":
    "Токен перестанет работать сразу, как и любой открытый им поток событий. Его нельзя восстановить; создайте новый токен, если доступ всё ещё нужен.",
  "settings.destinations.kind.folder": "Папка или точка монтирования",
  "settings.destinations.kind.folder.hint":
    "Папка, в которую Gonzo может писать: локальный диск или ресурс NFS или SMB, подключённый к контейнеру",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Передача файлов по SSH, ключ хоста закреплён",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "Обычный FTP или FTP поверх TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Общий ресурс Windows или Samba, SMB 2 и 3",
  "settings.destinations.kind.s3": "Хранилище S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 и другие S3-совместимые хранилища",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Коллекция WebDAV по http или https",
  "settings.destinations.err.name": "Укажите название места назначения.",
  "settings.destinations.err.number":
    "Введите целое число или оставьте пустым, чтобы не ограничивать.",
  "settings.destinations.err.path":
    "Используйте абсолютный путь, начинающийся с /.",
  "settings.destinations.err.bucket": "Введите имя бакета.",
  "settings.destinations.err.accessKey": "Введите ключ доступа.",
  "settings.destinations.err.secretKey": "Введите секретный ключ.",
  "settings.destinations.err.url":
    "Введите адрес, например https://dav.example.com/backups.",
  "settings.destinations.err.host": "Введите имя хоста или адрес сервера.",
  "settings.destinations.err.port": "Порт должен быть от 1 до 65535.",
  "settings.destinations.err.share": "Введите имя общего ресурса.",
  "settings.destinations.err.username": "Введите имя пользователя.",
  "settings.destinations.err.password":
    "Введите пароль или используйте закрытый ключ.",
  "settings.destinations.err.privateKey": "Вставьте закрытый ключ.",
  "settings.destinations.keepsBoth":
    "Хранит последние {count} или новее {days} дн.",
  "settings.destinations.keepsCount": "Хранит последние {count}",
  "settings.destinations.keepsDays": "Хранит новее {days} дн.",
  "settings.destinations.keepsAll": "Хранит всё",
  "settings.destinations.notUploaded": "Ещё не отправлено",
  "settings.destinations.uploaded": "Отправлено",
  "settings.destinations.failed": "Ошибка",
  "settings.destinationsCard.fetched": "Резервная копия скачана",
  "settings.destinationsCard.fetchedBody":
    "{name} в списке резервных копий; проверьте её и восстановите.",
  "settings.destinationsCard.couldNotDownload": "Не удалось скачать",
  "settings.destinationsCard.remote.title": "Резервные копии на {name}",
  "settings.destinationsCard.remote.description":
    "Скачайте одну в список резервных копий, затем восстановите как обычно.",
  "settings.destinationsCard.couldNotList":
    "Не удалось получить список копий там",
  "settings.destinationsCard.connecting": "Подключение к {name}…",
  "settings.destinationsCard.noneStored":
    "На этом месте назначения пока нет резервных копий Gonzo.",
  "settings.destinationsCard.remote.newestFirst":
    "Резервные копии на {name}, сначала новые",
  "settings.destinationsCard.col.file": "Файл",
  "settings.destinationsCard.col.made": "Создана",
  "settings.destinationsCard.col.size": "Размер",
  "settings.destinationsCard.col.kind": "Тип",
  "settings.destinationsCard.col.actions": "Действия",
  "settings.destinationsCard.restore": "Восстановить",
  "settings.destinationsCard.download": "Скачать",
  "settings.destinationsCard.restoreFile": "Восстановить {name}",
  "settings.destinationsCard.downloadFile": "Скачать {name}",
  "settings.destinationsCard.uploadStarted": "Отправка начата",
  "settings.destinationsCard.uploadStartedBody":
    "Последняя резервная копия копируется в {name}.",
  "settings.destinationsCard.couldNotUpload": "Не удалось отправить",
  "settings.destinationsCard.removed": "Место назначения удалено",
  "settings.destinationsCard.couldNotRemove": "Не удалось удалить",
  "settings.destinationsCard.title": "Удалённые места назначения",
  "settings.destinationsCard.sub":
    "Каждая резервная копия копируется сюда после создания, чтобы потеря диска не унесла с собой и копии.",
  "settings.destinationsCard.add": "Добавить место назначения",
  "settings.destinationsCard.what": "места назначения",
  "settings.destinationsCard.empty":
    "Удалённых мест назначения нет. Добавьте SFTP, FTP, SMB, S3, WebDAV или смонтированную папку, чтобы хранить копии вне этого сервера.",
  "settings.destinationsCard.col.destination": "Место назначения",
  "settings.destinationsCard.col.type": "Тип",
  "settings.destinationsCard.col.lastUpload": "Последняя отправка",
  "settings.destinationsCard.off": "Выкл.",
  "settings.destinationsCard.uploadNewest":
    "Отправить последнюю резервную копию в {name}",
  "settings.destinationsCard.backupsOn": "Резервные копии на {name}",
  "settings.destinationsCard.edit": "Изменить {name}",
  "settings.destinationsCard.remove": "Удалить {name}",
  "settings.destinationsCard.removeTitle": "Удалить {name}?",
  "settings.destinationsCard.removeButton": "Удалить место назначения",
  "settings.destinationsCard.removeBody":
    "Gonzo перестанет копировать туда резервные копии. Копии, уже сохранённые в месте назначения, не удаляются.",
  "settings.destinationEditor.step.connect": "Подключение и вход",
  "settings.destinationEditor.step.write": "Запись тестового файла",
  "settings.destinationEditor.step.read": "Чтение обратно",
  "settings.destinationEditor.step.delete": "Удаление",
  "settings.destinationEditor.hostKeyFirst":
    "Сначала проверьте подключение: показанный им ключ хоста будет закреплён.",
  "settings.destinationEditor.added": "Место назначения добавлено",
  "settings.destinationEditor.savedToast": "Место назначения сохранено",
  "settings.destinationEditor.addTitle": "Добавить место назначения",
  "settings.destinationEditor.editTitle": "Изменение места назначения · {name}",
  "settings.destinationEditor.couldNotSave":
    "Не удалось сохранить место назначения",
  "settings.destinationEditor.name": "Название",
  "settings.destinationEditor.name.placeholder": "NAS, внешний бакет",
  "settings.destinationEditor.type": "Тип",
  "settings.destinationEditor.folder": "Папка",
  "settings.destinationEditor.folder.hint":
    "Для NFS смонтируйте экспорт в контейнер (том Docker или том Kubernetes) и выберите здесь точку монтирования",
  "settings.destinationEditor.host": "Хост",
  "settings.destinationEditor.port": "Порт",
  "settings.destinationEditor.share": "Общий ресурс",
  "settings.destinationEditor.domain": "Домен",
  "settings.destinationEditor.optional": "Необязательно",
  "settings.destinationEditor.userName": "Имя пользователя",
  "settings.destinationEditor.userName.ftpHint": "Пусто для анонимного входа",
  "settings.destinationEditor.dirInShare": "Каталог на общем ресурсе",
  "settings.destinationEditor.dir": "Каталог",
  "settings.destinationEditor.dir.hint": "Создаётся, если не существует",
  "settings.destinationEditor.signInWith": "Способ входа",
  "settings.destinationEditor.auth.password": "Пароль",
  "settings.destinationEditor.auth.key": "Закрытый ключ",
  "settings.destinationEditor.password": "Пароль",
  "settings.destinationEditor.password.stored":
    "Сохранён; введите новый, чтобы заменить",
  "settings.destinationEditor.keyPassphrase": "Парольная фраза ключа",
  "settings.destinationEditor.keyPassphrase.hint":
    "Только если ключ зашифрован",
  "settings.destinationEditor.privateKey": "Закрытый ключ",
  "settings.destinationEditor.privateKey.stored":
    "Сохранён; вставьте новый ключ, чтобы заменить",
  "settings.destinationEditor.privateKey.hint":
    "Хранится как секрет и больше не показывается",
  "settings.destinationEditor.pinned": "Закреплённый ключ хоста",
  "settings.destinationEditor.forget": "Забыть",
  "settings.destinationEditor.notPinned":
    "Ещё не закреплён. Проверьте подключение: ключ, который покажет сервер, будет закреплён, и любой другой ключ с этого момента отклоняется.",
  "settings.destinationEditor.security": "Защита",
  "settings.destinationEditor.tls.none": "Нет (обычный FTP)",
  "settings.destinationEditor.tls.explicit": "Явный TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "Неявный TLS (FTPS, порт 990)",
  "settings.destinationEditor.tls.plainHint":
    "Обычный FTP передаёт пароль в открытом виде",
  "settings.destinationEditor.tls.checkedHint":
    "Сертификат проверяется по системным корневым сертификатам",
  "settings.destinationEditor.endpoint": "Конечная точка",
  "settings.destinationEditor.endpoint.hint":
    "Пусто для AWS. У MinIO, Backblaze B2, Wasabi и Cloudflare R2 она своя",
  "settings.destinationEditor.region": "Регион",
  "settings.destinationEditor.region.hint": "auto для Cloudflare R2",
  "settings.destinationEditor.bucket": "Бакет",
  "settings.destinationEditor.prefix": "Префикс",
  "settings.destinationEditor.prefix.hint":
    "Копии сохраняются под этим префиксом ключа",
  "settings.destinationEditor.accessKey": "Ключ доступа",
  "settings.destinationEditor.secretKey": "Секретный ключ",
  "settings.destinationEditor.pathStyle": "Адресация в стиле пути",
  "settings.destinationEditor.address": "Адрес",
  "settings.destinationEditor.address.hint":
    "Коллекция, в которой хранятся копии; создаётся, если отсутствует",
  "settings.destinationEditor.certPin": "Закрепление сертификата",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 сертификата сервера",
  "settings.destinationEditor.certPin.hint":
    "Необязательно: доверять только этому сертификату, для сервера с самоподписанным",
  "settings.destinationEditor.skipVerify": "Не проверять сертификат",
  "settings.destinationEditor.skipVerify.hint":
    "Тогда любой в сети сможет читать трафик",
  "settings.destinationEditor.keepNewest": "Хранить последние",
  "settings.destinationEditor.noLimit": "Без ограничения",
  "settings.destinationEditor.keepNewest.hint": "Копий",
  "settings.destinationEditor.keepFor": "Хранить",
  "settings.destinationEditor.keepFor.hint":
    "Дней. Если заданы оба параметра, копия хранится, пока её сохраняет любой из них",
  "settings.destinationEditor.retention.proxy":
    "Очистка удаляет там только собственные файлы резервных копий Gonzo, но никогда не последнюю копию и не копию, сделанную перед обновлением. Это место назначения работает через исходящий прокси.",
  "settings.destinationEditor.retention.folder":
    "Очистка удаляет там только собственные файлы резервных копий Gonzo, но никогда не последнюю копию и не копию, сделанную перед обновлением. В папку запись идёт напрямую.",
  "settings.destinationEditor.retention.direct":
    "Очистка удаляет там только собственные файлы резервных копий Gonzo, но никогда не последнюю копию и не копию, сделанную перед обновлением. Это место назначения подключается напрямую; исходящий прокси не применяется.",
  "settings.destinationEditor.enabled": "Включено",
  "settings.destinationEditor.beforeUpgrade":
    "Отправлять также копию, сделанную перед обновлением",
  "settings.destinationEditor.testing": "Проверка…",
  "settings.destinationEditor.testConnection": "Проверить подключение",
  "settings.destinationEditor.testResult": "Результат проверки подключения",
  "settings.destinationEditor.works":
    "Место назначения работает: тестовый файл записан, прочитан обратно и удалён.",
  "settings.destinationEditor.hostKeyPinned": "Ключ хоста {key} закреплён.",
  "settings.destinationEditor.hostKeyShown": "Ключ хоста {key}.",
  "settings.destinationEditor.hostKeyChanged": "Ключ хоста сервера изменился",
  "settings.destinationEditor.hostKeyChanged.body":
    "Сервер предъявил ключ, отличный от закреплённого. Если вы переустанавливали сервер, закрепите новый ключ; иначе подключение, возможно, перехватывают.",
  "settings.destinationEditor.pinNewKey": "Закрепить новый ключ",
  "settings.destinationEditor.certNotTrusted":
    "Сертификат не является доверенным",
  "settings.destinationEditor.certNotTrusted.body":
    "SHA-256 сертификата сервера: {fingerprint}. Если это тот, что вы ожидаете, закрепите его, чтобы доверять ему.",
  "settings.destinationEditor.pinCert": "Закрепить этот сертификат",
  "settings.downloadsPane.couldNotLoad": "Не удалось загрузить",
  "settings.downloadsPane.couldNotLoadLimit": "Не удалось загрузить лимит",
  "settings.downloadsPane.limitError":
    "Введите число, 0 или больше. 0 означает отсутствие лимита.",
  "settings.downloadsPane.limitRemoved": "Лимит пропускной способности снят",
  "settings.downloadsPane.limitSaved": "Лимит пропускной способности сохранён",
  "settings.downloadsPane.bandwidth.title": "Лимит пропускной способности",
  "settings.downloadsPane.bandwidth.description":
    "Максимум, который могут использовать все загрузки вместе. Правило расписания или кнопка паузы меняют его на время; расписание снова вступает в силу в своё следующее время.",
  "settings.downloadsPane.bandwidth.save":
    "Сохранить лимит пропускной способности",
  "settings.speedLimits.title": "Лимиты по протоколам",
  "settings.speedLimits.description":
    "У каждого протокола может быть свой лимит в пределах глобального лимита выше, который действует на все протоколы вместе: более высокий лимит снижается до него, а протокол без лимита им ограничивается. Отдача BitTorrent не является загрузкой, поэтому глобальный лимит её не ограничивает. 0 означает без лимита.",
  "settings.speedLimits.alt": "{name}, альтернативный",
  "settings.speedLimits.altGlobal": "Глобальный лимит, альтернативный",
  "settings.speedLimits.altOn": "Альтернативные скорости",
  "settings.speedLimits.altOn.hint":
    "Пока они включены, альтернативные значения заменяют обычные там, где заданы (больше 0). Правило расписания может включать их на часть суток.",
  "settings.speedLimits.hint": "Относится ко всем значениям выше.",
  "settings.speedLimits.save": "Сохранить лимиты по протоколам",
  "settings.speedLimits.saved": "Лимиты по протоколам сохранены",
  "settings.speedLimits.couldNotLoad":
    "Не удалось загрузить лимиты по протоколам",
  "settings.downloadsPane.limit": "Лимит",
  "settings.downloadsPane.limit.hint": "0 означает отсутствие лимита.",
  "settings.downloadsPane.unit": "Единица",
  "settings.downloadsPane.cancelSaved": "Поведение при отмене сохранено",
  "settings.downloadsPane.cancel.title": "При отмене загрузки",
  "settings.downloadsPane.cancel.save": "Сохранить поведение при отмене",
  "settings.downloadsPane.files": "Загруженные файлы",
  "settings.downloadsPane.files.hint":
    "Применяется, если запрос на отмену не задаёт выбор. Завершённые загрузки не затрагиваются никогда.",
  "settings.downloadsPane.files.retain": "Оставлять уже загруженные файлы",
  "settings.downloadsPane.files.delete": "Удалять уже загруженные файлы",
  "settings.downloadsPane.delayError":
    "Введите целое число минут от 0 до 1440.",
  "settings.downloadsPane.delayOff":
    "Совсем новые публикации больше не задерживаются",
  "settings.downloadsPane.delaySaved": "Задержка распространения сохранена",
  "settings.downloadsPane.delay.title": "Задерживать совсем новые публикации",
  "settings.downloadsPane.delay.description":
    "Задание, самая новая статья которого опубликована менее указанного времени назад, ждёт в очереди, чтобы до начала загрузки статья появилась на всех серверах. В очереди видно, когда оно начнётся. «Принудительный приоритет» и «Принудительный запуск» пропускают ожидание.",
  "settings.downloadsPane.delay.save": "Сохранить задержку распространения",
  "settings.downloadsPane.delay": "Задержка распространения (минуты)",
  "settings.downloadsPane.delay.hint": "0 ничего не задерживает",
  "settings.downloadsPane.jobsError": "Введите целое число от 1 до 8.",
  "settings.downloadsPane.jobsSaved": "Число одновременных заданий сохранено",
  "settings.downloadsPane.jobs.title": "Одновременно загружаемые задания",
  "settings.downloadsPane.jobs.description":
    "Сколько заданий загружается одновременно, в порядке очереди. Учитываются только задания, использующие соединения: задание, не получившее никаких данных в течение нескольких секунд, считается застрявшим и не учитывается, пока снова не начнёт получать. Поэтому всегда работает до этого числа продуктивных заданий. Каким бы ни было число, следующее задание запускается и само, когда соединения сервера простаивают несколько секунд, потому что выполняемым заданиям больше нечего с него получать, так что медленное или застрявшее задание никогда не блокирует очередь. Лимиты соединений сервера действуют на все задания вместе, и первое в очереди задание получает соединения раньше.",
  "settings.downloadsPane.jobs.save": "Сохранить число одновременных заданий",
  "settings.downloadsPane.jobs": "Одновременно загружаемые задания",
  "settings.downloadsPane.jobs.hint": "От 1 до 8; по умолчанию 1",
  "settings.downloadsPane.hopelessSaved": "Сохранено",
  "settings.downloadsPane.hopeless.title": "Задания, которые не завершить",
  "settings.downloadsPane.hopeless.description":
    "Если на каждом сервере отсутствует больше статей, чем могут восстановить данные восстановления задания, оно останавливается и сразу завершается ошибкой, не загружая остальное. Уже загруженные файлы сохраняются для повторной попытки.",
  "settings.downloadsPane.hopeless":
    "Завершать ошибкой задания, которые не завершить",
  "settings.downloadsPane.hopeless.hint":
    "По умолчанию включено, как fail_hopeless_jobs в SABnzbd. До 5 отсутствующих статей никогда не останавливают задание.",
  "settings.downloadsPane.wholeError": "Введите целое число, 0 или больше.",
  "settings.downloadsPane.retentionSaved": "Срок хранения истории сохранён",
  "settings.downloadsPane.retention.title": "Срок хранения истории",
  "settings.downloadsPane.retention.description":
    "Старые записи автоматически удаляются из истории. Загруженные файлы в папке завершённых не удаляются никогда. 0 сохраняет всё.",
  "settings.downloadsPane.retention.save": "Сохранить срок хранения истории",
  "settings.downloadsPane.keepDays": "Хранить записи (дней)",
  "settings.downloadsPane.keepDays.hint": "Более старые удаляются",
  "settings.downloadsPane.keepCount": "Хранить не более (записей)",
  "settings.downloadsPane.keepCount.hint":
    "Сначала удаляются самые старые записи",
  "settings.downloadsPane.web.title": "Загрузка веб-файлов",
  "settings.downloadsPane.web.description":
    "Ссылки, добавленные как веб-файлы, скачиваются по HTTP или HTTPS, в несколько частей одновременно, если сервер это позволяет. Ограничение пропускной способности выше действует и на них.",
  "settings.downloadsPane.web.save": "Сохранить настройки веб-файлов",
  "settings.downloadsPane.web.saved": "Настройки веб-файлов сохранены",
  "settings.downloadsPane.web.conns": "Соединений на хост",
  "settings.downloadsPane.web.conns.hint":
    "Одновременно открытых к одному хосту, для всех заданий вместе.",
  "settings.downloadsPane.web.connsError": "Введите целое число от 1 до 16.",
  "settings.downloadsPane.sites.title": "Входы на сайты с веб-файлами",
  "settings.downloadsPane.sites.description":
    "Заголовки и cookie, которые отправляются на сайт при скачивании с него веб-файла, например заголовок Authorization. Они уходят только на этот сайт. Здесь они показаны скрытыми; скрытие — это не шифрование.",
  "settings.downloadsPane.sites.none":
    "Ни у одного сайта нет данных для входа.",
  "settings.downloadsPane.sites.summary":
    "Заголовки: {headers} · Cookie: {cookie, select, yes {задан} other {нет}}",
  "settings.downloadsPane.sites.remove": "Удалить",
  "settings.downloadsPane.sites.removeAria":
    "Удалить данные для входа на {host}",
  "settings.downloadsPane.sites.removed": "Данные для входа удалены",
  "settings.downloadsPane.sites.saved": "Данные для входа сохранены",
  "settings.downloadsPane.sites.host": "Сайт",
  "settings.downloadsPane.sites.host.hint":
    "Имя хоста, например files.example.org, с портом, если он не стандартный. Повторное сохранение сайта заменяет его данные для входа.",
  "settings.downloadsPane.sites.hostError": "Введите имя хоста сайта.",
  "settings.downloadsPane.sites.headers": "Заголовки",
  "settings.downloadsPane.sites.headers.hint":
    "По одному в строке, в виде Имя: значение",
  "settings.downloadsPane.sites.headerError":
    "Пишите каждый заголовок в виде Имя: значение.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Например, session=abc123",
  "settings.downloadsPane.sites.save": "Сохранить данные для входа",
  "settings.debridRules.title": "Правила маршрутизации",
  "settings.debridRules.description":
    "Правила по порядку решают, куда пойдёт загрузка. Действует первое подходящее правило; загрузка, под которую не подходит ни одно правило, следует настройке своей категории.",
  "settings.debridRules.none":
    "Правил пока нет. Каждая загрузка следует настройке своей категории.",
  "settings.debridRules.matchesAll": "Подходит для любой загрузки",
  "settings.debridRules.off": "выкл.",
  "settings.debridRules.up": "Вверх",
  "settings.debridRules.down": "Вниз",
  "settings.debridRules.edit": "Изменить",
  "settings.debridRules.remove": "Удалить",
  "settings.debridRules.upAria": "Переместить правило {name} вверх",
  "settings.debridRules.downAria": "Переместить правило {name} вниз",
  "settings.debridRules.editAria": "Изменить правило {name}",
  "settings.debridRules.removeAria": "Удалить правило {name}",
  "settings.debridRules.add": "Добавить правило",
  "settings.debridRules.formAria": "Правило маршрутизации",
  "settings.debridRules.name": "Название",
  "settings.debridRules.nameError": "Дайте правилу название.",
  "settings.debridRules.numberError": "Размеры и ожидания — числа не меньше 0.",
  "settings.debridRules.enabled": "Правило включено",
  "settings.debridRules.categories": "Категории",
  "settings.debridRules.list.hint": "Через запятую. Пусто подходит ко всему.",
  "settings.debridRules.minSize": "Наименьший размер (ГиБ)",
  "settings.debridRules.maxSize": "Наибольший размер (ГиБ)",
  "settings.debridRules.size.hint":
    "Пусто или 0 — без ограничения. Загрузка с неизвестным размером не подходит под ограничение размера.",
  "settings.debridRules.indexers": "Индексаторы или ленты",
  "settings.debridRules.trackers": "Трекеры",
  "settings.debridRules.trackers.hint":
    "Имена хостов через запятую; поддомен тоже подходит.",
  "settings.debridRules.kinds": "Вид загрузки",
  "settings.debridRules.kind.torrent_file": "Файл .torrent",
  "settings.debridRules.kind.magnet": "Magnet-ссылка",
  "settings.debridRules.kind.hoster_link": "Ссылка на файлообменник",
  "settings.debridRules.send": "Отправлять в",
  "settings.debridRules.send.follow": "Аккаунт категории",
  "settings.debridRules.send.accounts": "Эти аккаунты debrid",
  "settings.debridRules.send.direct": "Без аккаунта debrid (напрямую)",
  "settings.debridRules.account": "Аккаунт {n}",
  "settings.debridRules.noAccount": "Нет",
  "settings.debridRules.onlyCached": "Только если в кэше",
  "settings.debridRules.onlyCached.hint":
    "Использовать аккаунт только для того, что есть в кэше сервиса; остальное идёт по шагам ниже или к клиенту BitTorrent.",
  "settings.debridRules.routes": "Шаги",
  "settings.debridRules.routes.follow": "Шаги категории",
  "settings.debridRules.wait":
    "Наибольшее ожидание элемента, которого нет в кэше (минуты)",
  "settings.debridRules.wait.hint":
    "После этого задача переходит к следующему шагу или завершается ошибкой, если шагов не осталось. При 0 действует значение по умолчанию ниже.",
  "settings.debridRules.saveRule": "Сохранить правило",
  "settings.debridRules.cancel": "Отмена",
  "settings.debridRules.saved": "Правила маршрутизации сохранены",
  "settings.debridRules.defaultWait":
    "Максимальное ожидание по умолчанию (минуты)",
  "settings.debridRules.defaultWait.hint":
    "Для элемента, который сервису нужно скачать самому. При 0 ждём столько, сколько потребуется сервису.",
  "settings.debridRules.saveWait": "Сохранить ожидание по умолчанию",
  "settings.debridRules.testTitle": "Проверить пример загрузки",
  "settings.debridRules.sample.category": "Пример категории",
  "settings.debridRules.sample.size": "Пример размера (ГиБ)",
  "settings.debridRules.sample.indexer": "Пример индексатора",
  "settings.debridRules.sample.tracker": "Пример трекера",
  "settings.debridRules.test": "Проверить правила",
  "settings.debridRules.testBad": "Не удалось проверить правила",
  "settings.debridRules.result.rule": "Правило {position}: {name}",
  "settings.debridRules.result.category":
    "Ни одно правило не подходит: действует настройка категории.",
  "settings.debridRules.result.none":
    "Ни одно правило не подходит, и аккаунт debrid не применяется.",
  "settings.debridRules.result.accounts": "Аккаунты: {list}",
  "settings.debridRules.result.wait": "ждёт не дольше {minutes} мин",
  "settings.debridRules.cache.any": "Любой",
  "settings.debridRules.cache.cached": "В кэше",
  "settings.debridRules.cache.not_cached": "Не в кэше",
  "settings.debridRules.cache.unknown": "Невозможно определить",
  "settings.debridRules.route.debrid": "отправлено в сервис debrid",
  "settings.debridRules.route.torrent": "Клиент BitTorrent",
  "settings.debridRules.route.refuse": "отклонено",
  "settings.debrid.title": "Аккаунты debrid",
  "settings.debrid.description":
    "Сервис debrid получает торрент, magnet-ссылку или ссылку файлообменника на своей стороне и даёт Gonzo ссылки HTTPS для скачивания. Входящий порт не нужен, а другие участники никогда не видят ваш адрес. То, что вы скачиваете, остаётся вашей ответственностью и подчиняется условиям каждого сервиса.",
  "settings.debrid.none": "Аккаунтов debrid пока нет.",
  "settings.debrid.name": "Название",
  "settings.debrid.service": "Сервис",
  "settings.debrid.token": "API-токен",
  "settings.debrid.token.hint":
    "Скопируйте его на странице аккаунта в сервисе. Он хранится как секрет: показывается скрытым, не попадает в журналы и диагностику, а в резервной копии содержится только в запечатанной записи.",
  "settings.debrid.nameError": "Введите название аккаунта.",
  "settings.debrid.tokenError": "Введите API-токен.",
  "settings.debrid.save": "Добавить аккаунт",
  "settings.debrid.saved": "Аккаунт debrid добавлен",
  "settings.debrid.removed": "Аккаунт debrid удалён",
  "settings.debrid.remove": "Удалить",
  "settings.debrid.removeAria": "Удалить аккаунт debrid {name}",
  "settings.debrid.test": "Проверить",
  "settings.debrid.testAria": "Проверить аккаунт debrid {name}",
  "settings.debrid.testToken": "Проверить токен",
  "settings.debrid.testOk": "{service} принял токен",
  "settings.debrid.testBody": "Аккаунт {user}. {plan}",
  "settings.debrid.testPremium": "Premium до {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Нет активной подписки premium.",
  "settings.debrid.testBad": "Токен не принят",
  "settings.clientKeysBox.owner": "Принадлежит",
  "settings.clientKeysBox.owner.none": "Никому: глобальный ключ",
  "settings.clientKeysBox.owner.hint":
    "Задания, добавленные этим ключом, принадлежат этому пользователю, и ключ видит только его задания.",
  "settings.clientKeysBox.owner.noneHint":
    "Глобальный ключ видит все задания и добавляет задания от имени системы.",
  "settings.clientKeysBox.ownedBy": "Принадлежит {name}",
  "settings.torrentNet.title": "Сеть торрентов",
  "settings.torrentNet.description":
    "Откуда выходит торрент-трафик. Пиры и трекеры видят адрес, с которого он идёт. Привяжите его к интерфейсу VPN или прокси SOCKS5, чтобы ваш адрес не светился в рое; если этот путь упадёт, торренты сразу остановятся (kill switch).",
  "settings.torrentNet.mode": "Маршрут",
  "settings.torrentNet.mode.direct": "Маршрут по умолчанию (адрес виден)",
  "settings.torrentNet.mode.interface": "Сетевой интерфейс (VPN)",
  "settings.torrentNet.mode.socks5": "Прокси SOCKS5",
  "settings.torrentNet.directWarning":
    "Торрент-трафик идёт по маршруту по умолчанию этой машины и раскрывает её адрес каждому пиру и трекеру. Выберите интерфейс или прокси либо запустите Gonzo за контейнером VPN.",
  "settings.torrentNet.interface": "Интерфейс",
  "settings.torrentNet.interface.choose": "Выберите интерфейс",
  "settings.torrentNet.interface.up": "работает",
  "settings.torrentNet.interface.down": "выключен",
  "settings.torrentNet.interface.saved": "{name} (здесь не найден)",
  "settings.torrentNet.interface.hint":
    "Сокеты, соединения с пирами, DHT и трекеры привязываются к адресу этого интерфейса. Если он упадёт или потеряет адрес, торренты остановятся.",
  "settings.torrentNet.proxy": "Адрес SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Пиры и HTTP-трекеры идут через прокси. DHT, uTP и UDP-трекеры выключены, и в этом режиме ничто не слушает входящие соединения. Пароль хранится как секрет и показывается скрытым.",
  "settings.torrentNet.status.direct":
    "Торрент-трафик идёт по маршруту по умолчанию (адрес виден).",
  "settings.torrentNet.status.up": "Привязано к {route}.",
  "settings.torrentNet.status.down":
    "Kill switch сработал: торренты приостановлены. {reason}. Они продолжатся сами, когда путь вернётся.",
  "settings.torrentNet.port": "Порт прослушивания",
  "settings.torrentNet.port.hint":
    "TCP и UDP, от 1024 до 65535. Пробросьте его сами на роутере или в VPN либо включите ниже автоматический проброс.",
  "settings.torrentNet.port.provisioned":
    "Задан переменной GONZO_TORRENT_PORT в контейнере. Опубликуйте этот порт с обеих сторон проброса, TCP и UDP (например, 51413:51413 и 51413:51413/udp); меняйте его там.",
  "settings.torrentNet.portMapping": "Пробрасывать порт через UPnP и NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "По умолчанию выключено. Только для маршрута по умолчанию; с интерфейсом или прокси не действует.",
  "settings.torrentNet.checkPort": "Проверить порт",
  "settings.torrentNet.check.listening":
    "Порт {port} открыт на этой машине: торрент-клиент слушает его.",
  "settings.torrentNet.check.free":
    "Порт {port} свободен и может быть использован. Клиент запускается с первым торрентом.",
  "settings.torrentNet.check.in_use": "Порт {port} занят другой программой.",
  "settings.torrentNet.check.no_listener":
    "В режиме SOCKS5 ничто не слушает, поэтому проверять нечего.",
  "settings.torrentNet.check.path_down":
    "Сетевой путь недоступен, поэтому ничто не привязано.",
  "settings.torrentNet.check.cannot_bind":
    "Порт {port} здесь нельзя привязать.",
  "settings.torrentNet.check.external":
    "Эта проверка не обращается к внешним сервисам, поэтому не может сказать, открыт ли порт из интернета. Для этого есть проверка из интернета.",
  "settings.torrentNet.check.inbound":
    "Замечено входящих соединений от пиров: {count}.",
  "settings.torrentNet.external": "Проверить из интернета",
  "settings.torrentNet.external.hint":
    "Просит внешний сервис подключиться к вашему порту. Ничего не отправляется, пока вы не нажмёте кнопку.",
  "settings.torrentNet.external.socks5":
    "Недоступно в режиме SOCKS5: ничто не прослушивается.",
  "settings.torrentNet.external.service": "Сервис проверки порта",
  "settings.torrentNet.external.service.hint":
    "Адрес внешнего сервиса, который подключается к вашему порту. {placeholder} обозначает место для порта. Пустое значение — по умолчанию.",
  "settings.torrentNet.external.confirm.title": "Проверить порт из интернета?",
  "settings.torrentNet.external.confirm.body":
    "Для проверки порта Gonzo просит {host}, внешний сервис, подключиться к вашему публичному адресу на порту {port}. {host} узнает ваш публичный адрес и этот порт. Запрос уходит тем же путём, что и торрент-трафик. Ничего не отправляется до вашего подтверждения; если сервис изменится, вас спросят снова.",
  "settings.torrentNet.external.confirm.ok": "Проверить через {host}",
  "settings.torrentNet.external.open":
    "Порт {port} открыт из интернета. Проверенный адрес: {address}.",
  "settings.torrentNet.external.closed":
    "Порт {port} закрыт из интернета. Проверенный адрес: {address}. Проверьте проброс портов на роутере или в VPN.",
  "settings.torrentNet.external.notTested": "Проверить не удалось: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "в режиме SOCKS5 ничто не прослушивается.",
  "settings.torrentNet.external.reason.path_down":
    "сетевой путь недоступен ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "ни один торрент не запущен, поэтому порт никто не занимает. Запустите торрент и повторите проверку.",
  "settings.torrentNet.external.reason.bad_url": "адрес сервиса непригоден.",
  "settings.torrentNet.external.reason.unreached":
    "не удалось связаться с {host}.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} дал ответ, который Gonzo не понимает.",
  "settings.torrentNet.save": "Сохранить сеть торрентов",
  "settings.torrentNet.saved": "Сеть торрентов сохранена",
  "settings.categoriesCard.seedRatio": "Лимит рейтинга раздачи",
  "settings.categoriesCard.seedRatio.hint":
    "Завершённые торренты этой категории прекращают раздачу при таком рейтинге (отдано / размер), и их копия для раздачи удаляется. 0 — без лимита; пустое поле следует настройке в разделе «Загрузки».",
  "settings.categoriesCard.seedRatio.error":
    "Введите рейтинг от 0 до 1000 или оставьте поле пустым",
  "settings.categoriesCard.seedMinutes": "Лимит времени раздачи (минуты)",
  "settings.categoriesCard.seedMinutes.hint":
    "Завершённые торренты этой категории прекращают раздачу через это время после публикации. 0 — без лимита; пустое поле следует настройке в разделе «Загрузки».",
  "settings.categoriesCard.seedMinutes.error":
    "Введите целое число минут или оставьте поле пустым",
  "settings.categoriesCard.seedFollow": "Настройка в разделе «Загрузки»",
  "settings.downloadsPane.seeding.title": "Раздача торрентов",
  "settings.downloadsPane.seeding.description":
    "Завершённый торрент публикуется, как любая загрузка, и продолжает отдавать из собственных файлов, пока не достигнет лимита; затем эти файлы удаляются. Опубликованная копия никогда не затрагивается. Категория может задать свои лимиты.",
  "settings.downloadsPane.seeding.enabled":
    "Продолжать раздавать завершённые торренты",
  "settings.downloadsPane.seeding.enabled.hint":
    "Выключено: завершённый торрент публикуется и останавливается.",
  "settings.downloadsPane.seeding.ratio": "Лимит рейтинга",
  "settings.downloadsPane.seeding.ratio.hint":
    "Остановить при таком рейтинге (отдано / размер). 0 — без лимита.",
  "settings.downloadsPane.seeding.minutes": "Лимит времени раздачи (минуты)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Остановить через это время после публикации. 0 — без лимита.",
  "settings.downloadsPane.seeding.save": "Сохранить настройки раздачи",
  "settings.downloadsPane.seeding.saved": "Настройки раздачи сохранены",
  "settings.downloadsPane.seeding.ratioError": "Введите рейтинг от 0 до 1000",
  "settings.downloadsPane.seeding.minutesError": "Введите целое число минут",
  "settings.debrid.state.ok": "Работает",
  "settings.debrid.state.unknown": "Ещё не проверен",
  "settings.debrid.state.refused": "Токен отклонён",
  "settings.debrid.state.expired": "Нет премиума",
  "settings.debrid.state.down": "Сервис сбоит",
  "settings.debrid.state.rateLimited": "Превышен лимит запросов",
  "settings.debrid.state.full": "Все слоты заняты",
  "settings.debrid.premiumUntil":
    "Премиум до {date}: {days, plural, one {остался # день} few {осталось # дня} many {осталось # дней} other {осталось # дня}}.",
  "settings.debrid.premiumEnded": "Премиум закончился {date}.",
  "settings.debrid.premiumNone": "Нет активного премиума.",
  "settings.debrid.premiumSoon": "Премиум скоро закончится",
  "settings.debrid.slotsUsed": "Занято слотов: {used} из {slots}",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# задание выполняется} few {# задания выполняются} many {# заданий выполняется} other {# задания выполняется}} на этом аккаунте",
  "settings.debrid.backoff":
    "Gonzo повторит попытку с этим аккаунтом в {time}.",
  "settings.debrid.errors": "Недавние ошибки",
  "settings.debrid.slots": "Слоты",
  "settings.debrid.slots.hint":
    "Сколько заданий может выполняться на этом аккаунте одновременно; 0 означает, что Gonzo лимит не задаёт. Заполненный аккаунт пропускается, когда категория с несколькими аккаунтами выбирает один из них.",
  "settings.debrid.slotsAria": "Слоты debrid-аккаунта {name}",
  "settings.debrid.slotsError": "Введите целое число от 0 до 1000.",
  "settings.categoriesCard.debrid.fallback": "Резервный аккаунт {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Задание идёт на первый аккаунт, который работает и имеет свободный слот. Если аккаунт откажет до начала загрузки, задание перейдёт на следующий.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Убрать этот резервный аккаунт",
  "settings.categoriesCard.debrid.fallback.add": "Добавить резервный аккаунт",
  "settings.categoriesCard.debrid.fallback.pick": "Выберите аккаунт",
  "settings.debrid.premiumUnknown":
    "Сервис не сообщает, когда закончится премиум.",
  "settings.panes.protocols": "Протоколы",
  "settings.panes.arr": "Sonarr и Radarr",
  "settings.panes.notify": "Уведомления и вебхуки",
} satisfies Record<keyof typeof settingsA, string>;
