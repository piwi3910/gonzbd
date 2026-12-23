import type { failureReasons } from "../en/failureReasons.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csFailureReasons = {
  "history.reason.intake.fetch_failed":
    "NZB se nepodařilo stáhnout z jeho adresy URL.",
  "history.reason.intake.nzb_invalid":
    "NZB je neplatný nebo používá něco, co gonzbd nepodporuje.",
  "history.reason.intake.nzb_empty": "NZB neobsahuje žádné soubory.",
  "history.reason.intake.nzb_too_large": "NZB je větší než povolený limit.",
  "history.reason.intake.duplicate":
    "Stažení se stejným obsahem nebo názvem už existuje: {original}.",
  "history.reason.download.articles_missing":
    "Chybí {missing} z {total} článků na všech serverech a žádná data pro obnovu je nepokrývají.",
  "history.reason.download.health_check":
    "Kontrola stavu před stahováním našla na serverech jen asi {percent} % článků.",
  "history.reason.download.cannot_complete":
    "Chybí {missing} z {total} článků na všech serverech, úlohu proto nelze dokončit a byla předčasně zastavena.",
  "history.reason.download.nzb_gaps":
    "V NZB chybí články nebo jsou soubory kratší, než je uvedeno, takže by výstup měl mezery.",
  "history.reason.download.past_retention":
    "Vydání je starší než retence všech serverů.",
  "history.reason.download.server_auth":
    "Server odmítl přihlášení, a články proto nešlo stáhnout: {servers}.",
  "history.reason.download.servers_unavailable":
    "Servery byly nedostupné, a články proto nešlo stáhnout: {servers}.",
  "history.reason.download.disk_full":
    "Disk je při stahování plný nebo na něj nelze zapisovat.",
  "history.reason.download.failed": "Stahování skončilo chybou.",
  "history.reason.download.checksum_mismatch":
    "Stažený soubor neodpovídá svému kontrolnímu součtu, proto nebylo nic zveřejněno.",
  "history.reason.verify.failed": "Ověření stažených souborů selhalo.",
  "history.reason.repair.insufficient":
    "Poškozených nebo chybějících bloků je {bad}, ale existuje jen {available} opravných bloků.",
  "history.reason.repair.failed": "Oprava PAR2 selhala.",
  "history.reason.repair.par2_invalid":
    "Soubory PAR2 jsou neplatné, soubory proto nelze ověřit ani opravit.",
  "history.reason.unpack.password_wrong": "Heslo archivu je nesprávné.",
  "history.reason.unpack.password_missing": "Archiv vyžaduje heslo.",
  "history.reason.unpack.encrypted":
    "Archiv je šifrovaný a žádné známé heslo ho neotevře.",
  "history.reason.unpack.crc":
    "Archiv je poškozený (chyba kontrolního součtu).",
  "history.reason.unpack.volume_missing": "Chybí díl archivu: {name}.",
  "history.reason.unpack.unsupported":
    "Formát nebo metoda archivu není podporována.",
  "history.reason.unpack.limit":
    "Archiv je větší, než povolují limity rozbalování.",
  "history.reason.unpack.no_files": "Archivy neobsahují žádné soubory.",
  "history.reason.unpack.disk_full":
    "Disk je při rozbalování plný nebo na něj nelze zapisovat.",
  "history.reason.unpack.unwanted_extension":
    "Byl nalezen soubor s nežádoucí příponou.",
  "history.reason.unpack.failed": "Rozbalení selhalo.",
  "history.reason.publish.nothing": "Není co zveřejnit.",
  "history.reason.publish.plugin_refused":
    "Zásuvný modul odmítl úlohu před zveřejněním.",
  "history.reason.publish.plugin_emptied":
    "Zásuvný modul odstranil všechny soubory, takže není co zveřejnit.",
  "history.reason.publish.sorter_failed": "Třídič nedokázal umístit výstup.",
  "history.reason.publish.disk_full":
    "Disk je při zveřejňování plný nebo na něj nelze zapisovat.",
  "history.reason.publish.failed": "Výstup se nepodařilo zveřejnit.",
  "history.reason.plugin.job_failed":
    "Zásuvný modul úlohu označil za selhanou.",
  "history.reason.system.interrupted":
    "gonzbd se zastavil nebo restartoval, zatímco úloha běžela.",
  "history.reason.system.unknown": "Úloha selhala.",
  "history.reason.user.cancelled": "Zrušeno uživatelem.",
} satisfies Record<keyof typeof failureReasons, string>;
