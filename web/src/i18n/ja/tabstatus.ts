import type { tabstatus } from "../en/tabstatus.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaTabstatus = {
  "tabstatus.queued": "待機中 {count} 件",
  "tabstatus.paused": "一時停止中",
  "tabstatus.section.title": "ブラウザータブとアプリアイコン",
  "tabstatus.section.description":
    "このページがバックグラウンドにあるときに gonzbd が表示する内容",
  "tabstatus.pref": "ブラウザータブとアプリアイコンにダウンロード状況を表示",
  "tabstatus.pref.hint":
    "タブのタイトルに速度、ジョブ数、進捗を表示し、タブのアイコンに進捗リングを表示します。インストール済みアプリでは、タスクバーまたはDockのアイコンにジョブ数も表示します。このブラウザー内にアカウントごとに保存されます",
} satisfies Record<keyof typeof tabstatus, string>;
