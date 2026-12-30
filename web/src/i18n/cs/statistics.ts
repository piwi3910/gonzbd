import type { statistics } from "../en/statistics.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csStatistics = {
  "statistics.model.days":
    "{count, plural, one {# den} few {# dny} many {# dne} other {# dní}}",
  "statistics.model.overHours": ">{n} h",
  "statistics.model.hoursRange": "{from}–{to} h",
  "statistics.model.other": "Ostatní",
  "statistics.reason.missing_articles": "Příliš mnoho chybějících článků",
  "statistics.reason.password": "Heslo archivu chybné nebo chybí",
  "statistics.reason.nzb_fetch": "Stažení NZB selhalo",
  "statistics.reason.no_space": "Došlo místo na disku",
  "statistics.reason.repair_failed": "Oprava selhala",
  "statistics.reason.extract_failed": "Rozbalení selhalo",
  "statistics.reason.interrupted": "Přerušeno restartem",
  "statistics.reason.cancelled": "Zrušeno",
  "statistics.reason.other": "Jiné důvody",
  "statistics.hooks.loadError": "Statistiky se nepodařilo načíst",
  "statistics.page.eyebrow": "Přehledy",
  "statistics.page.title": "Statistiky",
  "statistics.page.sub":
    "Co Gonzo pro vás udělal, změřeno ze záznamů úloh a čítačů serverů",
  "statistics.page.range.aria": "Rozsah",
  "statistics.page.range.all": "Vše",
  "statistics.page.export": "Exportovat",
  "statistics.page.loadError": "Statistiky se nepodařilo načíst",
  "statistics.page.loading": "Načítání statistik…",
  "statistics.cards.downloaded": "Staženo",
  "statistics.cards.fromCounters": "podle čítačů serverů",
  "statistics.cards.vsPrevious": "oproti předchozímu: {span}",
  "statistics.cards.jobsFinished": "Dokončené úlohy",
  "statistics.cards.noneInRange": "v tomto rozsahu žádné",
  "statistics.cards.succeeded": "úspěšných: {rate}",
  "statistics.cards.succeededRecovered":
    "{rate} úspěšných, {recovered} obnoveno v jiném protokolu",
  "statistics.cards.avgSpeed": "Průměrná rychlost",
  "statistics.cards.noSamples": "zatím nevzorkováno žádné stahování",
  "statistics.cards.whileDownloading": "během stahování",
  "statistics.cards.savedByRepair": "Zachráněno opravou",
  "statistics.cards.jobsUnit": "úloh",
  "statistics.cards.wouldHaveFailed": "by bez par2 selhalo",
  "statistics.cards.fallbackUsed": "Použito záložních",
  "statistics.cards.noArticles": "zatím nespočítány žádné články",
  "statistics.cards.fallbackShare": "článků, {size} ze záložních serverů",
  "statistics.volume.tip": "{label}: {size}",
  "statistics.volume.tipWeek": "{label} (týden): {size}",
  "statistics.volume.title": "Denní objem",
  "statistics.volume.sub":
    "Objem za {per, select, day {den} week {týden} other {měsíc}} podle {by, select, server {serveru} protocol {protokolu} other {kategorie}}",
  "statistics.volume.server": "Server",
  "statistics.volume.category": "Kategorie",
  "statistics.volume.protocol": "Protokol",
  "statistics.volume.splitAria": "Rozdělit objem podle",
  "statistics.volume.loadingSplit": "Načítání rozdělení…",
  "statistics.volume.empty": "V tomto rozsahu se nic nestáhlo.",
  "statistics.volume.aria":
    "Objem za {per, select, day {den} week {týden} other {měsíc}} podle {by, select, server {serveru} protocol {protokolu} other {kategorie}}, {series}",
  "statistics.missing.title": "Chybějící články podle serveru",
  "statistics.missing.sub": "% vyžádaných článků, denně",
  "statistics.missing.aria":
    "Podíl vyžádaných článků nahlášených jako chybějící, podle serveru",
  "statistics.missing.empty":
    "V tomto rozsahu zatím nebyly spočítány žádné výsledky článků.",
  "statistics.protocol.col.protocol": "Protokol",
  "statistics.protocol.title": "Podle protokolu",
  "statistics.protocol.name.nzb": "Usenet",
  "statistics.protocol.name.http": "HTTP",
  "statistics.protocol.name.torrent": "BitTorrent",
  "statistics.protocol.name.remote": "Vzdálené soubory",
  "statistics.protocol.name.debrid": "Debrid",
  "statistics.category.title": "Podle kategorie",
  "statistics.category.col.category": "Kategorie",
  "statistics.category.col.share": "Podíl bajtů",
  "statistics.category.col.volume": "Objem",
  "statistics.category.col.jobs": "Úlohy",
  "statistics.category.col.success": "Úspěšnost",
  "statistics.category.empty": "V tomto rozsahu nebyla dokončena žádná úloha.",
  "statistics.heat.title": "Kdy stahování běží",
  "statistics.heat.sub": "Průměrná rychlost podle hodiny dne a dne v týdnu",
  "statistics.heat.empty":
    "V tomto rozsahu nejsou vzorky rychlosti. Sbírají se během stahování.",
  "statistics.heat.tip": "{day} {hour}:00 · {value}",
  "statistics.heat.idle": "nečinné",
  "statistics.heat.aria": "Průměrná rychlost podle dne v týdnu a hodiny",
  "statistics.heat.ariaOverall":
    "Průměrná rychlost podle dne v týdnu a hodiny, celkem {speed}",
  "statistics.duration.title": "Doba do dokončení",
  "statistics.duration.sub":
    "Úlohy podle celkového počtu minut od zařazení do výstupu",
  "statistics.duration.empty": "V tomto rozsahu nebyla dokončena žádná úloha.",
  "statistics.duration.aria":
    "Dokončené úlohy podle minut od zařazení do výstupu",
  "statistics.failure.title": "Proč úlohy selhaly",
  "statistics.failure.sub":
    "{count, plural, one {# selhání} few {# selhání} many {# selhání} other {# selhání}} v rozsahu",
  "statistics.failure.empty":
    "V tomto rozsahu nebyla žádná úloha neúspěšná ani zrušená.",
  "statistics.quota.title": "Předpověď kvóty",
  "statistics.quota.sub": "{name} při jeho tempu za posledních 7 dní",
  "statistics.quota.subNone": "Servery s kvótou",
  "statistics.quota.empty":
    "Žádný server nemá kvótu. Nastavte ji u serveru, abyste viděli, kdy se vyčerpá.",
  "statistics.quota.used": "využito {used} z {total}",
  "statistics.quota.noTraffic":
    "Za posledních 7 dní žádný provoz, takže není co předpovídat.",
  "statistics.quota.lasts":
    "Při {rate} za den kvóta vydrží asi {days}, zhruba do {date}.",
  "statistics.quota.days":
    "{count, plural, one {# den} few {# dny} many {# dne} other {# dní}}",
  "statistics.quota.priced":
    "Náklady na záložní servery tento měsíc: {amount}.",
  "statistics.quota.pricedTop":
    "Náklady na záložní servery tento měsíc: {amount}; {job} {jobCost}.",
  "statistics.quota.topJob": "nejdražší úloha",
  "statistics.quota.blockTip": "Nižší využití bloků",
  "statistics.quota.noCost": "Zatím žádné náklady",
  "statistics.quota.noCostBody":
    "Gonzo zaznamenává bajty, které každý server denně dodá, takže náklady se zde objeví, jakmile bude mít server cenu.",
  "statistics.users.title": "Využití podle uživatele",
  "statistics.users.col.user": "Uživatel",
  "statistics.users.col.bytes": "Staženo",
  "statistics.users.col.allowance": "Příděl",
  "statistics.users.col.completed": "Dokončeno",
  "statistics.users.col.failed": "Selhalo",
  "statistics.users.system": "Systém",
  "statistics.users.none": "Žádný",
  "statistics.users.empty": "V tomto rozsahu žádná stahování",
} satisfies Record<keyof typeof statistics, string>;
