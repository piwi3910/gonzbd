// The v2 settings panes: the line under each pane's title, the bar of unsaved changes and the protocols table.
export const v2Settings = {
  "settings.v2.sub.general":
    "Language, appearance, duplicate check and what new downloads do",
  "settings.v2.sub.protocols":
    "Switch each protocol on or off, set its speed limit and its seeding goals",
  "settings.v2.sub.storage":
    "Folders, categories, sorting rules, the watched folder and what is cleaned up",
  "settings.v2.sub.pp":
    "What happens to a download after it finished: repair, unpacking and passwords",
  "settings.v2.sub.arr":
    "Connect your media apps through the SABnzbd and qBittorrent APIs",
  "settings.v2.sub.notify":
    "Where Gonzo tells you what happened: channels, events, quota alerts, webhooks and push",
  "settings.v2.sub.plugins":
    "Install plugins, review what each may do and decide who is trusted",
  "settings.v2.sub.rss": "Feeds that add downloads by themselves",
  "settings.v2.sub.users": "Accounts, quotas, API keys and tokens",
  "settings.v2.sub.network":
    "DNS, proxies, certificates, ports and the metrics endpoints",
  "settings.v2.sub.backup":
    "Back up and restore the configuration, or bring it over from another client",
  "settings.v2.sub.about": "The version you run and whether a newer one is out",
  "settings.v2.sub.plugin": "The settings of this plugin",
  "settings.v2.unsaved.title": "Unsaved changes",
  "settings.v2.unsaved.save": "Save changes",
  "settings.v2.unsaved.discard": "Discard changes",
  "settings.v2.unsaved.section": "This section",
  "settings.v2.leave.title": "Leave without saving?",
  "settings.v2.leave.body": "These have changes that are not saved: {names}.",
  "settings.v2.leave.stay": "Stay here",
  "settings.v2.leave.leave": "Leave without saving",
  "settings.v2.protocols.title": "Protocols",
  "settings.v2.protocols.sub":
    "A protocol that is off takes no new job, and its queued jobs wait",
  "settings.v2.protocols.col.protocol": "Protocol",
  "settings.v2.protocols.col.limit": "Speed limit now",
  "settings.v2.protocols.col.state": "State",
  "settings.v2.protocols.use": "Use {name}",
  "settings.v2.protocols.switchedOn": "{name} switched on",
  "settings.v2.protocols.switchedOff":
    "{name} switched off, its queued jobs are paused",
  "settings.v2.protocols.loadError": "The protocols could not be loaded",
  "settings.v2.orphans.title": "Leftover files",
  "settings.v2.orphans.sub": "Files that no job owns",
  "settings.v2.orphans.find": "Find leftovers",
  "settings.v2.orphans.body":
    "A dry run lists the files in the incomplete and temporary folders and the interrupted publish folders that no job owns. Nothing is removed until you tick it and confirm.",
} as const;
