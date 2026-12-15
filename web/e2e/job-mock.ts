// Fixtures of the job detail screen (GET /jobs/{id}/files, /articles, /servers,
// /explain, the "detail" block of GET /jobs/{id}), for the browser tests.

const GB = 1024 ** 3;

const settings = (id: string, over: Record<string, unknown> = {}) => ({
  output_dir: "movies",
  post_process: 3,
  has_password: true,
  source: { kind: "url", client: "radarr" },
  nzb_hash: "9f3c1d2e4b5a69788796a5b4c3d2e1f0a41e",
  incomplete_dir: `/downloads/incomplete/${id}`,
  output_path: "/downloads/complete/movies/Example.Show.S01E01.1080p.WEB-DL",
  space_needed_bytes: 76 * GB,
  retries: 0,
  direct_unpack: true,
  direct_unpack_override: null,
  notify_on_completion: true,
  ...over,
});

const progress = (id: string, over: Record<string, unknown> = {}) => ({
  id,
  name: `Example.Show.S01E0${id}.1080p.WEB-DL`,
  category: "movies",
  priority: 1,
  state: "downloading",
  bytes: 38 * GB,
  created_at: "2026-05-01T10:00:00Z",
  updated_at: "2026-05-01T10:12:00Z",
  position: 0,
  bytes_done: 27 * GB,
  bytes_total: 38 * GB,
  progress: 0.72,
  speed: 51 * 1024 ** 2,
  eta_seconds: 190,
  stage: "download",
  stage_progress: 0.72,
  files_total: 96,
  files_done: 62,
  needs_space_bytes: 0,
  ...over,
});

const FILE_STATES = [
  { status: "done", pct: 1 },
  { status: "missing", pct: 1, missing: 312 },
  { status: "downloading", pct: 0.88 },
  { status: "queued", pct: 0 },
];

/** 96 files: the PAR2 index, data volumes in various states, recovery volumes held back. */
function files(): unknown[] {
  const out: unknown[] = [
    {
      name: "sprite.fright.2160p.par2",
      size: 48 * 1024,
      bytes_done: 48 * 1024,
      segments: 1,
      segments_done: 1,
      missing_articles: 0,
      status: "done",
      is_par2: true,
      held_back: false,
    },
  ];
  for (let i = 0; i < 94; i++) {
    const st =
      FILE_STATES[i < 40 ? 0 : i === 41 ? 1 : i === 43 ? 2 : i < 60 ? 0 : 3]!;
    const segs = 560;
    out.push({
      name: `sprite.fright.2160p.r${String(i).padStart(2, "0")}`,
      size: 400 * 1024 ** 2,
      bytes_done: Math.round(400 * 1024 ** 2 * st.pct),
      segments: segs,
      segments_done: Math.round(segs * st.pct) - (st.missing ?? 0) / 100,
      missing_articles: st.missing ?? 0,
      status: st.status,
      is_par2: false,
      held_back: false,
    });
  }
  out.push({
    name: "sprite.fright.2160p.vol063+64.par2",
    size: 1.6 * GB,
    bytes_done: 0,
    segments: 2200,
    segments_done: 0,
    missing_articles: 0,
    status: "held_back",
    is_par2: true,
    held_back: true,
  });
  return out;
}

const cells = () =>
  Array.from({ length: 480 }, (_, i) => {
    const c = {
      done: 0,
      in_flight: 0,
      missing_recoverable: 0,
      missing: 0,
      pending: 0,
    };
    if (i < 340) c.done = 72;
    else if (i < 352) c.in_flight = 72;
    else c.pending = 72;
    if ([196, 197, 203, 211, 212, 213, 220, 228, 229, 240].includes(i)) {
      c.done = 60;
      c.missing_recoverable = 12;
    }
    if ([214, 230].includes(i)) {
      c.done = 60;
      c.missing = 12;
    }
    return c;
  });

