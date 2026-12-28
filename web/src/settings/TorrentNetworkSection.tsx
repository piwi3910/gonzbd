import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";

interface Iface {
  name: string;
  up: boolean;
  addresses: string[];
}

interface Net {
  mode: "direct" | "interface" | "socks5";
  interface: string;
  proxy: string;
  port_mapping: boolean;
  port: number;
  port_check_url: string;
  port_check_host: string;
  port_check_confirmed: boolean;
  port_provisioned?: boolean;
  interfaces: Iface[];
  status: {
    state: "direct" | "up" | "down";
    reason?: string;
    route?: string;
    running: boolean;
  };
}

interface PortCheck {
  port: number;
  result: string;
  inbound_seen: number;
}

interface ExternalCheck {
  port: number;
  result: "open" | "closed" | "not_tested";
  reason?: string;
  detail?: string;
  address?: string;
  host: string;
}

const DEFAULT_CHECK_URL = "https://ifconfig.co/port/{port}";

const REASON_KEYS = {
  socks5: "settings.torrentNet.external.reason.socks5",
  path_down: "settings.torrentNet.external.reason.path_down",
  not_running: "settings.torrentNet.external.reason.not_running",
  bad_url: "settings.torrentNet.external.reason.bad_url",
  unreached: "settings.torrentNet.external.reason.unreached",
  bad_answer: "settings.torrentNet.external.reason.bad_answer",
} as const;

const PROXY_EXAMPLE = ["socks5://user", "password@host:1080"].join(":");

const CHECK_KEYS: Record<string, string> = {
  listening: "settings.torrentNet.check.listening",
  free: "settings.torrentNet.check.free",
  in_use: "settings.torrentNet.check.in_use",
  no_listener: "settings.torrentNet.check.no_listener",
  path_down: "settings.torrentNet.check.path_down",
  cannot_bind: "settings.torrentNet.check.cannot_bind",
};

/**
 * Where torrent traffic leaves from (GONZBD-230): the default route, a network interface such as a
 * VPN, or a SOCKS5 proxy; the state of the kill switch; the listening port with a local check.
 */
