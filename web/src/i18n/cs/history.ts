import type { history } from "../en/history.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Zopakujte raději stahování nebo přidejte odkaz znovu.",
  "history.details.cannotRerunBody.remote":
    "{text} Zopakujte raději stahování nebo přidejte soubor znovu.",
  "history.details.cannotRerunBody.torrent":
    "{text} Zopakujte raději stahování nebo přidejte torrent znovu.",
  "history.details.droppedMirrors": "Vyřazená zrcadla",
  "history.details.retryHint.debrid":
    "Opakování znovu požádá službu o soubory a naváže na to, co je na disku. ",
  "history.details.retryHint.http":
    "Opakování stáhne soubor znovu z jeho adresy a naváže na to, co je na disku, pokud server povoluje obnovení. ",
  "history.details.retryHint.remote":
    "Opakování zkopíruje soubory znovu ze zdroje a naváže na to, co je na disku. ",
  "history.details.retryHint.torrent":
    "Opakování se znovu připojí k roji a naváže na části, které jsou na disku stále ověřené. ",
  "history.details.seeding": "Seedování",
  "history.details.servedBy": "Staženo z",
  "history.details.uploaded": "Odesláno",
  "history.failure.articles_missing": "Chybějící články na všech serverech",
  "history.failure.failed.debrid": "Stahování přes debrid selhalo",
  "history.failure.failed.http": "Stahování z webu selhalo",
  "history.failure.failed.remote": "Vzdálený přenos selhal",
  "history.failure.failed.torrent": "Stahování torrentu selhalo",
  "history.failure.fetch_failed.source": "Ke zdroji se nepodařilo připojit",
  "history.failure.fetch_failed.torrent": "Torrent se nepodařilo stáhnout",
  "history.failure.repair_insufficient": "Nedostatek dat pro opravu",
  "history.failure.password_required": "Vyžadováno heslo",
  "history.failure.encrypted_no_password": "Žádné heslo archiv neotevře",
  "history.failure.unwanted_extension": "Nežádoucí soubor",
  "history.failure.no_space": "Došlo místo na disku",
  "history.failure.fetch_failed": "NZB se nepodařilo stáhnout",
  "history.failure.verify_failed": "Ověření selhalo",
  "history.failure.extract_failed": "Rozbalení selhalo",
  "history.failure.publish_failed": "Výstup se nepodařilo zveřejnit",
  "history.failure.interrupted": "Přerušeno",
  "history.failure.past_retention": "Starší, než servery uchovávají",
  "history.failure.failed": "Selhalo",
  "history.data.loadError": "Historii se nepodařilo načíst",
  "history.failure.verify_failed.http": "Kontrolní součet neodpovídá",
  "history.failure.verify_failed.torrent": "Části neprošly kontrolou",
  "history.model.finished.today": "Dnes {time}",
  "history.model.finished.yesterday": "Včera {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Spojení se zdrojem",
  "history.model.stage.fetchTorrent": "Stažení torrentu",
  "history.model.stage.verifyChecksum": "Kontrolní součet",
  "history.model.stage.verifyTorrent": "Kontrola částí",
  "history.model.took.hm": "{h} h {m} min",
  "history.model.took.ms": "{m} min {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} z {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Stažení NZB",
  "history.model.stage.download": "Stahování",
  "history.model.stage.verify": "Ověření",
  "history.model.stage.repair": "Oprava",
  "history.model.stage.extract": "Rozbalení",
  "history.model.stage.publish": "Zveřejnění",
  "history.model.outcome.completed": "Dokončeno",
  "history.model.outcome.repaired": "Opraveno",
  "history.model.outcome.failed": "Selhalo",
  "history.model.outcome.cancelled": "Zrušeno",
  "history.model.outputKept": "soubory ponechány v nedokončených",
  "history.retention.days":
    "{count, plural, one {# den} few {# dny} many {# dne} other {# dní}}",
  "history.retention.year": "1 rok",
  "history.retention.forever": "Navždy",
  "history.retention.never": "Nikdy",
  "history.retention.saved": "Retence uložena.",
  "history.retention.enterWhole": "Zadejte celé číslo, 0 nebo více.",
  "history.retention.title": "Retence",
  "history.retention.description":
    "Odstraňují se řádky historie; soubory na disku ne.",
  "history.retention.keepFor": "Uchovávat historii po dobu",
  "history.retention.keepFor.hint": "Starší řádky se mažou každou noc",
  "history.retention.keepAtMost": "Uchovávat nejvýše",
  "history.retention.keepAtMost.hint":
    "Platí limit, který nastane dřív; 0 ponechá všechny řádky",
  "history.retention.maxRows.aria": "Maximální počet řádků",
  "history.retention.archiveAfter": "Archivovat po",
  "history.retention.archiveAfter.hint":
    "Dokončené úlohy se přesunou do archivu a zmizí z historie API SABnzbd",
  "history.retention.keepDeleted": "Smazané úlohy ponechat v archivu",
  "history.retention.keepDeleted.hint":
    "Zapnuto: smazání přes API SABnzbd přesune dokončené úlohy do archivu. Vypnuto: odstraní je natrvalo",
  "history.retention.keepFailed": "Neúspěšné úlohy ponechat, dokud se nevyřídí",
  "history.details.rerunStarted":
    "Následné zpracování začalo znovu ze stažených souborů. Sledujte ho na stránce Stahování.",
  "history.details.stageAttempt": "{stage} · pokus {attempt} z {total}",
  "history.details.tookDownload": "stahování {time}",
  "history.details.tookPostprocess": "následné zpracování {time}",
  "history.details.jobId": "ID úlohy",
  "history.details.stage": "Fáze",
  "history.details.downloaded": "Staženo",
  "history.details.keptFiles": "Ponechané soubory",
  "history.details.keptCount":
    "{count, plural, one {# soubor} few {# soubory} many {# souboru} other {# souborů}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# soubor} few {# soubory} many {# souboru} other {# souborů}} · {size} nebo více",
  "history.details.size": "Velikost",
  "history.details.took": "Trvalo",
  "history.details.cost": "Náklady",
  "history.details.added": "Přidáno",
  "history.details.finished": "Dokončeno",
  "history.details.archive": "Archiv",
  "history.details.inArchive": "V archivu",
  "history.details.output": "Výstup",
  "history.details.addedBy": "Přidal",
  "history.details.addedByStatus": "{app} · stav {status}",
  "history.details.failedAt": "Selhalo ve fázi {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Smazat soubory",
  "history.details.markCompleted": "Označit jako dokončené",
  "history.details.retryPostprocess": "Zopakovat následné zpracování",
  "history.details.retryDownload": "Zopakovat stahování",
  "history.details.removeFromHistory": "Odebrat z historie",
  "history.details.noExplanation":
    "K této úloze nebylo zaznamenáno žádné vysvětlení.",
  "history.details.shortBlocks":
    "Souboru par2 stále chybí {count, plural, one {# blok} few {# bloky} many {# bloku} other {# bloků}}.",
  "history.details.markedTitle": "Ručně označeno jako dokončené",
  "history.details.markedBody":
    "Tato úloha selhala a byla označena jako dokončená. Její soubory zůstaly na místě a dokončení nebylo oznámeno.",
  "history.details.notImportedTitle": "Neimportováno",
  "history.details.notImportedBody":
    "Toto stahování skončilo a jeho složka je stále na místě: žádná aplikace si ho nevyzvedla. Zkontrolujte, zda aplikace, která ho přidala, umí číst {path}. Pokud soubory nepotřebujete, použijte níže Smazat soubory; Gonzo je sám nikdy neodstraní.",
  "history.details.cannotRerun": "Následné zpracování nelze spustit znovu",
  "history.details.cannotRerunBody":
    "{text} Zopakujte raději stahování nebo přidejte NZB znovu.",
  "history.details.missingByServer": "Chybí podle serveru",
  "history.details.missingPercent": "chybí {percent} %",
  "history.details.whatNext": "Co se stane dál",
  "history.details.appSeesFailure":
    "{app} uvidí selhání při dalším dotazu a může hledat jiné vydání. ",
  "history.details.retryReuses":
    "Opakování zde znovu využije již stažených {size}.",
  "history.details.retryQueues":
    "Opakování zde úlohu znovu zařadí do fronty; soubory ponechané z neúspěšného běhu se znovu využijí.",
  "history.details.stageLogs": "Protokoly fází",
  "history.details.noPostprocess":
    "Pro tuto úlohu neproběhlo žádné následné zpracování.",
  "history.details.stageSummary": "{stage}, pokus {attempt}: {result}",
  "history.details.stageOk": "uspělo",
  "history.details.stageFailed": "selhalo",
  "history.details.stageUnfinished": "nedokončeno",
  "history.details.stageOutcome": "Výsledek: {outcome}",
  "history.details.logAria": "Protokol fáze {stage}, pokus {attempt}",
  "history.details.noOutput": "(žádný výstup)",
  "history.details.stateChanges": "Změny stavu",
  "history.details.start": "start",
  "history.page.tab.all": "Vše",
  "history.page.col.outcome": "Výsledek",
  "history.page.col.size": "Velikost",
  "history.page.col.finished": "Dokončeno",
  "history.page.col.took": "Trvalo",
  "history.page.col.output": "Výstup",
  "history.page.col.actions": "Akce",
  "history.page.retryPartial":
    "Nepodařilo se zopakovat {failed} z {total} {total, plural, one {úlohy} few {úloh} many {úloh} other {úloh}}",
  "history.page.retried":
    "{count, plural, one {# úloha znovu zařazena} few {# úlohy znovu zařazeny} many {# úlohy znovu zařazeny} other {# úloh znovu zařazeno}} do fronty",
  "history.page.retriedBody": "Sledujte je na stránce Stahování.",
  "history.page.retryError": "Opakování se nezdařilo",
  "history.page.markPartial":
    "Nepodařilo se označit {failed} z {total} {total, plural, one {úlohy} few {úloh} many {úloh} other {úloh}}",
  "history.page.marked":
    "{count, plural, one {# úloha označena} few {# úlohy označeny} many {# úlohy označeny} other {# úloh označeno}} jako dokončené",
  "history.page.markedBody":
    "Soubory zůstaly na místě. Dokončení nebylo oznámeno.",
  "history.page.markError": "Označení jako dokončené se nezdařilo",
  "history.page.movePartial":
    "Nepodařilo se přesunout {failed} z {total} {total, plural, one {úlohy} few {úloh} many {úloh} other {úloh}}",
  "history.page.movedToArchive":
    "{count, plural, one {# úloha přesunuta} few {# úlohy přesunuty} many {# úlohy přesunuty} other {# úloh přesunuto}} do archivu",
  "history.page.movedBack":
    "{count, plural, one {# úloha přesunuta} few {# úlohy přesunuty} many {# úlohy přesunuty} other {# úloh přesunuto}} zpět do historie",
  "history.page.moveError": "Přesun se nezdařil",
  "history.page.removed":
    "Z {source, select, archive {archivu} other {historie}} odebráno: {count, plural, one {# úloha} few {# úlohy} many {# úlohy} other {# úloh}}",
  "history.page.removeKept":
    "{count} ponecháno, protože jejich soubory nešlo smazat: {error}",
  "history.page.removeFilesDeleted":
    "Smazány soubory u {count, plural, one {# úlohy} few {# úloh} many {# úloh} other {# úloh}}.",
  "history.page.removeFilesKept": "Soubory na disku zůstaly nedotčeny.",
  "history.page.removeError": "Odebrání se nezdařilo",
  "history.page.askRemoveOne":
    "Odebrat tuto úlohu z {source, select, archive {archivu} other {historie}}?",
  "history.page.askRemoveMany":
    "Odebrat {count} úloh z {source, select, archive {archivu} other {historie}}?",
  "history.page.askRemoveManyText":
    "Z {source, select, archive {archivu} other {historie}} bude odebráno úloh: {count}.",
  "history.page.clearFailedTitle":
    "Odebrat z historie {count, plural, one {# neúspěšnou úlohu} few {# neúspěšné úlohy} many {# neúspěšné úlohy} other {# neúspěšných úloh}}?",
  "history.page.clearFailedText":
    "Z historie se odeberou všechny neúspěšné úlohy za {range}.",
  "history.page.clearFailedTextFiltered":
    "Z historie se odeberou všechny neúspěšné úlohy za {range}, které odpovídají hledání a kategorii.",
  "history.page.clearFailedTextProtocol":
    "Z historie se odeberou všechny neúspěšné úlohy za {range} zvoleného protokolu, které odpovídají případnému hledání a kategorii.",
  "history.page.pathCopied": "Cesta k výstupu zkopírována",
  "history.page.pathCopyFailed": "Cestu se nepodařilo zkopírovat",
  "history.page.menu.openDetails": "Otevřít podrobnosti",
  "history.page.menu.retryDownload": "Zopakovat stahování",
  "history.page.menu.markCompleted": "Označit jako dokončené…",
  "history.page.menu.moveBack": "Přesunout zpět do historie",
  "history.page.menu.moveToArchive": "Přesunout do archivu",
  "history.page.menu.copyPath": "Kopírovat cestu k výstupu",
  "history.page.menu.removeFromHistory": "Odebrat z historie…",
  "history.page.menu.deleteAndRemove": "Smazat soubory a odebrat…",
  "history.page.allCategories": "Všechny kategorie",
  "history.page.import.aria": "Stav importu",
  "history.page.import.any": "Jakýkoli výstup",
  "history.page.import.notImported": "Neimportováno",
  "history.page.notImportedBadge": "Neimportováno · {size}",
  "history.page.notImportedHint":
    "Žádná aplikace si toto stahování nevyzvedla; jeho výstup je stále v {path}",
  "history.page.anyReason": "Jakýkoli důvod selhání",
  "history.page.eyebrow": "Klient pro stahování",
  "history.page.title": "Historie",
  "history.page.subArchive":
    "{count, plural, one {# archivovaná úloha} few {# archivované úlohy} many {# archivované úlohy} other {# archivovaných úloh}} · vynecháno z historie API SABnzbd · výstupy zůstávají na disku",
  "history.page.subHistory":
    "{count, plural, one {# úloha} few {# úlohy} many {# úlohy} other {# úloh}} za {range} · výstupy zůstávají na disku, i když se historie odebere",
  "history.page.loading": "Načítání historie…",
  "history.page.view.aria": "Zobrazení",
  "history.page.view.archive": "Archiv",
  "history.page.exportCsv": "Exportovat CSV",
  "history.page.clearFailed": "Vymazat neúspěšné",
  "history.page.archiveOffTitle": "Archivace smazaných úloh je vypnutá",
  "history.page.archiveOffBody":
    "Smazání přes API SABnzbd odstraní úlohy natrvalo.",
  "history.page.archiveOffNoAge":
    " Není nastaveno ani stáří pro archivaci, takže se archivují jen úlohy, které sem ručně přesunete.",
  "history.page.archiveOffAge":
    " Do archivu se dostanou jen úlohy starší než {days, plural, one {# den} few {# dny} many {# dne} other {# dní}} nebo sem ručně přesunuté.",
  "history.page.loadError": "Historii se nepodařilo načíst",
  "history.page.success": "{rate} % úspěšných",
  "history.page.noFinished": "zatím žádná dokončená stahování",
  "history.page.vsPrevious":
    "oproti předchozích {days, plural, one {# den} few {# dny} many {# dne} other {# dní}}",
  "history.page.inRange": "v tomto rozsahu",
  "history.page.median": "Medián doby do dokončení",
  "history.page.medianSub": "stahování {download} · následné zpracování {post}",
  "history.page.noCompleted": "žádné dokončené úlohy",
  "history.page.delivered": "Doručená data",
  "history.page.perDay": "{size} denně",
  "history.page.completedJobs": "dokončené úlohy",
  "history.page.emptyArchiveTitle": "Archiv je prázdný",
  "history.page.emptyTitle": "Zatím nic nebylo dokončeno",
  "history.page.emptyArchiveBody":
    "Dokončené úlohy starší než stáří archivace se přesunou sem. Nastavte stáří v části Archivovat po, nebo úlohu přesuňte ručně.",
  "history.page.emptyBody":
    "Dokončená stahování, selhání a zrušení se zobrazí zde.",
  "history.page.archivedJobs": "Archivované úlohy",
  "history.page.finishedJobs": "Dokončené úlohy",
  "history.page.searchArchive": "Hledat v archivu",
  "history.page.searchHistory": "Hledat v historii",
  "history.page.category.aria": "Kategorie",
  "history.page.failureReason.aria": "Důvod selhání",
  "history.page.bulk.aria": "Akce pro vybrané úlohy",
  "history.page.selected": "Vybráno: {count}",
  "history.page.onlyFailedRetry": "Zopakovat lze jen neúspěšné úlohy",
  "history.page.retryCount": "Zopakovat ({count})",
  "history.page.onlyFailedMark":
    "Jako dokončené lze označit jen neúspěšné úlohy",
  "history.page.markCount": "Označit jako dokončené ({count})",
  "history.page.mark": "Označit jako dokončené",
  "history.page.removeFromArchive": "Odebrat z archivu",
  "history.page.removeFromHistory": "Odebrat z historie",
  "history.page.deleteFiles": "Smazat soubory",
  "history.page.noMatch": "Těmto filtrům neodpovídá žádná dokončená úloha.",
  "history.page.nothingArchived": "Nic není archivováno.",
  "history.page.nothingInRange": "V tomto období nebylo nic dokončeno.",
  "history.page.selectAll": "Vybrat všechny zobrazené",
  "history.page.select": "Vybrat {name}",
  "history.page.markedByHand": "ručně označeno jako dokončené",
  "history.page.notified": "{app} upozorněna",
  "history.page.retryRow": "Zopakovat {name}",
  "history.page.copyPathRow": "Kopírovat cestu k výstupu úlohy {name}",
  "history.page.moreActions": "Další akce pro {name}",
  "history.page.keep": "Ponechat",
  "history.page.deleteAndRemove": "Smazat soubory a odebrat",
  "history.page.alsoDelete": "Smazat také soubory na disku",
  "history.page.alsoDelete.hint":
    "Zveřejněný výstup úlohy a její složka s nedokončenými soubory. Nic jiného se nedotkne.",
  "history.page.markTitleOne": "Označit tuto neúspěšnou úlohu jako dokončenou?",
  "history.page.markTitleMany":
    "Označit {count} neúspěšných úloh jako dokončené?",
  "history.page.keepFailed": "Ponechat jako neúspěšné",
  "history.page.markJobs": "{count} úloh",
  "history.page.markBody":
    "Aplikaci, která úlohu přidala, se úloha nahlásí jako dokončená. Její soubory zůstanou na místě a nic se nepřesune ani nesmaže. Nespustí se žádné oznámení o dokončení ani akce integrace, protože stahování nebylo dokončeno. Změna se zapíše do auditního protokolu.",
  "history.page.range.today": "dnešek",
  "history.page.range.lastDays": "posledních {days} dní",
  "history.page.range.span": "{from} až {to}",
} satisfies Record<keyof typeof history, string>;
