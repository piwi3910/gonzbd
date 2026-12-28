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

export type KindId = "torrent";

export interface KindJob {
  id: string;
  kind: string;
  name: string;
  /** The "detail" block over the common settings. */
  detail: Record<string, unknown>;
  /** Over the job itself. */
  job?: Record<string, unknown>;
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
    if (shared && ["files", "explain", "logs", "stream"].includes(sub)) {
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
