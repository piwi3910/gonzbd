import type { setup } from "../en/setup.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruSetup = {
  "setup.pill.account": "Учётная запись",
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
    "Gonzo проверяет, что может писать в обе папки, и сколько в них места. Проверка ничего не создаёт и не записывает.",
  "setup.storage.checkFailed": "Не удалось проверить папки",
  "setup.storage.categories": "Категории",
  "setup.storage.categoriesLead":
    "Категория раскладывает завершённые загрузки по своей папке. Приложение, которое добавляет ваши загрузки, присылает свою категорию, поэтому добавьте те, что используете, например tv и movies.",
  "setup.storage.noCategory": "Категорий пока нет.",
  "setup.storage.category": "Категория",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Папка",
  "setup.apps.lead":
    "Другие программы обращаются к Gonzo через его API. В программе добавьте клиент загрузки со значениями ниже. Эта страница сама заметит первый вызов.",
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
  "setup.main.heading": "Настройка Gonzo примерно за две минуты",
  "setup.main.intro":
    "Выберите протоколы, которыми будете пользоваться, и Gonzo проведёт вас по каждому. Возьмите конфигурацию SABnzbd, и серверы, ключи, категории и пути заполнятся сами. Очереди и история не импортируются.",
  "setup.main.stateFolder": "Папка состояния",
  "setup.main.step": "Шаг {step} из {total}",
  "setup.main.skipSetup": "Пропустить настройку",
  "setup.main.loading": "Загрузка мастера настройки…",
  "setup.pill.protocols": "Протоколы",
  "setup.apps.sab.title": "API SABnzbd",
  "setup.apps.sab.lead":
    "Для загрузок из Usenet. Выберите SABnzbd как тип клиента загрузки и используйте полный ключ API (он на панели «Доступ к API» в настройках).",
  "setup.apps.copy": "Копировать: {what}",
  "setup.apps.copied": "Скопировано",
  "setup.apps.copyFailed": "Не удалось скопировать",
  "setup.apps.qbit.title": "API qBittorrent",
  "setup.apps.qbit.lead":
    "Для торрентов. В другой программе выберите qBittorrent как тип клиента загрузки и введите эти значения.",
  "setup.apps.qbit.off": "API, совместимый с qBittorrent, выключен.",
  "setup.apps.qbit.open": "Включите его в разделе «Интеграции»",
  "setup.apps.qbit.password":
    "Пароль: ключ API (основной или для приложения) либо пароль, заданный в разделе «Интеграции». При использовании ключа имя пользователя игнорируется.",
  "setup.title.protocols": "Выберите, что вы будете загружать",
  "setup.title.torrent": "Настройка BitTorrent",
  "setup.title.debrid": "Добавление аккаунта debrid",
  "setup.title.remote": "Добавление удалённого источника",
  "setup.title.web": "Настройка веб-сайтов",
  "setup.protocols.lead":
    "Выберите каждый протокол, которым будете пользоваться. У каждого свой шаг, остальные не мешают. Другой протокол можно настроить позже на его странице.",
  "setup.protocols.legend": "Протоколы",
  "setup.protocols.none":
    "Выберите хотя бы один протокол или пропустите этот шаг.",
  "setup.protocols.hint.nzb":
    "Файлы NZB, которые загружаются у вашего провайдера Usenet.",
  "setup.protocols.hint.torrent":
    "Торрент-файлы и magnet-ссылки, при желании через VPN или прокси.",
  "setup.protocols.hint.debrid":
    "Сервис debrid получает за вас торренты и ссылки файлообменников.",
  "setup.protocols.hint.remote": "Файлы на серверах FTP, SFTP, WebDAV или S3.",
  "setup.protocols.hint.http": "Ссылки на файлы в интернете.",
  "setup.protocol.ready": "Этот шаг выполнен",
  "setup.protocol.lead.torrent":
    "Выберите, откуда выходит торрент-трафик. «Напрямую» показывает ваш адрес другим пирам; интерфейс VPN или прокси SOCKS5 его скрывает. Индексаторы и раздача настраиваются на странице BitTorrent. «Продолжить» сохраняет то, что показано здесь.",
  "setup.protocol.lead.debrid":
    "Добавьте токен API сервиса debrid. Он хранится как секрет, и его можно проверить перед продолжением.",
  "setup.protocol.lead.remote":
    "Добавьте расположение FTP, SFTP, WebDAV или S3. Gonzo покажет его файлы и загрузит их.",
  "setup.protocol.lead.web":
    "Веб-файлы загружаются без настройки. Добавляйте сайт, только если ему нужны cookie для входа или заголовок, либо продолжайте.",
} satisfies Record<keyof typeof setup, string>;
