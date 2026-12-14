import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  TagInput,
  Textarea,
} from "../ds/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import type { PostProcessSettings } from "./PostProcessSection.tsx";

/** What happens to an archive no password opens; categories may override it. */
export const ENCRYPTED_ACTIONS = [
  { value: "fail", label: "Fail the job" },
  { value: "pause", label: "Pause and ask me" },
  { value: "continue", label: "Continue, publish the archive as it is" },
];

/** What happens to a job that duplicates another one; categories may override it. */
export const DUPLICATE_ACTIONS = [
  {
    value: "refuse",
    label: "Refuse an exact copy, add a similar release",
  },
  { value: "allow", label: "Add it with a note" },
  { value: "pause", label: "Add it paused and ask me" },
  { value: "fail", label: "Add it as failed" },
  { value: "backup", label: "Keep it as a backup" },
];

const MODES = [
  { value: "off", label: "Off" },
  { value: "block", label: "Block the listed extensions" },
  { value: "allow", label: "Allow only the listed extensions" },
];

const UNWANTED_ACTIONS = [
  { value: "pause", label: "Pause and ask me" },
  { value: "fail", label: "Fail the job" },
];

/** One password per line, as the textarea shows them. */
export const toLines = (list: string[]) => list.join("\n");

/** The passwords of a textarea: a line each, blank lines dropped. */
export const fromLines = (text: string) =>
  text.split("\n").filter((l) => l.trim() !== "");

