// Traffic marking (DSCP) per traffic class: Settings -> Network and Diagnostics (GONZBD-258).
export const dscp = {
  "dscp.title": "Traffic marking (DSCP)",
  "dscp.description":
    "Mark what gonzbd sends with a DSCP value per kind of traffic, so a router that queues by class can give downloads a low priority without matching ports or addresses. Only the packets gonzbd sends are marked; marking data that arrives needs the router (see the documentation).",
  "dscp.enable": "Mark traffic",
  "dscp.enable.hint":
    "Off by default: while it is off, gonzbd sets no socket option. A change applies to new connections, without a restart; open ones keep the value they were made with. CS1 (low priority) is suggested for downloads.",
  "dscp.class.usenet": "Usenet downloads",
  "dscp.class.usenet.hint":
    "Every news server connection, alternative endpoints included. Through a proxy, only the connection gonzbd opens to the proxy is marked.",
  "dscp.class.download": "Other outbound downloads",
  "dscp.class.download.hint":
    "Fetches of NZB files by address, and later the other download sources.",
  "dscp.class.api": "Indexer and integration calls",
  "dscp.class.api.hint": "Calls to indexers and integrations, and webhooks.",
  "dscp.class.web": "Web UI and API responses",
  "dscp.class.web.hint":
    "What gonzbd serves to browsers and to the apps that use its API.",
  "dscp.value.none": "Not marked",
  "dscp.value.number": "Number (0 to 63)",
  "dscp.number.aria": "{class}: DSCP number from 0 to 63",
  "dscp.number.invalid": "Enter a whole number from 0 to 63",
  "dscp.save": "Save traffic marking",
  "dscp.saved": "Traffic marking saved",
  "dscp.footerNote": "New connections use a change at once",
  "dscp.loadFailed": "Could not load the traffic marking",
  "dscp.status.off": "Off",
  "dscp.status.pending": "Waiting for a connection",
  "dscp.status.ok": "Marked",
  "dscp.status.refused": "Refused by the system",
  "dscp.refused.detail":
    "The system said: {error}. gonzbd keeps working, unmarked.",
  "diagnostics.dscp.title": "Traffic marking (DSCP)",
  "diagnostics.dscp.sub":
    "Whether each kind of traffic is marked, and whether the system accepted the mark.",
  "diagnostics.dscp.off": "Marking is off. Turn it on in Settings, Network.",
  "diagnostics.dscp.value": "Value",
  "diagnostics.dscp.counts": "{marked} marked, {refused} refused",
  "diagnostics.dscp.settings": "Settings",
} as const;