export function TorrentNetworkSection({ push }: { push: Push }) {
  const [net, setNet] = useState<Net | null>(null);
  const [mode, setMode] = useState<Net["mode"]>("direct");
  const [iface, setIface] = useState("");
  const [proxy, setProxy] = useState("");
  const [mapping, setMapping] = useState(false);
  const [port, setPort] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [unavailable, setUnavailable] = useState(false);
  const [check, setCheck] = useState<PortCheck | null>(null);
  const [checkUrl, setCheckUrl] = useState("");
  const [ext, setExt] = useState<ExternalCheck | null>(null);
  const [asking, setAsking] = useState(false);
  const [testing, setTesting] = useState(false);

  const load = useCallback(
    (fill: boolean) =>
      api<Net>("/api/v1/settings/torrent-network").then(
        (r) => {
          setNet(r);
          if (fill) {
            setMode(r.mode);
            setIface(r.interface);
            setProxy(r.proxy);
            setMapping(r.port_mapping);
            setPort(String(r.port));
            setCheckUrl(r.port_check_url ?? "");
          }
        },
        (e: unknown) => {
          if (e instanceof ApiError && (e.status === 404 || e.status === 501))
            setUnavailable(true);
          else if (fill)
            push({
              tone: "bad",
              title: t("settings.downloadsPane.couldNotLoad"),
              body: errorText(e),
            });
        },
      ),
    [push],
  );
  useEffect(() => {
    void load(true);
    const id = setInterval(() => void load(false), 5000);
    return () => clearInterval(id);
  }, [load]);

  async function save() {
    const n = Number(port);
    if (!Number.isInteger(n) || n < 1024 || n > 65535) {
      setErrors({ port: t("settings.torrentNet.port.hint") });
      return;
    }
    setErrors({});
    try {
      const r = await api<Net>("/api/v1/settings/torrent-network", {
        method: "PUT",
        body: {
          mode,
          interface: iface,
          proxy,
          port_mapping: mapping,
          ...(net?.port_provisioned ? {} : { port: n }),
          port_check_url: checkUrl.trim(),
        },
      });
      setNet(r);
      setCheckUrl(r.port_check_url);
      setProxy(r.proxy);
      push({ tone: "good", title: t("settings.torrentNet.saved") });
    } catch (e) {
      const f = errorField(e);
      if (
        f === "interface" ||
        f === "proxy" ||
        f === "port" ||
        f === "mode" ||
        f === "port_check_url"
      )
        setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    }
  }

  async function runCheck() {
    try {
      setCheck(
        await api<PortCheck>("/api/v1/settings/torrent-network/check", {
          method: "POST",
        }),
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.torrentNet.checkPort"),
        body: errorText(e),
      });
    }
  }

  // The test from the internet (GONZBD-287): nothing is sent before the user has confirmed the service.
  async function runExternal(confirm: boolean) {
    setAsking(false);
    setTesting(true);
    try {
      setExt(
        await api<ExternalCheck>(
          "/api/v1/settings/torrent-network/check-external",
          { method: "POST", body: confirm ? { confirm: true } : {} },
        ),
      );
      void load(false);
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) setAsking(true);
      else
        push({
          tone: "bad",
          title: t("settings.torrentNet.external"),
          body: errorText(e),
        });
    } finally {
      setTesting(false);
    }
  }

  if (unavailable || net === null) return null;
  const ifaces = net.interfaces ?? [];
  const known = ifaces.some((i) => i.name === iface);
  const options = [
    { value: "", label: t("settings.torrentNet.interface.choose") },
    ...ifaces.map((i) => ({
      value: i.name,
      label: `${i.name} (${i.up ? t("settings.torrentNet.interface.up") : t("settings.torrentNet.interface.down")}${i.addresses.length ? `, ${i.addresses.join(", ")}` : ""})`,
    })),
    ...(iface && !known
      ? [
          {
            value: iface,
            label: t("settings.torrentNet.interface.saved", { name: iface }),
          },
        ]
      : []),
  ];
  const st = net.status;
  const statusText =
    st.state === "down"
      ? t("settings.torrentNet.status.down", { reason: st.reason ?? "" })
      : st.state === "up"
        ? t("settings.torrentNet.status.up", { route: st.route ?? "" })
        : t("settings.torrentNet.status.direct");

  return (
    <SettingsSection
      title={t("settings.torrentNet.title")}
      description={t("settings.torrentNet.description")}
      form
      footer={
        <Button size="sm" icon="check" onClick={() => void save()}>
          {t("settings.torrentNet.save")}
        </Button>
      }
    >
      <p
        className={st.state === "up" ? "gz-set-note" : "gz-set-note gz-warn"}
        role={st.state === "down" ? "alert" : "status"}
      >
        {statusText}
      </p>
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.torrentNet.title")}
      >
        <Select
          label={t("settings.torrentNet.mode")}
          options={[
            { value: "direct", label: t("settings.torrentNet.mode.direct") },
            {
              value: "interface",
              label: t("settings.torrentNet.mode.interface"),
            },
            { value: "socks5", label: t("settings.torrentNet.mode.socks5") },
          ]}
          value={mode}
          error={errors.mode}
          onChange={(e) => setMode(e.target.value as Net["mode"])}
        />
        {mode === "direct" && (
          <p className="gz-set-note gz-warn">
            {t("settings.torrentNet.directWarning")}
          </p>
        )}
        {mode === "interface" && (
          <Select
            label={t("settings.torrentNet.interface")}
            options={options}
            value={iface}
            error={errors.interface}
            hint={
              errors.interface
                ? undefined
                : t("settings.torrentNet.interface.hint")
            }
            onChange={(e) => setIface(e.target.value)}
          />
        )}
        {mode === "socks5" && (
          <Input
            label={t("settings.torrentNet.proxy")}
            mono
            autoComplete="off"
            placeholder={PROXY_EXAMPLE}
            value={proxy}
            error={errors.proxy}
            hint={
              errors.proxy ? undefined : t("settings.torrentNet.proxy.hint")
            }
            onChange={(e) => setProxy(e.target.value)}
          />
        )}
        <Input
          label={t("settings.torrentNet.port")}
          type="number"
          min={1024}
          max={65535}
          value={port}
          error={errors.port}
          readOnly={net?.port_provisioned}
          hint={
            errors.port
              ? undefined
              : net?.port_provisioned
                ? t("settings.torrentNet.port.provisioned")
                : t("settings.torrentNet.port.hint")
          }
          onChange={(e) => setPort(e.target.value)}
        />
        <Input
          label={t("settings.torrentNet.external.service")}
          mono
          autoComplete="off"
          placeholder={DEFAULT_CHECK_URL}
          value={checkUrl}
          error={errors.port_check_url}
          hint={
            errors.port_check_url
              ? undefined
              : t("settings.torrentNet.external.service.hint", {
                  placeholder: "{port}",
                })
          }
          onChange={(e) => setCheckUrl(e.target.value)}
        />
      </div>
      <SettingsRow
        label={t("settings.torrentNet.portMapping")}
        description={t("settings.torrentNet.portMapping.hint")}
      >
        <Switch
          aria-label={t("settings.torrentNet.portMapping")}
          checked={mapping}
          disabled={mode !== "direct"}
          onChange={(e) => setMapping(e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow label={t("settings.torrentNet.checkPort")}>
        <Button size="sm" variant="secondary" onClick={() => void runCheck()}>
          {t("settings.torrentNet.checkPort")}
        </Button>
      </SettingsRow>
      <SettingsRow
        label={t("settings.torrentNet.external")}
        description={
          net.mode === "socks5"
            ? t("settings.torrentNet.external.socks5")
            : t("settings.torrentNet.external.hint")
        }
      >
        <Button
          size="sm"
          variant="secondary"
          disabled={net.mode === "socks5" || testing}
          onClick={() =>
            net.port_check_confirmed ? void runExternal(false) : setAsking(true)
          }
        >
          {t("settings.torrentNet.external")}
        </Button>
      </SettingsRow>
      {ext && <ExternalResult r={ext} />}
      {check && (
        <div role="status" className="gz-set-note">
          <p>
            {t(
              (CHECK_KEYS[check.result] ??
                CHECK_KEYS.cannot_bind) as "settings.torrentNet.check.free",
              { port: String(check.port) },
            )}
          </p>
          {check.inbound_seen > 0 && (
            <p>
              {t("settings.torrentNet.check.inbound", {
                count: check.inbound_seen,
              })}
            </p>
          )}
          <p>{t("settings.torrentNet.check.external")}</p>
        </div>
      )}
      {asking && (
        <ConfirmDialog
          title={t("settings.torrentNet.external.confirm.title")}
          confirmLabel={t("settings.torrentNet.external.confirm.ok", {
            host: net.port_check_host,
          })}
          onCancel={() => setAsking(false)}
          onConfirm={() => void runExternal(true)}
        >
          <p>
            {t("settings.torrentNet.external.confirm.body", {
              host: net.port_check_host,
              port: String(net.port),
            })}
          </p>
        </ConfirmDialog>
      )}
    </SettingsSection>
  );
}

function ExternalResult({ r }: { r: ExternalCheck }) {
  const port = String(r.port);
  const address = r.address ?? "";
  if (r.result === "open" || r.result === "closed")
    return (
      <div role="status" className="gz-set-note">
        <p>
          {r.result === "open"
            ? t("settings.torrentNet.external.open", { port, address })
            : t("settings.torrentNet.external.closed", { port, address })}
        </p>
      </div>
    );
  const key =
    REASON_KEYS[(r.reason ?? "") as keyof typeof REASON_KEYS] ??
    REASON_KEYS.bad_answer;
  return (
    <div role="status" className="gz-set-note gz-warn">
      <p>
        {t("settings.torrentNet.external.notTested", {
          reason: t(key, { host: r.host, detail: r.detail ?? "" }),
        })}
      </p>
    </div>
  );
}
