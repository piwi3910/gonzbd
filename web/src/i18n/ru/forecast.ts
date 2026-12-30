import type { forecast } from "../en/forecast.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruForecast = {
  "forecast.class.likely": "Скорее всего завершится",
  "forecast.class.doubtful": "Сомнительно",
  "forecast.class.unlikely": "Вряд ли завершится",
  "forecast.class.unknown": "Нет прогноза",
  "forecast.classShort.likely": "Вероятно",
  "forecast.classShort.doubtful": "Сомнительно",
  "forecast.classShort.unlikely": "Маловероятно",
  "forecast.classShort.unknown": "Неизвестно",
  "forecast.reason.sample_missing":
    "{missing} из {sampled} проверенных статей отсутствуют на всех серверах",
  "forecast.reason.sample_complete":
    "Все {sampled} проверенных статей есть на сервере",
  "forecast.reason.sample_unavailable":
    "Сейчас не удалось запросить об этом NZB ни один сервер",
  "forecast.reason.not_sampled":
    "Выборка не проверялась: об этом NZB не запрашивался ни один сервер, прогноз основан на возрасте, блоках PAR2 и измерениях ваших серверов",
  "forecast.reason.par2_short":
    "PAR2 покрывает {coverage_pct} %, но отсутствует, судя по всему, {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 покрывает {coverage_pct} %, отсутствует, судя по всему, {missing_pct} %",
  "forecast.reason.par2_none": "Нет данных восстановления PAR2",
  "forecast.reason.par2_unknown":
    "Данные восстановления PAR2 есть, но их размер пока неизвестен",
  "forecast.reason.age_rate":
    "Опубликовано {age} назад; для такого возраста успех на ваших серверах составляет {rate_pct} %",
  "forecast.reason.age_old":
    "Опубликовано {age} назад; для такого возраста доля успеха ещё не измерена",
  "forecast.reason.no_evidence": "Пока не на чем основывать прогноз",
  "forecast.age.days":
    "{count, plural, one {# день} few {# дня} many {# дней} other {# дня}}",
  "forecast.age.months":
    "{count, plural, one {# месяц} few {# месяца} many {# месяцев} other {# месяца}}",
  "forecast.age.years":
    "{count, plural, one {# год} few {# года} many {# лет} other {# года}}",
  "forecast.reasons.aria": "Причины прогноза для «{name}»",
  "forecast.note": "Предсказание по небольшой выборке статей, а не обещание.",
  "forecast.queue.label": "Прогноз завершения: {class}. {reason}",
  "forecast.card.title": "Прогноз завершения",
  "forecast.card.sub":
    "Составлен при добавлении задания по выборке его статей.",
  "forecast.card.outcome": "Что произошло: {what}",
  "forecast.outcome.completed": "задание завершено",
  "forecast.outcome.failed": "задание завершилось ошибкой",
  "forecast.outcome.cancelled": "задание отменено",
  "forecast.stats.title": "Точность прогнозов",
  "forecast.stats.sub":
    "Как прогнозы завершения соотносятся с фактом, для заданий, добавленных за этот период",
  "forecast.stats.col.forecast": "Прогноз",
  "forecast.stats.col.completed": "Завершено",
  "forecast.stats.col.failed": "Ошибка",
  "forecast.stats.col.cancelled": "Отменено",
  "forecast.stats.col.pending": "Не завершено",
  "forecast.stats.likelyCompleted":
    "{pct} вероятных заданий завершено ({done} из {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} маловероятных заданий завершились ошибкой ({done} из {total}).",
  "forecast.stats.noneEnded":
    "За этот период ни один прогноз ещё не сравнивался с результатом.",
  "forecast.stats.overTime": "Динамика",
  "forecast.stats.legend.likely": "Вероятные задания, которые завершились",
  "forecast.stats.legend.unlikely":
    "Маловероятные задания, которые завершились ошибкой",
  "forecast.stats.chartAria":
    "Доля вероятных заданий, которые завершились, и маловероятных, которые завершились ошибкой, по дням",
  "forecast.stats.table": "Прогноз и результат",
  "forecast.band.lt_1d": "<1 дня",
  "forecast.band.lt_7d": "<1 недели",
  "forecast.band.lt_30d": "<1 месяца",
  "forecast.band.lt_1y": "<1 года",
  "forecast.band.lt_3y": "<3 лет",
  "forecast.band.older": "Старше",
  "forecast.providers.title": "Вклад провайдеров",
  "forecast.providers.sub":
    "Успех по возрасту статьи и статьи, которые поставил только данный сервер",
  "forecast.providers.col.server": "Сервер",
  "forecast.providers.col.unique": "Уникальные",
  "forecast.providers.col.backup": "Запрошен как резервный",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "уникальных: {count}",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "резервный",
  "forecast.providers.off": "выкл.",
  "forecast.providers.removed": "удалён",
  "forecast.providers.empty": "За этот период пока ничего не измерено.",
  "forecast.providers.footnote":
    "Успех — это доля статей, которые были на сервере, среди статей, которые у него были или отсутствовали, когда он опрашивался первым; тайм-аут или обрыв соединения ему в вину не ставятся. Уникальные статьи — те, которые сервер поставил после того, как другой сервер не смог, поэтому сервер, который опрашивается первым и имеет всё, их не показывает.",
  "forecast.providers.table":
    "Успех провайдеров и уникальный вклад по возрасту статей",
  "forecast.providers.drop.title": "{name} даёт мало за этот период",
  "forecast.providers.drop.body":
    "{unique} из {articles} статей ({share}) пришли только с этого сервера, и он запрашивался как резервный {lookups} раз. Это подсказка, основанная на этих числах, а не вердикт: сервер всё ещё может защищать статьи, которые не встретились за этот период. Если он стоит вам денег, возможно, стоит пересмотреть его использование.",
  "forecast.providers.drop.rule":
    "Подсказка появляется для включённого сервера, который запрашивался как резервный не менее {lookups} раз, если серверы вместе доставили не менее {articles} статей, а он один поставил менее {share} из них.",
  "forecast.ranking.title": "Ранжировать серверы по успеху",
  "forecast.ranking.help":
    "Упорядочивать серверы одного приоритета и роли по тому, как часто у них была статья, с учётом возраста статьи. Сервер никогда не переходит в другой уровень приоритета или другую роль, а заданный порядок разрешает ничьи и действует, пока не накоплено достаточно измерений. Порядок лишь предпочтение: статья уходит на лучший по рангу сервер со свободным соединением, а если у лучшего его нет, сразу на следующий, поэтому все соединения остаются занятыми и общая скорость не падает.",
  "forecast.ranking.switch":
    "Ранжировать серверы одного приоритета по измеренному успеху",
  "forecast.ranking.evidence":
    "Серверу нужно {min} запросов в возрастной группе, прежде чем его начнут сравнивать в ней.",
  "forecast.ranking.error": "Не удалось изменить ранжирование",
} satisfies Record<keyof typeof forecast, string>;
