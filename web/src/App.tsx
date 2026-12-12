import { useCallback, useEffect, useState } from "react";
import {
  fetchSession,
  logout,
  onUnauthorized,
  type SessionState,
} from "./api/client.ts";
import { SetupPage } from "./auth/Forms.tsx";
import { LoginPage } from "./auth/Login.tsx";
import { Shell } from "./shell/Shell.tsx";

type Gate =
  | { kind: "loading" }
  | { kind: "error"; message: string }
  | { kind: "ready"; session: SessionState };

const signedOut: SessionState = {
  authenticated: false,
  setupRequired: false,
  username: "",
  csrfToken: "",
};

export default function App() {
  const [gate, setGate] = useState<Gate>({ kind: "loading" });

  const load = useCallback(() => {
    fetchSession().then(
      (session) => setGate({ kind: "ready", session }),
      (e: unknown) =>
        setGate({
          kind: "error",
          message: e instanceof Error ? e.message : "Cannot reach the server",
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
        <p role="status">Loading...</p>
      </main>
    );
  }
  if (gate.kind === "error") {
    return (
      <main>
        <p role="alert">{gate.message}</p>
        <button type="button" onClick={load}>
          Retry
        </button>
      </main>
    );
  }
  const { session } = gate;
  const done = (s: SessionState) => setGate({ kind: "ready", session: s });
  if (session.setupRequired) return <SetupPage onDone={done} />;
  if (!session.authenticated)
    return <LoginPage onDone={done} session={session} />;
  return (
    <Shell
      session={session}
      onLogout={() => {
        void logout().finally(load);
      }}
    />
  );
}
