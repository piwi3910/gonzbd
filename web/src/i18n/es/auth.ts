import type { auth } from "../en/auth.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esAuth = {
  "auth.forms.passwordShort": "La contraseña debe tener al menos 8 caracteres",
  "auth.forms.passwordMismatch": "Las contraseñas no coinciden",
  "auth.forms.title": "Configurar Gonzo",
  "auth.forms.intro": "Cree la cuenta de administrador.",
  "auth.forms.username": "Nombre de usuario",
  "auth.forms.password": "Contraseña",
  "auth.forms.confirm": "Confirmar contraseña",
  "auth.forms.create": "Crear cuenta",
  "auth.login.noPasskeys":
    "Este navegador no admite llaves de acceso. Use su contraseña.",
  "auth.login.title": "Iniciar sesión en Gonzo",
  "auth.login.passkey": "Iniciar sesión con una llave de acceso",
  "auth.login.orPassword": "o con una contraseña",
  "auth.login.username": "Nombre de usuario",
  "auth.login.password": "Contraseña",
  "auth.login.totpNote":
    "Introduzca el código de 6 dígitos de su aplicación de autenticación.",
  "auth.login.recoveryNote":
    "Introduzca uno de los códigos de recuperación que guardó. Cada uno funciona una sola vez.",
  "auth.login.totpCode": "Código de dos factores",
  "auth.login.recoveryCode": "Código de recuperación",
  "auth.login.useRecovery": "Usar un código de recuperación",
  "auth.login.useTotp": "Usar un código de autenticación",
  "auth.login.remember":
    "Mantener mi sesión iniciada en este dispositivo durante 30 días",
  "auth.login.verify": "Verificar",
  "auth.login.signIn": "Iniciar sesión",
  "auth.login.forgot": "¿Lo olvidó? Ejecute {command} en el contenedor.",
  "auth.webauthn.noneChosen": "No se eligió ninguna llave de acceso",
  "auth.webauthn.noneCreated": "No se creó ninguna llave de acceso",
  "auth.login.tagline":
    "Usenet, torrents, debrid, HTTP y archivos remotos en un solo lugar",
} satisfies Record<keyof typeof auth, string>;
