import type { plugins } from "../en/plugins.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaPlugins = {
  "app.route.plugin": "プラグイン",
  "settings.panes.group.plugins": "プラグイン設定",
  "plugins.frame.failed": "プラグインのページを読み込めませんでした。",
  "plugins.page.loading": "プラグインのページを読み込み中",
  "plugins.page.eyebrow": "プラグイン",
  "plugins.page.title": "プラグインのページ",
  "plugins.page.frameTitle": "{title} (プラグイン {plugin})",
  "plugins.page.missing.title": "このプラグインのページは利用できません",
  "plugins.page.missing.body":
    "プラグインが無効か、削除されたか、このページがありません。",
  "plugins.page.missing.back": "ダッシュボードに戻る",
  "plugins.panel.aria": "{title} (プラグイン {plugin})",
  "plugins.panel.by": "プラグイン: {plugin}",
  "plugins.settings.what": "{plugin} の設定",
  "plugins.settings.save": "設定を保存",
  "plugins.settings.saved": "プラグイン設定を保存しました",
  "plugins.settings.nothingToSave": "変更はありません",
  "plugins.settings.footerNote":
    "{plugin} はこれらの値を自身のストレージに保持します。機密情報は再表示されず、バックアップでは暗号化されます。",
  "plugins.settings.defaultSub": "このプラグインの設定です。",
  "plugins.settings.off.title": "このプラグインは無効です",
  "plugins.settings.off.body":
    "{plugin} の設定は今のうちに入力できます。有効にすると使用されます。",
  "plugins.settings.secretSet":
    "保存済みです。置き換えるには入力してください。",
  "plugins.settings.clearSecret": "消去",
  "plugins.settings.none": "なし",
  "plugins.settings.listHint": "1 行に 1 件",
  "plugins.settings.missing.title": "このプラグインには設定がありません",
  "plugins.settings.missing.body":
    "プラグインが削除されたか、設定フォームがありません。",
  "plugins.settings.error.required": "この項目は必須です。",
  "plugins.settings.error.tooLong": "{max} 文字以内で入力してください。",
  "plugins.settings.error.pattern": "想定された形式ではありません。",
  "plugins.settings.error.number": "数値を入力してください。",
  "plugins.settings.error.whole": "整数を入力してください。",
  "plugins.settings.error.min": "{min} 以上にしてください。",
  "plugins.settings.error.max": "{max} 以下にしてください。",
  "plugins.settings.error.items": "{max} 件以内にしてください。",
} satisfies Record<keyof typeof plugins, string>;
