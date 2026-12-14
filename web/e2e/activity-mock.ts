// Fixtures for the Activity screen, the bell and the notification channels
// (GONZBD-135): the entries and log lines of the design artboard, dated today.

interface Reply {
  body: unknown;
  status: number;
}

const today = (hms: string): string => {
  const [h, m, s] = hms.split(":").map(Number) as [number, number, number];
  const d = new Date();
  d.setHours(h, m, s, 0);
  return d.toISOString();
};

type Ev = {
  at: string;
  type: string;
  source: string;
  level: string;
  title: string;
  detail: string;
  read?: boolean;
};

const rows: Ev[] = [
  {
    at: "15:05:12",
    type: "storage.intake_paused",
    source: "storage",
    level: "warn",
    title: "Incomplete volume at 88%",
    detail: "/downloads/incomplete has 61 GB free; intake pauses at 92%.",
  },
  {
    at: "14:44:03",
    type: "job.failed",
    source: "job",
    level: "error",
    title: "Elephants.Dream.Restored.1080p failed",
    detail:
      "Verify: 1.7% short after repair. Sonarr reported Failed on its next poll.",
  },
  {
    at: "14:41:20",
    type: "job.repair",
    source: "job",
    level: "info",
    title: "Repair started on NASA.Earth.Observatory.Archive.2025",
    detail: "212 blocks needed, 1,240 available. Worker pid 4121, nice 15.",
    read: true,
  },
  {
    at: "14:22:09",
    type: "server.down",
    source: "server",
    level: "error",
    title: "Delta backup marked down",
    detail:
      "482 Authentication failed, 5 consecutive failures. Next retry 14:27.",
    read: true,
  },
  {
    at: "14:02:44",
    type: "audit.apikey.regenerate",
    source: "audit",
    level: "warn",
    title: "API key for Radarr regenerated",
    detail: "by Pascal from 10.0.4.21. The old key stopped working at once.",
    read: true,
  },
  {
    at: "13:58:00",
    type: "status.limit",
    source: "scheduler",
    level: "info",
    title: "Manual speed limit 100 MB/s",
    detail: "Set by Pascal from the top bar; holds until Evenings at 18:00.",
    read: true,
  },
  {
    at: "13:57:31",
    type: "job.completed",
    source: "job",
    level: "success",
    title: "Spring.Blender.Studio.4K completed after repair",
    detail:
      "Output /downloads/complete/movies/Spring.4K · 14.0 GB in 12 m 40 s.",
    read: true,
  },
  {
    at: "13:12:02",
    type: "auth.signin",
    source: "audit",
    level: "info",
    title: "Signed in",
    detail: "Pascal · Firefox on macOS · 10.0.4.21",
    read: true,
  },
  {
    at: "12:00:00",
    type: "settings.retention",
    source: "settings",
    level: "info",
    title: "History retention changed",
    detail: "365 days, 5000 jobs (0 keeps everything)",
    read: true,
  },
];

const events = rows.map((r, i) => ({
  id: rows.length - i,
  ...r,
  at: today(r.at),
  read: r.read ?? false,
}));

const counts = {
  all: 214,
  unread: 2,
  warn: 6,
  error: 3,
  audit: 18,
};

const logs = [
  [
    "15:05:12",
    "warn",
    "free space low",
    { vol: "/downloads/incomplete", free: "61G", pct: 88 },
  ],
  [
    "15:04:10",
    "info",
    "tuner decision",
    { server: "alpha", from: 56, to: 56, kind: "hold" },
  ],
  [
    "15:03:58",
    "info",
    "sab api",
    { mode: "queue", apikey: "[redacted]", ms: 5 },
  ],
  [
    "15:03:40",
    "info",
    "checkpoint",
    { job: "job_01JF8QK7W3H2", articles: 25160 },
  ],
  [
    "14:44:03",
    "error",
    "verify failed",
    { job: "job_01JF8PN2B9QX", short_blocks: 214 },
  ],
  [
    "14:22:09",
    "error",
    "server down",
    { server: "delta", code: 482, failures: 5 },
  ],
  ["14:02:44", "info", "apikey regenerated", { scope: "radarr", by: "pascal" }],
] as const;

const rank: Record<string, number> = { debug: 0, info: 1, warn: 2, error: 3 };

const logEntries = [...logs].reverse().map(([t, lvl, msg, attrs], i) => ({
  seq: i + 1,
  time: today(t),
  level: lvl.toUpperCase(),
  msg,
  line: JSON.stringify({
    time: today(t),
    level: lvl.toUpperCase(),
    msg,
    ...attrs,
  }),
}));

