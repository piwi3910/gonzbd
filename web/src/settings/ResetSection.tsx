import { useState } from "react";
import { Button, Modal, SettingsRow, SettingsSection } from "../ds/index.ts";
import { api } from "../api/client.ts";
import type { HistoryDeleteResult, HistorySummary } from "../api/types.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { useReadOnly } from "./IntegrationsPane.tsx";

/** Clear history and forget the server statistics; both are confirmed first. */
export function ResetSection({ push }: { push: Push }) {
  const [asking, setAsking] = useState(false);
  const [total, setTotal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [forget, setForget] = useState(false);
  const viewer = useReadOnly();
  const summary = useLoad<HistorySummary>("/api/v1/history/summary");
  const rows = summary.data?.total;

  async function resetStats() {
    setBusy(true);
    try {
      await api("/api/v1/stats/reset", {
        method: "POST",
        body: { confirm: true },
      });
      push({
        tone: "good",
        title: t("settings.resetSection.statsReset"),
        body: t("settings.resetSection.statsReset.body"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.resetSection.statsFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
      setForget(false);
    }
  }

  async function ask() {
    setAsking(true);
    setTotal(null);
    try {
      const s = await api<HistorySummary>("/api/v1/history/summary");
      setTotal(s.total);
    } catch {
      setTotal(null);
    }
  }

  async function clear() {
    setBusy(true);
    try {
      const r = await api<HistoryDeleteResult>("/api/v1/history", {
        method: "DELETE",
        body: {
          filter: { outcome: "completed,failed,cancelled" },
          delete_files: false,
        },
      });
      push({
        tone: "good",
        title: t("settings.resetSection.removed", {
          count: r.deleted,
          n: String(r.deleted),
        }),
        body: t("settings.resetSection.removed.body"),
      });
      summary.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.resetSection.clearFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
      setAsking(false);
    }
  }

  return (
    <>
      <SettingsSection
        title={t("settings.resetSection.title")}
        danger
        description={t("settings.resetSection.description")}
      >
        <SettingsRow
          label={t("settings.resetSection.clearHistory")}
          description={
            rows === undefined
              ? t("settings.resetSection.clearHistory.hint")
              : t("settings.resetSection.clearHistory.hintCount", {
                  count: rows,
                })
          }
        >
          <Button
            variant="danger"
            size="sm"
            icon="trash-2"
            onClick={() => void ask()}
          >
            {t("settings.resetSection.clearHistory")}
          </Button>
        </SettingsRow>
        <SettingsRow
          label={t("settings.resetSection.forgetStats")}
          description={t("settings.resetSection.forgetStats.hint")}
        >
          <Button
            variant="danger"
            size="sm"
            icon="rotate-ccw"
            disabled={viewer}
            onClick={() => setForget(true)}
          >
            {t("settings.resetSection.resetStats")}
          </Button>
        </SettingsRow>
      </SettingsSection>
      {forget && (
        <Modal
          title={t("settings.resetSection.forgetModal.title")}
          onClose={() => setForget(false)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setForget(false)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="rotate-ccw"
                disabled={busy}
                onClick={() => void resetStats()}
              >
                {t("settings.resetSection.resetStats")}
              </Button>
            </>
          }
        >
          {t("settings.resetSection.forgetModal.body")}
        </Modal>
      )}
      {asking && (
        <Modal
          title={t("settings.resetSection.clearModal.title")}
          onClose={() => setAsking(false)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setAsking(false)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void clear()}
              >
                {t("settings.resetSection.clearHistory")}
              </Button>
            </>
          }
        >
          {total === null
            ? t("settings.resetSection.clearModal.all")
            : t("settings.resetSection.clearModal.count", {
                count: total,
              })}{" "}
          {t("settings.resetSection.clearModal.files")}
        </Modal>
      )}
    </>
  );
}
