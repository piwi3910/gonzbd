import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type MouseEvent,
} from "react";
import { Speed } from "../ui/SpeedUnit.tsx";
import { Bell, Toasts, useActivityFeed } from "../activity/Bell.tsx";
import { FeedContext } from "../activity/hooks.ts";
import { type SessionState } from "../api/client.ts";
import { isUserRole, SessionContext, USER_ROUTES } from "../auth/session.ts";
import { AddDownload } from "../add/AddDownload.tsx";
import { ShareTarget } from "../add/ShareTarget.tsx";
import { addedToast } from "../add/addedToast.ts";
import type { Status } from "../api/types.ts";
import {
  Alert,
  Button,
  DropdownMenu,
  Icon,
  IconButton,
  Sidebar,
  Topbar,
  type NavItem,
} from "../ds/index.ts";
import logo from "../ds/assets/gonzo-logo.png";
import { LiveContext, useEventStream } from "../events/useEventStream.ts";
import { useUpdateToast } from "../pwa/UpdateToast.tsx";
import { useTunerToasts } from "./TunerToasts.tsx";
import { decodedSpeed } from "../metrics/rates.ts";
import { formatClock, useSpeedMode } from "../format.ts";
import { t, useLanguage } from "../i18n/index.ts";
import {
  fetchQueue,
  fetchStatus,
  pauseForMinutes,
  putStatus,
  setDownloadsPaused,
} from "../queue/actions.ts";
import { hasProblem } from "../queue/model.ts";
import {
  crumbsFor,
  hrefFor,
  infoFor,
  NAV,
  navFor,
  navigate,
  useLocation,
  type Route,
} from "../router.ts";
import { OfflineBanner } from "../states/States.tsx";
import { loadInstanceName, useInstanceName } from "../instanceName.ts";
import { PrefsContext, usePrefsState } from "../prefs/prefs.tsx";
import { Setup } from "../setup/Setup.tsx";
import { setBaseTitle } from "../tabstatus/controller.ts";
import { useTabStatus } from "../tabstatus/useTabStatus.ts";
import { useSetupRedirect } from "../setup/useSetup.ts";
import { applyDensity, useTheme } from "../theme.ts";
import { BottomNav } from "../mobile/BottomNav.tsx";
import {
  HealthLines,
  HealthProvider,
  sourcesInTrouble,
  SourcesTrouble,
  useLoadedHealth,
} from "../protocols/health.tsx";
import { SetupProvider, useLoadedSetup } from "../protocols/setup.tsx";
import { useIsMobile } from "../mobile/useIsMobile.ts";
import { CommandMenu } from "./CommandMenu.tsx";
import { useIncoming, type Incoming } from "./incoming.ts";
import { menuItems, pick } from "../plugins/model.ts";
import { usePlugins } from "../plugins/store.ts";
import { Page } from "./Pages.tsx";
import { CustomPauseDialog, pauseMenuItems } from "./pause.tsx";
import { type LimitUpdate } from "./limit.tsx";
import { SpeedMenu } from "./SpeedMenu.tsx";
import { ResourceReadout } from "./resources.tsx";
import { ShortcutsDialog, useShortcuts } from "./Shortcuts.tsx";
import "./shell.css";

const hhmm = formatClock;

interface Props {
  session: SessionState;
  onLogout: () => void;
}

