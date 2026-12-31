import type { auth } from "../en/auth.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csAuth = {
  "auth.forms.passwordShort": "Heslo musí mít alespoň 8 znaků",
  "auth.forms.passwordMismatch": "Hesla se neshodují",
  "auth.forms.title": "Nastavení Gonzo",
  "auth.forms.intro": "Vytvořte účet správce.",
  "auth.forms.username": "Uživatelské jméno",
  "auth.forms.password": "Heslo",
  "auth.forms.confirm": "Potvrzení hesla",
  "auth.forms.create": "Vytvořit účet",
  "auth.login.noPasskeys":
    "Tento prohlížeč nepodporuje přístupové klíče. Použijte heslo.",
  "auth.login.title": "Přihlášení do Gonzo",
  "auth.login.passkey": "Přihlásit se přístupovým klíčem",
  "auth.login.orPassword": "nebo heslem",
  "auth.login.username": "Uživatelské jméno",
  "auth.login.password": "Heslo",
  "auth.login.totpNote": "Zadejte 6místný kód z ověřovací aplikace.",
  "auth.login.recoveryNote":
    "Zadejte jeden z uložených záložních kódů. Každý lze použít jen jednou.",
  "auth.login.totpCode": "Kód dvoufázového ověření",
  "auth.login.recoveryCode": "Záložní kód",
  "auth.login.useRecovery": "Použít záložní kód",
  "auth.login.useTotp": "Použít kód z ověřovací aplikace",
  "auth.login.remember": "Zůstat na tomto zařízení přihlášen na 30 dní",
  "auth.login.verify": "Ověřit",
  "auth.login.signIn": "Přihlásit se",
  "auth.login.forgot": "Zapomněli jste heslo? Spusťte v kontejneru {command}.",
  "auth.webauthn.noneChosen": "Nebyl vybrán žádný přístupový klíč",
  "auth.webauthn.noneCreated": "Nebyl vytvořen žádný přístupový klíč",
  "auth.login.tagline":
    "Usenet, torrenty, debrid, HTTP a vzdálené soubory na jednom místě",
} satisfies Record<keyof typeof auth, string>;
