import { useEffect, useId, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry, TestResult } from "../api/types.ts";
import {
  Alert,
  Badge,
  Button,
  Callout,
  Icon,
  Input,
  ProductLogo,
  Stepper,
  Switch,
} from "../ds/index.ts";
import logo from "../ds/assets/gonzbd-logo.png";
import { formatBytes, joinText } from "../format.ts";
import { t } from "../i18n/index.ts";
import { navigate } from "../router.ts";
import {
  emptyValues,
  toRequest,
  validate,
  type FieldErrors,
  type FormValues,
} from "../servers/form.ts";
import { TestAlert } from "../servers/TestAlert.tsx";
import {
  checkBadge,
  checkHint,
  checkPath,
  type StorageCheck,
  type StorageDir,
} from "../settings/StorageSection.tsx";
import {
  PILLS,
  putSetupState,
  resumeIndex,
  useSetupState,
  type SetupState,
  type SetupStepId,
} from "./useSetup.ts";
import "./setup.css";
import { PathInput } from "../ui/PathInput.tsx";

const errorText = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

interface StepProps {
  state: SetupState;
  reload: () => Promise<SetupState | null>;
  /** Moves on to the next pill, or back to the one before. */
  next: () => void;
  back: () => void;
  username: string;
}

const done = (s: SetupState, id: SetupStepId) =>
  s.steps.find((x) => x.id === id)?.done ?? false;

