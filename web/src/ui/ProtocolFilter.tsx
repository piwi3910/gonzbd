import { Select } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";
import { asProtocol, PROTOCOLS } from "./protocols.ts";

/**
 * The protocol filter of the queue and the history (GONZBD-275): a choice of one protocol, or all.
 * It always lists every protocol, in the fixed order of the badges (Usenet, BitTorrent, Debrid,
 * HTTP, Remote files), whether or not a job of it exists, so the choice is the same on every
 * installation. The choice is kept by the caller.
 */
export function ProtocolFilter({
  value,
  onChange,
}: {
  value: string;
  onChange: (kind: string) => void;
}) {
  return (
    <div style={{ width: 150 }}>
      <Select
        size="sm"
        options={[
          { value: "", label: t("common.protocol.all") },
          ...PROTOCOLS.map((p) => ({ value: p, label: protocolName(p) })),
        ]}
        aria-label={t("statistics.protocol.col.protocol")}
        value={asProtocol(value)}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}
