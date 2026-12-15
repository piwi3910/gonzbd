import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { fillSlot, SLOT } from "./rich.tsx";
import { PasswordSources } from "./PasswordSources.tsx";
import { UnpackingPolicy } from "./UnpackingPolicy.tsx";

export interface PostProcessSettings {
  health_check_on_intake: boolean;
  sample_rate: number;
  sample_min: number;
  fail_early_threshold: number;
  incomplete_action: "fail" | "pause" | "download";
  direct_unpack: boolean;
  /** Rename files whose names look obfuscated; categories can override. */
  deobfuscate: boolean;
  /** Extensions the rename to the job name leaves alone, such as ".iso .avi". */
  deobfuscate_skip_ext: string;
  /** Remove sample and proof files from the output; categories can override. */
  remove_samples: boolean;
  /** Hard-link verified files into the output folder while the job downloads; categories can override. */
  hardlink: boolean;
  /** Whether the incomplete and the complete folder are on one filesystem. */
  hardlink_possible: boolean;
  /** Why hardlink_possible is false. */
  hardlink_reason: string;
  /** How many passwords the list holds; the list itself is a secret and is revealed separately. */
  password_count: number;
  password_attempts: number;
  unwanted_mode: "off" | "block" | "allow";
  unwanted_extensions: string[];
  unwanted_action: "pause" | "fail";
  encrypted_action: "continue" | "pause" | "fail";
  /** What happens to a job that duplicates another one; categories can override. */
  duplicate_action: "refuse" | "allow" | "pause" | "fail" | "backup";
}

const actions = () => [
  { value: "fail", label: t("settings.postProcessSection.action.fail") },
  { value: "pause", label: t("settings.postProcessSection.action.pause") },
  {
    value: "download",
    label: t("settings.postProcessSection.action.download"),
  },
];

/** "2%" for 0.02; trailing zeros dropped. */
export const percent = (f: number) => `${Math.round(f * 10000) / 100}%`;

/** A fraction from "2%" or "2"; null when it is not a number. */
export function parsePercent(text: string): number | null {
  const m = /^\s*(\d+(?:\.\d+)?)\s*%?\s*$/.exec(text);
  return m ? Number(m[1]) / 100 : null;
}

