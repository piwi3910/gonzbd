import { useEffect, useMemo, useState } from "react";
import type { Job } from "../api/types.ts";
import { CommandPalette, type CommandItem } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { fetchQueue } from "../queue/actions.ts";
import { STATE_LABEL } from "../queue/model.ts";
import { navigate, NAV, ROUTE_TABLE, type Route } from "../router.ts";
import { rankItems } from "./rank.ts";

export interface CommandActions {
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
  dashboard: "G D",
  queue: "G Q",
  history: "G H",
  servers: "G S",
  settings: "G ,",
};

/** Routes, actions and current queue jobs, in the groups of the design. */
export function buildItems(actions: CommandActions, jobs: Job[]): Cmd[] {
  const items: Cmd[] = [
    {
      group: "Actions",
      label: actions.paused ? "Resume all downloads" : "Pause all downloads",
      icon: actions.paused ? "play" : "pause",
      hint: "P",
      keywords: "pause resume stop start downloads",
      run: actions.togglePause,
    },
    {
      group: "Actions",
      label: "Add NZB",
      icon: "plus",
      hint: "N",
      keywords: "upload nzb file url new",
      run: actions.addNzb,
    },
    {
      group: "Actions",
      label: "Switch light or dark theme",
      icon: "sun",
      hint: "T",
      keywords: "theme dark light appearance",
      run: actions.toggleTheme,
    },
    {
      group: "Actions",
      label: "Keyboard shortcuts",
      icon: "keyboard",
      hint: "?",
      keywords: "help keys",
      run: actions.showShortcuts,
    },
  ];
  for (const j of jobs) {
    items.push({
      id: `job:${j.id}`,
      group: "Jobs",
      label: j.name,
      icon: "download",
      hint: `${STATE_LABEL[j.state]} · ${formatBytes(j.bytes)}`,
      keywords: j.category,
      run: () => navigate("job", j.id),
    });
  }
  for (const r of ROUTE_TABLE) {
    if (r.route === "job" || r.route === "states") continue;
    items.push({
      id: `page:${r.route}`,
      group: "Pages",
      label: r.crumbs[r.crumbs.length - 1] ?? r.label,
      icon: PAGE_ICONS[r.route] ?? "file-text",
      hint:
        GO_HINTS[r.route] ?? (r.crumbs.length > 1 ? r.crumbs[0] : undefined),
      keywords: `go to ${r.path}`,
      run: () => navigate(r.route),
    });
  }
  return items;
}

export interface CommandMenuProps extends CommandActions {
  open: boolean;
  onClose: () => void;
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

  const { paused, togglePause, addNzb, toggleTheme, showShortcuts } = actions;
  const items = useMemo(
    () =>
      buildItems(
        { paused, togglePause, addNzb, toggleTheme, showShortcuts },
        jobs,
      ),
    [paused, togglePause, addNzb, toggleTheme, showShortcuts, jobs],
  );

  return (
    <CommandPalette<Cmd>
      open={open}
      items={items}
      filter={rankItems}
      onSelect={(it) => it.run()}
      onClose={onClose}
      placeholder="Search jobs, servers, settings, or type a command"
    />
  );
}
