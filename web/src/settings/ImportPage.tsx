import { useEffect, useId, useRef, useState, type SyntheticEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import { Alert, Badge, Button, Stepper } from "../ds/index.ts";
import { formatDate, joinText } from "../format.ts";
import { t } from "../i18n/index.ts";
import { navigate } from "../router.ts";
import { useLocation } from "../router.ts";
import { FilterBar, PageHeader } from "../v2/index.ts";
import { ClientImport } from "./ClientImport.tsx";
import { CLIENTS, type ClientDef } from "./clientImport.ts";
import { Box } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  cleanPreview,
  type LastImport,
  type Preview,
  type Result,
} from "./import.ts";
import { ImportReview } from "./ImportReview.tsx";
import "./panes.css";
import "./import.css";

const steps = () => [
  t("settings.importPage.step.upload"),
  t("settings.importPage.step.review"),
  t("settings.importPage.step.mapPaths"),
  t("settings.importPage.step.apply"),
];

type Step =
  | { kind: "upload" }
  | { kind: "review"; preview: Preview }
  | { kind: "done"; result: Result };

function Upload({ onPreview }: { onPreview: (p: Preview) => void }) {
  const id = useId();
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (!file) {
      setError(t("settings.importPage.chooseFile"));
      return;
    }
    setError("");
    setBusy(true);
    try {
      const body = new FormData();
      body.append("file", file, file.name);
      onPreview(
        cleanPreview(
          await api<Preview>("/api/v1/import/sabnzbd/preview", {
            method: "POST",
            body,
          }),
        ),
      );
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Box
      pad
      title={t("settings.importPage.upload.title")}
      sub={t("settings.importPage.upload.sub")}
    >
      <form
        className="gz-set-file"
        onSubmit={(e) => void submit(e)}
        aria-label={t("settings.importPage.upload.aria")}
        noValidate
      >
        <label htmlFor={id} style={{ fontSize: 12 }}>
          {t("settings.importPage.upload.label")}
        </label>
        <input
          id={id}
          type="file"
          accept=".ini,text/plain"
          aria-invalid={!!error}
          aria-describedby={error ? `${id}-err` : undefined}
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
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
    </Box>
  );
}

