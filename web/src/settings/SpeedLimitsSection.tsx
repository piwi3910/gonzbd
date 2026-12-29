import { useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { SpeedLimits, SpeedTarget, SpeedValues } from "../api/types.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  DEFAULT_UNIT,
  factorOf,
  joinSpeed,
  speedUnitLabels,
  splitSpeed,
  trimAmount,
  type SpeedUnit,
} from "./units.ts";

/** The limits under the global one, in the order of the section. */
const GROUPS: { target: Exclude<SpeedTarget, "global">; name: () => string }[] =
  [
    { target: "usenet", name: () => t("shell.speed.usenet") },
    { target: "direct", name: () => t("shell.speed.direct") },
    { target: "http", name: () => t("shell.speed.http") },
    { target: "remote", name: () => t("shell.speed.remote") },
    { target: "debrid", name: () => t("shell.speed.debrid") },
    { target: "torrent", name: () => t("shell.speed.torrent") },
    { target: "torrent_up", name: () => t("shell.speed.torrentUp") },
  ];

type Texts = Record<string, string>;

const key = (kind: "limits" | "alt", target: SpeedTarget) =>
  `${kind}.${target}`;

/** The unit that shows the largest figure of the document evenly, the default one when all are 0. */
function unitFor(doc: SpeedLimits, mode: "bytes" | "bits"): SpeedUnit {
  const all = [
    ...GROUPS.flatMap((g) => [doc.limits[g.target], doc.alt[g.target]]),
    doc.alt.global,
  ].filter((n) => n > 0);
  return all.length === 0
    ? DEFAULT_UNIT[mode]
    : splitSpeed(Math.max(...all), mode).unit;
}

function textsOf(doc: SpeedLimits, unit: SpeedUnit): Texts {
  const f = factorOf(unit);
  const show = (n: number) => (n > 0 ? trimAmount(n / f) : "0");
  const out: Texts = { [key("alt", "global")]: show(doc.alt.global) };
  for (const g of GROUPS) {
    out[key("limits", g.target)] = show(doc.limits[g.target]);
    out[key("alt", g.target)] = show(doc.alt[g.target]);
  }
  return out;
}

/**
 * The limit of each protocol under the global one, the BitTorrent upload limit and the alternative
 * values with the switch that turns them on (GONZBD-251). The global limit is the section above.
 */
export function SpeedLimitsSection({ push }: { push: Push }) {
  const mode = useSpeedMode();
  const modeRef = useRef(mode);
  modeRef.current = mode;
  const [texts, setTexts] = useState<Texts | null>(null);
  const [unit, setUnit] = useState<SpeedUnit>(DEFAULT_UNIT[mode]);
  const [altOn, setAltOn] = useState(false);
  const [errors, setErrors] = useState<Texts>({});
  const [unavailable, setUnavailable] = useState(false);
  const [edited, setEdited] = useState(false);

  function show(doc: SpeedLimits) {
    const u = unitFor(doc, modeRef.current);
    setUnit(u);
    setTexts(textsOf(doc, u));
    setAltOn(doc.alt_active);
  }

  useEffect(() => {
    api<SpeedLimits>("/api/v1/settings/speed-limits").then(
      show,
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else
          push({
            tone: "bad",
            title: t("settings.speedLimits.couldNotLoad"),
            body: errorText(e),
          });
      },
    );
  }, [push]);

  // The switch can be turned by the header menu or a schedule rule: the status carries it.
  const pushed = useLive().stream.status;
  useEffect(() => {
    if (pushed?.speed) setAltOn(pushed.speed.alt_active);
  }, [pushed]);

  async function save() {
    if (!texts) return;
    const errs: Texts = {};
    const read = (k: string): number => {
      const n = joinSpeed(texts[k] ?? "0", unit);
      if (n === null) errs[k] = t("settings.downloadsPane.limitError");
      return n ?? 0;
    };
    const limits: Partial<SpeedValues> = {};
    const alt: Partial<SpeedValues> = { global: read(key("alt", "global")) };
    for (const g of GROUPS) {
      limits[g.target] = read(key("limits", g.target));
      alt[g.target] = read(key("alt", g.target));
    }
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      const doc = await api<SpeedLimits>("/api/v1/settings/speed-limits", {
        method: "PUT",
        body: { limits, alt, alt_active: altOn },
      });
      setEdited(false);
      show(doc);
      push({ tone: "good", title: t("settings.speedLimits.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  function edit(k: string, v: string) {
    setEdited(true);
    setTexts((cur) => ({ ...(cur ?? {}), [k]: v }));
  }

  if (unavailable) return null;
  const field = (k: string, label: string) => (
    <Input
      key={k}
      label={label}
      mono
      inputMode="decimal"
      value={texts?.[k] ?? ""}
      disabled={texts === null}
      error={errors[k]}
      onChange={(e) => edit(k, e.target.value)}
    />
  );
  return (
    <SettingsSection
      title={t("settings.speedLimits.title")}
      description={t("settings.speedLimits.description")}
      form
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={texts === null}
          onClick={() => void save()}
        >
          {t("settings.speedLimits.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.speedLimits.altOn")}
        description={t("settings.speedLimits.altOn.hint")}
      >
        <Switch
          aria-label={t("settings.speedLimits.altOn")}
          checked={altOn}
          disabled={texts === null}
          onChange={(e) => {
            setEdited(true);
            setAltOn(e.target.checked);
          }}
        />
      </SettingsRow>
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.speedLimits.title")}
      >
        {GROUPS.map((g) => field(key("limits", g.target), g.name()))}
        {field(key("alt", "global"), t("settings.speedLimits.altGlobal"))}
        {GROUPS.map((g) =>
          field(
            key("alt", g.target),
            t("settings.speedLimits.alt", { name: g.name() }),
          ),
        )}
        <Select
          label={t("settings.downloadsPane.unit")}
          options={speedUnitLabels(mode)}
          value={unit}
          disabled={texts === null}
          hint={edited ? undefined : t("settings.speedLimits.hint")}
          onChange={(e) => {
            setEdited(true);
            setUnit(e.target.value as SpeedUnit);
          }}
        />
      </div>
    </SettingsSection>
  );
}
