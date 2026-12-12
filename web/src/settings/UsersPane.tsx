import { Alert, SettingsSection } from "../ds/index.ts";
import { KeyRow, useKeys } from "./keys.tsx";
import { useToasts } from "../ui/toasts.tsx";
import type { Push } from "./common.tsx";

/**
 * Users and keys. Several users and sign-in options belong to a later story;
 * until then this pane holds the API keys.
 */
export function UsersPane({ push }: { push?: Push }) {
  const own = useToasts();
  const state = useKeys(push ?? own.push);
  return (
    <>
      <SettingsSection
        title="API keys"
        description="Keys are hidden on screen so a glance does not leak them. That is masking, not encryption: anyone signed in here can reveal them, and they are stored as plain text in the database."
      >
        {state.error && (
          <Alert tone="bad" title="Could not load the API keys">
            {state.error}
          </Alert>
        )}
        {state.unavailable && (
          <p className="gz-set-note">
            API key management is not available on this server.
          </p>
        )}
        {!state.keys && !state.unavailable && !state.error && (
          <p className="gz-set-note" role="status">
            Loading API keys…
          </p>
        )}
        {state.keys?.length === 0 && (
          <p className="gz-set-note">No API keys yet.</p>
        )}
        {state.keys?.map((k) => (
          <KeyRow key={k.scope} k={k} state={state} />
        ))}
      </SettingsSection>
      {state.dialog}
      {own.node}
    </>
  );
}
