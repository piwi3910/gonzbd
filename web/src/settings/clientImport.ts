// Shapes of internal/clientimport as the multi-client import uses them (GONZBD-336): ClientImportPreview,
// ClientImportResult and ClientImportMessage in api/openapi.yaml.
import type { ImportMessage } from "./importMessage.ts";

export interface ClientDef {
  id: string;
  name: string;
  /** The `accept` attribute of the file field. */
  accept: string;
  /** More than one file may be chosen (qBittorrent: its conf and categories.json). */
  multiple: boolean;
  icon: string;
}

/** The five clients, in the order the picker shows them. A server may register fewer. */
export const CLIENTS: ClientDef[] = [
  {
    id: "sabnzbd",
    name: "SABnzbd",
    accept: ".ini,text/plain",
    multiple: false,
    icon: "newspaper",
  },
  {
    id: "nzbget",
    name: "NZBGet",
    accept: ".conf,text/plain",
    multiple: false,
    icon: "newspaper",
  },
  {
    id: "qbittorrent",
    name: "qBittorrent",
    accept: ".conf,.json,.zip,text/plain,application/json,application/zip",
    multiple: true,
    icon: "magnet",
  },
  {
    id: "transmission",
    name: "Transmission",
    accept: ".json,.zip,application/json,application/zip",
    multiple: false,
    icon: "magnet",
  },
  {
    id: "jdownloader",
    name: "JDownloader",
    accept: ".json,.zip,application/json,application/zip",
    multiple: true,
    icon: "globe",
  },
];

export type ItemStatus = "supported" | "changed" | "unsupported";

export interface PreviewItem {
  key: string;
  kind: string;
  name: string;
  status: ItemStatus;
  selected: boolean;
  conflict?: ImportMessage | null;
  details?: Record<string, unknown> | null;
  messages?: ImportMessage[] | null;
}

export interface ClientPreview {
  client: string;
  token?: string;
  expires_at?: string;
  counts?: { supported: number; changed: number; unsupported: number };
  items: PreviewItem[] | null;
}

export interface AppliedItem {
  key: string;
  kind: string;
  name: string;
  action: "created" | "updated" | "skipped";
  message?: ImportMessage | null;
}

export interface ClientResult {
  import_id: string;
  client: string;
  backup?: string;
  rollback_available: boolean;
  items: AppliedItem[] | null;
  warnings: ImportMessage[] | null;
}

/** The setting ids an import may set (internal/clientimport/model.go), each with a catalogue name. */
export const SETTING_IDS = [
  "speed.usenet",
  "speed.http",
  "active_jobs.http",
  "speed.torrent",
  "speed.torrent_up",
  "alt_speed.torrent",
  "alt_speed.torrent_up",
  "seed.ratio",
  "seed.minutes",
  "torrent.port",
] as const;
