// Fixtures of the job detail screen per protocol (GONZBD-276, GONZBD-277): one job of each kind with
// the "detail" block its kind has, for job-kinds.e2e.ts. The routes of the files, the explanation, the
// stage log and the stream are those of the Usenet fixture (job-mock.ts) under another id.
import type { Page } from "@playwright/test";
import {
  jobProgress,
  jobRoute,
  jobSettings,
  jobTransitions,
} from "./job-mock.ts";

const GB = 1024 ** 3;

export type KindId = "torrent" | "http" | "remote" | "debrid";

export interface KindJob {
  id: string;
  kind: string;
  name: string;
  /** The "detail" block over the common settings. */
  detail: Record<string, unknown>;
  /** Over the job itself. */
  job?: Record<string, unknown>;
  /** The files list of the job. */
  files?: { name: string; size: number; done: number }[];
}

const torrentFiles = [
  {
    index: 0,
    path: "Sprite.Fright.2160p/Sprite.Fright.2160p.mkv",
    size: 36 * GB,
    selected: true,
    done: 26 * GB,
    priority: "normal",
  },
  {
    index: 1,
    path: "Sprite.Fright.2160p/Subs/English.srt",
    size: 90 * 1024,
    selected: true,
    done: 90 * 1024,
    priority: "high",
  },
  {
    index: 2,
    path: "Sprite.Fright.2160p/Sample/sample.mkv",
    size: 120 * 1024 ** 2,
    selected: false,
    done: 0,
    priority: "skip",
  },
];

export const KIND_JOBS: Record<KindId, KindJob> = {
  http: {
    id: "h1",
    kind: "http",
    name: "ubuntu-26.04-desktop-amd64.iso",
    files: [
      { name: "ubuntu-26.04-desktop-amd64.iso", size: 6 * GB, done: 4.3 * GB },
    ],
    detail: {
      http: {
        url: "https://REDACTED@releases.example.org/26.04/ubuntu-26.04-desktop-amd64.iso?token=REDACTED",
        host: "releases.example.org",
        filename: "ubuntu-26.04-desktop-amd64.iso",
        size: 6 * GB,
        resume: true,
        mirrors: [
          {
            host: "releases.example.org",
            url: "https://releases.example.org/26.04/ubuntu-26.04-desktop-amd64.iso",
            priority: 1,
            state: "active",
          },
          {
            host: "mirror.example.net",
            url: "https://mirror.example.net/ubuntu/26.04/ubuntu-26.04-desktop-amd64.iso",
            priority: 1,
            state: "active",
          },
          {
            host: "mirror.example.eu",
            url: "https://mirror.example.eu/ubuntu/26.04/ubuntu-26.04-desktop-amd64.iso",
            priority: 2,
            state: "standby",
          },
          {
            host: "old.example.org",
            url: "https://old.example.org/ubuntu.iso",
            priority: 2,
            state: "dropped",
            reason: "served a file that does not match its hashes",
          },
        ],
        checksum: {
          algorithm: "sha256",
          value:
            "9f3c1d2e4b5a69788796a5b4c3d2e1f0a41e0b7c8d9e6f5a4b3c2d1e0f9a8b7c",
          state: "pending",
        },
        live: { connections: 4, retries: 2 },
      },
    },
  },
  remote: {
    id: "r1",
    kind: "remote",
    name: "incoming-Show.S01E04",
    files: [
      { name: "Show.S01E04.mkv", size: 4 * GB, done: 4 * GB },
      { name: "Show.S01E04.srt", size: 90 * 1024, done: 90 * 1024 },
      { name: "Show.S01E04.nfo", size: 3 * 1024, done: 0 },
    ],
    detail: {
      remote: {
        source: "Seedbox",
        kind: "sftp",
        host: "seedbox.example.net",
        path: "incoming/Show.S01E04",
        delete_remote: true,
        files: 6,
        files_done: 2,
        bytes: 9 * GB,
        bytes_done: 3.5 * GB,
      },
    },
  },
  debrid: {
    id: "d1",
    kind: "debrid",
    name: "Some.Show.S01E01.2160p",
    files: [{ name: "Some.Show.S01E01.2160p.mkv", size: 14 * GB, done: 0 }],
    detail: {
      debrid: {
        service: "realdebrid",
        service_label: "Real-Debrid",
        account: "Main account",
        input: "magnet",
        status: "downloading",
        percent: 62,
        remote_deleted: false,
        files: [
          { name: "Some.Show.S01E01.2160p.mkv", size: 14 * GB, done: false },
          { name: "Some.Show.S01E01.2160p.nfo", size: 3 * 1024, done: false },
        ],
        files_done: 0,
      },
    },
  },
  torrent: {
    id: "t1",
    kind: "torrent",
    name: "Sprite.Fright.2160p.WEB-DL",
    detail: {
      torrent: {
        info_hash: "0123456789abcdef0123456789abcdef01234567",
        sequential: false,
        upload_limit: 0,
        max_peers: 0,
        files: torrentFiles,
        live: {
          peers: 38,
          seeds: 11,
          download_rate: 51 * 1024 ** 2,
          upload_rate: 3.5 * 1024 ** 2,
          downloaded_bytes: 27 * GB,
          uploaded_bytes: 13 * GB,
          ratio: 0.48,
          availability: 4.62,
          pieces: 4800,
          pieces_done: 3460,
          piece_map: Array.from({ length: 480 }, (_, i) =>
            i < 340 ? 100 : i < 352 ? 40 : i === 400 ? -1 : 0,
          ),
        },
      },
    },
  },
};

