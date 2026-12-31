import {
  useEffect,
  useId,
  useMemo,
  useState,
  type SyntheticEvent,
} from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, Checkbox } from "../ds/index.ts";
import { formatSpeed, joinText } from "../format.ts";
import { t } from "../i18n/index.ts";
import { navigate } from "../router.ts";
import {
  DataTable,
  EmptyBlock,
  Panel,
  StatCard,
  StatStrip,
} from "../v2/index.ts";
import {
  SETTING_IDS,
  type AppliedItem,
  type ClientDef,
  type ClientPreview,
  type ClientResult,
  type ItemStatus,
  type PreviewItem,
} from "./clientImport.ts";
import { errorText } from "./helpers.ts";
import { importMessageText, type ImportMessage } from "./importMessage.ts";

const msg = (m: ImportMessage) => importMessageText(m);

function kindLabel(kind: string): string {
  switch (kind) {
    case "server":
      return t("settings.importPage.kind.server");
    case "category":
      return t("settings.importPage.kind.category");
    case "api_key":
      return t("settings.importPage.kind.apiKey");
    case "folder":
      return t("settings.importPage.kind.folder");
    case "setting":
      return t("import2.kind.setting");
    case "schedule":
      return t("import2.kind.schedule");
    default:
      return kind;
  }
}

/** The name of an item: a setting has a catalogue name, the rest is the user's own name. */
function itemName(it: Pick<PreviewItem, "kind" | "name">): string {
  if (
    it.kind === "setting" &&
    (SETTING_IDS as readonly string[]).includes(it.name)
  )
    // i18n: import2.setting.*
    return t(
      `import2.setting.${it.name.replaceAll(".", "_")}` as "import2.setting.speed_usenet",
    );
  return it.name;
}

/** The non-secret value of an item in one line (a password is never in it). */
function detailText(it: PreviewItem): string {
  const d = it.details ?? {};
  const s = (k: string) => (d[k] == null ? "" : String(d[k]));
  switch (it.kind) {
    case "server":
      return joinText(`${s("host")}:${s("port")}`, s("username"));
    case "category":
      return s("dir");
    case "api_key":
      return `${s("scope")} ${s("value")}`.trim();
    case "folder":
      return s("path");
    case "schedule":
      return `${(Array.isArray(d.days) ? d.days : []).join(", ")} ${s("from")}–${s("until")}`.trim();
    case "setting": {
      const id = s("id");
      const v = s("value");
      if (
        (id.startsWith("speed.") || id.startsWith("alt_speed.")) &&
        v !== "" &&
        !Number.isNaN(Number(v))
      )
        return Number(v) === 0 ? t("import2.noLimit") : formatSpeed(Number(v));
      return v;
    }
  }
  return "";
}

const STATUS_LABEL: Record<ItemStatus, () => string> = {
  supported: () => t("import2.status.supported"),
  changed: () => t("import2.status.changed"),
  unsupported: () => t("import2.status.unsupported"),
};

function StatusChip({ status }: { status: ItemStatus }) {
  const tone =
    status === "supported" ? "good" : status === "changed" ? "warn" : "outline";
  return <Badge tone={tone}>{STATUS_LABEL[status]()}</Badge>;
}

