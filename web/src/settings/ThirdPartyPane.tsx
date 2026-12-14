import type { Push } from "./common.tsx";
import { ThirdPartyCard } from "./ThirdPartyCard.tsx";

/**
 * 3rd-party integrations (GONZBD-211): the apps gonzbd talks to, what it does
 * on which trigger, and the delivery history of every run. The pane id stays
 * "webhooks", so old links keep working.
 */
export function ThirdPartyPane({ push }: { push: Push }) {
  return <ThirdPartyCard push={push} />;
}
