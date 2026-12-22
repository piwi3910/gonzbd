import type { auth } from "../en/auth.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRAuth = {
  "auth.forms.passwordShort": "A senha deve ter pelo menos 8 caracteres",
  "auth.forms.passwordMismatch": "As senhas não coincidem",
  "auth.forms.title": "Configurar o gonzbd",
  "auth.forms.intro": "Crie a conta de administrador.",
  "auth.forms.username": "Nome de usuário",
  "auth.forms.password": "Senha",
  "auth.forms.confirm": "Confirmar senha",
  "auth.forms.create": "Criar conta",
  "auth.login.noPasskeys":
    "Este navegador não oferece suporte a chaves de acesso (passkeys). Use sua senha.",
  "auth.login.title": "Entrar no gonzbd",
  "auth.login.passkey": "Entrar com uma chave de acesso",
  "auth.login.orPassword": "ou com uma senha",
  "auth.login.username": "Nome de usuário",
  "auth.login.password": "Senha",
  "auth.login.totpNote":
    "Digite o código de 6 dígitos do seu aplicativo autenticador.",
  "auth.login.recoveryNote":
    "Digite um dos códigos de recuperação que você salvou. Cada um funciona uma vez.",
  "auth.login.totpCode": "Código de dois fatores",
  "auth.login.recoveryCode": "Código de recuperação",
  "auth.login.useRecovery": "Usar um código de recuperação",
  "auth.login.useTotp": "Usar um código do autenticador",
  "auth.login.remember": "Manter-me conectado neste dispositivo por 30 dias",
  "auth.login.verify": "Verificar",
  "auth.login.signIn": "Entrar",
  "auth.login.forgot": "Esqueceu? Execute {command} no contêiner.",
  "auth.webauthn.noneChosen": "Nenhuma chave de acesso foi escolhida",
  "auth.webauthn.noneCreated": "Nenhuma chave de acesso foi criada",
} satisfies Record<keyof typeof auth, string>;
