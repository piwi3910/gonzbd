import { NotificationsSection } from "./NotificationsSection.tsx";
import { QuotaAlerts } from "./QuotaAlerts.tsx";

/**
 * The notification channels (GONZBD-135), rendered on the Notifications pane
 * as in the Settings artboard, followed by the quota alert thresholds
 * (GONZBD-184).
 */
export function NotificationsSlot() {
  return (
    <>
      <NotificationsSection />
      <QuotaAlerts />
    </>
  );
}