const T = (
  kind: string,
  label: string,
  group: string,
  builtin = false,
  fields: unknown[] = [],
) => ({
  kind,
  label,
  group,
  builtin: builtin || undefined,
  fields,
  docs: "https://example.com/docs",
});
const secretUrl = {
  name: "webhook_url",
  label: "Webhook URL",
  type: "url",
  required: true,
  secret: true,
  help: "The URL carries the token, so it is stored as a secret.",
};
const channelTypes = [
  T("discord", "Discord", "Chat", false, [secretUrl]),
  T("googlechat", "Google Chat", "Chat", false, [secretUrl]),
  T("matrix", "Matrix", "Chat"),
  T("mattermost", "Mattermost", "Chat", false, [secretUrl]),
  T("notifiarr", "Notifiarr", "Chat"),
  T("rocketchat", "Rocket.Chat", "Chat", false, [secretUrl]),
  T("signal", "Signal", "Chat"),
  T("slack", "Slack", "Chat", false, [secretUrl]),
  T("teams", "Microsoft Teams", "Chat", false, [secretUrl]),
  T("telegram", "Telegram", "Chat", false, [
    {
      name: "bot_token",
      label: "Bot token",
      type: "text",
      required: true,
      secret: true,
    },
    { name: "chat_id", label: "Chat ID", type: "text", required: true },
  ]),
  T("gotify", "Gotify", "Push"),
  T("join", "Join", "Push"),
  T("ntfy", "ntfy", "Push", true),
  T("prowl", "Prowl", "Push"),
  T("pushbullet", "Pushbullet", "Push"),
  T("pushcut", "Pushcut", "Push"),
  T("pushover", "Pushover", "Push"),
  T("pushsafer", "Pushsafer", "Push"),
  T("simplepush", "Simplepush", "Push"),
  T("email", "Email (SMTP)", "Email", true),
  T("mailgun", "Mailgun", "Email"),
  T("sendgrid", "SendGrid", "Email"),
  T("emby", "Emby library refresh", "Home and media"),
  T("homeassistant", "Home Assistant", "Home and media"),
  T("jellyfin", "Jellyfin library refresh", "Home and media"),
  T("kodi", "Kodi", "Home and media"),
  T("plex", "Plex library refresh", "Home and media"),
  T("apprise", "Apprise", "Other", true),
  T("webhook", "Webhook", "Other", true),
];

const channelList = () => ({
  types: channelTypes,
  events: [
    "job.added",
    "job.failed",
    "job.completed",
    "disk.low",
    "server.down",
    "quota.low",
    "queue.finished",
  ],
  channels: [
    {
      id: "c-ntfy",
      kind: "ntfy",
      name: "ntfy",
      enabled: true,
      events: ["job.failed", "disk.low", "server.down", "queue.finished"],
      config: { url: "https://ntfy.sh", topic: "gonzbd-pascal", token: "" },
      last: { at: today("14:44:00"), ok: true },
    },
    {
      id: "c-hook",
      kind: "webhook",
      name: "Webhook",
      enabled: true,
      events: ["job.failed", "job.completed"],
      config: { url: "https://hooks.lan/gonzbd", secret: "********" },
    },
    {
      id: "c-mail",
      kind: "email",
      name: "Email",
      enabled: false,
      events: ["job.failed"],
      config: {
        host: "mail.watteel.com",
        port: 587,
        security: "starttls",
        username: "pascal",
        password: "********",
        from: "gonzbd@watteel.com",
        to: "pascal@watteel.com",
      },
    },
  ],
});

const dl = (o: Record<string, unknown>) => ({
  event_id: 10,
  kind: "channel",
  attempt: 1,
  status: "ok",
  duration_ms: 140,
  http_method: "POST",
  response_code: 204,
  ...o,
});

