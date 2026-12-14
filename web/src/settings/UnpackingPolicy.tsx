import { t } from "../i18n/index.ts";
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
  {
    value: "fail",
    get label() {
      return t("settings.unpackingPolicy.enc.fail");
    },
  },
  {
    value: "pause",
    get label() {
      return t("settings.unpackingPolicy.enc.pause");
    },
  },
  {
    value: "continue",
    get label() {
      return t("settings.unpackingPolicy.enc.continue");
    },
  },
];

/** What happens to a job that duplicates another one; categories may override it. */
export const DUPLICATE_ACTIONS = [
  {
    value: "refuse",
    get label() {
      return t("settings.unpackingPolicy.dup.refuse");
    },
  },
  {
    value: "allow",
    get label() {
      return t("settings.unpackingPolicy.dup.allow");
    },
  },
  {
    value: "pause",
    get label() {
      return t("settings.unpackingPolicy.dup.pause");
    },
  },
  {
    value: "fail",
    get label() {
      return t("settings.unpackingPolicy.dup.fail");
    },
  },
  {
    value: "backup",
    get label() {
      return t("settings.unpackingPolicy.dup.backup");
    },
  },
];

const modes = () => [
  { value: "off", label: t("settings.unpackingPolicy.mode.off") },
  { value: "block", label: t("settings.unpackingPolicy.mode.block") },
  { value: "allow", label: t("settings.unpackingPolicy.mode.allow") },
];

const unwantedActions = () => [
  { value: "pause", label: t("settings.unpackingPolicy.enc.pause") },
  { value: "fail", label: t("settings.unpackingPolicy.enc.fail") },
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
        what={t("settings.unpackingPolicy.what")}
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
        title: t("settings.unpackingPolicy.revealFailed"),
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
      if (n < 1 || n > 100) {
        errs.password_attempts = t("settings.unpackingPolicy.attemptsRule");
      }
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
            ? t("settings.unpackingPolicy.saved.passwords")
            : what === "duplicates"
              ? t("settings.unpackingPolicy.saved.duplicates")
              : t("settings.unpackingPolicy.saved.unwanted"),
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else {
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
      }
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
      aria-label={t("settings.unpackingPolicy.save.aria", { what: label })}
      disabled={busy !== ""}
      onClick={() => void save(what)}
    >
      {t("common.save")}
    </Button>
  );

  const count = v.password_count;
  const unwantedOff = v.unwanted_mode === "off";
  return (
    <>
      <SettingsSection
        title={t("settings.unpackingPolicy.enc.title")}
        description={t("settings.unpackingPolicy.enc.description")}
        footer={saveBtn(
          "passwords",
          t("settings.unpackingPolicy.section.passwords"),
        )}
      >
        <SettingsRow
          label={t("settings.unpackingPolicy.list")}
          description={
            count === 0
              ? t("settings.unpackingPolicy.list.none")
              : t("settings.unpackingPolicy.list.count", { count })
          }
        >
          {text === null && count > 0 && (
            <Button
              size="sm"
              variant="secondary"
              icon="eye"
              onClick={() => void reveal()}
            >
              {t("settings.unpackingPolicy.list.show")}
            </Button>
          )}
        </SettingsRow>
        {(text !== null || count === 0) && (
          <div className="gz-set-block">
            <Textarea
              mono
              rows={6}
              label={t("settings.unpackingPolicy.list.label")}
              aria-label={t("settings.unpackingPolicy.list.aria")}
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
          label={t("settings.unpackingPolicy.tries")}
          description={t("settings.unpackingPolicy.tries.hint")}
        >
          <div className="gz-set-w gz-set-w--120">
            <Input
              size="sm"
              mono
              value={tries}
              error={errors.password_attempts}
              aria-label={t("settings.unpackingPolicy.tries")}
              onChange={(e) => setTries(e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.unpackingPolicy.enc.when")}
          description={t("settings.unpackingPolicy.enc.when.hint")}
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label={t("settings.unpackingPolicy.enc.aria")}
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
        title={t("settings.unpackingPolicy.unw.title")}
        description={t("settings.unpackingPolicy.unw.description")}
        footer={saveBtn(
          "unwanted",
          t("settings.unpackingPolicy.section.unwanted"),
        )}
      >
        <SettingsRow
          label={t("settings.unpackingPolicy.unw.list")}
          description={t("settings.unpackingPolicy.unw.list.hint")}
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label={t("settings.unpackingPolicy.unw.mode.aria")}
              options={modes()}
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
            label={t("settings.unpackingPolicy.unw.extensions")}
            hint={
              errors.unwanted_extensions ??
              t("settings.unpackingPolicy.unw.extensions.hint")
            }
            placeholder={t(
              "settings.unpackingPolicy.unw.extensions.placeholder",
            )}
            value={v.unwanted_extensions}
            onChange={(list) => setV({ ...v, unwanted_extensions: list })}
          />
        </div>
        <SettingsRow
          label={t("settings.unpackingPolicy.unw.when")}
          description={
            unwantedOff
              ? t("settings.unpackingPolicy.unw.when.off")
              : t("settings.unpackingPolicy.unw.when.on")
          }
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label={t("settings.unpackingPolicy.unw.action.aria")}
              options={unwantedActions()}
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
        title={t("settings.unpackingPolicy.dup.title")}
        description={t("settings.unpackingPolicy.dup.description")}
        footer={saveBtn(
          "duplicates",
          t("settings.unpackingPolicy.section.duplicates"),
        )}
      >
        <SettingsRow
          label={t("settings.unpackingPolicy.dup.when")}
          description={t("settings.unpackingPolicy.dup.when.hint")}
        >
          <div className="gz-set-w gz-set-w--260">
            <Select
              size="sm"
              aria-label={t("settings.unpackingPolicy.dup.aria")}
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
