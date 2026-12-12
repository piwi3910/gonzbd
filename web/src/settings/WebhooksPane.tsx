import { AppSection } from "./AppSection.tsx";
import type { Push } from "./common.tsx";
import { WebhooksCard } from "./WebhooksCard.tsx";

/** Webhooks and app: outgoing webhooks, the installable app with push, and quiet hours. */
export function WebhooksPane({ push }: { push: Push }) {
  return (
    <>
      <WebhooksCard push={push} />
      <AppSection push={push} />
    </>
  );
}
