import { t } from "../i18n/index.ts";
import { useEffect, useState } from "react";
import {
  Button,
  SegmentedControl,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { usePrefs, type Density, type ThemePref } from "../prefs/prefs.tsx";
import { clearStoredTheme } from "../theme.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";

const themes = (): { value: ThemePref; label: string }[] => [
  { value: "system", label: t("settings.appearancePane.theme.system") },
  { value: "light", label: t("settings.appearancePane.theme.light") },
  { value: "dark", label: t("settings.appearancePane.theme.dark") },
];
const densities = (): { value: Density; label: string }[] => [
  {
    value: "comfortable",
    label: t("settings.appearancePane.density.comfortable"),
  },
  { value: "compact", label: t("settings.appearancePane.density.compact") },
];

/** Theme and density of the signed-in user, kept in their preferences. */
export function AppearancePane({ push }: { push: Push }) {
  const { prefs, loaded, save } = usePrefs();
  const [theme, setTheme] = useState<ThemePref>(prefs.theme);
  const [density, setDensity] = useState<Density>(prefs.density);
  const [showResources, setShowResources] = useState(prefs.show_resources);
  const [showTorrentFiles, setShowTorrentFiles] = useState(
    prefs.show_torrent_files,
  );
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    setTheme(prefs.theme);
    setDensity(prefs.density);
    setShowResources(prefs.show_resources);
    setShowTorrentFiles(prefs.show_torrent_files);
  }, [
    prefs.theme,
    prefs.density,
    prefs.show_resources,
    prefs.show_torrent_files,
  ]);

  async function apply() {
    setBusy(true);
    try {
      // "System" has to forget the choice cached on this device, or the theme
      // would stay on it.
      if (theme === "system") clearStoredTheme();
      await save({
        theme,
        density,
        show_resources: showResources,
        show_torrent_files: showTorrentFiles,
      });
      push({ tone: "good", title: t("settings.appearancePane.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <SettingsSection
      title={t("settings.appearancePane.title")}
      description={t("settings.appearancePane.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={busy || !loaded}
          onClick={() => void apply()}
        >
          {t("settings.appearancePane.save")}
        </Button>
      }
      footerNote={t("settings.appearancePane.footerNote")}
    >
      <SettingsRow
        label={t("settings.appearancePane.theme")}
        description={t("settings.appearancePane.theme.hint")}
      >
        <SegmentedControl
          aria-label={t("settings.appearancePane.theme")}
          options={themes()}
          value={theme}
          onChange={(v) => setTheme(v as ThemePref)}
        />
      </SettingsRow>
      <SettingsRow
        label={t("settings.appearancePane.density")}
        description={t("settings.appearancePane.density.hint")}
      >
        <SegmentedControl
          aria-label={t("settings.appearancePane.density")}
          options={densities()}
          value={density}
          onChange={(v) => setDensity(v as Density)}
        />
      </SettingsRow>
      <SettingsRow
        label={t("settings.appearancePane.showResources")}
        description={t("settings.appearancePane.showResources.hint")}
      >
        <Switch
          aria-label={t("settings.appearancePane.showResources")}
          checked={showResources}
          onChange={(e) => setShowResources(e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow
        label={t("settings.appearancePane.showTorrentFiles")}
        description={t("settings.appearancePane.showTorrentFiles.hint")}
      >
        <Switch
          aria-label={t("settings.appearancePane.showTorrentFiles")}
          checked={showTorrentFiles}
          onChange={(e) => setShowTorrentFiles(e.target.checked)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}