/** The notification log of the Notifications pane (GONZBD-207). */
const notificationLog = () => ({
  events: [
    {
      id: 12,
      at: today("15:06:00"),
      type: "queue.finished",
      level: "success",
      subject: "Queue finished",
      deliveries: [],
    },
    {
      id: 11,
      at: today("15:05:12"),
      type: "disk.low",
      level: "warn",
      subject: "Intake paused: downloads is low on space",
      message: "/downloads/incomplete has 61 GB free",
      deliveries: [
        dl({
          id: 31,
          event_id: 11,
          at: today("15:05:12"),
          event: "disk.low",
          target_id: "c-ntfy",
          target_name: "ntfy",
          method: "ntfy",
          target: "ntfy.sh/gonzbd-pascal",
        }),
        dl({
          id: 32,
          event_id: 11,
          at: today("15:05:12"),
          event: "disk.low",
          kind: "push",
          target_id: "",
          target_name: "Web push",
          method: "push",
          status: "skipped",
          reason: "quiet hours",
        }),
      ],
    },
    {
      id: 10,
      at: today("14:44:03"),
      type: "job.failed",
      level: "error",
      subject: "Elephants.Dream.Restored.1080p",
      message: "Verify: 1.7% short, repair needs 96 blocks",
      deliveries: [
        dl({
          id: 21,
          at: today("14:44:03"),
          event: "job.failed",
          target_id: "c-ntfy",
          target_name: "ntfy",
          method: "ntfy",
          target: "ntfy.sh/gonzbd-pascal",
        }),
        dl({
          id: 22,
          at: today("14:44:03"),
          event: "job.failed",
          target_id: "c-hook",
          target_name: "Webhook",
          method: "webhook",
          target: "hooks.lan/gonzbd",
          signed: true,
          attempt: 1,
          status: "retrying",
          response_code: 502,
          error: "the endpoint answered 502 Bad Gateway",
        }),
        dl({
          id: 23,
          at: today("14:44:12"),
          event: "job.failed",
          target_id: "c-hook",
          target_name: "Webhook",
          method: "webhook",
          target: "hooks.lan/gonzbd",
          signed: true,
          attempt: 2,
          status: "failed",
          response_code: 502,
          error: "the endpoint answered 502 Bad Gateway",
        }),
      ],
    },
  ],
  event_keys: [
    "job.added",
    "job.failed",
    "job.completed",
    "disk.low",
    "server.down",
    "quota.low",
    "queue.finished",
    "update.available",
    "test",
  ],
  targets: [
    { kind: "channel", id: "c-ntfy", name: "ntfy", method: "ntfy" },
    { kind: "channel", id: "c-hook", name: "Webhook", method: "webhook" },
    { kind: "push", id: "", name: "Web push", method: "push" },
  ],
  retention: { days: 30, max_events: 5000 },
});

export function activityRoute(
  method: string,
  url: URL,
  postData: string | null,
): Reply | undefined {
  const path = url.pathname;
  if (method === "GET" && path === "/api/v1/activity") {
    const q = url.searchParams;
    let list = events;
    if (q.get("unread") === "1") list = list.filter((e) => !e.read);
    if (q.get("level")) list = list.filter((e) => e.level === q.get("level"));
    if (q.get("source"))
      list = list.filter((e) => e.source === q.get("source"));
    const limit = Number(q.get("limit") ?? 50);
    // The artboard ends with "Load earlier events"; a cursor leads to an empty page.
    if (q.get("cursor"))
      return { status: 200, body: { events: [], next_cursor: "", counts } };
    return {
      status: 200,
      body: {
        events: list.slice(0, limit),
        next_cursor: list.length ? "1" : "",
        counts,
      },
    };
  }
  if (method === "POST" && path === "/api/v1/activity/read")
    return { status: 200, body: { marked: 2, unread: 0 } };
  if (method === "GET" && path === "/api/v1/logs") {
    const min = rank[url.searchParams.get("level") ?? "info"] ?? 1;
    return {
      status: 200,
      body: {
        entries: logEntries.filter(
          (e) => (rank[e.level.toLowerCase()] ?? 1) >= min,
        ),
        level: { level: "info", base: "info" },
      },
    };
  }
  if (method === "POST" && path === "/api/v1/logs/subscribe")
    return { status: 200, body: { lease_seconds: 30 } };
  if (method === "PUT" && path === "/api/v1/logs/level") {
    const b = JSON.parse(postData ?? "{}") as {
      level?: string;
      until?: string;
    };
    return {
      status: 200,
      body: { level: b.level ?? "info", base: "info", until: b.until },
    };
  }
  if (path === "/api/v1/notifications/log" && method === "GET")
    return { status: 200, body: notificationLog() };
  if (path === "/api/v1/notifications/quota-alerts") {
    if (method === "PUT")
      return { status: 200, body: JSON.parse(postData ?? "{}") };
    return {
      status: 200,
      body: { enabled: true, thresholds: [75, 90, 100] },
    };
  }
  if (path === "/api/v1/notifications/log/retention")
    return { status: 200, body: { days: 30, max_events: 5000 } };
  if (
    method === "POST" &&
    /^\/api\/v1\/notifications\/log\/deliveries\/\d+\/resend$/.test(path)
  )
    return { status: 202, body: { ok: true } };
  if (path === "/api/v1/notifications/channels") {
    if (method === "GET") return { status: 200, body: channelList() };
    if (method === "PUT") {
      const b = JSON.parse(postData ?? "{}") as {
        channels: { id?: string }[];
      };
      return {
        status: 200,
        body: {
          ...channelList(),
          channels: b.channels.map((c, i) => ({ id: `c-${i}`, ...c })),
        },
      };
    }
  }
  if (
    method === "POST" &&
    /^\/api\/v1\/notifications\/channels\/[^/]+\/test$/.test(path)
  )
    return { status: 200, body: { ok: true, at: new Date().toISOString() } };
  return undefined;
}
