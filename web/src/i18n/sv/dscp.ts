import type { dscp } from "../en/dscp.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svDscp = {
  "dscp.title": "Trafikmärkning (DSCP)",
  "dscp.description":
    "Märk det gonzbd skickar med ett DSCP-värde per trafiktyp, så att en router som köar efter klass kan ge nedladdningar låg prioritet utan att matcha portar eller adresser. Bara paket som gonzbd skickar märks; att märka inkommande data kräver routern (se dokumentationen).",
  "dscp.enable": "Märk trafik",
  "dscp.enable.hint":
    "Av som standard: när det är av sätter gonzbd inget socketalternativ. En ändring gäller nya anslutningar, utan omstart; öppna anslutningar behåller värdet de skapades med. CS1 (låg prioritet) föreslås för nedladdningar.",
  "dscp.class.usenet": "Usenet-nedladdningar",
  "dscp.class.usenet.hint":
    "Varje anslutning till en nyhetsserver, alternativa slutpunkter inräknade. Via en proxy märks bara anslutningen som gonzbd öppnar till proxyn.",
  "dscp.class.download": "Övriga utgående nedladdningar",
  "dscp.class.download.hint":
    "Hämtning av NZB-filer via adress, och senare övriga nedladdningskällor.",
  "dscp.class.api": "Anrop till indexerare och integrationer",
  "dscp.class.api.hint":
    "Anrop till indexerare och integrationer samt webhooks.",
  "dscp.class.web": "Svar från webbgränssnittet och API:et",
  "dscp.class.web.hint":
    "Det gonzbd levererar till webbläsare och till appar som använder dess API.",
  "dscp.value.none": "Inte märkt",
  "dscp.value.number": "Tal (0 till 63)",
  "dscp.number.aria": "{class}: DSCP-tal från 0 till 63",
  "dscp.number.invalid": "Ange ett heltal från 0 till 63",
  "dscp.save": "Spara trafikmärkning",
  "dscp.saved": "Trafikmärkningen sparades",
  "dscp.footerNote": "Nya anslutningar använder en ändring direkt",
  "dscp.loadFailed": "Det gick inte att läsa in trafikmärkningen",
  "dscp.status.off": "Av",
  "dscp.status.pending": "Väntar på en anslutning",
  "dscp.status.ok": "Märkt",
  "dscp.status.refused": "Nekad av systemet",
  "dscp.refused.detail":
    "Systemet svarade: {error}. gonzbd fortsätter fungera, utan märkning.",
  "diagnostics.dscp.title": "Trafikmärkning (DSCP)",
  "diagnostics.dscp.sub":
    "Om varje trafiktyp märks, och om systemet godtog märkningen.",
  "diagnostics.dscp.off":
    "Märkning är av. Slå på den under Inställningar, Nätverk.",
  "diagnostics.dscp.value": "Värde",
  "diagnostics.dscp.counts": "{marked} märkta, {refused} nekade",
  "diagnostics.dscp.settings": "Inställningar",
} satisfies Record<keyof typeof dscp, string>;
