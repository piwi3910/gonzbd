import type { history } from "../en/history.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Повторите загрузку или добавьте ссылку заново.",
  "history.details.cannotRerunBody.remote":
    "{text} Повторите загрузку или добавьте файл заново.",
  "history.details.cannotRerunBody.torrent":
    "{text} Повторите загрузку или добавьте торрент заново.",
  "history.details.droppedMirrors": "Исключённые зеркала",
  "history.details.retryHint.debrid":
    "Повтор снова запрашивает файлы у сервиса и продолжает с того, что есть на диске. ",
  "history.details.retryHint.http":
    "Повтор снова скачивает файл по его адресу и продолжает с того, что есть на диске, если сервер поддерживает докачку. ",
  "history.details.retryHint.remote":
    "Повтор снова копирует файлы из источника и продолжает с того, что есть на диске. ",
  "history.details.retryHint.torrent":
    "Повтор снова подключается к раздаче и продолжает с частей, которые на диске всё ещё проверены. ",
  "history.details.seeding": "Раздача",
  "history.details.servedBy": "Загружено с",
  "history.details.uploaded": "Отдано",
  "history.failure.articles_missing": "Статьи отсутствуют на всех серверах",
  "history.failure.failed.debrid": "Не удалось загрузить через debrid",
  "history.failure.failed.http": "Не удалось загрузить веб-файл",
  "history.failure.failed.remote": "Не удалось выполнить удалённую передачу",
  "history.failure.failed.torrent": "Не удалось загрузить торрент",
  "history.failure.fetch_failed.source": "Не удалось подключиться к источнику",
  "history.failure.fetch_failed.torrent": "Не удалось получить торрент",
  "history.failure.repair_insufficient":
    "Недостаточно данных для восстановления",
  "history.failure.password_required": "Нужен пароль",
  "history.failure.encrypted_no_password": "Ни один пароль не открывает архив",
  "history.failure.unwanted_extension": "Нежелательный файл",
  "history.failure.no_space": "Нет места на диске",
  "history.failure.fetch_failed": "Не удалось получить NZB",
  "history.failure.verify_failed": "Проверка не пройдена",
  "history.failure.extract_failed": "Не удалось распаковать",
  "history.failure.publish_failed": "Не удалось опубликовать результат",
  "history.failure.interrupted": "Прервано",
  "history.failure.past_retention": "Старше, чем хранит любой сервер",
  "history.failure.failed": "Ошибка",
  "history.data.loadError": "Не удалось загрузить историю",
  "history.failure.verify_failed.http": "Контрольная сумма не совпадает",
  "history.failure.verify_failed.torrent": "Части не прошли проверку",
  "history.model.finished.today": "Сегодня {time}",
  "history.model.finished.yesterday": "Вчера {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Подключение к источнику",
  "history.model.stage.fetchTorrent": "Получение торрента",
  "history.model.stage.verifyChecksum": "Контрольная сумма",
  "history.model.stage.verifyTorrent": "Проверка частей",
  "history.model.took.hm": "{h} ч {m} мин",
  "history.model.took.ms": "{m} мин {s} с",
  "history.model.took.s": "{s} с",
  "history.model.downloadedOf": "{done} из {total}",
  "history.model.unit.s": "с",
  "history.model.unit.min": "мин",
  "history.model.unit.h": "ч",
  "history.model.stage.fetch": "Получение NZB",
  "history.model.stage.download": "Загрузка",
  "history.model.stage.verify": "Проверка",
  "history.model.stage.repair": "Восстановление",
  "history.model.stage.extract": "Распаковка",
  "history.model.stage.publish": "Публикация",
  "history.model.outcome.completed": "Завершено",
  "history.model.outcome.repaired": "Восстановлено",
  "history.model.outcome.failed": "Ошибка",
  "history.model.outcome.cancelled": "Отменено",
  "history.model.outputKept": "файлы оставлены в incomplete",
  "history.retention.days":
    "{count, plural, one {# день} few {# дня} many {# дней} other {# дня}}",
  "history.retention.year": "1 год",
  "history.retention.forever": "Всегда",
  "history.retention.never": "Никогда",
  "history.retention.saved": "Срок хранения сохранён.",
  "history.retention.enterWhole": "Введите целое число, 0 или больше.",
  "history.retention.title": "Срок хранения",
  "history.retention.description":
    "Удаляются строки истории; файлы на диске не затрагиваются.",
  "history.retention.keepFor": "Хранить историю",
  "history.retention.keepFor.hint": "Старые строки удаляются каждую ночь",
  "history.retention.keepAtMost": "Хранить не более",
  "history.retention.keepAtMost.hint":
    "Действует тот лимит, который достигнут раньше; 0 сохраняет все строки",
  "history.retention.maxRows.aria": "Максимум строк",
  "history.retention.archiveAfter": "Архивировать через",
  "history.retention.archiveAfter.hint":
    "Завершённые задания переходят в архив и исчезают из истории SABnzbd API",
  "history.retention.keepDeleted": "Хранить удалённые задания в архиве",
  "history.retention.keepDeleted.hint":
    "Вкл.: удаление через SABnzbd API переносит завершённые задания в архив. Выкл.: удаляет их насовсем",
  "history.retention.keepFailed": "Хранить неудавшиеся задания до обработки",
  "history.details.rerunStarted":
    "Постобработка запущена снова по загруженным файлам. Следите за ней в «Загрузках».",
  "history.details.stageAttempt": "{stage} · попытка {attempt} из {total}",
  "history.details.tookDownload": "загрузка: {time}",
  "history.details.tookPostprocess": "постобработка: {time}",
  "history.details.jobId": "ID задания",
  "history.details.stage": "Этап",
  "history.details.downloaded": "Загружено",
  "history.details.keptFiles": "Сохранённые файлы",
  "history.details.keptCount":
    "{count, plural, one {# файл} few {# файла} many {# файлов} other {# файла}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# файл} few {# файла} many {# файлов} other {# файла}} · {size} или больше",
  "history.details.size": "Размер",
  "history.details.took": "Заняло",
  "history.details.cost": "Стоимость",
  "history.details.added": "Добавлено",
  "history.details.finished": "Завершено",
  "history.details.archive": "Архив",
  "history.details.inArchive": "В архиве",
  "history.details.output": "Результат",
  "history.details.addedBy": "Добавил",
  "history.details.addedByStatus": "{app} · статус {status}",
  "history.details.failedAt": "Ошибка на этапе «{stage}» · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Удалить файлы",
  "history.details.markCompleted": "Отметить как завершённое",
  "history.details.retryPostprocess": "Повторить постобработку",
  "history.details.retryDownload": "Повторить загрузку",
  "history.details.removeFromHistory": "Убрать из истории",
  "history.details.noExplanation": "Для этого задания пояснение не записано.",
  "history.details.shortBlocks":
    "Для par2 всё ещё не хватает {count, plural, one {# блока} few {# блоков} many {# блоков} other {# блока}}.",
  "history.details.markedTitle": "Отмечено как завершённое вручную",
  "history.details.markedBody":
    "Задание завершилось ошибкой и было отмечено как завершённое. Его файлы остались на месте, о завершении никто не уведомлён.",
  "history.details.notImportedTitle": "Не импортировано",
  "history.details.notImportedBody":
    "Загрузка завершена, её папка всё ещё на месте: ни одно приложение её не забрало. Проверьте, что приложение, добавившее задание, может читать {path}. Если файлы вам не нужны, воспользуйтесь кнопкой «Удалить файлы» ниже; Gonzo сам их никогда не удаляет.",
  "history.details.cannotRerun": "Нельзя запустить постобработку снова",
  "history.details.cannotRerunBody":
    "{text} Повторите загрузку или добавьте NZB заново.",
  "history.details.missingByServer": "Отсутствует по серверам",
  "history.details.missingPercent": "отсутствует {percent} %",
  "history.details.whatNext": "Что будет дальше",
  "history.details.appSeesFailure":
    "{app} увидит ошибку при следующем опросе и сможет поискать другой релиз. ",
  "history.details.retryReuses":
    "Повтор отсюда использует уже загруженные {size}.",
  "history.details.retryQueues":
    "Повтор отсюда снова ставит задание в очередь; файлы, сохранённые с неудачного запуска, используются повторно.",
  "history.details.stageLogs": "Журналы этапов",
  "history.details.noPostprocess":
    "Для этого задания постобработка не выполнялась.",
  "history.details.stageSummary": "{stage}, попытка {attempt}: {result}",
  "history.details.stageOk": "выполнено",
  "history.details.stageFailed": "завершилось ошибкой",
  "history.details.stageUnfinished": "не завершилось",
  "history.details.stageOutcome": "Результат: {outcome}",
  "history.details.logAria": "Журнал этапа «{stage}», попытка {attempt}",
  "history.details.noOutput": "(нет вывода)",
  "history.details.stateChanges": "Изменения состояния",
  "history.details.start": "начало",
  "history.page.tab.all": "Все",
  "history.page.col.outcome": "Результат",
  "history.page.col.size": "Размер",
  "history.page.col.finished": "Завершено",
  "history.page.col.took": "Заняло",
  "history.page.col.output": "Вывод",
  "history.page.col.actions": "Действия",
  "history.page.retryPartial":
    "Не удалось повторить {failed} из {total} {total, plural, one {задания} few {заданий} many {заданий} other {заданий}}",
  "history.page.retried":
    "Снова в очереди: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}",
  "history.page.retriedBody": "Следите за ними в «Загрузках».",
  "history.page.retryError": "Не удалось повторить",
  "history.page.markPartial":
    "Не удалось отметить {failed} из {total} {total, plural, one {задания} few {заданий} many {заданий} other {заданий}}",
  "history.page.marked":
    "Отмечено как завершённое: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}",
  "history.page.markedBody":
    "Файлы остались на месте. О завершении никто не уведомлён.",
  "history.page.markError": "Не удалось отметить как завершённое",
  "history.page.movePartial":
    "Не удалось переместить {failed} из {total} {total, plural, one {задания} few {заданий} many {заданий} other {заданий}}",
  "history.page.movedToArchive":
    "Перемещено в архив: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}",
  "history.page.movedBack":
    "Возвращено в историю: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}",
  "history.page.moveError": "Не удалось переместить",
  "history.page.removed":
    "Удалено {source, select, archive {из архива} other {из истории}}: {count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}}",
  "history.page.removeKept":
    "Сохранено: {count}, так как их файлы не удалось удалить: {error}",
  "history.page.removeFilesDeleted":
    "Файлы удалены у {count, plural, one {# задания} few {# заданий} many {# заданий} other {# задания}}.",
  "history.page.removeFilesKept": "Файлы на диске не тронуты.",
  "history.page.removeError": "Не удалось удалить",
  "history.page.askRemoveOne":
    "Убрать это задание {source, select, archive {из архива} other {из истории}}?",
  "history.page.askRemoveMany":
    "Убрать заданий: {count} {source, select, archive {из архива} other {из истории}}?",
  "history.page.askRemoveManyText":
    "Заданий будет убрано {source, select, archive {из архива} other {из истории}}: {count}.",
  "history.page.clearFailedTitle":
    "Убрать из истории {count, plural, one {# неудавшееся задание} few {# неудавшихся задания} many {# неудавшихся заданий} other {# неудавшегося задания}}?",
  "history.page.clearFailedText":
    "Все неудавшиеся задания за период «{range}» будут убраны из истории.",
  "history.page.clearFailedTextFiltered":
    "Все неудавшиеся задания за период «{range}», подходящие под поиск и категорию, будут убраны из истории.",
  "history.page.clearFailedTextProtocol":
    "Все неудавшиеся задания за период «{range}» выбранного протокола, подходящие под поиск и категорию, если они заданы, будут убраны из истории.",
  "history.page.pathCopied": "Путь к результату скопирован",
  "history.page.pathCopyFailed": "Не удалось скопировать путь",
  "history.page.menu.openDetails": "Открыть подробности",
  "history.page.menu.retryDownload": "Повторить загрузку",
  "history.page.menu.markCompleted": "Отметить как завершённое…",
  "history.page.menu.moveBack": "Вернуть в историю",
  "history.page.menu.moveToArchive": "Переместить в архив",
  "history.page.menu.copyPath": "Копировать путь к результату",
  "history.page.menu.removeFromHistory": "Убрать из истории…",
  "history.page.menu.deleteAndRemove": "Удалить файлы и убрать…",
  "history.page.allCategories": "Все категории",
  "history.page.import.aria": "Статус импорта",
  "history.page.import.any": "Любой результат",
  "history.page.import.notImported": "Не импортировано",
  "history.page.notImportedBadge": "Не импортировано · {size}",
  "history.page.notImportedHint":
    "Ни одно приложение не забрало эту загрузку; результат всё ещё в {path}",
  "history.page.anyReason": "Любая причина ошибки",
  "history.page.eyebrow": "Клиент загрузки",
  "history.page.title": "История",
  "history.page.subArchive":
    "{count, plural, one {# архивное задание} few {# архивных задания} many {# архивных заданий} other {# архивного задания}} · не входят в историю SABnzbd API · результаты остаются на диске",
  "history.page.subHistory":
    "{count, plural, one {# задание} few {# задания} many {# заданий} other {# задания}} за период «{range}» · при удалении истории результаты остаются на диске",
  "history.page.loading": "Загрузка истории…",
  "history.page.view.aria": "Вид",
  "history.page.view.archive": "Архив",
  "history.page.exportCsv": "Экспорт в CSV",
  "history.page.clearFailed": "Очистить неудавшиеся",
  "history.page.archiveOffTitle": "Архивирование удалённых заданий выключено",
  "history.page.archiveOffBody":
    "Удаление через SABnzbd API убирает задания насовсем.",
  "history.page.archiveOffNoAge":
    " Возраст для архивации тоже не задан, поэтому архивируются только задания, перемещённые сюда вручную.",
  "history.page.archiveOffAge":
    " В архив попадают только задания старше {days, plural, one {# дня} few {# дней} many {# дней} other {# дня}} или перемещённые сюда вручную.",
  "history.page.loadError": "Не удалось загрузить историю",
  "history.page.success": "успешно: {rate} %",
  "history.page.noFinished": "завершённых загрузок пока нет",
  "history.page.vsPrevious":
    "по сравнению с предыдущими {days, plural, one {# днём} few {# днями} many {# днями} other {# дня}}",
  "history.page.inRange": "за этот период",
  "history.page.median": "Медианное время до завершения",
  "history.page.medianSub": "загрузка {download} · постобработка {post}",
  "history.page.noCompleted": "нет завершённых заданий",
  "history.page.delivered": "Получено данных",
  "history.page.perDay": "{size} в день",
  "history.page.completedJobs": "завершённых заданий",
  "history.page.emptyArchiveTitle": "Архив пуст",
  "history.page.emptyTitle": "Пока ничего не завершено",
  "history.page.emptyArchiveBody":
    "Завершённые задания старше возраста архивации переходят сюда. Задайте возраст в поле «Архивировать через» или переместите задание вручную.",
  "history.page.emptyBody":
    "Здесь появятся завершённые загрузки, ошибки и отмены.",
  "history.page.archivedJobs": "Архивные задания",
  "history.page.finishedJobs": "Завершённые задания",
  "history.page.searchArchive": "Поиск в архиве",
  "history.page.searchHistory": "Поиск в истории",
  "history.page.category.aria": "Категория",
  "history.page.failureReason.aria": "Причина ошибки",
  "history.page.bulk.aria": "Действия с выбранными заданиями",
  "history.page.selected": "Выбрано: {count}",
  "history.page.onlyFailedRetry": "Повторить можно только неудавшиеся задания",
  "history.page.retryCount": "Повторить: {count}",
  "history.page.onlyFailedMark":
    "Как завершённые можно отметить только неудавшиеся задания",
  "history.page.markCount": "Отметить завершёнными: {count}",
  "history.page.mark": "Отметить завершённым",
  "history.page.removeFromArchive": "Убрать из архива",
  "history.page.removeFromHistory": "Убрать из истории",
  "history.page.deleteFiles": "Удалить файлы",
  "history.page.noMatch": "Нет завершённых заданий, подходящих под фильтры.",
  "history.page.nothingArchived": "В архиве ничего нет.",
  "history.page.nothingInRange": "За этот период ничего не завершено.",
  "history.page.selectAll": "Выбрать все показанные",
  "history.page.select": "Выбрать «{name}»",
  "history.page.markedByHand": "отмечено как завершённое вручную",
  "history.page.notified": "{app} уведомлено",
  "history.page.retryRow": "Повторить «{name}»",
  "history.page.copyPathRow": "Копировать путь к результату «{name}»",
  "history.page.moreActions": "Другие действия для «{name}»",
  "history.page.keep": "Оставить",
  "history.page.deleteAndRemove": "Удалить файлы и убрать",
  "history.page.alsoDelete": "Также удалить файлы на диске",
  "history.page.alsoDelete.hint":
    "Опубликованный результат задания и его папка incomplete. Остальное не затрагивается.",
  "history.page.markTitleOne":
    "Отметить это неудавшееся задание как завершённое?",
  "history.page.markTitleMany":
    "Отметить неудавшиеся задания ({count}) как завершённые?",
  "history.page.keepFailed": "Оставить как неудавшиеся",
  "history.page.markJobs": "Заданий: {count}",
  "history.page.markBody":
    "Приложению, добавившему задание, сообщается, что оно завершено. Его файлы остаются на месте, ничто не перемещается и не удаляется. Уведомление о завершении и действия интеграций не выполняются, так как загрузка не завершилась. Изменение записывается в журнал аудита.",
  "history.page.range.today": "сегодня",
  "history.page.range.lastDays": "последние {days} дн.",
  "history.page.range.span": "с {from} по {to}",
} satisfies Record<keyof typeof history, string>;
