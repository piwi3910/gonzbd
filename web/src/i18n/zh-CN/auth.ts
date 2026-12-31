import type { auth } from "../en/auth.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNAuth = {
  "auth.forms.passwordShort": "密码至少需要 8 个字符",
  "auth.forms.passwordMismatch": "两次输入的密码不一致",
  "auth.forms.title": "设置 Gonzo",
  "auth.forms.intro": "创建管理员账户。",
  "auth.forms.username": "用户名",
  "auth.forms.password": "密码",
  "auth.forms.confirm": "确认密码",
  "auth.forms.create": "创建账户",
  "auth.login.noPasskeys": "此浏览器不支持通行密钥。请使用密码。",
  "auth.login.title": "登录 Gonzo",
  "auth.login.passkey": "使用通行密钥登录",
  "auth.login.orPassword": "或使用密码",
  "auth.login.username": "用户名",
  "auth.login.password": "密码",
  "auth.login.totpNote": "请输入身份验证器应用中的 6 位验证码。",
  "auth.login.recoveryNote":
    "请输入您保存的一个恢复码。每个恢复码只能使用一次。",
  "auth.login.totpCode": "双重验证码",
  "auth.login.recoveryCode": "恢复码",
  "auth.login.useRecovery": "使用恢复码",
  "auth.login.useTotp": "使用身份验证器验证码",
  "auth.login.remember": "在此设备上保持登录 30 天",
  "auth.login.verify": "验证",
  "auth.login.signIn": "登录",
  "auth.login.forgot": "忘记了？请在容器中运行 {command}。",
  "auth.webauthn.noneChosen": "未选择通行密钥",
  "auth.webauthn.noneCreated": "未创建通行密钥",
  "auth.login.tagline": "Usenet、种子、debrid、HTTP 和远程文件，集中在一处",
} satisfies Record<keyof typeof auth, string>;
