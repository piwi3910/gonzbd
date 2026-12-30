import type { forecast } from "../en/forecast.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csForecast = {
  "forecast.class.likely": "Pravděpodobně se dokončí",
  "forecast.class.doubtful": "Nejisté",
  "forecast.class.unlikely": "Pravděpodobně se nedokončí",
  "forecast.class.unknown": "Bez předpovědi",
  "forecast.classShort.likely": "Pravděpodobně",
  "forecast.classShort.doubtful": "Nejisté",
  "forecast.classShort.unlikely": "Nepravděpodobně",
  "forecast.classShort.unknown": "Neznámé",
  "forecast.reason.sample_missing":
    "{missing} z {sampled} vzorkovaných článků chybí na všech serverech",
  "forecast.reason.sample_complete":
    "Všech {sampled} vzorkovaných článků je na některém serveru",
  "forecast.reason.sample_unavailable":
    "Žádný server se teď nepodařilo o tomto NZB dotázat",
  "forecast.reason.not_sampled":
    "Bez vzorku: žádný server nebyl o tomto NZB dotázán, předpověď vychází ze stáří, bloků PAR2 a měření vašich serverů",
  "forecast.reason.par2_short":
    "PAR2 pokrývá {coverage_pct} %, ale zdá se, že chybí {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 pokrývá {coverage_pct} % a zdá se, že chybí {missing_pct} %",
  "forecast.reason.par2_none": "Žádná obnovovací data PAR2",
  "forecast.reason.par2_unknown":
    "Data pro obnovu PAR2 jsou k dispozici, ale jejich velikost zatím není známa",
  "forecast.reason.age_rate":
    "Zveřejněno před {age}; vaše servery mají v tomto stáří úspěšnost {rate_pct} %",
  "forecast.reason.age_old":
    "Zveřejněno před {age}; pro toto stáří zatím není změřena žádná úspěšnost",
  "forecast.reason.no_evidence": "Zatím není z čeho předpověď vycházet",
  "forecast.age.days":
    "{count, plural, one {# dnem} few {# dny} many {# dne} other {# dny}}",
  "forecast.age.months":
    "{count, plural, one {# měsícem} few {# měsíci} many {# měsíce} other {# měsíci}}",
  "forecast.age.years":
    "{count, plural, one {# rokem} few {# roky} many {# roku} other {# lety}}",
  "forecast.reasons.aria": "Důvody předpovědi pro {name}",
  "forecast.note": "Odhad z malého vzorku článků, žádný příslib.",
  "forecast.queue.label": "Předpověď dokončení: {class}. {reason}",
  "forecast.card.title": "Předpověď dokončení",
  "forecast.card.sub": "Vytvořeno při přidání úlohy ze vzorku jejích článků.",
  "forecast.card.outcome": "Co se stalo: {what}",
  "forecast.outcome.completed": "úloha se dokončila",
  "forecast.outcome.failed": "úloha selhala",
  "forecast.outcome.cancelled": "úloha byla zrušena",
  "forecast.stats.title": "Přesnost předpovědí",
  "forecast.stats.sub":
    "Jak si předpovědi dokončení vedly oproti skutečnosti u úloh přidaných v tomto období",
  "forecast.stats.col.forecast": "Předpověď",
  "forecast.stats.col.completed": "Dokončeno",
  "forecast.stats.col.failed": "Selhalo",
  "forecast.stats.col.cancelled": "Zrušeno",
  "forecast.stats.col.pending": "Nedokončeno",
  "forecast.stats.likelyCompleted":
    "{pct} pravděpodobných úloh se dokončilo ({done} z {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} nepravděpodobných úloh selhalo ({done} z {total}).",
  "forecast.stats.noneEnded":
    "V tomto období zatím nebyla žádná předpověď porovnána s výsledkem.",
  "forecast.stats.overTime": "V čase",
  "forecast.stats.legend.likely": "Pravděpodobné úlohy, které se dokončily",
  "forecast.stats.legend.unlikely": "Nepravděpodobné úlohy, které selhaly",
  "forecast.stats.chartAria":
    "Podíl pravděpodobných úloh, které se dokončily, a nepravděpodobných úloh, které selhaly, po dnech",
  "forecast.stats.table": "Předpověď a výsledek",
  "forecast.band.lt_1d": "<1 den",
  "forecast.band.lt_7d": "<1 týden",
  "forecast.band.lt_30d": "<1 měsíc",
  "forecast.band.lt_1y": "<1 rok",
  "forecast.band.lt_3y": "<3 roky",
  "forecast.band.older": "Starší",
  "forecast.providers.title": "Přínos poskytovatelů",
  "forecast.providers.sub":
    "Úspěšnost podle stáří článku a články, které dodal pouze daný server",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Unikátní",
  "forecast.providers.col.backup": "Dotázán jako záloha",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} unikátních",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "záložní",
  "forecast.providers.off": "vypnuto",
  "forecast.providers.removed": "odebrán",
  "forecast.providers.empty": "V tomto období zatím nic nebylo změřeno.",
  "forecast.providers.footnote":
    "Úspěšnost je podíl článků, které server měl, mezi články, které měl nebo neměl, když byl dotázán jako první; vypršení času nebo přerušené připojení se mu nezapočítává. Unikátní články jsou ty, které server dodal poté, co je jiný server nemohl dodat, takže server dotazovaný jako první, který má vše, žádné nevykazuje.",
  "forecast.providers.table":
    "Úspěšnost poskytovatelů a unikátní přínos podle stáří článku",
  "forecast.providers.drop.title": "{name} v tomto období přináší málo",
  "forecast.providers.drop.body":
    "{unique} z {articles} článků ({share}) pochází pouze z tohoto serveru a jako záloha byl dotázán {lookups}krát. Jde o návrh vycházející z těchto čísel, ne o verdikt: může stále chránit články, které se v tomto období neobjevily. Pokud vás stojí peníze, zvažte, zda jej ponechat.",
  "forecast.providers.drop.rule":
    "Návrh se zobrazí u povoleného serveru, který byl jako záloha dotázán alespoň {lookups}krát, pokud servery dodaly společně alespoň {articles} článků a on sám dodal méně než {share} z nich.",
  "forecast.ranking.title": "Řadit servery podle úspěšnosti",
  "forecast.ranking.help":
    "Seřadí servery stejné priority a role podle toho, jak často článek měly, pro dané stáří článku. Server se nikdy nepřesune přes úroveň priority ani roli; při shodě rozhoduje nastavené pořadí, které platí, dokud není změřeno dost dat. Pořadí je jen preference: článek jde k nejlépe hodnocenému serveru s volným připojením a hned k dalšímu, pokud nejlepší žádné nemá, takže všechna připojení zůstávají využita a celková rychlost neklesá.",
  "forecast.ranking.switch":
    "Řadit servery stejné priority podle změřené úspěšnosti",
  "forecast.ranking.evidence":
    "Server potřebuje {min} dotazů v daném věkovém pásmu, než se v něm porovnává.",
  "forecast.ranking.error": "Řazení se nepodařilo změnit",
} satisfies Record<keyof typeof forecast, string>;
