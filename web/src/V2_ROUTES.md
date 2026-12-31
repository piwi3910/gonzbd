# v2 route table

The hash router is `web/src/router.ts`; the screen of each route is chosen in `web/src/shell/Pages.tsx`.
Every v2 page has its route now, so a page agent only changes the component its row names (in `Pages.tsx`
or in the page's own folder) and never the table. Routes whose page is not rebuilt yet point at the
current page component, so the app works at every step.

An address is `#/<path>[/<param>][?query][#fragment]`. `param` is whatever follows the path
(`useLocation().param`); `useHashParam("name")` reads and writes one query parameter in place.

## Pages

| Route id      | Path                            | Component today                                                                                                  | Artboard                 | Owner area (folder)          |
| ------------- | ------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ------------------------ | ---------------------------- |
| `dashboard`   | `overview`                      | `dashboard/Dashboard` (phone: `mobile/MobileDashboard`)                                                          | G2Overview, G2Customize  | dashboard, customize, mobile |
| `queue`       | `downloads[/<job id>]`          | `queue/Queue` (param = the job shown in the detail pane, not read yet)                                           | G2Downloads, G2JobPanels | queue                        |
| `job`         | `job/<job id>`                  | `job/JobDetail` (the full page: Files, Logs, Explain, Edit, Stream)                                              | G2JobPanels              | job                          |
| `add`         | `add`                           | opens `add/AddDownload` over the page behind it                                                                  | G2Add                    | add                          |
| `history`     | `history`                       | `history/History`                                                                                                | G2History                | history                      |
| `search`      | `discover`                      | `search/Search` (Discover: search and feeds)                                                                     | G2Discover               | search                       |
| `sources`     | `sources[/<tab>]`               | `protocols/Sources` (param = tab: `usenet`, `bittorrent`, `debrid`, `remote-sources`, `web-sites`)               | G2Sources                | protocols, servers           |
| `statistics`  | `statistics`                    | `statistics/Statistics`                                                                                          | G2Statistics             | statistics                   |
| `scheduler`   | `scheduler`                     | `scheduler/Scheduler`                                                                                            | G2Scheduler              | scheduler                    |
| `diagnostics` | `diagnostics`                   | `diagnostics/Diagnostics` (in the sidebar after Scheduler)                                                       | G2Diagnostics            | diagnostics                  |
| `activity`    | `activity`                      | `activity/Activity`                                                                                              | G2Activity               | activity                     |
| `import`      | `import`                        | `settings/ImportPage`                                                                                            | G2Import                 | settings                     |
| `customize`   | `customize`                     | `dashboard/Dashboard` in edit mode                                                                               | G2Customize              | customize                    |
| `setup`       | `setup`                         | `setup/Setup` (no chrome)                                                                                        | G2Setup                  | setup                        |
| `states`      | `states`                        | `states/StatesPage`                                                                                              | G2States                 | states                       |
| `plugin`      | `plugins/<plugin id>/<page id>` | `plugins/PluginPage`                                                                                             | G2SettingsPlugins        | plugins                      |
| `api`         | `api`                           | `ApiPage` in `shell/Pages.tsx`: the account page of a user-role account; for an admin the same as Users and keys | G2SettingsUsers          | settings                     |

Sidebar order (`NAV`): Overview, Downloads, History, Discover, Sources, Statistics, Scheduler,
Diagnostics, Activity, Settings. Plugin pages go before Settings. `job`, `add` highlight Downloads;
`customize`, `setup`, `states` highlight Overview (`navFor`).

## Settings

One route family: `settings` with the pane as `param`. `settings-storage`, `settings-backup`,
`settings-users` and `settings-webhooks` are aliases for `settings/storage`, `settings/backup`,
`settings/users` and `settings/notify/webhooks` (older code navigates to them); new code uses
`navigate("settings", "<pane>")` / `hrefFor("settings", "<pane>")`.

Panes, in the order of the sidebar of Settings (`PANES` in `settings/panes.ts`; artboard G2Settings and its G2Settings* siblings):

| Pane id     | Name                       | Artboard           | Sections it shows today (`MERGED`)                                                                                |
| ----------- | -------------------------- | ------------------ | ----------------------------------------------------------------------------------------------------------------- |
| `general`   | General                    | G2SettingsGeneral  | `general`, `appearance` (theme, density, units, language, tab status)                                             |
| `protocols` | Protocols                  | G2Settings         | `downloads` (limits, jobs at once, queue behaviour)                                                               |
| `storage`   | Categories and storage     | G2SettingsStorage  | `storage`, `sorting`, `watch`                                                                                     |
| `pp`        | Post-processing            | G2SettingsPP       | `pp`                                                                                                              |
| `arr`       | Sonarr and Radarr          | G2SettingsArr      | `integrations` (API access, qBittorrent API, path mapping)                                                        |
| `notify`    | Notifications and webhooks | G2SettingsNotify   | `notifications`, `webhooks` (3rd-party integrations), `app` (push, PWA)                                           |
| `plugins`   | Plugins                    | G2SettingsPlugins  | `plugins`                                                                                                         |
| `rss`       | RSS feeds                  | G2Discover (feeds) | `rss`; stays a pane until the Discover page takes the feeds over, then it is removed and `settings/rss` redirects |
| `users`     | Users                      | G2SettingsUsers    | `users`                                                                                                           |
| `network`   | Network and proxy          | G2SettingsNetwork  | `network`, `metrics`                                                                                              |
| `backup`    | Backup and import          | G2SettingsBackup   | `backup`                                                                                                          |
| `about`     | About and updates          | G2SettingsAbout    | `about`                                                                                                           |

A pane of a plugin that declares a settings form is `plugin.<id>` and is listed before Backup.

A pane that has more than one section renders them one after the other (`settings/Settings.tsx`,
`Body`). A settings agent that rebuilds a pane replaces the entries of its `MERGED` list with the new
component and updates `Section`; the address of the pane does not change.

### Old addresses

`MOVED` in `router.ts` redirects (with `replaceState`; the query string and fragment go along):

| Old address                                                     | Now                                 |
| --------------------------------------------------------------- | ----------------------------------- |
| `dashboard`, `queue`, `search`                                  | `overview`, `downloads`, `discover` |
| `servers`, `settings/indexers`                                  | `sources/usenet`                    |
| `usenet`, `bittorrent`, `debrid`, `remote-sources`, `web-sites` | `sources/<tab>`                     |
| `settings/downloads`                                            | `settings/protocols`                |
| `settings/integrations[/<row>]`                                 | `settings/arr[/<row>]`              |
| `settings/notifications`                                        | `settings/notify`                   |
| `settings/webhooks`                                             | `settings/notify/webhooks`          |
| `settings/app`                                                  | `settings/notify/app`               |
| `settings/metrics`                                              | `settings/network/metrics`          |
| `settings/watch`                                                | `settings/storage/watch`            |
| `settings/sorting`                                              | `settings/storage/sorting`          |
| `settings/appearance`                                           | `settings/general/appearance`       |

An address with a section (`settings/storage/sorting`) shows that section alone, as the old pane did; the
pane's own entry in the sidebar of Settings shows all its sections. The table of moved panes is
`MOVED_PANES` in `settings/panes.ts`; the redirects are built from it, so one edit changes both.

## Shared chrome

The shell (`shell/Shell.tsx`) owns the sidebar, the top bar (`shell/TopBar.tsx`), the notifications
panel (`shell/NotificationsPanel.tsx`), the command palette (`shell/CommandMenu.tsx`), the shortcuts sheet
and the toasts. A page does not draw its own top bar; it draws its content with the blocks of `web/src/v2`
(see its README).
