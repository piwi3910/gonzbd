import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  CodeBlock,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useReadOnly } from "./IntegrationsPane.tsx";

/** What GET /api/v1/settings/mcp returns. */
export interface McpSettings {
  enabled: boolean;
  /** Where the endpoint is served on this server, including the base URL. */
  path: string;
  protocol_versions: string[];
  tools: string[];
}

/** The address a client connects to: this server's address plus the endpoint's path. */
export function mcpUrl(path: string, origin = window.location.origin): string {
  return origin + path;
}

/** The generic client entry: an address and a Bearer header. */
export function genericConfig(url: string): string {
  return JSON.stringify(
    {
      url,
      headers: { Authorization: "Bearer YOUR_KEY_OR_TOKEN" },
    },
    null,
    2,
  );
}

/** The `mcpServers` entry of Claude Code: "type" is required for a URL entry. */
export function mcpServersConfig(url: string): string {
  return JSON.stringify(
    {
      mcpServers: {
        gonzbd: {
          type: "http",
          url,
          headers: { Authorization: "Bearer YOUR_KEY_OR_TOKEN" },
        },
      },
    },
    null,
    2,
  );
}

/** Claude Code's command line for the same entry. */
export function claudeCodeCommand(url: string): string {
  return `claude mcp add --transport http gonzbd ${url} --header "Authorization: Bearer YOUR_KEY_OR_TOKEN"`;
}

/**
 * MCP server: the read-only endpoint that lets an assistant read the queue, the history and
 * why a job is in its state (GONZBD-209). Off until switched on; every tool only reads.
 */
export function McpSection({ push }: { push: Push }) {
  const viewer = useReadOnly();
  const [s, setS] = useState<McpSettings | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setS(await api<McpSettings>("/api/v1/settings/mcp"));
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else
        push({
          tone: "bad",
          title: t("settings.mcp.loadFailed"),
          body: errorText(e),
        });
    }
  }, [push]);
  useEffect(() => {
    void load();
  }, [load]);

  async function toggle(enabled: boolean) {
    setBusy(true);
    try {
      setS(
        await api<McpSettings>("/api/v1/settings/mcp", {
          method: "PUT",
          body: { enabled },
        }),
      );
      push({
        tone: "good",
        title: enabled ? t("settings.mcp.on") : t("settings.mcp.off"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.mcp.saveFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  if (unavailable) return null;
  const url = mcpUrl(s?.path ?? "/mcp");
  return (
    <SettingsSection
      title={t("settings.mcp.title")}
      description={t("settings.mcp.description")}
    >
      <SettingsRow
        label={t("settings.mcp.enable")}
        description={t("settings.mcp.enable.hint")}
      >
        <Switch
          aria-label={t("settings.mcp.enable")}
          checked={!!s?.enabled}
          disabled={!s || busy || viewer}
          onChange={(e) => void toggle(e.target.checked)}
        />
      </SettingsRow>
      {s?.enabled && (
        <>
          <SettingsRow
            label={t("settings.mcp.address")}
            description={t("settings.mcp.address.hint")}
          >
            <code className="gz-set-mono" data-testid="mcp-url">
              {url}
            </code>
          </SettingsRow>
          <SettingsRow
            label={t("settings.mcp.access")}
            description={t("settings.mcp.access.hint")}
          >
            <span className="hint">
              {t("settings.mcp.tools", { tools: s.tools.join(", ") })}
            </span>
          </SettingsRow>
          <CodeBlock
            title={t("settings.mcp.generic")}
            code={genericConfig(url)}
            copyable
          />
          <CodeBlock
            title={t("settings.mcp.claudeConfig")}
            code={mcpServersConfig(url)}
            copyable
          />
          <CodeBlock
            title={t("settings.mcp.claudeCode")}
            code={claudeCodeCommand(url)}
            copyable
          />
          <p className="hint">{t("settings.mcp.desktop")}</p>
        </>
      )}
    </SettingsSection>
  );
}
