// Shapes of GET/PUT /api/v1/schedules and GET /api/v1/schedules/effective.

export type ScheduleDay = "mon" | "tue" | "wed" | "thu" | "fri" | "sat" | "sun";
/** A switch of the schedule; "altspeed" and "bandwidth.<target>" are not shown in the grid, only held by hand. */
export type ScheduleDimension =
  | "downloads"
  | "bandwidth"
  | "postprocessing"
  | "altspeed"
  | "seeding"
  | `bandwidth.${string}`
  | `protocolpause.${string}`;
/** What a bandwidth rule sets: the global limit, a protocol group or the BitTorrent upload (GONZBD-251). */
export type ScheduleTarget =
  "global" | "usenet" | "direct" | "torrent" | "torrent_up";
/** The protocol a pause or resume rule acts on (GONZBD-321): a job kind. */
export type ProtocolTarget = "nzb" | "http" | "remote" | "debrid" | "torrent";
export type ScheduleAction =
  | "pause"
  | "resume"
  | "bandwidth"
  | "pause_postprocessing"
  | "resume_postprocessing"
  | "disable_server"
  /** The alternative speeds are on for the window of the rule. */
  | "alt_speed"
  /** Uploading is paused for the window of the rule (GONZBD-322). */
  | "pause_seeding"
  /** An event, not a state: fetches the password list sources at `from`, once. */
  | "refresh_passwords";

export interface ScheduleRule {
  id?: string;
  name: string;
  days: ScheduleDay[];
  from: string;
  /** Empty: the rule holds until the next rule for the same switch starts. */
  until: string;
  action: ScheduleAction;
  /** Bytes per second for the bandwidth action; 0 is full speed. */
  value?: number;
  /** The limit a bandwidth rule sets; absent or "global" is the global limit. A protocol limit is in bytes only. */
  target?: ScheduleTarget | ProtocolTarget;
  /** A bandwidth rule as a share (1 to 100) of the measured line speed, instead of value. */
  percent?: number;
  /** The server IDs a disable_server rule turns off for its window. */
  servers?: string[];
  categories: string[];
  ignore_force: boolean;
  enabled: boolean;
}

export interface Schedule {
  timezone: string;
  /** The whole schedule is switched off; no rule applies. */
  paused: boolean;
  rules: ScheduleRule[];
  overrides?: ScheduleDimension[];
  next?: { at: string; rule_id: string; action: string };
}

export interface ScheduleCell {
  state: "full" | "limited" | "postprocessing_paused" | "paused";
  limit?: number;
  percent?: number;
  rule_id?: string;
  rule_name?: string;
  mixed?: boolean;
  /** Rules scoped to categories in force in this hour; `state` stays the global one. */
  scoped?: ScopedCell[];
  /** The disable_server rules in force in this hour; `state` is not affected. */
  disabled_servers?: ServerCell[];
  /** The pause and resume rules for one protocol in force in this hour; `state` is not affected. */
  protocols?: {
    target: ProtocolTarget;
    state: "paused" | "full";
    rule_id: string;
    rule_name: string;
  }[];
  /** A pause_seeding rule holds uploading in this hour; `state` is the downloads' and is not affected. */
  seeding_paused?: boolean;
}

export interface ServerCell {
  rule_id: string;
  rule_name: string;
  /** The IDs of the servers the rule turns off. */
  servers: string[];
}

export interface ScopedCell {
  state: ScheduleCell["state"];
  limit?: number;
  percent?: number;
  rule_id: string;
  rule_name: string;
  categories: string[];
}

export interface InForce {
  dimension: ScheduleDimension;
  rule_id: string;
  rule_name: string;
  action: ScheduleAction;
  value?: number;
  percent?: number;
  /** The limit or protocol of a rule with a target. */
  target?: string;
  /** The other rules of the same switch that hold now and lose to this one. */
  shadowed?: string[];
  since: string;
  until?: string;
  /** Set for a rule scoped to categories: it holds for their jobs only. */
  categories?: string[];
}

export interface NextChange {
  at: string;
  kind: "start" | "end";
  dimension: ScheduleDimension;
  rule_id: string;
  rule_name: string;
  action: ScheduleAction;
  value?: number;
  percent?: number;
  target?: string;
  ends_at?: string;
  categories?: string[];
}

export interface EffectiveSchedule {
  timezone: string;
  now: string;
  week_start: string;
  grid: { day: ScheduleDay; date: string; hours: ScheduleCell[] }[];
  current: ScheduleCell;
  in_force: InForce[];
  next: NextChange | null;
  overrides: ScheduleDimension[];
  timed: { pause_until?: string; limit_until?: string };
  /** Present while vacation mode is in force. */
  vacation?: { until: string; ends_at: string };
}

/** GET/PUT /api/v1/schedule/overrides. */
export interface ScheduleOverrides {
  vacation: {
    enabled: boolean;
    /** The last day, YYYY-MM-DD in the schedule's time zone. */
    until: string;
    ends_at?: string;
    active?: boolean;
  };
  low_disk: { min_free_bytes: number; held?: boolean; reason?: string };
  worker_priority: {
    enabled: boolean;
    nice: number;
    from: string;
    until: string;
    active?: boolean;
  };
}
