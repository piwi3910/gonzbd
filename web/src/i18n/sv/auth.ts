import type { auth } from "../en/auth.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svAuth = {
  "auth.forms.passwordShort": "Lösenordet måste vara minst 8 tecken",
  "auth.forms.passwordMismatch": "Lösenorden matchar inte",
  "auth.forms.title": "Konfigurera Gonzo",
  "auth.forms.intro": "Skapa administratörskontot.",
  "auth.forms.username": "Användarnamn",
  "auth.forms.password": "Lösenord",
  "auth.forms.confirm": "Bekräfta lösenordet",
  "auth.forms.create": "Skapa konto",
  "auth.login.noPasskeys":
    "Den här webbläsaren stöder inte passkeys. Använd ditt lösenord.",
  "auth.login.title": "Logga in på Gonzo",
  "auth.login.passkey": "Logga in med en passkey",
  "auth.login.orPassword": "eller med ett lösenord",
  "auth.login.username": "Användarnamn",
  "auth.login.password": "Lösenord",
  "auth.login.totpNote":
    "Ange den sexsiffriga koden från din autentiseringsapp.",
  "auth.login.recoveryNote":
    "Ange en av de återställningskoder du sparade. Varje kod fungerar en gång.",
  "auth.login.totpCode": "Tvåfaktorskod",
  "auth.login.recoveryCode": "Återställningskod",
  "auth.login.useRecovery": "Använd en återställningskod",
  "auth.login.useTotp": "Använd en autentiseringskod",
  "auth.login.remember": "Håll mig inloggad på den här enheten i 30 dagar",
  "auth.login.verify": "Verifiera",
  "auth.login.signIn": "Logga in",
  "auth.login.forgot": "Glömt det? Kör {command} i containern.",
  "auth.webauthn.noneChosen": "Ingen passkey valdes",
  "auth.webauthn.noneCreated": "Ingen passkey skapades",
  "auth.login.tagline":
    "Usenet, torrenter, debrid, HTTP och fjärrfiler på ett ställe",
} satisfies Record<keyof typeof auth, string>;
