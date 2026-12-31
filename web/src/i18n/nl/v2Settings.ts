import type { v2Settings } from "../en/v2Settings.ts";

// nl. Typed against the English keys: a key missing here fails tsc.
export const nlV2Settings = {
  "settings.v2.sub.general":
    "Taal, uiterlijk, dubbele-controle en wat nieuwe downloads doen",
  "settings.v2.sub.protocols":
    "Zet elk protocol aan of uit en stel de snelheidslimiet en de seeddoelen in",
  "settings.v2.sub.storage":
    "Mappen, categorieën, sorteerregels, de bewaakte map en wat wordt opgeruimd",
  "settings.v2.sub.pp":
    "Wat er met een download gebeurt als hij klaar is: herstel, uitpakken en wachtwoorden",
  "settings.v2.sub.arr":
    "Koppel je media-apps via de SABnzbd- en qBittorrent-API",
  "settings.v2.sub.notify":
    "Waar Gonzo laat weten wat er gebeurde: kanalen, gebeurtenissen, quotawaarschuwingen, webhooks en push",
  "settings.v2.sub.plugins":
    "Installeer plugins, bekijk wat elk mag doen en bepaal wie je vertrouwt",
  "settings.v2.sub.rss": "Feeds die zelf downloads toevoegen",
  "settings.v2.sub.users": "Accounts, quota, API-sleutels en tokens",
  "settings.v2.sub.network":
    "DNS, proxy's, certificaten, poorten en de metriekeindpunten",
  "settings.v2.sub.backup":
    "Maak een back-up en herstel de configuratie, of haal hem over van een andere client",
  "settings.v2.sub.about": "De versie die je draait en of er een nieuwere is",
  "settings.v2.sub.plugin": "De instellingen van deze plugin",
  "settings.v2.unsaved.title": "Niet-opgeslagen wijzigingen",
  "settings.v2.unsaved.save": "Wijzigingen opslaan",
  "settings.v2.unsaved.discard": "Wijzigingen verwerpen",
  "settings.v2.unsaved.section": "Dit onderdeel",
  "settings.v2.leave.title": "Verlaten zonder op te slaan?",
  "settings.v2.leave.body":
    "Hierin staan wijzigingen die niet zijn opgeslagen: {names}.",
  "settings.v2.leave.stay": "Blijven",
  "settings.v2.leave.leave": "Verlaten zonder opslaan",
  "settings.v2.protocols.title": "Protocollen",
  "settings.v2.protocols.sub":
    "Een protocol dat uit staat neemt geen nieuwe taken aan en zijn wachtende taken blijven wachten",
  "settings.v2.protocols.col.protocol": "Protocol",
  "settings.v2.protocols.col.limit": "Huidige snelheidslimiet",
  "settings.v2.protocols.col.state": "Status",
  "settings.v2.protocols.use": "{name} gebruiken",
  "settings.v2.protocols.switchedOn": "{name} aangezet",
  "settings.v2.protocols.switchedOff":
    "{name} uitgezet, de wachtende taken zijn gepauzeerd",
  "settings.v2.protocols.loadError":
    "De protocollen konden niet worden geladen",
  "settings.v2.orphans.title": "Overgebleven bestanden",
  "settings.v2.orphans.sub": "Bestanden waar geen taak eigenaar van is",
  "settings.v2.orphans.find": "Restanten zoeken",
  "settings.v2.orphans.body":
    "Een proefrun toont de bestanden in de mappen voor onvolledig en tijdelijk en de onderbroken publicatiemappen waar geen taak eigenaar van is. Er wordt niets verwijderd voordat je het aanvinkt en bevestigt.",
} satisfies Record<keyof typeof v2Settings, string>;
