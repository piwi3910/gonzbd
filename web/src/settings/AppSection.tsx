import { useCallback, useEffect, useMemo, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Button,
  IconButton,
  Input,
  Modal,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  currentSubscription,
  disableOnThisDevice,
  enableOnThisDevice,
  pushUnsupported,
  subscriptionId,
} from "./push.ts";
import { isIos, promptInstall, useInstallState } from "../pwa/install.ts";
import { qrMatrix } from "./qr.ts";
import {
  parseQuiet,
  quietText,
  type PushDevice,
  type PushSettings,
} from "./webhooks.ts";

/** The address of the app without the route: what a phone should open. */
const appAddress = () => window.location.href.split("#")[0] ?? "";

/** A QR code, dark on white so a phone camera reads it in either theme. */
export function QrCode({ text, label }: { text: string; label: string }) {
  const m = useMemo(() => {
    try {
      return qrMatrix(text);
    } catch {
      return null;
    }
  }, [text]);
  if (!m) return <p className="hint">The address is too long for a QR code.</p>;
  const quiet = 4;
  const size = m.length + quiet * 2;
  let d = "";
  m.forEach((row, y) =>
    row.forEach((dark, x) => {
      if (dark) d += `M${x + quiet} ${y + quiet}h1v1h-1z`;
    }),
  );
  return (
    <svg
      role="img"
      aria-label={label}
      viewBox={`0 0 ${size} ${size}`}
      className="gz-qr"
      shapeRendering="crispEdges"
    >
      <rect width={size} height={size} fill="#fff" />
      <path d={d} fill="#000" />
    </svg>
  );
}

