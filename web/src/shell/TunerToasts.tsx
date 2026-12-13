import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api, ApiError } from "../api/client.ts";
import { Button, Toast } from "../ds/index.ts";
import type { LiveView } from "../events/useEventStream.ts";
import type { TunerNotice } from "../events/stream.ts";

/** How many notices show at once, and how long one stays. */
const MAX_NOTICES = 3;
const TUNER_TOAST_MS = 30000;

type Phase = "slowed" | "undone" | "failed";

interface Item {
  notice: TunerNotice;
  phase: Phase;
  /** The connection count the server is pinned at after Undo. */
  pinned?: number;
  /** Why Undo did not work. */
  problem?: string;
  busy?: boolean;
}

interface TuningState {
  tuned: number;
  override: number | null;
}

/**
 * Toasts for servers the tuner slowed down (topic "tuner"), with Undo. Undo
 * restores the previous connection count and pins it; the pin lasts until the
 * user clears it (here: "Clear pin") or edits the server.
 */
export function useTunerToasts(live: LiveView): ReactNode {
  const [items, setItems] = useState<Item[]>([]);
  const seen = useRef(live.stream.tunerTick);
  const incoming = live.stream.tuner;
  const tick = live.stream.tunerTick;

  useEffect(() => {
    if (tick === seen.current) return;
    seen.current = tick;
    if (incoming.length === 0) return;
    setItems((old) => {
      const ids = new Set(incoming.map((n) => n.server_id));
      const kept = old.filter((i) => !ids.has(i.notice.server_id));
      const add = incoming.map<Item>((notice) => ({ notice, phase: "slowed" }));
      return [...kept, ...add].slice(-MAX_NOTICES);
    });
  }, [tick, incoming]);

  // A notice goes away by itself.
  useEffect(() => {
    if (items.length === 0) return;
    const t = setTimeout(() => setItems((old) => old.slice(1)), TUNER_TOAST_MS);
    return () => clearTimeout(t);
  }, [items]);

  const patch = useCallback((id: string, p: Partial<Item>) => {
    setItems((old) =>
      old.map((i) => (i.notice.server_id === id ? { ...i, ...p } : i)),
    );
  }, []);
  const dismiss = useCallback((id: string) => {
    setItems((old) => old.filter((i) => i.notice.server_id !== id));
  }, []);

  const undo = useCallback(
    async (n: TunerNotice) => {
      patch(n.server_id, { busy: true });
      try {
        const st = await api<TuningState>(
          `/api/v1/servers/${encodeURIComponent(n.server_id)}/tuning/undo`,
          { method: "POST" },
        );
        patch(n.server_id, {
          phase: "undone",
          busy: false,
          pinned: st.override ?? st.tuned,
        });
      } catch (e) {
        patch(n.server_id, {
          phase: "failed",
          busy: false,
          problem:
            e instanceof ApiError && e.status === 409
              ? "The tuner has changed it since, so there is nothing to undo."
              : e instanceof Error
                ? e.message
                : "Could not undo",
        });
      }
    },
    [patch],
  );
  const unpin = useCallback(
    async (n: TunerNotice) => {
      patch(n.server_id, { busy: true });
      try {
        await api(`/api/v1/servers/${encodeURIComponent(n.server_id)}/tuning`, {
          method: "PUT",
          body: { mode: "auto" },
        });
        dismiss(n.server_id);
      } catch (e) {
        patch(n.server_id, {
          phase: "failed",
          busy: false,
          problem: e instanceof Error ? e.message : "Could not clear the pin",
        });
      }
    },
    [patch, dismiss],
  );

  if (items.length === 0) return null;
  return items.map((i) => {
    const n = i.notice;
    const close = () => dismiss(n.server_id);
    if (i.phase === "undone") {
      return (
        <Toast
          key={n.server_id}
          tone="good"
          title={`${n.name} pinned at ${i.pinned ?? n.from} connections`}
          onClose={close}
          action={
            <Button
              variant="ghost"
              size="sm"
              disabled={i.busy}
              onClick={() => void unpin(n)}
            >
              Clear pin
            </Button>
          }
        >
          The tuner leaves it alone until you clear the pin or edit the server
        </Toast>
      );
    }
    if (i.phase === "failed") {
      return (
        <Toast
          key={n.server_id}
          tone="warn"
          title="Undo did not work"
          onClose={close}
        >
          {i.problem}
        </Toast>
      );
    }
    return (
      <Toast
        key={n.server_id}
        tone="warn"
        title={`${n.name} slowed down`}
        onClose={close}
        action={
          <Button
            variant="ghost"
            size="sm"
            disabled={i.busy}
            onClick={() => void undo(n)}
          >
            Undo
          </Button>
        }
      >
        Tuner reduced it to {n.to} connections after errors
      </Toast>
    );
  });
}
