import { SettingsRow, SettingsSection, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { setTabStatusPref, useTabStatusPref } from "../tabstatus/pref.ts";

/** The download status in the browser tab and on the app icon; applies as soon as it is switched. */
export function TabStatusSection() {
  const on = useTabStatusPref();
  return (
    <SettingsSection
      title={t("tabstatus.section.title")}
      description={t("tabstatus.section.description")}
    >
      <SettingsRow
        label={t("tabstatus.pref")}
        description={t("tabstatus.pref.hint")}
      >
        <Switch
          aria-label={t("tabstatus.pref")}
          checked={on}
          onChange={(e) => setTabStatusPref(e.target.checked)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}
