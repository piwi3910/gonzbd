// Messages of the system health checks, the speed tests, the dashboard badge and the app update toast. Keys: diagnostics.health.<name>, diagnostics.speed.<name>, shell.update.<name>.
// diagnostics.health.<code>.title and .detail are written for every finding code the server sends (internal/syshealth: Code:).
export const health = {
  "shell.update.title": "Update available",
  "shell.update.reload": "Reload",
  "shell.update.body":
    "A new version of Gonzo is ready. Reload to use it; downloads keep running.",

  "settings.appSection.install.installed": "Gonzo is installed on this device",
  "settings.appSection.install.ios":
    "Tap Share in Safari, then choose Add to Home Screen",
  "settings.appSection.install.prompt":
    "Adds Gonzo to this device's apps, with its own window",
  "settings.appSection.installButton": "Install app",
  "settings.appSection.install.started": "Gonzo is being installed",
  "settings.appSection.install.failed": "Could not install the app",

  "diagnostics.health.title": "System health",
  "diagnostics.health.sub":
    "Settings that conflict, expose data or hold the downloads back",
  "diagnostics.health.attention": "{count} to look at",
  "diagnostics.health.ok": "No problems",
  "diagnostics.health.checked": "Disk and clock checked {ago}",
  "diagnostics.health.recheck": "Check again",
  "diagnostics.health.checking": "Checking…",
  "diagnostics.health.findings.aria": "Findings",
  "diagnostics.health.nothing": "Nothing to fix. Looked at {checks}.",
  "diagnostics.health.fine": "Fine: {checks}.",
  "diagnostics.health.pending":
    "The disk and clock checks have not run yet. They finish within a few seconds of starting.",
  "diagnostics.health.badge":
    "{count, plural, one {# health problem} other {# health problems}}",
  "diagnostics.health.badge.title":
    "Open the system health checks on Diagnostics",
  "diagnostics.health.severity.info": "Note",
  "diagnostics.health.severity.warning": "Warning",
  "diagnostics.health.severity.error": "Error",

  "diagnostics.health.check.servers": "servers",
  "diagnostics.health.check.servers_tls": "server encryption",
  "diagnostics.health.check.servers_setup": "server settings",
  "diagnostics.health.check.folders_writable": "folders can be written",
  "diagnostics.health.check.folders_distinct": "folders do not overlap",
  "diagnostics.health.check.disk_speed": "disk write rate",
  "diagnostics.health.check.folders_filesystem":
    "one filesystem for publishing",
  "diagnostics.health.check.hardlinks_filesystem": "hard links",
  "diagnostics.health.check.connections_for_line": "connections for the line",
  "diagnostics.health.check.clock": "clock",
  "diagnostics.health.check.tls_verify": "certificate checks",
  "diagnostics.health.check.destinations_tls": "backup certificate checks",

  "diagnostics.health.fix.servers": "Open Servers",
  "diagnostics.health.fix.storage": "Open storage settings",
  "diagnostics.health.fix.pp": "Open post-processing settings",
  "diagnostics.health.fix.backup": "Open backup destinations",
  "diagnostics.health.fix.general": "Open general settings",
  "diagnostics.health.fix.network": "Open network settings",
  "diagnostics.health.fix.speed": "Run a server speed test",

  "diagnostics.health.folder.incomplete": "incomplete folder",
  "diagnostics.health.folder.complete": "complete folder",
  "diagnostics.health.folder.temp": "temporary folder",
  "diagnostics.health.folderAt": "the {folder} ({path})",
  "diagnostics.health.folderPair": "{a} and {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# connection} other {# connections}}",

  "diagnostics.health.servers_none.title": "No servers are configured",
  "diagnostics.health.servers_none.detail":
    "Without a news server nothing can be downloaded. Add the server of your Usenet provider.",
  "diagnostics.health.servers_all_off.title": "No server is switched on",
  "diagnostics.health.servers_all_off.detail":
    "Every server is disabled or has no connections, so queued jobs cannot download.",
  "diagnostics.health.servers_only_fallback.title":
    "Only fallback servers are switched on",
  "diagnostics.health.servers_only_fallback.detail":
    "Fallback servers are asked only for articles the primary servers could not supply. Switch on or add a primary server.",
  "diagnostics.health.servers_no_tls.title": "Not every server uses TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {connects} other {connect}} without TLS, so the username, the password and every article cross the network unencrypted. Switch TLS on and use the provider's TLS port, often 563.",
  "diagnostics.health.server_no_username.title": "A server has no username",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {has} other {have}} no username. Most providers require one; without it connecting usually fails.",
  "diagnostics.health.server_few_connections.title":
    "A server allows few connections",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {allows} other {allow}} fewer than {limit} connections. That is right for a small allowance; with a larger one, raise it so the line can be used fully. The ceiling is not a target: Gonzo decides how many to use.",
  "diagnostics.health.server_low_retention.title":
    "A server has a low retention",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {is} other {are}} set to less than {days} days of retention. Unless skipping is switched on the figure only orders servers, but older posts are less likely to be there.",
  "diagnostics.health.backup_no_verify.title":
    "A backup destination does not verify its certificate",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {accepts} other {accept}} any certificate, so anyone on the path could read or replace the backups sent there. Pin the certificate's fingerprint or use a certificate the system trusts, then switch verification back on.",
  "diagnostics.health.tls_verify_off.title":
    "Certificate verification is switched off",
  "diagnostics.health.tls_verify_off.detail":
    "Certificates are not verified for {names} (Settings, Network). A host on the path could read or replace those calls. Pin or install a trusted certificate on the target and switch verification back on.",
  "diagnostics.health.folders_overlap.title": "Folders overlap",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: the same folder, or one lies inside the other. Cleanup of one can then reach the other's files; give each its own folder.",
  "diagnostics.health.folder_unwritable.title": "A folder cannot be written",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Jobs cannot download or publish there. Check that it exists and that Gonzo's user may write to it.",
  "diagnostics.health.folder_very_slow.title":
    "The {folder} writes very slowly",
  "diagnostics.health.folder_very_slow.detail":
    "A short synced write to {path} ran at {rate}. Downloads cannot be written faster than that. Point the folder at a local disk or SSD; a network share or an SD card is the usual cause.",
  "diagnostics.health.folder_slow.title": "The {folder} writes slowly",
  "diagnostics.health.folder_slow.detail":
    "A short synced write to {path} ran at {rate}. If downloads stay below your line speed, run the disk test on the Diagnostics page.",
  "diagnostics.health.folder_slow.detailLine":
    "A short synced write to {path} ran at {rate} while the measured line speed is {line}. If downloads stay below your line speed, run the disk test on the Diagnostics page.",
  "diagnostics.health.folders_split_filesystem.title":
    "Incomplete and complete folders are on different filesystems",
  "diagnostics.health.folders_split_filesystem.detail":
    "Finished jobs cannot be moved into place with a rename. Gonzo copies them, checks the copy and then publishes it, which takes extra time and about one more job's worth of free space. Put both folders on one filesystem to publish with a rename.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Hard links are on, but the folders are on different filesystems",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Hard-linking verified files into the output folder needs both folders on one filesystem, so the setting does nothing here ({error}). Put the folders on one filesystem or switch hard links off.",
  "diagnostics.health.connections_too_few.title":
    "Too few connections for the line speed",
  "diagnostics.health.connections_too_few.detail":
    "The measured line speed is {line}. With {total} allowed and {basis}, about {need} are needed to fill it. Raise the allowance if the provider gives you more, or accept that downloads stay below the line.",
  "diagnostics.health.connections_too_few.assumed":
    "taking one connection to carry about {rate} (an assumption; a server speed test measures it)",
  "diagnostics.health.connections_too_few.measured":
    "a server test measured about {rate} per connection",
  "diagnostics.health.clock_unknown.title": "The clock could not be compared",
  "diagnostics.health.clock_unknown.detail":
    "No server or web address answered with its time ({error}), so the clock was not checked.",
  "diagnostics.health.clock_off.title": "The clock is off",
  "diagnostics.health.clock_far_off.title": "The clock is far off",
  "diagnostics.health.clock.detailAhead":
    "This machine's clock is {offset} ahead of {source}. Certificates, schedules and the dates of RSS items depend on it; set up time synchronisation (NTP) on the host.",
  "diagnostics.health.clock.detailBehind":
    "This machine's clock is {offset} behind {source}. Certificates, schedules and the dates of RSS items depend on it; set up time synchronisation (NTP) on the host.",

  "diagnostics.speed.title": "Speed tests",
  "diagnostics.speed.sub":
    "Measure a server, the disks and the network on request. One test runs at a time, each is limited in time and bytes, and each can be cancelled.",
  "diagnostics.speed.running": "Running",
  "diagnostics.speed.idle": "Idle",
  "diagnostics.speed.cancel": "Cancel the test",
  "diagnostics.speed.pause": "Pause downloads during the test",
  "diagnostics.speed.pause.hint":
    "Downloads resume when it ends. Left off, nothing is paused and the figures include what running downloads use.",
  "diagnostics.speed.running.server": "Downloading articles from the server…",
  "diagnostics.speed.running.disk": "Writing to the folders…",
  "diagnostics.speed.running.network": "Downloading the test file…",
  "diagnostics.speed.running.serverPaused":
    "Downloading articles from the server (downloads paused)…",
  "diagnostics.speed.running.diskPaused":
    "Writing to the folders (downloads paused)…",
  "diagnostics.speed.running.networkPaused":
    "Downloading the test file (downloads paused)…",
  "diagnostics.speed.server.title": "News server",
  "diagnostics.speed.server.note":
    "Connects like the connection test, then downloads up to 40 articles of a recent job over up to 4 connections, for at most 10 seconds.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (off)",
  "diagnostics.speed.server.test": "Test server",
  "diagnostics.speed.disk.title": "Disks",
  "diagnostics.speed.disk.note":
    "Writes and syncs up to 32 MB to a temporary file in the incomplete and in the complete folder, then deletes it.",
  "diagnostics.speed.disk.test": "Test disks",
  "diagnostics.speed.network.title": "Network",
  "diagnostics.speed.network.note":
    "Downloads a public test file through the outbound proxy, at most 64 MB. Leave the address empty to skip this test.",
  "diagnostics.speed.network.url": "Test file address",
  "diagnostics.speed.network.url.none":
    "No address is set: the network test is skipped.",
  "diagnostics.speed.network.test": "Test network",
  "diagnostics.speed.network.skipped":
    "No test file address is set, so the network test was skipped. Enter the address of a file to download, or leave the test out.",
  "diagnostics.speed.state.done": "Done",
  "diagnostics.speed.state.failed": "Failed",
  "diagnostics.speed.state.cancelled": "Cancelled",
  "diagnostics.speed.state.skipped": "Skipped",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, downloads were paused",
  "diagnostics.speed.kv.download": "Download",
  "diagnostics.speed.kv.perConnection": "Per connection ({count})",
  "diagnostics.speed.kv.articles": "Articles",
  "diagnostics.speed.kv.articlesValue": "{articles} in {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} in {seconds}, {size}, {missing} missing",
  "diagnostics.speed.kv.connect": "Connect and sign in",
  "diagnostics.speed.kv.write": "Write, {folder}",
  "diagnostics.speed.kv.writeError": "cannot write: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, sync {ms} ms",
  "diagnostics.speed.kv.firstByte": "First byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, through {proxy}",
  "diagnostics.speed.kv.transferred": "Transferred",
  "diagnostics.speed.kv.transferredValue": "{size} in {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} in {seconds} (stopped at the limit)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Fetching the address…",
  "diagnostics.speed.running.httpPaused":
    "Fetching the address (downloads paused)…",
  "diagnostics.speed.running.remote": "Reading from the remote source…",
  "diagnostics.speed.running.remotePaused":
    "Reading from the remote source (downloads paused)…",
  "diagnostics.speed.http.title": "Web address",
  "diagnostics.speed.http.note":
    "Fetches the address you enter the way a web download does: through its proxy, address rules and saved logins. It reads at most 64 MB in 15 seconds, writes nothing and is not counted in the statistics. No address is chosen for you.",
  "diagnostics.speed.http.url": "Address to fetch",
  "diagnostics.speed.http.test": "Test address",
  "diagnostics.speed.remote.title": "Remote source",
  "diagnostics.speed.remote.note":
    "Reads the largest file in the source's folder, at most 64 MB in 15 seconds, using one of the source's transfers. Nothing is written, and nothing is counted in the statistics.",
  "diagnostics.speed.remote.none": "No remote source is set up.",
  "diagnostics.speed.remote.pick": "Remote source",
  "diagnostics.speed.remote.test": "Test source",
  "diagnostics.speed.unsupported":
    "Debrid services and BitTorrent have no speed test: an honest figure needs a file or a swarm you choose yourself.",
  "diagnostics.speed.kv.target": "Tested",
  "diagnostics.speed.note.no_articles":
    "No articles were available to download; only the connection was timed.",
  "diagnostics.speed.note.no_job":
    "No job with articles is in the history yet, so only the connection was timed. Add a job and run the test again.",
  "diagnostics.speed.code.not_supported":
    "There is no speed test for {protocol}.",
  "diagnostics.speed.code.target_required": "Choose what to test.",
  "diagnostics.speed.code.target_invalid":
    "The address must be an http or https address.",
  "diagnostics.speed.code.no_such_target":
    "That server or source no longer exists.",
  "diagnostics.speed.code.invalid": "The request cannot be run.",
  "diagnostics.speed.code.busy":
    "A speed test is already running. Wait for it to end or cancel it.",
  "diagnostics.speed.code.slots_busy":
    "Downloads are using every connection this protocol allows, so the test did not run. Try again when they have finished.",
  "diagnostics.speed.code.unavailable": "This test is not available.",
  "diagnostics.speed.code.connect_failed": "Could not connect: {reason}.",
  "diagnostics.speed.code.no_articles":
    "No article could be downloaded: {reason}.",
  "diagnostics.speed.code.fetch_failed": "The fetch failed: {reason}.",
  "diagnostics.speed.code.http_status": "The server answered {status}.",
  "diagnostics.speed.code.empty": "Nothing was received.",
  "diagnostics.speed.code.no_file": "The remote source holds no file to read.",
  "diagnostics.speed.code.failed": "The test failed.",
  "diagnostics.speed.reason.timeout": "the connection timed out",
  "diagnostics.speed.reason.dns_failed": "the host name was not found",
  "diagnostics.speed.reason.connection_refused": "the connection was refused",
  "diagnostics.speed.reason.tls_failed": "the secure connection failed",
  "diagnostics.speed.reason.connection_lost": "the connection was lost",
  "diagnostics.speed.reason.auth_failed": "the login was refused",
  "diagnostics.speed.reason.blocked_address":
    "private addresses are blocked (see the web download settings)",
  "diagnostics.speed.reason.articles_missing":
    "the server no longer has the articles",
  "diagnostics.speed.reason.failed": "an error occurred",
} as const;
