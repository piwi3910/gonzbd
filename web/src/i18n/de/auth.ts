import type { auth } from "../en/auth.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deAuth = {
  "auth.forms.passwordShort":
    "Das Passwort muss mindestens 8 Zeichen lang sein",
  "auth.forms.passwordMismatch": "Die Passwörter stimmen nicht überein",
  "auth.forms.title": "Gonzo einrichten",
  "auth.forms.intro": "Erstellen Sie das Administratorkonto.",
  "auth.forms.username": "Benutzername",
  "auth.forms.password": "Passwort",
  "auth.forms.confirm": "Passwort bestätigen",
  "auth.forms.create": "Konto erstellen",
  "auth.login.noPasskeys":
    "Dieser Browser unterstützt keine Passkeys. Verwenden Sie Ihr Passwort.",
  "auth.login.title": "Bei Gonzo anmelden",
  "auth.login.passkey": "Mit Passkey anmelden",
  "auth.login.orPassword": "oder mit Passwort",
  "auth.login.username": "Benutzername",
  "auth.login.password": "Passwort",
  "auth.login.totpNote":
    "Geben Sie den 6-stelligen Code aus Ihrer Authenticator-App ein.",
  "auth.login.recoveryNote":
    "Geben Sie einen Ihrer gespeicherten Wiederherstellungscodes ein. Jeder gilt nur einmal.",
  "auth.login.totpCode": "Zwei-Faktor-Code",
  "auth.login.recoveryCode": "Wiederherstellungscode",
  "auth.login.useRecovery": "Wiederherstellungscode verwenden",
  "auth.login.useTotp": "Authenticator-Code verwenden",
  "auth.login.remember": "Auf diesem Gerät 30 Tage angemeldet bleiben",
  "auth.login.verify": "Bestätigen",
  "auth.login.signIn": "Anmelden",
  "auth.login.forgot": "Vergessen? Führen Sie {command} im Container aus.",
  "auth.webauthn.noneChosen": "Es wurde kein Passkey ausgewählt",
  "auth.webauthn.noneCreated": "Es wurde kein Passkey erstellt",
  "auth.login.tagline":
    "Usenet, Torrents, Debrid, HTTP und Remote-Dateien an einem Ort",
} satisfies Record<keyof typeof auth, string>;
