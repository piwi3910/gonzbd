import type { Protocol } from "../api/types.ts";
import { Badge } from "../ds/index.ts";
import { protocolName } from "../statistics/model.ts";
import { PROTOCOL_ICONS } from "./protocols.ts";

/**
 * The protocol of a job (its source_kind) as an icon and a short name: the one badge of the queue,
 * the history, the job page, the search results, the command palette and the notification log. A
 * job from an older server has no kind and is an NZB. The name is the text alternative of the icon.
 */
export function ProtocolBadge({ kind }: { kind?: Protocol | string }) {
  const k = (kind || "nzb") as Protocol;
  return (
    <span className="gz-proto" data-protocol={k}>
      <Badge tone="outline" icon={PROTOCOL_ICONS[k] ?? "download"}>
        {protocolName(k)}
      </Badge>
    </span>
  );
}
