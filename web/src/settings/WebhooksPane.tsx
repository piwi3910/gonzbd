import type { Push } from "./common.tsx";
import { WebhookHistory } from "./WebhookHistory.tsx";
import { WebhooksCard } from "./WebhooksCard.tsx";

/** Webhooks: the outgoing webhooks and the history of every fire. The app and metrics have their own panes. */
export function WebhooksPane({ push }: { push: Push }) {
  return (
    <>
      <WebhooksCard push={push} />
      <WebhookHistory />
    </>
  );
}
