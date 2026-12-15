import { createContext, useContext, useEffect, useState } from "react";
import { apiUrl } from "../api/client.ts";
import {
  backoffMs,
  initialStream,
  reduceStream,
  type StreamEvent,
  type StreamState,
} from "./stream.ts";

export type Connection = "connecting" | "open" | "reconnecting";

export interface LiveView {
  stream: StreamState;
  connection: Connection;
  /** Rises whenever the client must reload what it shows (hello, seq gap). */
  refetchTick: number;
  /** Rises on every batch, so views can react to stream.jobUpdates. */
  batchTick: number;
}

const initialView: LiveView = {
  stream: initialStream,
  connection: "connecting",
  refetchTick: 0,
  batchTick: 0,
};

export const LiveContext = createContext<LiveView>(initialView);
export const useLive = () => useContext(LiveContext);

function parse(name: "hello" | "batch", raw: string): StreamEvent | null {
  try {
    const d = JSON.parse(raw) as {
      seq?: unknown;
      gap?: unknown;
      items?: unknown;
    };
    if (typeof d.seq !== "number") return null;
    if (name === "hello")
      return { type: "hello", seq: d.seq, gap: d.gap === true };
    return {
      type: "batch",
      seq: d.seq,
      items: Array.isArray(d.items) ? d.items : [],
    };
  } catch {
    return null;
  }
}

/**
 * Subscribes to /api/v1/events. On error it closes the source and reconnects
 * with exponential backoff; every hello after a reconnect bumps refetchTick
 * so the views reload the state they missed.
 */
export function useEventStream(): LiveView {
  const [view, setView] = useState<LiveView>(initialView);

  useEffect(() => {
    let es: EventSource | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let attempt = 0;
    let stopped = false;
    let state = initialStream;

    const handle = (ev: StreamEvent | null) => {
      if (!ev) return;
      const out = reduceStream(state, ev, Date.now());
      state = out.state;
      setView((v) => ({
        stream: out.state,
        connection: "open",
        refetchTick: v.refetchTick + (out.refetch ? 1 : 0),
        batchTick: v.batchTick + 1,
      }));
    };

    const connect = () => {
      es = new EventSource(apiUrl("/api/v1/events"), { withCredentials: true });
      es.addEventListener("hello", (e) => {
        attempt = 0;
        handle(parse("hello", (e as MessageEvent<string>).data));
      });
      es.addEventListener("batch", (e) =>
        handle(parse("batch", (e as MessageEvent<string>).data)),
      );
      es.onerror = () => {
        es?.close();
        if (stopped) return;
        attempt++;
        setView((v) => ({ ...v, connection: "reconnecting" }));
        timer = setTimeout(connect, backoffMs(attempt));
      };
    };
    connect();

    return () => {
      stopped = true;
      clearTimeout(timer);
      es?.close();
    };
  }, []);

  return view;
}
