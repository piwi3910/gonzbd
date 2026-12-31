import { useEffect, useState } from "react";
import { t } from "../i18n/index.ts";
import { Badge, Button, Input, Meter, Select } from "../ds/index.ts";
import { formatBytes, formatDate } from "../format.ts";
import { LoadState, type Push } from "./common.tsx";
import { V2Box as Box } from "./V2Box.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  deleteQuota,
  fetchMyQuota,
  gbText,
  liftQuota,
  parseGb,
  periodLabel,
  perPeriod,
  putQuota,
  type Quota,
  type QuotaList,
  type QuotaPeriod,
} from "./quota.ts";

// Download allowance per user (GONZBD-242): the admin's editor for every
// account, and the card a user sees for its own.

function periods() {
  return (["day", "week", "month"] as QuotaPeriod[]).map((p) => ({
    value: p,
    label: periodLabel(p),
  }));
}

/** Used of the allowance as a bar, the renewal and the hold. */
function Use({ q }: { q: Quota }) {
  if (q.bytes <= 0)
    return <p className="gz-set-box__sub">{t("settings.quota.noAllowance")}</p>;
  const pct = Math.min(100, (q.used / q.bytes) * 100);
  return (
    <div>
      <Meter
        value={pct}
        tone="auto"
        label={t("settings.quota.usedOf", {
          used: formatBytes(q.used),
          total: formatBytes(q.bytes),
          per: perPeriod(q.period),
        })}
        valueLabel={`${Math.round(pct)}%`}
      />
      <p className="gz-set-box__sub">
        {t("settings.quota.renews", { when: formatDate(q.resets_at) })}
        {q.held && (
          <>
            {" "}
            <Badge tone="warn">{t("settings.quota.held")}</Badge>
          </>
        )}
        {q.lifted && (
          <>
            {" "}
            <Badge tone="info">{t("settings.quota.lifted")}</Badge>
          </>
        )}
      </p>
    </div>
  );
}

