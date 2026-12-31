import type { auth } from "../en/auth.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruAuth = {
  "auth.forms.passwordShort": "Пароль должен содержать не менее 8 символов",
  "auth.forms.passwordMismatch": "Пароли не совпадают",
  "auth.forms.title": "Настройка Gonzo",
  "auth.forms.intro": "Создайте учётную запись администратора.",
  "auth.forms.username": "Имя пользователя",
  "auth.forms.password": "Пароль",
  "auth.forms.confirm": "Подтвердите пароль",
  "auth.forms.create": "Создать учётную запись",
  "auth.login.noPasskeys":
    "Этот браузер не поддерживает passkey. Используйте пароль.",
  "auth.login.title": "Вход в Gonzo",
  "auth.login.passkey": "Войти с помощью passkey",
  "auth.login.orPassword": "или с паролем",
  "auth.login.username": "Имя пользователя",
  "auth.login.password": "Пароль",
  "auth.login.totpNote": "Введите 6-значный код из приложения-аутентификатора.",
  "auth.login.recoveryNote":
    "Введите один из сохранённых кодов восстановления. Каждый действует один раз.",
  "auth.login.totpCode": "Код двухфакторной аутентификации",
  "auth.login.recoveryCode": "Код восстановления",
  "auth.login.useRecovery": "Использовать код восстановления",
  "auth.login.useTotp": "Использовать код аутентификатора",
  "auth.login.remember": "Оставаться в системе на этом устройстве 30 дней",
  "auth.login.verify": "Подтвердить",
  "auth.login.signIn": "Войти",
  "auth.login.forgot": "Забыли? Выполните {command} в контейнере.",
  "auth.webauthn.noneChosen": "Passkey не выбран",
  "auth.webauthn.noneCreated": "Passkey не создан",
  "auth.login.tagline":
    "Usenet, торренты, debrid, HTTP и удалённые файлы в одном месте",
} satisfies Record<keyof typeof auth, string>;
