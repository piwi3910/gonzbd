import type { plugins } from "../en/plugins.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruPlugins = {
  "app.route.plugin": "Плагин",
  "settings.panes.group.plugins": "Настройки плагинов",
  "plugins.frame.failed": "Не удалось загрузить страницу плагина.",
  "plugins.page.loading": "Загрузка страницы плагина",
  "plugins.page.eyebrow": "Плагин",
  "plugins.page.title": "Страница плагина",
  "plugins.page.frameTitle": "{title}, из плагина {plugin}",
  "plugins.page.missing.title": "Эта страница плагина недоступна",
  "plugins.page.missing.body":
    "Плагин выключен, удалён или не имеет этой страницы.",
  "plugins.page.missing.back": "Назад на главную",
  "plugins.panel.aria": "{title}, из плагина {plugin}",
  "plugins.panel.by": "Плагин: {plugin}",
  "plugins.settings.what": "настройки {plugin}",
  "plugins.settings.save": "Сохранить настройки",
  "plugins.settings.saved": "Настройки плагина сохранены",
  "plugins.settings.nothingToSave": "Ничего не изменилось",
  "plugins.settings.footerNote":
    "{plugin} хранит эти значения в собственном хранилище. Секреты больше не показываются и запечатываются в резервных копиях.",
  "plugins.settings.defaultSub": "Настройки этого плагина.",
  "plugins.settings.off.title": "Этот плагин выключен",
  "plugins.settings.off.body":
    "Вы можете заполнить настройки {plugin} уже сейчас; плагин использует их после включения.",
  "plugins.settings.secretSet": "Сохранено. Введите, чтобы заменить.",
  "plugins.settings.clearSecret": "Очистить",
  "plugins.settings.none": "Нет",
  "plugins.settings.listHint": "Одна запись в строке",
  "plugins.settings.missing.title": "У этого плагина нет настроек",
  "plugins.settings.missing.body":
    "Плагин был удалён, или его форма настроек исчезла.",
  "plugins.settings.error.required": "Это поле обязательно.",
  "plugins.settings.error.tooLong": "Не более {max} символов.",
  "plugins.settings.error.pattern":
    "Значение не соответствует ожидаемому виду.",
  "plugins.settings.error.number": "Введите число.",
  "plugins.settings.error.whole": "Введите целое число.",
  "plugins.settings.error.min": "Не менее {min}.",
  "plugins.settings.error.max": "Не более {max}.",
  "plugins.settings.error.items": "Не более {max} записей.",
} satisfies Record<keyof typeof plugins, string>;
