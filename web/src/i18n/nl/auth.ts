import type { auth } from "../en/auth.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlAuth = {
  "auth.forms.passwordShort": "Het wachtwoord moet minstens 8 tekens lang zijn",
  "auth.forms.passwordMismatch": "De wachtwoorden komen niet overeen",
  "auth.forms.title": "Gonzo instellen",
  "auth.forms.intro": "Maak het beheerdersaccount aan.",
  "auth.forms.username": "Gebruikersnaam",
  "auth.forms.password": "Wachtwoord",
  "auth.forms.confirm": "Bevestig het wachtwoord",
  "auth.forms.create": "Account aanmaken",
  "auth.login.noPasskeys":
    "Deze browser ondersteunt geen passkeys. Log in met je wachtwoord.",
  "auth.login.title": "Inloggen bij Gonzo",
  "auth.login.passkey": "Inloggen met een passkey",
  "auth.login.orPassword": "of met een wachtwoord",
  "auth.login.username": "Gebruikersnaam",
  "auth.login.password": "Wachtwoord",
  "auth.login.totpNote":
    "Voer de code van 6 cijfers uit je authenticator-app in.",
  "auth.login.recoveryNote":
    "Voer een van de herstelcodes in die je hebt bewaard. Elke code werkt maar één keer.",
  "auth.login.totpCode": "Tweestapscode",
  "auth.login.recoveryCode": "Herstelcode",
  "auth.login.useRecovery": "Een herstelcode gebruiken",
  "auth.login.useTotp": "Een authenticatorcode gebruiken",
  "auth.login.remember": "Houd me 30 dagen ingelogd op dit apparaat",
  "auth.login.verify": "Controleren",
  "auth.login.signIn": "Inloggen",
  "auth.login.forgot": "Vergeten? Voer {command} uit in de container.",
  "auth.webauthn.noneChosen": "Er is geen passkey gekozen",
  "auth.webauthn.noneCreated": "Er is geen passkey aangemaakt",
  "auth.login.tagline":
    "Usenet, torrents, debrid, HTTP en externe bestanden op één plek",
} satisfies Record<keyof typeof auth, string>;
