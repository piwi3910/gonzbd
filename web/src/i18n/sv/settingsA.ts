import type { settingsA } from "../en/settingsA.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svSettingsA = {
  "settings.general.title": "Allmänt",
  "settings.general.description":
    "Hur den här installationen presenterar sig och håller tiden",
  "settings.general.what": "de allmänna inställningarna",
  "settings.general.save": "Spara allmänna inställningar",
  "settings.general.saved": "Allmänna inställningar sparade",
  "settings.general.baseUrlRestart":
    "Bas-URL:en gäller efter att Gonzo startats om",
  "settings.general.restartTitle":
    "Starta om Gonzo för att tillämpa bas-URL:en",
  "settings.general.restartBody":
    "Gonzo serveras nu under {running}; den sparade bas-URL:en är {saved}.",
  "settings.general.instanceName": "Instansnamn",
  "settings.general.instanceName.hint": "Visas i webbläsarflikens titel",
  "settings.general.timeZone": "Tidszon",
  "settings.general.timeZone.hint":
    "Schemaläggarens tidszon: schemaregler, semestrar och nattlig säkerhetskopiering använder den också. Gäller direkt",
  "settings.general.timeZone.now": "Aktuell tid i tidszonen",
  "settings.general.useHost": "Använd containerns värdtidszon",
  "settings.general.useHost.hint":
    "Följ värdens eller containerns zon (variabeln TZ, annars /etc/localtime) i stället för att välja en. Den är {zone} just nu",
  "settings.general.startPaused": "Starta nya nedladdningar pausade",
  "settings.general.startPaused.hint":
    "Nedladdningar som läggs till från webbappen, webbläsartillägget eller det inbyggda API:t väntar i kön tills du återupptar dem, om inte begäran anger något annat. Nedladdningar som läggs till via SABnzbd- och qBittorrent-kompatibla API:er, RSS-flöden och den bevakade mappen startar fortfarande direkt",
  "settings.general.allowUnsignedPlugins": "Tillåt osignerade plugin",
  "settings.general.allowUnsignedPlugins.hint":
    "Av: ett plugin kan bara installeras eller uppdateras från ett paket som är signerat med en betrodd nyckel. Redan installerade plugin fortsätter att köra",
  "settings.general.baseUrl": "Bas-URL",
  "settings.general.baseUrl.provisioned":
    "Satt med GONZO_BASE_URL eller konfigurationsfilen; ändra den där",
  "settings.general.baseUrl.hint":
    "Sökvägen Gonzo serveras under, till exempel /gonzo. Tom betyder roten. Gäller efter en omstart",
  "settings.general.speedUnits": "Hastighetsenheter",
  "settings.general.speedUnits.hint":
    "Varje hastighet visas och anges i byte (KiB/s, MiB/s, GiB/s) eller i bitar (Kbit/s, Mbit/s, Gbit/s), beroende på vad din linje säljs i. 1 Mbit/s är 1 000 000 bitar per sekund. Ditt eget val, sparas så fort du väljer",
  "settings.general.speedUnits.bytes": "Byte (MiB/s)",
  "settings.general.speedUnits.bits": "Bitar (Mbit/s)",
  "settings.general.speedUnits.saved": "Hastighetsenheter sparade",
  "settings.general.language": "Språk",
  "settings.general.language.hint":
    "Gränssnittets språk. Automatiskt följer din webbläsare. Ditt eget val, sparas så fort du väljer. Meddelanden som servern skriver, till exempel den detaljerade orsaken till att ett jobb misslyckades, förblir på engelska",
  "settings.general.language.auto": "Automatiskt (webbläsare)",
  "settings.general.language.saved": "Språk sparat",
  "settings.panes.general": "Allmänt",
  "settings.panes.downloads": "Nedladdningar",
  "settings.panes.storage": "Lagring och kategorier",
  "settings.panes.pp": "Efterbearbetning",
  "settings.panes.integrations": "API-åtkomst",
  "settings.panes.notifications": "Aviseringar",
  "settings.panes.webhooks": "Tredjepartsintegrationer",
  "settings.panes.app": "Mobil- och datorapp",
  "settings.panes.metrics": "Mätvärden",
  "settings.panes.watch": "Bevakad mapp",
  "settings.panes.rss": "RSS-flöden",
  "settings.panes.users": "Användare",
  "settings.panes.network": "Nätverk och proxy",
  "settings.panes.backup": "Säkerhetskopia och import",
  "settings.panes.appearance": "Utseende",
  "settings.panes.about": "Om och uppdateringar",
  "settings.panes.settings": "Inställningar",
  "settings.panes.group.core": "Kärna",
  "settings.panes.group.connect": "Anslut",
  "settings.panes.group.security": "Säkerhet",
  "settings.panes.group.system": "System",
  "settings.common.loadingWhat": "Läser in {what}",
  "settings.common.couldNotLoad": "Det gick inte att läsa in {what}",
  "settings.common.notAvailableYet": "{title} är inte tillgänglig ännu",
  "settings.aboutPane.checkOff": "Kontrollen är av",
  "settings.aboutPane.notChecked": "Inte kontrollerat ännu",
  "settings.aboutPane.firstCheck": "Den första kontrollen körs snart",
  "settings.aboutPane.available": "Version {latest} är tillgänglig",
  "settings.aboutPane.upToDate": "Du har den senaste versionen ({version})",
  "settings.aboutPane.noInfo": "Ingen versionsinformation ännu",
  "settings.aboutPane.releaseNotes": "Versionsanteckningar",
  "settings.aboutPane.lastChecked": "Senast kontrollerad {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Senast kontrollerad {when}; det gick inte att nå versionsservern",
  "settings.aboutPane.what": "versionsuppgifterna",
  "settings.aboutPane.checkOn": "Uppdateringskontrollen är på",
  "settings.aboutPane.checkTurnedOff": "Uppdateringskontrollen är av",
  "settings.aboutPane.alertTitle": "Gonzo {latest} är tillgänglig",
  "settings.aboutPane.alertBody": "Du kör {version}.",
  "settings.aboutPane.backUpNow": "Säkerhetskopiera nu",
  "settings.aboutPane.backUpPassphrase": "Säkerhetskopiera med lösenfras",
  "settings.aboutPane.installsNothing":
    "Gonzo installerar ingenting själv. Ta en säkerhetskopia först och distribuera sedan den nya avbilden själv.",
  "settings.aboutPane.version.title": "Version",
  "settings.aboutPane.version.description": "Bygget som körs nu",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Byggdatum",
  "settings.aboutPane.goVersion": "Go-version",
  "settings.aboutPane.platform": "Plattform",
  "settings.aboutPane.data.title": "Datakällor",
  "settings.aboutPane.data.description":
    "Data som följer med Gonzo, med den källhänvisning som licensen kräver.",
  "settings.aboutPane.geoCredit": "IP-geolokalisering av {source}",
  "settings.aboutPane.geo": "IP till land",
  "settings.aboutPane.geo.hint":
    "Placerar torrent-peers i ett land utan att fråga en extern tjänst. Licens CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Databas från {month}",
  "settings.aboutPane.geoMissing": "Finns inte i den här versionen",
  "settings.aboutPane.updates.title": "Uppdateringar",
  "settings.aboutPane.updates.description":
    "Ta reda på när en ny version publiceras",
  "settings.aboutPane.check": "Sök efter nya versioner",
  "settings.aboutPane.check.hint":
    "Av som standard. När den är på frågar Gonzo projektets GitHub-versioner en gång per dag, via den utgående proxyn om en är angiven. Förfrågan innehåller bara gonzo/<version>; inget om dig eller den här installationen. Aktivera händelsen Uppdatering tillgänglig under Aviseringar för att få veta",
  "settings.aboutPane.latest": "Senaste version",
  "settings.appearancePane.theme.system": "System",
  "settings.appearancePane.theme.light": "Ljust",
  "settings.appearancePane.theme.dark": "Mörkt",
  "settings.appearancePane.density.comfortable": "Bekväm",
  "settings.appearancePane.density.compact": "Kompakt",
  "settings.appearancePane.saved": "Utseende sparat",
  "settings.appearancePane.title": "Utseende",
  "settings.appearancePane.description":
    "Hur Gonzo ser ut för dig. Varje användare behåller sitt eget",
  "settings.appearancePane.save": "Spara utseende",
  "settings.appearancePane.footerNote": "Sparas med ditt konto",
  "settings.appearancePane.theme": "Tema",
  "settings.appearancePane.theme.hint":
    "System följer enhetens ljusa eller mörka läge",
  "settings.appearancePane.density": "Täthet",
  "settings.appearancePane.density.hint": "Kompakt ryms fler rader på en skärm",
  "settings.appearancePane.showResources":
    "Visa CPU och minne i det övre fältet",
  "settings.appearancePane.showResources.hint":
    "Bredvid nedladdningshastigheten, på breda skärmar; öppnar Diagnostik",
  "settings.appearancePane.showTorrentFiles":
    "Välj filer när en torrent läggs till",
  "settings.appearancePane.showTorrentFiles.hint":
    "Dialogrutan Lägg till nedladdning visar filerna i en torrent, eller i en magnetlänk så snart dess metadata har kommit. Av: alla filer läggs till, utom de som reglerna för oönskade filändelser utesluter, som vid tillägg via API:t.",
  "settings.appSection.qrTooLong": "Adressen är för lång för en QR-kod.",
  "settings.appSection.loadFailed":
    "Det gick inte att läsa in push-inställningarna",
  "settings.appSection.pushOn": "Push är på för den här enheten",
  "settings.appSection.pushOnBody": "{device} får aviseringar.",
  "settings.appSection.pushOff": "Push är av för den här enheten",
  "settings.appSection.turnOnFailed": "Det gick inte att slå på push",
  "settings.appSection.turnOffFailed": "Det gick inte att stänga av push",
  "settings.appSection.testSent":
    "Test skickat till {count, plural, one {# enhet} other {# enheter}}",
  "settings.appSection.testPartial": "Testet nådde {sent} av {total} enheter",
  "settings.appSection.testPartialBody":
    "En enhet som förblir onåbar tas bort när dess pushtjänst säger att den har gått ut.",
  "settings.appSection.testFailed": "Testpushen misslyckades",
  "settings.appSection.removed": "{device} borttagen",
  "settings.appSection.removeFailed": "Det gick inte att ta bort {device}",
  "settings.appSection.quietSaved": "Tysta timmar sparade",
  "settings.appSection.quietOff": "Tysta timmar avstängda",
  "settings.appSection.noDevice":
    "Ingen enhet prenumererar. Slå på det för att få aviseringar här.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# enhet} other {# enheter}} prenumererar · {names}",
  "settings.appSection.title": "Mobil- och datorapp",
  "settings.appSection.description":
    "Installera Gonzo från webbläsaren; ingen appbutik behövs",
  "settings.appSection.install": "Installera som app",
  "settings.appSection.install.hint":
    "Öppna den här sidan på din telefon och välj Lägg till på hemskärmen",
  "settings.appSection.showQr": "Visa QR-kod",
  "settings.appSection.push": "Push-aviseringar",
  "settings.appSection.sendTest": "Skicka test",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Tysta timmar",
  "settings.appSection.quiet.hint":
    "Ingen push mellan dessa tider, utom vid fel",
  "settings.appSection.thisDevice": "{device} (den här enheten)",
  "settings.appSection.lastPush": "senaste push {time}",
  "settings.appSection.lastPushFailed": "senaste push misslyckades: {error}",
  "settings.appSection.noAnswer": "inget svar",
  "settings.appSection.noPushYet": "ingen push skickad ännu",
  "settings.appSection.removeDevice": "Ta bort {device}",
  "settings.appSection.qr.description":
    "Skanna den här med telefonens kamera och välj sedan Lägg till på hemskärmen.",
  "settings.appSection.qr.aria": "QR-kod för {address}",
  "settings.appSection.notHttps":
    "Den här adressen är inte HTTPS, så en telefon installerar den som ett bokmärke och kan inte ta emot push. Öppna Gonzo över HTTPS för den fullständiga appen.",
  "settings.backupKeyCard.copied": "Säkerhetskopieringsnyckeln kopierad",
  "settings.backupKeyCard.couldNotCopy": "Det gick inte att kopiera",
  "settings.backupKeyCard.couldNotShow":
    "Det gick inte att visa säkerhetskopians nyckel",
  "settings.backupKeyCard.copyByHand":
    "Markera nyckeln och kopiera den för hand.",
  "settings.backupKeyCard.title": "Säkerhetskopieringsnyckel",
  "settings.backupKeyCard.keyId": "Nyckel-ID {id}",
  "settings.backupKeyCard.download": "Ladda ned",
  "settings.backupKeyCard.keepCopy": "Spara en kopia någon annanstans",
  "settings.backupKeyCard.keepCopy.body":
    "Förvara nyckeln utanför den här servern, till exempel i en lösenordshanterare. Säkerhetskopior som förseglats med den kan inte återställas på en annan maskin, eller efter att tillståndsmappen gått förlorad, utan den.",
  "settings.backupKeyCard.sub":
    "Varje säkerhetskopia innehåller hemligheterna, krypterade med den här instansens säkerhetskopieringsnyckel",
  "settings.backupKeyCard.showButton": "Visa säkerhetskopieringsnyckel",
  "settings.backupKeyCard.keyIdNote": "Nyckel-ID",
  "settings.backupKeyCard.note":
    "Spara en kopia av nyckeln någon annanstans än på den här servern. Utan den kan hemligheterna i en säkerhetskopia inte återställas på en annan maskin, eller efter att tillståndsmappen gått förlorad. En säkerhetskopia som förseglats med en lösenfras behöver den lösenfrasen i stället.",
  "settings.backup.kind.manual": "Manuell",
  "settings.backup.kind.nightly": "Nattlig",
  "settings.backup.kind.before_upgrade": "Före uppgradering",
  "settings.backup.kind.before_import": "Före import",
  "settings.backup.kind.before_restore": "Före återställning",
  "settings.backup.today": "Idag {time}",
  "settings.backup.yesterday": "Igår {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} och {count} till",
  "settings.backup.cmp.counts": "{backup} i säkerhetskopian · {now} nu",
  "settings.backup.cmp.wouldBeRemoved": "{names} skulle tas bort",
  "settings.backup.cmp.wouldComeBack": "{names} skulle komma tillbaka",
  "settings.backup.cmp.keysChanged":
    "{backup} i säkerhetskopian · {now} nu: {changed} skulle ändras",
  "settings.backup.cmp.catsChanged":
    "{backup} i säkerhetskopian · {now} nu, {changed} ändrade",
  "settings.backup.cmp.history": "{backup} rader i säkerhetskopian · {now} nu",
  "settings.backup.cmp.servers": "Servrar",
  "settings.backup.cmp.categories": "Kategorier",
  "settings.backup.cmp.apiKeys": "API-nycklar",
  "settings.backup.cmp.historyLabel": "Historik",
  "settings.backupPane.step.check": "Kontrollera fil",
  "settings.backupPane.step.compare": "Jämför",
  "settings.backupPane.step.restore": "Återställ",
  "settings.backupPane.step.recheck": "Kontrollera kön igen",
  "settings.backupPane.passphrase.tooShort": "Använd minst {min} tecken.",
  "settings.backupPane.passphrase.mismatch":
    "De två lösenfraserna är inte likadana.",
  "settings.backupPane.passphrase.title": "Försegla med en lösenfras",
  "settings.backupPane.passphrase.confirm": "Säkerhetskopiera med lösenfras",
  "settings.backupPane.passphrase.note":
    "Serverlösenord och API-nycklar i den här säkerhetskopian krypteras med en nyckel som görs av lösenfrasen, i stället för den här instansens säkerhetskopieringsnyckel, så att säkerhetskopian kan återställas på en annan maskin. Gonzo lagrar den inte: utan den går de hemligheterna inte att återskapa. Allt annat i säkerhetskopian är inte krypterat.",
  "settings.backupPane.passphrase": "Lösenfras",
  "settings.backupPane.passphrase.repeat": "Upprepa lösenfrasen",
  "settings.backupPane.made": "Säkerhetskopia skapad",
  "settings.backupPane.madeSealed":
    "{name} (hemligheter förseglade med din lösenfras)",
  "settings.backupPane.failed": "Säkerhetskopieringen misslyckades",
  "settings.backupPane.couldNotDownload": "Det gick inte att ladda ned",
  "settings.backupPane.deleted": "Säkerhetskopia raderad",
  "settings.backupPane.couldNotDelete": "Det gick inte att radera",
  "settings.backupPane.restored": "Säkerhetskopia återställd",
  "settings.backupPane.title": "Säkerhetskopior",
  "settings.backupPane.sub":
    "Inställningar, servrar, nycklar, kategorier, scheman och historik, med hemligheterna krypterade av den här instansens säkerhetskopieringsnyckel. Aldrig själva nedladdningarna.",
  "settings.backupPane.sealInstead": "Försegla med en lösenfras i stället",
  "settings.backupPane.backUpNow": "Säkerhetskopiera nu",
  "settings.backupPane.what": "säkerhetskopiorna",
  "settings.backupPane.empty":
    "Inga säkerhetskopior ännu. Säkerhetskopiera nu skapar den första.",
  "settings.backupPane.newestFirst": "Säkerhetskopior, nyaste först",
  "settings.backupPane.col.file": "Fil",
  "settings.backupPane.col.made": "Skapad",
  "settings.backupPane.col.size": "Storlek",
  "settings.backupPane.col.kind": "Typ",
  "settings.backupPane.col.actions": "Åtgärder",
  "settings.backupPane.downloadFile": "Ladda ned {name}",
  "settings.backupPane.restoreFile": "Återställ {name}",
  "settings.backupPane.deleteFile": "Radera {name}",
  "settings.backupPane.restoreTitle": "Återställa {name}?",
  "settings.backupPane.restoreMeta": "Skapad {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Återställ",
  "settings.backupPane.checking": "Kontrollerar filen…",
  "settings.backupPane.cannotRestore":
    "Den här säkerhetskopian kan inte återställas",
  "settings.backupPane.pauseTitle":
    "Nedladdningar pausas under återställningen",
  "settings.backupPane.pauseBody":
    "Cirka {seconds} sekunder. Jobb som finns i kön nu behålls och kontrolleras igen efteråt; filer på disk rörs inte. En säkerhetskopia av det aktuella tillståndet görs först.",
  "settings.backupPane.plainTitle":
    "Den här säkerhetskopian innehåller hemligheter",
  "settings.backupPane.plainBody":
    "Serverlösenord och API-nycklar finns i filen som vanlig text, inte krypterade. Den skapades av en äldre Gonzo. Återställning ersätter de som används nu.",
  "settings.backupPane.secretsBackTitle": "Hemligheterna kommer tillbaka också",
  "settings.backupPane.secretsBackBody":
    "De är krypterade med den här instansens säkerhetskopieringsnyckel, så serverlösenord och API-nycklar återställs utan att något frågas.",
  "settings.backupPane.keyForSecrets":
    "Säkerhetskopieringsnyckel för hemligheter",
  "settings.backupPane.keyForSecrets.placeholder":
    "Klistra in säkerhetskopieringsnyckeln, eller lämna tomt för att återställa allt utom hemligheterna",
  "settings.backupPane.passForSecrets": "Lösenfras för hemligheter",
  "settings.backupPane.passForSecrets.placeholder":
    "Lämna tomt för att återställa allt utom hemligheterna",
  "settings.backupPane.restoring":
    "Återställer. Nedladdningar är pausade tills det är klart.",
  "settings.backupPane.doneTitle": "Återställd",
  "settings.backupPane.doneBody":
    "En säkerhetskopia av det tidigare tillståndet är {previous}. {count, plural, one {# jobb i kön} other {# jobb i kön}} kontrollerades igen{pause, select, paused {; nedladdningar förblir pausade som de var.} resumed {; nedladdningar återupptogs.} other {.}}{secrets, select, restored { Serverlösenord och API-nycklar återställdes från säkerhetskopian.} kept { Serverlösenord och API-nycklar som användes tidigare behölls.} other {}}",
  "settings.backupPane.keptWord": "sparad",
  "settings.backupPane.deleteTitle": "Radera {name}?",
  "settings.backupPane.deleteButton": "Radera säkerhetskopia",
  "settings.backupPane.deleteBody":
    "Arkivet tas bort från den här servern. Nedladdade filer påverkas inte.",
  "settings.backupPane.auto.what":
    "inställningarna för automatisk säkerhetskopiering",
  "settings.backupPane.auto.timeError":
    "Använd 24-timmars HH:MM, till exempel 12:00.",
  "settings.backupPane.auto.daysError":
    "Ange ett heltal för antal dagar, 1 eller fler.",
  "settings.backupPane.auto.folderError":
    "Använd en absolut sökväg, en som börjar med /.",
  "settings.backupPane.auto.saved": "Automatiska säkerhetskopior sparade",
  "settings.backupPane.auto.title": "Automatiska säkerhetskopior",
  "settings.backupPane.auto.saveAria": "Spara automatiska säkerhetskopior",
  "settings.backupPane.auto.nightly": "Nattligen kl.",
  "settings.backupPane.auto.nightly.hint":
    "Lämna tomt för ingen nattlig säkerhetskopia. Görs också före varje import och återställning",
  "settings.backupPane.auto.timeAria": "Tid för säkerhetskopia",
  "settings.backupPane.auto.keep": "Spara i",
  "settings.backupPane.auto.keep.hint":
    "Antal dagar en nattlig säkerhetskopia sparas; manuella säkerhetskopior finns kvar tills du raderar dem",
  "settings.backupPane.auto.daysAria": "Dagar att spara",
  "settings.backupPane.auto.folder": "Mapp",
  "settings.backupPane.auto.folder.hint":
    "På tillståndsvolymen om du inte väljer en annan",
  "settings.backupPane.auto.folderAria": "Mapp för säkerhetskopior",
  "settings.backupPane.import.none": "Ingen import ännu.",
  "settings.backupPane.import.rolledBack": "återställd till tidigare läge",
  "settings.backupPane.import.rollbackKept": "återställningskopia sparad",
  "settings.backupPane.import.noRollback": "kan inte längre ångras",
  "settings.backupPane.import.last":
    "Senaste import {when} · {servers} servrar, {keys} nycklar, {categories} kategorier · {state}",
  "settings.backupPane.import.loadFailed":
    "Det gick inte att läsa in den senaste importen.",
  "settings.backupPane.import.title": "Importera från SABnzbd",
  "settings.backupPane.import.sub":
    "Servrar, nycklar, kategorier och sökvägar; aldrig kön eller historiken",
  "settings.backupPane.import.open": "Öppna import",
  "settings.categoriesCard.noCap": "Ingen gräns",
  "settings.categoriesCard.custom": "Anpassad…",
  "settings.categoriesCard.aliases.tooMany":
    "En kategori får ha högst 50 alias.",
  "settings.categoriesCard.aliases.tooLong":
    "”{alias}…” är längre än 100 tecken.",
  "settings.categoriesCard.aliases.twice": "”{alias}” är angivet två gånger.",
  "settings.categoriesCard.couldNotReorder":
    "Det gick inte att ändra ordningen",
  "settings.categoriesCard.nameRequired":
    "Ange ett namn för kategorin, till exempel tv eller movies.",
  "settings.categoriesCard.nameExists":
    "Det finns redan en kategori med det här namnet. Redigera den från listan.",
  "settings.categoriesCard.capError":
    "Ange en hastighet i {unit}, till exempel {example}.",
  "settings.categoriesCard.saved": "Kategorin {name} sparad",
  "settings.categoriesCard.deleted": "Kategorin {name} raderad",
  "settings.categoriesCard.moved":
    "{count, plural, one {# jobb} other {# jobb}} flyttades till {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# jobb} other {# jobb}} flyttades till standardkategorin.",
  "settings.categoriesCard.couldNotDelete": "Det gick inte att radera {name}",
  "settings.categoriesCard.what": "kategorierna",
  "settings.categoriesCard.title": "Kategorier",
  "settings.categoriesCard.sub":
    "Ordningen avgör företräde när ett jobb matchar flera; dra för att ändra ordning. Appar som använder API:et väljer kategori med namn.",
  "settings.categoriesCard.add": "Lägg till kategori",
  "settings.categoriesCard.byPrecedence": "Kategorier i företrädesordning",
  "settings.categoriesCard.col.order": "Ordning",
  "settings.categoriesCard.col.category": "Kategori",
  "settings.categoriesCard.col.folder": "Mapp",
  "settings.categoriesCard.col.priority": "Prioritet",
  "settings.categoriesCard.col.pp": "Efterbearbetning",
  "settings.categoriesCard.col.cap": "Hastighetsgräns",
  "settings.categoriesCard.col.unpack": "Uppackning",
  "settings.categoriesCard.col.actions": "Åtgärder",
  "settings.categoriesCard.defaultChip": "* standard",
  "settings.categoriesCard.completeFolder": "(mappen för klara)",
  "settings.categoriesCard.directUnpack": "Direkt uppackning",
  "settings.categoriesCard.editCategory": "Redigera kategorin {name}",
  "settings.categoriesCard.deleteCategory": "Radera kategorin {name}",
  "settings.categoriesCard.newCategory": "Ny kategori",
  "settings.categoriesCard.editTitle": "Redigera kategori · {name}",
  "settings.categoriesCard.defaultWord": "standard",
  "settings.categoriesCard.editor.description":
    "Gäller nya jobb; pågående jobb behåller sina inställningar",
  "settings.categoriesCard.moveUp": "Flytta upp",
  "settings.categoriesCard.moveDown": "Flytta ned",
  "settings.categoriesCard.saveAria": "Spara kategori",
  "settings.categoriesCard.name": "Namn",
  "settings.categoriesCard.name.defaultHint":
    "Standardkategorin kan inte döpas om eller raderas",
  "settings.categoriesCard.name.hint":
    "En kategori kan inte döpas om; radera den och lägg till en ny",
  "settings.categoriesCard.outputFolder": "Utmatningsmapp",
  "settings.categoriesCard.outputFolder.hint": "Inuti mappen för klara",
  "settings.categoriesCard.defaultPriority": "Standardprioritet",
  "settings.categoriesCard.capLabel": "Hastighetsgräns för den här kategorin",
  "settings.categoriesCard.capHint": "Den globala gränsen gäller fortfarande",
  "settings.categoriesCard.customCap": "Anpassad hastighetsgräns ({unit})",
  "settings.categoriesCard.pp": "Efterbearbetning",
  "settings.categoriesCard.encrypted": "Krypterade arkiv",
  "settings.categoriesCard.duplicates": "Dubbletter",
  "settings.categoriesCard.followDefault": "Följ standarden ({value})",
  "settings.categoriesCard.debrid": "Skicka torrenter till debrid",
  "settings.categoriesCard.debrid.none": "Använd inte debrid",
  "settings.categoriesCard.debrid.hint":
    "Torrenter och magnetlänkar i den här kategorin går till det här debrid-kontot i stället för att avvisas.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Skickar NZB-filen och dess namn till TorBox, som hämtar den och levererar filerna över HTTPS. Reserv gör det bara när de egna servrarna inte kan slutföra jobbet eller ingen är inställd.",
  "settings.categoriesCard.torbox.off": "Av",
  "settings.categoriesCard.torbox.fallback": "Reserv",
  "settings.categoriesCard.torbox.always": "Alltid",
  "settings.categoriesCard.torboxAccount": "TorBox-konto",
  "settings.categoriesCard.torboxAccount.auto": "Automatiskt",
  "settings.categoriesCard.debridUncached": "Om den inte finns i cachen",
  "settings.categoriesCard.debridUncached.hint":
    "Vad som händer med en torrent i den här kategorin när debrid-tjänsten inte har den i cachen.",
  "settings.categoriesCard.debridUnknown": "Om tjänsten inte kan säga",
  "settings.categoriesCard.debridUnknown.hint":
    "Samma sak när tjänsten saknar cachekontroll (Real-Debrid, AllDebrid), kontrollen misslyckas eller torrenten saknar infohash. Det håller aldrig upp nedladdningen.",
  "settings.categoriesCard.debridPolicy.debrid": "Skicka till debrid ändå",
  "settings.categoriesCard.debridPolicy.torrent":
    "Hämta med BitTorrent-klienten",
  "settings.categoriesCard.debridPolicy.refuse": "Avvisa",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Behandla som inte i cachen",
  "settings.categoriesCard.debridPolicy.custom":
    "Egen ordning (inställd via API:t)",
  "settings.categoriesCard.matchNames": "Matcha namn",
  "settings.categoriesCard.matchNames.hint":
    "Används när ett jobb kommer in utan kategori",
  "settings.categoriesCard.aliasesLabel": "Alias",
  "settings.categoriesCard.aliases.hint":
    "Andra namn för den här kategorin, till exempel en indexerares kategori eller nummer. Använd * för valfri text och ? för ett tecken; skiftläge ignoreras. Det exakta kategorinamnet vinner, sedan den första kategorin i listan med ett matchande alias.",
  "settings.categoriesCard.direct": "Direkt uppackning",
  "settings.categoriesCard.direct.hint":
    "Packa upp arkiv medan resten laddas ned; blir klart tidigare för stora jobb, använder mer disk-I/O",
  "settings.categoriesCard.direct.followHint":
    "Följer standarden i fönstret Efterbearbetning. Packa upp arkiv medan resten laddas ned; blir klart tidigare för stora jobb, använder mer disk-I/O",
  "settings.categoriesCard.deobfuscate": "Döp om obfuskerade filer",
  "settings.categoriesCard.deobfuscate.hint":
    "Återställer riktiga namn från arkivhuvuden, NZB-ämnet och filtypen",
  "settings.categoriesCard.deobfuscate.followHint":
    "Följer standarden i fönstret Efterbearbetning. Återställer riktiga namn från arkivhuvuden, NZB-ämnet och filtypen",
  "settings.categoriesCard.samples": "Ta bort exempelfiler",
  "settings.categoriesCard.samples.hint":
    "Raderar sample- och proof-filer som är mycket mindre än huvudvideon",
  "settings.categoriesCard.samples.followHint":
    "Följer standarden i fönstret Efterbearbetning. Raderar sample- och proof-filer som är mycket mindre än huvudvideon",
  "settings.categoriesCard.hardlink":
    "Hårdlänka färdiga filer under nedladdningen",
  "settings.categoriesCard.hardlink.notPossible": "Inte möjligt nu: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Länkar verifierade filer som inte är arkiv till jobbets mapp i Klara medan resten laddas ned; tas bort igen om jobbet misslyckas",
  "settings.categoriesCard.hardlink.followHint":
    "Följer standarden i fönstret Efterbearbetning. Länkar verifierade filer som inte är arkiv till jobbets mapp i Klara medan resten laddas ned; tas bort igen om jobbet misslyckas",
  "settings.categoriesCard.sbl":
    "Starta alltid före kategorier med lägre prioritet",
  "settings.categoriesCard.deleteTitle": "Radera kategorin {name}?",
  "settings.categoriesCard.deleteButton": "Radera kategori",
  "settings.categoriesCard.deleteBody":
    "Redan färdiga nedladdningar rörs inte. Köade eller aktiva nedladdningar i den här kategorin flyttas till:",
  "settings.categoriesCard.moveTo": "Flytta köade nedladdningar till",
  "settings.categoriesCard.defaultCategory": "Standardkategori",
  "settings.clientKeysBox.couldNotCopy": "Det gick inte att kopiera",
  "settings.clientKeysBox.copied": "Nyckel kopierad",
  "settings.clientKeysBox.copyByHand":
    "Markera nyckeln och kopiera den för hand.",
  "settings.clientKeysBox.newKeyFor": "Ny nyckel för {name}",
  "settings.clientKeysBox.keyFor": "Nyckel för {name}",
  "settings.clientKeysBox.shownOnce":
    "Kopiera den nu. Den visas bara en gång; Gonzo behåller bara en hash och kan inte visa den igen.",
  "settings.clientKeysBox.copyKey": "Kopiera nyckel",
  "settings.clientKeysBox.apiKey": "API-nyckel",
  "settings.clientKeysBox.rotatedHint":
    "Den gamla nyckeln slutade fungera. Ge den här till appen.",
  "settings.clientKeysBox.newHint":
    "Ge den här nyckeln till appen som dess API-nyckel.",
  "settings.clientKeysBox.nameRequired":
    "Ange namnet på appen som ska använda nyckeln",
  "settings.clientKeysBox.new.title": "Ny nyckel",
  "settings.clientKeysBox.new.description":
    "En nyckel per app, så att var och en kan stängas av eller roteras för sig.",
  "settings.clientKeysBox.create": "Skapa nyckel",
  "settings.clientKeysBox.app": "App",
  "settings.clientKeysBox.app.placeholder": "Verktyg eller app",
  "settings.clientKeysBox.can": "Får",
  "settings.clientKeysBox.couldNotEnable": "Det gick inte att aktivera {name}",
  "settings.clientKeysBox.couldNotDisable":
    "Det gick inte att inaktivera {name}",
  "settings.clientKeysBox.revokedToast": "Nyckeln för {name} återkallades",
  "settings.clientKeysBox.title": "API-nycklar per app",
  "settings.clientKeysBox.sub":
    "En nyckel per klient, så att en app aldrig kan ta bort det en annan lade till. Varje nyckel ser och ändrar bara sina egna jobb om den inte har full åtkomst.",
  "settings.clientKeysBox.newKey": "Ny nyckel",
  "settings.clientKeysBox.what": "API-nycklarna",
  "settings.clientKeysBox.empty":
    "Inga nycklar per app ännu. Ny nyckel skapar den första.",
  "settings.clientKeysBox.col.app": "App",
  "settings.clientKeysBox.col.key": "Nyckel",
  "settings.clientKeysBox.col.can": "Får",
  "settings.clientKeysBox.col.lastUsed": "Senast använd",
  "settings.clientKeysBox.col.on": "På",
  "settings.clientKeysBox.col.actions": "Åtgärder",
  "settings.clientKeysBox.neverUsed": "aldrig använd",
  "settings.clientKeysBox.enable": "Aktivera {name}",
  "settings.clientKeysBox.rotate": "Rotera {name}",
  "settings.clientKeysBox.revoke": "Återkalla {name}",
  "settings.clientKeysBox.rotateTitle": "Rotera nyckeln för {name}?",
  "settings.clientKeysBox.rotateButton": "Rotera nyckel",
  "settings.clientKeysBox.rotateBody":
    "Den nuvarande nyckeln slutar fungera direkt. {name} måste få den nya.",
  "settings.clientKeysBox.revokeTitle": "Återkalla nyckeln för {name}?",
  "settings.clientKeysBox.revokeButton": "Återkalla nyckel",
  "settings.clientKeysBox.revokeBody":
    "Nyckeln slutar fungera direkt och kan inte återställas; skapa en ny nyckel om {name} behöver åtkomst igen.",
  "settings.apiTokensBox.copied": "{what} kopierad",
  "settings.apiTokensBox.couldNotCopy": "Det gick inte att kopiera",
  "settings.apiTokensBox.copyByHand":
    "Markera {what} och kopiera den för hand.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Kopiera den nu. Den visas bara en gång; Gonzo behåller bara en hash och kan inte visa den igen.",
  "settings.apiTokensBox.copyToken": "Kopiera token",
  "settings.apiTokensBox.apiToken": "API-token",
  "settings.apiTokensBox.bearerHint":
    "Skicka den som Authorization: Bearer, aldrig i adressen.",
  "settings.apiTokensBox.tryIt": "Testa",
  "settings.apiTokensBox.nameRequired":
    "Ange vad som ska använda den här token",
  "settings.apiTokensBox.new.title": "Ny token",
  "settings.apiTokensBox.new.description":
    "En token agerar som du och gör aldrig mer än din roll tillåter.",
  "settings.apiTokensBox.create": "Skapa token",
  "settings.apiTokensBox.name": "Namn",
  "settings.apiTokensBox.name.placeholder": "Skript eller verktyg",
  "settings.apiTokensBox.can": "Får",
  "settings.apiTokensBox.viewerHint": "En läsare kan bara skapa läs-token.",
  "settings.apiTokensBox.expires": "Går ut",
  "settings.apiTokensBox.revokedToast": "Token {name} återkallades",
  "settings.apiTokensBox.title": "Personliga API-token",
  "settings.apiTokensBox.sub":
    "För skript och verktyg som anropar det inbyggda API:et som dig. Varje token har ett omfång och kan återkallas för sig.",
  "settings.apiTokensBox.everyone": "Allas token",
  "settings.apiTokensBox.newToken": "Ny token",
  "settings.apiTokensBox.what": "API-token",
  "settings.apiTokensBox.emptyEveryone":
    "Ingen har skapat någon token ännu. Ny token skapar den första.",
  "settings.apiTokensBox.emptyMine":
    "Du har inga token ännu. Ny token skapar den första.",
  "settings.apiTokensBox.col.name": "Namn",
  "settings.apiTokensBox.col.user": "Användare",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Får",
  "settings.apiTokensBox.col.lastUsed": "Senast använd",
  "settings.apiTokensBox.col.expires": "Går ut",
  "settings.apiTokensBox.col.actions": "Åtgärder",
  "settings.apiTokensBox.limitedTo": "begränsad till {scope}",
  "settings.apiTokensBox.neverUsed": "aldrig använd",
  "settings.apiTokensBox.expired": "utgången",
  "settings.apiTokensBox.revoke": "Återkalla {name}",
  "settings.apiTokensBox.revokeTitle": "Återkalla {name}?",
  "settings.apiTokensBox.revokeButton": "Återkalla token",
  "settings.apiTokensBox.revokeBody":
    "Token slutar fungera direkt, och det gör även alla händelseströmmar den har öppna. Den kan inte återställas; skapa en ny token om något fortfarande behöver åtkomst.",
  "settings.destinations.kind.folder": "Mapp eller monteringspunkt",
  "settings.destinations.kind.folder.hint":
    "En mapp som Gonzo kan skriva till: en lokal disk, eller en NFS- eller SMB-resurs monterad i containern",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "SSH-filöverföring, värdnyckel fastlåst",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "Vanlig FTP, eller FTP över TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "En Windows- eller Samba-resurs, SMB 2 och 3",
  "settings.destinations.kind.s3": "S3-lagring",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 och andra S3-kompatibla lager",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "En WebDAV-samling över http eller https",
  "settings.destinations.err.name": "Ge målet ett namn.",
  "settings.destinations.err.number":
    "Ange ett heltal, eller lämna tomt för ingen gräns.",
  "settings.destinations.err.path":
    "Använd en absolut sökväg, en som börjar med /.",
  "settings.destinations.err.bucket": "Ange bucketnamnet.",
  "settings.destinations.err.accessKey": "Ange åtkomstnyckeln.",
  "settings.destinations.err.secretKey": "Ange den hemliga nyckeln.",
  "settings.destinations.err.url":
    "Ange adressen, till exempel https://dav.example.com/backups.",
  "settings.destinations.err.host": "Ange serverns värdnamn eller adress.",
  "settings.destinations.err.port": "Porten ligger mellan 1 och 65535.",
  "settings.destinations.err.share": "Ange resursnamnet.",
  "settings.destinations.err.username": "Ange användarnamnet.",
  "settings.destinations.err.password":
    "Ange lösenordet, eller använd en privat nyckel.",
  "settings.destinations.err.privateKey": "Klistra in den privata nyckeln.",
  "settings.destinations.keepsBoth":
    "Behåller de {count} nyaste eller nyare än {days} dagar",
  "settings.destinations.keepsCount": "Behåller de {count} nyaste",
  "settings.destinations.keepsDays": "Behåller nyare än {days} dagar",
  "settings.destinations.keepsAll": "Behåller allt",
  "settings.destinations.notUploaded": "Inte uppladdad ännu",
  "settings.destinations.uploaded": "Uppladdad",
  "settings.destinations.failed": "Misslyckades",
  "settings.destinationsCard.fetched": "Säkerhetskopia nedladdad",
  "settings.destinationsCard.fetchedBody":
    "{name} finns i listan över säkerhetskopior; kontrollera den och återställ.",
  "settings.destinationsCard.couldNotDownload": "Det gick inte att ladda ned",
  "settings.destinationsCard.remote.title": "Säkerhetskopior på {name}",
  "settings.destinationsCard.remote.description":
    "Ladda ned en till listan över säkerhetskopior och återställ den sedan som vanligt.",
  "settings.destinationsCard.couldNotList":
    "Det gick inte att lista säkerhetskopiorna där",
  "settings.destinationsCard.connecting": "Ansluter till {name}…",
  "settings.destinationsCard.noneStored":
    "Inga Gonzo-säkerhetskopior är lagrade på det här målet ännu.",
  "settings.destinationsCard.remote.newestFirst":
    "Säkerhetskopior på {name}, nyaste först",
  "settings.destinationsCard.col.file": "Fil",
  "settings.destinationsCard.col.made": "Skapad",
  "settings.destinationsCard.col.size": "Storlek",
  "settings.destinationsCard.col.kind": "Typ",
  "settings.destinationsCard.col.actions": "Åtgärder",
  "settings.destinationsCard.restore": "Återställ",
  "settings.destinationsCard.download": "Ladda ned",
  "settings.destinationsCard.restoreFile": "Återställ {name}",
  "settings.destinationsCard.downloadFile": "Ladda ned {name}",
  "settings.destinationsCard.uploadStarted": "Uppladdning startad",
  "settings.destinationsCard.uploadStartedBody":
    "Den senaste säkerhetskopian kopieras till {name}.",
  "settings.destinationsCard.couldNotUpload": "Det gick inte att ladda upp",
  "settings.destinationsCard.removed": "Mål borttaget",
  "settings.destinationsCard.couldNotRemove": "Det gick inte att ta bort",
  "settings.destinationsCard.title": "Fjärrmål",
  "settings.destinationsCard.sub":
    "Varje säkerhetskopia kopieras hit sedan den skrivits, så att en förlorad disk inte tar säkerhetskopiorna med sig.",
  "settings.destinationsCard.add": "Lägg till mål",
  "settings.destinationsCard.what": "målen",
  "settings.destinationsCard.empty":
    "Inga fjärrmål. Lägg till ett SFTP-, FTP-, SMB-, S3-, WebDAV- eller monterat mappmål för att hålla kopior utanför den här servern.",
  "settings.destinationsCard.col.destination": "Mål",
  "settings.destinationsCard.col.type": "Typ",
  "settings.destinationsCard.col.lastUpload": "Senaste uppladdning",
  "settings.destinationsCard.off": "Av",
  "settings.destinationsCard.uploadNewest":
    "Ladda upp den senaste säkerhetskopian till {name}",
  "settings.destinationsCard.backupsOn": "Säkerhetskopior på {name}",
  "settings.destinationsCard.edit": "Redigera {name}",
  "settings.destinationsCard.remove": "Ta bort {name}",
  "settings.destinationsCard.removeTitle": "Ta bort {name}?",
  "settings.destinationsCard.removeButton": "Ta bort mål",
  "settings.destinationsCard.removeBody":
    "Gonzo slutar kopiera säkerhetskopior dit. Säkerhetskopior som redan lagrats på målet raderas inte.",
  "settings.destinationEditor.step.connect": "Anslut och logga in",
  "settings.destinationEditor.step.write": "Skriv en testfil",
  "settings.destinationEditor.step.read": "Läs tillbaka den",
  "settings.destinationEditor.step.delete": "Radera den",
  "settings.destinationEditor.hostKeyFirst":
    "Testa anslutningen först: värdnyckeln den visar låses fast.",
  "settings.destinationEditor.added": "Mål tillagt",
  "settings.destinationEditor.savedToast": "Mål sparat",
  "settings.destinationEditor.addTitle": "Lägg till mål",
  "settings.destinationEditor.editTitle": "Redigera mål · {name}",
  "settings.destinationEditor.couldNotSave": "Det gick inte att spara målet",
  "settings.destinationEditor.name": "Namn",
  "settings.destinationEditor.name.placeholder": "NAS, extern bucket",
  "settings.destinationEditor.type": "Typ",
  "settings.destinationEditor.folder": "Mapp",
  "settings.destinationEditor.folder.hint":
    "För NFS: montera exporten i containern (en Docker-volym eller en Kubernetes-volym) och välj monteringen här",
  "settings.destinationEditor.host": "Värd",
  "settings.destinationEditor.port": "Port",
  "settings.destinationEditor.share": "Resurs",
  "settings.destinationEditor.domain": "Domän",
  "settings.destinationEditor.optional": "Valfritt",
  "settings.destinationEditor.userName": "Användarnamn",
  "settings.destinationEditor.userName.ftpHint": "Tomt för anonym inloggning",
  "settings.destinationEditor.dirInShare": "Katalog i resursen",
  "settings.destinationEditor.dir": "Katalog",
  "settings.destinationEditor.dir.hint": "Skapas om den inte finns",
  "settings.destinationEditor.signInWith": "Logga in med",
  "settings.destinationEditor.auth.password": "Lösenord",
  "settings.destinationEditor.auth.key": "Privat nyckel",
  "settings.destinationEditor.password": "Lösenord",
  "settings.destinationEditor.password.stored":
    "Sparat; skriv ett nytt för att ersätta det",
  "settings.destinationEditor.keyPassphrase": "Nyckelns lösenfras",
  "settings.destinationEditor.keyPassphrase.hint":
    "Bara när nyckeln är krypterad",
  "settings.destinationEditor.privateKey": "Privat nyckel",
  "settings.destinationEditor.privateKey.stored":
    "Sparad; klistra in en ny nyckel för att ersätta den",
  "settings.destinationEditor.privateKey.hint":
    "Lagras som en hemlighet och visas aldrig igen",
  "settings.destinationEditor.pinned": "Fastlåst värdnyckel",
  "settings.destinationEditor.forget": "Glöm",
  "settings.destinationEditor.notPinned":
    "Inte fastlåst ännu. Testa anslutningen: nyckeln servern visar låses fast, och en annan nyckel nekas därefter.",
  "settings.destinationEditor.security": "Säkerhet",
  "settings.destinationEditor.tls.none": "Ingen (vanlig FTP)",
  "settings.destinationEditor.tls.explicit": "Explicit TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "Implicit TLS (FTPS, port 990)",
  "settings.destinationEditor.tls.plainHint":
    "Vanlig FTP skickar lösenordet okrypterat",
  "settings.destinationEditor.tls.checkedHint":
    "Certifikatet kontrolleras mot systemets rotcertifikat",
  "settings.destinationEditor.endpoint": "Slutpunkt",
  "settings.destinationEditor.endpoint.hint":
    "Tom för AWS. MinIO, Backblaze B2, Wasabi och Cloudflare R2 har sina egna",
  "settings.destinationEditor.region": "Region",
  "settings.destinationEditor.region.hint": "auto för Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Prefix",
  "settings.destinationEditor.prefix.hint":
    "Säkerhetskopior hamnar under det här nyckelprefixet",
  "settings.destinationEditor.accessKey": "Åtkomstnyckel",
  "settings.destinationEditor.secretKey": "Hemlig nyckel",
  "settings.destinationEditor.pathStyle": "Adressering i sökvägsstil",
  "settings.destinationEditor.address": "Adress",
  "settings.destinationEditor.address.hint":
    "Samlingen säkerhetskopiorna sparas i; skapas om den saknas",
  "settings.destinationEditor.certPin": "Certifikatfastlåsning",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 för serverns certifikat",
  "settings.destinationEditor.certPin.hint":
    "Valfritt: lita bara på det här certifikatet, för en server med ett självsignerat",
  "settings.destinationEditor.skipVerify": "Verifiera inte certifikatet",
  "settings.destinationEditor.skipVerify.hint":
    "Vem som helst i nätverket kan då läsa trafiken",
  "settings.destinationEditor.keepNewest": "Behåll de nyaste",
  "settings.destinationEditor.noLimit": "Ingen gräns",
  "settings.destinationEditor.keepNewest.hint": "Säkerhetskopior",
  "settings.destinationEditor.keepFor": "Behåll i",
  "settings.destinationEditor.keepFor.hint":
    "Dagar. Om båda är satta behålls en säkerhetskopia när någon av dem behåller den",
  "settings.destinationEditor.retention.proxy":
    "Lagringstiden raderar bara gonzos egna säkerhetskopior där, aldrig den nyaste eller den som gjordes före en uppgradering. Det här målet går via den utgående proxyn.",
  "settings.destinationEditor.retention.folder":
    "Lagringstiden raderar bara gonzos egna säkerhetskopior där, aldrig den nyaste eller den som gjordes före en uppgradering. En mapp skrivs direkt.",
  "settings.destinationEditor.retention.direct":
    "Lagringstiden raderar bara gonzos egna säkerhetskopior där, aldrig den nyaste eller den som gjordes före en uppgradering. Det här målet ansluter direkt; den utgående proxyn gäller inte.",
  "settings.destinationEditor.enabled": "Aktiverad",
  "settings.destinationEditor.beforeUpgrade":
    "Ladda också upp säkerhetskopian som görs före en uppgradering",
  "settings.destinationEditor.testing": "Testar…",
  "settings.destinationEditor.testConnection": "Testa anslutning",
  "settings.destinationEditor.testResult": "Resultat av anslutningstest",
  "settings.destinationEditor.works":
    "Målet fungerar: en testfil skrevs, lästes tillbaka och raderades.",
  "settings.destinationEditor.hostKeyPinned": "Värdnyckeln {key} är fastlåst.",
  "settings.destinationEditor.hostKeyShown": "Värdnyckel {key}.",
  "settings.destinationEditor.hostKeyChanged": "Serverns värdnyckel ändrades",
  "settings.destinationEditor.hostKeyChanged.body":
    "Den presenterade en annan nyckel än den som är fastlåst. Om du installerade om servern, lås fast den nya nyckeln; annars kan någon avlyssna anslutningen.",
  "settings.destinationEditor.pinNewKey": "Lås fast den nya nyckeln",
  "settings.destinationEditor.certNotTrusted": "Certifikatet är inte betrott",
  "settings.destinationEditor.certNotTrusted.body":
    "Serverns certifikat har SHA-256 {fingerprint}. Om det är det du förväntar dig, lås fast det för att lita på det.",
  "settings.destinationEditor.pinCert": "Lås fast det här certifikatet",
  "settings.downloadsPane.couldNotLoad": "Det gick inte att läsa in",
  "settings.downloadsPane.couldNotLoadLimit":
    "Det gick inte att läsa in gränsen",
  "settings.downloadsPane.limitError":
    "Ange ett tal, 0 eller mer. 0 betyder ingen gräns.",
  "settings.downloadsPane.limitRemoved": "Bandbreddsgräns borttagen",
  "settings.downloadsPane.limitSaved": "Bandbreddsgräns sparad",
  "settings.downloadsPane.bandwidth.title": "Bandbreddsgräns",
  "settings.downloadsPane.bandwidth.description":
    "Det mesta alla nedladdningar tillsammans får använda. En schemaregel eller pausknappen ändrar detta en tid; schemat tar över igen vid nästa tidpunkt.",
  "settings.downloadsPane.bandwidth.save": "Spara bandbreddsgräns",
  "settings.speedLimits.title": "Gränser per protokoll",
  "settings.speedLimits.description":
    "Varje protokoll kan ha en gräns under den globala gränsen ovan, som gäller för alla tillsammans: en högre gräns sänks till den, och ett protokoll utan gräns hålls av den. BitTorrent-uppladdning är ingen nedladdning, så den globala gränsen begränsar den inte. 0 betyder ingen gräns.",
  "settings.speedLimits.alt": "{name}, alternativ",
  "settings.speedLimits.altGlobal": "Global gräns, alternativ",
  "settings.speedLimits.altOn": "Alternativa hastigheter",
  "settings.speedLimits.altOn.hint":
    "När de är på ersätter de alternativa värdena de vanliga där de är angivna (över 0). En schemaregel kan slå på dem under en tid på dygnet.",
  "settings.speedLimits.hint": "Gäller varje värde ovan.",
  "settings.speedLimits.save": "Spara gränser per protokoll",
  "settings.speedLimits.saved": "Gränser per protokoll sparade",
  "settings.speedLimits.couldNotLoad":
    "Det gick inte att läsa in gränserna per protokoll",
  "settings.downloadsPane.limit": "Gräns",
  "settings.downloadsPane.limit.hint": "0 betyder ingen gräns.",
  "settings.downloadsPane.unit": "Enhet",
  "settings.downloadsPane.cancelSaved": "Avbrytningsbeteende sparat",
  "settings.downloadsPane.cancel.title": "När en nedladdning avbryts",
  "settings.downloadsPane.cancel.save": "Spara avbrytningsbeteende",
  "settings.downloadsPane.files": "Nedladdade filer",
  "settings.downloadsPane.files.hint":
    "Gäller när avbrytningsbegäran inte väljer. Färdiga nedladdningar rörs aldrig.",
  "settings.downloadsPane.files.retain":
    "Behåll de filer som redan laddats ned",
  "settings.downloadsPane.files.delete":
    "Radera de filer som redan laddats ned",
  "settings.downloadsPane.delayError":
    "Ange ett heltal för minuter, 0 till 1440.",
  "settings.downloadsPane.delayOff":
    "Mycket nya inlägg hålls inte längre tillbaka",
  "settings.downloadsPane.delaySaved": "Spridningsfördröjning sparad",
  "settings.downloadsPane.delay.title": "Håll tillbaka mycket nya inlägg",
  "settings.downloadsPane.delay.description":
    "Ett jobb vars nyaste artikel publicerades för mindre än så här länge sedan väntar i kön, så att varje server har den innan nedladdningen startar. Kön visar när det startar. Prioriteten Tvinga och Tvingad start hoppar över väntan.",
  "settings.downloadsPane.delay.save": "Spara spridningsfördröjning",
  "settings.downloadsPane.delay": "Spridningsfördröjning (minuter)",
  "settings.downloadsPane.delay.hint": "0 håller inte tillbaka något",
  "settings.downloadsPane.jobsError": "Ange ett heltal från 1 till 8.",
  "settings.downloadsPane.jobsSaved": "Samtidiga jobb sparade",
  "settings.downloadsPane.jobs.title": "Jobb som laddas ned samtidigt",
  "settings.downloadsPane.jobs.description":
    "Hur många jobb som laddas ned samtidigt, i köordning. Bara jobb som använder anslutningar räknas: ett jobb som inte har tagit emot några data på några sekunder har fastnat och slutar räknas tills det gör det igen, så det finns alltid upp till så här många produktiva jobb. Oavsett antal startar nästa jobb också av sig självt när en servers anslutningar står lediga några sekunder eftersom de pågående jobben inte har något kvar att hämta från den, så ett långsamt eller fastnat jobb blockerar aldrig kön. Serverns anslutningsgränser gäller för alla jobb tillsammans, och jobbet längre fram i kön får anslutningar först.",
  "settings.downloadsPane.jobs.save": "Spara samtidiga jobb",
  "settings.downloadsPane.jobs": "Jobb som laddas ned samtidigt",
  "settings.downloadsPane.jobs.hint": "1 till 8; 1 är standard",
  "settings.downloadsPane.hopelessSaved": "Sparat",
  "settings.downloadsPane.hopeless.title": "Jobb som inte kan slutföras",
  "settings.downloadsPane.hopeless.description":
    "När fler artiklar saknas på varje server än vad jobbets återställningsdata kan reparera stoppas jobbet och misslyckas direkt i stället för att ladda ned resten. Filerna som hittills laddats ned behålls för ett nytt försök.",
  "settings.downloadsPane.hopeless":
    "Låt jobb som inte kan slutföras misslyckas",
  "settings.downloadsPane.hopeless.hint":
    "På som standard, som SABnzbds fail_hopeless_jobs. Upp till 5 saknade artiklar stoppar aldrig ett jobb.",
  "settings.downloadsPane.wholeError": "Ange ett heltal, 0 eller mer.",
  "settings.downloadsPane.retentionSaved": "Historikens lagringstid sparad",
  "settings.downloadsPane.retention.title": "Historikens lagringstid",
  "settings.downloadsPane.retention.description":
    "Gamla poster tas bort automatiskt från Historik. Nedladdade filer i mappen för klara raderas aldrig. 0 behåller allt.",
  "settings.downloadsPane.retention.save": "Spara historikens lagringstid",
  "settings.downloadsPane.keepDays": "Behåll poster i (dagar)",
  "settings.downloadsPane.keepDays.hint": "Äldre poster tas bort",
  "settings.downloadsPane.keepCount": "Behåll högst (poster)",
  "settings.downloadsPane.keepCount.hint": "De äldsta posterna tas bort först",
  "settings.downloadsPane.web.title": "Hämtning av webbfiler",
  "settings.downloadsPane.web.description":
    "Länkar som lagts till som webbfiler hämtas via HTTP eller HTTPS, i flera delar samtidigt när servern tillåter det. Bandbreddsgränsen ovan gäller även dem.",
  "settings.downloadsPane.web.save": "Spara inställningar för webbfiler",
  "settings.downloadsPane.web.saved": "Inställningar för webbfiler sparade",
  "settings.downloadsPane.web.conns": "Anslutningar per värd",
  "settings.downloadsPane.web.conns.hint":
    "Öppna samtidigt mot en värd, för alla jobb tillsammans.",
  "settings.downloadsPane.web.connsError": "Ange ett heltal från 1 till 16.",
  "settings.downloadsPane.sites.title": "Inloggningar för webbfilssajter",
  "settings.downloadsPane.sites.description":
    "Rubriker och en cookie som skickas till en sajt när en webbfil hämtas därifrån, till exempel en Authorization-rubrik. De går bara till den sajten. Här visas de maskerade; maskering är inte kryptering.",
  "settings.downloadsPane.sites.none": "Ingen sajt har någon inloggning.",
  "settings.downloadsPane.sites.summary":
    "Rubriker: {headers} · Cookie: {cookie, select, yes {inställd} other {ingen}}",
  "settings.downloadsPane.sites.remove": "Ta bort",
  "settings.downloadsPane.sites.removeAria": "Ta bort inloggningen för {host}",
  "settings.downloadsPane.sites.removed": "Inloggningen borttagen",
  "settings.downloadsPane.sites.saved": "Inloggningen sparad",
  "settings.downloadsPane.sites.host": "Sajt",
  "settings.downloadsPane.sites.host.hint":
    "Ett värdnamn som files.example.org, med porten om den inte är standard. Sparas en sajt igen ersätts dess inloggning.",
  "settings.downloadsPane.sites.hostError": "Ange sajtens värdnamn.",
  "settings.downloadsPane.sites.headers": "Rubriker",
  "settings.downloadsPane.sites.headers.hint": "En per rad, som Namn: värde",
  "settings.downloadsPane.sites.headerError":
    "Skriv varje rubrik som Namn: värde.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Till exempel session=abc123",
  "settings.downloadsPane.sites.save": "Spara inloggning",
  "settings.debridRules.title": "Dirigeringsregler",
  "settings.debridRules.description":
    "Reglerna avgör i ordning vart en nedladdning går. Den första regel som passar gäller; en nedladdning som ingen regel passar följer sin kategoris inställning.",
  "settings.debridRules.none":
    "Inga regler ännu. Varje nedladdning följer sin kategoris inställning.",
  "settings.debridRules.matchesAll": "Passar alla nedladdningar",
  "settings.debridRules.off": "av",
  "settings.debridRules.up": "Upp",
  "settings.debridRules.down": "Ned",
  "settings.debridRules.edit": "Redigera",
  "settings.debridRules.remove": "Ta bort",
  "settings.debridRules.upAria": "Flytta regeln {name} upp",
  "settings.debridRules.downAria": "Flytta regeln {name} ned",
  "settings.debridRules.editAria": "Redigera regeln {name}",
  "settings.debridRules.removeAria": "Ta bort regeln {name}",
  "settings.debridRules.add": "Lägg till en regel",
  "settings.debridRules.formAria": "Dirigeringsregel",
  "settings.debridRules.name": "Namn",
  "settings.debridRules.nameError": "Ge regeln ett namn.",
  "settings.debridRules.numberError": "Storlekar och väntetider är tal från 0.",
  "settings.debridRules.enabled": "Regeln är på",
  "settings.debridRules.categories": "Kategorier",
  "settings.debridRules.list.hint":
    "Avgränsade med kommatecken. Tomt passar allt.",
  "settings.debridRules.minSize": "Minsta storlek (GiB)",
  "settings.debridRules.maxSize": "Största storlek (GiB)",
  "settings.debridRules.size.hint":
    "Tomt eller 0 betyder ingen gräns. En nedladdning med okänd storlek passar inte en storleksgräns.",
  "settings.debridRules.indexers": "Indexerare eller flöden",
  "settings.debridRules.trackers": "Trackers",
  "settings.debridRules.trackers.hint":
    "Värdnamn avgränsade med kommatecken; en underdomän passar också.",
  "settings.debridRules.kinds": "Typ av nedladdning",
  "settings.debridRules.kind.torrent_file": ".torrent-fil",
  "settings.debridRules.kind.magnet": "Magnetlänk",
  "settings.debridRules.kind.hoster_link": "Länk till en filvärd",
  "settings.debridRules.send": "Skicka till",
  "settings.debridRules.send.follow": "Kategorins konto",
  "settings.debridRules.send.accounts": "Dessa debrid-konton",
  "settings.debridRules.send.direct": "Inget debrid-konto (direkt)",
  "settings.debridRules.account": "Konto {n}",
  "settings.debridRules.noAccount": "Inget",
  "settings.debridRules.onlyCached": "Bara om den finns i cachen",
  "settings.debridRules.onlyCached.hint":
    "Använd kontot bara för det tjänsten har i cachen; allt annat följer stegen nedan eller BitTorrent-klienten.",
  "settings.debridRules.routes": "Steg",
  "settings.debridRules.routes.follow": "Kategorins steg",
  "settings.debridRules.wait":
    "Längsta väntetid för ett objekt som inte finns i cachen (minuter)",
  "settings.debridRules.wait.hint":
    "Därefter går jobbet vidare till nästa steg, eller misslyckas om inget finns kvar. Med 0 gäller standardvärdet nedan.",
  "settings.debridRules.saveRule": "Spara regeln",
  "settings.debridRules.cancel": "Avbryt",
  "settings.debridRules.saved": "Dirigeringsregler sparade",
  "settings.debridRules.defaultWait": "Standard för längsta väntetid (minuter)",
  "settings.debridRules.defaultWait.hint":
    "För ett objekt som tjänsten själv måste hämta. Med 0 väntar jobbet så länge tjänsten behöver.",
  "settings.debridRules.saveWait": "Spara standardväntetiden",
  "settings.debridRules.testTitle": "Testa en exempelnedladdning",
  "settings.debridRules.sample.category": "Exempelkategori",
  "settings.debridRules.sample.size": "Exempelstorlek (GiB)",
  "settings.debridRules.sample.indexer": "Exempelindexerare",
  "settings.debridRules.sample.tracker": "Exempeltracker",
  "settings.debridRules.test": "Testa reglerna",
  "settings.debridRules.testBad": "Det gick inte att testa reglerna",
  "settings.debridRules.result.rule": "Regel {position}: {name}",
  "settings.debridRules.result.category":
    "Ingen regel passar: kategorins inställning gäller.",
  "settings.debridRules.result.none":
    "Ingen regel passar och inget debrid-konto gäller.",
  "settings.debridRules.result.accounts": "Konton: {list}",
  "settings.debridRules.result.wait": "väntar högst {minutes} min",
  "settings.debridRules.cache.any": "Alla",
  "settings.debridRules.cache.cached": "I cachen",
  "settings.debridRules.cache.not_cached": "Inte i cachen",
  "settings.debridRules.cache.unknown": "Går inte att avgöra",
  "settings.debridRules.route.debrid": "skickad till debrid-tjänsten",
  "settings.debridRules.route.torrent": "BitTorrent-klient",
  "settings.debridRules.route.refuse": "avvisad",
  "settings.debrid.title": "Debrid-konton",
  "settings.debrid.description":
    "En debrid-tjänst hämtar en torrent, magnetlänk eller värdlänk på sin sida och ger Gonzo HTTPS-länkar att ladda ner. Ingen inkommande port behövs och andra deltagare ser aldrig din adress. Det du laddar ner är ditt eget ansvar och omfattas av varje tjänsts villkor.",
  "settings.debrid.none": "Inga debrid-konton ännu.",
  "settings.debrid.name": "Namn",
  "settings.debrid.service": "Tjänst",
  "settings.debrid.token": "API-token",
  "settings.debrid.token.hint":
    "Kopiera den från tjänstens kontosida. Den lagras som en hemlighet: visas maskerad, hålls utanför loggar och diagnostik och ingår i en säkerhetskopia bara i dess förseglade post.",
  "settings.debrid.nameError": "Ange ett namn för kontot.",
  "settings.debrid.tokenError": "Ange API-token.",
  "settings.debrid.save": "Lägg till konto",
  "settings.debrid.saved": "Debrid-konto tillagt",
  "settings.debrid.removed": "Debrid-konto borttaget",
  "settings.debrid.remove": "Ta bort",
  "settings.debrid.removeAria": "Ta bort debrid-kontot {name}",
  "settings.debrid.test": "Testa",
  "settings.debrid.testAria": "Testa debrid-kontot {name}",
  "settings.debrid.testToken": "Testa token",
  "settings.debrid.testOk": "{service} godtog token",
  "settings.debrid.testBody": "Konto {user}. {plan}",
  "settings.debrid.testPremium": "Premium till {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Ingen aktiv premiumprenumeration.",
  "settings.debrid.testBad": "Token godtogs inte",
  "settings.clientKeysBox.owner": "Tillhör",
  "settings.clientKeysBox.owner.none": "Ingen: en global nyckel",
  "settings.clientKeysBox.owner.hint":
    "Jobben den här nyckeln lägger till är deras, och den ser bara deras jobb.",
  "settings.clientKeysBox.owner.noneHint":
    "En global nyckel ser alla jobb och lägger till systemets jobb.",
  "settings.clientKeysBox.ownedBy": "Tillhör {name}",
  "settings.torrentNet.title": "Torrentnätverk",
  "settings.torrentNet.description":
    "Varifrån torrenttrafiken går ut. Peers och trackers ser adressen den kommer från. Bind den till ett VPN-gränssnitt eller en SOCKS5-proxy för att hålla din egen adress utanför svärmen; om den vägen går ner stannar torrenter direkt (kill switch).",
  "settings.torrentNet.mode": "Väg",
  "settings.torrentNet.mode.direct": "Standardrutt (adressen synlig)",
  "settings.torrentNet.mode.interface": "Nätverksgränssnitt (VPN)",
  "settings.torrentNet.mode.socks5": "SOCKS5-proxy",
  "settings.torrentNet.directWarning":
    "Torrenttrafiken använder den här maskinens standardrutt och visar dess adress för varje peer och tracker. Välj ett gränssnitt eller en proxy, eller kör Gonzo bakom en VPN-container.",
  "settings.torrentNet.interface": "Gränssnitt",
  "settings.torrentNet.interface.choose": "Välj ett gränssnitt",
  "settings.torrentNet.interface.up": "uppe",
  "settings.torrentNet.interface.down": "nere",
  "settings.torrentNet.interface.saved": "{name} (finns inte här)",
  "settings.torrentNet.interface.hint":
    "Sockets, peeranslutningar, DHT och trackers binds till det här gränssnittets adress. Går det ner eller tappar sin adress stannar torrenter.",
  "settings.torrentNet.proxy": "SOCKS5-adress",
  "settings.torrentNet.proxy.hint":
    "Peers och HTTP-trackers går via proxyn. DHT, uTP och UDP-trackers är av och inget lyssnar efter inkommande anslutningar i det här läget. Lösenordet lagras som en hemlighet och visas maskerat.",
  "settings.torrentNet.status.direct":
    "Torrenttrafiken använder standardrutten (adressen synlig).",
  "settings.torrentNet.status.up": "Bunden till {route}.",
  "settings.torrentNet.status.down":
    "Kill switch aktiv: torrenter är pausade. {reason}. De fortsätter av sig själva när vägen är tillbaka.",
  "settings.torrentNet.port": "Lyssningsport",
  "settings.torrentNet.port.hint":
    "TCP och UDP, 1024 till 65535. Vidarebefordra den själv i routern eller VPN:en, eller slå på automatisk mappning nedan.",
  "settings.torrentNet.port.provisioned":
    "Satt av GONZO_TORRENT_PORT i containern. Publicera den här porten på båda sidor av mappningen, TCP och UDP (till exempel 51413:51413 och 51413:51413/udp); ändra den där.",
  "settings.torrentNet.portMapping": "Mappa porten med UPnP och NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Av som standard. Bara för standardrutten; med gränssnitt eller proxy har det ingen effekt.",
  "settings.torrentNet.checkPort": "Kontrollera porten",
  "settings.torrentNet.check.listening":
    "Port {port} är öppen på den här maskinen: torrentklienten lyssnar på den.",
  "settings.torrentNet.check.free":
    "Port {port} är ledig och kan användas. Klienten startar med den första torrenten.",
  "settings.torrentNet.check.in_use":
    "Port {port} används av ett annat program.",
  "settings.torrentNet.check.no_listener":
    "I SOCKS5-läge lyssnar inget, så det finns ingen port att kontrollera.",
  "settings.torrentNet.check.path_down":
    "Nätverksvägen är nere, så inget är bundet.",
  "settings.torrentNet.check.cannot_bind": "Port {port} kan inte bindas här.",
  "settings.torrentNet.check.external":
    "Den här kontrollen anropar ingen extern tjänst och kan därför inte säga om porten är öppen från internet. Använd testet från internet för det.",
  "settings.torrentNet.check.inbound":
    "{count} inkommande peeranslutningar har setts.",
  "settings.torrentNet.external": "Testa från internet",
  "settings.torrentNet.external.hint":
    "Ber en extern tjänst att ansluta till din port. Inget skickas förrän du trycker på knappen.",
  "settings.torrentNet.external.socks5":
    "Inte tillgängligt i SOCKS5-läge: inget lyssnar.",
  "settings.torrentNet.external.service": "Tjänst för porttestet",
  "settings.torrentNet.external.service.hint":
    "Adress till en extern tjänst som ansluter till din port. {placeholder} står för porten. Tomt använder standardvärdet.",
  "settings.torrentNet.external.confirm.title": "Testa porten från internet?",
  "settings.torrentNet.external.confirm.body":
    "För att testa porten ber Gonzo {host}, en extern tjänst, att ansluta till din publika adress på port {port}. {host} får veta din publika adress och den porten. Begäran lämnar datorn samma väg som torrenttrafiken. Inget skickas före din bekräftelse, och du får frågan igen om tjänsten ändras.",
  "settings.torrentNet.external.confirm.ok": "Testa med {host}",
  "settings.torrentNet.external.open":
    "Port {port} är öppen från internet. Testad adress: {address}.",
  "settings.torrentNet.external.closed":
    "Port {port} är stängd från internet. Testad adress: {address}. Kontrollera portvidarebefordran i routern eller VPN:et.",
  "settings.torrentNet.external.notTested": "Kunde inte testas: {reason}",
  "settings.torrentNet.external.reason.socks5": "i SOCKS5-läge lyssnar inget.",
  "settings.torrentNet.external.reason.path_down":
    "nätverksvägen är nere ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "ingen torrent körs, så inget håller porten. Starta en torrent och testa igen.",
  "settings.torrentNet.external.reason.bad_url":
    "tjänstens adress går inte att använda.",
  "settings.torrentNet.external.reason.unreached": "{host} gick inte att nå.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} gav ett svar som Gonzo inte förstår.",
  "settings.torrentNet.save": "Spara torrentnätverket",
  "settings.torrentNet.saved": "Torrentnätverket sparades",
  "settings.categoriesCard.seedRatio": "Kvotgräns för seedning",
  "settings.categoriesCard.seedRatio.hint":
    "Färdiga torrents i den här kategorin slutar seedas vid den här kvoten (uppladdat / storlek) och deras seedkopia tas bort. 0 är ingen gräns; tomt följer inställningen under Nedladdningar.",
  "settings.categoriesCard.seedRatio.error":
    "Ange en kvot från 0 till 1000 eller lämna tomt",
  "settings.categoriesCard.seedMinutes": "Tidsgräns för seedning (minuter)",
  "settings.categoriesCard.seedMinutes.hint":
    "Färdiga torrents i den här kategorin slutar seedas så här lång tid efter publiceringen. 0 är ingen gräns; tomt följer inställningen under Nedladdningar.",
  "settings.categoriesCard.seedMinutes.error":
    "Ange hela minuter eller lämna tomt",
  "settings.categoriesCard.seedFollow": "Inställningen under Nedladdningar",
  "settings.downloadsPane.seeding.title": "Seedning av torrents",
  "settings.downloadsPane.seeding.description":
    "En färdig torrent publiceras som vilken nedladdning som helst och fortsätter ladda upp från sina egna filer tills en gräns nås; då tas filerna bort. Den publicerade kopian rörs aldrig. En kategori kan ha egna gränser.",
  "settings.downloadsPane.seeding.enabled": "Fortsätt seeda färdiga torrents",
  "settings.downloadsPane.seeding.enabled.hint":
    "Av: en färdig torrent publiceras och stoppas.",
  "settings.downloadsPane.seeding.ratio": "Kvotgräns",
  "settings.downloadsPane.seeding.ratio.hint":
    "Stoppa vid den här kvoten (uppladdat / storlek). 0 är ingen gräns.",
  "settings.downloadsPane.seeding.minutes": "Tidsgräns för seedning (minuter)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Stoppa så här lång tid efter publiceringen. 0 är ingen gräns.",
  "settings.downloadsPane.seeding.save": "Spara seedningsinställningar",
  "settings.downloadsPane.seeding.saved": "Seedningsinställningarna sparades",
  "settings.downloadsPane.seeding.ratioError": "Ange en kvot från 0 till 1000",
  "settings.downloadsPane.seeding.minutesError": "Ange hela minuter",
  "settings.debrid.state.ok": "Fungerar",
  "settings.debrid.state.unknown": "Inte kontrollerad ännu",
  "settings.debrid.state.refused": "Token nekad",
  "settings.debrid.state.expired": "Ingen premium",
  "settings.debrid.state.down": "Tjänsten fungerar inte",
  "settings.debrid.state.rateLimited": "Hastighetsbegränsad",
  "settings.debrid.state.full": "Alla platser används",
  "settings.debrid.premiumUntil":
    "Premium till {date}: {days, plural, one {# dag} other {# dagar}} kvar.",
  "settings.debrid.premiumEnded": "Premium upphörde {date}.",
  "settings.debrid.premiumNone": "Ingen aktiv premium.",
  "settings.debrid.premiumSoon": "Premium upphör snart",
  "settings.debrid.slotsUsed": "{used} av {slots} platser används",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# jobb körs} other {# jobb körs}} på det här kontot",
  "settings.debrid.backoff": "Gonzo provar det här kontot igen kl. {time}.",
  "settings.debrid.errors": "Senaste fel",
  "settings.debrid.slots": "Platser",
  "settings.debrid.slots.hint":
    "Hur många jobb som får köras samtidigt på det här kontot; 0 anger ingen gräns från Gonzo. Ett fullt konto hoppas över när en kategori med flera konton väljer ett.",
  "settings.debrid.slotsAria": "Platser för debrid-kontot {name}",
  "settings.debrid.slotsError": "Ange ett heltal från 0 till 1000.",
  "settings.categoriesCard.debrid.fallback": "Reservkonto {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Ett jobb går till det första konto som fungerar och har en ledig plats. Om ett konto misslyckas innan nedladdningen börjar går jobbet vidare till nästa.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Ta bort det här reservkontot",
  "settings.categoriesCard.debrid.fallback.add": "Lägg till ett reservkonto",
  "settings.categoriesCard.debrid.fallback.pick": "Välj ett konto",
  "settings.debrid.premiumUnknown": "Tjänsten anger inte när premiumen upphör.",
  "settings.panes.protocols": "Protokoll",
  "settings.panes.arr": "Sonarr och Radarr",
  "settings.panes.notify": "Aviseringar och webhooks",
} satisfies Record<keyof typeof settingsA, string>;
