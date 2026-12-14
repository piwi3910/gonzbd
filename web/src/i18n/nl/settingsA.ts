import type { settingsA } from "../en/settingsA.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSettingsA = {
  "settings.general.title": "Algemeen",
  "settings.general.description":
    "Hoe deze installatie zich noemt en hoe laat ze het is",
  "settings.general.what": "de algemene instellingen",
  "settings.general.save": "Algemene instellingen opslaan",
  "settings.general.saved": "Algemene instellingen opgeslagen",
  "settings.general.baseUrlRestart":
    "De basis-URL gaat in nadat gonzbd opnieuw is gestart",
  "settings.general.restartTitle":
    "Start gonzbd opnieuw om de basis-URL toe te passen",
  "settings.general.restartBody":
    "gonzbd draait nu onder {running}; de opgeslagen basis-URL is {saved}.",
  "settings.general.instanceName": "Naam van de installatie",
  "settings.general.instanceName.hint":
    "Staat in de titel van het browsertabblad",
  "settings.general.timeZone": "Tijdzone",
  "settings.general.timeZone.hint":
    "De tijdzone van de planner: schema's, vakanties en de nachtelijke back-up gebruiken die ook. Geldt direct",
  "settings.general.timeZone.now": "Actuele tijd in de tijdzone",
  "settings.general.useHost": "De tijdzone van de container-host gebruiken",
  "settings.general.useHost.hint":
    "Volg de zone van de host of container (de variabele TZ, anders /etc/localtime) in plaats van er zelf een te kiezen. Dat is nu {zone}",
  "settings.general.baseUrl": "Basis-URL",
  "settings.general.baseUrl.provisioned":
    "Ingesteld met GONZBD_BASE_URL of het configuratiebestand; pas het daar aan",
  "settings.general.baseUrl.hint":
    "Het pad waaronder gonzbd bereikbaar is, zoals /gonzbd. Leeg betekent de hoofdmap. Geldt na een herstart",
  "settings.general.speedUnits": "Snelheidseenheden",
  "settings.general.speedUnits.hint":
    "Elke snelheid wordt getoond en ingevoerd in bytes (KiB/s, MiB/s, GiB/s) of in bits (Kbit/s, Mbit/s, Gbit/s), net zoals je lijn wordt verkocht. 1 Mbit/s is 1.000.000 bits per seconde. Je eigen keuze, direct opgeslagen zodra je kiest",
  "settings.general.speedUnits.bytes": "Bytes (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Snelheidseenheden opgeslagen",
  "settings.general.language": "Taal",
  "settings.general.language.hint":
    "De taal van de interface. Automatisch volgt je browser. Je eigen keuze, direct opgeslagen zodra je kiest. Teksten die de server schrijft, zoals de uitgebreide reden waarom een download mislukte, blijven Engels",
  "settings.general.language.auto": "Automatisch (browser)",
  "settings.general.language.saved": "Taal opgeslagen",
} satisfies Record<keyof typeof settingsA, string>;
