import { Select } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";
import { asProtocol, protocolChoices } from "./protocols.ts";

/**
 * The protocol filter of the queue and the history (GONZBD-275): a choice of one protocol, or all.
 * It lists the protocols the server offers (those with jobs, Usenet and those that are set up) and
 * is not drawn when there is nothing to choose between. The choice is kept by the caller.
 */
export function ProtocolFilter({
  offered,
  value,
  onChange,
}: {
  offered: readonly string[] | undefined;
  value: string;
  onChange: (kind: string) => void;
}) {
  const choices = protocolChoices(offered, value);
  if (choices.length === 0) return null;
  return (
    <div style={{ width: 150 }}>
      <Select
        size="sm"
        options={[
          { value: "", label: t("common.protocol.all") },
          ...choices.map((p) => ({ value: p, label: protocolName(p) })),
        ]}
        aria-label={t("statistics.protocol.col.protocol")}
        value={asProtocol(value)}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}