const series = (base: number[], t0: number) =>
  base.map((mb, i) => ({ t: t0 + i * 60, bps: mb * 1024 ** 2 }));

const T0 = Date.parse("2026-05-01T10:02:00Z") / 1000;

const serversView = (id: string) => ({
  job_id: id,
  live: true,
  total_bytes: 27.5 * GB,
  cost: 0.02,
  currency: "USD",
  servers: [
    {
      id: "s1",
      name: "Alpha EU",
      bytes: 19.5 * GB,
      articles: 24000,
      missing: 300,
      share: 0.71,
      cost: null,
      series: series([20, 31, 36, 38, 35, 39, 37, 36, 38, 36], T0),
    },
    {
      id: "s2",
      name: "Bravo US",
      bytes: 7.2 * GB,
      articles: 8800,
      missing: 120,
      share: 0.26,
      cost: null,
      series: series([8, 10, 12, 14, 13, 13, 14, 13, 13, 14], T0),
    },
    {
      id: "s3",
      name: "Charlie block",
      bytes: 0.8 * GB,
      articles: 742,
      missing: 0,
      share: 0.03,
      cost: 0.02,
      currency: "USD",
      series: series([0, 0, 0, 0, 1, 3, 2, 1, 1, 1], T0),
    },
  ],
});

const explain = (id: string) => ({
  job_id: id,
  state: "downloading",
  speed: 51 * 1024 ** 2,
  share_of_bandwidth: 0.61,
  limit: "providers",
  title: "Why 51.0 MB/s",
  summary:
    "This job gets 61% of the bandwidth; 2 others share the rest. The limit is the providers: Alpha is at its 56 connections and Bravo answers in 142 ms. Decode and disk keep up, so nothing local is holding it back.",
  evidence: [],
});

const logs = (id: string) => ({
  job_id: id,
  output_path: "",
  stages: [
    {
      stage: "download",
      attempt: 1,
      started_at: "2026-05-01T10:02:14Z",
      finished_at: "2026-05-01T10:14:02Z",
      ok: true,
      exit_code: 0,
      log: "10:02:14 download  start servers=alpha,bravo,charlie conns=112\n10:04:02 download  checkpoint articles=9120/34944\n10:07:40 download  missing r41 seg 1022..1180 on alpha,bravo\n10:07:41 download  retry on charlie (fallback) n=158\n10:09:15 download  checkpoint articles=21880/34944",
    },
  ],
});

const transitions = [
  {
    from: "",
    to: "submitted",
    explanation: "via SABnzbd API",
    at: "2026-05-01T10:02:11Z",
  },
  {
    from: "submitted",
    to: "queued",
    explanation: "position 1, high priority",
    at: "2026-05-01T10:02:12Z",
  },
  {
    from: "queued",
    to: "downloading",
    explanation: "3 servers, 112 connections",
    at: "2026-05-01T10:02:14Z",
  },
];

export interface JobRoute {
  status: number;
  body: unknown;
}

