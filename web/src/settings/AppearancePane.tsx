import { useEffect, useState } from "react";
import {
  Button,
  SegmentedControl,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { usePrefs, type Density, type ThemePref } from "../prefs/prefs.tsx";
import { clearStoredTheme } from "../theme.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";

const THEMES: { value: ThemePref; label: string }[] = [
  { value: "system", label: "System" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
];
const DENSITIES: { value: Density; label: string }[] = [
  { value: "comfortable", label: "Comfortable" },
  { value: "compact", label: "Compact" },
];

/** Theme and density of the signed-in user, kept in their preferences. */
export function AppearancePane({ push }: { push: Push }) {
  const { prefs, loaded, save } = usePrefs();
  const [theme, setTheme] = useState<ThemePref>(prefs.theme);
  const [density, setDensity] = useState<Density>(prefs.density);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    setTheme(prefs.theme);
    setDensity(prefs.density);
  }, [prefs.theme, prefs.density]);

  async function apply() {
    setBusy(true);
    try {
      // "System" has to forget the choice cached on this device, or the theme
      // would stay on it.
      if (theme === "system") clearStoredTheme();
      await save({ theme, density });
      push({ tone: "good", title: "Appearance saved" });
    } catch (e) {
      push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <SettingsSection
      title="Appearance"
      description="How gonzbd looks for you. Every user keeps their own"
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={busy || !loaded}
          onClick={() => void apply()}
        >
          Save appearance
        </Button>
      }
      footerNote="Saved with your account"
    >
      <SettingsRow
        label="Theme"
        description="System follows the light or dark setting of this device"
      >
        <SegmentedControl
          aria-label="Theme"
          options={THEMES}
          value={theme}
          onChange={(v) => setTheme(v as ThemePref)}
        />
      </SettingsRow>
      <SettingsRow
        label="Density"
        description="Compact fits more rows on a screen"
      >
        <SegmentedControl
          aria-label="Density"
          options={DENSITIES}
          value={density}
          onChange={(v) => setDensity(v as Density)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}
