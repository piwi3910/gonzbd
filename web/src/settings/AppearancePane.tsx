import { useEffect, useState } from "react";
import {
  Button,
  SegmentedControl,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { usePrefs, type Density, type ThemePref } from "../prefs/prefs.tsx";
import { clearStoredTheme } from "../theme.ts";
import type { SpeedMode } from "./units.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";

const THEMES: { value: ThemePref; label: string }[] = [
  { value: "system", label: "System" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
];
const SPEED_MODES: { value: SpeedMode; label: string }[] = [
  { value: "bytes", label: "Bytes (MiB/s)" },
  { value: "bits", label: "Bits (Mbit/s)" },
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
  const [speedUnits, setSpeedUnits] = useState<SpeedMode>(prefs.speed_units);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    setTheme(prefs.theme);
    setDensity(prefs.density);
    setSpeedUnits(prefs.speed_units);
  }, [prefs.theme, prefs.density, prefs.speed_units]);

  async function apply() {
    setBusy(true);
    try {
      // "System" has to forget the choice cached on this device, or the theme
      // would stay on it.
      if (theme === "system") clearStoredTheme();
      await save({ theme, density, speed_units: speedUnits });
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
      <SettingsRow
        label="Speed units"
        description="Every speed is shown and typed in bytes (KiB/s, MiB/s, GiB/s) or in bits (Kbit/s, Mbit/s, Gbit/s), whichever your line is sold in. 1 Mbit/s is 1,000,000 bits per second"
      >
        <SegmentedControl
          aria-label="Speed units"
          options={SPEED_MODES}
          value={speedUnits}
          onChange={(v) => setSpeedUnits(v as SpeedMode)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}
