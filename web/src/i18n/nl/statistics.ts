import type { statistics } from "../en/statistics.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlStatistics = {
  "statistics.model.days": "{count, plural, one {# dag} other {# dagen}}",
  "statistics.model.overHours": ">{n} u",
  "statistics.model.hoursRange": "{from}–{to} u",
  "statistics.model.other": "Overig",
  "statistics.reason.missing_articles": "Te veel ontbrekende artikelen",
  "statistics.reason.password": "Archiefwachtwoord onjuist of ontbreekt",
  "statistics.reason.nzb_fetch": "NZB ophalen mislukt",
  "statistics.reason.no_space": "Schijfruimte op",
  "statistics.reason.repair_failed": "Herstel mislukt",
  "statistics.reason.extract_failed": "Uitpakken mislukt",
  "statistics.reason.interrupted": "Onderbroken door een herstart",
  "statistics.reason.cancelled": "Geannuleerd",
  "statistics.reason.other": "Overige redenen",
  "statistics.hooks.loadError": "De statistieken konden niet worden geladen",
  "statistics.page.eyebrow": "Inzichten",
  "statistics.page.title": "Statistieken",
  "statistics.page.sub":
    "Wat gonzbd voor je heeft gedaan, gemeten aan de hand van taakgegevens en serverteller",
  "statistics.page.range.aria": "Periode",
  "statistics.page.range.all": "Alles",
  "statistics.page.export": "Exporteren",
  "statistics.page.loadError": "De statistieken konden niet worden geladen",
  "statistics.page.loading": "Statistieken laden…",
  "statistics.cards.downloaded": "Gedownload",
  "statistics.cards.fromCounters": "uit de tellers van de servers",
  "statistics.cards.vsPrevious": "t.o.v. de vorige {span}",
  "statistics.cards.jobsFinished": "Afgeronde taken",
  "statistics.cards.noneInRange": "geen in deze periode",
  "statistics.cards.succeeded": "{rate} geslaagd",
  "statistics.cards.avgSpeed": "Gemiddelde snelheid",
  "statistics.cards.noSamples": "nog geen downloads gemeten",
  "statistics.cards.whileDownloading": "tijdens het downloaden",
  "statistics.cards.savedByRepair": "Gered door herstel",
  "statistics.cards.jobsUnit": "taken",
  "statistics.cards.wouldHaveFailed": "zouden zonder par2 zijn mislukt",
  "statistics.cards.fallbackUsed": "Reserve gebruikt",
  "statistics.cards.noArticles": "nog geen artikelen geteld",
  "statistics.cards.fallbackShare":
    "van de artikelen, {size} van reserveservers",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (week): {size}",
  "statistics.volume.title": "Dagelijks volume",
  "statistics.volume.sub":
    "Volume per {per, select, day {dag} week {week} other {maand}}, per {by, select, server {server} other {categorie}}",
  "statistics.volume.server": "Server",
  "statistics.volume.category": "Categorie",
  "statistics.volume.splitAria": "Volume splitsen per",
  "statistics.volume.loadingSplit": "Verdeling laden…",
  "statistics.volume.empty": "In deze periode is niets gedownload.",
  "statistics.volume.aria":
    "Volume per {per, select, day {dag} week {week} other {maand}} per {by, select, server {server} other {categorie}}, {series}",
  "statistics.missing.title": "Ontbrekende artikelen per server",
  "statistics.missing.sub": "% van de opgevraagde artikelen, per dag",
  "statistics.missing.aria":
    "Aandeel van de opgevraagde artikelen dat als ontbrekend is gemeld, per server",
  "statistics.missing.empty":
    "In deze periode zijn nog geen artikelresultaten geteld.",
  "statistics.category.title": "Per categorie",
  "statistics.category.col.category": "Categorie",
  "statistics.category.col.share": "Aandeel van de bytes",
  "statistics.category.col.volume": "Volume",
  "statistics.category.col.jobs": "Taken",
  "statistics.category.col.success": "Succes",
  "statistics.category.empty": "In deze periode zijn geen taken afgerond.",
  "statistics.heat.title": "Wanneer er gedownload wordt",
  "statistics.heat.sub": "Gemiddelde snelheid per uur van de dag en weekdag",
  "statistics.heat.empty":
    "Geen snelheidsmetingen in deze periode. Ze worden verzameld terwijl er gedownload wordt.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "inactief",
  "statistics.heat.aria": "Gemiddelde snelheid per weekdag en uur",
  "statistics.heat.ariaOverall":
    "Gemiddelde snelheid per weekdag en uur, {speed} in totaal",
  "statistics.duration.title": "Tijd tot klaar",
  "statistics.duration.sub":
    "Taken naar totaal aantal minuten van wachtrij tot uitvoer",
  "statistics.duration.empty": "In deze periode zijn geen taken voltooid.",
  "statistics.duration.aria":
    "Voltooide taken naar minuten van wachtrij tot uitvoer",
  "statistics.failure.title": "Waarom taken mislukten",
  "statistics.failure.sub":
    "{count, plural, one {# mislukking} other {# mislukkingen}} in deze periode",
  "statistics.failure.empty":
    "In deze periode is geen taak mislukt of geannuleerd.",
  "statistics.quota.title": "Quotumverwachting",
  "statistics.quota.sub": "{name} bij het tempo van de afgelopen 7 dagen",
  "statistics.quota.subNone": "Servers met een quotum",
  "statistics.quota.empty":
    "Geen enkele server heeft een quotum. Stel er een in bij een server om te zien wanneer het op is.",
  "statistics.quota.used": "{used} van {total} gebruikt",
  "statistics.quota.noTraffic":
    "De afgelopen 7 dagen was er geen verkeer, dus er valt niets te voorspellen.",
  "statistics.quota.lasts":
    "Bij {rate} per dag gaat het quotum nog ongeveer {days} mee, tot rond {date}.",
  "statistics.quota.days": "{count, plural, one {# dag} other {# dagen}}",
  "statistics.quota.priced":
    "Kosten van de reserveservers deze maand: {amount}.",
  "statistics.quota.pricedTop":
    "Kosten van de reserveservers deze maand: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "duurste taak",
  "statistics.quota.blockTip": "Minder blokken gebruiken",
  "statistics.quota.noCost": "Nog geen kosten",
  "statistics.quota.noCostBody":
    "Gonzbd legt elke dag vast hoeveel bytes elke server levert, dus de kosten verschijnen hier zodra een server een prijs heeft.",
  "statistics.users.title": "Gebruik per gebruiker",
  "statistics.users.col.user": "Gebruiker",
  "statistics.users.col.bytes": "Gedownload",
  "statistics.users.col.allowance": "Ruimte",
  "statistics.users.col.completed": "Voltooid",
  "statistics.users.col.failed": "Mislukt",
  "statistics.users.system": "Systeem",
  "statistics.users.none": "Geen",
  "statistics.users.empty": "Geen downloads in deze periode",
} satisfies Record<keyof typeof statistics, string>;