function Editor({
  q,
  push,
  onSaved,
}: {
  q: Quota;
  push: Push;
  onSaved: (q: Quota) => void;
}) {
  const [period, setPeriod] = useState<QuotaPeriod>(q.period);
  const [gb, setGb] = useState(gbText(q.bytes));
  const [jobs, setJobs] = useState(q.max_jobs ? String(q.max_jobs) : "");
  const [weight, setWeight] = useState(String(q.weight));
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    const bytes = parseGb(gb);
    const n = jobs.trim() === "" ? 0 : Number(jobs);
    const w = Number(weight);
    if (bytes === null) return setError(t("settings.quota.badAllowance"));
    if (!Number.isInteger(n) || n < 0 || n > 1000)
      return setError(t("settings.quota.badJobs"));
    if (!Number.isInteger(w) || w < 1 || w > 100)
      return setError(t("settings.quota.badWeight"));
    setBusy(true);
    setError("");
    try {
      onSaved(
        await putQuota(q.user_id, { period, bytes, max_jobs: n, weight: w }),
      );
      push({
        tone: "good",
        title: t("settings.quota.saved", { name: q.username ?? "" }),
      });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    setBusy(true);
    try {
      onSaved(await deleteQuota(q.user_id));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function lift(on: boolean) {
    setBusy(true);
    try {
      onSaved(await liftQuota(q.user_id, on));
      push({
        tone: "good",
        title: on
          ? t("settings.quota.liftedToast", { name: q.username ?? "" })
          : t("settings.quota.restoredToast", { name: q.username ?? "" }),
      });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const name = q.username ?? String(q.user_id);
  return (
    <div
      className="gz-set-box__pad"
      role="group"
      aria-label={t("settings.quota.groupFor", { name })}
    >
      <div className="gz-row" style={{ flexWrap: "wrap", gap: 12 }}>
        <strong>{name}</strong>
        {q.role && <Badge>{q.role}</Badge>}
      </div>
      <Use q={q} />
      <div
        className="gz-row"
        style={{ flexWrap: "wrap", gap: 12, alignItems: "flex-end" }}
      >
        <Select
          label={t("settings.quota.period")}
          options={periods()}
          value={period}
          onChange={(e) => setPeriod(e.target.value as QuotaPeriod)}
        />
        <Input
          label={t("settings.quota.allowanceGb")}
          inputMode="decimal"
          placeholder={t("settings.quota.none")}
          value={gb}
          onChange={(e) => setGb(e.target.value)}
        />
        <Input
          label={t("settings.quota.jobsAtOnce")}
          inputMode="numeric"
          placeholder={t("settings.quota.noLimit")}
          value={jobs}
          onChange={(e) => setJobs(e.target.value)}
        />
        <Input
          label={t("settings.quota.weight")}
          inputMode="numeric"
          value={weight}
          onChange={(e) => setWeight(e.target.value)}
        />
      </div>
      {error && (
        <p role="alert" className="gz-set-box__sub">
          {error}
        </p>
      )}
      <div className="gz-row" style={{ gap: 8, flexWrap: "wrap" }}>
        <Button size="sm" disabled={busy} onClick={() => void save()}>
          {t("settings.quota.save", { name })}
        </Button>
        {q.bytes > 0 && (
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => void lift(!q.lifted)}
          >
            {q.lifted
              ? t("settings.quota.restore", { name })
              : t("settings.quota.lift", { name })}
          </Button>
        )}
        <Button
          size="sm"
          variant="secondary"
          disabled={busy}
          onClick={() => void remove()}
        >
          {t("settings.quota.remove", { name })}
        </Button>
      </div>
    </div>
  );
}

/** Settings, Users: the allowance of every account (an admin's). */
export function QuotaBox({ push }: { push: Push }) {
  const list = useLoad<QuotaList>("/api/v1/quotas");
  const users = list.data?.users ?? [];
  return (
    <Box
      title={t("settings.quota.title")}
      sub={t("settings.quota.sub", { zone: list.data?.timezone ?? "UTC" })}
    >
      <LoadState
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        what={t("settings.quota.what")}
      />
      {list.data &&
        users.map((q) => (
          <Editor
            key={`${q.user_id}:${q.period}:${q.bytes}:${q.max_jobs}:${q.weight}`}
            q={q}
            push={push}
            onSaved={(next) =>
              list.set({
                ...list.data!,
                users: users.map((u) =>
                  u.user_id === next.user_id
                    ? { ...next, username: u.username, role: u.role }
                    : u,
                ),
              })
            }
          />
        ))}
    </Box>
  );
}

/** Settings, Users: a user's own allowance and use. */
export function MyQuotaCard() {
  const [q, setQ] = useState<Quota | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    fetchMyQuota().then(setQ, (e: unknown) => setError(errorText(e)));
  }, []);
  const max = Math.max(1, ...(q?.days ?? []).map((d) => d.bytes));
  return (
    <Box title={t("settings.quota.mine")} sub={t("settings.quota.mineSub")} pad>
      {error && <p role="alert">{error}</p>}
      {q && (
        <>
          <Use q={q} />
          <p className="gz-set-box__sub">
            {t("settings.quota.mineFigures", {
              weight: q.weight,
              jobs: q.max_jobs || t("settings.quota.noLimit"),
            })}
          </p>
          {(q.days?.length ?? 0) > 0 && (
            <div
              role="img"
              aria-label={t("settings.quota.daysAria")}
              style={{
                display: "flex",
                alignItems: "flex-end",
                gap: 2,
                height: 40,
              }}
            >
              {q.days!.map((d) => (
                <span
                  key={d.day}
                  title={`${d.day}: ${formatBytes(d.bytes)}`}
                  style={{
                    width: 6,
                    height: `${Math.max(2, (d.bytes / max) * 40)}px`,
                    background: "var(--az-mint, currentColor)",
                    opacity: 0.8,
                  }}
                />
              ))}
            </div>
          )}
        </>
      )}
    </Box>
  );
}
