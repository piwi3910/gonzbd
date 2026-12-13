import { useState } from "react";
import type { JobLogs, JobSettings, Transition } from "../api/types.ts";
import {
  Button,
  IconButton,
  Input,
  PropertyList,
  Switch,
  CodeBlock,
} from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { PRIORITY_LABEL } from "../queue/model.ts";
import { revealPassword } from "./api.ts";
import {
  clock,
  ppAfter,
  ppOn,
  timelineEntry,
  type PostSwitch,
} from "./model.ts";

const shortHash = (h: string) =>
  !h ? "—" : h.length > 20 ? `sha256:${h.slice(0, 4)}…${h.slice(-4)}` : h;

/** The fixed facts of the job: ids, paths, space. */
export function DetailsCard({
  id,
  category,
  priority,
  settings,
}: {
  id: string;
  category: string;
  priority: number;
  settings: JobSettings | undefined;
}) {
  const s = settings;
  const source = s
    ? `${s.source.client || "upload"} · ${s.source.kind === "url" ? "nzb url" : "nzb upload"}`
    : "—";
  return (
    <section className="az-card gz-panel" aria-labelledby="job-details">
      <div className="gz-panel__head">
        <h2 id="job-details" className="gz-panel__title">
          Details
        </h2>
      </div>
      <PropertyList
        items={[
          { label: "Job id", value: id, mono: true },
          { label: "Category", value: category || "—" },
          {
            label: "Priority",
            value: PRIORITY_LABEL[priority] ?? String(priority),
          },
          { label: "Source", value: source, mono: true },
          {
            label: "NZB hash",
            value: shortHash(s?.nzb_hash ?? ""),
            mono: true,
          },
          { label: "Incomplete", value: s?.incomplete_dir || "—", mono: true },
          { label: "Output", value: s?.output_path || "—", mono: true },
          {
            label: "Space needed",
            value: s
              ? `${formatBytes(s.space_needed_bytes)}${s.post_process >= 2 ? " incl. extraction" : ""}`
              : "—",
          },
          { label: "Retries", value: String(s?.retries ?? 0) },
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
      setErr(e instanceof Error ? e.message : "Could not reveal the password");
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
      setErr(e instanceof Error ? e.message : "Could not save the password");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="az-card gz-panel" aria-labelledby="job-password">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-password" className="gz-panel__title">
            Archive password
          </h2>
          <p className="gz-panel__sub">
            Masked here. Revealing it is written to the audit log
          </p>
        </div>
      </div>
      <Input
        mono
        type={shown ? "text" : "password"}
        aria-label="Archive password"
        autoComplete="off"
        disabled={!editable}
        placeholder={hasPassword ? "" : "No password"}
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
          {shown ? "Hide" : "Reveal"}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="check"
          disabled={busy || !editable || value === null}
          onClick={() => void save()}
        >
          Save
        </Button>
      </div>
    </section>
  );
}

/** The client of a job named in the words of the notify switch: "Radarr", or "clients" when unknown. */
export function clientLabel(client: string | undefined): string {
  const m = /sonarr|radarr|lidarr|readarr|whisparr/i.exec(client ?? "");
  return m ? m[0][0]!.toUpperCase() + m[0].slice(1).toLowerCase() : "clients";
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
          Post-processing
        </h2>
      </div>
      {row("repair", "Verify and repair")}
      {row("extract", "Extract archives")}
      {directUnpack !== undefined && (
        <Switch
          label="Direct unpack"
          hint="Extract finished volumes while the rest downloads"
          labelPosition="end"
          disabled={!editable || level < 2}
          checked={directUnpack && level >= 2}
          onChange={(e) => onDirectUnpack?.(e.target.checked)}
        />
      )}
      {row("delete", "Delete archives after extraction")}
      {notify !== undefined && (
        <Switch
          label={`Notify ${clientLabel(client)} on completion`}
          hint="Via its history poll; no push needed"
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
          Timeline
        </h2>
      </div>
      <div>
        {transitions.length === 0 && (
          <p className="gz-panel__sub">No transitions recorded.</p>
        )}
        {transitions.map((t, i) => {
          const e = timelineEntry(t);
          return (
            <div key={i} className="gz-job-tl">
              <span className="gz-mono gz-job-tl__time">{clock(t.at)}</span>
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
      code: "No stage has logged anything yet. Verify, repair and extract write here.",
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
          Stage log
        </h2>
        <IconButton
          icon={copied ? "check" : "copy"}
          label="Copy log"
          onClick={() => {
            void navigator.clipboard?.writeText(code).then(() => {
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
