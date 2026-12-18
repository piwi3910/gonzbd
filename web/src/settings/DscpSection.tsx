import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import {
  Badge,
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import {
  DSCP_NAMES,
  dscpClassHint,
  dscpClassLabel,
  dscpEffectLabel,
  validDscpNumber,
  type DscpClassId,
  type DscpSettings,
} from "./dscp.ts";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import "./instance.css";

const NUMBER = "number";
const NONE = "";

const isName = (v: string) => DSCP_NAMES.some((n) => n.name === v);

/** Whether a stored value is a number without a name, which the menu shows as "number". */
const isOddNumber = (v: string) => v !== NONE && !isName(v);

/** What the menu shows: a name, "not marked", or the number entry. */
function menuValue(v: string, numeric: boolean): string {
  if (numeric) return NUMBER;
  return v === NONE || isName(v) ? v : NUMBER;
}

/**
 * Traffic marking (DSCP) per traffic class, Settings -> Network (GONZBD-258).
 * Off until switched on; the classes it marks are the sockets gonzbd opens or
 * accepts, and what each class did is shown beside it.
 */
export function DscpSection({ push }: { push: Push }) {
  const d = useLoad<DscpSettings>("/api/v1/settings/network/dscp");
  const [enabledEdit, setEnabled] = useState<boolean | null>(null);
  const [values, setValues] = useState<Record<string, string>>({});
  // A class whose menu is on "number" stays there while the number is being typed, also when it is empty.
  const [numeric, setNumeric] = useState<Record<string, boolean>>({});
  const [busy, setBusy] = useState(false);
  const [bad, setBad] = useState<Record<string, string>>({});
  const edited = useRef(false);

  const data = d.data;
  useEffect(() => {
    if (!data || edited.current) return;
    setEnabled(data.enabled);
    setValues(Object.fromEntries(data.classes.map((c) => [c.class, c.dscp])));
    setNumeric(
      Object.fromEntries(
        data.classes.map((c) => [c.class, isOddNumber(c.dscp)]),
      ),
    );
  }, [data]);

  if (!data) {
    return (
      <SettingsSection
        title={t("dscp.title")}
        description={t("dscp.description")}
      >
        <SettingsRow label={t("dscp.enable")}>
          <span className="gz-set-mono">
            {d.loading ? "…" : (d.error || t("dscp.loadFailed")).slice(0, 120)}
          </span>
        </SettingsRow>
      </SettingsSection>
    );
  }

  const loaded: DscpSettings = data;
  const enabled = enabledEdit ?? loaded.enabled;
  const set = (id: DscpClassId, v: string) => {
    edited.current = true;
    setValues((cur) => ({ ...cur, [id]: v }));
    setBad((cur) =>
      Object.fromEntries(Object.entries(cur).filter(([k]) => k !== id)),
    );
  };

  async function save() {
    const errs: Record<string, string> = {};
    for (const c of loaded.classes) {
      const v = values[c.class] ?? c.dscp;
      if (
        menuValue(v, numeric[c.class] ?? isOddNumber(c.dscp)) === NUMBER &&
        !validDscpNumber(v)
      )
        errs[c.class] = t("dscp.number.invalid");
    }
    setBad(errs);
    if (Object.keys(errs).length > 0) return;
    setBusy(true);
    try {
      const next = await api<DscpSettings>("/api/v1/settings/network/dscp", {
        method: "PUT",
        body: {
          enabled,
          classes: Object.fromEntries(
            loaded.classes.map((c) => [c.class, values[c.class] ?? c.dscp]),
          ),
        },
      });
      edited.current = false;
      d.set(next);
      setEnabled(next.enabled);
      setValues(Object.fromEntries(next.classes.map((c) => [c.class, c.dscp])));
      setNumeric(
        Object.fromEntries(
          next.classes.map((c) => [c.class, isOddNumber(c.dscp)]),
        ),
      );
      push({ tone: "good", title: t("dscp.saved") });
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
      title={t("dscp.title")}
      description={t("dscp.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={busy}
          onClick={() => void save()}
        >
          {t("dscp.save")}
        </Button>
      }
      footerNote={t("dscp.footerNote")}
    >
      <SettingsRow label={t("dscp.enable")} description={t("dscp.enable.hint")}>
        <Switch
          aria-label={t("dscp.enable")}
          checked={enabled}
          onChange={(e) => {
            edited.current = true;
            setEnabled(e.target.checked);
          }}
        />
      </SettingsRow>
      {data.classes.map((c) => {
        const v = values[c.class] ?? c.dscp;
        const menu = menuValue(v, numeric[c.class] ?? isOddNumber(c.dscp));
        const label = dscpClassLabel(c.class);
        const status = dscpEffectLabel({
          ...c,
          on: enabled && c.on && data.enabled,
        });
        return (
          <SettingsRow
            key={c.class}
            label={label}
            description={
              <>
                {dscpClassHint(c.class)}
                {c.effect === "refused" && c.error ? (
                  <>
                    {" "}
                    <strong data-testid={`dscp-error-${c.class}`}>
                      {t("dscp.refused.detail", { error: c.error })}
                    </strong>
                  </>
                ) : null}
              </>
            }
          >
            <div
              className="gz-set-w--path"
              style={{ display: "flex", gap: 8, alignItems: "center" }}
            >
              <Select
                size="sm"
                aria-label={label}
                disabled={!enabled}
                value={menu}
                options={[
                  { value: NONE, label: t("dscp.value.none") },
                  ...DSCP_NAMES.map((n) => ({
                    value: n.name,
                    label: `${n.name} (${n.value})`,
                  })),
                  { value: NUMBER, label: t("dscp.value.number") },
                ]}
                onChange={(e) => {
                  const m = e.target.value;
                  // Picking "number" keeps the number of the name that was shown.
                  setNumeric((cur) => ({ ...cur, [c.class]: m === NUMBER }));
                  if (m === NUMBER) {
                    const cur = DSCP_NAMES.find((n) => n.name === v);
                    set(c.class, cur ? String(cur.value) : "0");
                  } else set(c.class, m);
                }}
              />
              {menu === NUMBER && (
                <Input
                  size="sm"
                  mono
                  inputMode="numeric"
                  aria-label={t("dscp.number.aria", { class: label })}
                  disabled={!enabled}
                  value={v}
                  error={bad[c.class]}
                  onChange={(e) => set(c.class, e.target.value.trim())}
                />
              )}
              <Badge tone={status.tone} dot>
                {status.text}
              </Badge>
            </div>
          </SettingsRow>
        );
      })}
    </SettingsSection>
  );
}
