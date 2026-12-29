import { t } from "../i18n/index.ts";
import { useState } from "react";
import type {
  JobLogs,
  JobSettings,
  Protocol,
  Transition,
} from "../api/types.ts";
import {
  Button,
  DropdownMenu,
  IconButton,
  Input,
  PropertyList,
  Switch,
  CodeBlock,
  type MenuItem,
} from "../ds/index.ts";
import { formatBytes, formatSpeed } from "../format.ts";
import { PRIORITY_LABEL } from "../queue/model.ts";
import { revealPassword } from "./api.ts";
import {
  clock,
  ppAfter,
  ppOn,
  timelineEntry,
  type PostSwitch,
} from "./model.ts";
import { copyText } from "../clipboard";

const shortHash = (h: string) =>
  !h ? "—" : h.length > 20 ? `sha256:${h.slice(0, 4)}…${h.slice(-4)}` : h;

/** The fixed facts of the job: ids, paths, space. */
export function DetailsCard({
  id,
  category,
  priority,
  settings,
  speedLimit = 0,
  limitItems,
  kind = "nzb",
}: {
  id: string;
  category: string;
  priority: number;
  settings: JobSettings | undefined;
  /** The job's own speed limit in bytes per second; 0 is none. */
  speedLimit?: number;
  /** The menu that changes it; absent once the job cannot be edited. */
  limitItems?: MenuItem[];
  /** Where the job's data comes from; the facts shown are those of the kind. */
  kind?: Protocol;
}) {
  const s = settings;
  const sourceKey = (url: boolean) =>
    kind === "nzb"
      ? url
        ? "job.sidePanels.source.url"
        : "job.sidePanels.source.upload"
      : kind === "torrent"
        ? url
          ? "job.sidePanels.source.torrentUrl"
          : "job.sidePanels.source.torrentUpload"
        : "job.sidePanels.source.link";
  const source = s
    ? t(sourceKey(s.source.kind === "url"), {
        client: s.source.client || t("job.sidePanels.source.client"),
      })
    : "—";
  return (
    <section className="az-card gz-panel" aria-labelledby="job-details">
      <div className="gz-panel__head">
        <h2 id="job-details" className="gz-panel__title">
          {t("job.sidePanels.details")}
        </h2>
      </div>
      <PropertyList
        items={[
          { label: t("job.sidePanels.jobId"), value: id, mono: true },
          { label: t("queue.queue.bulk.category"), value: category || "—" },
          {
            label: t("queue.queueTable.priority"),
            value: PRIORITY_LABEL[priority] ?? String(priority),
          },
          {
            label: t("queue.jobLimit.heading"),
            value: limitItems ? (
              <DropdownMenu
                trigger={
                  <Button variant="secondary" size="sm" icon="gauge">
                    {speedLimit > 0
                      ? formatSpeed(speedLimit)
                      : t("queue.jobLimit.none")}
                  </Button>
                }
                items={limitItems}
              />
            ) : speedLimit > 0 ? (
              formatSpeed(speedLimit)
            ) : (
              t("queue.jobLimit.none")
            ),
          },
          { label: t("job.sidePanels.source"), value: source, mono: true },
          ...(kind === "nzb"
            ? [
                {
                  label: t("job.sidePanels.nzbHash"),
                  value: shortHash(s?.nzb_hash ?? ""),
                  mono: true,
                },
              ]
            : []),
          {
            label: t("job.sidePanels.incomplete"),
            value: s?.incomplete_dir || "—",
            mono: true,
          },
          {
            label: t("job.sidePanels.output"),
            value: s?.output_path || "—",
            mono: true,
          },
          {
            label: t("job.sidePanels.spaceNeeded"),
            value: s
              ? s.post_process >= 2
                ? t("job.sidePanels.spaceInclExtraction", {
                    size: formatBytes(s.space_needed_bytes),
                  })
                : formatBytes(s.space_needed_bytes)
              : "—",
          },
          {
            label: t("job.sidePanels.retries"),
            value: String(s?.retries ?? 0),
          },
        ]}
      />
    </section>
  );
}

