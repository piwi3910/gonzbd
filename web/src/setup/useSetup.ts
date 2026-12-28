import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { t, type PlainKey } from "../i18n/index.ts";
import { navigate, type Route } from "../router.ts";

// GET/PUT /api/v1/setup/state (GONZBD-140).

export type SetupStepId =
  | "account"
  | "protocols"
  | "server"
  | "torrent"
  | "debrid"
  | "remote"
  | "web"
  | "storage"
  | "categories"
  | "apps";

/** A protocol the first step offers, as the API names it. */
export type SetupProtocol = "nzb" | "torrent" | "debrid" | "remote" | "http";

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
  /** The protocols chosen on the first step; absent or empty until chosen. */
  protocols?: SetupProtocol[];
}

/** The protocols of the first step, each with the step that sets it up and the name of its page. */
export const SETUP_PROTOCOLS = [
  { id: "nzb", step: "server", name: "app.route.usenet" },
  { id: "torrent", step: "torrent", name: "app.route.bittorrent" },
  { id: "debrid", step: "debrid", name: "app.route.debrid" },
  { id: "remote", step: "remote", name: "app.route.remoteSources" },
  { id: "http", step: "web", name: "app.route.webSites" },
] as const satisfies readonly {
  id: SetupProtocol;
  step: SetupStepId;
  name: PlainKey;
}[];

export interface SetupPill {
  /** The step the pill opens: the first of its steps, "done" for the last. */
  id: SetupStepId | "done";
  label: PlainKey;
  steps: readonly SetupStepId[];
}

/**
 * The pills of the wizard: the account, the choice of protocols, one pill for each protocol chosen,
 * the storage and categories (one pill), the apps and "Done" (no step).
 */
export function pillsFor(s: Pick<SetupState, "protocols"> | null): SetupPill[] {
  const chosen = s?.protocols ?? [];
  return [
    { id: "account", label: "setup.pill.account", steps: ["account"] },
    { id: "protocols", label: "setup.pill.protocols", steps: ["protocols"] },
    ...SETUP_PROTOCOLS.filter((p) => chosen.includes(p.id)).map(
      (p): SetupPill => ({ id: p.step, label: p.name, steps: [p.step] }),
    ),
    {
      id: "storage",
      label: "setup.pill.storage",
      steps: ["storage", "categories"],
    },
    { id: "apps", label: "setup.pill.apps", steps: ["apps"] },
    { id: "done", label: "setup.pill.done", steps: [] },
  ];
}

/** The pill the wizard resumes at: the one holding the first undone step, else the last. */
export function resumeIndex(s: SetupState): number {
  const pills = pillsFor(s);
  if (!s.current) return pills.length - 1;
  const i = pills.findIndex((p) => p.steps.includes(s.current as SetupStepId));
  return i < 0 ? pills.length - 1 : i;
}

export const fetchSetupState = () => api<SetupState>("/api/v1/setup/state");

export const putSetupState = (body: {
  dismissed?: boolean;
  skipped?: SetupStepId[];
  protocols?: SetupProtocol[];
  confirmed?: SetupStepId[];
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
