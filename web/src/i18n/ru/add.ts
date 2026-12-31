import type { add } from "../en/add.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruAdd = {
  "add.toast.added":
    "В очередь добавлено: {count, plural, one {# загрузка} few {# загрузки} many {# загрузок} other {# загрузки}}{paused, select, yes {, на паузе} other {}}{refused, plural, =0 {} one {; # NZB внутри архивов отклонён как дубликат} few {; # NZB внутри архивов отклонены как дубликаты} many {; # NZB внутри архивов отклонено как дубликаты} other {; # NZB внутри архивов отклонено как дубликаты}}.",
  "add.priority.force": "Принудительный",
  "add.priority.high": "Высокий",
  "add.priority.normal": "Обычный",
  "add.priority.low": "Низкий",
  "add.pp.downloadOnly": "Только загрузка",
  "add.pp.repairOnly": "Только восстановление",
  "add.pp.repairExtract": "Восстановление и распаковка",
  "add.pp.repairExtractDelete": "Восстановление, распаковка и удаление архивов",
  "add.ppWords.downloadOnly": "только загрузка",
  "add.ppWords.repair": "восстановление",
  "add.ppWords.repairExtract": "восстановление, распаковка",
  "add.ppWords.repairExtractDelete": "восстановление, распаковка, удаление",
  "add.dup.alreadyDownloaded": "Уже загружено {when}",
  "add.dup.alreadyQueued": "Уже в очереди",
  "add.dup.byHash": "по хешу NZB",
  "add.dup.byName": "по имени",
  "add.dup.whenToday": "сегодня в {time}",
  "add.dup.whenOn": "{date}",
  "add.dup.matchesHistory":
    "{name} совпадает с заданием, завершённым {when} ({how}).",
  "add.dup.matchesQueue":
    "{name} совпадает с заданием {job}, которое в очереди ({how}).",
  "add.smart.action.refuse":
    "добавлен как обычно, так как отклоняются только точные копии",
  "add.smart.action.allow": "добавлен с пометкой, указывающей оригинал",
  "add.smart.action.pause": "добавлен на паузе, пока вы не решите",
  "add.smart.action.fail": "не загружен: добавлен как неудавшийся",
  "add.smart.action.backup":
    "добавлен на паузе; запустится, если оригинал не загрузится",
  "add.smart.inHistory": "в истории",
  "add.smart.inQueue": "в очереди",
  "add.smart.note":
    "Тот же релиз ({detail}), что и {job} ({where}). Он будет {action}.",
  "add.dialog.tooMany":
    "В одном запросе не больше {max} файлов и URL; поместится ещё {room}.",
  "add.dialog.urlEmpty":
    "Введите по одной ссылке в строке: URL http или https либо magnet-ссылку",
  "add.dialog.urlBad": "Это не URL и не magnet-ссылка: {url}",
  "add.dialog.descriptionEmpty":
    "Добавьте файлы и ссылки любого протокола: Usenet, BitTorrent, веб, удалённые файлы или debrid",
  "add.dialog.checking": "Проверка на дубликаты…",
  "add.dialog.ready":
    "Готово: {count, plural, one {# файл} few {# файла} many {# файлов} other {# файла}} · {size}",
  "add.dialog.categoryDefaultWith": "Категория по умолчанию: {level}",
  "add.dialog.categoryDefault": "Категория по умолчанию",
  "add.dialog.title": "Добавить загрузку",
  "add.kind.unsupportedNote":
    "Загрузки типа {kinds} пока не поддерживаются. Удалите их, чтобы добавить остальные.",
  "add.kind.notSupported": "Пока не поддерживается",
  "add.kind.remote": "Удалённый файл",
  "add.kind.viaDebrid": "{kind} через debrid",
  "add.row.debrid": "Отправить в сервис debrid",
  "add.row.debrid.hint":
    "Сервис debrid получает ссылку, торрент или magnet-ссылку на своей стороне, а Gonzo скачивает результат оттуда.",
  "add.row.sequential": "Скачивать по порядку",
  "add.row.sequential.hint":
    "Получает части по порядку, чтобы видео можно было смотреть во время загрузки. Это может быть медленнее.",
  "add.form.debrid": "Аккаунт debrid",
  "add.form.debrid.byCategory": "Как задано в категории",
  "add.form.debrid.hint":
    "Аккаунт, который получает то, что отправлено в debrid. Торренты категории, отправляющей их на аккаунт, идут туда без вопросов.",
  "add.kind.http": "Веб-файл",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Ссылка на файл, который не является NZB, например архив, образ диска или видео, сначала считается веб-файлом. Если это не так, переключите её в её строке.",
  "add.row.webFile": "Скачать как веб-файл",
  "add.row.webFile.hint": "Скачивает ссылку как есть, не читая её как NZB.",
  "add.row.checksumFor.aria": "Контрольная сумма {name}",
  "add.row.checksum.placeholder": "Контрольная сумма, необязательно (sha256:…)",
  "add.kind.torrent": "Торрент",
  "add.kind.nzbUrl": "NZB по URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Добавить на паузе",
  "add.dialog.addCount":
    "{count, plural, one {Добавить # загрузку} few {Добавить # загрузки} many {Добавить # загрузок} other {Добавить # загрузки}}",
  "add.dialog.couldNotAdd": "Не удалось добавить загрузки",
  "add.dropzone.browse": "выберите",
  "add.dropzone.files.aria": "Файлы для загрузки",
  "add.url.label": "URL и magnet-ссылки",
  "add.url.hint":
    "Одна ссылка на строку: веб-ссылка, magnet-ссылка, адрес файла .torrent или удалённый путь. Торрент сравнивается с заданиями по info hash, веб- или удалённая ссылка по адресу; ссылка на NZB только по имени, потому что она загружается при добавлении задания.",
  "add.url.add": "Добавить URL",
  "add.paste.name.placeholder": "вставлено",
  "add.list.aria": "Файлы для добавления",
  "add.row.couldNotCheck": "Не удалось проверить: {error}",
  "add.row.healthErrorAdd": "{error}. Его всё равно можно добавить.",
  "add.row.fetchedWhenAdded": "загрузится при добавлении",
  "add.row.entries":
    "{count, plural, one {# NZB, по одному заданию на каждый} few {# NZB, по одному заданию на каждый} many {# NZB, по одному заданию на каждый} other {# NZB, по одному заданию на каждый}}",
  "add.row.checking": "проверка…",
  "add.row.categoryGuess": "предполагаемая категория: {category}",
  "add.row.noGuess": "категория не определена",
  "add.row.categoryFor.aria": "Категория для {name}",
  "add.row.categorySame": "Та же ({category})",
  "add.row.categoryAuto": "Авто",
  "add.row.priorityFor.aria": "Приоритет для {name}",
  "add.row.priorityDefault": "По умолчанию",
  "add.row.entriesIn.aria": "NZB в {name}",
  "add.row.entryDuplicate": "дубликат задания из очереди или истории",
  "add.row.remove.aria": "Убрать файл {name}",
  "add.badge.checking": "Проверка",
  "add.badge.notNzb": "Не NZB",
  "add.badge.addingAgain": "Повторное добавление",
  "add.badge.repeated": "Повтор в этом списке",
  "add.badge.health": "Состояние {pct}",
  "add.badge.valid": "Корректный NZB",
  "add.dups.title":
    "{count, plural, one {# дубликат} few {# дубликата} many {# дубликатов} other {# дубликата}}",
  "add.dups.addAnyway": "Всё равно добавить",
  "add.dups.twice": "{name} встречается в списке дважды.",
  "add.dups.skippedOne":
    "Он будет пропущен, если не добавить его принудительно.",
  "add.dups.skippedMany":
    "Они будут пропущены, если не добавить их принудительно.",
  "add.forced.title":
    "{count, plural, one {Будет добавлен # дубликат} few {Будут добавлены # дубликата} many {Будут добавлены # дубликатов} other {Будут добавлены # дубликата}}",
  "add.forced.skip": "Пропустить",
  "add.forced.body": "Они добавляются, хотя такая загрузка уже есть.",
  "add.form.category": "Категория",
  "add.form.categoryAuto": "Авто по имени",
  "add.form.categoryHint": "Авто берёт предположение для каждого файла",
  "add.form.postProcessing": "Постобработка",
  "add.form.priority": "Приоритет",
  "add.form.password": "Пароль архива",
  "add.form.password.placeholder": "Пусто: пароль, указанный в NZB",
  "add.form.password.hint": "Также читается из тега {tag} в имени файла",
  "add.advanced.title": "Дополнительно",
  "add.advanced.meta":
    "{count, plural, one {# параметр} few {# параметра} many {# параметров} other {# параметра}}",
  "add.advanced.rename": "Переименовать задание",
  "add.advanced.renameMany":
    "Переименование действует, когда добавляется одна загрузка",
  "add.advanced.renameOne": "Оставьте пустым, чтобы использовать имя файла",
  "add.advanced.outputDir": "Своя папка результата",
  "add.advanced.outputDir.placeholder": "Папка категории",
  "add.advanced.outputDirUnder": "В {dir}; действует для каждого файла",
  "add.advanced.outputDirUnderComplete":
    "В папке завершённых; действует для каждого файла",
  "add.advanced.startPaused": "Запустить на паузе",
  "add.advanced.startPaused.hint":
    "Задания ждут в очереди, пока вы их не продолжите",
  "add.tabs.links": "Список ссылок",
  "add.links.label": "Ссылки",
  "add.links.hint":
    "По одной ссылке http или https в строке, не более {max}. Пустые строки и строки, начинающиеся с #, пропускаются. Каждая ссылка становится отдельным заданием с общими для всех параметрами ниже.",
  "add.links.file": "Выбрать файл .txt",
  "add.links.file.aria": "Текстовый файл со ссылками",
  "add.links.fileTooLarge": "Этот файл слишком велик для списка ссылок.",
  "add.links.fileUnreadable": "Не удалось прочитать файл.",
  "add.links.count":
    "{count, plural, one {# ссылка} few {# ссылки} many {# ссылок} other {# ссылки}}",
  "add.links.tooMany":
    "Ссылок: {count}; в списке не больше {max}. Разделите его на две части.",
  "add.links.description.empty": "Вставьте ссылки или выберите файл .txt",
  "add.links.description.ready":
    "Готово: {count, plural, one {# ссылка} few {# ссылки} many {# ссылок} other {# ссылки}}",
  "add.links.description.working":
    "Загрузка и проверка: {count, plural, one {# ссылка} few {# ссылки} many {# ссылок} other {# ссылки}}…",
  "add.links.description.done": "Добавлено: {added}, пропущено: {skipped}",
  "add.links.addCount":
    "{count, plural, one {Добавить # ссылку} few {Добавить # ссылки} many {Добавить # ссылок} other {Добавить # ссылки}}",
  "add.links.adding": "Добавление…",
  "add.links.back": "Назад к списку",
  "add.links.done": "Готово",
  "add.links.result.aria": "Результат по каждой ссылке",
  "add.links.summary":
    "{added, plural, =0 {Ничего не добавлено} one {Добавлено # задание} few {Добавлено # задания} many {Добавлено # заданий} other {Добавлено # задания}}; {skipped, plural, =0 {строк не пропущено} one {пропущена # строка} few {пропущено # строки} many {пропущено # строк} other {пропущено # строки}} (дубликатов: {duplicates}, некорректных: {invalid}, пока не поддерживаются: {unsupported}).",
  "add.links.status.added": "Добавлено",
  "add.links.status.duplicate": "Пропущено, дубликат",
  "add.links.status.duplicateAdded": "Добавлено, дубликат",
  "add.links.status.invalid": "Некорректная",
  "add.links.status.unsupported": "Пока не поддерживается",
  "add.links.unsupportedHint":
    "Для magnet-ссылок и файлов torrent нужен загрузчик торрентов или аккаунт debrid, который их принимает.",
  "add.links.dup.repeat": "Та же ссылка, что в одной из предыдущих строк",
  "add.links.dup.refuse": "Пропущено: копия {name}",
  "add.links.dup.allow": "Всё равно добавлено: копия {name}",
  "add.links.dup.pause": "Добавлено на паузе: копия {name}",
  "add.links.dup.fail": "Добавлено как неудавшееся: копия {name}",
  "add.links.dup.backup": "Добавлено как резерв для {name}",
  "add.share.title": "Передано в Gonzo",
  "add.share.body":
    "Ничего не добавится, пока вы не подтвердите это здесь. Сначала проверьте, что было передано.",
  "add.share.unsupported":
    "{count, plural, one {Пропущен # общий элемент} few {Пропущено # общих элемента} many {Пропущено # общих элементов} other {Пропущено # общего элемента}}: Gonzo принимает файлы NZB и torrent и ссылки http, https или magnet.",
  "add.share.empty":
    "Из полученного ничего не удалось добавить: Gonzo принимает файлы NZB и torrent и ссылки http, https или magnet.",
  "add.files.loadingFile": "Чтение списка файлов…",
  "add.files.loadingMagnet":
    "Ожидание списка файлов от роя. Это может занять до 3 минут.",
  "add.files.descriptionWaiting": "Ожидание списка файлов торрента…",
  "add.files.skip": "Добавить без выбора файлов",
  "add.files.skipped":
    "Файлы не выбираются: берутся все, кроме тех, которые исключают правила нежелательных расширений.",
  "add.files.held":
    "Сеть торрентов недоступна ({reason}), поэтому список файлов сейчас получить нельзя.",
  "add.files.timeout": "Список файлов от роя не пришёл вовремя.",
  "add.files.failed": "Не удалось прочитать список файлов: {error}",
  "add.files.fallback":
    "При добавлении берутся все файлы, кроме тех, которые исключают правила нежелательных расширений.",
  "add.files.retry": "Повторить",
  "add.files.selectAll": "Выбрать все",
  "add.files.selectNone": "Снять выбор",
  "add.files.summary":
    "Выбрано {selected} из {total, plural, one {# файла} few {# файлов} many {# файлов} other {# файла}} · {selectedSize} из {totalSize}",
  "add.files.none": "Выберите хотя бы один файл, чтобы добавить этот торрент.",
  "add.files.unwanted.block":
    "{count, plural, one {# файл не выбран} few {# файла не выбраны} many {# файлов не выбрано} other {# файла не выбрано}}, так как расширение есть в списке блокировки ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# файл не выбран} few {# файла не выбраны} many {# файлов не выбрано} other {# файла не выбрано}}, так как расширения нет в списке разрешённых ({extensions}): {names}",
  "add.files.show": "Показать {name}",
  "add.files.hide": "Скрыть {name}",
  "add.files.select.aria": "Выбрать {name}",
  "add.files.tree.aria": "Файлы {name}",
  "add.dup.byInfoHash": "по info hash",
  "add.dup.byUrl": "по адресу",
  "add.badge.ready": "Готово",
  "add.zone.title": "Перетащите файлы или вставьте что угодно",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · ссылки ftp, sftp, webdav и s3 · до {count} элементов",
  "add.zone.placeholder":
    "Вставьте ссылки, magnet-ссылки или NZB, по одной ссылке в строке",
  "add.modes.aria": "Другие способы добавить",
  "add.row.routeFor.aria": "Маршрут для {name}",
  "add.row.route": "Маршрут: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, если есть в кэше",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, даже если нет в кэше",
  "add.route.refuse": "Отклонить",
  "add.route.debrid": "Debrid",
  "add.route.http": "Загрузка из веба",
  "add.route.remote": "Удалённый источник",
  "add.routeCached.cached": "в кэше",
  "add.routeCached.not_cached": "нет в кэше",
  "add.routeCached.unknown": "кэш неизвестен",
  "add.routeReason.available": "Доступен",
  "add.routeReason.own_servers": "Ваши собственные серверы новостей",
  "add.routeReason.direct": "Загружается напрямую",
  "add.routeReason.torbox_fallback":
    "Используется, когда на ваших серверах не хватает статей",
  "add.routeReason.torbox_always": "Всегда используется для этой категории",
  "add.routeReason.no_debrid_account": "Аккаунт debrid не настроен",
  "add.routeReason.cached": "У сервиса это есть в кэше",
  "add.routeReason.not_cached": "У сервиса этого нет в кэше",
  "add.routeReason.no_check": "Сервис не может проверить свой кэш",
  "add.routeReason.no_hash": "У торрента нет info hash для проверки",
  "add.routeReason.check_failed": "Проверка кэша не ответила",
  "add.routeReason.already_cached": "Уже в кэше сервиса",
  "add.routeReason.torrent_path_down": "Сетевой путь торрентов не работает",
  "add.routeReason.torrent_unavailable": "Загрузчик торрентов не настроен",
  "add.routeReason.rule_direct": "Отправлено прямо в сервис по правилу {rule}",
  "add.routeReason.rule": "Выбран правилом {rule}",
  "add.routeReason.refuse": "Этот список заканчивается отказом для торрента",
  "add.routeReason.list_used_up": "Все шаги списка исчерпаны",
} satisfies Record<keyof typeof add, string>;