/** The password list with the encrypted archive action, and the unwanted extensions (Post-processing pane). */
export function UnpackingPolicy({ push }: { push: Push }) {
  const pp = useLoad<PostProcessSettings>("/api/v1/settings/postprocess");
  const [v, setV] = useState<PostProcessSettings | null>(null);
  const [text, setText] = useState<string | null>(null); // null: the list is untouched and hidden
  const [tries, setTries] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState("");

  const data = pp.data;
  useEffect(() => {
    if (!data) return;
    setV(data);
    setTries(String(data.password_attempts));
  }, [data]);

  if (!v) {
    return (
      <LoadState
        loading={pp.loading}
        error={pp.error}
        onRetry={pp.reload}
        what="unpacking settings"
      />
    );
  }

  async function reveal() {
    try {
      const r = await api<{ passwords: string[] }>(
        "/api/v1/settings/postprocess/passwords",
      );
      setText(toLines(r.passwords));
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not show the list",
        body: errorText(e),
      });
    }
  }

  async function save(what: "passwords" | "unwanted" | "duplicates") {
    if (!v) return;
    const body: Record<string, unknown> =
      what === "passwords"
        ? { encrypted_action: v.encrypted_action }
        : what === "duplicates"
          ? { duplicate_action: v.duplicate_action }
          : {
              unwanted_mode: v.unwanted_mode,
              unwanted_extensions: v.unwanted_extensions,
              unwanted_action: v.unwanted_action,
            };
    const errs: Record<string, string> = {};
    if (what === "passwords") {
      const n = /^\d+$/.test(tries.trim()) ? Number(tries) : 0;
      if (n < 1 || n > 100)
        errs.password_attempts = "Enter a number from 1 to 100.";
      body.password_attempts = n;
      if (text !== null) body.passwords = fromLines(text);
    }
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    setBusy(what);
    try {
      const next = await api<PostProcessSettings>(
        "/api/v1/settings/postprocess",
        { method: "PUT", body },
      );
      pp.set(next);
      setText(null);
      push({
        tone: "good",
        title:
          what === "passwords"
            ? "Password settings saved"
            : what === "duplicates"
              ? "Duplicate handling saved"
              : "Unwanted file settings saved",
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy("");
    }
  }

  const saveBtn = (
    what: "passwords" | "unwanted" | "duplicates",
    label: string,
  ) => (
    <Button
      size="sm"
      icon="check"
      aria-label={`Save ${label}`}
      disabled={busy !== ""}
      onClick={() => void save(what)}
    >
      Save
    </Button>
  );

  const count = v.password_count;
  const unwantedOff = v.unwanted_mode === "off";
  return (
    <>
      <SettingsSection
        title="Encrypted archives"
        description="Passwords from the job, then from your list, are tried in order; the one that works is kept on the job"
        footer={saveBtn("passwords", "encrypted archive settings")}
      >
        <SettingsRow
          label="Password list"
          description={
            count === 0
              ? "No passwords stored. One per line; stored as a secret and sealed in backups"
              : `${count} ${count === 1 ? "password" : "passwords"} stored as a secret and sealed in backups; showing the list is recorded in the audit log`
          }
        >
          {text === null && count > 0 && (
            <Button
              size="sm"
              variant="secondary"
              icon="eye"
              onClick={() => void reveal()}
            >
              Show and edit
            </Button>
          )}
        </SettingsRow>
        {(text !== null || count === 0) && (
          <div className="gz-set-block">
            <Textarea
              mono
              rows={6}
              label="Passwords, one per line"
              aria-label="Passwords"
              spellCheck={false}
              autoComplete="off"
              value={text ?? ""}
              error={errors.passwords}
              placeholder={"hunter2\nsecond-password"}
              onChange={(e) => setText(e.target.value)}
            />
          </div>
        )}
        <SettingsRow
          label="Passwords tried per archive"
          description="Stops after this many from the list; the job's own password is not counted"
        >
          <div className="gz-set-w gz-set-w--120">
            <Input
              size="sm"
              mono
              value={tries}
              error={errors.password_attempts}
              aria-label="Passwords tried per archive"
              onChange={(e) => setTries(e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label="When no password opens an archive"
          description="Categories can choose their own on the Storage and categories pane. Failed jobs get the reason encrypted_no_password"
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label="Encrypted archive action"
              options={ENCRYPTED_ACTIONS}
              value={v.encrypted_action}
              onChange={(e) =>
                setV({
                  ...v,
                  encrypted_action: e.target
                    .value as PostProcessSettings["encrypted_action"],
                })
              }
            />
          </div>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title="Unwanted files"
        description="Checked against the file names of an NZB when the job is added, and again against everything extracted from its archives"
        footer={saveBtn("unwanted", "unwanted file settings")}
      >
        <SettingsRow
          label="Extension list"
          description="Block refuses files with a listed extension; allow refuses every file without one"
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label="Unwanted extension mode"
              options={MODES}
              value={v.unwanted_mode}
              onChange={(e) =>
                setV({
                  ...v,
                  unwanted_mode: e.target
                    .value as PostProcessSettings["unwanted_mode"],
                })
              }
            />
          </div>
        </SettingsRow>
        <div className="gz-set-block">
          <TagInput
            mono
            label="Extensions"
            hint={
              errors.unwanted_extensions ??
              "Without the dot, any case; * and ? are wildcards, such as exe, scr or r??. PAR2 files are never checked"
            }
            placeholder="exe, *.scr, r??"
            value={v.unwanted_extensions}
            onChange={(t) => setV({ ...v, unwanted_extensions: t })}
          />
        </div>
        <SettingsRow
          label="When a file is unwanted"
          description={
            unwantedOff
              ? "Has no effect while the list is off"
              : "The reason shows on the job. Resuming a paused job accepts the file"
          }
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label="Unwanted file action"
              options={UNWANTED_ACTIONS}
              value={v.unwanted_action}
              onChange={(e) =>
                setV({
                  ...v,
                  unwanted_action: e.target
                    .value as PostProcessSettings["unwanted_action"],
                })
              }
            />
          </div>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title="Duplicates"
        description="A job is a duplicate of one that is not failed or cancelled when it is the same NZB or the same name and size, and, unless refused, when it is the same movie (title and year) or episode (series, season and episode, or air date). A PROPER or REPACK passes once"
        footer={saveBtn("duplicates", "duplicate handling")}
      >
        <SettingsRow
          label="When a job is a duplicate"
          description="Categories can choose their own on the Storage and categories pane. The reason and the original show on the job. A backup starts when the original fails. Apps that add jobs through the SABnzbd API get the same treatment"
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label="Duplicate action"
              options={DUPLICATE_ACTIONS}
              value={v.duplicate_action}
              onChange={(e) =>
                setV({
                  ...v,
                  duplicate_action: e.target
                    .value as PostProcessSettings["duplicate_action"],
                })
              }
            />
          </div>
        </SettingsRow>
      </SettingsSection>
    </>
  );
}
