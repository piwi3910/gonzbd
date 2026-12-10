import { useCallback, useEffect, useState } from "react";
import {
  fetchSession,
  logout,
  onUnauthorized,
  type SessionState,
} from "./api/client.ts";
import { LoginPage, SetupPage } from "./auth/Forms.tsx";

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

  if (gate.kind === "loading") return <p role="status">Loading...</p>;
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
  if (!session.authenticated) return <LoginPage onDone={done} />;
  return (
    <main>
      <h1>gonzbd</h1>
      <p>Usenet downloader.</p>
      <button
        type="button"
        onClick={() => {
          void logout().finally(load);
        }}
      >
        Sign out ({session.username})
      </button>
    </main>
  );
}
