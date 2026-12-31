import type { auth } from "../en/auth.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plAuth = {
  "auth.forms.passwordShort": "Hasło musi mieć co najmniej 8 znaków",
  "auth.forms.passwordMismatch": "Hasła nie są zgodne",
  "auth.forms.title": "Konfiguracja Gonzo",
  "auth.forms.intro": "Utwórz konto administratora.",
  "auth.forms.username": "Nazwa użytkownika",
  "auth.forms.password": "Hasło",
  "auth.forms.confirm": "Potwierdź hasło",
  "auth.forms.create": "Utwórz konto",
  "auth.login.noPasskeys":
    "Ta przeglądarka nie obsługuje kluczy dostępu. Użyj hasła.",
  "auth.login.title": "Logowanie do Gonzo",
  "auth.login.passkey": "Zaloguj się kluczem dostępu",
  "auth.login.orPassword": "lub hasłem",
  "auth.login.username": "Nazwa użytkownika",
  "auth.login.password": "Hasło",
  "auth.login.totpNote": "Wpisz 6-cyfrowy kod z aplikacji uwierzytelniającej.",
  "auth.login.recoveryNote":
    "Wpisz jeden z zapisanych kodów odzyskiwania. Każdy działa tylko raz.",
  "auth.login.totpCode": "Kod dwuskładnikowy",
  "auth.login.recoveryCode": "Kod odzyskiwania",
  "auth.login.useRecovery": "Użyj kodu odzyskiwania",
  "auth.login.useTotp": "Użyj kodu z aplikacji uwierzytelniającej",
  "auth.login.remember": "Zapamiętaj mnie na tym urządzeniu na 30 dni",
  "auth.login.verify": "Zweryfikuj",
  "auth.login.signIn": "Zaloguj się",
  "auth.login.forgot": "Nie pamiętasz? Uruchom {command} w kontenerze.",
  "auth.webauthn.noneChosen": "Nie wybrano klucza dostępu",
  "auth.webauthn.noneCreated": "Nie utworzono klucza dostępu",
  "auth.login.tagline":
    "Usenet, torrenty, debrid, HTTP i pliki zdalne w jednym miejscu",
} satisfies Record<keyof typeof auth, string>;
