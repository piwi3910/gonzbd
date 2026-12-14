import { t } from "../i18n/index.ts";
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
  if (!m) return <p className="hint">{t("settings.appSection.qrTooLong")}</p>;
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
        push({ tone: "good", title: t("settings.appSection.install.started") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.appSection.install.failed"),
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
          title: t("settings.appSection.loadFailed"),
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
          title: t("settings.appSection.pushOn"),
          body: t("settings.appSection.pushOnBody", { device: d.device }),
        });
      } else {
        await disableOnThisDevice();
        push({ tone: "good", title: t("settings.appSection.pushOff") });
      }
    } catch (e) {
      push({
        tone: "bad",
        title: on
          ? t("settings.appSection.turnOnFailed")
          : t("settings.appSection.turnOffFailed"),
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
              title: t("settings.appSection.testSent", { count: r.sent }),
            }
          : {
              tone: "bad",
              title: t("settings.appSection.testPartial", {
                sent: r.sent,
                total: r.sent + r.failed,
              }),
              body: t("settings.appSection.testPartialBody"),
            },
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.appSection.testFailed"),
        body: errorText(e),
      });
    } finally {
      await load();
    }
  }

  async function removeDevice(d: PushDevice) {
    try {
      await api(`/api/v1/push/subscriptions/${d.id}`, { method: "DELETE" });
      if (d.id === thisId) await disableOnThisDevice().catch(() => undefined);
      push({
        tone: "good",
        title: t("settings.appSection.removed", { device: d.device }),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.appSection.removeFailed", { device: d.device }),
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
        title: p.start
          ? t("settings.appSection.quietSaved")
          : t("settings.appSection.quietOff"),
      });
    } catch (e) {
      setQuietErr(errorText(e));
    }
  }

  const n = devices?.length ?? 0;
  const names = devices?.map((d) => d.device).join(", ");
  const listed =
    devices === null
      ? t("common.loading")
      : n === 0
        ? t("settings.appSection.noDevice")
        : t("settings.appSection.devicesSubscribed", {
            count: n,
            names: names ?? "",
          });
  const description = why ? `${listed} ${why}` : listed;

  return (
    <>
      <SettingsSection
        title={t("settings.appSection.title")}
        description={t("settings.appSection.description")}
      >
        <SettingsRow
          label={t("settings.appSection.install")}
          description={
            install.installed
              ? t("settings.appSection.install.installed")
              : isIos()
                ? t("settings.appSection.install.ios")
                : install.canPrompt
                  ? t("settings.appSection.install.prompt")
                  : t("settings.appSection.install.hint")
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
                {t("settings.appSection.installButton")}
              </Button>
            )}
            <Button
              variant="secondary"
              size="sm"
              icon="smartphone"
              onClick={() => setQr(true)}
            >
              {t("settings.appSection.showQr")}
            </Button>
          </span>
        </SettingsRow>
        {!unavailable && (
          <>
            <SettingsRow
              label={t("settings.appSection.push")}
              description={description}
            >
              <span className="gz-chanrow__control">
                <Button
                  variant="secondary"
                  size="sm"
                  icon="send"
                  disabled={n === 0}
                  onClick={() => void test()}
                >
                  {t("settings.appSection.sendTest")}
                </Button>
                <Switch
                  aria-label={t("settings.appSection.pushAria")}
                  checked={!!thisId && !!devices?.some((d) => d.id === thisId)}
                  disabled={busy || !!why || devices === null}
                  onChange={(e) => void toggle(e.target.checked)}
                />
              </span>
            </SettingsRow>
            <SettingsRow
              label={t("settings.appSection.quiet")}
              description={t("settings.appSection.quiet.hint")}
            >
              <div
                className="gz-set-w"
                style={{ flex: "0 1 160px", width: 160 }}
              >
                <Input
                  size="sm"
                  mono
                  aria-label={t("settings.appSection.quiet")}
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
                label={
                  d.id === thisId
                    ? t("settings.appSection.thisDevice", { device: d.device })
                    : d.device
                }
                description={
                  <>
                    {d.endpoint_host}
                    {" · "}
                    {d.last_at
                      ? d.last_ok
                        ? t("settings.appSection.lastPush", {
                            time: formatClock(d.last_at),
                          })
                        : t("settings.appSection.lastPushFailed", {
                            error:
                              d.last_error ?? t("settings.appSection.noAnswer"),
                          })
                      : t("settings.appSection.noPushYet")}
                  </>
                }
              >
                <IconButton
                  icon="trash-2"
                  label={t("settings.appSection.removeDevice", {
                    device: d.device,
                  })}
                  onClick={() => void removeDevice(d)}
                />
              </SettingsRow>
            ))}
          </>
        )}
      </SettingsSection>
      {qr && (
        <Modal
          title={t("settings.appSection.install")}
          description={t("settings.appSection.qr.description")}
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
                {t("common.close")}
              </Button>
            </>
          }
        >
          <div className="gz-qr-box">
            <QrCode
              text={appAddress()}
              label={t("settings.appSection.qr.aria", {
                address: appAddress(),
              })}
            />
            <code className="gz-mono gz-qr-url">{appAddress()}</code>
            {!window.isSecureContext && (
              <p className="hint">{t("settings.appSection.notHttps")}</p>
            )}
          </div>
        </Modal>
      )}
    </>
  );
}
