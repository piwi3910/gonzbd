import type { auth } from "../en/auth.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itAuth = {
  "auth.forms.passwordShort": "La password deve contenere almeno 8 caratteri",
  "auth.forms.passwordMismatch": "Le password non corrispondono",
  "auth.forms.title": "Configura Gonzo",
  "auth.forms.intro": "Creare l’account amministratore.",
  "auth.forms.username": "Nome utente",
  "auth.forms.password": "Password",
  "auth.forms.confirm": "Conferma password",
  "auth.forms.create": "Crea account",
  "auth.login.noPasskeys":
    "Questo browser non supporta le passkey. Usare la password.",
  "auth.login.title": "Accedi a Gonzo",
  "auth.login.passkey": "Accedi con una passkey",
  "auth.login.orPassword": "oppure con una password",
  "auth.login.username": "Nome utente",
  "auth.login.password": "Password",
  "auth.login.totpNote":
    "Inserire il codice a 6 cifre dell’app di autenticazione.",
  "auth.login.recoveryNote":
    "Inserire uno dei codici di recupero salvati. Ognuno funziona una sola volta.",
  "auth.login.totpCode": "Codice a due fattori",
  "auth.login.recoveryCode": "Codice di recupero",
  "auth.login.useRecovery": "Usa un codice di recupero",
  "auth.login.useTotp": "Usa un codice di autenticazione",
  "auth.login.remember":
    "Mantieni l’accesso su questo dispositivo per 30 giorni",
  "auth.login.verify": "Verifica",
  "auth.login.signIn": "Accedi",
  "auth.login.forgot":
    "Password dimenticata? Eseguire {command} nel container.",
  "auth.webauthn.noneChosen": "Nessuna passkey scelta",
  "auth.webauthn.noneCreated": "Nessuna passkey creata",
  "auth.login.tagline":
    "Usenet, torrent, debrid, HTTP e file remoti in un unico posto",
} satisfies Record<keyof typeof auth, string>;
