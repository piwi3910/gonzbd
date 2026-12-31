import type { v2Settings } from "../en/v2Settings.ts";

// ru. Typed against the English keys: a key missing here fails tsc.
export const ruV2Settings = {
  "settings.v2.sub.general":
    "Язык, оформление, проверка дубликатов и поведение новых загрузок",
  "settings.v2.sub.protocols":
    "Включайте и отключайте каждый протокол, задавайте лимит скорости и цели раздачи",
  "settings.v2.sub.storage":
    "Папки, категории, правила сортировки, отслеживаемая папка и что очищается",
  "settings.v2.sub.pp":
    "Что происходит с загрузкой после завершения: восстановление, распаковка и пароли",
  "settings.v2.sub.arr":
    "Подключите свои медиаприложения через API SABnzbd и qBittorrent",
  "settings.v2.sub.notify":
    "Где Gonzo сообщает о событиях: каналы, события, предупреждения о квоте, вебхуки и push",
  "settings.v2.sub.plugins":
    "Устанавливайте плагины, смотрите, что может каждый, и решайте, кому доверять",
  "settings.v2.sub.rss": "Ленты, которые сами добавляют загрузки",
  "settings.v2.sub.users": "Учётные записи, квоты, ключи API и токены",
  "settings.v2.sub.network": "DNS, прокси, сертификаты, порты и точки метрик",
  "settings.v2.sub.backup":
    "Резервное копирование и восстановление настроек или перенос из другого клиента",
  "settings.v2.sub.about": "Используемая версия и наличие более новой",
  "settings.v2.sub.plugin": "Настройки этого плагина",
  "settings.v2.unsaved.title": "Несохранённые изменения",
  "settings.v2.unsaved.save": "Сохранить изменения",
  "settings.v2.unsaved.discard": "Отменить изменения",
  "settings.v2.unsaved.section": "Этот раздел",
  "settings.v2.leave.title": "Уйти без сохранения?",
  "settings.v2.leave.body":
    "В этих разделах есть несохранённые изменения: {names}.",
  "settings.v2.leave.stay": "Остаться",
  "settings.v2.leave.leave": "Уйти без сохранения",
  "settings.v2.protocols.title": "Протоколы",
  "settings.v2.protocols.sub":
    "Отключённый протокол не принимает новых заданий, а его задания в очереди ждут",
  "settings.v2.protocols.col.protocol": "Протокол",
  "settings.v2.protocols.col.limit": "Текущий лимит скорости",
  "settings.v2.protocols.col.state": "Состояние",
  "settings.v2.protocols.use": "Использовать: {name}",
  "settings.v2.protocols.switchedOn": "{name}: включено",
  "settings.v2.protocols.switchedOff":
    "{name}: отключено, задания в очереди приостановлены",
  "settings.v2.protocols.loadError": "Не удалось загрузить протоколы",
  "settings.v2.orphans.title": "Оставшиеся файлы",
  "settings.v2.orphans.sub": "Файлы, которые не принадлежат ни одному заданию",
  "settings.v2.orphans.find": "Найти остатки",
  "settings.v2.orphans.body":
    "Пробный запуск перечисляет файлы в папках незавершённых и временных загрузок и в папках прерванной публикации, которые не принадлежат ни одному заданию. Ничего не удаляется, пока вы не отметите и не подтвердите.",
} satisfies Record<keyof typeof v2Settings, string>;