/** Step 1: the settings file or files of the other app. */
function Upload({
  client,
  onPreview,
}: {
  client: ClientDef;
  onPreview: (p: ClientPreview) => void;
}) {
  const id = useId();
  const [files, setFiles] = useState<File[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (files.length === 0) return setError(t("import2.chooseFiles"));
    setError("");
    setBusy(true);
    try {
      const body = new FormData();
      for (const f of files) body.append("file", f, f.name);
      const p = await api<ClientPreview>(
        `/api/v1/import/${client.id}/preview`,
        {
          method: "POST",
          body,
        },
      );
      onPreview({ ...p, items: p.items ?? [] });
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Panel
      title={t("import2.upload.title", { client: client.name })}
      // i18n: import2.file.*
      subtitle={t(`import2.file.${client.id}` as "import2.file.nzbget")}
    >
      <form
        className="gz2-import__drop"
        onSubmit={(e) => void submit(e)}
        aria-label={t("import2.upload.aria", { client: client.name })}
        noValidate
      >
        <label htmlFor={id}>
          {t("import2.fileLabel", { client: client.name })}
        </label>
        <input
          id={id}
          type="file"
          accept={client.accept}
          multiple={client.multiple}
          aria-invalid={!!error}
          aria-describedby={error ? `${id}-err` : undefined}
          onChange={(e) => setFiles([...(e.target.files ?? [])])}
        />
        <Button type="submit" size="sm" icon="eye" disabled={busy}>
          {busy
            ? t("settings.importPage.reading")
            : t("settings.importPage.preview")}
        </Button>
      </form>
      {error && (
        <p id={`${id}-err`} className="gz-set-err" role="alert">
          {error}
        </p>
      )}
      <p className="gz2-import__note">{t("import2.configOnly")}</p>
    </Panel>
  );
}

/** Step 2: the items of the file, each chosen or not; a changed one needs the replace choice. */
function Review({
  client,
  preview,
  onBack,
  onApplied,
}: {
  client: ClientDef;
  preview: ClientPreview;
  onBack: () => void;
  onApplied: (r: ClientResult) => void;
}) {
  const items = useMemo(() => preview.items ?? [], [preview]);
  const [keys, setKeys] = useState<Set<string>>(
    () =>
      new Set(
        items
          .filter((i) => i.selected && i.status !== "unsupported")
          .map((i) => i.key),
      ),
  );
  const [replace, setReplace] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const count = (s: ItemStatus) => items.filter((i) => i.status === s).length;
  const changed = items.filter((i) => i.status === "changed");

  function toggle(key: string, on: boolean) {
    setKeys((k) => {
      const n = new Set(k);
      if (on) n.add(key);
      else n.delete(key);
      return n;
    });
  }
  function setReplaceAll(on: boolean) {
    setReplace(on);
    setKeys((k) => {
      const n = new Set(k);
      for (const c of changed) {
        if (on) n.add(c.key);
        else n.delete(c.key);
      }
      return n;
    });
  }
  async function apply() {
    setBusy(true);
    setError("");
    try {
      onApplied(
        await api<ClientResult>(`/api/v1/import/${client.id}/apply`, {
          method: "POST",
          body: { token: preview.token, items: [...keys], replace },
        }),
      );
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      <StatStrip label={t("import2.counts")}>
        <StatCard
          label={t("import2.status.supported")}
          value={String(count("supported"))}
          tone="good"
        />
        <StatCard
          label={t("import2.status.changed")}
          value={String(count("changed"))}
          tone={count("changed") ? "warn" : undefined}
        />
        <StatCard
          label={t("import2.status.unsupported")}
          value={String(count("unsupported"))}
        />
      </StatStrip>
      {error && (
        <Alert tone="bad" title={t("settings.importPage.wrong")}>
          {error}
        </Alert>
      )}
      <Panel
        title={t("import2.review.title", { client: client.name })}
        subtitle={t("import2.review.sub")}
        flush
      >
        <DataTable
          label={t("import2.review.title", { client: client.name })}
          rows={items}
          rowKey={(i) => i.key}
          empty={<EmptyBlock icon="inbox" title={t("import2.none")} />}
          columns={[
            {
              id: "pick",
              header: t("import2.col.import"),
              width: "88px",
              cell: (i) => (
                <Checkbox
                  aria-label={t("import2.pick", { name: itemName(i) })}
                  disabled={i.status === "unsupported"}
                  checked={keys.has(i.key)}
                  onChange={(e) => toggle(i.key, e.target.checked)}
                />
              ),
            },
            {
              id: "kind",
              header: t("settings.importPage.col.item"),
              cell: (i) => kindLabel(i.kind),
              width: "130px",
            },
            { id: "name", header: t("common.name"), cell: (i) => itemName(i) },
            {
              id: "detail",
              header: t("import2.col.value"),
              cell: (i) => <span className="gz-mono">{detailText(i)}</span>,
              hideBelow: "md",
            },
            {
              id: "status",
              header: t("import2.col.status"),
              cell: (i) => <StatusChip status={i.status} />,
              width: "130px",
            },
            {
              id: "notes",
              header: t("import2.col.notes"),
              cell: (i) => (
                <span className="gz2-import__notes">
                  {[
                    ...(i.status === "changed" && i.conflict
                      ? [i.conflict]
                      : []),
                    ...(i.messages ?? []),
                  ]
                    .map(msg)
                    .join(" ")}
                </span>
              ),
            },
          ]}
        />
      </Panel>
      <div className="az-card gz-set-endbar">
        {changed.length > 0 ? (
          <Checkbox
            label={t("import2.replace", { count: changed.length })}
            checked={replace}
            onChange={(e) => setReplaceAll(e.target.checked)}
          />
        ) : (
          <span className="gz-set-note">{t("import2.rollbackNote")}</span>
        )}
        <span style={{ display: "flex", gap: 8 }}>
          <Button
            variant="ghost"
            size="sm"
            icon="arrow-left"
            disabled={busy}
            onClick={onBack}
          >
            {t("import2.chooseOther")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || keys.size === 0}
            onClick={() => void apply()}
          >
            {t("import2.apply", { count: keys.size })}
          </Button>
        </span>
      </div>
    </>
  );
}

const ACTION: Record<AppliedItem["action"], () => string> = {
  created: () => t("import2.action.created"),
  updated: () => t("import2.action.updated"),
  skipped: () => t("import2.action.skipped"),
};

/** Step 3: what was done, and the way back. */
function Done({
  result,
  busy,
  onRollback,
}: {
  result: ClientResult;
  busy: boolean;
  onRollback: () => void;
}) {
  const rows = result.items ?? [];
  return (
    <>
      <Alert tone="good" title={t("import2.done")}>
        {result.backup
          ? t("settings.importPage.backupMade", { name: result.backup })
          : ""}
        {t("settings.importPage.changeHost")}
      </Alert>
      <Panel title={t("settings.importPage.imported")} flush>
        <DataTable
          label={t("settings.importPage.imported")}
          rows={rows}
          rowKey={(r) => r.key}
          columns={[
            {
              id: "kind",
              header: t("settings.importPage.col.item"),
              cell: (r) => kindLabel(r.kind),
              width: "130px",
            },
            { id: "name", header: t("common.name"), cell: (r) => itemName(r) },
            {
              id: "action",
              header: t("settings.importPage.col.outcome"),
              cell: (r) => (
                <>
                  <Badge tone={r.action === "skipped" ? "outline" : "good"}>
                    {ACTION[r.action]()}
                  </Badge>{" "}
                  {r.message && <small>{msg(r.message)}</small>}
                </>
              ),
            },
          ]}
        />
      </Panel>
      {(result.warnings ?? []).map((w, i) => (
        <Alert key={i} tone="warn">
          {msg(w)}
        </Alert>
      ))}
      <div className="az-card gz-set-endbar">
        <span className="gz-set-note">{t("settings.importPage.undo")}</span>
        <span style={{ display: "flex", gap: 8 }}>
          {result.rollback_available && (
            <Button
              variant="secondary"
              size="sm"
              icon="rotate-ccw"
              disabled={busy}
              onClick={onRollback}
            >
              {t("settings.importPage.rollback")}
            </Button>
          )}
          <Button
            size="sm"
            icon="check"
            onClick={() => navigate("settings", "backup")}
          >
            {t("common.done")}
          </Button>
        </span>
      </div>
    </>
  );
}

type Step =
  | { kind: "upload" }
  | { kind: "review"; preview: ClientPreview }
  | { kind: "done"; result: ClientResult };

/** The import of one of the shared-flow clients: upload, review and choose, apply. */
export function ClientImport({
  client,
  leaveRef,
  onChanged,
  rollbackBusy,
  onRollback,
}: {
  client: ClientDef;
  /** The page calls this before it leaves, so a preview is dropped. */
  leaveRef: { current: () => void };
  onChanged: () => void;
  rollbackBusy: boolean;
  onRollback: (id: string) => void;
}) {
  const [step, setStep] = useState<Step>({ kind: "upload" });
  function drop(p: ClientPreview) {
    if (p.token)
      void api(`/api/v1/import/${client.id}/cancel`, {
        method: "POST",
        body: { token: p.token },
      }).catch(() => undefined);
  }
  useEffect(() => {
    leaveRef.current = () => {
      if (step.kind === "review") drop(step.preview);
    };
  });
  return (
    <>
      {step.kind === "upload" && (
        <Upload
          client={client}
          onPreview={(p) => setStep({ kind: "review", preview: p })}
        />
      )}
      {step.kind === "review" && (
        <Review
          client={client}
          preview={step.preview}
          onBack={() => {
            drop(step.preview);
            setStep({ kind: "upload" });
          }}
          onApplied={(result) => {
            setStep({ kind: "done", result });
            onChanged();
          }}
        />
      )}
      {step.kind === "done" && (
        <Done
          result={step.result}
          busy={rollbackBusy}
          onRollback={() => {
            onRollback(step.result.import_id);
            setStep({ kind: "upload" });
          }}
        />
      )}
    </>
  );
}
