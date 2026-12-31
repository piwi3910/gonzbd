// Users, Backup, About and Plugins panes of the v2 settings.
export const v2Users = {
  "v2users.plugins.network.granted":
    "Network access is granted to {count, plural, one {# host} other {# hosts}}.",
  "v2users.plugins.network.none": "No network access granted.",
  "v2users.plugins.unsigned.on": "Unsigned plugins are allowed",
  "v2users.plugins.unsigned.off": "Unsigned plugins are refused",
  "v2users.plugins.policy.title": "Plugin policy",
  "v2users.plugins.policy.sub":
    "Plugins run sandboxed and only with the permissions you approved",
  "v2users.import.title": "Import from another app",
  "v2users.import.sub":
    "Settings only: servers, keys, categories and folders. The queue, partial downloads and history are never imported.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf and categories.json: categories, save paths, speed and seeding limits",
  "v2users.import.nzbget":
    "nzbget.conf: servers, categories, folders and speed limit",
  "v2users.import.transmission":
    "settings.json: folders, speed limits and the alternative speed schedule",
  "v2users.import.jdownloader":
    "The cfg folder: download folder, speed limit and simultaneous downloads",
  "v2users.import.go": "Import",
  "v2users.import.goAria": "Import from {client}",
} as const;
