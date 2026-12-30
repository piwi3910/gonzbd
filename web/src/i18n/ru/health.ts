import type { health } from "../en/health.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruHealth = {
  "shell.update.title": "Доступно обновление",
  "shell.update.reload": "Перезагрузить",
  "shell.update.body":
    "Новая версия Gonzo готова. Перезагрузите страницу, чтобы её использовать; загрузки продолжат выполняться.",
  "settings.appSection.install.installed":
    "Gonzo установлен на этом устройстве",
  "settings.appSection.install.ios":
    "Нажмите «Поделиться» в Safari, затем выберите «На экран “Домой”»",
  "settings.appSection.install.prompt":
    "Добавляет Gonzo в приложения этого устройства с собственным окном",
  "settings.appSection.installButton": "Установить приложение",
  "settings.appSection.install.started": "Gonzo устанавливается",
  "settings.appSection.install.failed": "Не удалось установить приложение",
  "diagnostics.health.title": "Состояние системы",
  "diagnostics.health.sub":
    "Настройки, которые конфликтуют, раскрывают данные или тормозят загрузки",
  "diagnostics.health.attention": "Требуют внимания: {count}",
  "diagnostics.health.ok": "Проблем нет",
  "diagnostics.health.checked": "Диск и часы проверены {ago}",
  "diagnostics.health.recheck": "Проверить снова",
  "diagnostics.health.checking": "Проверка…",
  "diagnostics.health.findings.aria": "Результаты проверки",
  "diagnostics.health.nothing": "Исправлять нечего. Проверено: {checks}.",
  "diagnostics.health.fine": "В порядке: {checks}.",
  "diagnostics.health.pending":
    "Проверки диска и часов ещё не выполнялись. Они завершаются в течение нескольких секунд после запуска.",
  "diagnostics.health.badge":
    "{count, plural, one {# проблема состояния} few {# проблемы состояния} many {# проблем состояния} other {# проблемы состояния}}",
  "diagnostics.health.badge.title":
    "Открыть проверки состояния системы в разделе «Диагностика»",
  "diagnostics.health.severity.info": "Примечание",
  "diagnostics.health.severity.warning": "Предупреждение",
  "diagnostics.health.severity.error": "Ошибка",
  "diagnostics.health.check.servers": "серверы",
  "diagnostics.health.check.servers_tls": "шифрование серверов",
  "diagnostics.health.check.servers_setup": "настройки серверов",
  "diagnostics.health.check.folders_writable": "запись в папки",
  "diagnostics.health.check.folders_distinct": "папки не пересекаются",
  "diagnostics.health.check.disk_speed": "скорость записи на диск",
  "diagnostics.health.check.folders_filesystem":
    "одна файловая система для публикации",
  "diagnostics.health.check.hardlinks_filesystem": "жёсткие ссылки",
  "diagnostics.health.check.connections_for_line": "соединения для канала",
  "diagnostics.health.check.clock": "часы",
  "diagnostics.health.check.tls_verify": "проверка сертификатов",
  "diagnostics.health.check.destinations_tls":
    "проверка сертификатов резервного копирования",
  "diagnostics.health.fix.servers": "Открыть серверы",
  "diagnostics.health.fix.storage": "Открыть настройки хранилища",
  "diagnostics.health.fix.pp": "Открыть настройки постобработки",
  "diagnostics.health.fix.backup": "Открыть места резервного копирования",
  "diagnostics.health.fix.general": "Открыть общие настройки",
  "diagnostics.health.fix.network": "Открыть настройки сети",
  "diagnostics.health.fix.speed": "Проверить скорость сервера",
  "diagnostics.health.folder.incomplete": "папка незавершённых загрузок",
  "diagnostics.health.folder.complete": "папка завершённых загрузок",
  "diagnostics.health.folder.temp": "временная папка",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} и {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# соединение} few {# соединения} many {# соединений} other {# соединения}}",
  "diagnostics.health.servers_none.title": "Серверы не настроены",
  "diagnostics.health.servers_none.detail":
    "Без сервера новостей ничего не загрузить. Добавьте сервер вашего провайдера Usenet.",
  "diagnostics.health.servers_all_off.title": "Ни один сервер не включён",
  "diagnostics.health.servers_all_off.detail":
    "Все серверы выключены или без соединений, поэтому задания в очереди не могут загружаться.",
  "diagnostics.health.servers_only_fallback.title":
    "Включены только резервные серверы",
  "diagnostics.health.servers_only_fallback.detail":
    "Резервные серверы запрашиваются только за статьями, которые не смогли предоставить основные. Включите или добавьте основной сервер.",
  "diagnostics.health.servers_no_tls.title": "Не все серверы используют TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {подключается} few {подключаются} many {подключаются} other {подключаются}} без TLS, поэтому имя пользователя, пароль и все статьи передаются по сети в открытом виде. Включите TLS и используйте TLS-порт провайдера, часто 563.",
  "diagnostics.health.server_no_username.title":
    "У сервера нет имени пользователя",
  "diagnostics.health.server_no_username.detail":
    "У {names} {count, plural, one {нет} few {нет} many {нет} other {нет}} имени пользователя. Большинство провайдеров его требуют; без него подключение обычно не удаётся.",
  "diagnostics.health.server_few_connections.title":
    "Сервер допускает мало соединений",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {допускает} few {допускают} many {допускают} other {допускают}} меньше {limit} соединений. Для небольшого лимита это правильно; при большем лимите увеличьте значение, чтобы канал использовался полностью. Потолок не является целью: сколько соединений использовать, решает Gonzo.",
  "diagnostics.health.server_low_retention.title":
    "У сервера малый срок хранения",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {настроен} few {настроены} many {настроены} other {настроены}} на срок хранения менее {days} дн. Если пропуск не включён, это число лишь упорядочивает серверы, но более старых публикаций там, скорее всего, нет.",
  "diagnostics.health.backup_no_verify.title":
    "Место резервного копирования не проверяет свой сертификат",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {принимает} few {принимают} many {принимают} other {принимают}} любой сертификат, поэтому любой на пути передачи может прочитать или подменить отправленные туда копии. Закрепите отпечаток сертификата или используйте сертификат, которому доверяет система, и снова включите проверку.",
  "diagnostics.health.tls_verify_off.title": "Проверка сертификатов отключена",
  "diagnostics.health.tls_verify_off.detail":
    "Сертификаты не проверяются для {names} (Настройки, Сеть). Кто-то на пути может прочитать или подменить эти вызовы. Закрепите сертификат цели или установите доверенный и снова включите проверку.",
  "diagnostics.health.folders_overlap.title": "Папки пересекаются",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: это одна и та же папка, или одна лежит внутри другой. Очистка одной может затронуть файлы другой; выделите каждой отдельную папку.",
  "diagnostics.health.folder_unwritable.title": "В папку нельзя записывать",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Задания не могут там загружаться или публиковаться. Проверьте, что папка существует и пользователю Gonzo разрешена запись.",
  "diagnostics.health.folder_very_slow.title":
    "Очень медленная запись: {folder}",
  "diagnostics.health.folder_very_slow.detail":
    "Короткая синхронная запись в {path} шла со скоростью {rate}. Быстрее загрузки записываться не смогут. Укажите папку на локальном диске или SSD; обычная причина: сетевая папка или SD-карта.",
  "diagnostics.health.folder_slow.title": "Медленная запись: {folder}",
  "diagnostics.health.folder_slow.detail":
    "Короткая синхронная запись в {path} шла со скоростью {rate}. Если загрузки остаются ниже скорости канала, запустите проверку диска на странице «Диагностика».",
  "diagnostics.health.folder_slow.detailLine":
    "Короткая синхронная запись в {path} шла со скоростью {rate}, а измеренная скорость канала равна {line}. Если загрузки остаются ниже скорости канала, запустите проверку диска на странице «Диагностика».",
  "diagnostics.health.folders_split_filesystem.title":
    "Папки незавершённых и завершённых загрузок находятся на разных файловых системах",
  "diagnostics.health.folders_split_filesystem.detail":
    "Завершённые задания нельзя переместить на место простым переименованием. Gonzo копирует их, проверяет копию и затем публикует, на что уходит больше времени и примерно на одно задание больше свободного места. Разместите обе папки на одной файловой системе, чтобы публиковать переименованием.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Жёсткие ссылки включены, но папки находятся на разных файловых системах",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Для жёстких ссылок на проверенные файлы в выходной папке обе папки должны быть на одной файловой системе, поэтому настройка здесь ничего не делает ({error}). Разместите папки на одной файловой системе или выключите жёсткие ссылки.",
  "diagnostics.health.connections_too_few.title":
    "Слишком мало соединений для скорости канала",
  "diagnostics.health.connections_too_few.detail":
    "Измеренная скорость канала: {line}. При разрешённых {total} и {basis} для её заполнения нужно около {need}. Увеличьте лимит, если провайдер даёт больше, или смиритесь с тем, что загрузки останутся ниже скорости канала.",
  "diagnostics.health.connections_too_few.assumed":
    "если считать, что одно соединение передаёт около {rate} (предположение; проверка скорости сервера измеряет это)",
  "diagnostics.health.connections_too_few.measured":
    "проверка сервера показала около {rate} на соединение",
  "diagnostics.health.clock_unknown.title": "Не удалось сравнить часы",
  "diagnostics.health.clock_unknown.detail":
    "Ни один сервер и ни один веб-адрес не ответил со своим временем ({error}), поэтому часы не проверялись.",
  "diagnostics.health.clock_off.title": "Часы идут неточно",
  "diagnostics.health.clock_far_off.title": "Часы сильно расходятся",
  "diagnostics.health.clock.detailAhead":
    "Часы этого компьютера опережают {source} на {offset}. От них зависят сертификаты, расписания и даты элементов RSS; настройте синхронизацию времени (NTP) на хосте.",
  "diagnostics.health.clock.detailBehind":
    "Часы этого компьютера отстают от {source} на {offset}. От них зависят сертификаты, расписания и даты элементов RSS; настройте синхронизацию времени (NTP) на хосте.",
  "diagnostics.speed.title": "Проверки скорости",
  "diagnostics.speed.sub":
    "Измеряют сервер, диски и сеть по запросу. Одновременно выполняется одна проверка, каждая ограничена по времени и объёму, и каждую можно отменить.",
  "diagnostics.speed.running": "Выполняется",
  "diagnostics.speed.idle": "Простаивает",
  "diagnostics.speed.cancel": "Отменить проверку",
  "diagnostics.speed.pause": "Приостановить загрузки на время проверки",
  "diagnostics.speed.pause.hint":
    "Загрузки продолжатся после её окончания. Если выключено, ничего не приостанавливается, а в цифры входит то, что используют идущие загрузки.",
  "diagnostics.speed.running.server": "Загрузка статей с сервера…",
  "diagnostics.speed.running.disk": "Запись в папки…",
  "diagnostics.speed.running.network": "Загрузка тестового файла…",
  "diagnostics.speed.running.serverPaused":
    "Загрузка статей с сервера (загрузки приостановлены)…",
  "diagnostics.speed.running.diskPaused":
    "Запись в папки (загрузки приостановлены)…",
  "diagnostics.speed.running.networkPaused":
    "Загрузка тестового файла (загрузки приостановлены)…",
  "diagnostics.speed.server.title": "Сервер новостей",
  "diagnostics.speed.server.note":
    "Подключается как при проверке соединения, затем загружает до 40 статей недавнего задания по числу соединений до 4, не дольше 10 секунд.",
  "diagnostics.speed.server.pick": "Сервер",
  "diagnostics.speed.server.off": "{name} (выкл.)",
  "diagnostics.speed.server.test": "Проверить сервер",
  "diagnostics.speed.disk.title": "Диски",
  "diagnostics.speed.disk.note":
    "Записывает и синхронизирует до 32 МБ во временный файл в папке незавершённых и в папке завершённых загрузок, затем удаляет его.",
  "diagnostics.speed.disk.test": "Проверить диски",
  "diagnostics.speed.network.title": "Сеть",
  "diagnostics.speed.network.note":
    "Загружает публичный тестовый файл через исходящий прокси, не более 64 МБ. Оставьте адрес пустым, чтобы пропустить эту проверку.",
  "diagnostics.speed.network.url": "Адрес тестового файла",
  "diagnostics.speed.network.url.none":
    "Адрес не задан: проверка сети пропущена.",
  "diagnostics.speed.network.test": "Проверить сеть",
  "diagnostics.speed.network.skipped":
    "Адрес тестового файла не задан, поэтому проверка сети пропущена. Введите адрес файла для загрузки или не включайте эту проверку.",
  "diagnostics.speed.state.done": "Готово",
  "diagnostics.speed.state.failed": "Не удалась",
  "diagnostics.speed.state.cancelled": "Отменена",
  "diagnostics.speed.state.skipped": "Пропущена",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, загрузки были приостановлены",
  "diagnostics.speed.kv.download": "Загрузка",
  "diagnostics.speed.kv.perConnection": "На соединение ({count})",
  "diagnostics.speed.kv.articles": "Статьи",
  "diagnostics.speed.kv.articlesValue": "{articles} за {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} за {seconds}, {size}, отсутствует: {missing}",
  "diagnostics.speed.kv.connect": "Подключение и вход",
  "diagnostics.speed.kv.write": "Запись, {folder}",
  "diagnostics.speed.kv.writeError": "запись невозможна: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, синхронизация {ms} мс",
  "diagnostics.speed.kv.firstByte": "Первый байт",
  "diagnostics.speed.kv.firstByteValue": "{ms} мс",
  "diagnostics.speed.kv.firstByteProxy": "{ms} мс, через {proxy}",
  "diagnostics.speed.kv.transferred": "Передано",
  "diagnostics.speed.kv.transferredValue": "{size} за {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} за {seconds} (остановлено на лимите)",
  "diagnostics.speed.seconds": "{seconds} с",
  "diagnostics.speed.running.http": "Загрузка по адресу…",
  "diagnostics.speed.running.httpPaused":
    "Загрузка по адресу (загрузки приостановлены)…",
  "diagnostics.speed.running.remote": "Чтение из удалённого источника…",
  "diagnostics.speed.running.remotePaused":
    "Чтение из удалённого источника (загрузки приостановлены)…",
  "diagnostics.speed.http.title": "Веб-адрес",
  "diagnostics.speed.http.note":
    "Загружает введённый адрес так же, как веб-загрузка: через её прокси, правила адресов и сохранённые учётные данные. Читает не более 64 МБ за 15 секунд, ничего не записывает и не входит в статистику. Адрес за вас не выбирается.",
  "diagnostics.speed.http.url": "Адрес для загрузки",
  "diagnostics.speed.http.test": "Проверить адрес",
  "diagnostics.speed.remote.title": "Удалённый источник",
  "diagnostics.speed.remote.note":
    "Читает самый большой файл в папке источника, не более 64 МБ за 15 секунд, используя одну из передач источника. Ничего не записывается и не входит в статистику.",
  "diagnostics.speed.remote.none": "Удалённые источники не настроены.",
  "diagnostics.speed.remote.pick": "Удалённый источник",
  "diagnostics.speed.remote.test": "Проверить источник",
  "diagnostics.speed.unsupported":
    "Для сервисов debrid и BitTorrent теста скорости нет: честный результат требует файла или раздачи, которые вы выбираете сами.",
  "diagnostics.speed.kv.target": "Проверено",
  "diagnostics.speed.note.no_articles":
    "Не нашлось статей для загрузки; измерено только соединение.",
  "diagnostics.speed.note.no_job":
    "В истории ещё нет задания со статьями, поэтому измерено только соединение. Добавьте задание и запустите проверку снова.",
  "diagnostics.speed.code.not_supported": "Для {protocol} теста скорости нет.",
  "diagnostics.speed.code.target_required": "Выберите, что проверять.",
  "diagnostics.speed.code.target_invalid":
    "Адрес должен быть адресом http или https.",
  "diagnostics.speed.code.no_such_target":
    "Этого сервера или источника больше нет.",
  "diagnostics.speed.code.invalid": "Запрос выполнить нельзя.",
  "diagnostics.speed.code.busy":
    "Проверка скорости уже выполняется. Дождитесь её окончания или отмените её.",
  "diagnostics.speed.code.slots_busy":
    "Загрузки заняли все соединения, которые разрешает этот протокол, поэтому проверка не запускалась. Повторите, когда они завершатся.",
  "diagnostics.speed.code.unavailable": "Эта проверка недоступна.",
  "diagnostics.speed.code.connect_failed": "Не удалось подключиться: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Не удалось загрузить ни одной статьи: {reason}.",
  "diagnostics.speed.code.fetch_failed": "Не удалось загрузить: {reason}.",
  "diagnostics.speed.code.http_status": "Сервер ответил кодом {status}.",
  "diagnostics.speed.code.empty": "Ничего не получено.",
  "diagnostics.speed.code.no_file":
    "В удалённом источнике нет файла для чтения.",
  "diagnostics.speed.code.failed": "Проверка не удалась.",
  "diagnostics.speed.reason.timeout": "время ожидания соединения истекло",
  "diagnostics.speed.reason.dns_failed": "имя хоста не найдено",
  "diagnostics.speed.reason.connection_refused": "соединение отклонено",
  "diagnostics.speed.reason.tls_failed":
    "не удалось установить защищённое соединение",
  "diagnostics.speed.reason.connection_lost": "соединение потеряно",
  "diagnostics.speed.reason.auth_failed": "вход отклонён",
  "diagnostics.speed.reason.blocked_address":
    "частные адреса заблокированы (см. настройки веб-загрузок)",
  "diagnostics.speed.reason.articles_missing":
    "на сервере больше нет этих статей",
  "diagnostics.speed.reason.failed": "произошла ошибка",
} satisfies Record<keyof typeof health, string>;