function ResultView({
  result,
  busy,
  onRollback,
}: {
  result: Result;
  busy: boolean;
  onRollback: () => void;
}) {
  const rows = [
    ...result.servers.map((a) => ({
      kind: t("settings.importPage.kind.server"),
      ...a,
    })),
    ...result.categories.map((a) => ({
      kind: t("settings.importPage.kind.category"),
      ...a,
    })),
    ...result.api_keys.map((a) => ({
      kind: t("settings.importPage.kind.apiKey"),
      ...a,
    })),
    ...(result.feeds ?? []).map((a) => ({
      kind: t("settings.importPage.kind.rssFeed"),
      ...a,
    })),
    ...(result.sorters ?? []).map((a) => ({
      kind: t("settings.importPage.kind.sorter"),
      ...a,
    })),
    ...(result.folders ?? []).map((a) => ({
      kind: t("settings.importPage.kind.folder"),
      ...a,
    })),
    ...(result.bandwidth
      ? [
          {
            kind: t("settings.importPage.kind.speedLimit"),
            ...result.bandwidth,
          },
        ]
      : []),
  ];
  return (
    <>
      <Alert tone="good" title={t("settings.importPage.finished")}>
        {result.backup
          ? t("settings.importPage.backupMade", { name: result.backup })
          : ""}
        {t("settings.importPage.changeHost")}
      </Alert>
      <Box plain title={t("settings.importPage.imported")}>
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label={t("settings.importPage.imported")}
        >
          <table
            className="az-table gz-t gz-set-table"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.importPage.imported")}
            </caption>
            <thead>
              <tr>
                <th scope="col">{t("settings.importPage.col.item")}</th>
                <th scope="col">{t("common.name")}</th>
                <th scope="col">{t("settings.importPage.col.outcome")}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={`${r.kind}-${r.name}`}>
                  <td>{r.kind}</td>
                  <td>{r.name}</td>
                  <td>
                    <Badge tone={r.action === "skipped" ? "outline" : "good"}>
                      {r.action}
                    </Badge>
                    {r.reason && <small>{r.reason}</small>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Box>
      {result.server_checks.length > 0 && (
        <Box pad title={t("settings.importPage.checks.servers")}>
          {result.server_checks.map((c) => (
            <div className="gz-set-kv" key={c.name}>
              <span>
                {c.name} ({c.host}:{c.port})
              </span>
              <span className={c.ok || c.skipped ? "" : "gz-set-err"}>
                {joinText(
                  c.ok
                    ? t("settings.importPage.check.connected")
                    : c.skipped
                      ? t("settings.importPage.check.skipped")
                      : t("settings.importPage.check.failed"),
                  c.message,
                )}
              </span>
            </div>
          ))}
        </Box>
      )}
      {result.path_checks.length > 0 && (
        <Box pad title={t("settings.importPage.checks.folders")}>
          {result.path_checks.map((c) => (
            <div className="gz-set-kv" key={c.role}>
              <span className="gz-mono">{c.path}</span>
              <span className={c.ok || c.skipped ? "" : "gz-set-err"}>
                {joinText(
                  c.ok
                    ? t("settings.importPage.check.ok")
                    : c.skipped
                      ? t("settings.importPage.check.skipped")
                      : t("settings.importPage.check.problem"),
                  c.message,
                )}
              </span>
            </div>
          ))}
        </Box>
      )}
      {result.warnings.map((w) => (
        <Alert key={w} tone="warn">
          {w}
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

/** The SABnzbd import: upload, review and decide, map paths, apply. */
function SabImport({ leaveRef }: { leaveRef: { current: () => void } }) {
  const [step, setStep] = useState<Step>({ kind: "upload" });
  const [last, setLast] = useState<LastImport | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  async function loadLast() {
    try {
      const r = await api<{ last: LastImport | null }>(
        "/api/v1/import/sabnzbd",
      );
      setLast(r.last);
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
    }
  }
  useEffect(() => {
    void loadLast();
  }, []);

  async function rollback(id: string) {
    setBusy(true);
    setError("");
    try {
      await api("/api/v1/import/sabnzbd/rollback", {
        method: "POST",
        body: { id },
      });
      setStep({ kind: "upload" });
      await loadLast();
    } catch (e) {
      setError(
        t("settings.importPage.rollbackFailed", { error: errorText(e) }),
      );
    } finally {
      setBusy(false);
    }
  }

  function drop(p: Preview) {
    if (p.token)
      void api("/api/v1/import/sabnzbd/cancel", {
        method: "POST",
        body: { token: p.token },
      }).catch(() => undefined);
  }

  useEffect(() => {
    leaveRef.current = () => {
      if (step.kind === "review") drop(step.preview);
    };
  });
  const current = step.kind === "upload" ? 0 : step.kind === "review" ? 1 : 4;
  return (
    <>
      <div className="gz-set-body">
        <section
          className="az-card gz-set-box__pad"
          aria-label={t("settings.importPage.progress")}
        >
          <Stepper steps={steps()} current={current} />
        </section>
        {unavailable && (
          <Alert tone="warn" title={t("settings.importPage.unavailable.title")}>
            {t("settings.importPage.unavailable.body")}
          </Alert>
        )}
        {error && (
          <Alert tone="bad" title={t("settings.importPage.wrong")}>
            {error}
          </Alert>
        )}
        {step.kind === "upload" && (
          <>
            <Upload
              onPreview={(p) => setStep({ kind: "review", preview: p })}
            />
            {last && !last.rolled_back_at && (
              <Box
                pad
                title={t("settings.importPage.last.title")}
                sub={t("settings.importPage.last.sub", {
                  when: formatDate(last.applied_at),
                })}
              >
                {last.rollback_available ? (
                  <div>
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="rotate-ccw"
                      disabled={busy}
                      onClick={() => void rollback(last.id)}
                    >
                      {t("settings.importPage.rollback")}
                    </Button>
                  </div>
                ) : (
                  <p className="gz-set-note">
                    {t("settings.importPage.last.noRollback")}
                  </p>
                )}
              </Box>
            )}
          </>
        )}
        {step.kind === "review" && (
          <ImportReview
            preview={step.preview}
            onBack={() => {
              drop(step.preview);
              setStep({ kind: "upload" });
            }}
            onApplied={(result) => {
              setStep({ kind: "done", result });
              void loadLast();
            }}
          />
        )}
        {step.kind === "done" && (
          <ResultView
            result={step.result}
            busy={busy}
            onRollback={() => void rollback(step.result.import_id)}
          />
        )}
      </div>
    </>
  );
}

/** The import of the other clients: the shared flow, and the last import with its rollback. */
function OtherImport({
  client,
  leaveRef,
}: {
  client: ClientDef;
  leaveRef: { current: () => void };
}) {
  const [last, setLast] = useState<LastImport | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const path = `/api/v1/import/${client.id}`;
  async function loadLast() {
    try {
      setLast((await api<{ last: LastImport | null }>(path)).last);
    } catch {
      setLast(null);
    }
  }
  useEffect(() => {
    void loadLast();
    // the path changes with the client; the page remounts this component per client
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  async function rollback(id: string) {
    setBusy(true);
    setError("");
    try {
      await api(`${path}/rollback`, { method: "POST", body: { id } });
      await loadLast();
    } catch (e) {
      setError(
        t("settings.importPage.rollbackFailed", { error: errorText(e) }),
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="gz-set-body">
      <section
        className="az-card gz-set-box__pad"
        aria-label={t("settings.importPage.progress")}
      >
        <Stepper
          steps={[
            t("import2.step.upload", { client: client.name }),
            t("settings.importPage.step.review"),
            t("settings.importPage.step.apply"),
          ]}
          current={0}
        />
      </section>
      {error && (
        <Alert tone="bad" title={t("settings.importPage.wrong")}>
          {error}
        </Alert>
      )}
      <ClientImport
        client={client}
        leaveRef={leaveRef}
        onChanged={() => void loadLast()}
        rollbackBusy={busy}
        onRollback={(id) => void rollback(id)}
      />
      {last && !last.rolled_back_at && (
        <Box
          pad
          title={t("settings.importPage.last.title")}
          sub={t("settings.importPage.last.sub", {
            when: formatDate(last.applied_at),
          })}
        >
          {last.rollback_available ? (
            <div>
              <Button
                variant="secondary"
                size="sm"
                icon="rotate-ccw"
                disabled={busy}
                onClick={() => void rollback(last.id)}
              >
                {t("settings.importPage.rollback")}
              </Button>
            </div>
          ) : (
            <p className="gz-set-note">
              {t("settings.importPage.last.noRollback")}
            </p>
          )}
        </Box>
      )}
    </div>
  );
}

/** The import page of the v2 design: pick the app, upload its settings, review, apply, roll back. */
export function ImportPage() {
  const { param } = useLocation();
  // "#/import/nzbget" and "#/import?client=nzbget" (the links of Backup and import) both name a client.
  const wanted =
    param ||
    new URLSearchParams(window.location.hash.split("?")[1] ?? "").get(
      "client",
    ) ||
    "";
  const [id, setId] = useState(
    CLIENTS.some((c) => c.id === wanted) ? wanted : "sabnzbd",
  );
  const [registered, setRegistered] = useState<string[] | null>(null);
  const leaveRef = useRef<() => void>(() => undefined);
  useEffect(() => {
    api<{ clients: { id: string }[] | null }>("/api/v1/import/clients").then(
      (r) => setRegistered((r.clients ?? []).map((c) => c.id)),
      () => setRegistered(null),
    );
  }, []);
  // A server that did not answer (or an older one) shows all five; SABnzbd is always there.
  const shown = CLIENTS.filter(
    (c) => c.id === "sabnzbd" || !registered || registered.includes(c.id),
  );
  const client = shown.find((c) => c.id === id) ?? CLIENTS[0]!;
  return (
    <>
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: "#/overview" },
          { label: t("settings.panes.settings"), href: "#/settings" },
          { label: t("settings.panes.backup"), href: "#/settings/backup" },
          { label: t("settings.importPage.eyebrow") },
        ]}
        title={t("import2.title", { client: client.name })}
        sub={t("import2.sub")}
        actions={
          <Button
            variant="ghost"
            size="sm"
            icon="x"
            onClick={() => {
              leaveRef.current();
              navigate("settings", "backup");
            }}
          >
            {t("settings.importPage.cancel")}
          </Button>
        }
      />
      <div className="gz-set-body">
        <FilterBar
          label={t("import2.picker")}
          value={client.id}
          onChange={(v) => {
            leaveRef.current();
            setId(v);
          }}
          options={shown.map((c) => ({
            value: c.id,
            label: c.name,
            icon: c.icon,
          }))}
        />
      </div>
      {client.id === "sabnzbd" ? (
        <SabImport key="sabnzbd" leaveRef={leaveRef} />
      ) : (
        <OtherImport key={client.id} client={client} leaveRef={leaveRef} />
      )}
    </>
  );
}
