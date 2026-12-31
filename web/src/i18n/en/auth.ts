// Messages of the auth area. Keys: auth.<component>.<name>, camelCase (docs/translations.md).
export const auth = {
  "auth.forms.passwordShort": "Password must be at least 8 characters",
  "auth.forms.passwordMismatch": "Passwords do not match",
  "auth.forms.title": "Set up Gonzo",
  "auth.forms.intro": "Create the administrator account.",
  "auth.forms.username": "Username",
  "auth.forms.password": "Password",
  "auth.forms.confirm": "Confirm password",
  "auth.forms.create": "Create account",
  "auth.login.noPasskeys":
    "This browser does not support passkeys. Use your password.",
  "auth.login.title": "Sign in to Gonzo",
  "auth.login.passkey": "Sign in with a passkey",
  "auth.login.orPassword": "or with a password",
  "auth.login.username": "Username",
  "auth.login.password": "Password",
  "auth.login.totpNote": "Enter the 6-digit code from your authenticator app.",
  "auth.login.recoveryNote":
    "Enter one of the recovery codes you saved. Each works once.",
  "auth.login.totpCode": "Two-factor code",
  "auth.login.recoveryCode": "Recovery code",
  "auth.login.useRecovery": "Use a recovery code",
  "auth.login.useTotp": "Use an authenticator code",
  "auth.login.remember": "Keep me signed in on this device for 30 days",
  "auth.login.verify": "Verify",
  "auth.login.signIn": "Sign in",
  "auth.login.forgot": "Forgot it? Run {command} in the container.",
  "auth.webauthn.noneChosen": "No passkey was chosen",
  "auth.webauthn.noneCreated": "No passkey was created",
  "auth.login.tagline":
    "Usenet, torrents, debrid, HTTP and remote files in one place",
} as const;