/** Step 2: the first Usenet server, tested before it is saved. */
function ServerStep({ state, reload, next, back }: StepProps) {
  const uid = useId();
  const [v, setV] = useState<FormValues>({ ...emptyValues, maxConns: "20" });
  const [errors, setErrors] = useState<FieldErrors>({});
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<TestResult>();
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  const set = (p: Partial<FormValues>) => setV((x) => ({ ...x, ...p }));
  const added = done(state, "server") || saved;
  // A server that was there before the wizard opened is only mentioned; one
  // added here keeps its form and the test result on screen.
  const [before] = useState(() => done(state, "server"));

  async function submit() {
    if (added) return next();
    const e = validate(v);
    setErrors(e);
    if (Object.keys(e).length > 0) return;
    setBusy(true);
    setError("");
    setResult(undefined);
    try {
      const body: ServerEntry = toRequest({
        ...v,
        name: v.name.trim() || v.host.trim(),
      });
      const r = await api<TestResult>("/api/v1/servers/test", {
        method: "POST",
        body,
      });
      setResult(r);
      if (r.ok) {
        await api("/api/v1/servers", { method: "POST", body });
        setSaved(true);
        await reload();
      }
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {!before && (
        <>
          <Callout kind="tip" title={t("setup.server.import.title")}>
            {t("setup.server.import.body")}
          </Callout>
          <div className="gz-setup__row">
            <Button
              variant="secondary"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              {t("setup.server.import.upload")}
            </Button>
          </div>
          <div className="gz-setup__grid gz-setup__grid--host">
            <Input
              label={t("setup.server.host")}
              mono
              value={v.host}
              placeholder="news.example.com"
              error={errors.host}
              autoComplete="off"
              readOnly={added}
              onChange={(e) => set({ host: e.target.value })}
            />
            <Input
              label={t("setup.server.port")}
              mono
              value={v.port}
              error={errors.port}
              inputMode="numeric"
              onChange={(e) => set({ port: e.target.value })}
            />
          </div>
          <div className="gz-setup__grid">
            <Input
              label={t("setup.server.username")}
              value={v.username}
              autoComplete="off"
              onChange={(e) => set({ username: e.target.value })}
            />
            <Input
              label={t("setup.server.password")}
              type="password"
              value={v.password}
              autoComplete="new-password"
              onChange={(e) =>
                set({ password: e.target.value, passwordTouched: true })
              }
            />
          </div>
          <div className="gz-setup__grid">
            <Input
              label={t("setup.server.maxConns")}
              mono
              value={v.maxConns}
              error={errors.max_conns}
              inputMode="numeric"
              hint={t("setup.server.maxConns.hint")}
              onChange={(e) => set({ maxConns: e.target.value })}
            />
            <Switch
              label={t("setup.server.tls")}
              hint={t("setup.server.tls.hint")}
              checked={v.tls}
              onChange={(e) =>
                set({
                  tls: e.target.checked,
                  port: e.target.checked
                    ? v.port === "119"
                      ? "563"
                      : v.port
                    : v.port === "563"
                      ? "119"
                      : v.port,
                })
              }
            />
          </div>
        </>
      )}
      {added && !result && (
        <Alert tone="good" title={t("setup.server.added")}>
          {state.steps.find((s) => s.id === "server")?.detail ||
            t("setup.server.addedHint")}
        </Alert>
      )}
      <TestAlert result={result} error={error} pending={busy} />
      <Footer
        id={uid}
        primary={
          added
            ? t("setup.continue")
            : busy
              ? t("setup.server.testing")
              : t("setup.server.testContinue")
        }
        busy={busy}
        onPrimary={() => void submit()}
        skip="server"
        state={state}
        reload={reload}
        next={next}
        back={back}
      />
    </>
  );
}

/** Step 3: the two download folders, checked, and the categories. */
function StorageStep({ state, reload, next, back }: StepProps) {
  const [dirs, setDirs] = useState<StorageDir[] | null>(null);
  const [checks, setChecks] = useState<Record<string, StorageCheck>>({});
  const [error, setError] = useState("");
  const [cats, setCats] = useState<{ name: string; dir: string }[]>([]);
  const [name, setName] = useState("");
  const [dir, setDir] = useState("");
  const [catError, setCatError] = useState("");

  async function run(list: StorageDir[]) {
    for (const d of list.filter(
      (x) => x.role === "incomplete" || x.role === "complete",
    )) {
      try {
        const c = await checkPath(d.path);
        setChecks((m) => ({ ...m, [d.role]: c }));
      } catch (e) {
        setError(errorText(e));
      }
    }
    await reload();
  }
  async function loadCats() {
    try {
      const r = await api<{ categories: { name: string; dir: string }[] }>(
        "/api/v1/categories",
      );
      setCats((r.categories ?? []).filter((c) => c.name !== "*"));
    } catch {
      setCats([]);
    }
  }
  useEffect(() => {
    let on = true;
    api<{ dirs: StorageDir[] }>("/api/v1/storage").then(
      (r) => {
        if (!on) return;
        setDirs(r.dirs);
        void run(r.dirs);
      },
      (e: unknown) => on && setError(errorText(e)),
    );
    void loadCats();
    return () => {
      on = false;
    };
    // run once when the step opens
  }, []);

  async function addCategory() {
    const n = name.trim();
    if (!n) return setCatError(t("setup.storage.categoryNameRequired"));
    setCatError("");
    try {
      await api(`/api/v1/categories/${encodeURIComponent(n)}`, {
        method: "PUT",
        body: { dir: dir.trim() || n },
      });
      setName("");
      setDir("");
      await loadCats();
      await reload();
    } catch (e) {
      setCatError(errorText(e));
    }
  }

  const label: Record<string, string> = {
    incomplete: t("setup.storage.incomplete"),
    complete: t("setup.storage.complete"),
  };
  return (
    <>
      <p className="gz-setup__lead">{t("setup.storage.lead")}</p>
      {error && (
        <Alert tone="bad" title={t("setup.storage.checkFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-setup__list">
        {(dirs ?? [])
          .filter((d) => d.role === "incomplete" || d.role === "complete")
          .map((d) => {
            const c = checks[d.role];
            const b = checkBadge(c);
            return (
              <div key={d.role} className="gz-setup__item">
                <div>
                  <b>{label[d.role]}</b>
                  <div className="gz-mono gz-setup__path">{d.path}</div>
                  {c && (
                    <div className="gz-setup__hint">
                      {checkHint(
                        c,
                        d.role === "incomplete" ? "complete" : "incomplete",
                      )}
                    </div>
                  )}
                </div>
                <Badge tone={b.tone} icon={b.icon}>
                  {b.label}
                </Badge>
              </div>
            );
          })}
      </div>
      <h3 className="gz-setup__sub">{t("setup.storage.categories")}</h3>
      <p className="gz-setup__lead">{t("setup.storage.categoriesLead")}</p>
      <div className="gz-setup__list">
        {cats.length === 0 && (
          <p className="gz-setup__hint">{t("setup.storage.noCategory")}</p>
        )}
        {cats.map((c) => (
          <div key={c.name} className="gz-setup__item">
            <b>{c.name}</b>
            <span className="gz-mono gz-setup__path">{c.dir}</span>
          </div>
        ))}
      </div>
      <div className="gz-setup__grid gz-setup__grid--add">
        <Input
          label={t("setup.storage.category")}
          value={name}
          placeholder={t("setup.storage.category.placeholder")}
          error={catError}
          onChange={(e) => setName(e.target.value)}
        />
        <PathInput
          label={t("setup.storage.folder")}
          mono
          value={dir}
          placeholder={name || t("setup.storage.category.placeholder")}
          onChange={(e) => setDir(e.target.value)}
        />
        <Button
          variant="secondary"
          icon="plus"
          onClick={() => void addCategory()}
        >
          {t("common.add")}
        </Button>
      </div>
      <Footer
        primary={t("setup.continue")}
        onPrimary={next}
        skip="storage"
        skipAlso="categories"
        state={state}
        reload={reload}
        next={next}
        back={back}
      />
    </>
  );
}

/** Step 4: connect an app to the API; the step is done when one calls. */
function AppsStep({ state, reload, next, back }: StepProps) {
  const connected = done(state, "apps");
  const origin = window.location.origin;
  return (
    <>
      <p className="gz-setup__lead">{t("setup.apps.lead")}</p>
      <div className="gz-setup__list">
        <div className="gz-setup__item">
          <span>{t("setup.apps.hostPort")}</span>
          <span className="gz-mono">{origin}</span>
        </div>
        <div className="gz-setup__item">
          <span>{t("setup.apps.apiKey")}</span>
          <a href="#/settings/integrations">{t("setup.apps.showKey")}</a>
        </div>
      </div>
      {connected ? (
        <Alert tone="good" title={t("setup.apps.connected")}>
          {t("setup.apps.connectedBody", {
            client: state.steps.find((s) => s.id === "apps")?.detail ?? "",
          })}
        </Alert>
      ) : (
        <p role="status" className="gz-setup__hint">
          <Icon name="loader" size={13} /> {t("setup.apps.waiting")}
        </p>
      )}
      <Footer
        primary={t("setup.continue")}
        onPrimary={next}
        skip="apps"
        state={state}
        reload={reload}
        next={next}
        back={back}
      />
    </>
  );
}

function DoneStep({ state, username }: StepProps) {
  const [busy, setBusy] = useState(false);
  async function finish() {
    setBusy(true);
    try {
      await putSetupState({ dismissed: true });
    } finally {
      navigate("dashboard");
    }
  }
  return (
    <>
      <p className="gz-setup__lead">
        {username
          ? t("setup.done.readyNamed", { username })
          : t("setup.done.ready")}
      </p>
      <div className="gz-setup__list">
        {state.steps.map((s) => (
          <div key={s.id} className="gz-setup__item">
            <span>{s.label}</span>
            <Badge
              tone={s.done ? "good" : "outline"}
              icon={s.done ? "check" : undefined}
            >
              {s.done
                ? t("setup.done.stepDone")
                : s.skipped
                  ? t("setup.done.stepSkipped")
                  : t("setup.done.stepNotDone")}
            </Badge>
          </div>
        ))}
      </div>
      <div className="gz-setup__foot">
        <span />
        <Button
          icon="arrow-right"
          disabled={busy}
          onClick={() => void finish()}
        >
          {t("setup.done.open")}
        </Button>
      </div>
    </>
  );
}

function AccountStep({ state, next, username }: StepProps) {
  return (
    <>
      <Alert tone="good" title={t("setup.account.exists")}>
        {joinText(
          username && t("setup.account.signedInAs", { username }),
          t("setup.account.body"),
        )}
      </Alert>
      <div className="gz-setup__foot">
        <span />
        <Button icon="arrow-right" onClick={next}>
          {t("setup.continue")}
        </Button>
      </div>
      {state.dismissed && null}
    </>
  );
}

/** Back, Skip for now and Continue. */
function Footer({
  id,
  primary,
  onPrimary,
  busy,
  skip,
  skipAlso,
  state,
  reload,
  next,
  back,
}: {
  id?: string;
  primary: string;
  onPrimary: () => void;
  busy?: boolean;
  skip: SetupStepId;
  skipAlso?: SetupStepId;
  state: SetupState;
  reload: () => Promise<SetupState | null>;
  next: () => void;
  back: () => void;
}) {
  async function skipStep() {
    const ids = new Set<SetupStepId>(
      state.steps.filter((s) => s.skipped).map((s) => s.id),
    );
    ids.add(skip);
    if (skipAlso) ids.add(skipAlso);
    await putSetupState({ skipped: [...ids] });
    await reload();
    next();
  }
  return (
    <div className="gz-setup__foot" id={id}>
      <Button variant="ghost" icon="arrow-left" onClick={back}>
        {t("common.back")}
      </Button>
      <span className="gz-setup__btns">
        <Button
          variant="secondary"
          disabled={busy}
          onClick={() => void skipStep()}
        >
          {t("setup.skipForNow")}
        </Button>
        <Button icon="arrow-right" disabled={busy} onClick={onPrimary}>
          {primary}
        </Button>
      </span>
    </div>
  );
}

const TITLES = [
  "setup.title.account",
  "setup.title.server",
  "setup.title.storage",
  "setup.title.apps",
  "setup.title.done",
] as const;

/** The first-run wizard of the Setup artboard. It resumes at the first step not done. */
export function Setup({ username = "" }: { username?: string }) {
  const { state, error, reload } = useSetupState(0);
  const [index, setIndex] = useState<number | null>(null);
  const [info, setInfo] = useState("");
  useEffect(() => {
    if (state && index === null) setIndex(resumeIndex(state));
  }, [state, index]);
  // While the Apps step is open, ask every few seconds whether a client called.
  const apps = index === 3;
  useEffect(() => {
    if (!apps) return;
    const timer = setInterval(() => void reload(), 3000);
    return () => clearInterval(timer);
  }, [apps, reload]);
  useEffect(() => {
    api<{ dirs: StorageDir[] }>("/api/v1/storage").then(
      (r) => {
        const st = r.dirs.find((d) => d.role === "state");
        setInfo(
          st
            ? `${st.path}${st.free_bytes != null ? ` · ${t("setup.main.free", { size: formatBytes(st.free_bytes) })}` : ""}`
            : "",
        );
      },
      () => undefined,
    );
  }, []);

  const at = index ?? 0;
  const back = () => setIndex((i) => Math.max(0, (i ?? 0) - 1));
  const next = () => setIndex((i) => Math.min(PILLS.length - 1, (i ?? 0) + 1));

  async function dismiss() {
    try {
      await putSetupState({ dismissed: true });
    } finally {
      navigate("dashboard");
    }
  }

  const props = state ? { state, reload, next, back, username } : null;
  const body = [AccountStep, ServerStep, StorageStep, AppsStep, DoneStep][at]!;
  const Body = body;
  return (
    <div className="gz-setup">
      <aside className="gz-setup__side">
        <ProductLogo
          name="gonzbd"
          pillar="operate"
          layout="horizontal"
          emblem={logo}
          size={44}
        />
        <div className="gz-setup__intro">
          <span className="az-eyebrow gz-setup__eyebrow">
            {t("setup.main.firstRun")}
          </span>
          <h1>{t("setup.main.heading")}</h1>
          <p>{t("setup.main.intro")}</p>
        </div>
        <Stepper steps={PILLS.map((p) => t(p.label))} current={at} />
        <div className="gz-setup__about">
          {info && (
            <span>
              {t("setup.main.stateFolder")}{" "}
              <span className="gz-mono">{info}</span>
            </span>
          )}
        </div>
      </aside>
      <main className="gz-setup__main">
        <div className="gz-setup__top">
          <span className="az-eyebrow">
            {t("setup.main.step", { step: at + 1, total: PILLS.length })}
          </span>
          <Button variant="ghost" size="sm" onClick={() => void dismiss()}>
            {t("setup.main.skipSetup")}
          </Button>
        </div>
        <h2>{t(TITLES[at]!)}</h2>
        {error && (
          <Alert tone="bad" title={t("setup.loadFailed")}>
            {error}
          </Alert>
        )}
        {props ? (
          <Body {...props} />
        ) : (
          !error && <p role="status">{t("setup.main.loading")}</p>
        )}
      </main>
    </div>
  );
}
