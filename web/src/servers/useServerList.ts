import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import { useAccounts } from "./useServerExtras.ts";

export const errorMessage = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** The Usenet servers and the shared provider accounts, reloaded when the event stream reconnects. */
export function useServerList() {
  const live = useLive();
  const [servers, setServers] = useState<ServerEntry[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const { accounts, reload: reloadAccounts } = useAccounts();

  const load = useCallback(async () => {
    try {
      const list = await api<ServerEntry[]>("/api/v1/servers");
      setServers(Array.isArray(list) ? list : []);
      setError("");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load, live.refetchTick]);

  return {
    servers,
    setServers,
    loaded,
    error,
    setError,
    load,
    accounts,
    reloadAccounts,
  };
}
