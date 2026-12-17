// Messages of the servers screen. Keys: servers.<component>.<name>, camelCase (docs/translations.md).
export const servers = {
  "servers.page.eyebrow": "Sources",
  "servers.page.title": "Servers",
  "servers.page.sub":
    "{servers, plural, one {# server} other {# servers}} · {conns} connections allowed · tuner {tuner, select, on {on} other {off}} · missing articles retry on fallback servers by priority",
  "servers.page.import": "Import from SABnzbd",
  "servers.page.testAll": "Test all",
  "servers.page.add": "Add server",
  "servers.page.loading": "Loading servers",
  "servers.page.empty.title": "No servers yet",
  "servers.page.empty.description":
    "Add your Usenet provider to start downloading.",
  "servers.page.error.delete": "Could not delete {name}: {error}",
  "servers.page.error.deleteAccount":
    "Could not delete the account {name}: {error}",
  "servers.page.error.change": "Could not change {name}: {error}",
  "servers.page.delete.server.title": "Delete this server?",
  "servers.page.delete.server.confirm": "Delete server",
  "servers.page.delete.server.body":
    "will be removed. Jobs already downloaded are not affected.",
  "servers.page.delete.account.title": "Delete this account?",
  "servers.page.delete.account.confirm": "Delete account",
  "servers.page.delete.account.bodyBefore": "The account",
  "servers.page.delete.account.bodyAfter":
    "is removed. Its servers stay and each uses its own connection limit.",

  "servers.serverCard.primary": "Primary",
  "servers.serverCard.fallback": "Fallback",
  "servers.serverCard.noTls": "No TLS",
  "servers.serverCard.priority": "Priority {n}",
  "servers.serverCard.required": "Required",
  "servers.serverCard.optional": "Optional",
  "servers.serverCard.group": "Group {name}",
  "servers.serverCard.skipped": "Skipped",
  "servers.serverCard.down": "Down",
  "servers.replies.title": "Server replies",
  "servers.replies.line": "Errors: {top} ×{count} in the last hour",
  "servers.replies.lineMore":
    "Errors: {top} ×{count} in the last hour, and {more, plural, one {# other reply} other {# other replies}}",
  "servers.replies.details": "Details",
  "servers.replies.hide": "Hide",
  "servers.replies.col.reply": "Reply",
  "servers.replies.col.what": "What it means",
  "servers.replies.col.hour": "Last hour",
  "servers.replies.col.total": "Since start",
  "servers.replies.col.last": "Last seen",
  "servers.replies.erroring": "Errors",
  "servers.replies.kind.not_found": "not found",
  "servers.replies.kind.removed": "removed",
  "servers.replies.kind.error": "error",
  "servers.replies.kind.connection": "connection",
  "servers.replies.explain.400":
    "The server is shutting down or asked to try later (service temporarily unavailable).",
  "servers.replies.explain.411":
    "The server does not have the article (no such newsgroup or article).",
  "servers.replies.explain.423":
    "The server does not have the article (no article with that number).",
  "servers.replies.explain.430":
    "The server does not have the article: it expired or was never received.",
  "servers.replies.explain.451":
    "Removed for legal reasons: the provider took the article down (a takedown). Another provider may still have it.",
  "servers.replies.explain.480":
    "The server asks for a login before it answers.",
  "servers.replies.explain.481": "The server refused the username or password.",
  "servers.replies.explain.482":
    "The login was refused: the account is blocked or authentication is out of sequence.",
  "servers.replies.explain.502":
    "The server refused the connection or the login: too many connections for the account, or the account is not allowed.",
  "servers.replies.explain.503":
    "The server cannot serve right now (program fault or a feature it does not support).",
  "servers.replies.explain.other":
    "The server answered with a code gonzbd does not know; its own text is shown.",
  "servers.replies.explain.timeout":
    "The server did not answer in time (timeout).",
  "servers.replies.explain.reset":
    "The connection was reset or broken by the server or the network.",
  "servers.replies.explain.refused":
    "The server refused the connection: check the host and port.",
  "servers.replies.explain.tls":
    "The secure (TLS) connection failed: check the certificate and the TLS setting.",
  "servers.replies.explain.dns": "The host name could not be looked up.",
  "servers.replies.explain.eof":
    "The server closed the connection in the middle of an answer.",
  "servers.serverCard.healthy": "Healthy",
  "servers.serverCard.enable": "Enable {name}",
  "servers.serverCard.speed": "Speed",
  "servers.serverCard.latency": "Latency p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Missing",
  "servers.serverCard.recovered": "Recovered",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Today",
  "servers.serverCard.connections": "Connections",
  "servers.serverCard.connections.tuner": "Connections · tuner: {word}",
  "servers.serverCard.connections.fallback":
    "Connections · used only for missing articles",
  "servers.serverCard.quotaUsed": "The quota is used up.",
  "servers.serverCard.forecast": "{when} · {days} days left at {rate} a day",
  "servers.serverCard.forecast.renews": "Renews before it runs out",
  "servers.serverCard.forecast.runsOut": "Runs out {date}",
  "servers.serverCard.test.aria": "Test {name}",
  "servers.serverCard.edit.aria": "Edit {name}",
  "servers.serverCard.tuningLog": "Tuning log",
  "servers.serverCard.tuningLog.aria": "Tuning log of {name}",
  "servers.serverCard.more": "More for {name}",
  "servers.serverCard.requiredNote":
    "It is required: downloads are paused until it answers.",

  "servers.model.cost.block": "Block cost · {amount}",
  "servers.model.cost.blockFor": "Block cost · {amount} for {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} used",
  "servers.model.cost.monthly": "Monthly cost · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB at the full quota",
  "servers.model.tuner.starting": "starting",
  "servers.model.tuner.probing": "probing",
  "servers.model.tuner.holding": "holding",
  "servers.model.tuner.settled": "settled",
  "servers.model.tuner.idle": "waiting for work",
  "servers.model.tuner.pinned": "pinned",
  "servers.model.tuner.at": "{word} at {n}",
  "servers.model.decision.start": "start",
  "servers.model.decision.cap": "cap",
  "servers.model.decision.pin": "pin",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "grow",
  "servers.model.decision.shrink": "shrink",
  "servers.model.decision.hold": "hold",
  "servers.model.down.retryNow": "Retrying now.",
  "servers.model.down.retryIn": "Next retry in {time}.",
  "servers.model.down.failed": "Connection failed",
  "servers.model.down.askedNow": "Asked again now.",
  "servers.model.down.askedAt": "Asked again at {at}, in {time}.",
  "servers.model.down.skipped":
    "Optional server, skipped since {since} after {failures, plural, one {# failure} other {# failures}}. {when}",
  "servers.model.down.body":
    "Down since {since} after {failures, plural, one {# failure} other {# failures}}. {retry} Check the username and password, or the account's expiry.",
  "servers.model.quota.block": "Block quota · no reset",
  "servers.model.quota": "Quota",
  "servers.model.quota.period":
    "{period, select, daily {Daily quota} weekly {Weekly quota} other {Monthly quota}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Daily quota} weekly {Weekly quota} other {Monthly quota}} · resets {reset}",

  "servers.testAlert.dns": "Server not found",
  "servers.testAlert.tcp": "Could not connect",
  "servers.testAlert.proxy": "Proxy failed",
  "servers.testAlert.tls": "Secure connection failed",
  "servers.testAlert.auth": "Authentication failed",
  "servers.testAlert.failed": "The test failed",
  "servers.testAlert.error": "The test could not run",
  "servers.testAlert.testing": "Testing the connection…",
  "servers.testAlert.connected": "Connected",
  "servers.testAlert.connectedIn": "Connected in {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: supported (depth used: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: not supported (depth used: {depth}).",
  "servers.endpoints.pipeline.ok": "Pipelining depth {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining not supported: depth {depth} of {configured}. {reason}",
  "servers.testAlert.noRetention": "The server does not report its retention.",
  "servers.testAlert.retention":
    "Retention: {days, plural, one {# day} other {# days}}.",
  "servers.testAlert.used":
    "Used {family}{address}{asSet, select, yes {, as set} other {}}",
  "servers.testAlert.familySet": "Address family set to {family}",
  "servers.testAlert.proxyUsed": "Through the SOCKS5 proxy {proxy}",
  "servers.testAlert.noProxy": "No proxy",
  "servers.testAlert.certExpired": "certificate expired on {date}",
  "servers.testAlert.certValid": "certificate valid until {date}",

  "servers.tunerCard.title": "Tuner decisions · {name}",
  "servers.tunerCard.sub":
    "Measured every {seconds} s with hysteresis; overrides pin the count",
  "servers.tunerCard.pinned.aria": "Pinned connections for {name}",
  "servers.tunerCard.set": "Set",
  "servers.tunerCard.set.aria": "Pin {name} to this many connections",
  "servers.tunerCard.mode.aria": "Tuning mode",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Pin",
  "servers.tunerCard.error.range": "Enter a whole number from 1 to {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Enter a whole number from 1 to the ceiling",
  "servers.tunerCard.notRunning":
    "Adaptive tuning is not running for this server.",
  "servers.tunerCard.disabled": "Tuning pauses while this server is disabled.",
  "servers.tunerCard.none": "No tuning decisions yet.",
  "servers.tunerCard.table.aria": "Tuning decisions of {name}",
  "servers.tunerCard.col.time": "Time",
  "servers.tunerCard.col.connections": "Connections",
  "servers.tunerCard.col.decision": "Decision",
  "servers.tunerCard.col.reason": "Reason",
  "servers.tunerCard.col.goodput": "Goodput",
  "servers.tunerCard.fewer": "Show fewer",
  "servers.tunerCard.older": "Show {count} older",

  "servers.accountsCard.title": "Shared accounts",
  "servers.accountsCard.sub":
    "Entries that share one provider account split its connection allowance",
  "servers.accountsCard.new": "New account",
  "servers.accountsCard.none":
    "No shared accounts. Give two entries of one provider account the same allowance by adding them to an account.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "no servers yet",
  "servers.accountsCard.connections": "{used} / {max} connections",
  "servers.accountsCard.edit": "Edit account {name}",
  "servers.accountsCard.error.name": "The account name is required",
  "servers.accountsCard.error.max":
    "An account needs a shared connection limit of at least 1",
  "servers.accountsCard.name": "Account name",
  "servers.accountsCard.shared": "Shared connections",
  "servers.accountsCard.shared.hint": "All its entries together",
  "servers.accountsCard.members": "Servers on this account",
  "servers.accountsCard.addFirst": "Add a server first.",
  "servers.accountsCard.save": "Save account",

  "servers.form.error.host": "The host name is required",
  "servers.form.error.port": "The port must be between 1 and 65535",
  "servers.form.error.maxConns": "At least one connection is required",
  "servers.form.error.pipelineDepth": "The pipeline depth must be at least 1",
  "servers.form.error.priority": "The priority must be a whole number",
  "servers.form.error.retention": "Retention cannot be negative",
  "servers.form.error.providerGroup": "The group name is at most 64 characters",
  "servers.form.error.proxy":
    "Use a socks5:// address, for example socks5://proxy.lan:1080",
  "servers.form.error.accountName": "The account name is required",
  "servers.form.error.accountMax":
    "An account needs a shared connection limit of at least 1",
  "servers.form.error.costNegative": "The cost cannot be negative",
  "servers.form.error.currency":
    "The currency must be a three letter code such as USD",
  "servers.form.error.quotaNegative": "The quota cannot be negative",
  "servers.form.error.quotaPeriod":
    "Choose daily, weekly or monthly for a quota",
  "servers.form.error.weekday": "The weekday must be Sunday to Saturday",
  "servers.form.error.monthDay": "The day of month must be between 1 and 28",

  "servers.serverForm.error.save": "Could not save the server",
  "servers.serverForm.edit": "Edit {name}",
  "servers.serverForm.description":
    "Saved only after a passing test, unless you save anyway",
  "servers.serverForm.saveChanges": "Save changes",
  "servers.serverForm.saveServer": "Save server",
  "servers.serverForm.saveAnyway": "Save anyway",
  "servers.serverForm.name": "Display name",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Port",
  "servers.serverForm.tls": "TLS with certificate validation",
  "servers.serverForm.username": "Username",
  "servers.serverForm.password": "Password",
  "servers.serverForm.password.stored":
    "A password is saved. It cannot be shown again. Type a new one to replace it; leave this unchanged to keep it.",
  "servers.serverForm.password.hint":
    "Stored on this server and masked in the UI; masking is not encryption.",
  "servers.serverForm.password.show": "Show",
  "servers.serverForm.password.hide": "Hide",
  "servers.serverForm.maxConns": "Max connections",
  "servers.serverForm.maxConns.hint":
    "A ceiling; the tuner finds the best count",
  "servers.serverForm.pipelineDepth": "Pipeline depth",
  "servers.serverForm.ipVersion": "Address family",
  "servers.serverForm.ipVersion.hint":
    "Automatic takes whichever the system prefers. Choose one when the other has a broken route",
  "servers.serverForm.ipVersion.auto": "Automatic",
  "servers.serverForm.ipVersion.v4": "IPv4 only",
  "servers.serverForm.ipVersion.v6": "IPv6 only",
  "servers.serverForm.proxy": "SOCKS5 proxy",
  "servers.serverForm.proxy.placeholder": "Use the news server proxy",
  "servers.serverForm.proxy.hint":
    "socks5://[user:password@]host:port. Empty uses the news server proxy from Settings, if set. TLS stays end to end",
  "servers.serverForm.role": "Role",
  "servers.serverForm.account": "Provider account",
  "servers.serverForm.account.hint":
    "Share an allowance with other entries of the same account",
  "servers.serverForm.account.own": "Its own account",
  "servers.serverForm.account.new": "New shared account…",
  "servers.serverForm.group": "Provider group",
  "servers.serverForm.group.hint":
    "Entries with the same group are one provider: an article one of them reports missing is not asked of the others. Entries on one shared account are grouped already.",
  "servers.serverForm.whenDown": "When it is unreachable",
  "servers.serverForm.whenDown.hint":
    "Required pauses downloads until it answers again. Optional skips it for a back-off period after repeated connection failures.",
  "servers.serverForm.whenDown.normal": "Route around it",
  "servers.serverForm.whenDown.required": "Required: pause downloads",
  "servers.serverForm.whenDown.optional": "Optional: skip it for a while",
  "servers.serverForm.quota": "Quota",
  "servers.serverForm.quota.placeholder": "No quota",
  "servers.serverForm.retention": "Retention (days)",
  "servers.serverForm.retention.hint":
    "Older articles are asked of this server after the others; 0 means unknown or unlimited",
  "servers.serverForm.skipRetention": "Skip articles older than retention",
  "servers.serverForm.skipRetention.hint":
    "Off, retention only decides the order. On, this server is never asked for an article older than its retention, so requests that cannot succeed are not made. It needs a retention above 0.",
  "servers.serverForm.quotaUnit": "Quota unit",
  "servers.serverForm.quotaPeriod": "Quota period",
  "servers.serverForm.period.none": "No quota",
  "servers.serverForm.period.block": "Block (no reset)",
  "servers.serverForm.period.daily": "Daily",
  "servers.serverForm.period.weekly": "Weekly",
  "servers.serverForm.period.monthly": "Monthly",
  "servers.serverForm.resetsOn": "Resets on",
  "servers.serverForm.resetsDay": "Resets on day of month",
  "servers.serverForm.resetsDay.hint": "1 to 28",
  "servers.serverForm.priority": "Priority",
  "servers.serverForm.priority.hint": "Lower numbers are tried first",
  "servers.serverForm.cost": "Cost",
  "servers.serverForm.cost.placeholder": "No cost",
  "servers.serverForm.currency": "Currency",
  "servers.serverForm.costPer": "Cost is",
  "servers.serverForm.costPer.block": "Paid once for the quota",
  "servers.serverForm.costPer.month": "Paid every month",
  "servers.endpoints.primaryLabel": "Label of this address",
  "servers.endpoints.label": "Label",
  "servers.endpoints.label.hint":
    "For example US or EU. Shown next to the address in statistics",
  "servers.endpoints.row": "Alternative address {n}",
  "servers.endpoints.add": "Add an alternative address",
  "servers.endpoints.hint":
    "Another host name or port of the same account, for example the other region. Used when this one fails or does badly, within the same connection limit",
  "servers.endpoints.makePrimary": "Make primary",
  "servers.endpoints.makePrimary.aria": "Make primary: alternative address {n}",
  "servers.endpoints.moveUp": "Move alternative address {n} up",
  "servers.endpoints.moveDown": "Move alternative address {n} down",
  "servers.endpoints.remove": "Remove alternative address {n}",
  "servers.endpoints.mode": "How the addresses are used",
  "servers.endpoints.mode.failover": "Failover",
  "servers.endpoints.mode.failover.hint":
    "Every connection uses the first healthy address. When it fails or does clearly worse, connections move to the next, and back once the first has answered probes for a while",
  "servers.endpoints.mode.balance": "Load balance",
  "servers.endpoints.mode.balance.hint":
    "Connections are spread over the healthy addresses by what each delivers and how often it errs. An unhealthy address gets none until a probe succeeds",
  "servers.endpoints.tuning": "Let tuning reorder the addresses",
  "servers.endpoints.tuning.hint":
    "When an alternative has been steadily more stable than the first or has a clearly higher transfer speed, tuning moves it to the front and records why. You can undo it, which also keeps the order as it is",
  "servers.endpoints.spools": "The addresses hold different articles",
  "servers.endpoints.spools.hint":
    "Off for one provider's regions: an article one address says is missing is not asked of the others. Turn on when they are separate stores",
  "servers.endpoints.ceiling":
    "The connection limit and the account's shared limit count all addresses together, also while connections move between them",
  "servers.endpoints.state.down": "Down",
  "servers.endpoints.state.using": "In use",
  "servers.endpoints.state.balancing": "In rotation",
  "servers.endpoints.state.standby": "Standing by",
  "servers.endpoints.weight": "Share {pct}",
  "servers.endpoints.downSince":
    "Down since {since}: {error}. Next probe {next}, {ok} in a row succeeded",
  "servers.endpoints.fig.connections": "Connections",
  "servers.endpoints.fig.data": "Data",
  "servers.endpoints.fig.articles": "Articles",
  "servers.endpoints.fig.answers":
    "{ok} found, {missing} missing, {failed} failed",
  "servers.endpoints.fig.articles.title": "{pct} of the answers were missing",
  "servers.endpoints.fig.latency": "Latency p95",
  "servers.endpoints.stats.aria": "Addresses of {name}",
  "servers.endpoints.stats.failover": "Addresses, failover",
  "servers.endpoints.stats.balance": "Addresses, load balance",
  "servers.serverCard.endpoints.failover": "{n} addresses, failover",
  "servers.serverCard.endpoints.balance": "{n} addresses, balanced",
  "servers.form.error.endpointLabel": "The label is at most 32 characters",
  "servers.form.error.endpointTwice": "This address is listed twice",
  "servers.replies.col.endpoint": "Address",
  "servers.testAlert.endpoints.allOk": "All {n} addresses connect",
  "servers.testAlert.endpoints.failed": "{bad} of {n} addresses do not connect",
  "servers.testAlert.endpoints.row.ok":
    "connected in {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "no TLS",
  "servers.endpointTuner.title": "Address order of {name}",
  "servers.endpointTuner.sub":
    "Tuning moves an address to the front only after it has been steadily better than the first one over at least 15 minutes (three samples): fewer errors, more stable, or a clearly higher transfer speed. Each move lists its numbers",
  "servers.endpointTuner.none":
    "Tuning has not changed the order of the addresses",
  "servers.endpointTuner.locked":
    "The order is locked: tuning leaves it as it is",
  "servers.endpointTuner.table.aria": "Address order changes of {name}",
  "servers.endpointTuner.col.order": "New order",
  "servers.endpointTuner.figure":
    "{name}: {requests} requests, {errors} errors, {speed} per connection, down {downs} times",
  "servers.endpointTuner.undone": "Undone",
  "servers.endpointTuner.undo": "Undo",
  "servers.endpointTuner.undo.aria":
    "Undo the last reordering of the addresses of {name}",
  "servers.hours.title": "Provider hours of {name}",
  "servers.hours.sub":
    "gonzbd compares each weekday and hour with the server's other hours over the last 4 weeks. Weekdays and hours are in the schedule's time zone, {zone}",
  "servers.hours.server": "Server",
  "servers.hours.mode.label": "Provider hours of {name}",
  "servers.hours.mode.off": "Off",
  "servers.hours.mode.suggest": "Suggest only",
  "servers.hours.mode.apply": "Apply",
  "servers.hours.mode.hint.off":
    "Off: this server's hours are not looked at and nothing is changed",
  "servers.hours.mode.hint.suggest":
    "Suggest only: bad hours are shown here and nothing is changed",
  "servers.hours.mode.hint.apply":
    "Apply: in a bad hour this server drops in priority for new articles and the other servers are used first; each change is logged and can be undone",
  "servers.hours.hold": "Hold this server in bad hours",
  "servers.hours.hold.hint":
    "Instead of only lowering its priority. A held server is still asked for the articles no other server has, and is never held when no other server can take its place",
  "servers.hours.notEnough.title": "Not enough data yet",
  "servers.hours.notEnough.body":
    "{days} days of history so far. gonzbd needs about 3 weeks, and at least 6 weekdays and hours with 3 or more observations each, before it marks anything",
  "servers.hours.now.none": "{day} {hour} is not a bad hour for this server",
  "servers.hours.now.lowered":
    "{day} {hour} is a bad hour: this server is lowered in priority until it ends",
  "servers.hours.now.held":
    "{day} {hour} is a bad hour: this server is held until it ends",
  "servers.hours.now.wouldLower":
    "{day} {hour} is a bad hour. With Apply this server would be lowered in priority",
  "servers.hours.now.wouldHold":
    "{day} {hour} is a bad hour. With Apply this server would be held",
  "servers.hours.now.blocked":
    "{day} {hour} is a bad hour, but nothing is changed: no other server could take over at this hour",
  "servers.hours.grid.region": "Weekday by hour map of {name}",
  "servers.hours.grid.aria":
    "Provider hours of {name}, weekday by hour in {zone}. Arrow keys move, Enter selects an hour",
  "servers.hours.corner": "Weekday and hour",
  "servers.hours.legend.aria": "What the cells mean",
  "servers.hours.kind.none": "No data",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Slow",
  "servers.hours.kind.failing": "Failing",
  "servers.hours.kind.both": "Slow and failing",
  "servers.hours.glyph.slow": "S",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "SF",
  "servers.hours.cell.detail":
    "{speed} against a typical {typical}, {failed} of articles failed, observed {n} times",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none": "Select an hour in the map to see its numbers",
  "servers.hours.detail.title": "{day}, {from} to {to}",
  "servers.hours.detail.noData":
    "The server delivered too little in this hour, in the last 4 weeks, to say anything",
  "servers.hours.detail.speed": "Speed while transferring",
  "servers.hours.detail.fail": "Failed articles",
  "servers.hours.detail.obs": "Observed",
  "servers.hours.detail.vs": "{value} (typical {typical})",
  "servers.hours.detail.obsValue": "{n} times in 4 weeks",
  "servers.hours.detail.fine":
    "Not marked: this hour is close to the server's other hours",
  "servers.hours.rule.button": "Turn into a scheduler rule",
  "servers.hours.rule.aria":
    "Turn into a scheduler rule: {day}, {from} to {to} of {name}",
  "servers.hours.rule.hint":
    "Adds a rule that switches the server off on {day}, {from} to {to}",
  "servers.hours.rule.added":
    "Added the scheduler rule \u201c{name}\u201d. Edit or remove it under Settings, Schedule",
  "servers.hours.marked.title": "Hours marked as worse",
  "servers.hours.marked.none":
    "No weekday and hour is marked as clearly worse for this server",
  "servers.hours.marked.aria": "Hours marked as worse for {name}",
  "servers.hours.col.when": "Weekday and hour",
  "servers.hours.col.kind": "Kind",
  "servers.hours.col.change": "Change",
  "servers.hours.log.title": "Changes made by tuning",
  "servers.hours.log.none":
    "Tuning has not changed anything for this server's hours",
  "servers.hours.log.aria": "Provider-hours changes of {name}",
  "servers.hours.change.lower": "Lowered in priority",
  "servers.hours.change.hold": "Held",
  "servers.hours.change.restore": "Ended",
  "servers.hours.undone": "Undone",
  "servers.hours.undo": "Undo",
  "servers.hours.undo.aria":
    "Undo the provider-hours change of {name}; the server goes to suggest only",
} as const;
