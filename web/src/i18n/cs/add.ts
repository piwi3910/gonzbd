import type { add } from "../en/add.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csAdd = {
  "add.toast.added":
    "Do fronty {count, plural, one {bylo přidáno # stahování} few {byla přidána # stahování} many {bylo přidáno # stahování} other {bylo přidáno # stahování}}{paused, select, yes {, pozastaveno} other {}}{refused, plural, =0 {} one {; # NZB v archivech odmítnut jako duplicita} few {; # NZB v archivech odmítnuty jako duplicity} many {; # NZB v archivech odmítnuto jako duplicity} other {; # NZB v archivech odmítnuto jako duplicity}}.",
  "add.priority.force": "Vynutit",
  "add.priority.high": "Vysoká",
  "add.priority.normal": "Normální",
  "add.priority.low": "Nízká",
  "add.pp.downloadOnly": "Pouze stáhnout",
  "add.pp.repairOnly": "Pouze opravit",
  "add.pp.repairExtract": "Opravit a rozbalit",
  "add.pp.repairExtractDelete": "Opravit, rozbalit a smazat archivy",
  "add.ppWords.downloadOnly": "pouze stáhnout",
  "add.ppWords.repair": "opravit",
  "add.ppWords.repairExtract": "opravit, rozbalit",
  "add.ppWords.repairExtractDelete": "opravit, rozbalit, smazat",
  "add.dup.alreadyDownloaded": "Již staženo {when}",
  "add.dup.alreadyQueued": "Již ve frontě",
  "add.dup.byHash": "podle hashe NZB",
  "add.dup.byName": "podle názvu",
  "add.dup.whenToday": "dnes v {time}",
  "add.dup.whenOn": "dne {date}",
  "add.dup.matchesHistory": "{name} odpovídá úloze dokončené {when} {how}.",
  "add.dup.matchesQueue":
    "{name} odpovídá úloze {job}, která je ve frontě ({how}).",
  "add.smart.action.refuse":
    "přidáno jako obvykle, protože se odmítají jen přesné kopie",
  "add.smart.action.allow": "přidáno s poznámkou uvádějící originál",
  "add.smart.action.pause": "přidáno pozastaveně, dokud se nerozhodnete",
  "add.smart.action.fail": "nestaženo: přidáno jako neúspěšné",
  "add.smart.action.backup":
    "přidáno pozastaveně; spustí se, pokud originál selže",
  "add.smart.inHistory": "v historii",
  "add.smart.inQueue": "ve frontě",
  "add.smart.note":
    "Stejné vydání ({detail}) jako {job} ({where}). Bude {action}.",
  "add.dialog.tooMany":
    "Jeden požadavek přijme nejvýše {max} souborů a adres URL; vejde se ještě {room}.",
  "add.dialog.urlEmpty":
    "Zadejte jeden odkaz na řádek: adresu URL http nebo https, nebo odkaz magnet",
  "add.dialog.urlBad": "Není to adresa URL ani odkaz magnet: {url}",
  "add.dialog.descriptionEmpty":
    "Přidejte soubory a odkazy pro jakýkoli protokol: Usenet, BitTorrent, web, vzdálené soubory nebo debrid",
  "add.dialog.checking": "Kontrola duplicit…",
  "add.dialog.ready":
    "{count, plural, one {# soubor} few {# soubory} many {# souboru} other {# souborů}} připraveno · {size}",
  "add.dialog.categoryDefaultWith": "Výchozí kategorie: {level}",
  "add.dialog.categoryDefault": "Výchozí kategorie",
  "add.dialog.title": "Přidat stahování",
  "add.kind.unsupportedNote":
    "Stahování typu {kinds} zatím není podporováno. Odeberte je a přidejte zbytek.",
  "add.kind.notSupported": "Zatím nepodporováno",
  "add.kind.remote": "Vzdálený soubor",
  "add.kind.viaDebrid": "{kind} přes debrid",
  "add.row.debrid": "Poslat službě debrid",
  "add.row.debrid.hint":
    "Služba debrid si odkaz, torrent nebo magnetický odkaz vyzvedne na své straně a Gonzo si výsledek stáhne odtud.",
  "add.row.sequential": "Stahovat popořadě",
  "add.row.sequential.hint":
    "Stahuje části popořadě, takže lze video přehrávat už během stahování. Může to být pomalejší.",
  "add.form.debrid": "Účet debrid",
  "add.form.debrid.byCategory": "Podle kategorie",
  "add.form.debrid.hint":
    "Účet, který vyzvedne to, co se pošle do debrid. Torrenty kategorie, která je posílá na účet, tam jdou bez ptaní.",
  "add.kind.http": "Webový soubor",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Odkaz na soubor, který není NZB, například archiv, obraz disku nebo video, začíná jako webový soubor. Pokud to neplatí, přepněte ho v jeho řádku.",
  "add.row.webFile": "Stáhnout jako webový soubor",
  "add.row.webFile.hint": "Stáhne odkaz tak, jak je, aniž by ho četl jako NZB.",
  "add.row.checksumFor.aria": "Kontrolní součet souboru {name}",
  "add.row.checksum.placeholder": "Kontrolní součet, volitelný (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB z URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Přidat pozastavené",
  "add.dialog.addCount":
    "{count, plural, one {Přidat # stahování} few {Přidat # stahování} many {Přidat # stahování} other {Přidat # stahování}}",
  "add.dialog.couldNotAdd": "Stahování se nepodařilo přidat",
  "add.tabs.upload": "Nahrát",
  "add.tabs.url": "Z adresy URL",
  "add.tabs.paste": "Vložit NZB",
  "add.dropzone.title": "Přetáhněte soubory NZB, torrent nebo Metalink",
  "add.dropzone.or": "nebo",
  "add.dropzone.browse": "procházet",
  "add.dropzone.limit":
    "najednou nejvýše {count, plural, one {# soubor} few {# soubory} many {# souboru} other {# souborů}}",
  "add.dropzone.files.aria": "Soubory ke stažení",
  "add.url.label": "Adresy URL a odkazy magnet",
  "add.url.hint":
    "Jeden odkaz na řádek: webový odkaz, odkaz magnet, adresa souboru .torrent nebo vzdálená cesta. Torrent se s úlohami porovnává podle info hashe, webový nebo vzdálený odkaz podle adresy; odkaz na NZB jen podle názvu, protože se stáhne až při přidání úlohy.",
  "add.url.add": "Přidat adresy URL",
  "add.paste.name": "Název",
  "add.paste.name.placeholder": "vloženo",
  "add.paste.document": "Dokument NZB",
  "add.paste.add": "Přidat vložený NZB",
  "add.list.aria": "Soubory k přidání",
  "add.row.couldNotCheck": "Kontrola se nezdařila: {error}",
  "add.row.healthErrorAdd": "{error}. Přesto ho můžete přidat.",
  "add.row.fetchedWhenAdded": "stáhne se při přidání",
  "add.row.entries":
    "{count, plural, one {# NZB, každý jako samostatná úloha} few {# NZB, každý jako samostatná úloha} many {# NZB, každý jako samostatná úloha} other {# NZB, každý jako samostatná úloha}}",
  "add.row.checking": "kontroluje se…",
  "add.row.categoryGuess": "odhad kategorie: {category}",
  "add.row.noGuess": "bez odhadu kategorie",
  "add.row.categoryFor.aria": "Kategorie pro {name}",
  "add.row.categorySame": "Stejná ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Priorita pro {name}",
  "add.row.priorityDefault": "Výchozí",
  "add.row.entriesIn.aria": "NZB v {name}",
  "add.row.entryDuplicate": "duplicita úlohy ve frontě nebo v historii",
  "add.row.remove.aria": "Odebrat soubor {name}",
  "add.badge.checking": "Kontrola",
  "add.badge.notNzb": "Není NZB",
  "add.badge.addingAgain": "Přidává se znovu",
  "add.badge.repeated": "Opakuje se v tomto seznamu",
  "add.badge.health": "Stav {pct}",
  "add.badge.valid": "Platný NZB",
  "add.dups.title":
    "{count, plural, one {# duplicita} few {# duplicity} many {# duplicity} other {# duplicit}}",
  "add.dups.addAnyway": "Přesto přidat",
  "add.dups.twice": "{name} je v tomto seznamu dvakrát.",
  "add.dups.skippedOne": "Bude přeskočena, pokud ji přesto nepřidáte.",
  "add.dups.skippedMany": "Budou přeskočeny, pokud je přesto nepřidáte.",
  "add.forced.title":
    "{count, plural, one {Bude přidána # duplicita} few {Budou přidány # duplicity} many {Bude přidáno # duplicity} other {Bude přidáno # duplicit}}",
  "add.forced.skip": "Přeskočit",
  "add.forced.body": "Přidají se, i když stejné stahování existuje.",
  "add.form.category": "Kategorie",
  "add.form.categoryAuto": "Automaticky podle názvu",
  "add.form.categoryHint": "Auto použije odhad pro každý soubor",
  "add.form.postProcessing": "Následné zpracování",
  "add.form.priority": "Priorita",
  "add.form.password": "Heslo archivu",
  "add.form.password.placeholder": "Prázdné použije heslo uvedené v NZB",
  "add.form.password.hint": "Čte se i ze značky {tag} v názvu souboru",
  "add.advanced.title": "Pokročilé",
  "add.advanced.meta":
    "{count, plural, one {# volba} few {# volby} many {# volby} other {# voleb}}",
  "add.advanced.rename": "Přejmenovat úlohu",
  "add.advanced.renameMany": "Přejmenování platí při přidání jednoho stahování",
  "add.advanced.renameOne": "Nechte prázdné, použije se název souboru",
  "add.advanced.outputDir": "Vlastní výstupní složka",
  "add.advanced.outputDir.placeholder": "Složka kategorie",
  "add.advanced.outputDirUnder": "Pod {dir}; platí pro všechny soubory",
  "add.advanced.outputDirUnderComplete":
    "Pod složkou dokončených; platí pro všechny soubory",
  "add.advanced.startPaused": "Spustit pozastavené",
  "add.advanced.startPaused.hint":
    "Úlohy čekají ve frontě, dokud je nevyvoláte pokračováním",
  "add.tabs.links": "Seznam odkazů",
  "add.links.label": "Odkazy",
  "add.links.hint":
    "Jeden odkaz http nebo https na řádek, nejvýše {max}. Prázdné řádky a řádky začínající znakem # se přeskakují. Každý odkaz se stane samostatnou úlohou s volbami níže pro všechny.",
  "add.links.file": "Vybrat soubor .txt",
  "add.links.file.aria": "Textový soubor s odkazy",
  "add.links.fileTooLarge": "Soubor je na seznam odkazů příliš velký.",
  "add.links.fileUnreadable": "Soubor se nepodařilo přečíst.",
  "add.links.count":
    "{count, plural, one {# odkaz} few {# odkazy} many {# odkazu} other {# odkazů}}",
  "add.links.tooMany":
    "{count} odkazů; seznam přijme nejvýše {max}. Rozdělte ho na dvě části.",
  "add.links.description.empty": "Vložte odkazy nebo vyberte soubor .txt",
  "add.links.description.ready":
    "{count, plural, one {# odkaz} few {# odkazy} many {# odkazu} other {# odkazů}} připraveno",
  "add.links.description.working":
    "Stahuje a kontroluje se {count, plural, one {# odkaz} few {# odkazy} many {# odkazu} other {# odkazů}}…",
  "add.links.description.done": "Přidáno: {added}, přeskočeno: {skipped}",
  "add.links.addCount":
    "{count, plural, one {Přidat # odkaz} few {Přidat # odkazy} many {Přidat # odkazu} other {Přidat # odkazů}}",
  "add.links.adding": "Přidávání…",
  "add.links.back": "Zpět na seznam",
  "add.links.done": "Hotovo",
  "add.links.result.aria": "Výsledek pro každý odkaz",
  "add.links.summary":
    "{added, plural, =0 {Nic nebylo přidáno} one {Přidána # úloha} few {Přidány # úlohy} many {Přidáno # úlohy} other {Přidáno # úloh}}; {skipped, plural, =0 {žádný řádek nebyl přeskočen} one {přeskočen # řádek} few {přeskočeny # řádky} many {přeskočeno # řádku} other {přeskočeno # řádků}} (duplicit: {duplicates}, neplatných: {invalid}, zatím nepodporovaných: {unsupported}).",
  "add.links.status.added": "Přidáno",
  "add.links.status.duplicate": "Přeskočeno, duplicita",
  "add.links.status.duplicateAdded": "Přidáno, duplicita",
  "add.links.status.invalid": "Neplatné",
  "add.links.status.unsupported": "Zatím nepodporováno",
  "add.links.unsupportedHint":
    "Odkazy magnet a soubory torrent vyžadují stahování torrentů nebo účet debrid, který je přijme.",
  "add.links.dup.repeat": "Stejný odkaz jako dřívější řádek",
  "add.links.dup.refuse": "Přeskočeno: kopie {name}",
  "add.links.dup.allow": "Přesto přidáno: kopie {name}",
  "add.links.dup.pause": "Přidáno pozastaveně: kopie {name}",
  "add.links.dup.fail": "Přidáno jako neúspěšné: kopie {name}",
  "add.links.dup.backup": "Přidáno jako záloha {name}",
  "add.share.title": "Sdíleno do Gonzo",
  "add.share.body":
    "Nic se nepřidá, dokud to zde nepotvrdíte. Nejprve zkontrolujte, co bylo sdíleno.",
  "add.share.unsupported":
    "{count, plural, one {Byla vynechána # sdílená položka} few {Byly vynechány # sdílené položky} many {Bylo vynecháno # sdílené položky} other {Bylo vynecháno # sdílených položek}}: Gonzo přijímá soubory NZB a torrent a odkazy http, https nebo magnet.",
  "add.share.empty":
    "Nic ze sdílení nešlo přidat: Gonzo přijímá soubory NZB a torrent a odkazy http, https nebo magnet.",
  "add.files.loadingFile": "Čte se seznam souborů…",
  "add.files.loadingMagnet":
    "Čeká se na seznam souborů z roje. Může to trvat až 3 minuty.",
  "add.files.descriptionWaiting": "Čeká se na seznam souborů torrentu…",
  "add.files.skip": "Přidat bez výběru souborů",
  "add.files.skipped":
    "Bez výběru souborů: vezmou se všechny soubory kromě těch, které vynechají pravidla nechtěných přípon.",
  "add.files.held":
    "Síť torrentů je mimo provoz ({reason}), seznam souborů proto nyní nelze získat.",
  "add.files.timeout": "Seznam souborů z roje nedorazil včas.",
  "add.files.failed": "Seznam souborů se nepodařilo přečíst: {error}",
  "add.files.fallback":
    "Přidání vezme všechny soubory kromě těch, které vynechají pravidla nechtěných přípon.",
  "add.files.retry": "Zkusit znovu",
  "add.files.selectAll": "Vybrat vše",
  "add.files.selectNone": "Zrušit výběr",
  "add.files.summary":
    "Vybráno {selected} z {total, plural, one {# souboru} few {# souborů} many {# souboru} other {# souborů}} · {selectedSize} z {totalSize}",
  "add.files.none": "Pro přidání tohoto torrentu vyberte alespoň jeden soubor.",
  "add.files.unwanted.block":
    "{count, plural, one {# soubor není vybrán} few {# soubory nejsou vybrány} many {# souboru není vybráno} other {# souborů není vybráno}}, protože přípona je na seznamu blokovaných ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# soubor není vybrán} few {# soubory nejsou vybrány} many {# souboru není vybráno} other {# souborů není vybráno}}, protože přípona není na seznamu povolených ({extensions}): {names}",
  "add.files.show": "Zobrazit {name}",
  "add.files.hide": "Skrýt {name}",
  "add.files.select.aria": "Vybrat {name}",
  "add.files.tree.aria": "Soubory {name}",
  "add.dup.byInfoHash": "podle info hashe",
  "add.dup.byUrl": "podle adresy",
  "add.badge.ready": "Připraveno",
} satisfies Record<keyof typeof add, string>;
