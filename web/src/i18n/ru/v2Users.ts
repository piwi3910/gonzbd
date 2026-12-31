import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const ruV2Users = {
  "v2users.plugins.network.granted":
    "Доступ к сети предоставлен {count, plural, one {# хосту} few {# хостам} many {# хостам} other {# хоста}}.",
  "v2users.plugins.network.none": "Доступ к сети не предоставлен.",
  "v2users.plugins.unsigned.on": "Неподписанные плагины разрешены",
  "v2users.plugins.unsigned.off": "Неподписанные плагины отклоняются",
  "v2users.plugins.policy.title": "Политика плагинов",
  "v2users.plugins.policy.sub":
    "Плагины работают в изолированной среде и только с теми разрешениями, которые вы одобрили",
  "v2users.import.title": "Импорт из другого приложения",
  "v2users.import.sub":
    "Только настройки: серверы, ключи, категории и папки. Очередь, незавершённые загрузки и история не импортируются никогда.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf и categories.json: категории, пути сохранения, ограничения скорости и раздачи",
  "v2users.import.nzbget":
    "nzbget.conf: серверы, категории, папки и ограничение скорости",
  "v2users.import.transmission":
    "settings.json: папки, ограничения скорости и расписание альтернативной скорости",
  "v2users.import.jdownloader":
    "Папка cfg: папка загрузки, ограничение скорости и одновременные загрузки",
  "v2users.import.go": "Импортировать",
  "v2users.import.goAria": "Импорт из {client}",
} satisfies Record<keyof typeof v2Users, string>;
