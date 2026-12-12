import { EmptyState, SettingsSection } from "../ds/index.ts";

/**
 * SLOT for GONZBD-135 (notification channels): replace the body of this
 * component with the channel rows. It is rendered on the Notifications pane
 * and inside the Sonarr and Radarr pane, as in the Settings artboard.
 */
export function NotificationsSlot() {
  return (
    <SettingsSection
      title="Notifications"
      description="Where gonzbd tells you about failures, low disk and servers going down"
    >
      <EmptyState
        icon="bell"
        title="Notification channels are not available yet"
        description="ntfy, webhook, email and browser notifications arrive with the notifications screen."
      />
    </SettingsSection>
  );
}
