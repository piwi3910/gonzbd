import { useCallback, useEffect, useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import { useToasts } from "../ui/toasts.tsx";
import { ClientKeysBox } from "./ClientKeysBox.tsx";
import type { Push } from "./common.tsx";
import { SignInBox } from "./SignInBox.tsx";
import { UsersBox } from "./UsersBox.tsx";

/**
 * Users and keys: the users, an API key per app, and your own sign-in. A
 * viewer sees only their own sign-in; the server refuses the lists to them.
 * The SABnzbd main and NZB keys stay on the Sonarr and Radarr pane.
 */
export function UsersPane({ push }: { push?: Push }) {
  const own = useToasts();
  const toast = push ?? own.push;
  const [me, setMe] = useState<SessionState | null>(null);
  const [loaded, setLoaded] = useState(false);

  const reloadMe = useCallback(() => {
    api<SessionState>("/api/v1/auth/session").then(
      (s) => {
        setMe(s);
        setLoaded(true);
      },
      () => setLoaded(true),
    );
  }, []);
  useEffect(reloadMe, [reloadMe]);

  const viewer = me?.role === "viewer";
  return (
    <>
      {loaded && !viewer && (
        <>
          <UsersBox push={toast} me={me?.userId} />
          <ClientKeysBox push={toast} />
        </>
      )}
      {/* A kiosk has no password, passkey or two-factor codes to manage. */}
      {loaded && !me?.tokenOnly && (
        <SignInBox me={me} reloadMe={reloadMe} push={toast} />
      )}
      {own.node}
    </>
  );
}
