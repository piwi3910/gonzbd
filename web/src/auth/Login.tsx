import { useState, type SyntheticEvent } from "react";
import { ApiError, login, type SessionState } from "../api/client.ts";
import { Button, Checkbox, Input } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import logo from "../ds/assets/gonzo-logo.png";
import { isCancelled, passkeyLogin, passkeysSupported } from "./webauthn.ts";
import "./login.css";

interface Props {
  onDone: (s: SessionState) => void;
  /** The signed-out session; it says whether passkeys can be offered. */
  session?: Pick<SessionState, "passkeysAvailable">;
  /** Why a sign-in link did not work, shown before anything is typed. */
  notice?: string;
}

type Step = "password" | "totp" | "recovery";

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : t("common.somethingWentWrong");
}

/** The sign-in page of the Login artboard, with the two-factor step after a right password. */
export function LoginPage({ onDone, session, notice }: Props) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [remember, setRemember] = useState(false);
  const [code, setCode] = useState("");
  const [step, setStep] = useState<Step>("password");
  const [error, setError] = useState(notice ?? "");
  const [busy, setBusy] = useState(false);

  async function attempt(second?: { totp?: string; recoveryCode?: string }) {
    setError("");
    setBusy(true);
    try {
      onDone(await login(username.trim(), password, { remember, ...second }));
    } catch (err) {
      if (err instanceof ApiError && err.totpRequired) {
        setStep("totp");
        setCode("");
      } else setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (step === "password") return void attempt();
    const v = code.trim();
    void attempt(step === "totp" ? { totp: v } : { recoveryCode: v });
  }

  async function withPasskey() {
    setError("");
    if (!passkeysSupported()) {
      setError(t("auth.login.noPasskeys"));
      return;
    }
    setBusy(true);
    try {
      onDone(await passkeyLogin(remember));
    } catch (err) {
      if (!isCancelled(err)) setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  function switchTo(next: Step) {
    setStep(next);
    setCode("");
    setError("");
  }

  const second = step !== "password";
  return (
    <main className="gz-login">
      <form className="az-card gz-login__card" onSubmit={submit} noValidate>
        <div className="gz-login__brand">
          <img src={logo} alt="gonzo" />
          <h1>{t("auth.login.title")}</h1>
          <p className="gz-login__tagline">{t("auth.login.tagline")}</p>
          <span className="gz-mono">{window.location.host}</span>
        </div>

        {!second && session?.passkeysAvailable && (
          <>
            <Button
              variant="primary"
              size="md"
              icon="key-round"
              block
              disabled={busy}
              onClick={() => void withPasskey()}
            >
              {t("auth.login.passkey")}
            </Button>
            <div className="gz-login__or">{t("auth.login.orPassword")}</div>
          </>
        )}

        {!second && (
          <>
            <Input
              size="sm"
              label={t("auth.login.username")}
              autoComplete="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
            <Input
              size="sm"
              label={t("auth.login.password")}
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </>
        )}

        {second && (
          <>
            <p className="gz-login__note">
              {step === "totp"
                ? t("auth.login.totpNote")
                : t("auth.login.recoveryNote")}
            </p>
            {step === "totp" ? (
              <Input
                label={t("auth.login.totpCode")}
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                mono
                autoFocus
                value={code}
                onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
              />
            ) : (
              <Input
                label={t("auth.login.recoveryCode")}
                autoComplete="off"
                mono
                autoFocus
                value={code}
                onChange={(e) => setCode(e.target.value)}
              />
            )}
            <div className="gz-login__links">
              <button
                type="button"
                className="gz-login__link"
                onClick={() => switchTo(step === "totp" ? "recovery" : "totp")}
              >
                {step === "totp"
                  ? t("auth.login.useRecovery")
                  : t("auth.login.useTotp")}
              </button>
              <button
                type="button"
                className="gz-login__link"
                onClick={() => switchTo("password")}
              >
                {t("common.back")}
              </button>
            </div>
          </>
        )}

        {!second && (
          <Checkbox
            label={t("auth.login.remember")}
            checked={remember}
            onChange={(e) => setRemember(e.target.checked)}
          />
        )}

        {error && (
          <p className="gz-login__error" role="alert">
            {error}
          </p>
        )}

        <Button
          variant="secondary"
          size="md"
          type="submit"
          block
          disabled={busy || (second && code.trim() === "")}
        >
          {second ? t("auth.login.verify") : t("auth.login.signIn")}
        </Button>

        <p className="gz-login__foot">
          {t("auth.login.forgot", { command: "gonzod reset-password" })}
        </p>
      </form>
    </main>
  );
}
