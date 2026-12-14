import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { t, type MessageKey } from "../i18n/index.ts";
import { navigate, type Route } from "../router.ts";

// GET/PUT /api/v1/setup/state (GONZBD-140).

export type SetupStepId =
  "account" | "server" | "storage" | "categories" | "apps";

export interface SetupStep {
  id: SetupStepId;
  label: string;
  done: boolean;
  skipped: boolean;
  detail?: string;
}

export interface SetupState {
  steps: SetupStep[];
  /** The first step neither done nor skipped; empty when there is none. */
  current: SetupStepId | "";
  complete: boolean;
  dismissed: boolean;
  /** The wizard belongs on screen: not dismissed, not complete, nothing used yet. */
  show: boolean;
}

/** The pills of the wizard; storage and categories share one, "Done" has no step. */
export const PILLS = [
  { label: "setup.pill.account", steps: ["account"] },
  { label: "setup.pill.server", steps: ["server"] },
  { label: "setup.pill.storage", steps: ["storage", "categories"] },
  { label: "setup.pill.apps", steps: ["apps"] },
  { label: "setup.pill.done", steps: [] },
] as const satisfies readonly {
  label: MessageKey;
  steps: readonly SetupStepId[];
}[];

/** The pill the wizard resumes at: the one holding the first undone step, else the last. */
export function resumeIndex(s: SetupState): number {
  if (!s.current) return PILLS.length - 1;
  const i = PILLS.findIndex((p) =>
    (p.steps as readonly SetupStepId[]).includes(s.current as SetupStepId),
  );
  return i < 0 ? PILLS.length - 1 : i;
}

export const fetchSetupState = () => api<SetupState>("/api/v1/setup/state");

export const putSetupState = (body: {
  dismissed?: boolean;
  skipped?: SetupStepId[];
}) => api<SetupState>("/api/v1/setup/state", { method: "PUT", body });

/** The setup state, reloaded on demand and, while poll is set, every few seconds. */
export function useSetupState(pollMs = 0): {
  state: SetupState | null;
  error: string;
  reload: () => Promise<SetupState | null>;
  set: (s: SetupState) => void;
} {
  const [state, setState] = useState<SetupState | null>(null);
  const [error, setError] = useState("");
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);
  const reload = useCallback(async () => {
    try {
      const s = await fetchSetupState();
      if (alive.current) {
        setState(s);
        setError("");
      }
      return s;
    } catch (e) {
      if (alive.current)
        setError(e instanceof Error ? e.message : t("setup.loadFailed"));
      return null;
    }
  }, []);
  useEffect(() => {
    void reload();
    if (pollMs <= 0) return;
    const timer = setInterval(() => void reload(), pollMs);
    return () => clearInterval(timer);
  }, [reload, pollMs]);
  return { state, error, reload, set: setState };
}

/**
 * On the first load of the app at the dashboard, a fresh install opens the
 * setup wizard instead of an empty dashboard. It asks once; the user can leave
 * the wizard, which dismisses it.
 */
export function useSetupRedirect(route: Route): void {
  const asked = useRef(false);
  useEffect(() => {
    if (asked.current || route !== "dashboard") return;
    asked.current = true;
    fetchSetupState().then(
      (s) => {
        if (s.show) navigate("setup");
      },
      () => undefined,
    );
  }, [route]);
}
