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
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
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

const ACTIONS = [
  { value: "fail", label: "Fail early and report it through the API" },
  { value: "pause", label: "Pause and ask me" },
  { value: "download", label: "Download anyway" },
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
        what="post-processing settings"
      />
    );
  }

  async function save() {
    if (!v) return;
    const r = parsePercent(rate);
    const t = parsePercent(threshold);
    const errs: Record<string, string> = {};
    if (only !== "unpacking" && (r === null || r < 0.001 || r > 1))
      errs.sample_rate = "Enter a share from 0.1% to 100%.";
    if (only !== "unpacking" && (t === null || t > 1))
      errs.fail_early_threshold = "Enter 0% to 100%.";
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
              only === "unpacking" ? v.fail_early_threshold : t,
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
      push({ tone: "good", title: "Post-processing settings saved" });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  const footerFor = (what: string) => (
    <Button
      size="sm"
      icon="check"
      aria-label={`Save ${what}`}
      disabled={busy}
      onClick={() => void save()}
    >
      Save
    </Button>
  );

  return (
    <>
      {only !== "unpacking" && (
        <SettingsSection
          title="Health check before download"
          description="Asks each server whether a sample of articles exists before spending bandwidth"
          footer={footerFor("health check")}
        >
          <SettingsRow
            label="Check new jobs"
            description={`Samples ${percent(v.sample_rate)} of articles, at least ${v.sample_min}, on every enabled server`}
          >
            <Switch
              aria-label="Health check"
              checked={v.health_check_on_intake}
              onChange={(e) =>
                setV({ ...v, health_check_on_intake: e.target.checked })
              }
            />
          </SettingsRow>
          <SettingsRow
            label="Sample size"
            description="Share of a job's articles to ask about"
          >
            <div className="gz-set-w gz-set-w--120">
              <Input
                size="sm"
                mono
                value={rate}
                error={errors.sample_rate}
                aria-label="Sample size"
                onChange={(e) => setRate(e.target.value)}
              />
            </div>
          </SettingsRow>
          <SettingsRow
            label="When a job looks incomplete"
            description="Below the repairable threshold even with par2"
          >
            <div className="gz-set-w gz-set-w--240">
              <Select
                size="sm"
                aria-label="Incomplete action"
                options={ACTIONS}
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
            label="Fail early threshold"
            description="Report failure through the API right away"
          >
            <div className="gz-set-w gz-set-w--120">
              <Input
                size="sm"
                mono
                value={threshold}
                error={errors.fail_early_threshold}
                aria-label="Threshold"
                onChange={(e) => setThreshold(e.target.value)}
              />
            </div>
          </SettingsRow>
        </SettingsSection>
      )}
      {only !== "health" && (
        <SettingsSection
          title="Unpacking"
          description="Categories can override this on the Storage and categories pane"
          footer={footerFor("unpacking")}
        >
          <SettingsRow
            label="Direct unpack by default"
            description="Extract archives while the rest downloads; finishes sooner on large jobs, uses more disk I/O"
          >
            <Switch
              aria-label="Direct unpack by default"
              checked={v.direct_unpack}
              onChange={(e) => setV({ ...v, direct_unpack: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label="Rename obfuscated files"
            description="Gives files with hash-like names their real name from the archive headers, the NZB subject or the file type, and names the largest media file after the job. Every rename is listed in the job's log"
          >
            <Switch
              aria-label="Rename obfuscated files"
              checked={v.deobfuscate}
              onChange={(e) => setV({ ...v, deobfuscate: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label="Leave these extensions alone"
            description="Files with these extensions are never renamed to the job name, for example .iso .avi"
          >
            <div className="gz-set-w gz-set-w--240">
              <Input
                size="sm"
                mono
                value={v.deobfuscate_skip_ext}
                error={errors.deobfuscate_skip_ext}
                placeholder=".iso .avi"
                aria-label="Extensions to leave alone"
                disabled={!v.deobfuscate}
                onChange={(e) =>
                  setV({ ...v, deobfuscate_skip_ext: e.target.value })
                }
              />
            </div>
          </SettingsRow>
          <SettingsRow
            label="Remove sample files"
            description="Deletes files named sample or proof that are far smaller than the main video, and the folders that leaves empty. Files that are not part of the job are never touched"
          >
            <Switch
              aria-label="Remove sample files"
              checked={v.remove_samples}
              onChange={(e) => setV({ ...v, remove_samples: e.target.checked })}
            />
          </SettingsRow>
          <SettingsRow
            label="Hard-link finished files while downloading"
            description={
              <>
                A file that is complete and verified (not an archive or a PAR2
                file) is linked into the job&apos;s folder in Complete as soon
                as it is done. The final output keeps the links; if the job
                fails they are removed again. Needs Incomplete and Complete on
                one filesystem.
                {!v.hardlink_possible && (
                  <>
                    {" "}
                    <span role="status">
                      Not possible now: {v.hardlink_reason}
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
              aria-label="Hard-link finished files while downloading"
              checked={v.hardlink}
              disabled={!v.hardlink_possible && !v.hardlink}
              onChange={(e) => setV({ ...v, hardlink: e.target.checked })}
            />
          </SettingsRow>
        </SettingsSection>
      )}
      {only === "unpacking" && <UnpackingPolicy push={push} />}
      {only === "unpacking" && (
        <p className="gz-set-note">
          Health check settings are in{" "}
          <a href="#/settings/storage">Storage and categories</a>.
        </p>
      )}
    </>
  );
}
