import type { auth } from "../en/auth.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frAuth = {
  "auth.forms.passwordShort":
    "Le mot de passe doit comporter au moins 8 caractères",
  "auth.forms.passwordMismatch": "Les mots de passe ne correspondent pas",
  "auth.forms.title": "Configurer Gonzo",
  "auth.forms.intro": "Créez le compte administrateur.",
  "auth.forms.username": "Nom d'utilisateur",
  "auth.forms.password": "Mot de passe",
  "auth.forms.confirm": "Confirmer le mot de passe",
  "auth.forms.create": "Créer le compte",
  "auth.login.noPasskeys":
    "Ce navigateur ne prend pas en charge les clés d'accès. Utilisez votre mot de passe.",
  "auth.login.title": "Se connecter à Gonzo",
  "auth.login.passkey": "Se connecter avec une clé d'accès",
  "auth.login.orPassword": "ou avec un mot de passe",
  "auth.login.username": "Nom d'utilisateur",
  "auth.login.password": "Mot de passe",
  "auth.login.totpNote":
    "Saisissez le code à 6 chiffres de votre application d'authentification.",
  "auth.login.recoveryNote":
    "Saisissez l'un des codes de récupération que vous avez enregistrés. Chacun ne fonctionne qu'une fois.",
  "auth.login.totpCode": "Code à deux facteurs",
  "auth.login.recoveryCode": "Code de récupération",
  "auth.login.useRecovery": "Utiliser un code de récupération",
  "auth.login.useTotp": "Utiliser un code d'authentification",
  "auth.login.remember": "Me garder connecté sur cet appareil pendant 30 jours",
  "auth.login.verify": "Vérifier",
  "auth.login.signIn": "Se connecter",
  "auth.login.forgot": "Oublié ? Exécutez {command} dans le conteneur.",
  "auth.webauthn.noneChosen": "Aucune clé d'accès n'a été choisie",
  "auth.webauthn.noneCreated": "Aucune clé d'accès n'a été créée",
  "auth.login.tagline":
    "Usenet, torrents, debrid, HTTP et fichiers distants au même endroit",
} satisfies Record<keyof typeof auth, string>;
