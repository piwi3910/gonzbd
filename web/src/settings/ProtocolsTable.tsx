import { useState } from "react";
import { api } from "../api/client.ts";
import type { Protocol, SpeedLimits, SpeedTarget } from "../api/types.ts";
import { Badge, Switch } from "../ds/index.ts";
import { formatSpeed } from "../format.ts";
import { t } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";
import {
  DataTable,
  ErrorBlock,
  LoadingBlock,
  Panel,
  ProtocolChip,
  StatePill,
  KINDS,
} from "../v2/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";

interface Switches {
  protocols: Partial<Record<Protocol, { enabled: boolean }>>;
}

/** The limit of each protocol in /settings/speed-limits (BitTorrent has an upload limit too). */
const TARGET: Record<Protocol, SpeedTarget> = {
  nzb: "usenet",
  torrent: "torrent",
  debrid: "debrid",
  http: "http",
  remote: "remote",
};

/**
 * The table at the top of the Protocols pane (G2Settings): each protocol with its switch and the speed
 * limit that applies to it now. The limits themselves, alternative speeds and the seeding goals are the
 * cards below. A switch saves at once (it pauses or resumes the protocol's jobs), so it is not a form.
 */
export function ProtocolsTable({ push }: { push: Push }) {
  const on = useLoad<Switches>("/api/v1/settings/protocols");
  const speed = useLoad<SpeedLimits>("/api/v1/settings/speed-limits");
  const [busy, setBusy] = useState<Protocol | "">("");

  async function toggle(kind: Protocol, enabled: boolean) {
    setBusy(kind);
    try {
      const next = await api<Switches>("/api/v1/settings/protocols", {
        method: "PUT",
        body: { protocols: { [kind]: { enabled } } },
      });
      on.set(next);
      push({
        tone: enabled ? "good" : "info",
        title: t(
          enabled
            ? "settings.v2.protocols.switchedOn"
            : "settings.v2.protocols.switchedOff",
          { name: protocolName(kind) },
        ),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    } finally {
      setBusy("");
    }
  }

  let body;
  if (on.loading || speed.loading) body = <LoadingBlock rows={5} />;
  else if (on.error || !on.data)
    body = (
      <ErrorBlock
        message={t("settings.v2.protocols.loadError")}
        onRetry={() => {
          on.reload();
          speed.reload();
        }}
      />
    );
  else {
    const doc = speed.data;
    body = (
      <DataTable
        label={t("settings.v2.protocols.title")}
        rows={KINDS}
        rowKey={(k) => k}
        columns={[
          {
            id: "protocol",
            header: t("settings.v2.protocols.col.protocol"),
            cell: (k) => <ProtocolChip kind={k} />,
          },
          {
            id: "limit",
            header: t("settings.v2.protocols.col.limit"),
            cell: (k) => {
              if (!doc) return "-";
              const n = doc.effective[TARGET[k]];
              const up = k === "torrent" ? doc.effective.torrent_up : 0;
              const text = n > 0 ? formatSpeed(n) : t("settings.model.noLimit");
              return (
                <span>
                  {text}
                  {up > 0 && (
                    <span className="gz-set-muted">
                      {" · "}
                      {t("shell.speed.torrentUp")} {formatSpeed(up)}
                    </span>
                  )}
                </span>
              );
            },
          },
          {
            id: "state",
            header: t("settings.v2.protocols.col.state"),
            hideBelow: "md",
            cell: (k) => (
              <StatePill
                state={
                  on.data?.protocols[k]?.enabled !== false
                    ? "healthy"
                    : "disabled"
                }
              />
            ),
          },
          {
            id: "on",
            header: t("common.on"),
            align: "end",
            cell: (k) => (
              <Switch
                aria-label={t("settings.v2.protocols.use", {
                  name: protocolName(k),
                })}
                checked={on.data?.protocols[k]?.enabled !== false}
                disabled={busy !== ""}
                onChange={(e) => void toggle(k, e.target.checked)}
              />
            ),
          },
        ]}
      />
    );
  }
  return (
    <Panel
      title={t("settings.v2.protocols.title")}
      subtitle={t("settings.v2.protocols.sub")}
      actions={
        speed.data?.alt_active ? (
          <Badge tone="warn" dot>
            {t("scheduler.model.action.altspeed")}
          </Badge>
        ) : undefined
      }
      flush
    >
      <div data-unsaved-ignore>{body}</div>
    </Panel>
  );
}
