import { useCallback, useEffect, useRef, useState } from "react";
import {
  fetchSession,
  logout,
  onUnauthorized,
  tokenLogin,
  type SessionState,
} from "./api/client.ts";
import { SetupPage } from "./auth/Forms.tsx";
import { takeSignInToken } from "./auth/kioskLink.ts";
import { LoginPage } from "./auth/Login.tsx";
import { t } from "./i18n/index.ts";
import { Shell } from "./shell/Shell.tsx";

type Gate =
  | { kind: "loading" }
  | { kind: "error"; message: string }
  | { kind: "ready"; session: SessionState; notice?: string };

const signedOut: SessionState = {
  authenticated: false,
  setupRequired: false,
  username: "",
  csrfToken: "",
};

export default function App() {
  const [gate, setGate] = useState<Gate>({ kind: "loading" });

  // The outcome of a kiosk sign-in link the page was opened with: "" when it
  // worked, else why not. Kept in a ref so the effect React runs twice in
  // development waits for the one exchange instead of starting another.
  const kiosk = useRef<Promise<string> | null>(null);

  const load = useCallback(() => {
    const token = takeSignInToken();
    if (token) {
      kiosk.current = tokenLogin(token).then(
        () => "",
        (e: unknown) =>
          e instanceof Error && e.message
            ? e.message
            : t("app.app.badSignInLink"),
      );
    }
    const exchange = kiosk.current ?? Promise.resolve("");
    // Forget the outcome once used, so a later sign-out does not show it again.
    void exchange.then(() => {
      if (kiosk.current === exchange) kiosk.current = null;
    });
    exchange
      .then((notice) => fetchSession().then((session) => ({ session, notice })))
      .then(
        ({ session, notice }) =>
          setGate({
            kind: "ready",
            session,
            notice: notice && !session.authenticated ? notice : undefined,
          }),
        (e: unknown) =>
          setGate({
            kind: "error",
            message: e instanceof Error ? e.message : t("app.app.cannotReach"),
          }),
      );
  }, []);

  useEffect(() => {
    load();
    // A 401 from any API call means the session ended: show login.
    onUnauthorized(() => setGate({ kind: "ready", session: signedOut }));
    return () => onUnauthorized(null);
  }, [load]);

  if (gate.kind === "loading") {
    return (
      <main>
        <p role="status">{t("app.app.loading")}</p>
      </main>
    );
  }
  if (gate.kind === "error") {
    return (
      <main>
        <p role="alert">{gate.message}</p>
        <button type="button" onClick={load}>
          {t("common.retry")}
        </button>
      </main>
    );
  }
  const { session } = gate;
  const done = (s: SessionState) => setGate({ kind: "ready", session: s });
  if (session.setupRequired) return <SetupPage onDone={done} />;
  if (!session.authenticated)
    return <LoginPage onDone={done} session={session} notice={gate.notice} />;
  return (
    <Shell
      session={session}
      onLogout={() => {
        void logout().finally(load);
      }}
    />
  );
}
