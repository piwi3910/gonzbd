// Messages of the settings screens, first shard. Keys: settings.<pane>.<name>, camelCase (docs/translations.md).
export const settingsA = {
  "settings.general.title": "General",
  "settings.general.description":
    "How this installation names itself and tells the time",
  "settings.general.what": "the general settings",
  "settings.general.save": "Save general settings",
  "settings.general.saved": "General settings saved",
  "settings.general.baseUrlRestart":
    "The base URL applies after gonzbd restarts",
  "settings.general.restartTitle": "Restart gonzbd to apply the base URL",
  "settings.general.restartBody":
    "gonzbd serves under {running} now; the saved base URL is {saved}.",
  "settings.general.instanceName": "Instance name",
  "settings.general.instanceName.hint": "Shown in the browser tab title",
  "settings.general.timeZone": "Time zone",
  "settings.general.timeZone.hint":
    "The Scheduler's time zone: schedule rules, vacations and the nightly backup use it too. Applies at once",
  "settings.general.timeZone.now": "Current time in the time zone",
  "settings.general.useHost": "Use the container's host time zone",
  "settings.general.useHost.hint":
    "Follow the zone of the host or container (the TZ variable, else /etc/localtime) instead of choosing one. It is {zone} now",
  "settings.general.baseUrl": "Base URL",
  "settings.general.baseUrl.provisioned":
    "Set with GONZBD_BASE_URL or the config file; change it there",
  "settings.general.baseUrl.hint":
    "The path gonzbd is served under, such as /gonzbd. Empty serves at the root. Applies after a restart",
  "settings.general.speedUnits": "Speed units",
  "settings.general.speedUnits.hint":
    "Every speed is shown and typed in bytes (KiB/s, MiB/s, GiB/s) or in bits (Kbit/s, Mbit/s, Gbit/s), whichever your line is sold in. 1 Mbit/s is 1,000,000 bits per second. Your own choice, saved as soon as you pick it",
  "settings.general.speedUnits.bytes": "Bytes (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Speed units saved",
  "settings.general.language": "Language",
  "settings.general.language.hint":
    "The language of the interface. Automatic follows your browser. Your own choice, saved as soon as you pick it. Messages the server writes, such as the reason a job failed in detail, stay in English",
  "settings.general.language.auto": "Automatic (browser)",
  "settings.general.language.saved": "Language saved",
} as const;
