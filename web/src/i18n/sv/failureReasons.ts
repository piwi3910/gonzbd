import type { failureReasons } from "../en/failureReasons.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svFailureReasons = {
  "history.reason.intake.fetch_failed":
    "NZB-filen gick inte att hämta från sin URL.",
  "history.reason.intake.nzb_invalid":
    "NZB-filen är ogiltig eller använder något som gonzbd inte stöder.",
  "history.reason.intake.nzb_empty": "NZB-filen listar inga filer.",
  "history.reason.intake.nzb_too_large":
    "NZB-filen är större än storleksgränsen.",
  "history.reason.intake.duplicate":
    "En nedladdning med samma innehåll eller namn finns redan: {original}.",
  "history.reason.download.articles_missing":
    "{missing} av {total} artiklar saknas på varje server, och inga återställningsdata täcker dem.",
  "history.reason.download.health_check":
    "Hälsokontrollen före nedladdningen hittade bara cirka {percent}% av artiklarna på servrarna.",
  "history.reason.download.cannot_complete":
    "{missing} av {total} artiklar saknas på varje server, så jobbet kan inte slutföras och stoppades tidigt.",
  "history.reason.download.nzb_gaps":
    "NZB-filen saknar artiklar, eller filer är kortare än angivet, så resultatet skulle få hål.",
  "history.reason.download.past_retention":
    "Utgåvan är äldre än lagringstiden hos varje server.",
  "history.reason.download.server_auth":
    "En server nekade inloggningen, så artiklar kunde inte hämtas: {servers}.",
  "history.reason.download.servers_unavailable":
    "Servrar var onåbara, så artiklar kunde inte hämtas: {servers}.",
  "history.reason.download.disk_full":
    "Disken är full eller går inte att skriva till under nedladdningen.",
  "history.reason.download.failed": "Nedladdningen stoppades av ett fel.",
  "history.reason.download.checksum_mismatch":
    "Den hämtade filen stämmer inte med sin kontrollsumma, så ingenting publicerades.",
  "history.reason.verify.failed":
    "Verifieringen av de nedladdade filerna misslyckades.",
  "history.reason.repair.insufficient":
    "{bad} block är skadade eller saknas, men det finns bara {available} återställningsblock.",
  "history.reason.repair.failed": "PAR2-reparationen misslyckades.",
  "history.reason.repair.par2_invalid":
    "PAR2-filerna är ogiltiga, så filerna kan inte verifieras eller repareras.",
  "history.reason.unpack.password_wrong": "Arkivets lösenord är fel.",
  "history.reason.unpack.password_missing": "Arkivet kräver ett lösenord.",
  "history.reason.unpack.encrypted":
    "Arkivet är krypterat och inget känt lösenord öppnar det.",
  "history.reason.unpack.crc": "Arkivet är skadat (kontrollsummefel).",
  "history.reason.unpack.volume_missing": "En volym i arkivet saknas: {name}.",
  "history.reason.unpack.unsupported":
    "Arkivformatet eller metoden stöds inte.",
  "history.reason.unpack.limit":
    "Arkivet är större än vad uppackningsgränserna tillåter.",
  "history.reason.unpack.no_files": "Arkiven innehåller inga filer.",
  "history.reason.unpack.disk_full":
    "Disken är full eller går inte att skriva till under uppackningen.",
  "history.reason.unpack.unwanted_extension":
    "En fil med ett oönskat filtillägg hittades.",
  "history.reason.unpack.failed": "Uppackningen misslyckades.",
  "history.reason.publish.nothing": "Det finns inget att publicera.",
  "history.reason.publish.plugin_refused":
    "Ett tillägg avvisade jobbet innan det publicerades.",
  "history.reason.publish.plugin_emptied":
    "Ett tillägg tog bort alla filer, så det finns inget kvar att publicera.",
  "history.reason.publish.sorter_failed":
    "En sorterare kunde inte placera resultatet.",
  "history.reason.publish.disk_full":
    "Disken är full eller går inte att skriva till under publiceringen.",
  "history.reason.publish.failed": "Resultatet kunde inte publiceras.",
  "history.reason.plugin.job_failed": "Ett tillägg underkände jobbet.",
  "history.reason.system.interrupted":
    "gonzbd stoppades eller startades om medan jobbet pågick.",
  "history.reason.system.unknown": "Jobbet misslyckades.",
  "history.reason.user.cancelled": "Avbrutet av användaren.",
} satisfies Record<keyof typeof failureReasons, string>;