/** Answers the job detail routes for jobs "1" (downloading) and "9" (failed); null for anything else. */
export function jobRoute(
  method: string,
  path: string,
  postData: string | null,
): JobRoute | null {
  const m = /^\/api\/v1\/jobs\/(1|9)(?:\/(.+))?$/.exec(path);
  if (!m) return null;
  const id = m[1]!;
  const sub = m[2] ?? "";
  const failed = id === "9";
  if (method === "GET" && sub === "") {
    if (failed) return null; // the base mock serves job 9
    return {
      status: 200,
      body: {
        job: progress(id),
        transitions,
        detail: { ...settings(id), progress: progress(id) },
      },
    };
  }
  if (method === "GET") {
    switch (sub) {
      case "stream":
        // GONZBD-205: what can be played now; a failed job has nothing.
        return {
          status: 200,
          body: {
            job_id: id,
            files: failed
              ? []
              : [
                  {
                    name: "sprite.fright.2160p.mkv",
                    size: 36 * GB,
                    ready_bytes: 26 * GB,
                    state: "downloading",
                    content_type: "video/x-matroska",
                    kind: "video",
                    playable: "maybe",
                    source: "download",
                  },
                  {
                    name: "sprite.fright.trailer.mp4",
                    size: 84 * 1024 ** 2,
                    ready_bytes: 84 * 1024 ** 2,
                    state: "ready",
                    content_type: "video/mp4",
                    kind: "video",
                    playable: "yes",
                    source: "unpacked",
                  },
                ],
          },
        };
      case "stream-link":
        return {
          status: 200,
          body: {
            name: "sprite.fright.2160p.mkv",
            url: "/api/v1/jobs/1/stream/file?name=x&exp=1&sig=s",
            absolute_url:
              "http://localhost/api/v1/jobs/1/stream/file?name=x&exp=1&sig=s",
            playlist_url: "/api/v1/jobs/1/stream-playlist?name=x",
            expires_at: "2026-05-01T16:00:00Z",
          },
        };
      case "files": {
        const all = files();
        return {
          status: 200,
          body: {
            job_id: id,
            live: !failed,
            total: all.length,
            offset: 0,
            limit: 500,
            files: all,
          },
        };
      }
      case "articles":
        return {
          status: 200,
          body: {
            job_id: id,
            live: !failed,
            total_articles: 34944,
            buckets: 480,
            per_bucket: 73,
            totals: cells().reduce(
              (a, c) => ({
                done: a.done + c.done,
                in_flight: a.in_flight + c.in_flight,
                missing_recoverable:
                  a.missing_recoverable + c.missing_recoverable,
                missing: a.missing + c.missing,
                pending: a.pending + c.pending,
              }),
              {
                done: 0,
                in_flight: 0,
                missing_recoverable: 0,
                missing: 0,
                pending: 0,
              },
            ),
            cells: cells(),
            recovery_blocks: 1240,
            worst_files: [
              { name: "sprite.fright.2160p.r41", missing: 312 },
              { name: "sprite.fright.2160p.r42", missing: 508 },
            ],
          },
        };
      case "servers":
        return { status: 200, body: serversView(id) };
      case "explain":
        return {
          status: 200,
          body: failed
            ? {
                job_id: id,
                state: "failed",
                speed: 0,
                share_of_bandwidth: null,
                limit: "finished",
                title: "Finished",
                summary:
                  "This job is failed; nothing is downloading. Too many articles are missing on your servers, so the files cannot be repaired.",
                evidence: [],
              }
            : explain(id),
        };
      case "password/reveal":
        return { status: 200, body: { job_id: id, password: "hunter2" } };
      case "logs":
        return failed ? null : { status: 200, body: logs(id) };
    }
  }
  if (method === "POST" && sub === "retry") {
    const mode = (JSON.parse(postData ?? "{}") as { mode?: string }).mode;
    if (mode === "postprocess")
      return {
        status: 409,
        body: {
          error: "nothing to post-process",
          detail: "the job's downloaded files are gone",
        },
      };
    return { status: 202, body: progress(id, { state: "queued" }) };
  }
  if (method === "POST" && sub === "healthcheck")
    return {
      status: 200,
      body: {
        job_id: id,
        sampled: 40,
        servers: [
          { id: "s1", name: "Alpha EU", sampled: 40, present: 39, missing: 1 },
          { id: "s2", name: "Bravo US", sampled: 40, present: 36, missing: 4 },
        ],
        predicted_completeness: 0.975,
        predicted_missing: 874,
        par2_blocks: 1240,
        par2_coverage: 1.42,
        verdict: "repairable",
        detail:
          "Some articles are missing everywhere, but the PAR2 blocks should cover them.",
      },
    };
  if (method === "PATCH" && sub === "")
    return { status: 200, body: progress(id) };
  return null;
}

export {
  settings as jobSettings,
  progress as jobProgress,
  transitions as jobTransitions,
};
