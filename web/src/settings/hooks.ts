import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { useLive } from "../events/useEventStream.ts";
import { errorText } from "./helpers.ts";

export interface Loaded<T> {
  data: T | null;
  error: string;
  loading: boolean;
  reload: () => void;
  set: (v: T) => void;
}

/** Loads one GET endpoint, again after a reconnect of the event stream. */
export function useLoad<T>(path: string): Loaded<T> {
  const live = useLive();
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [tick, setTick] = useState(0);
  // Counts the values a pane set itself (after a save). A refetch that began
  // before one of them answers with older data and must not replace it.
  const sets = useRef(0);
  useEffect(() => {
    let off = false;
    const seen = sets.current;
    api<T>(path).then(
      (d) => {
        if (off || sets.current !== seen) return;
        // A refetch that returns the same data keeps the same object, so a
        // form seeded from it (useEffect on data) keeps the user's edits when
        // the event stream reconnects and everything reloads.
        setData((prev) =>
          prev !== null && JSON.stringify(prev) === JSON.stringify(d)
            ? prev
            : d,
        );
        setError("");
        setLoading(false);
      },
      (e: unknown) => {
        if (off) return;
        setError(errorText(e));
        setLoading(false);
      },
    );
    return () => {
      off = true;
    };
  }, [path, tick, live.refetchTick]);
  const reload = useCallback(() => setTick((t) => t + 1), []);
  const set = useCallback((v: T) => {
    sets.current++;
    setData(v);
    setLoading(false);
  }, []);
  return { data, error, loading, reload, set };
}
