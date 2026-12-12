// Shapes of GET/PUT /api/v1/schedules and GET /api/v1/schedules/effective.

export type ScheduleDay = "mon" | "tue" | "wed" | "thu" | "fri" | "sat" | "sun";
export type ScheduleDimension = "downloads" | "bandwidth" | "postprocessing";
export type ScheduleAction =
  | "pause"
  | "resume"
  | "bandwidth"
  | "pause_postprocessing"
  | "resume_postprocessing";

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
  rule_id?: string;
  rule_name?: string;
  mixed?: boolean;
}

export interface InForce {
  dimension: ScheduleDimension;
  rule_id: string;
  rule_name: string;
  action: ScheduleAction;
  value?: number;
  since: string;
  until?: string;
}

export interface NextChange {
  at: string;
  kind: "start" | "end";
  dimension: ScheduleDimension;
  rule_id: string;
  rule_name: string;
  action: ScheduleAction;
  value?: number;
  ends_at?: string;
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
}
