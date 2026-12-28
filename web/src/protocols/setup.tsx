import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { api, CHANGED_EVENT } from "../api/client.ts";
import { Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Route } from "../router.ts";

/** The routes of the protocol pages, in navigation order. */
export const PROTOCOL_ROUTES = [
  "usenet",
  "bittorrent",
  "debrid",
  "remote-sources",
  "web-sites",
] as const satisfies readonly Route[];

export type ProtocolRoute = (typeof PROTOCOL_ROUTES)[number];

/** Per protocol page: true when set up, false when not, absent while unknown. */
export type SetupState = Partial<Record<ProtocolRoute, boolean>>;

const list = (v: unknown): unknown[] => (Array.isArray(v) ? v : []);
const field = (v: unknown, k: string): unknown =>
  v && typeof v === "object" ? (v as Record<string, unknown>)[k] : undefined;

/**
 * What counts as set up: Usenet has a server; BitTorrent has a Torznab indexer or a torrent
 * network bound to an interface or proxy; debrid has an account; remote sources has a source; web
 * sites has a site with its own headers or cookie. A request that fails leaves its protocol unknown.
 */
export async function loadSetup(): Promise<SetupState> {
  const get = (path: string) =>
    api<unknown>(path).then(
      (v) => ({ v }),
      () => null,
    );
  const [servers, indexers, accounts, sources, net, sites] = await Promise.all([
    get("/api/v1/servers"),
    get("/api/v1/indexers"),
    get("/api/v1/settings/debrid-accounts"),
    get("/api/v1/remote-sources"),
    get("/api/v1/settings/torrent-network"),
    get("/api/v1/settings/http-sites"),
  ]);
  const out: SetupState = {};
  if (servers) out.usenet = list(servers.v).length > 0;
  if (indexers || net) {
    const torznab = list(field(indexers?.v, "indexers")).some(
      (i) => field(i, "type") === "torznab",
    );
    const bound = net ? field(net.v, "mode") !== "direct" : false;
    // Unknown only when neither answer arrived; one positive answer is enough.
    if (torznab || bound || (indexers && net))
      out.bittorrent = torznab || bound;
  }
  if (accounts) out.debrid = list(field(accounts.v, "accounts")).length > 0;
  if (sources)
    out["remote-sources"] = list(field(sources.v, "sources")).length > 0;
  if (sites) out["web-sites"] = list(field(sites.v, "sites")).length > 0;
  return out;
}

const SetupContext = createContext<SetupState>({});

/** Which protocols are set up, as the shell loaded them; empty outside the shell. */
export const useProtocolSetup = (): SetupState => useContext(SetupContext);

/**
 * Loads the set-up state when mounted, on a route change, when the stream reloads and after every
 * change a request made, so a page's prompt and the navigation mark follow what the user just did.
 */
export function useLoadedSetup(
  enabled: boolean,
  ...deps: unknown[]
): SetupState {
  const [state, setState] = useState<SetupState>({});
  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const load = () => void loadSetup().then((s) => alive && setState(s));
    load();
    const changed = () => {
      clearTimeout(timer);
      timer = setTimeout(load, 300);
    };
    window.addEventListener(CHANGED_EVENT, changed);
    return () => {
      alive = false;
      clearTimeout(timer);
      window.removeEventListener(CHANGED_EVENT, changed);
    };
  }, [enabled, ...deps]);
  return state;
}

export function SetupProvider({
  value,
  children,
}: {
  value: SetupState;
  children: ReactNode;
}) {
  return (
    <SetupContext.Provider value={value}>{children}</SetupContext.Provider>
  );
}

/** The mark of a protocol that is not set up, on its navigation item. */
export function NotSetUp() {
  return (
    <span title={t("protocols.notSetUp")} data-testid="not-set-up">
      <Icon name="circle-dashed" size={14} />
      <span className="sr-only">{t("protocols.notSetUp")}</span>
    </span>
  );
}
