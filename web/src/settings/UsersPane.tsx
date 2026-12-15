import { useCallback, useEffect, useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import { useToasts } from "../ui/toasts.tsx";
import type { Push } from "./common.tsx";
import { SignInBox } from "./SignInBox.tsx";
import { UsersBox } from "./UsersBox.tsx";
import { MyQuotaCard, QuotaBox } from "./QuotaBox.tsx";

/**
 * Users: the users and your own sign-in. A viewer sees only their own
 * sign-in; the server refuses the list to them. Every API key lives on the
 * API access pane.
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

  // The user list is the admin's: a viewer and a user (GONZBD-ADR-20) see only their own sign-in.
  const admin = me?.role !== "viewer" && me?.role !== "user";
  return (
    <>
      {loaded && admin && <UsersBox push={toast} me={me?.userId} />}
      {loaded && admin && <QuotaBox push={toast} />}
      {loaded && me?.role === "user" && <MyQuotaCard />}
      {/* A kiosk has no password, passkey or two-factor codes to manage. */}
      {loaded && !me?.tokenOnly && (
        <SignInBox me={me} reloadMe={reloadMe} push={toast} />
      )}
      {own.node}
    </>
  );
}
