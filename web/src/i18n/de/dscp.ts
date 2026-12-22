import type { dscp } from "../en/dscp.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deDscp = {
  "dscp.title": "Verkehrsmarkierung (DSCP)",
  "dscp.description":
    "Markieren Sie den Verkehr, den gonzbd sendet, pro Verkehrsart mit einem DSCP-Wert, damit ein Router, der nach Klassen priorisiert, Downloads niedrig priorisieren kann, ohne Ports oder Adressen abzugleichen. Markiert werden nur die Pakete, die gonzbd sendet; für eingehende Daten ist der Router nötig (siehe Dokumentation).",
  "dscp.enable": "Verkehr markieren",
  "dscp.enable.hint":
    "Standardmäßig aus: Solange die Option aus ist, setzt gonzbd keine Socket-Option. Eine Änderung gilt für neue Verbindungen, ohne Neustart; offene Verbindungen behalten den Wert, mit dem sie aufgebaut wurden. Für Downloads wird CS1 (niedrige Priorität) empfohlen.",
  "dscp.class.usenet": "Usenet-Downloads",
  "dscp.class.usenet.hint":
    "Jede Verbindung zu einem News-Server, einschließlich alternativer Endpunkte. Über einen Proxy wird nur die Verbindung markiert, die gonzbd zum Proxy öffnet.",
  "dscp.class.download": "Sonstige ausgehende Downloads",
  "dscp.class.download.hint":
    "Abrufe von NZB-Dateien per Adresse und später die übrigen Download-Quellen.",
  "dscp.class.api": "Indexer- und Integrationsaufrufe",
  "dscp.class.api.hint":
    "Aufrufe von Indexern und Integrationen sowie Webhooks.",
  "dscp.class.web": "Web-Oberfläche und API-Antworten",
  "dscp.class.web.hint":
    "Was gonzbd an Browser und an die Apps ausliefert, die seine API nutzen.",
  "dscp.value.none": "Nicht markiert",
  "dscp.value.number": "Zahl (0 bis 63)",
  "dscp.number.aria": "{class}: DSCP-Zahl von 0 bis 63",
  "dscp.number.invalid": "Geben Sie eine ganze Zahl von 0 bis 63 ein",
  "dscp.save": "Verkehrsmarkierung speichern",
  "dscp.saved": "Verkehrsmarkierung gespeichert",
  "dscp.footerNote": "Neue Verbindungen übernehmen eine Änderung sofort",
  "dscp.loadFailed": "Die Verkehrsmarkierung konnte nicht geladen werden",
  "dscp.status.off": "Aus",
  "dscp.status.pending": "Wartet auf eine Verbindung",
  "dscp.status.ok": "Markiert",
  "dscp.status.refused": "Vom System abgelehnt",
  "dscp.refused.detail":
    "Das System meldete: {error}. gonzbd arbeitet unmarkiert weiter.",
  "diagnostics.dscp.title": "Verkehrsmarkierung (DSCP)",
  "diagnostics.dscp.sub":
    "Ob jede Verkehrsart markiert wird und ob das System die Markierung akzeptiert hat.",
  "diagnostics.dscp.off":
    "Die Markierung ist aus. Aktivieren Sie sie unter Einstellungen, Netzwerk.",
  "diagnostics.dscp.value": "Wert",
  "diagnostics.dscp.counts": "{marked} markiert, {refused} abgelehnt",
  "diagnostics.dscp.settings": "Einstellungen",
} satisfies Record<keyof typeof dscp, string>;
