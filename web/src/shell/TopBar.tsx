import type { Feed } from "../activity/Bell.tsx";
import type { SessionState } from "../api/client.ts";
import type { Status } from "../api/types.ts";
import {
  Avatar,
  Badge,
  Button,
  DropdownMenu,
  Icon,
  IconButton,
  Topbar,
  type MenuItem,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import { healthLines, useProtocolHealth } from "../protocols/health.tsx";
import { hrefFor, sourcesHref } from "../router.ts";
import { protocolName } from "../statistics/model.ts";
import { Speed } from "../ui/SpeedUnit.tsx";
import { NotificationsPanel } from "./NotificationsPanel.tsx";
import {
  pauseMenuItems,
  usedProtocols,
  type PausableProtocol,
} from "./pause.tsx";
import { ResourceReadout } from "./resources.tsx";
import { SpeedMenu } from "./SpeedMenu.tsx";
import type { LimitUpdate } from "./limit.tsx";

export interface TopBarProps {
  crumbs: string[];
  session: SessionState;
  /** An account of the user role: no pause, no limit, no bell (GONZBD-ADR-20). */
  limited: boolean;
  status: Status | null;
  paused: boolean;
  /** Decoded bytes per second, all jobs. */
  speed: number;
  showResources: boolean;
  reconnecting: boolean;
  theme: "light" | "dark";
  navOpen: boolean;
  feed: Feed;
  onToggleNav: () => void;
  onStatus: (s: Status) => void;
  onStatusError: (message: string) => void;
  onSetLimit: (u: LimitUpdate) => void;
  onLimitDialog: (open: boolean) => void;
  onTogglePause: () => void;
  onPauseFor: (minutes: number) => void;
  onCustomPause: () => void;
  onToggleProtocol: (p: PausableProtocol) => void;
  onToggleSeeding: () => void;
  onPalette: () => void;
  onAdd: () => void;
  onToggleTheme: () => void;
  onShortcuts: () => void;
  onLogout: () => void;
}

/**
 * The top bar of the v2 design (G2Overview): the trail, then the download speed, the limit, the state
 * of the torrent network and what is paused, then search, notifications, theme, Pause, Add and the
 * user menu. Every control the earlier bar had is here.
 */
export function TopBar(p: TopBarProps) {
  const { status, limited, paused, session } = p;
  const health = useProtocolHealth();
  const net = healthLines(health).find(
    (l) => l.id === "bittorrent" && health?.bittorrent?.state !== "direct",
  );
  const pausedKinds = status?.paused_protocols ?? [];
  const names = pausedKinds.map((k) => protocolName(k)).join(", ");

  const role =
    session.role === "viewer"
      ? t("shell.app.roleViewer")
      : session.role === "user"
        ? t("shell.app.roleUser")
        : t("shell.app.roleAdmin");
  const userItems: MenuItem[] = [
    { heading: `${session.username} · ${role}` },
    {
      label: limited ? t("app.route.account") : t("app.route.apiAndKeys"),
      icon: "key-round",
      onSelect: () => (window.location.hash = hrefFor("api")),
    },
    {
      label: t("shell.commandMenu.shortcuts"),
      icon: "keyboard",
      kbd: "?",
      onSelect: p.onShortcuts,
    },
    { divider: true },
    {
      label: t("ds.navigation.signOut"),
      icon: "log-out",
      onSelect: p.onLogout,
    },
  ];

  return (
    <Topbar crumbs={p.crumbs}>
      <IconButton
        className="gz-menu-btn"
        icon="menu"
        label={t("shell.app.openNavigation")}
        aria-expanded={p.navOpen}
        onClick={p.onToggleNav}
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
                time: formatClock(status.pause_until),
              })
            ) : (
              t("shell.app.paused")
            )
          ) : (
            <Speed bps={p.speed} />
          )}
        </span>
        {p.showResources && !limited && <ResourceReadout />}
        {status && !limited && (
          <SpeedMenu
            status={status}
            setLimit={p.onSetLimit}
            onStatus={p.onStatus}
            onError={p.onStatusError}
            onDialog={p.onLimitDialog}
          />
        )}
        {!limited && net && (
          <a className="gz-topbar__badge" href={sourcesHref("bittorrent")}>
            <Badge
              tone={net.trouble ? "bad" : "good"}
              icon={net.trouble ? "shield-alert" : "shield-check"}
            >
              {net.text}
            </Badge>
          </a>
        )}
        {!limited && !paused && pausedKinds.length > 0 && (
          <Badge tone="warn" icon="pause">
            {t("shell.app.pausedProtocols", { names })}
          </Badge>
        )}
        {!limited && status?.seeding_paused && (
          <Badge tone="warn" icon="pause">
            {t("shell.app.seedingPaused")}
          </Badge>
        )}
        {p.reconnecting && (
          <span role="status" className="gz-mono gz-reconnecting">
            {t("shell.app.reconnecting")}
          </span>
        )}
      </div>
      <span className="gz-topbar__sep" aria-hidden="true" />
      <IconButton
        icon="search"
        label={t("shell.app.searchShortcut")}
        onClick={p.onPalette}
      />
      {!limited && <NotificationsPanel feed={p.feed} />}
      <IconButton
        icon={p.theme === "dark" ? "sun" : "moon"}
        label={t("shell.app.switchTheme")}
        onClick={p.onToggleTheme}
      />
      {limited ? null : paused ? (
        <Button
          variant="secondary"
          size="sm"
          icon="play"
          title={t("shell.app.resumeAllTitle")}
          onClick={p.onTogglePause}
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
            pauseFor: p.onPauseFor,
            custom: p.onCustomPause,
            protocols: {
              protocols: usedProtocols(health, pausedKinds),
              paused: pausedKinds,
              seeding: !!health?.bittorrent,
              seedingPaused: !!status?.seeding_paused,
              toggleProtocol: p.onToggleProtocol,
              toggleSeeding: p.onToggleSeeding,
            },
          })}
        />
      )}
      <Button size="sm" icon="plus" onClick={p.onAdd}>
        {t("shell.app.addNzb")}
      </Button>
      <DropdownMenu
        align="end"
        trigger={
          <button
            type="button"
            className="gz-usermenu"
            aria-haspopup="menu"
            aria-label={t("shell.app.userMenu", { name: session.username })}
          >
            <Avatar name={session.username} size={28} />
          </button>
        }
        items={userItems}
      />
    </Topbar>
  );
}
