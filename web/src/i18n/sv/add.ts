import type { add } from "../en/add.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svAdd = {
  "add.toast.added":
    "{count, plural, one {# nedladdning} other {# nedladdningar}} lades till i kön{paused, select, yes {, pausade} other {}}{refused, plural, =0 {} one {; # NZB i arkiv avvisades som dubblett} other {; # NZB:er i arkiv avvisades som dubbletter}}.",
  "add.priority.force": "Tvinga",
  "add.priority.high": "Hög",
  "add.priority.normal": "Normal",
  "add.priority.low": "Låg",
  "add.pp.downloadOnly": "Endast nedladdning",
  "add.pp.repairOnly": "Endast reparation",
  "add.pp.repairExtract": "Reparera och packa upp",
  "add.pp.repairExtractDelete": "Reparera, packa upp och radera arkiv",
  "add.ppWords.downloadOnly": "endast nedladdning",
  "add.ppWords.repair": "reparera",
  "add.ppWords.repairExtract": "reparera, packa upp",
  "add.ppWords.repairExtractDelete": "reparera, packa upp, radera",
  "add.dup.alreadyDownloaded": "Redan nedladdad {when}",
  "add.dup.alreadyQueued": "Redan i kön",
  "add.dup.byHash": "enligt NZB-hash",
  "add.dup.byName": "enligt namn",
  "add.dup.whenToday": "idag kl. {time}",
  "add.dup.whenOn": "den {date}",
  "add.dup.matchesHistory":
    "{name} matchar ett jobb som blev klart {when} ({how}).",
  "add.dup.matchesQueue": "{name} matchar {job}, som finns i kön ({how}).",
  "add.smart.action.refuse":
    "läggs till som vanligt, eftersom bara exakta kopior avvisas",
  "add.smart.action.allow":
    "läggs till, med en anteckning som anger originalet",
  "add.smart.action.pause": "läggs till pausad tills du bestämmer dig",
  "add.smart.action.fail": "laddas inte ned: läggs till som misslyckad",
  "add.smart.action.backup":
    "läggs till pausad; startar om originalet misslyckas",
  "add.smart.inHistory": "i historiken",
  "add.smart.inQueue": "i kön",
  "add.smart.note":
    "Samma utgåva ({detail}) som {job} ({where}). Den kommer att {action}.",
  "add.dialog.tooMany":
    "En begäran tar högst {max} filer och URL:er; {room} till ryms.",
  "add.dialog.urlEmpty":
    "Ange en länk per rad: en http- eller https-URL eller en magnetlänk",
  "add.dialog.urlBad": "Varken en URL eller en magnetlänk: {url}",
  "add.dialog.descriptionEmpty":
    "Lägg till filer och länkar för valfritt protokoll: Usenet, BitTorrent, webb, fjärrfiler eller debrid",
  "add.dialog.checking": "Söker efter dubbletter…",
  "add.dialog.ready":
    "{count, plural, one {# fil} other {# filer}} redo · {size}",
  "add.dialog.categoryDefaultWith": "Kategorins standard: {level}",
  "add.dialog.categoryDefault": "Kategorins standard",
  "add.dialog.title": "Lägg till nedladdning",
  "add.kind.unsupportedNote":
    "Nedladdningar av typen {kinds} stöds inte ännu. Ta bort dem för att lägga till resten.",
  "add.kind.notSupported": "Stöds inte ännu",
  "add.kind.remote": "Fjärrfil",
  "add.kind.viaDebrid": "{kind} via debrid",
  "add.row.debrid": "Skicka till en debrid-tjänst",
  "add.row.debrid.hint":
    "En debrid-tjänst hämtar länken, torrenten eller magnetlänken på sin sida, och Gonzo laddar ner resultatet därifrån.",
  "add.row.sequential": "Ladda ned i ordning",
  "add.row.sequential.hint":
    "Hämtar delarna i ordning, så att en video kan spelas medan den laddas ned. Det kan gå långsammare.",
  "add.form.debrid": "Debrid-konto",
  "add.form.debrid.byCategory": "Som kategorin anger",
  "add.form.debrid.hint":
    "Kontot som hämtar det som skickas till debrid. Torrenter i en kategori som skickar dem till ett konto går dit utan att fråga.",
  "add.kind.http": "Webbfil",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "En länk till en fil som inte är en NZB, till exempel ett arkiv, en skivavbild eller en video, börjar som webbfil. Ändra det på raden om det inte stämmer.",
  "add.row.webFile": "Hämta som webbfil",
  "add.row.webFile.hint":
    "Hämtar länken som den är, utan att läsa den som en NZB.",
  "add.row.checksumFor.aria": "Kontrollsumma för {name}",
  "add.row.checksum.placeholder": "Kontrollsumma, valfri (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB från URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Lägg till pausad",
  "add.dialog.addCount":
    "{count, plural, one {Lägg till # nedladdning} other {Lägg till # nedladdningar}}",
  "add.dialog.couldNotAdd": "Det gick inte att lägga till nedladdningarna",
  "add.tabs.upload": "Ladda upp",
  "add.tabs.url": "Från URL",
  "add.tabs.paste": "Klistra in NZB",
  "add.dropzone.title": "Släpp NZB-, torrent- eller Metalink-filer",
  "add.dropzone.or": "eller",
  "add.dropzone.browse": "bläddra",
  "add.dropzone.limit":
    "upp till {count, plural, one {# fil} other {# filer}} åt gången",
  "add.dropzone.files.aria": "Filer att ladda ner",
  "add.url.label": "URL:er och magnetlänkar",
  "add.url.hint":
    "En länk per rad: en webblänk, en magnetlänk, adressen till en .torrent-fil eller en fjärrsökväg. En torrent jämförs med dina jobb via info-hash och en webb- eller fjärrlänk via adress; en NZB-länk bara via namn, eftersom den hämtas när jobbet läggs till.",
  "add.url.add": "Lägg till URL:er",
  "add.paste.name": "Namn",
  "add.paste.name.placeholder": "inklistrad",
  "add.paste.document": "NZB-dokument",
  "add.paste.add": "Lägg till inklistrad NZB",
  "add.list.aria": "Filer att lägga till",
  "add.row.couldNotCheck": "Det gick inte att kontrollera: {error}",
  "add.row.healthErrorAdd": "{error}. Du kan ändå lägga till den.",
  "add.row.fetchedWhenAdded": "hämtas när den läggs till",
  "add.row.entries":
    "{count, plural, one {# NZB, ett jobb vardera} other {# NZB:er, ett jobb vardera}}",
  "add.row.checking": "kontrollerar…",
  "add.row.categoryGuess": "kategorigissning: {category}",
  "add.row.noGuess": "ingen kategorigissning",
  "add.row.categoryFor.aria": "Kategori för {name}",
  "add.row.categorySame": "Samma ({category})",
  "add.row.categoryAuto": "Auto",
  "add.row.priorityFor.aria": "Prioritet för {name}",
  "add.row.priorityDefault": "Standard",
  "add.row.entriesIn.aria": "NZB i {name}",
  "add.row.entryDuplicate": "dubblett av ett jobb i kön eller historiken",
  "add.row.remove.aria": "Ta bort filen {name}",
  "add.badge.checking": "Kontrollerar",
  "add.badge.notNzb": "Ingen NZB",
  "add.badge.addingAgain": "Läggs till igen",
  "add.badge.repeated": "Upprepad i listan",
  "add.badge.health": "Hälsa {pct}",
  "add.badge.valid": "Giltig NZB",
  "add.dups.title": "{count, plural, one {# dubblett} other {# dubbletter}}",
  "add.dups.addAnyway": "Lägg till ändå",
  "add.dups.twice": "{name} finns två gånger i listan.",
  "add.dups.skippedOne": "Den hoppas över om du inte lägger till den ändå.",
  "add.dups.skippedMany": "De hoppas över om du inte lägger till dem ändå.",
  "add.forced.title":
    "{count, plural, one {# dubblett kommer att läggas till} other {# dubbletter kommer att läggas till}}",
  "add.forced.skip": "Hoppa över",
  "add.forced.body": "De läggs till trots att samma nedladdning finns.",
  "add.form.category": "Kategori",
  "add.form.categoryAuto": "Auto från namn",
  "add.form.categoryHint": "Auto använder varje fils gissning",
  "add.form.postProcessing": "Efterbearbetning",
  "add.form.priority": "Prioritet",
  "add.form.password": "Arkivlösenord",
  "add.form.password.placeholder":
    "Tomt använder lösenordet som en NZB bär med sig",
  "add.form.password.hint": "Läses också från en {tag}-tagg i filnamnet",
  "add.advanced.title": "Avancerat",
  "add.advanced.meta":
    "{count, plural, one {# alternativ} other {# alternativ}}",
  "add.advanced.rename": "Byt namn på jobbet",
  "add.advanced.renameMany": "Namnbytet gäller när en nedladdning läggs till",
  "add.advanced.renameOne": "Lämna tomt för att använda filnamnet",
  "add.advanced.outputDir": "Egen utdatamapp",
  "add.advanced.outputDir.placeholder": "Kategorins mapp",
  "add.advanced.outputDirUnder": "Under {dir}; gäller alla filer",
  "add.advanced.outputDirUnderComplete":
    "Under mappen för färdiga; gäller alla filer",
  "add.advanced.startPaused": "Starta pausad",
  "add.advanced.startPaused.hint":
    "Jobben väntar i kön tills du återupptar dem",
  "add.tabs.links": "Länklista",
  "add.links.label": "Länkar",
  "add.links.hint":
    "En http- eller https-länk per rad, högst {max}. Tomma rader och rader som börjar med # hoppas över. Varje länk blir ett eget jobb, med alternativen nedan för alla.",
  "add.links.file": "Välj en .txt-fil",
  "add.links.file.aria": "Textfil med länkar",
  "add.links.fileTooLarge": "Filen är för stor för en länklista.",
  "add.links.fileUnreadable": "Filen kunde inte läsas.",
  "add.links.count": "{count, plural, one {# länk} other {# länkar}}",
  "add.links.tooMany":
    "{count} länkar; en lista tar högst {max}. Dela upp den i två.",
  "add.links.description.empty": "Klistra in länkar eller välj en .txt-fil",
  "add.links.description.ready":
    "{count, plural, one {# länk} other {# länkar}} redo",
  "add.links.description.working":
    "Hämtar och kontrollerar {count, plural, one {# länk} other {# länkar}}…",
  "add.links.description.done": "{added} tillagda, {skipped} överhoppade",
  "add.links.addCount":
    "{count, plural, one {Lägg till # länk} other {Lägg till # länkar}}",
  "add.links.adding": "Lägger till…",
  "add.links.back": "Tillbaka till listan",
  "add.links.done": "Klart",
  "add.links.result.aria": "Resultat per länk",
  "add.links.summary":
    "{added, plural, =0 {Inget lades till} one {# jobb lades till} other {# jobb lades till}}; {skipped, plural, =0 {ingen rad hoppades över} one {# rad hoppades över} other {# rader hoppades över}} ({duplicates} dubblett, {invalid} ogiltiga, {unsupported} som ännu inte stöds).",
  "add.links.status.added": "Tillagd",
  "add.links.status.duplicate": "Överhoppad, dubblett",
  "add.links.status.duplicateAdded": "Tillagd, dubblett",
  "add.links.status.invalid": "Ogiltig",
  "add.links.status.unsupported": "Stöds inte ännu",
  "add.links.unsupportedHint":
    "Magnetlänkar och torrentfiler kräver torrenthämtaren eller ett debrid-konto som tar emot dem.",
  "add.links.dup.repeat": "Samma länk som en tidigare rad",
  "add.links.dup.refuse": "Överhoppad: en kopia av {name}",
  "add.links.dup.allow": "Tillagd ändå: en kopia av {name}",
  "add.links.dup.pause": "Tillagd pausad: en kopia av {name}",
  "add.links.dup.fail": "Tillagd som misslyckad: en kopia av {name}",
  "add.links.dup.backup": "Tillagd som reserv för {name}",
  "add.share.title": "Delat till Gonzo",
  "add.share.body":
    "Inget läggs till förrän du bekräftar det här. Kontrollera först vad som delades.",
  "add.share.unsupported":
    "{count, plural, one {# delat objekt utelämnades} other {# delade objekt utelämnades}}: Gonzo tar emot NZB- och torrentfiler samt http-, https- eller magnetlänkar.",
  "add.share.empty":
    "Inget i delningen kunde läggas till: Gonzo tar emot NZB- och torrentfiler samt http-, https- eller magnetlänkar.",
  "add.files.loadingFile": "Läser filförteckningen…",
  "add.files.loadingMagnet":
    "Väntar på filförteckningen från svärmen. Det kan ta upp till 3 minuter.",
  "add.files.descriptionWaiting": "Väntar på filförteckningen för en torrent…",
  "add.files.skip": "Lägg till utan att välja filer",
  "add.files.skipped":
    "Inget filval: alla filer tas, utom de som reglerna för oönskade filändelser utesluter.",
  "add.files.held":
    "Torrentnätverket ligger nere ({reason}), så filförteckningen kan inte hämtas nu.",
  "add.files.timeout": "Ingen filförteckning kom från svärmen i tid.",
  "add.files.failed": "Filförteckningen kunde inte läsas: {error}",
  "add.files.fallback":
    "Vid tillägg tas alla filer, utom de som reglerna för oönskade filändelser utesluter.",
  "add.files.retry": "Försök igen",
  "add.files.selectAll": "Markera alla",
  "add.files.selectNone": "Avmarkera alla",
  "add.files.summary":
    "{selected} av {total, plural, one {# fil} other {# filer}} markerade · {selectedSize} av {totalSize}",
  "add.files.none":
    "Markera minst en fil för att lägga till den här torrenten.",
  "add.files.unwanted.block":
    "{count, plural, one {# fil är avmarkerad} other {# filer är avmarkerade}} eftersom filändelsen finns på blockeringslistan ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# fil är avmarkerad} other {# filer är avmarkerade}} eftersom filändelsen inte finns på tillåtlistan ({extensions}): {names}",
  "add.files.show": "Visa {name}",
  "add.files.hide": "Dölj {name}",
  "add.files.select.aria": "Markera {name}",
  "add.files.tree.aria": "Filer i {name}",
  "add.dup.byInfoHash": "enligt info-hash",
  "add.dup.byUrl": "enligt adress",
  "add.badge.ready": "Klar",
} satisfies Record<keyof typeof add, string>;