export function Shell({ session, onLogout }: Props) {
  useSpeedMode();
  const live = useEventStream();
  const limited = isUserRole(session);
  const feed = useActivityFeed(live, !limited);
  const { route, param } = useLocation();
  // An account of the user role has the queue, the history and its own sign-in, nothing else
  // (GONZBD-ADR-20); the server refuses the rest, so the shell does not offer it.
  useEffect(() => {
    if (limited && !USER_ROUTES.has(route)) navigate("queue");
  }, [limited, route]);
  const pluginList = usePlugins();
  const lang = useLanguage();
  const prefsCtl = usePrefsState();
  const savePref = prefsCtl.save;
  const { theme, toggle } = useTheme(
    prefsCtl.loaded ? prefsCtl.prefs.theme : undefined,
    (t) => void savePref({ theme: t }).catch(() => undefined),
  );
  const density = prefsCtl.prefs.density;
  useEffect(() => applyDensity(density), [density]);
  // First run: the setup wizard instead of an empty dashboard.
  useSetupRedirect(route);
  const mobile = useIsMobile();
  const main = useRef<HTMLElement>(null);
  const first = useRef(true);
  const lastRoute = useRef<Route | "">("");
  const [status, setStatus] = useState<Status | null>(null);
  const [statusError, setStatusError] = useState("");
  const [now, setNow] = useState(() => Date.now());
  useTabStatus(live, session.username, now);
  const [problems, setProblems] = useState(0);
  const [navOpen, setNavOpen] = useState(false);
  const [palette, setPalette] = useState(false);
  const [help, setHelp] = useState(false);
  const [custom, setCustom] = useState(false);
  const [customLimit, setCustomLimit] = useState(false);
  const [lostAt, setLostAt] = useState<number | null>(null);
  const [added, setAdded] = useState("");
  // Add download is a dialog over the page the user came from; #/add opens it.
  const adding = route === "add";
  const behind = useRef<{ route: Route; param: string }>({
    route: "queue",
    param: "",
  });
  if (!adding) behind.current = { route, param };
  const wasAdding = useRef(false);
  // Files dropped and links pasted anywhere open Add download with them (GONZBD-157).
  const [incoming, setIncoming] = useState<Incoming | null>(null);
  useIncoming((i) => {
    setIncoming(i);
    if (!adding) navigate("add");
  }, !adding);
  // The system share sheet (GONZBD-240) opens Add download the same way.
  const onShare = useCallback((i: Incoming) => {
    setIncoming(i);
    navigate("add");
  }, []);

  // Speed ages out when a job stops reporting; a 1 s tick re-evaluates it.
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);

  const loadStatus = useCallback(() => {
    fetchStatus().then(
      (s) => setStatus(s),
      () => undefined,
    );
  }, []);
  // A timed pause or limit ending arrives on the "schedule" topic.
  useEffect(loadStatus, [
    loadStatus,
    live.refetchTick,
    live.stream.scheduleTick,
  ]);
  // Another client changing the flags arrives on the "status" topic.
  const streamStatus = live.stream.status;
  useEffect(() => {
    if (streamStatus) setStatus(streamStatus);
  }, [streamStatus]);

  // Queue problems for the activity badge.
  useEffect(() => {
    let alive = true;
    fetchQueue(200, 0).then(
      (q) =>
        alive &&
        setProblems((q.jobs ?? []).filter((j) => hasProblem(j.state)).length),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, [live.refetchTick, route]);
  // The state of every protocol in use, for the lines of the sidebar (GONZBD-280).
  const health = useLoadedHealth(!limited, route, live.refetchTick);
  const setup = useLoadedSetup(!limited, route, live.refetchTick);

  // How long the stream has been down, for the offline banner.
  const reconnecting = live.connection === "reconnecting";
  useEffect(() => {
    setLostAt(reconnecting ? Date.now() : null);
  }, [reconnecting]);

  // Keep the document title in step and hand focus to the new view on navigation.
  const info = infoFor(route);
  const instance = useInstanceName();
  useEffect(() => {
    if (!limited) loadInstanceName();
  }, [limited]);
  useEffect(() => {
    setBaseTitle(`${info.label} · ${instance}`);
    setNavOpen(false);
    // The dialog keeps focus while it is open and hands it back on close.
    const dialog = adding || wasAdding.current;
    wasAdding.current = adding;
    // The tabs of Sources keep the focus: moving between them is not a new page (GONZBD-288).
    const same = route === "sources" && lastRoute.current === route;
    lastRoute.current = route;
    if (first.current) {
      first.current = false;
      return;
    }
    if (!dialog && !same) main.current?.focus();
  }, [info.label, route, param, adding, instance]);

  // The confirmation after adding goes away by itself.
  useEffect(() => {
    if (!added) return;
    const t = setTimeout(() => setAdded(""), 8000);
    return () => clearTimeout(t);
  }, [added]);

  const paused = status?.downloads_paused ?? false;
  const togglePause = useCallback(async () => {
    if (!status || limited) return;
    setStatusError("");
    try {
      setStatus(await setDownloadsPaused(!status.downloads_paused));
    } catch (e) {
      setStatusError(
        e instanceof Error ? e.message : t("shell.app.pauseStateError"),
      );
    }
  }, [status, limited]);
  const pauseFor = useCallback(
    async (minutes: number) => {
      if (limited) return;
      setStatusError("");
      try {
        setStatus(await pauseForMinutes(minutes));
      } catch (e) {
        setStatusError(
          e instanceof Error ? e.message : t("shell.app.pauseStateError"),
        );
      }
    },
    [limited],
  );
  const setLimit = useCallback(async (u: LimitUpdate) => {
    setStatusError("");
    try {
      setStatus(await putStatus(u));
    } catch (e) {
      setStatusError(
        e instanceof Error ? e.message : t("shell.app.limitError"),
      );
    }
  }, []);
  const addNzb = useCallback(() => navigate("add"), []);
  const showShortcuts = useCallback(() => setHelp(true), []);

  const tunerToasts = useTunerToasts(live);
  const updateToast = useUpdateToast();
  useShortcuts({
    openPalette: () => setPalette(true),
    addNzb,
    togglePause: () => void togglePause(),
    pauseFor: (m) => void pauseFor(m),
    toggleTheme: toggle,
    showShortcuts,
    blocked: palette || help || custom || customLimit || adding,
  });

  function skip(e: MouseEvent) {
    e.preventDefault(); // "#main" must not become a route
    main.current?.focus();
  }

  const speed = decodedSpeed(live.stream, now);
  const plugin = menuItems(pluginList.plugins);
  const active =
    route === "plugin"
      ? (plugin.find((m) => m.param === param)?.id ?? navFor(route))
      : navFor(route);
  const items: NavItem[] = NAV.filter(
    (n) => !limited || n.route === "queue" || n.route === "history",
  ).map((n) => ({
    id: n.route,
    label: n.label,
    icon: n.icon,
    href: hrefFor(n.route),
    badge:
      n.route === "activity" ? (
        (feed.unread ?? problems) > 0 ? (
          (feed.unread ?? problems)
        ) : undefined
      ) : n.route === "sources" && sourcesInTrouble(health) ? (
        <SourcesTrouble />
      ) : undefined,
  }));
  // The pages plugins put in the main navigation come before Settings, which stays last.
  if (limited) {
    // A user's own sign-in and tokens are the one page besides the queue and the history.
    items.push({
      id: "api",
      label: t("app.route.account"),
      icon: "user-round",
      href: hrefFor("api"),
    });
  } else {
    items.splice(
      items.length - 1,
      0,
      ...plugin.map((m) => ({
        id: m.id,
        label: pick(m.label, lang),
        icon: m.icon,
        href: hrefFor("plugin", m.param),
      })),
    );
  }
  const lost =
    lostAt == null ? undefined : Math.max(0, Math.round((now - lostAt) / 1000));

  if (route === "setup") return <Setup username={session.username} />;

  return (
    <SessionContext.Provider value={session}>
      <PrefsContext.Provider value={prefsCtl}>
        <SetupProvider value={setup}>
          <HealthProvider value={health}>
            <LiveContext.Provider value={live}>
              <FeedContext.Provider value={feed}>
                <a className="skip-link" href="#main" onClick={skip}>
                  {t("shell.app.skipToMain")}
                </a>
                <div className={"gz-app" + (mobile ? " gz-app--mobile" : "")}>
                  <div
                    className={"gz-side" + (navOpen ? " gz-side--open" : "")}
                  >
                    <Sidebar
                      brand={
                        <a className="gz-brand" href={hrefFor("dashboard")}>
                          <img src={logo} alt="" />
                          <span>gonzo</span>
                        </a>
                      }
                      items={items}
                      active={active}
                      onSelect={() => setNavOpen(false)}
                      status={<HealthLines />}
                      user={{
                        name: session.username,
                        role:
                          session.role === "viewer"
                            ? t("shell.app.roleViewer")
                            : session.role === "user"
                              ? t("shell.app.roleUser")
                              : t("shell.app.roleAdmin"),
                      }}
                      onSignOut={onLogout}
                    />
                  </div>
                  {navOpen && (
                    <div
                      className="gz-scrim"
                      aria-hidden="true"
                      onClick={() => setNavOpen(false)}
                    />
                  )}
                  <div className="gz-main">
                    {mobile && route !== "job" && (
                      <div className="gz-mtop">
                        <a
                          className="gz-mtop__brand"
                          href={hrefFor("dashboard")}
                        >
                          <img src={logo} alt="" />
                          <span className="gz-mtop__name">{instance}</span>
                        </a>
                        <div className="gz-mtop__right">
                          <IconButton
                            icon="search"
                            label={t("shell.app.search")}
                            onClick={() => setPalette(true)}
                          />
                          {!limited && <Bell feed={feed} />}
                        </div>
                      </div>
                    )}
                    {!mobile && (
                      <Topbar
                        crumbs={[
                          instance,
                          ...(limited && route === "api"
                            ? [t("app.route.account")]
                            : crumbsFor(route, param)),
                        ]}
                      >
                        <IconButton
                          className="gz-menu-btn"
                          icon="menu"
                          label={t("shell.app.openNavigation")}
                          aria-expanded={navOpen}
                          onClick={() => setNavOpen((o) => !o)}
                        />
                        <div
                          className="gz-status"
                          role="group"
                          aria-label={t("shell.app.downloadStatus")}
                        >
                          <span className="gz-mono gz-speed">
                            <Icon name="arrow-down" size={14} />
                            {paused ? (
                              status?.pause_until ? (
                                t("shell.app.pausedUntil", {
                                  time: hhmm(status.pause_until),
                                })
                              ) : (
                                t("shell.app.paused")
                              )
                            ) : (
                              <Speed bps={speed} />
                            )}
                          </span>
                          {prefsCtl.prefs.show_resources && !limited && (
                            <ResourceReadout />
                          )}
                          {status && !limited && (
                            <SpeedMenu
                              status={status}
                              setLimit={(u) => void setLimit(u)}
                              onStatus={setStatus}
                              onError={setStatusError}
                              onDialog={setCustomLimit}
                            />
                          )}
                          {reconnecting && (
                            <span
                              role="status"
                              className="gz-mono gz-reconnecting"
                            >
                              {t("shell.app.reconnecting")}
                            </span>
                          )}
                        </div>
                        <IconButton
                          icon="search"
                          label={t("shell.app.searchShortcut")}
                          onClick={() => setPalette(true)}
                        />
                        {!limited && <Bell feed={feed} />}
                        <IconButton
                          icon={theme === "dark" ? "sun" : "moon"}
                          label={t("shell.app.switchTheme")}
                          onClick={toggle}
                        />
                        {limited ? null : paused ? (
                          <Button
                            variant="secondary"
                            size="sm"
                            icon="play"
                            title={t("shell.app.resumeAllTitle")}
                            onClick={() => void togglePause()}
                          >
                            {t("shell.app.resumeAll")}
                          </Button>
                        ) : (
                          <DropdownMenu
                            align="end"
                            trigger={
                              <Button
                                variant="secondary"
                                size="sm"
                                icon="pause"
                                iconRight="chevron-down"
                                disabled={!status}
                                aria-haspopup="menu"
                                title={t("shell.app.pauseAllTitle")}
                              >
                                {t("shell.app.pauseAll")}
                              </Button>
                            }
                            items={pauseMenuItems({
                              pauseFor: (m) => void pauseFor(m),
                              custom: () => setCustom(true),
                            })}
                          />
                        )}
                        <Button size="sm" icon="plus" onClick={addNzb}>
                          {t("shell.app.addNzb")}
                        </Button>
                      </Topbar>
                    )}
                    <main
                      id="main"
                      ref={main}
                      tabIndex={-1}
                      className="gz-content"
                    >
                      {reconnecting && (
                        <OfflineBanner
                          seconds={lost}
                          onRetry={() => window.location.reload()}
                        />
                      )}
                      {statusError && (
                        <Alert tone="bad" title={t("shell.app.statusError")}>
                          {statusError}
                        </Alert>
                      )}
                      {added && <Alert tone="good" title={added} />}
                      <Page
                        route={
                          // The redirect of the effect above has not happened yet on the first render.
                          limited && !USER_ROUTES.has(route)
                            ? "queue"
                            : adding
                              ? behind.current.route
                              : route
                        }
                        param={adding ? behind.current.param : param}
                      />
                    </main>
                    {mobile && (
                      <BottomNav
                        route={route}
                        onSignOut={onLogout}
                        limited={limited}
                      />
                    )}
                  </div>
                </div>
                <CommandMenu
                  open={palette}
                  onClose={() => setPalette(false)}
                  paused={paused}
                  limited={limited}
                  togglePause={() => void togglePause()}
                  addNzb={addNzb}
                  toggleTheme={toggle}
                  showShortcuts={showShortcuts}
                />
                <ShareTarget onShare={onShare} />
                {adding && (
                  <AddDownload
                    open
                    incoming={incoming}
                    onIncomingUsed={() => setIncoming(null)}
                    onClose={() =>
                      navigate(behind.current.route, behind.current.param)
                    }
                    onAdded={(n, paused, refused) =>
                      setAdded(addedToast(n, paused, refused))
                    }
                  />
                )}
                <ShortcutsDialog open={help} onClose={() => setHelp(false)} />
                <CustomPauseDialog
                  open={custom}
                  onClose={() => setCustom(false)}
                  onPause={(m) => void pauseFor(m)}
                />
                <Toasts
                  feed={feed}
                  extra={
                    tunerToasts || updateToast ? (
                      <>
                        {tunerToasts}
                        {updateToast}
                      </>
                    ) : null
                  }
                />
              </FeedContext.Provider>
            </LiveContext.Provider>
          </HealthProvider>
        </SetupProvider>
      </PrefsContext.Provider>
    </SessionContext.Provider>
  );
}
