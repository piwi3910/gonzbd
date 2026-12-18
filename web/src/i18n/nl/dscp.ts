import type { dscp } from "../en/dscp.ts";

export const nlDscp = {
  "dscp.title": "Verkeer markeren (DSCP)",
  "dscp.description":
    "Markeer wat gonzbd verstuurt met een DSCP-waarde per soort verkeer, zodat een router die op klasse in wachtrijen zet downloads een lage prioriteit kan geven zonder op poorten of adressen te filteren. Alleen de pakketten die gonzbd verstuurt worden gemarkeerd; binnenkomend verkeer markeren moet de router doen (zie de documentatie).",
  "dscp.enable": "Verkeer markeren",
  "dscp.enable.hint":
    "Standaard uit: zolang het uit staat stelt gonzbd geen socketoptie in. Een wijziging geldt voor nieuwe verbindingen, zonder herstart; open verbindingen houden de waarde waarmee ze zijn gemaakt. Voor downloads wordt CS1 (lage prioriteit) voorgesteld.",
  "dscp.class.usenet": "Usenet-downloads",
  "dscp.class.usenet.hint":
    "Elke verbinding met een nieuwsserver, ook alternatieve eindpunten. Via een proxy wordt alleen de verbinding gemarkeerd die gonzbd naar de proxy opent.",
  "dscp.class.download": "Andere uitgaande downloads",
  "dscp.class.download.hint":
    "Het ophalen van NZB-bestanden via een adres, en later de andere downloadbronnen.",
  "dscp.class.api": "Aanroepen van indexers en integraties",
  "dscp.class.api.hint": "Aanroepen van indexers en integraties, en webhooks.",
  "dscp.class.web": "Webinterface en API-antwoorden",
  "dscp.class.web.hint":
    "Wat gonzbd aan browsers en aan de apps die de API gebruiken aanbiedt.",
  "dscp.value.none": "Niet gemarkeerd",
  "dscp.value.number": "Getal (0 tot 63)",
  "dscp.number.aria": "{class}: DSCP-getal van 0 tot 63",
  "dscp.number.invalid": "Voer een geheel getal van 0 tot 63 in",
  "dscp.save": "Verkeersmarkering opslaan",
  "dscp.saved": "Verkeersmarkering opgeslagen",
  "dscp.footerNote": "Nieuwe verbindingen gebruiken een wijziging direct",
  "dscp.loadFailed": "De verkeersmarkering kon niet worden geladen",
  "dscp.status.off": "Uit",
  "dscp.status.pending": "Wacht op een verbinding",
  "dscp.status.ok": "Gemarkeerd",
  "dscp.status.refused": "Geweigerd door het systeem",
  "dscp.refused.detail":
    "Het systeem meldde: {error}. gonzbd blijft werken, ongemarkeerd.",
  "diagnostics.dscp.title": "Verkeer markeren (DSCP)",
  "diagnostics.dscp.sub":
    "Of elke soort verkeer wordt gemarkeerd en of het systeem de markering heeft aanvaard.",
  "diagnostics.dscp.off":
    "Markeren staat uit. Zet het aan bij Instellingen, Netwerk.",
  "diagnostics.dscp.value": "Waarde",
  "diagnostics.dscp.counts": "{marked} gemarkeerd, {refused} geweigerd",
  "diagnostics.dscp.settings": "Instellingen",
} satisfies Record<keyof typeof dscp, string>;
