import type { failureReasons } from "../en/failureReasons.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruFailureReasons = {
  "history.reason.intake.fetch_failed": "Не удалось получить NZB по его URL.",
  "history.reason.intake.nzb_invalid":
    "NZB недействителен или использует то, что gonzbd не поддерживает.",
  "history.reason.intake.nzb_empty": "В NZB нет ни одного файла.",
  "history.reason.intake.nzb_too_large": "NZB больше допустимого размера.",
  "history.reason.intake.duplicate":
    "Загрузка с таким же содержимым или именем уже есть: {original}.",
  "history.reason.download.articles_missing":
    "Статей, отсутствующих на всех серверах: {missing} из {total}, и данных восстановления для них нет.",
  "history.reason.download.health_check":
    "Проверка состояния перед загрузкой нашла на серверах лишь около {percent} % статей.",
  "history.reason.download.cannot_complete":
    "Статей, отсутствующих на всех серверах: {missing} из {total}, поэтому задание нельзя завершить, и оно остановлено раньше срока.",
  "history.reason.download.nzb_gaps":
    "В NZB не хватает статей, или файлы короче заявленного, поэтому в результате были бы пробелы.",
  "history.reason.download.past_retention":
    "Релиз старше срока хранения на любом сервере.",
  "history.reason.download.server_auth":
    "Сервер отклонил вход, поэтому статьи не удалось получить: {servers}.",
  "history.reason.download.servers_unavailable":
    "Серверы недоступны, поэтому статьи не удалось получить: {servers}.",
  "history.reason.download.disk_full":
    "Диск заполнен или недоступен для записи во время загрузки.",
  "history.reason.download.failed": "Загрузка остановлена из-за ошибки.",
  "history.reason.download.checksum_mismatch":
    "Скачанный файл не совпадает со своей контрольной суммой, поэтому ничего не было опубликовано.",
  "history.reason.verify.failed": "Не удалось проверить загруженные файлы.",
  "history.reason.repair.insufficient":
    "Повреждённых или отсутствующих блоков: {bad}, а блоков восстановления всего {available}.",
  "history.reason.repair.failed": "Не удалось выполнить восстановление PAR2.",
  "history.reason.repair.par2_invalid":
    "Файлы PAR2 недействительны, поэтому файлы нельзя проверить или восстановить.",
  "history.reason.unpack.password_wrong": "Неверный пароль архива.",
  "history.reason.unpack.password_missing": "Архиву нужен пароль.",
  "history.reason.unpack.encrypted":
    "Архив зашифрован, и ни один известный пароль его не открывает.",
  "history.reason.unpack.crc": "Архив повреждён (ошибка контрольной суммы).",
  "history.reason.unpack.volume_missing": "Отсутствует том архива: {name}.",
  "history.reason.unpack.unsupported":
    "Формат или метод архива не поддерживается.",
  "history.reason.unpack.limit":
    "Архив больше, чем позволяют лимиты распаковки.",
  "history.reason.unpack.no_files": "В архивах нет файлов.",
  "history.reason.unpack.disk_full":
    "Диск заполнен или недоступен для записи во время распаковки.",
  "history.reason.unpack.unwanted_extension":
    "Найден файл с нежелательным расширением.",
  "history.reason.unpack.failed": "Не удалось распаковать.",
  "history.reason.publish.nothing": "Публиковать нечего.",
  "history.reason.publish.plugin_refused":
    "Плагин отклонил задание до публикации.",
  "history.reason.publish.plugin_emptied":
    "Плагин удалил все файлы, поэтому публиковать нечего.",
  "history.reason.publish.sorter_failed":
    "Сортировщик не смог разместить результат.",
  "history.reason.publish.disk_full":
    "Диск заполнен или недоступен для записи во время публикации.",
  "history.reason.publish.failed": "Не удалось опубликовать результат.",
  "history.reason.plugin.job_failed": "Плагин завершил задание с ошибкой.",
  "history.reason.system.interrupted":
    "gonzbd был остановлен или перезапущен во время выполнения задания.",
  "history.reason.system.unknown": "Задание завершилось ошибкой.",
  "history.reason.user.cancelled": "Отменено пользователем.",
} satisfies Record<keyof typeof failureReasons, string>;
