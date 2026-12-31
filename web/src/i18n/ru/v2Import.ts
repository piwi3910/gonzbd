import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const ruV2Import = {
  "import2.title": "Импорт из {client}",
  "import2.sub":
    "Только настройки: серверы, категории, ключи API, папки и несколько именованных настроек. Очередь, история, торренты и скрипты никогда не импортируются.",
  "import2.picker": "Приложение, из которого импортировать",
  "import2.upload.title": "Настройки {client}",
  "import2.upload.aria": "Загрузить настройки {client}",
  "import2.fileLabel": "Файл настроек {client}",
  "import2.file.sabnzbd": "Выберите sabnzbd.ini.",
  "import2.file.nzbget":
    "Выберите nzbget.conf. Его контрольный пароль никогда не читается.",
  "import2.file.qbittorrent":
    "Выберите вместе qBittorrent.conf и categories.json или один zip с обоими.",
  "import2.file.transmission":
    "Выберите settings.json или zip папки конфигурации Transmission.",
  "import2.file.jdownloader":
    "Выберите файлы JSON из папки cfg JDownloader или её zip. Зашифрованные учётные записи никогда не расшифровываются.",
  "import2.chooseFiles": "Сначала выберите файл.",
  "import2.configOnly":
    "Импортируются только настройки. Очередь, частичные загрузки, история, торренты и скрипты никогда не импортируются.",
  "import2.step.upload": "Загрузить настройки {client}",
  "import2.counts": "Итоги предпросмотра",
  "import2.status.supported": "Готово",
  "import2.status.changed": "Отличается здесь",
  "import2.status.unsupported": "Не импортируется",
  "import2.review.title": "Настройки в файле {client}",
  "import2.review.sub":
    "Выберите, что импортировать. Элементы, отличающиеся от настроек здесь, импортируются только по вашему требованию.",
  "import2.none": "Из этого файла нельзя ничего импортировать.",
  "import2.col.import": "Импорт",
  "import2.col.value": "Значение",
  "import2.col.status": "Состояние",
  "import2.col.notes": "Заметки",
  "import2.pick": "Импортировать {name}",
  "import2.kind.setting": "Настройка",
  "import2.kind.schedule": "Расписание скорости",
  "import2.noLimit": "Без ограничения",
  "import2.setting.speed_usenet": "Ограничение скорости Usenet",
  "import2.setting.speed_http": "Ограничение скорости веб-загрузок",
  "import2.setting.active_jobs_http": "Одновременные веб-загрузки",
  "import2.setting.speed_torrent": "Ограничение загрузки BitTorrent",
  "import2.setting.speed_torrent_up": "Ограничение отдачи BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Альтернативное ограничение загрузки BitTorrent",
  "import2.setting.alt_speed_torrent_up":
    "Альтернативное ограничение отдачи BitTorrent",
  "import2.setting.seed_ratio": "Целевой коэффициент раздачи",
  "import2.setting.seed_minutes": "Целевое время раздачи (минуты)",
  "import2.setting.torrent_port": "Порт прослушивания BitTorrent",
  "import2.replace": "Заменить отличающиеся настройки здесь ({count})",
  "import2.rollbackNote":
    "Перед любыми изменениями сохраняется копия для отката.",
  "import2.chooseOther": "Выбрать другой файл",
  "import2.apply": "Импортировать выбранное ({count})",
  "import2.done": "Импорт завершён",
  "import2.action.created": "Добавлено",
  "import2.action.updated": "Заменено",
  "import2.action.skipped": "Пропущено",
  "setup2.import.other": "Импорт из другого приложения",
} satisfies Record<keyof typeof v2Import, string>;
