import type { statistics } from "../en/statistics.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruStatistics = {
  "statistics.model.days":
    "{count, plural, one {# день} few {# дня} many {# дней} other {# дня}}",
  "statistics.model.overHours": ">{n} ч",
  "statistics.model.hoursRange": "{from}–{to} ч",
  "statistics.model.other": "Другое",
  "statistics.reason.missing_articles": "Слишком много отсутствующих статей",
  "statistics.reason.password": "Пароль архива неверен или отсутствует",
  "statistics.reason.nzb_fetch": "Не удалось получить NZB",
  "statistics.reason.no_space": "Закончилось место на диске",
  "statistics.reason.repair_failed": "Восстановление не удалось",
  "statistics.reason.extract_failed": "Распаковка не удалась",
  "statistics.reason.interrupted": "Прервано перезапуском",
  "statistics.reason.cancelled": "Отменено",
  "statistics.reason.other": "Другие причины",
  "statistics.hooks.loadError": "Не удалось загрузить статистику",
  "statistics.page.eyebrow": "Аналитика",
  "statistics.page.title": "Статистика",
  "statistics.page.sub":
    "Что gonzbd сделал для вас, по записям заданий и счётчикам серверов",
  "statistics.page.range.aria": "Период",
  "statistics.page.range.all": "Всё",
  "statistics.page.export": "Экспорт",
  "statistics.page.loadError": "Не удалось загрузить статистику",
  "statistics.page.loading": "Загрузка статистики…",
  "statistics.cards.downloaded": "Загружено",
  "statistics.cards.fromCounters": "по счётчикам серверов",
  "statistics.cards.vsPrevious": "к предыдущему периоду: {span}",
  "statistics.cards.jobsFinished": "Завершено заданий",
  "statistics.cards.noneInRange": "за этот период нет",
  "statistics.cards.succeeded": "успешно: {rate}",
  "statistics.cards.avgSpeed": "Средняя скорость",
  "statistics.cards.noSamples": "замеров загрузки пока нет",
  "statistics.cards.whileDownloading": "во время загрузки",
  "statistics.cards.savedByRepair": "Спасено восстановлением",
  "statistics.cards.jobsUnit": "заданий",
  "statistics.cards.wouldHaveFailed": "завершились бы ошибкой без PAR2",
  "statistics.cards.fallbackUsed": "Использован резерв",
  "statistics.cards.noArticles": "статьи пока не подсчитаны",
  "statistics.cards.fallbackShare": "статей, {size} с резервных серверов",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (неделя): {size}",
  "statistics.volume.title": "Объём по дням",
  "statistics.volume.sub":
    "Объём по {per, select, day {дням} week {неделям} other {месяцам}}, по {by, select, server {серверам} other {категориям}}",
  "statistics.volume.server": "Сервер",
  "statistics.volume.category": "Категория",
  "statistics.volume.splitAria": "Разбить объём по",
  "statistics.volume.loadingSplit": "Загрузка разбивки…",
  "statistics.volume.empty": "За этот период ничего не загружено.",
  "statistics.volume.aria":
    "Объём по {per, select, day {дням} week {неделям} other {месяцам}}, по {by, select, server {серверам} other {категориям}}, {series}",
  "statistics.missing.title": "Отсутствующие статьи по серверам",
  "statistics.missing.sub": "% запрошенных статей, по дням",
  "statistics.missing.aria":
    "Доля запрошенных статей, признанных отсутствующими, по серверам",
  "statistics.missing.empty":
    "За этот период результаты по статьям пока не подсчитаны.",
  "statistics.category.title": "По категориям",
  "statistics.category.col.category": "Категория",
  "statistics.category.col.share": "Доля байтов",
  "statistics.category.col.volume": "Объём",
  "statistics.category.col.jobs": "Задания",
  "statistics.category.col.success": "Успешно",
  "statistics.category.empty": "За этот период нет завершённых заданий.",
  "statistics.heat.title": "Когда идут загрузки",
  "statistics.heat.sub": "Средняя скорость по часам суток и дням недели",
  "statistics.heat.empty":
    "За этот период нет замеров скорости. Они собираются во время загрузок.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "простой",
  "statistics.heat.aria": "Средняя скорость по дням недели и часам",
  "statistics.heat.ariaOverall":
    "Средняя скорость по дням недели и часам, в целом {speed}",
  "statistics.duration.title": "Время до готовности",
  "statistics.duration.sub":
    "Задания по общему времени в минутах от очереди до результата",
  "statistics.duration.empty": "За этот период нет завершённых заданий.",
  "statistics.duration.aria":
    "Завершённые задания по времени в минутах от очереди до результата",
  "statistics.failure.title": "Почему задания завершились ошибкой",
  "statistics.failure.sub":
    "За период: {count, plural, one {# ошибка} few {# ошибки} many {# ошибок} other {# ошибки}}",
  "statistics.failure.empty":
    "За этот период ни одно задание не завершилось ошибкой и не было отменено.",
  "statistics.quota.title": "Прогноз квоты",
  "statistics.quota.sub": "{name} при расходе за последние 7 дней",
  "statistics.quota.subNone": "Серверы с квотой",
  "statistics.quota.empty":
    "Ни у одного сервера нет квоты. Задайте её на сервере, чтобы увидеть, когда она закончится.",
  "statistics.quota.used": "Использовано {used} из {total}",
  "statistics.quota.noTraffic":
    "За последние 7 дней трафика не было, прогнозировать нечего.",
  "statistics.quota.lasts":
    "При {rate} в день квоты хватит примерно на {days}, до {date}.",
  "statistics.quota.days":
    "{count, plural, one {# день} few {# дня} many {# дней} other {# дня}}",
  "statistics.quota.priced": "Стоимость резерва в этом месяце: {amount}.",
  "statistics.quota.pricedTop":
    "Стоимость резерва в этом месяце: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "самое дорогое задание",
  "statistics.quota.blockTip": "Меньше расходовать блок",
  "statistics.quota.noCost": "Стоимости пока нет",
  "statistics.quota.noCostBody":
    "Gonzbd записывает байты, которые каждый сервер отдаёт за день, поэтому стоимость появится здесь, как только у сервера будет цена.",
  "statistics.users.title": "Использование по пользователям",
  "statistics.users.col.user": "Пользователь",
  "statistics.users.col.bytes": "Загружено",
  "statistics.users.col.allowance": "Лимит",
  "statistics.users.col.completed": "Завершено",
  "statistics.users.col.failed": "С ошибкой",
  "statistics.users.system": "Система",
  "statistics.users.none": "Нет",
  "statistics.users.empty": "За этот период загрузок нет",
} satisfies Record<keyof typeof statistics, string>;