/** The archive password: masked until revealed, which the server records. */
export function PasswordCard({
  jobId,
  hasPassword,
  editable,
  onSave,
}: {
  jobId: string;
  hasPassword: boolean;
  editable: boolean;
  onSave: (password: string) => Promise<void>;
}) {
  const [value, setValue] = useState<string | null>(null);
  const [shown, setShown] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");

  async function reveal() {
    if (shown) {
      setShown(false);
      return;
    }
    setBusy(true);
    setErr("");
    try {
      const r = await revealPassword(jobId);
      setValue((v) => v ?? r.password);
      setShown(true);
    } catch (e) {
      setErr(e instanceof Error ? e.message : t("job.sidePanels.revealFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function save() {
    if (value === null) return;
    setBusy(true);
    setErr("");
    try {
      await onSave(value);
      setValue(null);
      setShown(false);
    } catch (e) {
      setErr(e instanceof Error ? e.message : t("job.sidePanels.saveFailed"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="az-card gz-panel" aria-labelledby="job-password">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-password" className="gz-panel__title">
            {t("job.sidePanels.password")}
          </h2>
          <p className="gz-panel__sub">{t("job.sidePanels.password.hint")}</p>
        </div>
      </div>
      <Input
        mono
        type={shown ? "text" : "password"}
        aria-label={t("job.sidePanels.password")}
        autoComplete="off"
        disabled={!editable}
        placeholder={hasPassword ? "" : t("job.sidePanels.noPassword")}
        value={value ?? (hasPassword ? "••••••••••••" : "")}
        onFocus={() => value === null && !shown && setValue("")}
        onChange={(e) => setValue(e.target.value)}
        error={err || undefined}
      />
      <div className="gz-job-btnrow">
        <Button
          variant="secondary"
          size="sm"
          icon={shown ? "eye-off" : "eye"}
          disabled={busy || !hasPassword}
          onClick={() => void reveal()}
        >
          {shown ? t("job.sidePanels.hide") : t("job.sidePanels.reveal")}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="check"
          disabled={busy || !editable || value === null}
          onClick={() => void save()}
        >
          {t("common.save")}
        </Button>
      </div>
    </section>
  );
}

/** The client of a job named in the words of the notify switch: "the app that added it", or "clients" when unknown. */
export function clientLabel(client: string | undefined): string {
  const m = /sonarr|radarr|lidarr|readarr|whisparr/i.exec(client ?? "");
  return m ? t("job.sidePanels.clientApp") : t("job.sidePanels.clientGeneric");
}

/**
 * The post-processing steps this job runs; the three level switches set the
 * level, direct unpack and notify are the job's own flags (GONZBD-158).
 */
export function PostProcessCard({
  level,
  editable,
  onChange,
  directUnpack,
  onDirectUnpack,
  notify,
  onNotify,
  client,
  canNotify,
  kind = "nzb",
}: {
  level: number;
  editable: boolean;
  onChange: (level: number) => void;
  /** Effective direct unpack of the job; absent on an older server. */
  directUnpack?: boolean;
  onDirectUnpack?: (on: boolean) => void;
  /** Whether SABnzbd clients are told the job completed (they poll for it). */
  notify?: boolean;
  /** Notify stays editable after the job finished. */
  canNotify?: boolean;
  onNotify?: (on: boolean) => void;
  /** The SABnzbd-API client that added the job, when known. */
  client?: string;
  /** Where the job's data comes from: repair and direct unpack are Usenet's. */
  kind?: Protocol;
}) {
  const row = (sw: PostSwitch, label: string) => (
    <Switch
      label={label}
      labelPosition="end"
      disabled={!editable}
      checked={ppOn(level, sw)}
      onChange={(e) => onChange(ppAfter(sw, e.target.checked))}
    />
  );
  return (
    <section className="az-card gz-panel" aria-labelledby="job-pp">
      <div className="gz-panel__head">
        <h2 id="job-pp" className="gz-panel__title">
          {t("queue.queue.tab.postprocessing")}
        </h2>
      </div>
      {kind === "nzb" && row("repair", t("job.sidePanels.verifyRepair"))}
      {row("extract", t("job.sidePanels.extractArchives"))}
      {kind === "nzb" && directUnpack !== undefined && (
        <Switch
          label={t("job.sidePanels.directUnpack")}
          hint={t("job.sidePanels.directUnpack.hint")}
          labelPosition="end"
          disabled={!editable || level < 2}
          checked={directUnpack && level >= 2}
          onChange={(e) => onDirectUnpack?.(e.target.checked)}
        />
      )}
      {row("delete", t("job.sidePanels.deleteArchives"))}
      {notify !== undefined && (
        <Switch
          label={t("job.sidePanels.notify", { who: clientLabel(client) })}
          hint={t("job.sidePanels.notify.hint")}
          labelPosition="end"
          disabled={!canNotify}
          checked={notify}
          onChange={(e) => onNotify?.(e.target.checked)}
        />
      )}
    </section>
  );
}

/** The state changes of the job, oldest first. */
export function TimelineCard({ transitions }: { transitions: Transition[] }) {
  return (
    <section className="az-card gz-panel" aria-labelledby="job-timeline">
      <div className="gz-panel__head">
        <h2 id="job-timeline" className="gz-panel__title">
          {t("job.sidePanels.timeline")}
        </h2>
      </div>
      <div>
        {transitions.length === 0 && (
          <p className="gz-panel__sub">{t("job.sidePanels.noTransitions")}</p>
        )}
        {transitions.map((tr, i) => {
          const e = timelineEntry(tr);
          return (
            <div key={i} className="gz-job-tl">
              <span className="gz-mono gz-job-tl__time">{clock(tr.at)}</span>
              <span>
                <b>{e.title}</b>
                {e.sub && (
                  <>
                    <br />
                    <span className="gz-job-tl__sub">{e.sub}</span>
                  </>
                )}
              </span>
            </div>
          );
        })}
      </div>
    </section>
  );
}

/** What the post-processing stages logged, the end of it. */
export function logText(logs: JobLogs | null): { title: string; code: string } {
  const stages = logs?.stages ?? [];
  if (stages.length === 0)
    return {
      title: "stage.log",
      code: t("job.sidePanels.noLog"),
    };
  const code = stages
    .map((s) => {
      const head = `# ${s.stage} attempt ${s.attempt}${s.ok ? "" : s.finished_at ? " (failed)" : " (running)"}`;
      return [head, s.log.trimEnd(), s.error ? `error: ${s.error}` : ""]
        .filter(Boolean)
        .join("\n");
    })
    .join("\n\n");
  return { title: `${stages[stages.length - 1]!.stage}.log`, code };
}

export function StageLogCard({ logs }: { logs: JobLogs | null }) {
  const { title, code } = logText(logs);
  const [copied, setCopied] = useState(false);
  return (
    <section className="az-card gz-panel" aria-labelledby="job-log">
      <div className="gz-panel__head">
        <h2 id="job-log" className="gz-panel__title">
          {t("job.sidePanels.stageLog")}
        </h2>
        <IconButton
          icon={copied ? "check" : "copy"}
          label={t("job.sidePanels.copyLog")}
          onClick={() => {
            void copyText(code).then(() => {
              setCopied(true);
              setTimeout(() => setCopied(false), 1500);
            });
          }}
        />
      </div>
      <CodeBlock title={title} code={code} maxHeight={220} />
    </section>
  );
}
