import { createContext, useContext } from "react";
import type { SessionState } from "../api/client.ts";

/**
 * The signed-in account, for the screens that look different by role. The shell provides it; a
 * test that mounts a screen alone gets null, which reads as an admin.
 */
export const SessionContext = createContext<SessionState | null>(null);

export const useSession = () => useContext(SessionContext);

/**
 * An account of the user role (GONZBD-ADR-20): it adds downloads and manages its own, in the queue
 * and the history, and has no other screen. The server refuses it everything else.
 */
export const isUserRole = (s: SessionState | null) => s?.role === "user";

/** The routes an account of the user role has. */
export const USER_ROUTES = new Set(["queue", "history", "job", "add", "api"]);