/** Phone and desktop app: install from the browser, push notifications, quiet hours. */
export function AppSection({ push }: { push: Push }) {
  const [devices, setDevices] = useState<PushDevice[] | null>(null);
  const [settings, setSettings] = useState<PushSettings | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [thisId, setThisId] = useState("");
  const [busy, setBusy] = useState(false);
  const [quiet, setQuiet] = useState("");
  const [quietErr, setQuietErr] = useState("");
  const [qr, setQr] = useState(false);
  const why = pushUnsupported();
  const install = useInstallState();

  async function installApp() {
    try {
      if (await promptInstall())
        push({ tone: "good", title: "gonzbd is being installed" });
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not install the app",
        body: errorText(e),
      });
    }
  }

  const load = useCallback(async () => {
    try {
      const [subs, st] = await Promise.all([
        api<{ subscriptions: PushDevice[] }>("/api/v1/push/subscriptions"),
        api<PushSettings>("/api/v1/push/settings"),
      ]);
      setDevices(subs.subscriptions);
      setSettings(st);
      setQuiet(quietText(st));
      const sub = await currentSubscription().catch(() => null);
      setThisId(sub ? await subscriptionId(sub.endpoint) : "");
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else
        push({
          tone: "bad",
          title: "Could not load the push settings",
          body: errorText(e),
        });
    }
  }, [push]);
  useEffect(() => {
    void load();
  }, [load]);

  async function toggle(on: boolean) {
    setBusy(true);
    try {
      if (on) {
        const d = await enableOnThisDevice();
        push({
          tone: "good",
          title: "Push is on for this device",
          body: `${d.device} will get notifications.`,
        });
      } else {
        await disableOnThisDevice();
        push({ tone: "good", title: "Push is off for this device" });
      }
    } catch (e) {
      push({
        tone: "bad",
        title: on ? "Could not turn push on" : "Could not turn push off",
        body: errorText(e),
      });
    } finally {
      setBusy(false);
      await load();
    }
  }

  async function test() {
    try {
      const r = await api<{ sent: number; failed: number }>(
        "/api/v1/push/test",
        {
          method: "POST",
        },
      );
      push(
        r.failed === 0
          ? {
              tone: "good",
              title: `Test sent to ${r.sent} device${r.sent === 1 ? "" : "s"}`,
            }
          : {
              tone: "bad",
              title: `Test reached ${r.sent} of ${r.sent + r.failed} devices`,
              body: "A device that stays unreachable is removed once its push service says it expired.",
            },
      );
    } catch (e) {
      push({ tone: "bad", title: "The test push failed", body: errorText(e) });
    } finally {
      await load();
    }
  }

  async function removeDevice(d: PushDevice) {
    try {
      await api(`/api/v1/push/subscriptions/${d.id}`, { method: "DELETE" });
      if (d.id === thisId) await disableOnThisDevice().catch(() => undefined);
      push({ tone: "good", title: `${d.device} removed` });
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not remove ${d.device}`,
        body: errorText(e),
      });
    } finally {
      await load();
    }
  }

  async function saveQuiet() {
    if (!settings || quiet.trim() === quietText(settings)) return;
    const p = parseQuiet(quiet);
    if ("error" in p) {
      setQuietErr(p.error);
      return;
    }
    setQuietErr("");
    try {
      const st = await api<PushSettings>("/api/v1/push/settings", {
        method: "PUT",
        body: {
          quiet_start: p.start,
          quiet_end: p.end,
          tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
        },
      });
      setSettings(st);
      setQuiet(quietText(st));
      push({
        tone: "good",
        title: p.start ? "Quiet hours saved" : "Quiet hours turned off",
      });
    } catch (e) {
      setQuietErr(errorText(e));
    }
  }

  const n = devices?.length ?? 0;
  const names = devices?.map((d) => d.device).join(", ");
  const listed =
    devices === null
      ? "Loading…"
      : n === 0
        ? "No device is subscribed. Turn it on to get notifications here."
        : `${n} device${n === 1 ? "" : "s"} subscribed · ${names}`;
  const description = why ? `${listed} ${why}` : listed;

  return (
    <>
      <SettingsSection
        title="Phone and desktop app"
        description="Install gonzbd from the browser; no app store"
      >
        <SettingsRow
          label="Install as app"
          description={
            install.installed
              ? "gonzbd is installed on this device"
              : isIos()
                ? "Tap Share in Safari, then choose Add to Home Screen"
                : install.canPrompt
                  ? "Adds gonzbd to this device's apps, with its own window"
                  : "Open this page on your phone and choose Add to Home Screen"
          }
        >
          <span className="gz-chanrow__control">
            {install.canPrompt && !install.installed && (
              <Button
                variant="primary"
                size="sm"
                icon="download"
                onClick={() => void installApp()}
              >
                Install app
              </Button>
            )}
            <Button
              variant="secondary"
              size="sm"
              icon="smartphone"
              onClick={() => setQr(true)}
            >
              Show QR code
            </Button>
          </span>
        </SettingsRow>
        {!unavailable && (
          <>
            <SettingsRow label="Push notifications" description={description}>
              <span className="gz-chanrow__control">
                <Button
                  variant="secondary"
                  size="sm"
                  icon="send"
                  disabled={n === 0}
                  onClick={() => void test()}
                >
                  Send test
                </Button>
                <Switch
                  aria-label="Push"
                  checked={!!thisId && !!devices?.some((d) => d.id === thisId)}
                  disabled={busy || !!why || devices === null}
                  onChange={(e) => void toggle(e.target.checked)}
                />
              </span>
            </SettingsRow>
            <SettingsRow
              label="Quiet hours"
              description="No push between these times, except failures"
            >
              <div
                className="gz-set-w"
                style={{ flex: "0 1 160px", width: 160 }}
              >
                <Input
                  size="sm"
                  mono
                  aria-label="Quiet hours"
                  placeholder="23:00–07:00"
                  value={quiet}
                  error={quietErr || undefined}
                  disabled={!settings}
                  onChange={(e) => setQuiet(e.target.value)}
                  onBlur={() => void saveQuiet()}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") void saveQuiet();
                  }}
                />
              </div>
            </SettingsRow>
            {devices?.map((d) => (
              <SettingsRow
                key={d.id}
                label={d.device + (d.id === thisId ? " (this device)" : "")}
                description={
                  <>
                    {d.endpoint_host}
                    {" · "}
                    {d.last_at
                      ? d.last_ok
                        ? `last push ${formatClock(d.last_at)}`
                        : `last push failed: ${d.last_error ?? "no answer"}`
                      : "no push sent yet"}
                  </>
                }
              >
                <IconButton
                  icon="trash-2"
                  label={`Remove ${d.device}`}
                  onClick={() => void removeDevice(d)}
                />
              </SettingsRow>
            ))}
          </>
        )}
      </SettingsSection>
      {qr && (
        <Modal
          title="Install as app"
          description="Scan this with your phone's camera, then choose Add to Home Screen."
          onClose={() => setQr(false)}
          width={380}
          actions={
            <>
              <span className="gz-grow" />
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setQr(false)}
              >
                Close
              </Button>
            </>
          }
        >
          <div className="gz-qr-box">
            <QrCode text={appAddress()} label={`QR code for ${appAddress()}`} />
            <code className="gz-mono gz-qr-url">{appAddress()}</code>
            {!window.isSecureContext && (
              <p className="hint">
                This address is not HTTPS, so a phone installs it as a bookmark
                and cannot receive push. Open gonzbd over HTTPS for the full
                app.
              </p>
            )}
          </div>
        </Modal>
      )}
    </>
  );
}
