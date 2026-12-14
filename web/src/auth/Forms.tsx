import { useId, useState, type SyntheticEvent } from "react";
import { setup, type SessionState } from "../api/client.ts";
import { t } from "../i18n/index.ts";

interface Props {
  onDone: (s: SessionState) => void;
}

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : t("common.somethingWentWrong");
}

export function SetupPage({ onDone }: Props) {
  const id = useId();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (password.length < 8) return setError(t("auth.forms.passwordShort"));
    if (password !== confirm) return setError(t("auth.forms.passwordMismatch"));
    setError("");
    setBusy(true);
    try {
      onDone(await setup(username.trim(), password));
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="auth">
      <h1>{t("auth.forms.title")}</h1>
      <p>{t("auth.forms.intro")}</p>
      <form onSubmit={submit} noValidate>
        <label htmlFor={`${id}-user`}>{t("auth.forms.username")}</label>
        <input
          id={`${id}-user`}
          autoComplete="username"
          required
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        <label htmlFor={`${id}-pw`}>{t("auth.forms.password")}</label>
        <input
          id={`${id}-pw`}
          type="password"
          autoComplete="new-password"
          required
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <label htmlFor={`${id}-confirm`}>{t("auth.forms.confirm")}</label>
        <input
          id={`${id}-confirm`}
          type="password"
          autoComplete="new-password"
          required
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
        />
        {error && <p role="alert">{error}</p>}
        <button type="submit" disabled={busy}>
          {t("auth.forms.create")}
        </button>
      </form>
    </main>
  );
}
