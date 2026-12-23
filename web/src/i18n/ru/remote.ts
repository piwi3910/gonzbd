import type { remote } from "../en/remote.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruRemote = {
  "settings.remoteSources.title": "Удалённые источники",
  "settings.remoteSources.description":
    "Серверы, с которых файлы и папки загружаются по FTP, FTPS, SFTP, WebDAV или S3. Их учётные данные показаны здесь скрытыми, это не шифрование, и запечатываются в резервных копиях.",
  "settings.remoteSources.add": "Добавить источник",
  "settings.remoteSources.empty": "Удалённых источников пока нет.",
  "settings.remoteSources.what": "удалённые источники",
  "settings.remoteSources.col.source": "Источник",
  "settings.remoteSources.col.type": "Тип",
  "settings.remoteSources.col.actions": "Действия",
  "settings.remoteSources.edit": "Изменить {name}",
  "settings.remoteSources.remove": "Удалить {name}",
  "settings.remoteSources.removeTitle": "Удалить {name}?",
  "settings.remoteSources.removeBody":
    "Источник будет забыт вместе с тем, что помнила его наблюдаемая папка. На сервере ничего не затрагивается. Загрузки, которые его используют, завершатся ошибкой, пока он не будет добавлен снова.",
  "settings.remoteSources.removeButton": "Удалить источник",
  "settings.remoteSources.removed": "Удалённый источник удалён",
  "settings.remoteSources.couldNotRemove": "Не удалось удалить источник",
  "settings.remoteSources.addTitle": "Добавить удалённый источник",
  "settings.remoteSources.editTitle": "Изменить удалённый источник · {name}",
  "settings.remoteSources.added": "Удалённый источник добавлен",
  "settings.remoteSources.saved": "Удалённый источник сохранён",
  "settings.remoteSources.couldNotSave":
    "Не удалось сохранить удалённый источник",
  "settings.remoteSources.err.name": "Дайте источнику имя.",
  "settings.remoteSources.root": "Начальная папка",
  "settings.remoteSources.root.hint":
    "Пути загрузок начинаются отсюда. Пусто — папка входа.",
  "settings.remoteSources.prefix.hint":
    "Пути загрузок начинаются под этим префиксом ключа.",
  "settings.remoteSources.parallel": "Параллельные передачи",
  "settings.remoteSources.parallel.hint":
    "Открыты к этому серверу одновременно, для всех загрузок вместе (от 1 до 8).",
  "settings.remoteSources.parallel.error": "Введите целое число от 1 до 8.",
  "settings.remoteSources.watch.enable": "Наблюдать за папкой",
  "settings.remoteSources.watch.enable.hint":
    "Каждый новый элемент в папке становится загрузкой. Элемент берётся, когда его размер и время совпали при двух проверках подряд, поэтому файл, который ещё записывается, остаётся в покое.",
  "settings.remoteSources.watch.path": "Наблюдаемая папка",
  "settings.remoteSources.watch.path.hint":
    "Относительно начальной папки. Пусто — сама начальная папка.",
  "settings.remoteSources.watch.category": "Категория",
  "settings.remoteSources.watch.interval": "Проверять каждые (секунды)",
  "settings.remoteSources.watch.interval.error":
    "Введите целое число от 10 до 86400.",
  "settings.remoteSources.watch.delete":
    "Удалить удалённую копию после публикации загрузки",
  "settings.remoteSources.watch.delete.hint":
    "По умолчанию выключено. Удаляются только файлы этой загрузки на сервере, только после публикации результата и только пока они не изменились. Папки остаются на месте.",
  "settings.remoteSources.watch.error":
    "Последняя проверка не удалась: {error}",
  "settings.remoteSources.step.list": "Показать начальную папку",
  "settings.remoteSources.step.watch": "Показать наблюдаемую папку",
  "settings.remoteSources.works": "Источник доступен.",
  "settings.remoteSources.limit.title": "Загрузка удалённых файлов",
  "settings.remoteSources.limit.description":
    "Файлы из удалённых источников загружаются несколькими передачами одновременно на источник. Общий предел скорости тоже действует.",
  "settings.remoteSources.limit.save": "Сохранить предел скорости",
  "settings.remoteSources.limit.saved":
    "Предел скорости удалённых файлов сохранён",
  "add.tabs.remote": "Удалённые",
  "add.remote.source": "Удалённый источник",
  "add.remote.path": "Путь",
  "add.remote.path.hint":
    "Файл или папка относительно начальной папки источника. Пусто — всё.",
  "add.remote.add": "Добавить в список",
  "add.remote.none":
    "Удалённых источников пока нет. Добавьте один в Настройках, Загрузки, и выберите его здесь.",
  "add.remote.loading": "Загрузка удалённых источников…",
  "add.remote.loadFailed": "Не удалось загрузить удалённые источники",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "всё",
} satisfies Record<keyof typeof remote, string>;
