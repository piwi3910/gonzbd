import type { tabstatus } from "../en/tabstatus.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruTabstatus = {
  "tabstatus.queued": "В очереди: {count}",
  "tabstatus.paused": "Пауза",
  "tabstatus.section.title": "Вкладка браузера и значок приложения",
  "tabstatus.section.description":
    "Что gonzbd показывает, пока эта страница находится в фоне",
  "tabstatus.pref":
    "Показывать состояние загрузки на вкладке браузера и значке приложения",
  "tabstatus.pref.hint":
    "Скорость, число заданий и прогресс в заголовке вкладки, кольцо прогресса на значке вкладки и, для установленного приложения, число заданий на значке на панели задач или в Dock. Хранится в этом браузере для вашей учётной записи",
} satisfies Record<keyof typeof tabstatus, string>;
