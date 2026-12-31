import type { forecast } from "../en/forecast.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plForecast = {
  "forecast.class.likely": "Prawdopodobnie się ukończy",
  "forecast.class.doubtful": "Wątpliwe",
  "forecast.class.unlikely": "Raczej się nie ukończy",
  "forecast.class.unknown": "Brak prognozy",
  "forecast.classShort.likely": "Prawdopodobne",
  "forecast.classShort.doubtful": "Wątpliwe",
  "forecast.classShort.unlikely": "Mało prawdopodobne",
  "forecast.classShort.unknown": "Nieznane",
  "forecast.reason.sample_missing":
    "Brakujące artykuły w próbce: {missing} z {sampled}, na wszystkich serwerach",
  "forecast.reason.sample_complete":
    "Wszystkie {sampled} artykuły z próbki są na serwerze",
  "forecast.reason.sample_unavailable":
    "Żadnego serwera nie dało się teraz zapytać o ten NZB",
  "forecast.reason.not_sampled":
    "Bez próbki: żaden serwer nie został zapytany o ten NZB, prognoza opiera się na jego wieku, blokach PAR2 i pomiarach Twoich serwerów",
  "forecast.reason.par2_short":
    "PAR2 pokrywa {coverage_pct} %, ale wygląda na to, że brakuje {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 pokrywa {coverage_pct} %, a wygląda na to, że brakuje {missing_pct} %",
  "forecast.reason.par2_none": "Brak danych odzyskiwania PAR2",
  "forecast.reason.par2_unknown":
    "Dane naprawcze PAR2 są dostępne, ale ich rozmiar nie jest jeszcze znany",
  "forecast.reason.age_rate":
    "Opublikowano {age} temu; Twoje serwery mają w tym wieku {rate_pct} % powodzenia",
  "forecast.reason.age_old":
    "Opublikowano {age} temu; dla tego wieku nie zmierzono jeszcze skuteczności",
  "forecast.reason.no_evidence": "Nie ma jeszcze podstaw do prognozy",
  "forecast.age.days":
    "{count, plural, one {# dzień} few {# dni} many {# dni} other {# dnia}}",
  "forecast.age.months":
    "{count, plural, one {# miesiąc} few {# miesiące} many {# miesięcy} other {# miesiąca}}",
  "forecast.age.years":
    "{count, plural, one {# rok} few {# lata} many {# lat} other {# roku}}",
  "forecast.reasons.aria": "Powody prognozy dla: {name}",
  "forecast.note":
    "Przewidywanie na podstawie małej próbki artykułów, a nie obietnica.",
  "forecast.queue.label": "Prognoza ukończenia: {class}. {reason}",
  "forecast.card.title": "Prognoza ukończenia",
  "forecast.card.sub":
    "Sporządzona po dodaniu zadania, na podstawie próbki jego artykułów.",
  "forecast.card.outcome": "Co się stało: {what}",
  "forecast.outcome.completed": "zadanie zostało ukończone",
  "forecast.outcome.failed": "zadanie nie powiodło się",
  "forecast.outcome.cancelled": "zadanie zostało anulowane",
  "forecast.stats.title": "Trafność prognoz",
  "forecast.stats.sub":
    "Jak prognozy ukończenia wypadły na tle rzeczywistości, dla zadań dodanych w tym zakresie",
  "forecast.stats.col.forecast": "Prognoza",
  "forecast.stats.col.completed": "Ukończone",
  "forecast.stats.col.failed": "Nieudane",
  "forecast.stats.col.cancelled": "Anulowane",
  "forecast.stats.col.pending": "Niezakończone",
  "forecast.stats.likelyCompleted":
    "Ukończono {pct} prawdopodobnych zadań ({done} z {total}).",
  "forecast.stats.unlikelyFailed":
    "Nie powiodło się {pct} mało prawdopodobnych zadań ({done} z {total}).",
  "forecast.stats.noneEnded":
    "W tym zakresie żadnej prognozy nie porównano jeszcze z wynikiem.",
  "forecast.stats.overTime": "W czasie",
  "forecast.stats.legend.likely": "Prawdopodobne zadania, które się ukończyły",
  "forecast.stats.legend.unlikely":
    "Mało prawdopodobne zadania, które się nie powiodły",
  "forecast.stats.chartAria":
    "Odsetek prawdopodobnych zadań, które się ukończyły, i mało prawdopodobnych, które się nie powiodły, dziennie",
  "forecast.stats.table": "Prognoza a wynik",
  "forecast.band.lt_1d": "<1 dnia",
  "forecast.band.lt_7d": "<1 tygodnia",
  "forecast.band.lt_30d": "<1 miesiąca",
  "forecast.band.lt_1y": "<1 roku",
  "forecast.band.lt_3y": "<3 lat",
  "forecast.band.older": "Starsze",
  "forecast.providers.title": "Wkład dostawców",
  "forecast.providers.sub":
    "Skuteczność według wieku artykułu oraz artykuły dostarczone tylko przez dany serwer",
  "forecast.providers.col.server": "Serwer",
  "forecast.providers.col.unique": "Unikalne",
  "forecast.providers.col.backup": "Pytany jako zapasowy",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "Unikalne: {count}",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "zapasowy",
  "forecast.providers.off": "wył.",
  "forecast.providers.removed": "usunięty",
  "forecast.providers.empty": "W tym zakresie nic jeszcze nie zmierzono.",
  "forecast.providers.footnote":
    "Skuteczność to artykuły, które serwer miał, w stosunku do artykułów, które miał lub których brakowało, gdy był pytany jako pierwszy; przekroczenie czasu ani zerwane połączenie nie liczą się na jego niekorzyść. Artykuły unikalne to te, które serwer dostarczył, gdy inny serwer nie mógł, więc serwer pytany jako pierwszy, który ma wszystko, nie ma ich wcale.",
  "forecast.providers.table":
    "Skuteczność dostawców i wkład unikalny według wieku artykułu",
  "forecast.providers.drop.title": "{name} niewiele wnosi w tym zakresie",
  "forecast.providers.drop.body":
    "{unique} z {articles} artykułów ({share}) pochodziło tylko z tego serwera, a jako zapasowy był pytany {lookups} razy. To sugestia oparta na tych liczbach, a nie wyrok: serwer może nadal chronić artykuły, które nie pojawiły się w tym zakresie. Jeśli kosztuje Cię pieniądze, warto rozważyć jego utrzymywanie.",
  "forecast.providers.drop.rule":
    "Sugestia pojawia się dla włączonego serwera, który był pytany jako zapasowy co najmniej {lookups} razy, gdy serwery razem dostarczyły co najmniej {articles} artykułów, a on sam dostarczył mniej niż {share} z nich.",
  "forecast.ranking.title": "Uszereguj serwery według skuteczności",
  "forecast.ranking.help":
    "Porządkuje serwery o tym samym priorytecie i roli według tego, jak często miały artykuł, dla danego wieku artykułu. Serwer nigdy nie przechodzi między poziomami priorytetu ani rolami, a skonfigurowana kolejność rozstrzyga remisy i obowiązuje, dopóki nie zostanie zmierzone dość danych. Kolejność jest tylko preferencją: artykuł trafia do najlepiej ocenianego serwera z wolnym połączeniem, a gdy najlepszy go nie ma, od razu do następnego, więc każde połączenie pozostaje w użyciu, a łączna prędkość nie spada.",
  "forecast.ranking.switch":
    "Szereguj serwery o tym samym priorytecie według zmierzonej skuteczności",
  "forecast.ranking.evidence":
    "Serwer potrzebuje {min} zapytań w przedziale wieku, zanim zostanie w nim porównany.",
  "forecast.ranking.error": "Nie udało się zmienić rankingu",
} satisfies Record<keyof typeof forecast, string>;
