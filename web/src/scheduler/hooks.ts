import { useCallback, useEffect, useRef, useState } from "react";
import { t } from "../i18n/index.ts";
import { api, ApiError } from "../api/client.ts";
import type { Status } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { fetchStatus } from "../queue/actions.ts";
import type {
  EffectiveSchedule,
  NextChange,
  Schedule,
  ScheduleOverrides,
} from "./types.ts";

/** Rules start and end on the minute; the week and the countdown refresh about once a minute. */
const POLL_MS = 60000;

export const fetchSchedule = () => api<Schedule>("/api/v1/schedules");
export const fetchEffective = () =>
  api<EffectiveSchedule>("/api/v1/schedules/effective");
export const putSchedule = (
  body: Pick<Schedule, "timezone" | "paused" | "rules">,
) => api<Schedule>("/api/v1/schedules", { method: "PUT", body });

export const fetchOverrides = () =>
  api<ScheduleOverrides>("/api/v1/schedule/overrides");
export const putOverrides = (body: ScheduleOverrides) =>
  api<ScheduleOverrides>("/api/v1/schedule/overrides", {
    method: "PUT",
    body,
  });

export interface SchedulerData {
  schedule: Schedule | null;
  overrides: ScheduleOverrides | null;
  effective: EffectiveSchedule | null;
  status: Status | null;
  loaded: boolean;
  /** The server has no scheduler (501 or 404). */
  unavailable: boolean;
  error: string;
  reload: () => Promise<void>;
  /** Stores the overrides; the server answers with what is now in force. */
  saveOverrides: (next: ScheduleOverrides) => Promise<ScheduleOverrides>;
  /** Stores a new schedule; the server answers with the one now in force. */
  save: (
    next: Pick<Schedule, "timezone" | "paused" | "rules">,
  ) => Promise<Schedule>;
}

/**
 * The rules, the resolved week and the global status. They reload when a rule
 * starts or ends (the "schedule" topic), when the stream says hello again, and
 * every minute.
 */
export function useScheduler(): SchedulerData {
  const live = useLive();
  const [schedule, setSchedule] = useState<Schedule | null>(null);
  const [effective, setEffective] = useState<EffectiveSchedule | null>(null);
  const [overrides, setOverrides] = useState<ScheduleOverrides | null>(null);
  const [status, setStatus] = useState<Status | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [unavailable, setUnavailable] = useState(false);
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
      const [s, e, st, ov] = await Promise.all([
        fetchSchedule(),
        fetchEffective(),
        fetchStatus().catch(() => null),
        fetchOverrides().catch(() => null),
      ]);
      if (!alive.current) return;
      setSchedule(s);
      setEffective(e);
      setOverrides(ov);
      setStatus(st);
      setError("");
    } catch (e) {
      if (!alive.current) return;
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else if (!(e instanceof ApiError && e.status === 401))
        setError(
          e instanceof Error ? e.message : t("scheduler.hooks.loadError"),
        );
    } finally {
      if (alive.current) setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload, live.refetchTick, live.stream.scheduleTick]);
  useEffect(() => {
    const t = setInterval(() => void reload(), POLL_MS);
    return () => clearInterval(t);
  }, [reload]);

  // Another client changing the status (or a rule applying) arrives on "status".
  const streamStatus = live.stream.status;
  useEffect(() => {
    if (streamStatus) setStatus(streamStatus);
  }, [streamStatus]);

  const save = useCallback(
    async (next: Pick<Schedule, "timezone" | "paused" | "rules">) => {
      const s = await putSchedule(next);
      if (alive.current) setSchedule(s);
      await reload();
      return s;
    },
    [reload],
  );

  const saveOverrides = useCallback(
    async (next: ScheduleOverrides) => {
      const o = await putOverrides(next);
      if (alive.current) setOverrides(o);
      await reload();
      return o;
    },
    [reload],
  );

  return {
    schedule,
    overrides,
    saveOverrides,
    effective,
    status,
    loaded,
    unavailable,
    error,
    reload,
    save,
  };
}

/**
 * The next schedule change for the queue's speed-limit card. Quiet: when the
 * server has no scheduler or no rule is coming, it is null.
 */
export function useNextChange(enabled = true): {
  next: NextChange | null;
  timezone: string;
} {
  const live = useLive();
  const [state, setState] = useState<{
    next: NextChange | null;
    timezone: string;
  }>({
    next: null,
    timezone: "",
  });
  useEffect(() => {
    let on = true;
    if (!enabled) return;
    const load = () =>
      fetchEffective().then(
        (e) => on && setState({ next: e.next, timezone: e.timezone }),
        () => undefined,
      );
    void load();
    const t = setInterval(() => void load(), POLL_MS);
    return () => {
      on = false;
      clearInterval(t);
    };
  }, [live.refetchTick, live.stream.scheduleTick]);
  return state;
}
