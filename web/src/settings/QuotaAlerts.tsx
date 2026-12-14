import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { errorText } from "./helpers.ts";

interface QuotaAlertSettings {
  enabled: boolean;
  thresholds: number[];
}

/** "75, 90, 100" to [75, 90, 100]; null when a part is not a whole percent. */
export function parseThresholds(text: string): number[] | null {
  const parts = text
    .split(/[\s,;]+/)
    .map((p) => p.replace(/%$/, ""))
    .filter((p) => p !== "");
  if (parts.length === 0 || parts.length > 6) return null;
  const out: number[] = [];
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p)) return null;
    const n = Number(p);
    if (n < 1 || n > 100) return null;
    out.push(n);
  }
  return [...new Set(out)].sort((a, b) => a - b);
}

/**
 * When a server's quota raises an alert (GONZBD-184): once per quota period at
 * each percentage, as the event "Server quota" the channels can subscribe to.
 */
export function QuotaAlerts() {
  const [saved, setSaved] = useState<QuotaAlertSettings | null>(null);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<QuotaAlertSettings>("/api/v1/notifications/quota-alerts").then(
      (r) => {
        setSaved(r);
        setText(r.thresholds.join(", "));
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
  }, []);

  async function put(next: QuotaAlertSettings, message: string) {
    setNote("");
    try {
      const r = await api<QuotaAlertSettings>(
        "/api/v1/notifications/quota-alerts",
        { method: "PUT", body: next },
      );
      setSaved(r);
      setText(r.thresholds.join(", "));
      setError("");
      setNote(message);
    } catch (e) {
      setError(errorText(e));
    }
  }

  const parsed = parseThresholds(text);
  const dirty =
    saved !== null &&
    parsed !== null &&
    parsed.join(",") !== saved.thresholds.join(",");

  if (unavailable) return null;
  return (
    <div id="quota-alerts" className="gz-notifications">
      <SettingsSection
        title="Quota alerts"
        description="Tell me when a server's quota runs down"
        footerNote="Each alert is sent once per quota period. Channels choose whether they hear about it with the event Server quota."
      >
        {error && (
          <Alert tone="bad" title="Quota alerts">
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {saved === null && !error && <p className="hint">Loading…</p>}
        {saved && (
          <>
            <SettingsRow
              label="Alert as a quota runs down"
              description="Turn off to stop every quota alert; the percentages are kept"
            >
              <Switch
                aria-label="Quota alerts enabled"
                checked={saved.enabled}
                onChange={(e) =>
                  void put(
                    { ...saved, enabled: e.target.checked },
                    e.target.checked
                      ? "Quota alerts are on."
                      : "Quota alerts are off.",
                  )
                }
              />
            </SettingsRow>
            <SettingsRow
              label="Alert at"
              description="Percent of a server's quota, separated by commas (1 to 100, up to six)"
            >
              <div className="gz-chanrow__control">
                <Input
                  aria-label="Alert percentages"
                  mono
                  value={text}
                  disabled={!saved.enabled}
                  error={
                    parsed === null
                      ? "Enter whole percentages from 1 to 100"
                      : undefined
                  }
                  onChange={(e) => setText(e.target.value)}
                />
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={!saved.enabled || !dirty}
                  onClick={() =>
                    parsed &&
                    void put(
                      { ...saved, thresholds: parsed },
                      "Quota alert percentages saved.",
                    )
                  }
                >
                  Save
                </Button>
              </div>
            </SettingsRow>
          </>
        )}
      </SettingsSection>
    </div>
  );
}
