import type { add } from "../en/add.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlAdd = {
  "add.toast.added":
    "{count, plural, one {# download} other {# downloads}} aan de wachtrij toegevoegd{paused, select, yes {, gepauzeerd} other {}}{refused, plural, =0 {} one {; # NZB in archieven geweigerd als duplicaat} other {; # NZB's in archieven geweigerd als duplicaten}}.",
  "add.priority.force": "Geforceerd",
  "add.priority.high": "Hoog",
  "add.priority.normal": "Normaal",
  "add.priority.low": "Laag",
  "add.pp.downloadOnly": "Alleen downloaden",
  "add.pp.repairOnly": "Alleen herstellen",
  "add.pp.repairExtract": "Herstellen en uitpakken",
  "add.pp.repairExtractDelete":
    "Herstellen, uitpakken en archieven verwijderen",
  "add.ppWords.downloadOnly": "alleen downloaden",
  "add.ppWords.repair": "herstellen",
  "add.ppWords.repairExtract": "herstellen, uitpakken",
  "add.ppWords.repairExtractDelete": "herstellen, uitpakken, verwijderen",
  "add.dup.alreadyDownloaded": "Al gedownload {when}",
  "add.dup.alreadyQueued": "Staat al in de wachtrij",
  "add.dup.byHash": "op basis van de NZB-hash",
  "add.dup.byName": "op basis van de naam",
  "add.dup.whenToday": "vandaag om {time}",
  "add.dup.whenOn": "op {date}",
  "add.dup.matchesHistory":
    "{name} komt overeen met een taak die {when} is voltooid, {how}.",
  "add.dup.matchesQueue":
    "{name} komt overeen met {job}, die in de wachtrij staat ({how}).",
  "add.smart.action.refuse":
    "gewoon toegevoegd, want alleen exacte kopieën worden geweigerd",
  "add.smart.action.allow":
    "toegevoegd, met een notitie die het origineel noemt",
  "add.smart.action.pause": "gepauzeerd toegevoegd tot jij beslist",
  "add.smart.action.fail": "niet gedownload: toegevoegd als mislukt",
  "add.smart.action.backup":
    "gepauzeerd toegevoegd; hij start als het origineel mislukt",
  "add.smart.inHistory": "in de geschiedenis",
  "add.smart.inQueue": "in de wachtrij",
  "add.smart.note":
    "Dezelfde release ({detail}) als {job} ({where}). Hij wordt {action}.",
  "add.dialog.tooMany":
    "Een verzoek kan maximaal {max} bestanden en URL's bevatten; er passen nog {room}.",
  "add.dialog.urlEmpty":
    "Voer één link per regel in: een http- of https-URL of een magnetlink",
  "add.dialog.urlBad": "Geen URL of magnetlink: {url}",
  "add.dialog.descriptionEmpty":
    "Voeg bestanden en links voor elk protocol toe: Usenet, BitTorrent, web, externe bestanden of debrid",
  "add.dialog.checking": "Controleren op duplicaten…",
  "add.dialog.ready":
    "{count, plural, one {# bestand} other {# bestanden}} klaar · {size}",
  "add.dialog.categoryDefaultWith": "Standaard van de categorie: {level}",
  "add.dialog.categoryDefault": "Standaard van de categorie",
  "add.dialog.title": "Download toevoegen",
  "add.kind.unsupportedNote":
    "{kinds}-downloads worden nog niet ondersteund. Verwijder ze om de rest toe te voegen.",
  "add.kind.notSupported": "Nog niet ondersteund",
  "add.kind.remote": "Extern bestand",
  "add.kind.viaDebrid": "{kind} via debrid",
  "add.row.debrid": "Naar een debrid-dienst sturen",
  "add.row.debrid.hint":
    "Een debrid-dienst haalt de link, torrent of magneetlink op en Gonzo downloadt het resultaat daar vandaan.",
  "add.row.sequential": "In volgorde downloaden",
  "add.row.sequential.hint":
    "Haalt de delen in volgorde op, zodat je een video kunt afspelen terwijl die downloadt. Dit kan trager zijn.",
  "add.form.debrid": "Debrid-account",
  "add.form.debrid.byCategory": "Zoals de categorie zegt",
  "add.form.debrid.hint":
    "Het account dat ophaalt wat naar debrid wordt gestuurd. Torrents van een categorie die ze naar een account stuurt, gaan er zonder te vragen heen.",
  "add.kind.http": "Webbestand",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Een link naar een bestand dat geen NZB is, zoals een archief, een schijfkopie of een video, begint als webbestand. Zet het om in de rij als dat niet klopt.",
  "add.row.webFile": "Downloaden als webbestand",
  "add.row.webFile.hint":
    "Downloadt de link zoals hij is, zonder hem als NZB te lezen.",
  "add.row.checksumFor.aria": "Controlesom van {name}",
  "add.row.checksum.placeholder": "Controlesom, optioneel (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB via URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Gepauzeerd toevoegen",
  "add.dialog.addCount":
    "{count, plural, one {# download toevoegen} other {# downloads toevoegen}}",
  "add.dialog.couldNotAdd": "De downloads konden niet worden toegevoegd",
  "add.dropzone.browse": "blader",
  "add.dropzone.files.aria": "Downloadbestanden",
  "add.url.label": "URL's en magnetlinks",
  "add.url.hint":
    "Eén link per regel: een weblink, een magnetlink, het adres van een .torrent-bestand of een extern pad. Een torrent wordt met je taken vergeleken op info-hash en een web- of externe link op adres; een NZB-link alleen op naam, omdat die pas bij het toevoegen van de taak wordt opgehaald.",
  "add.url.add": "URL's toevoegen",
  "add.paste.name.placeholder": "geplakt",
  "add.list.aria": "Toe te voegen bestanden",
  "add.row.couldNotCheck": "Controle mislukt: {error}",
  "add.row.healthErrorAdd": "{error}. Je kunt hem nog steeds toevoegen.",
  "add.row.fetchedWhenAdded": "wordt opgehaald bij toevoegen",
  "add.row.entries":
    "{count, plural, one {# NZB, een taak per NZB} other {# NZB's, een taak per NZB}}",
  "add.row.checking": "controleren…",
  "add.row.categoryGuess": "categorie-gok: {category}",
  "add.row.noGuess": "geen categorie-gok",
  "add.row.categoryFor.aria": "Categorie voor {name}",
  "add.row.categorySame": "Hetzelfde ({category})",
  "add.row.categoryAuto": "Automatisch",
  "add.row.priorityFor.aria": "Prioriteit voor {name}",
  "add.row.priorityDefault": "Standaard",
  "add.row.entriesIn.aria": "NZB's in {name}",
  "add.row.entryDuplicate":
    "duplicaat van een taak in de wachtrij of geschiedenis",
  "add.row.remove.aria": "Bestand {name} verwijderen",
  "add.badge.checking": "Controleren",
  "add.badge.notNzb": "Geen NZB",
  "add.badge.addingAgain": "Opnieuw toevoegen",
  "add.badge.repeated": "Komt dubbel voor in deze lijst",
  "add.badge.health": "Gezondheid {pct}",
  "add.badge.valid": "Geldige NZB",
  "add.dups.title": "{count, plural, one {# duplicaat} other {# duplicaten}}",
  "add.dups.addAnyway": "Toch toevoegen",
  "add.dups.twice": "{name} staat twee keer in deze lijst.",
  "add.dups.skippedOne": "Hij wordt overgeslagen, tenzij je hem toch toevoegt.",
  "add.dups.skippedMany": "Ze worden overgeslagen, tenzij je ze toch toevoegt.",
  "add.forced.title":
    "{count, plural, one {# duplicaat wordt toegevoegd} other {# duplicaten worden toegevoegd}}",
  "add.forced.skip": "Overslaan",
  "add.forced.body":
    "Ze worden toegevoegd, ook al bestaat dezelfde download al.",
  "add.form.category": "Categorie",
  "add.form.categoryAuto": "Automatisch op naam",
  "add.form.categoryHint": "Automatisch gebruikt de gok per bestand",
  "add.form.postProcessing": "Nabewerking",
  "add.form.priority": "Prioriteit",
  "add.form.password": "Archiefwachtwoord",
  "add.form.password.placeholder":
    "Leeg gebruikt het wachtwoord dat een NZB meebrengt",
  "add.form.password.hint":
    "Wordt ook gelezen uit een {tag}-tag in de bestandsnaam",
  "add.advanced.title": "Geavanceerd",
  "add.advanced.meta": "{count, plural, one {# optie} other {# opties}}",
  "add.advanced.rename": "Taak hernoemen",
  "add.advanced.renameMany":
    "Hernoemen werkt alleen als je één download toevoegt",
  "add.advanced.renameOne": "Laat leeg om de bestandsnaam te gebruiken",
  "add.advanced.outputDir": "Eigen uitvoermap",
  "add.advanced.outputDir.placeholder": "De map van de categorie",
  "add.advanced.outputDirUnder": "Onder {dir}; geldt voor elk bestand",
  "add.advanced.outputDirUnderComplete":
    "Onder de map voor voltooide downloads; geldt voor elk bestand",
  "add.advanced.startPaused": "Gepauzeerd starten",
  "add.advanced.startPaused.hint":
    "De taken wachten in de wachtrij tot je ze hervat",
  "add.tabs.links": "Linklijst",
  "add.links.label": "Links",
  "add.links.hint":
    "Eén http- of https-link per regel, maximaal {max}. Lege regels en regels die met # beginnen worden overgeslagen. Elke link wordt een eigen taak, met de opties hieronder voor allemaal.",
  "add.links.file": "Kies een .txt-bestand",
  "add.links.file.aria": "Tekstbestand met links",
  "add.links.fileTooLarge": "Dat bestand is te groot voor een lijst met links.",
  "add.links.fileUnreadable": "Het bestand kon niet worden gelezen.",
  "add.links.count": "{count, plural, one {# link} other {# links}}",
  "add.links.tooMany":
    "{count} links; een lijst bevat er maximaal {max}. Splits hem in tweeën.",
  "add.links.description.empty": "Plak links of kies een .txt-bestand",
  "add.links.description.ready":
    "{count, plural, one {# link} other {# links}} klaar",
  "add.links.description.working":
    "{count, plural, one {# link wordt} other {# links worden}} opgehaald en gecontroleerd…",
  "add.links.description.done": "{added} toegevoegd, {skipped} overgeslagen",
  "add.links.addCount":
    "{count, plural, one {# link toevoegen} other {# links toevoegen}}",
  "add.links.adding": "Toevoegen…",
  "add.links.back": "Terug naar de lijst",
  "add.links.done": "Klaar",
  "add.links.result.aria": "Resultaat per link",
  "add.links.summary":
    "{added, plural, =0 {Er is niets toegevoegd} one {# taak toegevoegd} other {# taken toegevoegd}}; {skipped, plural, =0 {geen regel overgeslagen} one {# regel overgeslagen} other {# regels overgeslagen}} ({duplicates} duplicaat, {invalid} ongeldig, {unsupported} nog niet ondersteund).",
  "add.links.status.added": "Toegevoegd",
  "add.links.status.duplicate": "Overgeslagen, duplicaat",
  "add.links.status.duplicateAdded": "Toegevoegd, duplicaat",
  "add.links.status.invalid": "Ongeldig",
  "add.links.status.unsupported": "Nog niet ondersteund",
  "add.links.unsupportedHint":
    "Magnetlinks en torrentbestanden hebben de torrentdownloader of een debrid-account nodig dat ze accepteert.",
  "add.links.dup.repeat": "Dezelfde link als een eerdere regel",
  "add.links.dup.refuse": "Overgeslagen: een kopie van {name}",
  "add.links.dup.allow": "Toch toegevoegd: een kopie van {name}",
  "add.links.dup.pause": "Gepauzeerd toegevoegd: een kopie van {name}",
  "add.links.dup.fail": "Als mislukt toegevoegd: een kopie van {name}",
  "add.links.dup.backup": "Toegevoegd als reserve van {name}",
  "add.share.title": "Gedeeld met Gonzo",
  "add.share.body":
    "Er wordt niets toegevoegd voordat je het hier bevestigt. Controleer eerst wat er gedeeld is.",
  "add.share.unsupported":
    "{count, plural, one {# gedeeld item is weggelaten} other {# gedeelde items zijn weggelaten}}: Gonzo accepteert NZB- en torrentbestanden en http-, https- of magnetlinks.",
  "add.share.empty":
    "Er kon niets uit het gedeelde worden toegevoegd: Gonzo accepteert NZB- en torrentbestanden en http-, https- of magnetlinks.",
  "add.files.loadingFile": "De bestandslijst wordt gelezen…",
  "add.files.loadingMagnet":
    "Wachten op de bestandslijst van de swarm. Dit kan tot 3 minuten duren.",
  "add.files.descriptionWaiting":
    "Wachten op de bestandslijst van een torrent…",
  "add.files.skip": "Toevoegen zonder bestanden te kiezen",
  "add.files.skipped":
    "Geen bestandskeuze: alle bestanden worden genomen, behalve die de regels voor ongewenste extensies weglaten.",
  "add.files.held":
    "Het torrentnetwerk ligt eruit ({reason}), dus de bestandslijst kan nu niet worden opgehaald.",
  "add.files.timeout": "Er kwam niet op tijd een bestandslijst van de swarm.",
  "add.files.failed": "De bestandslijst kon niet worden gelezen: {error}",
  "add.files.fallback":
    "Bij toevoegen worden alle bestanden genomen, behalve die de regels voor ongewenste extensies weglaten.",
  "add.files.retry": "Opnieuw proberen",
  "add.files.selectAll": "Alles selecteren",
  "add.files.selectNone": "Niets selecteren",
  "add.files.summary":
    "{selected} van {total, plural, one {# bestand} other {# bestanden}} geselecteerd · {selectedSize} van {totalSize}",
  "add.files.none":
    "Selecteer minstens één bestand om deze torrent toe te voegen.",
  "add.files.unwanted.block":
    "{count, plural, one {# bestand is} other {# bestanden zijn}} niet geselecteerd omdat de extensie op de blokkeerlijst staat ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# bestand is} other {# bestanden zijn}} niet geselecteerd omdat de extensie niet op de toegestane lijst staat ({extensions}): {names}",
  "add.files.show": "{name} tonen",
  "add.files.hide": "{name} verbergen",
  "add.files.select.aria": "{name} selecteren",
  "add.files.tree.aria": "Bestanden van {name}",
  "add.dup.byInfoHash": "op basis van de info-hash",
  "add.dup.byUrl": "op basis van het adres",
  "add.badge.ready": "Klaar",
  "add.zone.title": "Sleep bestanden hierheen of plak wat dan ook",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · ftp-, sftp-, webdav- en s3-links · tot {count} items",
  "add.zone.placeholder": "Plak links, magnets of een NZB, één link per regel",
  "add.modes.aria": "Andere manieren om toe te voegen",
  "add.row.routeFor.aria": "Route voor {name}",
  "add.row.route": "Route: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, als in cache",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, ook als niet in cache",
  "add.route.refuse": "Weigeren",
  "add.route.debrid": "Debrid",
  "add.route.http": "Webdownload",
  "add.route.remote": "Externe bron",
  "add.routeCached.cached": "in cache",
  "add.routeCached.not_cached": "niet in cache",
  "add.routeCached.unknown": "cache onbekend",
  "add.routeReason.available": "Open",
  "add.routeReason.own_servers": "Je eigen nieuwsservers",
  "add.routeReason.direct": "Rechtstreeks opgehaald",
  "add.routeReason.torbox_fallback": "Gebruikt als je servers artikelen missen",
  "add.routeReason.torbox_always": "Altijd gebruikt voor deze categorie",
  "add.routeReason.no_debrid_account": "Geen debridaccount ingesteld",
  "add.routeReason.cached": "De dienst heeft het in cache",
  "add.routeReason.not_cached": "De dienst heeft het niet in cache",
  "add.routeReason.no_check": "De dienst kan zijn cache niet controleren",
  "add.routeReason.no_hash":
    "De torrent heeft geen info-hash om te controleren",
  "add.routeReason.check_failed": "De cachecontrole gaf geen antwoord",
  "add.routeReason.already_cached": "Al in cache bij de dienst",
  "add.routeReason.torrent_path_down":
    "Het netwerkpad voor torrents ligt eruit",
  "add.routeReason.torrent_unavailable": "Geen torrentdownloader ingesteld",
  "add.routeReason.rule_direct":
    "Door regel {rule} rechtstreeks naar de dienst gestuurd",
  "add.routeReason.rule": "Gekozen door regel {rule}",
  "add.routeReason.refuse":
    "Deze lijst eindigt met het weigeren van de torrent",
  "add.routeReason.list_used_up": "Alle stappen van de lijst zijn opgebruikt",
} satisfies Record<keyof typeof add, string>;
