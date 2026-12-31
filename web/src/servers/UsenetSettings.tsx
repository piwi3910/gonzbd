import { useMemo, useState } from "react";
import { api } from "../api/client.ts";
import type { Account } from "../api/types.ts";
import { ServerVolumeCard } from "../dashboard/ServerVolume.tsx";
import { Alert, Button, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { RankingCard } from "../forecast/RankingCard.tsx";
import type { Push } from "../settings/common.tsx";
import {
  FailHopelessSection,
  PropagationSection,
} from "../settings/UsenetSections.tsx";
import { AccountsCard } from "./AccountsCard.tsx";
import { allowedConnections } from "./model.ts";
import { errorMessage, useServerList } from "./useServerList.ts";
import { useServerTuning } from "./useServerTuning.ts";
import "./servers.css";

/**
 * What belongs to Usenet as a whole rather than to one server: the shared connection allowances,
 * the volume and ranking of the servers, and what happens to articles that are gone or too new.
 */
export function UsenetSettings({
  push,
  onChanged,
}: {
  push: Push;
  onChanged: () => void;
}) {
  const data = useServerList();
  const ids = useMemo(
    () => data.servers.map((s) => s.id ?? "").filter(Boolean),
    [data.servers],
  );
  const { tuning } = useServerTuning(ids);
  const [deleting, setDeleting] = useState<Account | null>(null);
  const [error, setError] = useState("");

  async function removeAccount(a: Account) {
    setDeleting(null);
    try {
      await api(`/api/v1/accounts/${encodeURIComponent(a.id ?? "")}`, {
        method: "DELETE",
      });
      data.reloadAccounts();
      await data.load();
      onChanged();
    } catch (e) {
      setError(
        t("servers.page.error.deleteAccount", {
          name: a.name,
          error: errorMessage(e),
        }),
      );
    }
  }

  return (
    <div className="gz2-src-stack">
      {error && (
        <Alert tone="bad" title={t("common.somethingWentWrong")}>
          {error}
        </Alert>
      )}
      {data.loaded && data.servers.length > 0 && (
        <>
          <p className="gz2-src-why">
            {t("servers.page.sub", {
              servers: data.servers.length,
              conns: allowedConnections(data.servers, data.accounts),
              tuner: ids.some((id) => tuning[id]) ? "on" : "off",
            })}
          </p>
          <AccountsCard
            accounts={data.accounts}
            servers={data.servers}
            onChanged={() => {
              data.reloadAccounts();
              void data.load();
              onChanged();
            }}
            onDelete={setDeleting}
          />
          <ServerVolumeCard />
          <RankingCard />
        </>
      )}
      <FailHopelessSection push={push} />
      <PropagationSection push={push} />
      {deleting && (
        <Modal
          title={t("servers.page.delete.account.title")}
          width={420}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setDeleting(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void removeAccount(deleting)}
              >
                {t("servers.page.delete.account.confirm")}
              </Button>
            </>
          }
        >
          <p>
            {t("servers.page.delete.account.bodyBefore")}{" "}
            <strong>{deleting.name}</strong>{" "}
            {t("servers.page.delete.account.bodyAfter")}
          </p>
        </Modal>
      )}
    </div>
  );
}
