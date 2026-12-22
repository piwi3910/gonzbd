import type { setup } from "../en/setup.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruSetup = {
  "setup.pill.account": "Учётная запись",
  "setup.pill.server": "Сервер",
  "setup.pill.storage": "Хранилище",
  "setup.pill.apps": "Приложения",
  "setup.pill.done": "Готово",
  "setup.loadFailed": "Не удалось загрузить мастер настройки",
  "setup.continue": "Продолжить",
  "setup.skipForNow": "Пропустить",
  "setup.server.import.title": "Переходите с SABnzbd?",
  "setup.server.import.body":
    "Загрузите sabnzbd.ini, чтобы импортировать все серверы с учётными данными. Перед сохранением вы увидите предпросмотр.",
  "setup.server.import.upload": "Загрузить sabnzbd.ini",
  "setup.server.host": "Хост",
  "setup.server.port": "Порт",
  "setup.server.username": "Имя пользователя",
  "setup.server.password": "Пароль",
  "setup.server.maxConns": "Макс. соединений",
  "setup.server.maxConns.hint":
    "Лимит вашего тарифа; оптимальное число подберёт тюнер",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Проверять сертификат",
  "setup.server.added": "Сервер добавлен и проверен",
  "setup.server.addedHint":
    "Другие серверы, резервные серверы и блочные учётные записи можно добавить на экране «Серверы».",
  "setup.server.testing": "Проверка…",
  "setup.server.testContinue": "Проверить и продолжить",
  "setup.storage.categoryNameRequired": "Укажите название категории.",
  "setup.storage.incomplete": "Папка незавершённых",
  "setup.storage.complete": "Папка завершённых",
  "setup.storage.lead":
    "gonzbd проверяет, что может писать в обе папки, и сколько в них места. Проверка ничего не создаёт и не записывает.",
  "setup.storage.checkFailed": "Не удалось проверить папки",
  "setup.storage.categories": "Категории",
  "setup.storage.categoriesLead":
    "Категория раскладывает завершённые загрузки по своей папке. Приложение, которое добавляет ваши загрузки, присылает свою категорию, поэтому добавьте те, что используете, например tv и movies.",
  "setup.storage.noCategory": "Категорий пока нет.",
  "setup.storage.category": "Категория",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Папка",
  "setup.apps.lead":
    "Другие программы обращаются к gonzbd через его API. В программе добавьте клиент загрузки с этим адресом и вашим полным ключом API (он на панели «Доступ к API» в настройках). В качестве типа клиента загрузки выберите SABnzbd.",
  "setup.apps.hostPort": "Хост и порт",
  "setup.apps.apiKey": "Ключ API",
  "setup.apps.showKey": "Показать ключ API",
  "setup.apps.connected": "Клиент подключён",
  "setup.apps.connectedBody": "{client} обратился к API с полным ключом API.",
  "setup.apps.waiting":
    "Ожидание первого обращения к API. Эта страница заметит его сама.",
  "setup.done.ready":
    "Всё готово к загрузке. Всё здесь можно изменить позже в настройках.",
  "setup.done.readyNamed":
    "{username}, всё готово к загрузке. Всё здесь можно изменить позже в настройках.",
  "setup.done.stepDone": "Готово",
  "setup.done.stepSkipped": "Пропущено",
  "setup.done.stepNotDone": "Не выполнено",
  "setup.done.open": "Открыть панель",
  "setup.account.exists": "Учётная запись администратора существует",
  "setup.account.signedInAs": "Вы вошли как {username}.",
  "setup.account.body":
    "Ключами можно управлять в разделе «Настройки», «Пользователи».",
  "setup.title.account": "Ваша учётная запись администратора",
  "setup.title.server": "Добавьте первый сервер Usenet",
  "setup.title.storage": "Проверьте папки и добавьте категории",
  "setup.title.apps": "Подключите приложение",
  "setup.title.done": "Всё готово",
  "setup.main.free": "свободно {size}",
  "setup.main.firstRun": "Первый запуск",
  "setup.main.heading": "Настройка gonzbd примерно за две минуты",
  "setup.main.intro":
    "Возьмите конфигурацию SABnzbd, и большая часть заполнится сама: серверы, ключи, категории и пути. Очереди и история не импортируются.",
  "setup.main.stateFolder": "Папка состояния",
  "setup.main.step": "Шаг {step} из {total}",
  "setup.main.skipSetup": "Пропустить настройку",
  "setup.main.loading": "Загрузка мастера настройки…",
} satisfies Record<keyof typeof setup, string>;
