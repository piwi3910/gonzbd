import { useState } from "react";
import { CleanupDialog } from "../dashboard/StorageCard.tsx";
import { Button } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { Panel } from "../v2/index.ts";

/**
 * Leftover files (G2SettingsStorage "orphans"): the dry run lists what no job owns, the user ticks what
 * goes, and only those paths are removed (POST /storage/cleanup). The weekly scan and its switches are
 * in the folders section above; this is the list and the cleanup by hand.
 */
export function OrphansPanel() {
  const [open, setOpen] = useState(false);
  return (
    <Panel
      title={t("settings.v2.orphans.title")}
      subtitle={t("settings.v2.orphans.sub")}
      actions={
        <Button
          variant="secondary"
          size="sm"
          icon="search"
          onClick={() => setOpen(true)}
        >
          {t("settings.v2.orphans.find")}
        </Button>
      }
    >
      <p className="gz-set-muted">{t("settings.v2.orphans.body")}</p>
      {open && (
        <CleanupDialog
          onClose={() => setOpen(false)}
          onApplied={() => undefined}
        />
      )}
    </Panel>
  );
}
