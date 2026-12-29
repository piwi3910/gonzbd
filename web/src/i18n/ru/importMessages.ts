import type { importMessages } from "../en/importMessages.ts";

// ru. Typed against the English keys: a key missing here fails tsc.
export const ruImportMessages = {
  "importMsg.already_rolled_back": "Этот импорт уже отменён.",
  "importMsg.backup_failed":
    "Резервная копия перед импортом не создана, поэтому ничего не импортировано.",
  "importMsg.bad_choice": "Этот выбор недопустим.",
  "importMsg.bad_json": "Запрос не является корректным JSON.",
  "importMsg.category_differs":
    "Категория {existing} здесь уже есть с другими настройками ({fields}); импорт заменит их.",
  "importMsg.category_dir_dropped":
    "Папка категории {name} находится вне папки завершённых загрузок, поэтому категория импортируется без папки.",
  "importMsg.folder_differs":
    "Папка «{role}» здесь — {current}; импорт изменит её.",
  "importMsg.folder_nested":
    "Папка «{role}» не изменена: папка незавершённых и папка завершённых загрузок не могут находиться одна внутри другой.",
  "importMsg.folder_unusable":
    "Папка «{role}» {path} здесь не существует или недоступна для записи, поэтому не импортируется.",
  "importMsg.folders_unavailable":
    "Папки здесь импортировать нельзя, поэтому папка «{role}» остаётся прежней.",
  "importMsg.history_not_imported": "История не импортируется.",
  "importMsg.item_invalid":
    "Этот элемент ({kind}) нельзя импортировать: значение {field} недопустимо.",
  "importMsg.item_unsupported": "Этот элемент нельзя импортировать.",
  "importMsg.key_differs":
    "Здесь используется другой ключ API для {scope}; импорт заменит его.",
  "importMsg.no_import": "Нет импорта, который можно отменить.",
  "importMsg.no_snapshot": "Копия для отката этого импорта больше недоступна.",
  "importMsg.not_latest": "Отменить можно только последний импорт.",
  "importMsg.not_recognised": "Это не похоже на файл {client}.",
  "importMsg.not_selected": "Не выбрано.",
  "importMsg.not_settings":
    "{kind} не является настройкой. Импортируются только настройки.",
  "importMsg.partial_not_imported": "Частичные загрузки не импортируются.",
  "importMsg.queue_not_imported": "Очередь не импортируется.",
  "importMsg.reload_failed":
    "Импортированные серверы сохранены, но пока не удалось их загрузить.",
  "importMsg.same_as_existing": "Здесь уже то же самое ({existing}).",
  "importMsg.script_never_run":
    "Скрипты никогда не импортируются и не запускаются.",
  "importMsg.server_differs":
    "Сервер {existing} с этим адресом и пользователем отличается: {fields}; импорт заменит эти настройки.",
  "importMsg.setting_not_supported":
    "У {name} здесь нет аналога, поэтому он не импортируется.",
  "importMsg.new_key_needed":
    "Пароль веб-входа пользователя {user} импортировать нельзя. Создайте здесь новый ключ API для приложений, которые его использовали.",
  "importMsg.port_fixed":
    "Порт приёма соединений задан окружением этого сервера, поэтому он не меняется.",
  "importMsg.setting_differs":
    "Здесь используется другое значение ({current}); импорт заменит его.",
  "importMsg.too_many_items": "В файле больше {limit} настроек.",
  "importMsg.torrents_not_imported":
    "Торренты, с данными для возобновления или без них, не импортируются.",
  "importMsg.encrypted_not_imported":
    "JDownloader хранит это в зашифрованном виде. Оно никогда не расшифровывается, поэтому введите его здесь вручную.",
  "importMsg.value_clamped":
    "Значение {from} для {name} больше допустимого здесь; будет использовано {to}.",
  "importMsg.unknown_client": "Настройки этого клиента импортировать нельзя.",
  "importMsg.unknown_item": "Этого элемента нет в предпросмотре.",
  "importMsg.unknown_token":
    "Предпросмотр истёк или неизвестен. Загрузите файл ещё раз.",
  "importMsg.upload_format":
    "Загрузите файл настроек как данные формы multipart в поле «file».",
  "importMsg.upload_invalid":
    "Загруженные данные не являются корректной формой.",
  "importMsg.upload_no_file": "В загрузке нет файла.",
  "importMsg.upload_unreadable":
    "Не удалось прочитать загрузку. Файлы больше {limit} отклоняются.",
} satisfies Record<keyof typeof importMessages, string>;
