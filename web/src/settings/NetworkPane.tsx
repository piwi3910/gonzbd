import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import {
  Alert,
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Textarea,
} from "../ds/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import type { NetworkSettings } from "./instance.ts";
import "./instance.css";

const lines = (s: string): string[] =>
  s
    .split(/[\n,]/)
    .map((l) => l.trim())
    .filter(Boolean);

/** Trusted proxies, the public URL and the outbound HTTP proxy. */
export function NetworkPane({ push }: { push: Push }) {
  const n = useLoad<NetworkSettings>("/api/v1/settings/network");
  const [proxies, setProxies] = useState("");
  const [pub, setPub] = useState("");
  const [out, setOut] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const data = n.data;
  // Unsaved edits survive a reload of the data (an event stream reconnect
  // refetches it); the fields follow the server again after a save.
  const edited = useRef(false);
  useEffect(() => {
    if (!data || edited.current) return;
    setProxies(data.trusted_proxies.join("\n"));
    setPub(data.public_url);
    setOut(data.outbound_proxy);
  }, [data]);

  if (!data) {
    return (
      <LoadState
        loading={n.loading}
        error={n.error}
        onRetry={n.reload}
        what="the network settings"
      />
    );
  }
  const locked = (k: "trusted_proxies" | "public_url") =>
    data.provisioned.includes(k);

  async function save(body: Record<string, unknown>, title: string) {
    setErrors({});
    setBusy(true);
    try {
      const next = await api<NetworkSettings>("/api/v1/settings/network", {
        method: "PUT",
        body,
      });
      edited.current = false;
      n.set(next);
      push({ tone: "good", title });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {data.restart_required && (
        <Alert tone="warn" title="Restart gonzbd to apply these settings">
          The trusted proxies and the public URL are read when gonzbd starts.
          The saved values differ from the ones in use.
        </Alert>
      )}
      <SettingsSection
        title="Reverse proxy"
        description="What gonzbd believes about the proxy in front of it"
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() =>
              void save(
                {
                  ...(locked("trusted_proxies")
                    ? {}
                    : { trusted_proxies: lines(proxies) }),
                  ...(locked("public_url") ? {} : { public_url: pub.trim() }),
                },
                "Reverse proxy settings saved",
              )
            }
          >
            Save reverse proxy settings
          </Button>
        }
        footerNote="Applies after gonzbd restarts"
      >
        <SettingsRow
          label="Trusted proxies"
          description={
            locked("trusted_proxies")
              ? "Set with GONZBD_TRUSTED_PROXIES or the config file; change them there"
              : "Addresses or CIDR ranges, one per line, whose X-Forwarded-For and X-Forwarded-Proto are believed. Applies after a restart"
          }
        >
          <div className="gz-set-w--path">
            <Textarea
              mono
              rows={3}
              aria-label="Trusted proxies"
              placeholder="172.16.0.0/12"
              value={proxies}
              disabled={locked("trusted_proxies")}
              error={errors.trusted_proxies}
              onChange={(e) => {
                edited.current = true;
                setProxies(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label="Public URL"
          description={
            locked("public_url")
              ? "Set with GONZBD_PUBLIC_URL or the config file; change it there"
              : "The address people reach gonzbd at. Passkeys need it behind a reverse proxy. Applies after a restart"
          }
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label="Public URL"
              placeholder="https://downloads.example.com"
              value={pub}
              disabled={locked("public_url")}
              error={errors.public_url}
              onChange={(e) => {
                edited.current = true;
                setPub(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label="Listen address"
          description="Set with GONZBD_LISTEN; changing it needs a restart"
        >
          <span className="gz-set-mono">{data.listen || "—"}</span>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title="Outbound proxy"
        description="An HTTP proxy for NZB URL fetches, webhooks and the update check. Usenet servers are not reached through it"
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() =>
              void save(
                { outbound_proxy: out.trim() },
                out.trim() ? "Outbound proxy saved" : "Outbound proxy removed",
              )
            }
          >
            Save outbound proxy
          </Button>
        }
        footerNote="Applies at once"
      >
        <SettingsRow
          label="Proxy address"
          description="http://, https:// or socks5://, with user:password@ when it asks for a sign-in. Leave empty for none"
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label="Outbound proxy"
              placeholder="http://proxy.lan:3128"
              value={out}
              error={errors.outbound_proxy}
              onChange={(e) => {
                edited.current = true;
                setOut(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
      </SettingsSection>
    </>
  );
}
