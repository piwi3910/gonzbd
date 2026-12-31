import type { settingsA } from "../en/settingsA.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csSettingsA = {
  "settings.general.title": "Obecné",
  "settings.general.description":
    "Jak se tato instalace jmenuje a jak určuje čas",
  "settings.general.what": "obecné nastavení",
  "settings.general.save": "Uložit obecné nastavení",
  "settings.general.saved": "Obecné nastavení uloženo",
  "settings.general.baseUrlRestart":
    "Základní URL se použije po restartu Gonzo",
  "settings.general.restartTitle":
    "Restartujte Gonzo, aby se použila základní URL",
  "settings.general.restartBody":
    "Gonzo nyní běží pod {running}; uložená základní URL je {saved}.",
  "settings.general.instanceName": "Název instance",
  "settings.general.instanceName.hint": "Zobrazuje se v názvu karty prohlížeče",
  "settings.general.timeZone": "Časové pásmo",
  "settings.general.timeZone.hint":
    "Časové pásmo plánovače: používají ho i pravidla plánu, dovolené a noční záloha. Použije se okamžitě",
  "settings.general.timeZone.now": "Aktuální čas v časovém pásmu",
  "settings.general.useHost": "Použít časové pásmo hostitele kontejneru",
  "settings.general.useHost.hint":
    "Řídit se pásmem hostitele nebo kontejneru (proměnná TZ, jinak /etc/localtime) místo ručního výběru. Nyní je to {zone}",
  "settings.general.startPaused": "Spouštět nová stahování pozastavená",
  "settings.general.startPaused.hint":
    "Stahování přidaná z webové aplikace, rozšíření prohlížeče nebo nativního API čekají ve frontě, dokud je neobnovíte, pokud požadavek neurčí jinak. Stahování přidaná přes API kompatibilní se SABnzbd a qBittorrent, kanály RSS a sledovaná složka se stále spouštějí okamžitě",
  "settings.general.allowUnsignedPlugins": "Povolit nepodepsané pluginy",
  "settings.general.allowUnsignedPlugins.hint":
    "Vypnuto: plugin lze nainstalovat nebo aktualizovat jen z balíčku podepsaného důvěryhodným klíčem. Již nainstalované pluginy dál běží",
  "settings.general.baseUrl": "Základní URL",
  "settings.general.baseUrl.provisioned":
    "Nastaveno pomocí GONZO_BASE_URL nebo konfiguračního souboru; měňte ji tam",
  "settings.general.baseUrl.hint":
    "Cesta, pod kterou Gonzo běží, například /gonzo. Prázdná hodnota znamená kořen. Použije se po restartu",
  "settings.general.speedUnits": "Jednotky rychlosti",
  "settings.general.speedUnits.hint":
    "Každá rychlost se zobrazuje i zadává v bajtech (KiB/s, MiB/s, GiB/s) nebo v bitech (Kbit/s, Mbit/s, Gbit/s), podle toho, v čem se prodává vaše linka. 1 Mbit/s je 1 000 000 bitů za sekundu. Vaše vlastní volba, uloží se ihned po výběru",
  "settings.general.speedUnits.bytes": "Bajty (MiB/s)",
  "settings.general.speedUnits.bits": "Bity (Mbit/s)",
  "settings.general.speedUnits.saved": "Jednotky rychlosti uloženy",
  "settings.general.language": "Jazyk",
  "settings.general.language.hint":
    "Jazyk rozhraní. Automaticky se řídí prohlížečem. Vaše vlastní volba, uloží se ihned po výběru. Zprávy, které píše server, například podrobný důvod selhání úlohy, zůstávají v angličtině",
  "settings.general.language.auto": "Automaticky (prohlížeč)",
  "settings.general.language.saved": "Jazyk uložen",
  "settings.panes.general": "Obecné",
  "settings.panes.downloads": "Stahování",
  "settings.panes.storage": "Úložiště a kategorie",
  "settings.panes.pp": "Následné zpracování",
  "settings.panes.integrations": "Přístup k API",
  "settings.panes.notifications": "Oznámení",
  "settings.panes.webhooks": "Integrace třetích stran",
  "settings.panes.app": "Aplikace pro telefon a počítač",
  "settings.panes.metrics": "Metriky",
  "settings.panes.watch": "Sledovaná složka",
  "settings.panes.rss": "Kanály RSS",
  "settings.panes.users": "Uživatelé",
  "settings.panes.network": "Síť a proxy",
  "settings.panes.backup": "Záloha a import",
  "settings.panes.appearance": "Vzhled",
  "settings.panes.about": "O aplikaci a aktualizace",
  "settings.panes.settings": "Nastavení",
  "settings.panes.group.core": "Základ",
  "settings.panes.group.connect": "Připojení",
  "settings.panes.group.security": "Zabezpečení",
  "settings.panes.group.system": "Systém",
  "settings.common.loadingWhat": "Načítání: {what}",
  "settings.common.couldNotLoad": "Nepodařilo se načíst: {what}",
  "settings.common.notAvailableYet": "{title} zatím není k dispozici",
  "settings.aboutPane.checkOff": "Kontrola je vypnutá",
  "settings.aboutPane.notChecked": "Zatím nezkontrolováno",
  "settings.aboutPane.firstCheck": "První kontrola proběhne brzy",
  "settings.aboutPane.available": "K dispozici je verze {latest}",
  "settings.aboutPane.upToDate": "Máte aktuální verzi ({version})",
  "settings.aboutPane.noInfo": "Zatím nejsou informace o vydání",
  "settings.aboutPane.releaseNotes": "Poznámky k vydání",
  "settings.aboutPane.lastChecked": "Naposledy zkontrolováno {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Naposledy zkontrolováno {when}; server s vydáními není dostupný",
  "settings.aboutPane.what": "podrobnosti o verzi",
  "settings.aboutPane.checkOn": "Kontrola aktualizací zapnuta",
  "settings.aboutPane.checkTurnedOff": "Kontrola aktualizací vypnuta",
  "settings.aboutPane.alertTitle": "K dispozici je Gonzo {latest}",
  "settings.aboutPane.alertBody": "Používáte verzi {version}.",
  "settings.aboutPane.backUpNow": "Zálohovat nyní",
  "settings.aboutPane.backUpPassphrase": "Zálohovat s heslem",
  "settings.aboutPane.installsNothing":
    "Gonzo si nic samo neinstaluje. Nejdřív zálohujte a pak nový obraz nasaďte sami.",
  "settings.aboutPane.version.title": "Verze",
  "settings.aboutPane.version.description": "Právě spuštěné sestavení",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Datum sestavení",
  "settings.aboutPane.goVersion": "Verze Go",
  "settings.aboutPane.platform": "Platforma",
  "settings.aboutPane.data.title": "Zdroje dat",
  "settings.aboutPane.data.description":
    "Data dodávaná s Gonzem a uvedení autora, které vyžaduje jejich licence.",
  "settings.aboutPane.geoCredit": "Geolokace IP od {source}",
  "settings.aboutPane.geo": "IP na zemi",
  "settings.aboutPane.geo.hint":
    "Zařadí torrentové peery do země bez dotazu na externí službu. Licence CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Databáze z {month}",
  "settings.aboutPane.geoMissing": "V tomto sestavení není",
  "settings.aboutPane.updates.title": "Aktualizace",
  "settings.aboutPane.updates.description": "Zjistěte, kdy vyjde nové vydání",
  "settings.aboutPane.check": "Kontrolovat nová vydání",
  "settings.aboutPane.check.hint":
    "Ve výchozím stavu vypnuto. Je-li zapnuto, Gonzo se jednou denně dotáže vydání projektu na GitHubu, případně přes odchozí proxy. Požadavek obsahuje jen gonzo/<version>; nic o vás ani o této instalaci. Chcete-li být upozorněni, zapněte událost Aktualizace k dispozici v části Oznámení",
  "settings.aboutPane.latest": "Nejnovější vydání",
  "settings.appearancePane.theme.system": "Systém",
  "settings.appearancePane.theme.light": "Světlé",
  "settings.appearancePane.theme.dark": "Tmavé",
  "settings.appearancePane.density.comfortable": "Pohodlná",
  "settings.appearancePane.density.compact": "Kompaktní",
  "settings.appearancePane.saved": "Vzhled uložen",
  "settings.appearancePane.title": "Vzhled",
  "settings.appearancePane.description":
    "Jak Gonzo vypadá pro vás. Každý uživatel má svůj",
  "settings.appearancePane.save": "Uložit vzhled",
  "settings.appearancePane.footerNote": "Uloženo s vaším účtem",
  "settings.appearancePane.theme": "Motiv",
  "settings.appearancePane.theme.hint":
    "Systém se řídí nastavením světlého nebo tmavého režimu tohoto zařízení",
  "settings.appearancePane.density": "Hustota",
  "settings.appearancePane.density.hint":
    "Kompaktní zobrazí na obrazovce více řádků",
  "settings.appearancePane.showResources": "Zobrazit CPU a paměť v horní liště",
  "settings.appearancePane.showResources.hint":
    "Vedle rychlosti stahování, na širokých obrazovkách; otevře Diagnostiku",
  "settings.appearancePane.showTorrentFiles":
    "Vybírat soubory při přidání torrentu",
  "settings.appearancePane.showTorrentFiles.hint":
    "Dialog Přidat stahování zobrazí soubory torrentu, nebo odkazu magnet, jakmile dorazí jeho metadata. Když je vypnuto, přidají se všechny soubory kromě těch, které vynechají pravidla nechtěných přípon, stejně jako při přidání přes API.",
  "settings.appSection.qrTooLong": "Adresa je pro QR kód příliš dlouhá.",
  "settings.appSection.loadFailed": "Nastavení push se nepodařilo načíst",
  "settings.appSection.pushOn": "Push je pro toto zařízení zapnutý",
  "settings.appSection.pushOnBody": "{device} bude dostávat oznámení.",
  "settings.appSection.pushOff": "Push je pro toto zařízení vypnutý",
  "settings.appSection.turnOnFailed": "Push se nepodařilo zapnout",
  "settings.appSection.turnOffFailed": "Push se nepodařilo vypnout",
  "settings.appSection.testSent":
    "Test odeslán na {count, plural, one {# zařízení} few {# zařízení} many {# zařízení} other {# zařízení}}",
  "settings.appSection.testPartial":
    "Test dorazil na {sent} z {total} zařízení",
  "settings.appSection.testPartialBody":
    "Zařízení, které zůstane nedostupné, se odebere, jakmile jeho push služba oznámí, že platnost vypršela.",
  "settings.appSection.testFailed": "Testovací push selhal",
  "settings.appSection.removed": "{device} odebráno",
  "settings.appSection.removeFailed": "{device} se nepodařilo odebrat",
  "settings.appSection.quietSaved": "Tiché hodiny uloženy",
  "settings.appSection.quietOff": "Tiché hodiny vypnuty",
  "settings.appSection.noDevice":
    "Není přihlášeno žádné zařízení. Zapněte push, abyste zde dostávali oznámení.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# přihlášené zařízení} few {# přihlášená zařízení} many {# přihlášeného zařízení} other {# přihlášených zařízení}} · {names}",
  "settings.appSection.title": "Aplikace pro telefon a počítač",
  "settings.appSection.description":
    "Nainstalujte Gonzo z prohlížeče, bez obchodu s aplikacemi",
  "settings.appSection.install": "Nainstalovat jako aplikaci",
  "settings.appSection.install.hint":
    "Otevřete tuto stránku v telefonu a zvolte Přidat na plochu",
  "settings.appSection.showQr": "Zobrazit QR kód",
  "settings.appSection.push": "Push oznámení",
  "settings.appSection.sendTest": "Odeslat test",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Tiché hodiny",
  "settings.appSection.quiet.hint": "V této době žádný push, kromě selhání",
  "settings.appSection.thisDevice": "{device} (toto zařízení)",
  "settings.appSection.lastPush": "poslední push {time}",
  "settings.appSection.lastPushFailed": "poslední push selhal: {error}",
  "settings.appSection.noAnswer": "bez odpovědi",
  "settings.appSection.noPushYet": "zatím nebyl odeslán žádný push",
  "settings.appSection.removeDevice": "Odebrat {device}",
  "settings.appSection.qr.description":
    "Naskenujte kamerou telefonu a zvolte Přidat na plochu.",
  "settings.appSection.qr.aria": "QR kód pro {address}",
  "settings.appSection.notHttps":
    "Tato adresa nepoužívá HTTPS, takže ji telefon nainstaluje jen jako záložku a nemůže přijímat push. Pro plnou aplikaci otevřete Gonzo přes HTTPS.",
  "settings.backupKeyCard.copied": "Klíč zálohy zkopírován",
  "settings.backupKeyCard.couldNotCopy": "Kopírování se nezdařilo",
  "settings.backupKeyCard.couldNotShow": "Klíč zálohy se nepodařilo zobrazit",
  "settings.backupKeyCard.copyByHand": "Vyberte klíč a zkopírujte ho ručně.",
  "settings.backupKeyCard.title": "Klíč zálohy",
  "settings.backupKeyCard.keyId": "ID klíče {id}",
  "settings.backupKeyCard.download": "Stáhnout",
  "settings.backupKeyCard.keepCopy": "Uschovejte kopii jinde",
  "settings.backupKeyCard.keepCopy.body":
    "Uložte tento klíč mimo tento server, například ve správci hesel. Zálohy jím zapečetěné nelze bez něj obnovit na jiném počítači ani po ztrátě složky stavu.",
  "settings.backupKeyCard.sub":
    "Každá záloha obsahuje tajné údaje zašifrované klíčem zálohy této instance",
  "settings.backupKeyCard.showButton": "Zobrazit klíč zálohy",
  "settings.backupKeyCard.keyIdNote": "ID klíče",
  "settings.backupKeyCard.note":
    "Uschovejte kopii klíče jinde než na tomto serveru. Bez něj nelze tajné údaje v záloze obnovit na jiném počítači ani po ztrátě složky stavu. Záloha zapečetěná přístupovou frází místo toho vyžaduje tuto frázi.",
  "settings.backup.kind.manual": "Ruční",
  "settings.backup.kind.nightly": "Noční",
  "settings.backup.kind.before_upgrade": "Před aktualizací",
  "settings.backup.kind.before_import": "Před importem",
  "settings.backup.kind.before_restore": "Před obnovením",
  "settings.backup.today": "Dnes {time}",
  "settings.backup.yesterday": "Včera {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} a dalších {count}",
  "settings.backup.cmp.counts": "{backup} v záloze · {now} nyní",
  "settings.backup.cmp.wouldBeRemoved": "Odebráno by bylo: {names}",
  "settings.backup.cmp.wouldComeBack": "Vrátilo by se: {names}",
  "settings.backup.cmp.keysChanged":
    "{backup} v záloze · {now} nyní: změnilo by se {changed}",
  "settings.backup.cmp.catsChanged":
    "{backup} v záloze · {now} nyní, změněno {changed}",
  "settings.backup.cmp.history": "{backup} řádků v záloze · {now} nyní",
  "settings.backup.cmp.servers": "Servery",
  "settings.backup.cmp.categories": "Kategorie",
  "settings.backup.cmp.apiKeys": "Klíče API",
  "settings.backup.cmp.historyLabel": "Historie",
  "settings.backupPane.step.check": "Kontrola souboru",
  "settings.backupPane.step.compare": "Porovnání",
  "settings.backupPane.step.restore": "Obnovení",
  "settings.backupPane.step.recheck": "Kontrola fronty",
  "settings.backupPane.passphrase.tooShort": "Použijte alespoň {min} znaků.",
  "settings.backupPane.passphrase.mismatch":
    "Obě přístupové fráze se neshodují.",
  "settings.backupPane.passphrase.title": "Zapečetit přístupovou frází",
  "settings.backupPane.passphrase.confirm": "Zálohovat s přístupovou frází",
  "settings.backupPane.passphrase.note":
    "Hesla serverů a klíče API v této záloze jsou zašifrovány klíčem vytvořeným z této přístupové fráze místo klíče zálohy této instance, takže zálohu lze obnovit na jiném počítači. Gonzo ji neukládá: bez ní tyto tajné údaje nelze obnovit. Vše ostatní v záloze šifrováno není.",
  "settings.backupPane.passphrase": "Přístupová fráze",
  "settings.backupPane.passphrase.repeat": "Zopakujte přístupovou frázi",
  "settings.backupPane.made": "Záloha vytvořena",
  "settings.backupPane.madeSealed":
    "{name} (tajné údaje zapečetěny vaší přístupovou frází)",
  "settings.backupPane.failed": "Zálohování selhalo",
  "settings.backupPane.couldNotDownload": "Stažení se nezdařilo",
  "settings.backupPane.deleted": "Záloha smazána",
  "settings.backupPane.couldNotDelete": "Smazání se nezdařilo",
  "settings.backupPane.restored": "Záloha obnovena",
  "settings.backupPane.title": "Zálohy",
  "settings.backupPane.sub":
    "Nastavení, servery, klíče, kategorie, plány a historie, s tajnými údaji zašifrovanými klíčem zálohy této instance. Nikdy ne samotná stažená data.",
  "settings.backupPane.sealInstead": "Místo toho zapečetit přístupovou frází",
  "settings.backupPane.backUpNow": "Zálohovat nyní",
  "settings.backupPane.what": "zálohy",
  "settings.backupPane.empty":
    "Zatím žádné zálohy. První vytvoříte tlačítkem Zálohovat nyní.",
  "settings.backupPane.newestFirst": "Zálohy, nejnovější první",
  "settings.backupPane.col.file": "Soubor",
  "settings.backupPane.col.made": "Vytvořeno",
  "settings.backupPane.col.size": "Velikost",
  "settings.backupPane.col.kind": "Druh",
  "settings.backupPane.col.actions": "Akce",
  "settings.backupPane.downloadFile": "Stáhnout {name}",
  "settings.backupPane.restoreFile": "Obnovit {name}",
  "settings.backupPane.deleteFile": "Smazat {name}",
  "settings.backupPane.restoreTitle": "Obnovit {name}?",
  "settings.backupPane.restoreMeta": "Vytvořeno {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Obnovit",
  "settings.backupPane.checking": "Kontrola souboru…",
  "settings.backupPane.cannotRestore": "Tuto zálohu nelze obnovit",
  "settings.backupPane.pauseTitle": "Při obnovení se stahování pozastaví",
  "settings.backupPane.pauseBody":
    "Přibližně {seconds} s. Úlohy, které jsou nyní ve frontě, se zachovají a poté znovu zkontrolují; soubory na disku se nemění. Nejprve se vytvoří záloha aktuálního stavu.",
  "settings.backupPane.plainTitle": "Tato záloha obsahuje tajné údaje",
  "settings.backupPane.plainBody":
    "Hesla serverů a klíče API jsou v souboru jako prostý text, nešifrovaně. Vytvořila ji starší verze Gonzo. Obnovení nahradí ty, které se právě používají.",
  "settings.backupPane.secretsBackTitle": "Tajné údaje se obnoví také",
  "settings.backupPane.secretsBackBody":
    "Jsou zašifrovány klíčem zálohy této instance, takže hesla serverů a klíče API se obnoví bez dotazu.",
  "settings.backupPane.keyForSecrets": "Klíč zálohy pro tajné údaje",
  "settings.backupPane.keyForSecrets.placeholder":
    "Vložte klíč zálohy, nebo nechte prázdné a obnovte vše kromě tajných údajů",
  "settings.backupPane.passForSecrets": "Přístupová fráze pro tajné údaje",
  "settings.backupPane.passForSecrets.placeholder":
    "Nechte prázdné a obnovte vše kromě tajných údajů",
  "settings.backupPane.restoring":
    "Obnovování. Stahování je pozastaveno, dokud neskončí.",
  "settings.backupPane.doneTitle": "Obnoveno",
  "settings.backupPane.doneBody":
    "Záloha předchozího stavu je {previous}. {count, plural, one {Byla znovu zkontrolována # úloha ve frontě} few {Byly znovu zkontrolovány # úlohy ve frontě} many {Bylo znovu zkontrolováno # úlohy ve frontě} other {Bylo znovu zkontrolováno # úloh ve frontě}}{pause, select, paused {; stahování zůstává pozastavené, jak bylo.} resumed {; stahování pokračuje.} other {.}}{secrets, select, restored { Hesla serverů a klíče API byly obnoveny ze zálohy.} kept { Hesla serverů a klíče API, která se používala dříve, byla zachována.} other {}}",
  "settings.backupPane.keptWord": "zachována",
  "settings.backupPane.deleteTitle": "Smazat {name}?",
  "settings.backupPane.deleteButton": "Smazat zálohu",
  "settings.backupPane.deleteBody":
    "Archiv se z tohoto serveru odstraní. Stažené soubory to neovlivní.",
  "settings.backupPane.auto.what": "nastavení automatické zálohy",
  "settings.backupPane.auto.timeError":
    "Použijte 24hodinový formát HH:MM, například 12:00.",
  "settings.backupPane.auto.daysError": "Zadejte celý počet dnů, 1 nebo více.",
  "settings.backupPane.auto.folderError":
    "Použijte absolutní cestu, která začíná znakem /.",
  "settings.backupPane.auto.saved": "Automatické zálohy uloženy",
  "settings.backupPane.auto.title": "Automatické zálohy",
  "settings.backupPane.auto.saveAria": "Uložit automatické zálohy",
  "settings.backupPane.auto.nightly": "Každou noc v",
  "settings.backupPane.auto.nightly.hint":
    "Nechte prázdné, pokud nechcete noční zálohu. Vytváří se také před každým importem a obnovením",
  "settings.backupPane.auto.timeAria": "Čas zálohy",
  "settings.backupPane.auto.keep": "Uchovávat",
  "settings.backupPane.auto.keep.hint":
    "Počet dnů, po které se noční záloha uchovává; ruční zálohy zůstanou, dokud je nesmažete",
  "settings.backupPane.auto.daysAria": "Počet dnů uchování",
  "settings.backupPane.auto.folder": "Složka",
  "settings.backupPane.auto.folder.hint":
    "Na svazku stavu, pokud nezvolíte jinou",
  "settings.backupPane.auto.folderAria": "Složka záloh",
  "settings.backupPane.import.none": "Zatím žádný import.",
  "settings.backupPane.import.rolledBack": "vráceno zpět",
  "settings.backupPane.import.rollbackKept": "kopie pro vrácení uchována",
  "settings.backupPane.import.noRollback": "už nelze vrátit zpět",
  "settings.backupPane.import.last":
    "Poslední import {when} · servery: {servers}, klíče: {keys}, kategorie: {categories} · {state}",
  "settings.backupPane.import.loadFailed":
    "Poslední import se nepodařilo načíst.",
  "settings.backupPane.import.title": "Import ze SABnzbd",
  "settings.backupPane.import.sub":
    "Servery, klíče, kategorie a cesty; nikdy ne fronta ani historie",
  "settings.backupPane.import.open": "Otevřít import",
  "settings.categoriesCard.noCap": "Bez omezení",
  "settings.categoriesCard.custom": "Vlastní…",
  "settings.categoriesCard.aliases.tooMany":
    "Kategorie může mít nejvýše 50 aliasů.",
  "settings.categoriesCard.aliases.tooLong":
    "„{alias}…“ je delší než 100 znaků.",
  "settings.categoriesCard.aliases.twice": "„{alias}“ je uveden dvakrát.",
  "settings.categoriesCard.couldNotReorder": "Pořadí se nepodařilo změnit",
  "settings.categoriesCard.nameRequired":
    "Zadejte název kategorie, například tv nebo filmy.",
  "settings.categoriesCard.nameExists":
    "Kategorie s tímto názvem už existuje. Upravte ji v seznamu.",
  "settings.categoriesCard.capError":
    "Zadejte rychlost v {unit}, například {example}.",
  "settings.categoriesCard.saved": "Kategorie {name} uložena",
  "settings.categoriesCard.deleted": "Kategorie {name} smazána",
  "settings.categoriesCard.moved":
    "{count, plural, one {# úloha přesunuta} few {# úlohy přesunuty} many {# úlohy přesunuto} other {# úloh přesunuto}} do kategorie {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# úloha přesunuta} few {# úlohy přesunuty} many {# úlohy přesunuto} other {# úloh přesunuto}} do výchozí kategorie.",
  "settings.categoriesCard.couldNotDelete": "{name} se nepodařilo smazat",
  "settings.categoriesCard.what": "kategorie",
  "settings.categoriesCard.title": "Kategorie",
  "settings.categoriesCard.sub":
    "Pořadí určuje přednost, když úloze odpovídá více kategorií; přetažením změníte pořadí. Aplikace používající API vybírají kategorii podle názvu.",
  "settings.categoriesCard.add": "Přidat kategorii",
  "settings.categoriesCard.byPrecedence": "Kategorie podle pořadí přednosti",
  "settings.categoriesCard.col.order": "Pořadí",
  "settings.categoriesCard.col.category": "Kategorie",
  "settings.categoriesCard.col.folder": "Složka",
  "settings.categoriesCard.col.priority": "Priorita",
  "settings.categoriesCard.col.pp": "Následné zpracování",
  "settings.categoriesCard.col.cap": "Limit rychlosti",
  "settings.categoriesCard.col.unpack": "Rozbalení",
  "settings.categoriesCard.col.actions": "Akce",
  "settings.categoriesCard.defaultChip": "* výchozí",
  "settings.categoriesCard.completeFolder": "(složka dokončených)",
  "settings.categoriesCard.directUnpack": "Přímé rozbalení",
  "settings.categoriesCard.editCategory": "Upravit kategorii {name}",
  "settings.categoriesCard.deleteCategory": "Smazat kategorii {name}",
  "settings.categoriesCard.newCategory": "Nová kategorie",
  "settings.categoriesCard.editTitle": "Upravit kategorii · {name}",
  "settings.categoriesCard.defaultWord": "výchozí",
  "settings.categoriesCard.editor.description":
    "Platí pro nové úlohy; běžící úlohy si ponechají své nastavení",
  "settings.categoriesCard.moveUp": "Posunout nahoru",
  "settings.categoriesCard.moveDown": "Posunout dolů",
  "settings.categoriesCard.saveAria": "Uložit kategorii",
  "settings.categoriesCard.name": "Název",
  "settings.categoriesCard.name.defaultHint":
    "Výchozí kategorii nelze přejmenovat ani smazat",
  "settings.categoriesCard.name.hint":
    "Kategorii nelze přejmenovat; smažte ji a přidejte novou",
  "settings.categoriesCard.outputFolder": "Výstupní složka",
  "settings.categoriesCard.outputFolder.hint": "Uvnitř složky dokončených",
  "settings.categoriesCard.defaultPriority": "Výchozí priorita",
  "settings.categoriesCard.capLabel": "Limit rychlosti pro tuto kategorii",
  "settings.categoriesCard.capHint": "Globální limit platí i nadále",
  "settings.categoriesCard.customCap": "Vlastní limit rychlosti ({unit})",
  "settings.categoriesCard.pp": "Následné zpracování",
  "settings.categoriesCard.encrypted": "Šifrované archivy",
  "settings.categoriesCard.duplicates": "Duplicity",
  "settings.categoriesCard.followDefault": "Podle výchozího ({value})",
  "settings.categoriesCard.debrid": "Posílat torrenty do debrid",
  "settings.categoriesCard.debrid.none": "Nepoužívat debrid",
  "settings.categoriesCard.debrid.hint":
    "Torrenty a magnetické odkazy této kategorie jdou na tento účet debrid místo odmítnutí.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Odešle NZB a jeho název do TorBoxu, který ho stáhne a soubory poskytne přes HTTPS. Záloha to udělá jen tehdy, když vlastní servery úlohu nedokážou dokončit nebo žádný není nastaven.",
  "settings.categoriesCard.torbox.off": "Vypnuto",
  "settings.categoriesCard.torbox.fallback": "Záloha",
  "settings.categoriesCard.torbox.always": "Vždy",
  "settings.categoriesCard.torboxAccount": "Účet TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automaticky",
  "settings.categoriesCard.debridUncached": "Pokud není v mezipaměti",
  "settings.categoriesCard.debridUncached.hint":
    "Co se stane s torrentem této kategorie, když ho služba debrid nemá v mezipaměti.",
  "settings.categoriesCard.debridUnknown": "Pokud služba nedokáže odpovědět",
  "settings.categoriesCard.debridUnknown.hint":
    "Totéž, když služba nemá kontrolu mezipaměti (Real-Debrid, AllDebrid), kontrola selže nebo torrent nemá info hash. Stahování to nikdy nezdržuje.",
  "settings.categoriesCard.debridPolicy.debrid": "Přesto poslat do debrid",
  "settings.categoriesCard.debridPolicy.torrent":
    "Stáhnout klientem BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Odmítnout",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Brát jako není v mezipaměti",
  "settings.categoriesCard.debridPolicy.custom":
    "Vlastní pořadí (nastavené přes API)",
  "settings.categoriesCard.matchNames": "Odpovídající názvy",
  "settings.categoriesCard.matchNames.hint":
    "Použije se, když úloha přijde bez kategorie",
  "settings.categoriesCard.aliasesLabel": "Aliasy",
  "settings.categoriesCard.aliases.hint":
    "Jiné názvy této kategorie, například kategorie nebo číslo z indexeru. Použijte * pro libovolný text a ? pro jeden znak; velikost písmen se nerozlišuje. Přednost má přesný název kategorie, poté první kategorie v seznamu s odpovídajícím aliasem.",
  "settings.categoriesCard.direct": "Přímé rozbalení",
  "settings.categoriesCard.direct.hint":
    "Rozbaluje archivy, zatímco se stahuje zbytek; velké úlohy skončí dříve, ale zvýší se zátěž disku",
  "settings.categoriesCard.direct.followHint":
    "Řídí se výchozím nastavením v části Následné zpracování. Rozbaluje archivy, zatímco se stahuje zbytek; velké úlohy skončí dříve, ale zvýší se zátěž disku",
  "settings.categoriesCard.deobfuscate": "Přejmenovat obfuskované soubory",
  "settings.categoriesCard.deobfuscate.hint":
    "Obnoví skutečné názvy z hlaviček archivů, předmětu NZB a typu souboru",
  "settings.categoriesCard.deobfuscate.followHint":
    "Řídí se výchozím nastavením v části Následné zpracování. Obnoví skutečné názvy z hlaviček archivů, předmětu NZB a typu souboru",
  "settings.categoriesCard.samples": "Odstranit ukázkové soubory",
  "settings.categoriesCard.samples.hint":
    "Smaže soubory sample a proof, které jsou mnohem menší než hlavní video",
  "settings.categoriesCard.samples.followHint":
    "Řídí se výchozím nastavením v části Následné zpracování. Smaže soubory sample a proof, které jsou mnohem menší než hlavní video",
  "settings.categoriesCard.hardlink":
    "Během stahování vytvářet pevné odkazy na dokončené soubory",
  "settings.categoriesCard.hardlink.notPossible": "Nyní nelze: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Propojí ověřené soubory, které nejsou archivy, do složky úlohy ve složce Dokončené, zatímco se stahuje zbytek; při selhání úlohy se odkazy znovu odstraní",
  "settings.categoriesCard.hardlink.followHint":
    "Řídí se výchozím nastavením v části Následné zpracování. Propojí ověřené soubory, které nejsou archivy, do složky úlohy ve složce Dokončené, zatímco se stahuje zbytek; při selhání úlohy se odkazy znovu odstraní",
  "settings.categoriesCard.sbl":
    "Vždy začít před kategoriemi s nižší prioritou",
  "settings.categoriesCard.deleteTitle": "Smazat kategorii {name}?",
  "settings.categoriesCard.deleteButton": "Smazat kategorii",
  "settings.categoriesCard.deleteBody":
    "Již dokončená stahování se nemění. Stahování z této kategorie, která jsou ve frontě nebo aktivní, se přesunou do:",
  "settings.categoriesCard.moveTo": "Přesunout stahování z fronty do",
  "settings.categoriesCard.defaultCategory": "Výchozí kategorie",
  "settings.clientKeysBox.couldNotCopy": "Kopírování se nezdařilo",
  "settings.clientKeysBox.copied": "Klíč zkopírován",
  "settings.clientKeysBox.copyByHand": "Vyberte klíč a zkopírujte ho ručně.",
  "settings.clientKeysBox.newKeyFor": "Nový klíč pro {name}",
  "settings.clientKeysBox.keyFor": "Klíč pro {name}",
  "settings.clientKeysBox.shownOnce":
    "Zkopírujte ho hned. Zobrazí se jen jednou; Gonzo uchovává pouze otisk (hash) a znovu ho zobrazit nemůže.",
  "settings.clientKeysBox.copyKey": "Kopírovat klíč",
  "settings.clientKeysBox.apiKey": "Klíč API",
  "settings.clientKeysBox.rotatedHint":
    "Starý klíč přestal fungovat. Předejte tento aplikaci.",
  "settings.clientKeysBox.newHint":
    "Předejte tento klíč aplikaci jako její klíč API.",
  "settings.clientKeysBox.nameRequired":
    "Zadejte název aplikace, která tento klíč použije",
  "settings.clientKeysBox.new.title": "Nový klíč",
  "settings.clientKeysBox.new.description":
    "Jeden klíč na aplikaci, aby šel každý vypnout nebo obnovit samostatně.",
  "settings.clientKeysBox.create": "Vytvořit klíč",
  "settings.clientKeysBox.app": "Aplikace",
  "settings.clientKeysBox.app.placeholder": "Nástroj nebo aplikace",
  "settings.clientKeysBox.can": "Oprávnění",
  "settings.clientKeysBox.couldNotEnable": "{name} se nepodařilo zapnout",
  "settings.clientKeysBox.couldNotDisable": "{name} se nepodařilo vypnout",
  "settings.clientKeysBox.revokedToast": "Klíč pro {name} byl odvolán",
  "settings.clientKeysBox.title": "Klíče API podle aplikací",
  "settings.clientKeysBox.sub":
    "Jeden klíč na klienta, takže jedna aplikace nikdy neodebere, co přidala jiná. Každý klíč vidí a mění jen své vlastní úlohy, pokud nemá plný přístup.",
  "settings.clientKeysBox.newKey": "Nový klíč",
  "settings.clientKeysBox.what": "klíče API",
  "settings.clientKeysBox.empty":
    "Zatím žádné klíče pro aplikace. První vytvoříte tlačítkem Nový klíč.",
  "settings.clientKeysBox.col.app": "Aplikace",
  "settings.clientKeysBox.col.key": "Klíč",
  "settings.clientKeysBox.col.can": "Oprávnění",
  "settings.clientKeysBox.col.lastUsed": "Naposledy použit",
  "settings.clientKeysBox.col.on": "Zap.",
  "settings.clientKeysBox.col.actions": "Akce",
  "settings.clientKeysBox.neverUsed": "nikdy nepoužit",
  "settings.clientKeysBox.enable": "Zapnout {name}",
  "settings.clientKeysBox.rotate": "Obnovit klíč {name}",
  "settings.clientKeysBox.revoke": "Odvolat {name}",
  "settings.clientKeysBox.rotateTitle": "Obnovit klíč pro {name}?",
  "settings.clientKeysBox.rotateButton": "Obnovit klíč",
  "settings.clientKeysBox.rotateBody":
    "Stávající klíč okamžitě přestane fungovat. Aplikaci {name} je nutné předat nový.",
  "settings.clientKeysBox.revokeTitle": "Odvolat klíč pro {name}?",
  "settings.clientKeysBox.revokeButton": "Odvolat klíč",
  "settings.clientKeysBox.revokeBody":
    "Klíč okamžitě přestane fungovat a nelze ho vrátit; pokud bude {name} znovu potřebovat přístup, vytvořte nový klíč.",
  "settings.apiTokensBox.copied": "{what} zkopírován",
  "settings.apiTokensBox.couldNotCopy": "Kopírování se nezdařilo",
  "settings.apiTokensBox.copyByHand": "Vyberte {what} a zkopírujte ho ručně.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Zkopírujte ho hned. Zobrazí se jen jednou; Gonzo uchovává pouze otisk (hash) a znovu ho zobrazit nemůže.",
  "settings.apiTokensBox.copyToken": "Kopírovat token",
  "settings.apiTokensBox.apiToken": "Token API",
  "settings.apiTokensBox.bearerHint":
    "Posílejte ho jako Authorization: Bearer, nikdy v adrese.",
  "settings.apiTokensBox.tryIt": "Vyzkoušet",
  "settings.apiTokensBox.nameRequired":
    "Zadejte název toho, co tento token použije",
  "settings.apiTokensBox.new.title": "Nový token",
  "settings.apiTokensBox.new.description":
    "Token jedná vaším jménem a nikdy nesmí víc, než dovoluje vaše role.",
  "settings.apiTokensBox.create": "Vytvořit token",
  "settings.apiTokensBox.name": "Název",
  "settings.apiTokensBox.name.placeholder": "Skript nebo nástroj",
  "settings.apiTokensBox.can": "Oprávnění",
  "settings.apiTokensBox.viewerHint":
    "Divák může vytvářet jen tokeny pro čtení.",
  "settings.apiTokensBox.expires": "Platnost do",
  "settings.apiTokensBox.revokedToast": "Token {name} byl odvolán",
  "settings.apiTokensBox.title": "Osobní tokeny API",
  "settings.apiTokensBox.sub":
    "Pro skripty a nástroje, které volají nativní API vaším jménem. Každý token má rozsah a lze ho odvolat samostatně.",
  "settings.apiTokensBox.everyone": "Tokeny všech",
  "settings.apiTokensBox.newToken": "Nový token",
  "settings.apiTokensBox.what": "tokeny API",
  "settings.apiTokensBox.emptyEveryone":
    "Nikdo zatím token nevytvořil. První vytvoříte tlačítkem Nový token.",
  "settings.apiTokensBox.emptyMine":
    "Zatím nemáte žádné tokeny. První vytvoříte tlačítkem Nový token.",
  "settings.apiTokensBox.col.name": "Název",
  "settings.apiTokensBox.col.user": "Uživatel",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Oprávnění",
  "settings.apiTokensBox.col.lastUsed": "Naposledy použit",
  "settings.apiTokensBox.col.expires": "Platnost do",
  "settings.apiTokensBox.col.actions": "Akce",
  "settings.apiTokensBox.limitedTo": "omezen na {scope}",
  "settings.apiTokensBox.neverUsed": "nikdy nepoužit",
  "settings.apiTokensBox.expired": "platnost vypršela",
  "settings.apiTokensBox.revoke": "Odvolat {name}",
  "settings.apiTokensBox.revokeTitle": "Odvolat {name}?",
  "settings.apiTokensBox.revokeButton": "Odvolat token",
  "settings.apiTokensBox.revokeBody":
    "Token okamžitě přestane fungovat, stejně jako každý jím otevřený proud událostí. Nelze ho vrátit; pokud něco stále potřebuje přístup, vytvořte nový token.",
  "settings.destinations.kind.folder": "Složka nebo připojený disk",
  "settings.destinations.kind.folder.hint":
    "Složka, do které Gonzo může zapisovat: místní disk nebo sdílení NFS či SMB připojené do kontejneru",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Přenos souborů přes SSH, s připnutým klíčem hostitele",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "Prosté FTP nebo FTP přes TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Sdílení Windows nebo Samba, SMB 2 a 3",
  "settings.destinations.kind.s3": "Úložiště S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 a další úložiště kompatibilní s S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Kolekce WebDAV přes http nebo https",
  "settings.destinations.err.name": "Zadejte cíli název.",
  "settings.destinations.err.number":
    "Zadejte celé číslo, nebo nechte prázdné pro neomezeno.",
  "settings.destinations.err.path":
    "Použijte absolutní cestu, která začíná znakem /.",
  "settings.destinations.err.bucket": "Zadejte název bucketu.",
  "settings.destinations.err.accessKey": "Zadejte přístupový klíč.",
  "settings.destinations.err.secretKey": "Zadejte tajný klíč.",
  "settings.destinations.err.url":
    "Zadejte adresu, například https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Zadejte název hostitele nebo adresu serveru.",
  "settings.destinations.err.port": "Port je v rozsahu 1 až 65535.",
  "settings.destinations.err.share": "Zadejte název sdílení.",
  "settings.destinations.err.username": "Zadejte uživatelské jméno.",
  "settings.destinations.err.password":
    "Zadejte heslo, nebo použijte soukromý klíč.",
  "settings.destinations.err.privateKey": "Vložte soukromý klíč.",
  "settings.destinations.keepsBoth":
    "Uchovává posledních {count} nebo novější než {days} dnů",
  "settings.destinations.keepsCount": "Uchovává posledních {count}",
  "settings.destinations.keepsDays": "Uchovává novější než {days} dnů",
  "settings.destinations.keepsAll": "Uchovává vše",
  "settings.destinations.notUploaded": "Zatím nenahráno",
  "settings.destinations.uploaded": "Nahráno",
  "settings.destinations.failed": "Selhalo",
  "settings.destinationsCard.fetched": "Záloha stažena",
  "settings.destinationsCard.fetchedBody":
    "{name} je v seznamu záloh; zkontrolujte ji a obnovte.",
  "settings.destinationsCard.couldNotDownload": "Stažení se nezdařilo",
  "settings.destinationsCard.remote.title": "Zálohy na {name}",
  "settings.destinationsCard.remote.description":
    "Stáhněte jednu do seznamu záloh a pak ji obnovte jako obvykle.",
  "settings.destinationsCard.couldNotList": "Zálohy tam se nepodařilo vypsat",
  "settings.destinationsCard.connecting": "Připojování k {name}…",
  "settings.destinationsCard.noneStored":
    "Na tomto cíli zatím nejsou uloženy žádné zálohy Gonzo.",
  "settings.destinationsCard.remote.newestFirst":
    "Zálohy na {name}, nejnovější první",
  "settings.destinationsCard.col.file": "Soubor",
  "settings.destinationsCard.col.made": "Vytvořeno",
  "settings.destinationsCard.col.size": "Velikost",
  "settings.destinationsCard.col.kind": "Druh",
  "settings.destinationsCard.col.actions": "Akce",
  "settings.destinationsCard.restore": "Obnovit",
  "settings.destinationsCard.download": "Stáhnout",
  "settings.destinationsCard.restoreFile": "Obnovit {name}",
  "settings.destinationsCard.downloadFile": "Stáhnout {name}",
  "settings.destinationsCard.uploadStarted": "Nahrávání zahájeno",
  "settings.destinationsCard.uploadStartedBody":
    "Nejnovější záloha se kopíruje na {name}.",
  "settings.destinationsCard.couldNotUpload": "Nahrání se nezdařilo",
  "settings.destinationsCard.removed": "Cíl odebrán",
  "settings.destinationsCard.couldNotRemove": "Odebrání se nezdařilo",
  "settings.destinationsCard.title": "Vzdálené cíle",
  "settings.destinationsCard.sub":
    "Každá záloha se po zapsání zkopíruje sem, takže ztráta disku nezničí i zálohy.",
  "settings.destinationsCard.add": "Přidat cíl",
  "settings.destinationsCard.what": "cíle",
  "settings.destinationsCard.empty":
    "Žádné vzdálené cíle. Přidejte cíl SFTP, FTP, SMB, S3, WebDAV nebo připojenou složku, abyste uchovávali kopie mimo tento server.",
  "settings.destinationsCard.col.destination": "Cíl",
  "settings.destinationsCard.col.type": "Typ",
  "settings.destinationsCard.col.lastUpload": "Poslední nahrání",
  "settings.destinationsCard.off": "Vyp.",
  "settings.destinationsCard.uploadNewest":
    "Nahrát nejnovější zálohu na {name}",
  "settings.destinationsCard.backupsOn": "Zálohy na {name}",
  "settings.destinationsCard.edit": "Upravit {name}",
  "settings.destinationsCard.remove": "Odebrat {name}",
  "settings.destinationsCard.removeTitle": "Odebrat {name}?",
  "settings.destinationsCard.removeButton": "Odebrat cíl",
  "settings.destinationsCard.removeBody":
    "Gonzo tam přestane kopírovat zálohy. Zálohy, které už jsou na cíli uloženy, se nesmažou.",
  "settings.destinationEditor.step.connect": "Připojení a přihlášení",
  "settings.destinationEditor.step.write": "Zápis zkušebního souboru",
  "settings.destinationEditor.step.read": "Přečtení zpět",
  "settings.destinationEditor.step.delete": "Smazání",
  "settings.destinationEditor.hostKeyFirst":
    "Nejprve otestujte připojení: klíč hostitele, který zobrazí, se připne.",
  "settings.destinationEditor.added": "Cíl přidán",
  "settings.destinationEditor.savedToast": "Cíl uložen",
  "settings.destinationEditor.addTitle": "Přidat cíl",
  "settings.destinationEditor.editTitle": "Upravit cíl · {name}",
  "settings.destinationEditor.couldNotSave": "Cíl se nepodařilo uložit",
  "settings.destinationEditor.name": "Název",
  "settings.destinationEditor.name.placeholder": "NAS, vzdálený bucket",
  "settings.destinationEditor.type": "Typ",
  "settings.destinationEditor.folder": "Složka",
  "settings.destinationEditor.folder.hint":
    "U NFS připojte export do kontejneru (svazek Dockeru nebo Kubernetes) a zde zvolte přípojný bod",
  "settings.destinationEditor.host": "Hostitel",
  "settings.destinationEditor.port": "Port",
  "settings.destinationEditor.share": "Sdílení",
  "settings.destinationEditor.domain": "Doména",
  "settings.destinationEditor.optional": "Volitelné",
  "settings.destinationEditor.userName": "Uživatelské jméno",
  "settings.destinationEditor.userName.ftpHint":
    "Prázdné pro anonymní přihlášení",
  "settings.destinationEditor.dirInShare": "Adresář ve sdílení",
  "settings.destinationEditor.dir": "Adresář",
  "settings.destinationEditor.dir.hint": "Vytvoří se, pokud neexistuje",
  "settings.destinationEditor.signInWith": "Přihlásit se pomocí",
  "settings.destinationEditor.auth.password": "Heslo",
  "settings.destinationEditor.auth.key": "Soukromý klíč",
  "settings.destinationEditor.password": "Heslo",
  "settings.destinationEditor.password.stored":
    "Uloženo; pro nahrazení zadejte nové",
  "settings.destinationEditor.keyPassphrase": "Přístupová fráze klíče",
  "settings.destinationEditor.keyPassphrase.hint":
    "Jen pokud je klíč šifrovaný",
  "settings.destinationEditor.privateKey": "Soukromý klíč",
  "settings.destinationEditor.privateKey.stored":
    "Uloženo; pro nahrazení vložte nový klíč",
  "settings.destinationEditor.privateKey.hint":
    "Uloží se jako tajný údaj a znovu se nezobrazí",
  "settings.destinationEditor.pinned": "Připnutý klíč hostitele",
  "settings.destinationEditor.forget": "Zapomenout",
  "settings.destinationEditor.notPinned":
    "Zatím nepřipnuto. Otestujte připojení: klíč, který server zobrazí, se připne a jiný klíč se od té chvíle odmítne.",
  "settings.destinationEditor.security": "Zabezpečení",
  "settings.destinationEditor.tls.none": "Žádné (prosté FTP)",
  "settings.destinationEditor.tls.explicit": "Explicitní TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "Implicitní TLS (FTPS, port 990)",
  "settings.destinationEditor.tls.plainHint":
    "Prosté FTP posílá heslo nešifrovaně",
  "settings.destinationEditor.tls.checkedHint":
    "Certifikát se ověřuje podle kořenových certifikátů systému",
  "settings.destinationEditor.endpoint": "Koncový bod",
  "settings.destinationEditor.endpoint.hint":
    "Pro AWS prázdné. MinIO, Backblaze B2, Wasabi a Cloudflare R2 mají vlastní",
  "settings.destinationEditor.region": "Region",
  "settings.destinationEditor.region.hint": "auto pro Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Předpona",
  "settings.destinationEditor.prefix.hint":
    "Zálohy se ukládají pod touto předponou klíče",
  "settings.destinationEditor.accessKey": "Přístupový klíč",
  "settings.destinationEditor.secretKey": "Tajný klíč",
  "settings.destinationEditor.pathStyle": "Adresování ve stylu cesty",
  "settings.destinationEditor.address": "Adresa",
  "settings.destinationEditor.address.hint":
    "Kolekce, ve které jsou zálohy uloženy; pokud chybí, vytvoří se",
  "settings.destinationEditor.certPin": "Připnutí certifikátu",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 certifikátu serveru",
  "settings.destinationEditor.certPin.hint":
    "Volitelné: důvěřovat jen tomuto certifikátu, pro server s certifikátem podepsaným svým držitelem",
  "settings.destinationEditor.skipVerify": "Neověřovat certifikát",
  "settings.destinationEditor.skipVerify.hint":
    "Kdokoli v síti pak může číst provoz",
  "settings.destinationEditor.keepNewest": "Uchovat nejnovějších",
  "settings.destinationEditor.noLimit": "Bez omezení",
  "settings.destinationEditor.keepNewest.hint": "Záloh",
  "settings.destinationEditor.keepFor": "Uchovávat",
  "settings.destinationEditor.keepFor.hint":
    "Dnů. Je-li nastaveno obojí, záloha se uchová, pokud ji uchovává kterékoli pravidlo",
  "settings.destinationEditor.retention.proxy":
    "Retence maže jen vlastní záložní soubory Gonzo, nikdy nejnovější ani zálohu vytvořenou před aktualizací. Tento cíl využívá odchozí proxy.",
  "settings.destinationEditor.retention.folder":
    "Retence maže jen vlastní záložní soubory Gonzo, nikdy nejnovější ani zálohu vytvořenou před aktualizací. Do složky se zapisuje přímo.",
  "settings.destinationEditor.retention.direct":
    "Retence maže jen vlastní záložní soubory Gonzo, nikdy nejnovější ani zálohu vytvořenou před aktualizací. Tento cíl se připojuje přímo; odchozí proxy se nepoužije.",
  "settings.destinationEditor.enabled": "Zapnuto",
  "settings.destinationEditor.beforeUpgrade":
    "Nahrát i zálohu vytvořenou před aktualizací",
  "settings.destinationEditor.testing": "Testování…",
  "settings.destinationEditor.testConnection": "Otestovat připojení",
  "settings.destinationEditor.testResult": "Výsledek testu připojení",
  "settings.destinationEditor.works":
    "Cíl funguje: zkušební soubor byl zapsán, přečten zpět a smazán.",
  "settings.destinationEditor.hostKeyPinned":
    "Klíč hostitele {key} je připnut.",
  "settings.destinationEditor.hostKeyShown": "Klíč hostitele {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "Klíč hostitele serveru se změnil",
  "settings.destinationEditor.hostKeyChanged.body":
    "Server předložil jiný klíč než ten připnutý. Pokud jste server přeinstalovali, připněte nový klíč; jinak může někdo připojení odposlouchávat.",
  "settings.destinationEditor.pinNewKey": "Připnout nový klíč",
  "settings.destinationEditor.certNotTrusted": "Certifikát není důvěryhodný",
  "settings.destinationEditor.certNotTrusted.body":
    "Certifikát serveru má SHA-256 {fingerprint}. Pokud je to ten, který očekáváte, připněte ho, aby mu bylo důvěřováno.",
  "settings.destinationEditor.pinCert": "Připnout tento certifikát",
  "settings.downloadsPane.couldNotLoad": "Načtení se nezdařilo",
  "settings.downloadsPane.couldNotLoadLimit": "Limit se nepodařilo načíst",
  "settings.downloadsPane.limitError":
    "Zadejte číslo, 0 nebo více. 0 znamená bez omezení.",
  "settings.downloadsPane.limitRemoved": "Limit šířky pásma odstraněn",
  "settings.downloadsPane.limitSaved": "Limit šířky pásma uložen",
  "settings.downloadsPane.bandwidth.title": "Limit šířky pásma",
  "settings.downloadsPane.bandwidth.description":
    "Nejvíc, co smějí všechna stahování dohromady využít. Pravidlo plánu nebo tlačítko pozastavení to na čas změní; plán se ujme řízení znovu při svém dalším času.",
  "settings.downloadsPane.bandwidth.save": "Uložit limit šířky pásma",
  "settings.speedLimits.title": "Limity podle protokolů",
  "settings.speedLimits.description":
    "Každý protokol může mít limit pod výše uvedeným globálním limitem, který platí pro všechny společně: vyšší limit se sníží na něj a protokol bez limitu je jím omezen. Odesílání BitTorrentu není stahování, proto ho globální limit neomezuje. 0 znamená bez limitu.",
  "settings.speedLimits.alt": "{name}, alternativní",
  "settings.speedLimits.altGlobal": "Globální limit, alternativní",
  "settings.speedLimits.altOn": "Alternativní rychlosti",
  "settings.speedLimits.altOn.hint":
    "Když jsou zapnuté, alternativní hodnoty nahradí běžné tam, kde jsou nastaveny (nad 0). Pravidlo plánu je může zapnout v určitou denní dobu.",
  "settings.speedLimits.hint": "Platí pro každou hodnotu výše.",
  "settings.speedLimits.save": "Uložit limity podle protokolů",
  "settings.speedLimits.saved": "Limity podle protokolů uloženy",
  "settings.speedLimits.couldNotLoad":
    "Limity podle protokolů se nepodařilo načíst",
  "settings.downloadsPane.limit": "Limit",
  "settings.downloadsPane.limit.hint": "0 znamená bez omezení.",
  "settings.downloadsPane.unit": "Jednotka",
  "settings.downloadsPane.cancelSaved": "Chování při zrušení uloženo",
  "settings.downloadsPane.cancel.title": "Při zrušení stahování",
  "settings.downloadsPane.cancel.save": "Uložit chování při zrušení",
  "settings.downloadsPane.files": "Stažené soubory",
  "settings.downloadsPane.files.hint":
    "Platí, když požadavek na zrušení nic nevybere. Dokončená stahování se nikdy nemění.",
  "settings.downloadsPane.files.retain": "Ponechat již stažené soubory",
  "settings.downloadsPane.files.delete": "Smazat již stažené soubory",
  "settings.downloadsPane.delayError": "Zadejte celý počet minut, 0 až 1440.",
  "settings.downloadsPane.delayOff": "Velmi nové příspěvky se již nezdržují",
  "settings.downloadsPane.delaySaved": "Zpoždění šíření uloženo",
  "settings.downloadsPane.delay.title": "Zdržet velmi nové příspěvky",
  "settings.downloadsPane.delay.description":
    "Úloha, jejíž nejnovější článek byl odeslán před kratší dobou, čeká ve frontě, aby ho před zahájením stahování měly všechny servery. Fronta zobrazí, kdy začne. Vynucená priorita a Vynucený start čekání přeskočí.",
  "settings.downloadsPane.delay.save": "Uložit zpoždění šíření",
  "settings.downloadsPane.delay": "Zpoždění šíření (minuty)",
  "settings.downloadsPane.delay.hint": "0 nezdržuje nic",
  "settings.downloadsPane.jobsError": "Zadejte celé číslo od 1 do 8.",
  "settings.downloadsPane.jobsSaved": "Počet souběžně stahovaných úloh uložen",
  "settings.downloadsPane.jobs.title": "Souběžně stahované úlohy",
  "settings.downloadsPane.jobs.description":
    "Kolik úloh se stahuje najednou, v pořadí fronty. Počítají se jen úlohy, které využívají připojení: úloha, která několik sekund nepřevzala žádná data, je zaseknutá a nepočítá se, dokud znovu nezačne, takže vždy běží až tento počet produktivních úloh. Bez ohledu na číslo se další úloha spustí i sama, když připojení serveru několik sekund nečinně čekají, protože běžící úlohy z něj nemají co stahovat, takže pomalá nebo zaseknutá úloha nikdy neblokuje frontu. Limity připojení serveru platí pro všechny úlohy dohromady a úloha dříve ve frontě dostává připojení první.",
  "settings.downloadsPane.jobs.save": "Uložit souběžné úlohy",
  "settings.downloadsPane.jobs": "Souběžně stahované úlohy",
  "settings.downloadsPane.jobs.hint": "1 až 8; výchozí je 1",
  "settings.downloadsPane.hopelessSaved": "Uloženo",
  "settings.downloadsPane.hopeless.title": "Úlohy, které nelze dokončit",
  "settings.downloadsPane.hopeless.description":
    "Pokud na všech serverech chybí víc článků, než dokážou opravit obnovovací data úlohy, úloha se zastaví a okamžitě selže, místo aby stahovala zbytek. Dosud stažené soubory se zachovají pro opakování.",
  "settings.downloadsPane.hopeless":
    "Nechat selhat úlohy, které nelze dokončit",
  "settings.downloadsPane.hopeless.hint":
    "Ve výchozím stavu zapnuto, stejně jako fail_hopeless_jobs ve SABnzbd. Až 5 chybějících článků úlohu nikdy nezastaví.",
  "settings.downloadsPane.wholeError": "Zadejte celé číslo, 0 nebo více.",
  "settings.downloadsPane.retentionSaved": "Retence historie uložena",
  "settings.downloadsPane.retention.title": "Retence historie",
  "settings.downloadsPane.retention.description":
    "Staré záznamy se z Historie odstraňují automaticky. Stažené soubory ve složce dokončených se nikdy nemažou. 0 ponechá vše.",
  "settings.downloadsPane.retention.save": "Uložit retenci historie",
  "settings.downloadsPane.keepDays": "Uchovávat záznamy (dnů)",
  "settings.downloadsPane.keepDays.hint": "Starší záznamy zmizí",
  "settings.downloadsPane.keepCount": "Uchovávat nejvýše (záznamů)",
  "settings.downloadsPane.keepCount.hint": "Nejstarší záznamy zmizí první",
  "settings.downloadsPane.web.title": "Stahování webových souborů",
  "settings.downloadsPane.web.description":
    "Odkazy přidané jako webové soubory se stahují přes HTTP nebo HTTPS, ve více částech najednou, pokud to server dovolí. Platí pro ně i omezení šířky pásma výše.",
  "settings.downloadsPane.web.save": "Uložit nastavení webových souborů",
  "settings.downloadsPane.web.saved": "Nastavení webových souborů uloženo",
  "settings.downloadsPane.web.conns": "Připojení na hostitele",
  "settings.downloadsPane.web.conns.hint":
    "Otevřená najednou k jednomu hostiteli, pro všechny úlohy dohromady.",
  "settings.downloadsPane.web.connsError": "Zadejte celé číslo od 1 do 16.",
  "settings.downloadsPane.sites.title": "Přihlášení k webům se soubory",
  "settings.downloadsPane.sites.description":
    "Hlavičky a cookie odesílané na web při stahování webového souboru z něj, například hlavička Authorization. Jdou jen na tento web. Zde se zobrazují zamaskované; maskování není šifrování.",
  "settings.downloadsPane.sites.none": "Žádný web nemá přihlášení.",
  "settings.downloadsPane.sites.summary":
    "Hlavičky: {headers} · Cookie: {cookie, select, yes {nastaveno} other {žádné}}",
  "settings.downloadsPane.sites.remove": "Odebrat",
  "settings.downloadsPane.sites.removeAria": "Odebrat přihlášení pro {host}",
  "settings.downloadsPane.sites.removed": "Přihlášení odebráno",
  "settings.downloadsPane.sites.saved": "Přihlášení uloženo",
  "settings.downloadsPane.sites.host": "Web",
  "settings.downloadsPane.sites.host.hint":
    "Název hostitele, například files.example.org, s portem, pokud není výchozí. Opětovné uložení webu nahradí jeho přihlášení.",
  "settings.downloadsPane.sites.hostError": "Zadejte název hostitele webu.",
  "settings.downloadsPane.sites.headers": "Hlavičky",
  "settings.downloadsPane.sites.headers.hint":
    "Jedna na řádek, ve tvaru Název: hodnota",
  "settings.downloadsPane.sites.headerError":
    "Zapište každou hlavičku ve tvaru Název: hodnota.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Například session=abc123",
  "settings.downloadsPane.sites.save": "Uložit přihlášení",
  "settings.debridRules.title": "Pravidla směrování",
  "settings.debridRules.description":
    "Pravidla rozhodují popořadě, kam stahování půjde. Platí první pravidlo, které sedí; stahování, na které nesedí žádné pravidlo, se řídí nastavením své kategorie.",
  "settings.debridRules.none":
    "Zatím žádná pravidla. Každé stahování se řídí nastavením své kategorie.",
  "settings.debridRules.matchesAll": "Sedí na každé stahování",
  "settings.debridRules.off": "vypnuto",
  "settings.debridRules.up": "Nahoru",
  "settings.debridRules.down": "Dolů",
  "settings.debridRules.edit": "Upravit",
  "settings.debridRules.remove": "Odebrat",
  "settings.debridRules.upAria": "Posunout pravidlo {name} nahoru",
  "settings.debridRules.downAria": "Posunout pravidlo {name} dolů",
  "settings.debridRules.editAria": "Upravit pravidlo {name}",
  "settings.debridRules.removeAria": "Odebrat pravidlo {name}",
  "settings.debridRules.add": "Přidat pravidlo",
  "settings.debridRules.formAria": "Pravidlo směrování",
  "settings.debridRules.name": "Název",
  "settings.debridRules.nameError": "Pojmenujte pravidlo.",
  "settings.debridRules.numberError": "Velikosti a čekání jsou čísla od 0.",
  "settings.debridRules.enabled": "Pravidlo je zapnuté",
  "settings.debridRules.categories": "Kategorie",
  "settings.debridRules.list.hint":
    "Oddělené čárkami. Prázdné sedí na všechno.",
  "settings.debridRules.minSize": "Nejmenší velikost (GiB)",
  "settings.debridRules.maxSize": "Největší velikost (GiB)",
  "settings.debridRules.size.hint":
    "Prázdné nebo 0 znamená bez omezení. Stahování s neznámou velikostí nesedí na omezení velikosti.",
  "settings.debridRules.indexers": "Indexery nebo kanály",
  "settings.debridRules.trackers": "Trackery",
  "settings.debridRules.trackers.hint":
    "Názvy hostitelů oddělené čárkami; sedí i subdoména.",
  "settings.debridRules.kinds": "Druh stahování",
  "settings.debridRules.kind.torrent_file": "Soubor .torrent",
  "settings.debridRules.kind.magnet": "Odkaz magnet",
  "settings.debridRules.kind.hoster_link": "Odkaz na hostitele souborů",
  "settings.debridRules.send": "Poslat do",
  "settings.debridRules.send.follow": "Účet kategorie",
  "settings.debridRules.send.accounts": "Tyto účty debrid",
  "settings.debridRules.send.direct": "Žádný účet debrid (přímo)",
  "settings.debridRules.account": "Účet {n}",
  "settings.debridRules.noAccount": "Žádný",
  "settings.debridRules.onlyCached": "Jen když je v mezipaměti",
  "settings.debridRules.onlyCached.hint":
    "Účet použít jen pro to, co má služba v mezipaměti; vše ostatní se řídí kroky níže nebo klientem BitTorrent.",
  "settings.debridRules.routes": "Kroky",
  "settings.debridRules.routes.follow": "Kroky kategorie",
  "settings.debridRules.wait":
    "Nejdelší čekání na položku, která není v mezipaměti (minuty)",
  "settings.debridRules.wait.hint":
    "Poté úloha přejde na další krok, nebo selže, pokud žádný nezbývá. Při 0 platí výchozí hodnota níže.",
  "settings.debridRules.saveRule": "Uložit pravidlo",
  "settings.debridRules.cancel": "Zrušit",
  "settings.debridRules.saved": "Pravidla směrování uložena",
  "settings.debridRules.defaultWait": "Výchozí nejdelší čekání (minuty)",
  "settings.debridRules.defaultWait.hint":
    "Pro položku, kterou si musí služba stáhnout sama. Při 0 se čeká, jak dlouho služba potřebuje.",
  "settings.debridRules.saveWait": "Uložit výchozí čekání",
  "settings.debridRules.testTitle": "Vyzkoušet ukázkové stahování",
  "settings.debridRules.sample.category": "Ukázková kategorie",
  "settings.debridRules.sample.size": "Ukázková velikost (GiB)",
  "settings.debridRules.sample.indexer": "Ukázkový indexer",
  "settings.debridRules.sample.tracker": "Ukázkový tracker",
  "settings.debridRules.test": "Vyzkoušet pravidla",
  "settings.debridRules.testBad": "Pravidla se nepodařilo vyzkoušet",
  "settings.debridRules.result.rule": "Pravidlo {position}: {name}",
  "settings.debridRules.result.category":
    "Nesedí žádné pravidlo: platí nastavení kategorie.",
  "settings.debridRules.result.none":
    "Nesedí žádné pravidlo a neplatí žádný účet debrid.",
  "settings.debridRules.result.accounts": "Účty: {list}",
  "settings.debridRules.result.wait": "čeká nejvýše {minutes} min",
  "settings.debridRules.cache.any": "Jakékoli",
  "settings.debridRules.cache.cached": "V mezipaměti",
  "settings.debridRules.cache.not_cached": "Není v mezipaměti",
  "settings.debridRules.cache.unknown": "Nelze zjistit",
  "settings.debridRules.route.debrid": "odesláno službě debrid",
  "settings.debridRules.route.torrent": "Klient BitTorrent",
  "settings.debridRules.route.refuse": "odmítnuto",
  "settings.debrid.title": "Účty debrid",
  "settings.debrid.description":
    "Služba debrid si torrent, magnetický odkaz nebo odkaz na hosting vyzvedne na své straně a dá Gonzo odkazy HTTPS ke stažení. Není potřeba žádný příchozí port a ostatní účastníci nikdy nevidí vaši adresu. Co stahujete, je vaše odpovědnost a podléhá podmínkám každé služby.",
  "settings.debrid.none": "Zatím žádné účty debrid.",
  "settings.debrid.name": "Název",
  "settings.debrid.service": "Služba",
  "settings.debrid.token": "Token API",
  "settings.debrid.token.hint":
    "Zkopírujte ho ze stránky účtu u služby. Ukládá se jako tajemství: zobrazuje se zamaskovaný, nedostává se do protokolů ani diagnostiky a do zálohy se dostane jen v jejím zapečetěném záznamu.",
  "settings.debrid.nameError": "Zadejte název účtu.",
  "settings.debrid.tokenError": "Zadejte token API.",
  "settings.debrid.save": "Přidat účet",
  "settings.debrid.saved": "Účet debrid přidán",
  "settings.debrid.removed": "Účet debrid odebrán",
  "settings.debrid.remove": "Odebrat",
  "settings.debrid.removeAria": "Odebrat účet debrid {name}",
  "settings.debrid.test": "Vyzkoušet",
  "settings.debrid.testAria": "Vyzkoušet účet debrid {name}",
  "settings.debrid.testToken": "Vyzkoušet token",
  "settings.debrid.testOk": "{service} token přijala",
  "settings.debrid.testBody": "Účet {user}. {plan}",
  "settings.debrid.testPremium": "Premium do {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Žádné aktivní předplatné premium.",
  "settings.debrid.testBad": "Token nebyl přijat",
  "settings.clientKeysBox.owner": "Patří",
  "settings.clientKeysBox.owner.none": "Nikomu: globální klíč",
  "settings.clientKeysBox.owner.hint":
    "Úlohy, které tento klíč přidá, jsou jeho a vidí jen jeho úlohy.",
  "settings.clientKeysBox.owner.noneHint":
    "Globální klíč vidí všechny úlohy a přidává úlohy systému.",
  "settings.clientKeysBox.ownedBy": "Patří uživateli {name}",
  "settings.torrentNet.title": "Síť torrentů",
  "settings.torrentNet.description":
    "Odkud torrentový provoz odchází. Peeři a trackery vidí adresu, ze které přichází. Svažte ho s rozhraním VPN nebo proxy SOCKS5, aby vaše adresa nebyla v roji vidět; když tato cesta vypadne, torrenty se okamžitě zastaví (kill switch).",
  "settings.torrentNet.mode": "Trasa",
  "settings.torrentNet.mode.direct": "Výchozí trasa (adresa viditelná)",
  "settings.torrentNet.mode.interface": "Síťové rozhraní (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "Torrentový provoz používá výchozí trasu tohoto počítače a odhaluje jeho adresu každému peerovi a trackeru. Vyberte rozhraní nebo proxy, nebo spusťte Gonzo za kontejnerem VPN.",
  "settings.torrentNet.interface": "Rozhraní",
  "settings.torrentNet.interface.choose": "Vyberte rozhraní",
  "settings.torrentNet.interface.up": "běží",
  "settings.torrentNet.interface.down": "vypnuto",
  "settings.torrentNet.interface.saved": "{name} (zde nenalezeno)",
  "settings.torrentNet.interface.hint":
    "Sockety, spojení s peery, DHT a trackery se váží na adresu tohoto rozhraní. Pokud vypadne nebo ztratí adresu, torrenty se zastaví.",
  "settings.torrentNet.proxy": "Adresa SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Peeři a HTTP trackery jdou přes proxy. DHT, uTP a UDP trackery jsou vypnuté a v tomto režimu nic nenaslouchá příchozím spojením. Heslo se ukládá jako tajemství a zobrazuje se maskované.",
  "settings.torrentNet.status.direct":
    "Torrentový provoz používá výchozí trasu (adresa viditelná).",
  "settings.torrentNet.status.up": "Svázáno s {route}.",
  "settings.torrentNet.status.down":
    "Kill switch aktivní: torrenty jsou pozastaveny. {reason}. Samy pokračují, až se cesta vrátí.",
  "settings.torrentNet.port": "Port pro naslouchání",
  "settings.torrentNet.port.hint":
    "TCP a UDP, 1024 až 65535. Přesměrujte ho sami na routeru nebo VPN, nebo níže zapněte automatické mapování.",
  "settings.torrentNet.port.provisioned":
    "Nastaveno proměnnou GONZO_TORRENT_PORT v kontejneru. Zveřejněte tento port na obou stranách mapování, TCP i UDP (například 51413:51413 a 51413:51413/udp); změňte ho tam.",
  "settings.torrentNet.portMapping": "Mapovat port přes UPnP a NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Ve výchozím stavu vypnuto. Jen pro výchozí trasu; s rozhraním nebo proxy nemá účinek.",
  "settings.torrentNet.checkPort": "Zkontrolovat port",
  "settings.torrentNet.check.listening":
    "Port {port} je na tomto počítači otevřený: torrentový klient na něm naslouchá.",
  "settings.torrentNet.check.free":
    "Port {port} je volný a lze ho použít. Klient se spustí s prvním torrentem.",
  "settings.torrentNet.check.in_use": "Port {port} používá jiný program.",
  "settings.torrentNet.check.no_listener":
    "V režimu SOCKS5 nic nenaslouchá, takže není co kontrolovat.",
  "settings.torrentNet.check.path_down":
    "Síťová cesta je mimo provoz, takže nic není svázáno.",
  "settings.torrentNet.check.cannot_bind": "Port {port} zde nelze svázat.",
  "settings.torrentNet.check.external":
    "Tato kontrola nevolá žádnou externí službu, a proto nezjistí, zda je port otevřený z internetu. K tomu slouží test z internetu.",
  "settings.torrentNet.check.inbound":
    "Počet příchozích spojení od peerů: {count}.",
  "settings.torrentNet.external": "Otestovat z internetu",
  "settings.torrentNet.external.hint":
    "Požádá externí službu, aby se připojila k vašemu portu. Nic se neodešle, dokud nestisknete tlačítko.",
  "settings.torrentNet.external.socks5":
    "V režimu SOCKS5 není k dispozici: nic nenaslouchá.",
  "settings.torrentNet.external.service": "Služba pro test portu",
  "settings.torrentNet.external.service.hint":
    "Adresa externí služby, která se připojí k vašemu portu. {placeholder} označuje místo pro port. Prázdné pole použije výchozí hodnotu.",
  "settings.torrentNet.external.confirm.title": "Otestovat port z internetu?",
  "settings.torrentNet.external.confirm.body":
    "K otestování portu Gonzo požádá službu {host}, externí službu, aby se připojila k vaší veřejné adrese na portu {port}. {host} se dozví vaši veřejnou adresu a tento port. Požadavek odchází stejnou cestou jako provoz torrentů. Bez vašeho potvrzení se nic neodešle a pokud se služba změní, zeptáme se znovu.",
  "settings.torrentNet.external.confirm.ok": "Otestovat přes {host}",
  "settings.torrentNet.external.open":
    "Port {port} je z internetu otevřený. Testovaná adresa: {address}.",
  "settings.torrentNet.external.closed":
    "Port {port} je z internetu zavřený. Testovaná adresa: {address}. Zkontrolujte přesměrování portů na routeru nebo ve VPN.",
  "settings.torrentNet.external.notTested": "Nelze otestovat: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "v režimu SOCKS5 nic nenaslouchá.",
  "settings.torrentNet.external.reason.path_down":
    "síťová cesta je mimo provoz ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "neběží žádný torrent, takže port nic nedrží. Spusťte torrent a zkuste to znovu.",
  "settings.torrentNet.external.reason.bad_url":
    "adresa služby je nepoužitelná.",
  "settings.torrentNet.external.reason.unreached":
    "službu {host} se nepodařilo kontaktovat.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} odpověděl způsobem, kterému Gonzo nerozumí.",
  "settings.torrentNet.save": "Uložit síť torrentů",
  "settings.torrentNet.saved": "Síť torrentů uložena",
  "settings.categoriesCard.seedRatio": "Limit poměru seedování",
  "settings.categoriesCard.seedRatio.hint":
    "Dokončené torrenty této kategorie přestanou seedovat při tomto poměru (odesláno / velikost) a jejich kopie pro seedování se odstraní. 0 znamená bez limitu; prázdné pole se řídí nastavením ve Stahování.",
  "settings.categoriesCard.seedRatio.error":
    "Zadejte poměr od 0 do 1000 nebo pole nechte prázdné",
  "settings.categoriesCard.seedMinutes": "Limit doby seedování (minuty)",
  "settings.categoriesCard.seedMinutes.hint":
    "Dokončené torrenty této kategorie přestanou seedovat po této době od zveřejnění. 0 znamená bez limitu; prázdné pole se řídí nastavením ve Stahování.",
  "settings.categoriesCard.seedMinutes.error":
    "Zadejte celé minuty nebo pole nechte prázdné",
  "settings.categoriesCard.seedFollow": "Nastavení ve Stahování",
  "settings.downloadsPane.seeding.title": "Seedování torrentů",
  "settings.downloadsPane.seeding.description":
    "Dokončený torrent se zveřejní jako každé stahování a dál odesílá z vlastních souborů, dokud nedosáhne limitu; poté se tyto soubory odstraní. Zveřejněná kopie se nikdy nedotkne. Kategorie může mít vlastní limity.",
  "settings.downloadsPane.seeding.enabled":
    "Nechat dokončené torrenty seedovat",
  "settings.downloadsPane.seeding.enabled.hint":
    "Vypnuto: dokončený torrent se zveřejní a zastaví.",
  "settings.downloadsPane.seeding.ratio": "Limit poměru",
  "settings.downloadsPane.seeding.ratio.hint":
    "Zastavit při tomto poměru (odesláno / velikost). 0 znamená bez limitu.",
  "settings.downloadsPane.seeding.minutes": "Limit doby seedování (minuty)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Zastavit po této době od zveřejnění. 0 znamená bez limitu.",
  "settings.downloadsPane.seeding.save": "Uložit nastavení seedování",
  "settings.downloadsPane.seeding.saved": "Nastavení seedování uloženo",
  "settings.downloadsPane.seeding.ratioError": "Zadejte poměr od 0 do 1000",
  "settings.downloadsPane.seeding.minutesError": "Zadejte celé minuty",
  "settings.debrid.state.ok": "Funguje",
  "settings.debrid.state.unknown": "Zatím nezkontrolováno",
  "settings.debrid.state.refused": "Token odmítnut",
  "settings.debrid.state.expired": "Bez premium",
  "settings.debrid.state.down": "Služba selhává",
  "settings.debrid.state.rateLimited": "Omezeno limitem požadavků",
  "settings.debrid.state.full": "Všechny sloty jsou obsazené",
  "settings.debrid.premiumUntil":
    "Premium do {date}: {days, plural, one {zbývá # den} few {zbývají # dny} many {zbývá # dne} other {zbývá # dní}}.",
  "settings.debrid.premiumEnded": "Premium skončilo {date}.",
  "settings.debrid.premiumNone": "Žádné aktivní premium.",
  "settings.debrid.premiumSoon": "Premium brzy skončí",
  "settings.debrid.slotsUsed": "Obsazeno {used} ze {slots} slotů",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# úloha běží} few {# úlohy běží} many {# úlohy běží} other {# úloh běží}} na tomto účtu",
  "settings.debrid.backoff": "Gonzo zkusí tento účet znovu v {time}.",
  "settings.debrid.errors": "Nedávné chyby",
  "settings.debrid.slots": "Sloty",
  "settings.debrid.slots.hint":
    "Kolik úloh může na tomto účtu běžet současně; 0 neurčuje žádný limit na straně Gonzo. Plný účet se přeskočí, když kategorie s více účty vybírá jeden.",
  "settings.debrid.slotsAria": "Sloty debrid účtu {name}",
  "settings.debrid.slotsError": "Zadejte celé číslo od 0 do 1000.",
  "settings.categoriesCard.debrid.fallback": "Záložní účet {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Úloha jde na první účet, který funguje a má volný slot. Pokud účet selže dřív, než stahování začne, úloha přejde na další.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Odebrat tento záložní účet",
  "settings.categoriesCard.debrid.fallback.add": "Přidat záložní účet",
  "settings.categoriesCard.debrid.fallback.pick": "Vyberte účet",
  "settings.debrid.premiumUnknown": "Služba neuvádí, kdy premium končí.",
  "settings.panes.protocols": "Protokoly",
  "settings.panes.arr": "Sonarr a Radarr",
  "settings.panes.notify": "Oznámení a webhooky",
} satisfies Record<keyof typeof settingsA, string>;