/** Serves the routes of one kind's job after mockApi, and returns the paths that were asked for. */
export async function routeKindJob(
  page: Page,
  which: KindId,
): Promise<string[]> {
  const spec = KIND_JOBS[which];
  const asked: string[] = [];
  await page.route(`**/api/v1/jobs/${spec.id}**`, async (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname;
    asked.push(path);
    const reply = (status: number, body: unknown) =>
      route.fulfill({
        status,
        contentType: "application/json",
        body: JSON.stringify(body),
      });
    const sub = path.slice(`/api/v1/jobs/${spec.id}`.length).replace(/^\//, "");
    if (route.request().method() === "GET" && sub === "") {
      const progress = {
        ...jobProgress(spec.id, { name: spec.name, ...(spec.job ?? {}) }),
        source_kind: spec.kind,
      };
      const { position: _p, ...job } = progress;
      void _p;
      return reply(200, {
        job: { ...job, source_kind: spec.kind },
        transitions: jobTransitions,
        detail: {
          ...jobSettings(spec.id),
          source: { kind: "url", client: "radarr" },
          ...spec.detail,
          progress,
        },
      });
    }
    if (sub === "torrent/trackers")
      return reply(200, {
        running: true,
        trackers: [
          {
            id: "a",
            url: "udp://tracker.example.org:6969/announce",
            tier: 0,
            status: "working",
            peers: 38,
            seeds: 11,
            leeches: 27,
          },
        ],
      });
    const shared = jobRoute(
      route.request().method(),
      `/api/v1/jobs/1${sub ? `/${sub}` : ""}`,
      null,
    );
    if (sub === "stream") return reply(200, { job_id: spec.id, files: [] });
    if (sub === "files") {
      const list = (spec.files ?? []).map((f) => ({
        name: f.name,
        size: f.size,
        bytes_done: f.done,
        segments: 1,
        segments_done: f.done >= f.size ? 1 : 0,
        missing_articles: 0,
        status: f.done >= f.size ? "done" : "downloading",
        is_par2: false,
        held_back: false,
      }));
      return reply(200, {
        job_id: spec.id,
        live: true,
        total: list.length,
        offset: 0,
        limit: 500,
        files: list,
      });
    }
    if (shared && ["explain", "logs"].includes(sub)) {
      const body = JSON.parse(
        JSON.stringify(shared.body).replaceAll(
          '"job_id":"1"',
          `"job_id":"${spec.id}"`,
        ),
      );
      return reply(shared.status, body);
    }
    return reply(404, { error: "not found" });
  });
  return asked;
}
