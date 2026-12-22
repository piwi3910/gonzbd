import type { dscp } from "../en/dscp.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruDscp = {
  "dscp.title": "Маркировка трафика (DSCP)",
  "dscp.description":
    "Помечайте то, что отправляет gonzbd, значением DSCP для каждого вида трафика, чтобы маршрутизатор, распределяющий очереди по классам, мог дать загрузкам низкий приоритет без привязки к портам или адресам. Маркируются только пакеты, которые отправляет gonzbd; маркировка входящих данных выполняется на маршрутизаторе (см. документацию).",
  "dscp.enable": "Маркировать трафик",
  "dscp.enable.hint":
    "По умолчанию выключено: пока оно выключено, gonzbd не задаёт параметр сокета. Изменение применяется к новым соединениям без перезапуска; открытые соединения сохраняют прежнее значение. Для загрузок рекомендуется CS1 (низкий приоритет).",
  "dscp.class.usenet": "Загрузки из Usenet",
  "dscp.class.usenet.hint":
    "Каждое соединение с новостным сервером, включая альтернативные адреса. При работе через прокси маркируется только соединение, которое gonzbd открывает к прокси.",
  "dscp.class.download": "Прочие исходящие загрузки",
  "dscp.class.download.hint":
    "Получение файлов NZB по адресу, а позднее и другие источники загрузки.",
  "dscp.class.api": "Обращения к индексаторам и интеграциям",
  "dscp.class.api.hint":
    "Обращения к индексаторам и интеграциям, а также вебхуки.",
  "dscp.class.web": "Веб-интерфейс и ответы API",
  "dscp.class.web.hint":
    "То, что gonzbd отдаёт браузерам и приложениям, использующим его API.",
  "dscp.value.none": "Не маркировать",
  "dscp.value.number": "Число (от 0 до 63)",
  "dscp.number.aria": "{class}: число DSCP от 0 до 63",
  "dscp.number.invalid": "Введите целое число от 0 до 63",
  "dscp.save": "Сохранить маркировку трафика",
  "dscp.saved": "Маркировка трафика сохранена",
  "dscp.footerNote": "Новые соединения сразу используют изменение",
  "dscp.loadFailed": "Не удалось загрузить маркировку трафика",
  "dscp.status.off": "Выкл.",
  "dscp.status.pending": "Ожидание соединения",
  "dscp.status.ok": "Маркируется",
  "dscp.status.refused": "Отклонено системой",
  "dscp.refused.detail":
    "Система ответила: {error}. gonzbd продолжает работать без маркировки.",
  "diagnostics.dscp.title": "Маркировка трафика (DSCP)",
  "diagnostics.dscp.sub":
    "Маркируется ли каждый вид трафика и приняла ли система метку.",
  "diagnostics.dscp.off":
    "Маркировка выключена. Включите её в разделе «Настройки», «Сеть».",
  "diagnostics.dscp.value": "Значение",
  "diagnostics.dscp.counts": "маркируется: {marked}, отклонено: {refused}",
  "diagnostics.dscp.settings": "Настройки",
} satisfies Record<keyof typeof dscp, string>;
