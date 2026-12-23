import type { failureReasons } from "../en/failureReasons.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlFailureReasons = {
  "history.reason.intake.fetch_failed":
    "De NZB kon niet worden opgehaald van zijn URL.",
  "history.reason.intake.nzb_invalid":
    "De NZB is ongeldig of gebruikt iets dat gonzbd niet ondersteunt.",
  "history.reason.intake.nzb_empty": "De NZB bevat geen bestanden.",
  "history.reason.intake.nzb_too_large":
    "De NZB is groter dan de groottelimiet.",
  "history.reason.intake.duplicate":
    "Er bestaat al een download met dezelfde inhoud of naam: {original}.",
  "history.reason.download.articles_missing":
    "{missing} van {total} artikelen ontbreken op elke server en geen herstelgegevens dekken ze.",
  "history.reason.download.health_check":
    "De gezondheidscontrole vóór de download vond slechts ongeveer {percent}% van de artikelen op de servers.",
  "history.reason.download.cannot_complete":
    "{missing} van {total} artikelen ontbreken op elke server, dus de job kan niet worden voltooid en is vroegtijdig gestopt.",
  "history.reason.download.nzb_gaps":
    "De NZB mist artikelen of bestanden zijn korter dan opgegeven, dus de uitvoer zou gaten hebben.",
  "history.reason.download.past_retention":
    "De release is ouder dan wat elke server bewaart.",
  "history.reason.download.server_auth":
    "Een server weigerde de aanmelding, dus artikelen konden niet worden opgehaald: {servers}.",
  "history.reason.download.servers_unavailable":
    "Servers waren onbereikbaar, dus artikelen konden niet worden opgehaald: {servers}.",
  "history.reason.download.disk_full":
    "De schijf is vol of kan niet worden beschreven tijdens het downloaden.",
  "history.reason.download.failed": "De download stopte met een fout.",
  "history.reason.download.checksum_mismatch":
    "Het gedownloade bestand komt niet overeen met zijn controlesom, dus er is niets gepubliceerd.",
  "history.reason.verify.failed":
    "Het controleren van de gedownloade bestanden is mislukt.",
  "history.reason.repair.insufficient":
    "{bad} blokken zijn beschadigd of ontbreken, maar er zijn maar {available} herstelblokken.",
  "history.reason.repair.failed": "PAR2-herstel is mislukt.",
  "history.reason.repair.par2_invalid":
    "De PAR2-bestanden zijn ongeldig, dus de bestanden kunnen niet worden gecontroleerd of hersteld.",
  "history.reason.unpack.password_wrong":
    "Het wachtwoord van het archief is onjuist.",
  "history.reason.unpack.password_missing":
    "Het archief heeft een wachtwoord nodig.",
  "history.reason.unpack.encrypted":
    "Het archief is versleuteld en geen bekend wachtwoord opent het.",
  "history.reason.unpack.crc": "Het archief is beschadigd (controlesomfout).",
  "history.reason.unpack.volume_missing":
    "Een deel van het archief ontbreekt: {name}.",
  "history.reason.unpack.unsupported":
    "Het archiefformaat of de methode wordt niet ondersteund.",
  "history.reason.unpack.limit":
    "Het archief is groter dan de uitpaklimieten toestaan.",
  "history.reason.unpack.no_files": "De archieven bevatten geen bestanden.",
  "history.reason.unpack.disk_full":
    "De schijf is vol of kan niet worden beschreven tijdens het uitpakken.",
  "history.reason.unpack.unwanted_extension":
    "Er is een bestand met een ongewenste extensie gevonden.",
  "history.reason.unpack.failed": "Uitpakken is mislukt.",
  "history.reason.publish.nothing": "Er is niets om te publiceren.",
  "history.reason.publish.plugin_refused":
    "Een plugin weigerde de taak voordat die werd gepubliceerd.",
  "history.reason.publish.plugin_emptied":
    "Een plugin verwijderde elk bestand, dus er is niets meer om te publiceren.",
  "history.reason.publish.sorter_failed":
    "Een sorteerder kon de uitvoer niet plaatsen.",
  "history.reason.publish.disk_full":
    "De schijf is vol of kan niet worden beschreven tijdens het publiceren.",
  "history.reason.publish.failed": "De uitvoer kon niet worden gepubliceerd.",
  "history.reason.plugin.job_failed":
    "Een plugin heeft de taak laten mislukken.",
  "history.reason.system.interrupted":
    "gonzbd stopte of herstartte terwijl de taak liep.",
  "history.reason.system.unknown": "De taak is mislukt.",
  "history.reason.user.cancelled": "Geannuleerd door de gebruiker.",
} satisfies Record<keyof typeof failureReasons, string>;
