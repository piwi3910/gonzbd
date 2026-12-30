import { useEffect, useMemo, useState } from "react";
import type { Job } from "../api/types.ts";
import { CommandPalette, type CommandItem } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { t } from "../i18n/index.ts";
import { fetchQueue, pauseForMinutes } from "../queue/actions.ts";
import { STATE_LABEL } from "../queue/model.ts";
import {
  formerPaths,
  navigate,
  NAV,
  ROUTE_TABLE,
  SOURCE_TAB_LABEL,
  SOURCE_TABS,
  type Route,
} from "../router.ts";
import { api } from "../api/client.ts";
import { USER_ROUTES } from "../auth/session.ts";
import { ProtocolBadge } from "../ui/ProtocolBadge.tsx";
import { matchScore, rankItems } from "./rank.ts";
import {
  groupLabel,
  mergeGroups,
  useServerSearch,
  type SearchResult,
} from "./search.ts";

export interface CommandActions {
  /** An account of the user role: no pause, and only the pages it has (GONZBD-ADR-20). */
  limited?: boolean;
  paused: boolean;
  togglePause: () => void;
  addNzb: () => void;
  toggleTheme: () => void;
  showShortcuts: () => void;
}

type Cmd = CommandItem & { run: () => void };

const PAGE_ICONS: Partial<Record<Route, string>> = Object.fromEntries(
  NAV.map((n) => [n.route, n.icon]),
);
PAGE_ICONS.add = "plus";
PAGE_ICONS.import = "file-up";
PAGE_ICONS.api = "key-round";
PAGE_ICONS["settings-storage"] = "folder-open";
PAGE_ICONS["settings-backup"] = "archive";
PAGE_ICONS["settings-users"] = "users";
PAGE_ICONS["settings-webhooks"] = "webhook";
PAGE_ICONS.customize = "layers";

const GO_HINTS: Partial<Record<Route, string>> = {
  dashboard: "G O",
  queue: "G D",
  history: "G H",
  sources: "G S",
  settings: "G ,",
};

/** Routes, actions and current queue jobs, in the groups of the design. */
export function buildItems(actions: CommandActions, jobs: Job[]): Cmd[] {
  const items: Cmd[] = [
    ...(actions.limited
      ? []
      : [
          {
            group: t("shell.search.groupActions"),
            label: actions.paused
              ? t("shell.commandMenu.resumeAll")
              : t("shell.commandMenu.pauseAll"),
            icon: actions.paused ? "play" : "pause",
            hint: "P",
            keywords: t("shell.commandMenu.pauseKeywords"),
            run: actions.togglePause,
          },
        ]),
    {
      group: t("shell.search.groupActions"),
      label: t("shell.commandMenu.addNzb"),
      icon: "plus",
      hint: "N",
      keywords: t("shell.commandMenu.addKeywords"),
      run: actions.addNzb,
    },
    {
      group: t("shell.search.groupActions"),
      label: t("shell.commandMenu.switchTheme"),
      icon: "sun",
      hint: "T",
      keywords: t("shell.commandMenu.themeKeywords"),
      run: actions.toggleTheme,
    },
    {
      group: t("shell.search.groupActions"),
      label: t("shell.commandMenu.shortcuts"),
      icon: "keyboard",
      hint: "?",
      keywords: t("shell.commandMenu.shortcutsKeywords"),
      run: actions.showShortcuts,
    },
  ];
  for (const j of jobs) {
    items.push({
      id: `job:${j.id}`,
      group: t("shell.search.groupJobs"),
      label: j.name,
      icon: "download",
      badge: <ProtocolBadge kind={j.source_kind} />,
      hint: `${STATE_LABEL[j.state]} · ${formatBytes(j.bytes)}`,
      keywords: j.category,
      run: () => navigate("job", j.id),
    });
  }
  for (const r of ROUTE_TABLE) {
    if (r.route === "job" || r.route === "states" || r.route === "setup")
      continue;
    if (actions.limited && !USER_ROUTES.has(r.route)) continue;
    items.push({
      id: `page:${r.route}`,
      group: t("shell.commandMenu.groupPages"),
      label: r.crumbs[r.crumbs.length - 1] ?? r.label,
      icon: PAGE_ICONS[r.route] ?? "file-text",
      hint:
        GO_HINTS[r.route] ?? (r.crumbs.length > 1 ? r.crumbs[0] : undefined),
      keywords: [
        t("shell.commandMenu.goTo", { path: r.path }),
        ...formerPaths(r.path),
      ].join(" "),
      run: () => navigate(r.route),
    });
    // Each protocol opens its own tab of the Sources page (GONZBD-288).
    if (r.route === "sources")
      for (const tab of SOURCE_TABS)
        items.push({
          id: `page:sources/${tab}`,
          group: t("shell.commandMenu.groupPages"),
          label: t(SOURCE_TAB_LABEL[tab]),
          icon: PAGE_ICONS.sources ?? "file-text",
          hint: r.label,
          keywords: t("shell.commandMenu.goTo", { path: `${r.path}/${tab}` }),
          run: () => navigate("sources", tab),
        });
  }
  return items;
}

