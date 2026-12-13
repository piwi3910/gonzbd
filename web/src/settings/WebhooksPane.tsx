import { AppSection } from "./AppSection.tsx";
import type { Push } from "./common.tsx";
import { MetricsSection } from "./MetricsSection.tsx";
import { WebhooksCard } from "./WebhooksCard.tsx";

/** Webhooks and app: outgoing webhooks, the installable app with push, quiet hours and the metrics endpoint. */
export function WebhooksPane({ push }: { push: Push }) {
  return (
    <>
      <WebhooksCard push={push} />
      <AppSection push={push} />
      <MetricsSection push={push} />
    </>
  );
}