/** Health check before download (Storage pane) and the direct unpack default (Post-processing pane). */
export function PostProcessSection({
  push,
  only,
}: {
  push: Push;
  /** The Storage pane shows only the health check, the Post-processing pane only the unpacking default. */
  only?: "health" | "unpacking";
}) {
  const pp = useLoad<PostProcessSettings>("/api/v1/settings/postprocess");
  const [v, setV] = useState<PostProcessSettings | null>(null);
  const [rate, setRate] = useState("");
  const [threshold, setThreshold] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const data = pp.data;
  useEffect(() => {
    if (!data) return;
    setV(data);
    setRate(percent(data.sample_rate));
    setThreshold(percent(data.fail_early_threshold));
  }, [data]);

  if (!v) {
    return (
      <LoadState
        loading={pp.loading}
        error={pp.error}
        onRetry={pp.reload}
        what={t("settings.postProcessSection.what")}
      />
    );
  }

  async function save() {
    if (!v) return;
    const r = parsePercent(rate);
    const th = parsePercent(threshold);
    const errs: Record<string, string> = {};
    if (only !== "unpacking" && (r === null || r < 0.001 || r > 1))
      errs.sample_rate = t("settings.postProcessSection.sampleRateError");
    if (only !== "unpacking" && (th === null || th > 1))
      errs.fail_early_threshold = t(
        "settings.postProcessSection.thresholdError",
      );
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    setBusy(true);
    try {
      const next = await api<PostProcessSettings>(
        "/api/v1/settings/postprocess",
        {
          method: "PUT",
          body: {
            health_check_on_intake: v.health_check_on_intake,
            sample_rate: only === "unpacking" ? v.sample_rate : r,
            fail_early_threshold:
              only === "unpacking" ? v.fail_early_threshold : th,
            incomplete_action: v.incomplete_action,
            direct_unpack: v.direct_unpack,
            deobfuscate: v.deobfuscate,
            deobfuscate_skip_ext: v.deobfuscate_skip_ext,
            remove_samples: v.remove_samples,
            hardlink: v.hardlink,
          },
        },
      );
      pp.set(next);
      push({ tone: "good", title: t("settings.postProcessSection.saved") });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  const footerFor = (aria: string) => (
    <Button
      size="sm"
      icon="check"
      aria-label={aria}
      disabled={busy}
      onClick={() => void save()}
    >
      {t("common.save")}
    </Button>
  );

  return (
    <>
      {only !== "unpacking" && (
        <SettingsSection
          title={t("settings.postProcessSection.health.title")}
          description={t("settings.postProcessSection.health.description")}
          footer={footerFor(t("settings.postProcessSection.saveHealth.aria"))}
        >
          <SettingsRow
            label={t("settings.postProcessSection.check")}
            description={t("settings.postProcessSection.check.hint", {
              percent: percent(v.sample_rate),
              min: v.sample_min,
            })}
          >
            <Switch
              aria-label={t("settings.postProcessSection.check.aria")}
              checked={v.health_check_on_intake}
              onChange={(e) =>
                setV({ ...v, health_check_on_intake: e.target.checked })
              }
            />
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.sampleSize")}
            description={t("settings.postProcessSection.sampleSize.hint")}
          >
            <div className="gz-set-w gz-set-w--120">
              <Input
                size="sm"
                mono
                value={rate}
                error={errors.sample_rate}
                aria-label={t("settings.postProcessSection.sampleSize")}
                onChange={(e) => setRate(e.target.value)}
              />
            </div>
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.incomplete")}
            description={t("settings.postProcessSection.incomplete.hint")}
          >
            <div className="gz-set-w gz-set-w--240">
              <Select
                size="sm"
                aria-label={t("settings.postProcessSection.incomplete.aria")}
                options={actions()}
                value={v.incomplete_action}
                onChange={(e) =>
                  setV({
                    ...v,
                    incomplete_action: e.target
                      .value as PostProcessSettings["incomplete_action"],
                  })
                }
              />
            </div>
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.failEarly")}
            description={t("settings.postProcessSection.failEarly.hint")}
          >
            <div className="gz-set-w gz-set-w--120">
              <Input
                size="sm"
                mono
                value={threshold}
                error={errors.fail_early_threshold}
                aria-label={t("settings.postProcessSection.threshold.aria")}
                onChange={(e) => setThreshold(e.target.value)}
              />
            </div>
          </SettingsRow>
        </SettingsSection>
      )}
      {only !== "health" && (
        <SettingsSection
          title={t("settings.postProcessSection.unpacking.title")}
          description={t("settings.postProcessSection.unpacking.description")}
          footer={footerFor(
            t("settings.postProcessSection.saveUnpacking.aria"),
          )}
        >
          <SettingsRow
            label={t("settings.postProcessSection.directUnpack")}
            description={t("settings.postProcessSection.directUnpack.hint")}
          >
            <Switch
              aria-label={t("settings.postProcessSection.directUnpack")}
              checked={v.direct_unpack}
              onChange={(e) => setV({ ...v, direct_unpack: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.deobfuscate")}
            description={t("settings.postProcessSection.deobfuscate.hint")}
          >
            <Switch
              aria-label={t("settings.postProcessSection.deobfuscate")}
              checked={v.deobfuscate}
              onChange={(e) => setV({ ...v, deobfuscate: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.skipExt")}
            description={t("settings.postProcessSection.skipExt.hint")}
          >
            <div className="gz-set-w gz-set-w--240">
              <Input
                size="sm"
                mono
                value={v.deobfuscate_skip_ext}
                error={errors.deobfuscate_skip_ext}
                placeholder=".iso .avi"
                aria-label={t("settings.postProcessSection.skipExt.aria")}
                disabled={!v.deobfuscate}
                onChange={(e) =>
                  setV({ ...v, deobfuscate_skip_ext: e.target.value })
                }
              />
            </div>
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.removeSamples")}
            description={t("settings.postProcessSection.removeSamples.hint")}
          >
            <Switch
              aria-label={t("settings.postProcessSection.removeSamples")}
              checked={v.remove_samples}
              onChange={(e) => setV({ ...v, remove_samples: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label={t("settings.postProcessSection.hardlink")}
            description={
              <>
                {t("settings.postProcessSection.hardlink.hint")}
                {!v.hardlink_possible && (
                  <>
                    {" "}
                    <span role="status">
                      {t("settings.postProcessSection.hardlink.notPossible", {
                        reason: v.hardlink_reason,
                      })}
                    </span>
                  </>
                )}
                {errors.hardlink && (
                  <>
                    {" "}
                    <span role="alert">{errors.hardlink}</span>
                  </>
                )}
              </>
            }
          >
            <Switch
              aria-label={t("settings.postProcessSection.hardlink")}
              checked={v.hardlink}
              disabled={!v.hardlink_possible && !v.hardlink}
              onChange={(e) => setV({ ...v, hardlink: e.target.checked })}
            />
          </SettingsRow>
        </SettingsSection>
      )}
      {only === "unpacking" && <UnpackingPolicy push={push} />}
      {only === "unpacking" && <PasswordSources push={push} />}
      {only === "unpacking" && (
        <p className="gz-set-note">
          {fillSlot(
            t("settings.postProcessSection.healthNote", { link: SLOT }),
            <a href="#/settings/storage">
              {t("settings.postProcessSection.healthNote.link")}
            </a>,
          )}
        </p>
      )}
    </>
  );
}
