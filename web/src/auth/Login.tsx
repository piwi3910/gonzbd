import { useState, type SyntheticEvent } from "react";
import { ApiError, login, type SessionState } from "../api/client.ts";
import { Button, Checkbox, Input } from "../ds/index.ts";
import logo from "../ds/assets/gonzbd-logo.png";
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
  return e instanceof Error ? e.message : "Something went wrong";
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
      setError("This browser does not support passkeys. Use your password.");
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
          <img src={logo} alt="gonzbd" />
          <h1>Sign in to gonzbd</h1>
          <span className="gz-mono">{window.location.host}</span>
        </div>

        {!second && session?.passkeysAvailable && (
          <>
            <Button
              variant="primary"
              size="lg"
              icon="key-round"
              block
              disabled={busy}
              onClick={() => void withPasskey()}
            >
              Sign in with a passkey
            </Button>
            <div className="gz-login__or">or with a password</div>
          </>
        )}

        {!second && (
          <>
            <Input
              label="Username"
              autoComplete="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
            <Input
              label="Password"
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
                ? "Enter the 6-digit code from your authenticator app."
                : "Enter one of the recovery codes you saved. Each works once."}
            </p>
            {step === "totp" ? (
              <Input
                label="Two-factor code"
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
                label="Recovery code"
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
                  ? "Use a recovery code"
                  : "Use an authenticator code"}
              </button>
              <button
                type="button"
                className="gz-login__link"
                onClick={() => switchTo("password")}
              >
                Back
              </button>
            </div>
          </>
        )}

        {!second && (
          <Checkbox
            label="Keep me signed in on this device for 30 days"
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
          size="lg"
          type="submit"
          block
          disabled={busy || (second && code.trim() === "")}
        >
          {second ? "Verify" : "Sign in"}
        </Button>

        <p className="gz-login__foot">
          Forgot it? Run <span className="gz-mono">gonzbd reset-password</span>{" "}
          in the container.
        </p>
      </form>
    </main>
  );
}