export interface CommandMenuProps extends CommandActions {
  open: boolean;
  onClose: () => void;
}

/** What a server result does when chosen: open its route, or run the action it names. */
function serverItem(r: SearchResult, actions: CommandActions): Cmd | null {
  const base = {
    id: r.id,
    label: r.title,
    group: groupLabel(r.kind),
    icon: r.icon,
    hint: r.hint,
    badge: r.source_kind ? <ProtocolBadge kind={r.source_kind} /> : undefined,
  };
  if (r.kind !== "action")
    return {
      ...base,
      run: () => {
        if (r.href) window.location.hash = r.href;
      },
    };
  const id = r.id.replace(/^action:/, "");
  const run: Record<string, (() => void) | undefined> = {
    pause_all: actions.paused ? undefined : actions.togglePause,
    resume_all: actions.paused ? actions.togglePause : undefined,
    pause_postprocessing: () =>
      void api("/api/v1/status", {
        method: "PUT",
        body: { postprocessing_paused: true },
      }),
    pause_1h: () => void pauseForMinutes(60),
    add_nzb: actions.addNzb,
    toggle_theme: actions.toggleTheme,
    shortcuts: actions.showShortcuts,
    customize: () => navigate("customize"),
  };
  const fn = run[id];
  return fn ? { ...base, hint: r.hint || undefined, run: fn } : null;
}

export function CommandMenu({ open, onClose, ...actions }: CommandMenuProps) {
  const [jobs, setJobs] = useState<Job[]>([]);
  // Queue jobs are loaded when the palette opens, so the list is current.
  useEffect(() => {
    if (!open) return;
    let live = true;
    fetchQueue(100, 0).then(
      (l) => live && setJobs(l.jobs),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [open]);

  const { paused, togglePause, addNzb, toggleTheme, showShortcuts, limited } =
    actions;
  const { query, answer } = useServerSearch(open);
  const items = useMemo(
    () =>
      buildItems(
        { paused, togglePause, addNzb, toggleTheme, showShortcuts, limited },
        jobs,
      ),
    [paused, togglePause, addNzb, toggleTheme, showShortcuts, limited, jobs],
  );

  return (
    <CommandPalette<Cmd>
      open={open}
      items={items}
      filter={(all, q) => {
        const client = rankItems(all, q);
        if (q.trim() === "") return client;
        // The server's results for this query; while a newer answer is on its
        // way the older ones stay as far as they still match what is typed.
        const fresh = answer.q === q.trim();
        const server = answer.results
          .filter((r) => fresh || matchScore(r.title, q) !== null)
          .map((r) => serverItem(r, actions))
          .filter((x): x is Cmd => x !== null);
        return mergeGroups(client, server);
      }}
      onQueryChange={query}
      onSelect={(it) => it.run()}
      onClose={onClose}
      placeholder={t("shell.commandMenu.placeholder")}
    />
  );
}
