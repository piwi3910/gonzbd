import type { setup } from "../en/setup.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.storage": "Lagring",
  "setup.pill.apps": "Appar",
  "setup.pill.done": "Klart",
  "setup.loadFailed": "Det gick inte att läsa in installationen",
  "setup.continue": "Fortsätt",
  "setup.skipForNow": "Hoppa över för nu",
  "setup.server.import.title": "Kommer du från SABnzbd?",
  "setup.server.import.body":
    "Ladda upp sabnzbd.ini för att importera alla servrar med deras inloggningsuppgifter. Du ser en förhandsgranskning innan något sparas.",
  "setup.server.import.upload": "Ladda upp sabnzbd.ini",
  "setup.server.host": "Värd",
  "setup.server.port": "Port",
  "setup.server.username": "Användarnamn",
  "setup.server.password": "Lösenord",
  "setup.server.maxConns": "Max antal anslutningar",
  "setup.server.maxConns.hint":
    "Gränsen i ditt abonnemang; justeringen hittar det bästa antalet",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Validera certifikatet",
  "setup.server.added": "En server har lagts till och testats",
  "setup.server.addedHint":
    "Du kan lägga till fler servrar, reservservrar och blockkonton på sidan Servrar.",
  "setup.server.testing": "Testar…",
  "setup.server.testContinue": "Testa och fortsätt",
  "setup.storage.categoryNameRequired": "Ge kategorin ett namn.",
  "setup.storage.incomplete": "Mapp för ofullständiga",
  "setup.storage.complete": "Mapp för färdiga",
  "setup.storage.lead":
    "Gonzo kontrollerar att det kan skriva till båda mapparna och hur mycket utrymme de har. Kontrollen skapar eller skriver ingenting.",
  "setup.storage.checkFailed": "Det gick inte att kontrollera mapparna",
  "setup.storage.categories": "Kategorier",
  "setup.storage.categoriesLead":
    "En kategori lägger färdiga nedladdningar i en egen mapp. Appen som lägger till dina nedladdningar skickar sin egen, så lägg till de du använder, till exempel tv och movies.",
  "setup.storage.noCategory": "Ingen kategori ännu.",
  "setup.storage.category": "Kategori",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Mapp",
  "setup.apps.lead":
    "Andra verktyg når Gonzo via dess API. Lägg i verktyget till en nedladdningsklient med värdena nedan. Den här sidan märker det första anropet av sig själv.",
  "setup.apps.hostPort": "Värd och port",
  "setup.apps.apiKey": "API-nyckel",
  "setup.apps.showKey": "Visa API-nyckeln",
  "setup.apps.connected": "En klient är ansluten",
  "setup.apps.connectedBody":
    "{client} anropade API:et med den fullständiga API-nyckeln.",
  "setup.apps.waiting":
    "Väntar på det första anropet till API:et. Sidan märker det själv.",
  "setup.done.ready":
    "Du är redo att ladda ned. Allt här kan ändras senare under Inställningar.",
  "setup.done.readyNamed":
    "{username}, du är redo att ladda ned. Allt här kan ändras senare under Inställningar.",
  "setup.done.stepDone": "Klart",
  "setup.done.stepSkipped": "Hoppades över",
  "setup.done.stepNotDone": "Ej gjort",
  "setup.done.open": "Öppna översikten",
  "setup.account.exists": "Administratörskontot finns",
  "setup.account.signedInAs": "Du är inloggad som {username}.",
  "setup.account.body": "Nycklar hanteras under Inställningar, Användare.",
  "setup.title.account": "Ditt administratörskonto",
  "setup.title.server": "Lägg till din första Usenet-server",
  "setup.title.storage": "Kontrollera mapparna och lägg till kategorier",
  "setup.title.apps": "Anslut en app",
  "setup.title.done": "Allt är klart",
  "setup.main.free": "{size} ledigt",
  "setup.main.firstRun": "Första start",
  "setup.main.heading": "Konfigurera Gonzo på ungefär två minuter",
  "setup.main.intro":
    "Välj de protokoll du ska använda så guidar Gonzo dig genom vart och ett. Ta med en SABnzbd-konfiguration så fylls servrar, nycklar, kategorier och sökvägar i åt dig. Köer och historik importeras inte.",
  "setup.main.stateFolder": "Tillståndsmapp",
  "setup.main.step": "Steg {step} av {total}",
  "setup.main.skipSetup": "Hoppa över installationen",
  "setup.main.loading": "Läser in installationen…",
  "setup.pill.protocols": "Protokoll",
  "setup.apps.sab.title": "SABnzbd-API",
  "setup.apps.sab.lead":
    "För Usenet-nedladdningar. Välj SABnzbd som typ av nedladdningsklient och använd din fullständiga API-nyckel (den finns i panelen API-åtkomst under Inställningar).",
  "setup.apps.copy": "Kopiera {what}",
  "setup.apps.copied": "Kopierat",
  "setup.apps.copyFailed": "Det gick inte att kopiera",
  "setup.apps.qbit.title": "qBittorrent-API",
  "setup.apps.qbit.lead":
    "För torrents. Välj qBittorrent som typ av nedladdningsklient i det andra verktyget och ange de här värdena.",
  "setup.apps.qbit.off": "Det qBittorrent-kompatibla API:et är av.",
  "setup.apps.qbit.open": "Slå på det under Integrationer",
  "setup.apps.qbit.password":
    "Lösenord: en API-nyckel (huvudnyckel eller nyckel per app) eller lösenordet som angetts under Integrationer. Med en nyckel ignoreras användarnamnet.",
  "setup.title.protocols": "Välj vad du ska ladda ned",
  "setup.title.torrent": "Ställ in BitTorrent",
  "setup.title.debrid": "Lägg till ett debrid-konto",
  "setup.title.remote": "Lägg till en fjärrkälla",
  "setup.title.web": "Ställ in webbplatser",
  "setup.protocols.lead":
    "Välj varje protokoll du ska använda. Varje får ett eget steg och de andra ligger utanför. Du kan ställa in ett till senare från dess sida.",
  "setup.protocols.legend": "Protokoll",
  "setup.protocols.none":
    "Välj minst ett protokoll eller hoppa över det här steget.",
  "setup.protocols.hint.nzb":
    "NZB-filer som hämtas från din Usenet-leverantör.",
  "setup.protocols.hint.torrent":
    "Torrentfiler och magnetlänkar, med valfritt VPN eller proxy.",
  "setup.protocols.hint.debrid":
    "En debrid-tjänst hämtar torrents och värdlänkar åt dig.",
  "setup.protocols.hint.remote":
    "Filer på FTP-, SFTP-, WebDAV- eller S3-servrar.",
  "setup.protocols.hint.http": "Länkar till filer på webben.",
  "setup.protocol.ready": "Det här steget är klart",
  "setup.protocol.lead.torrent":
    "Välj varifrån torrenttrafiken lämnar datorn. Direkt visar din egen adress för andra peers; ett VPN-gränssnitt eller en SOCKS5-proxy döljer den. Indexerare och seedning finns på sidan BitTorrent. Fortsätt behåller det som visas här.",
  "setup.protocol.lead.debrid":
    "Lägg till API-token för en debrid-tjänst. Den lagras som en hemlighet och kan testas innan du fortsätter.",
  "setup.protocol.lead.remote":
    "Lägg till en FTP-, SFTP-, WebDAV- eller S3-plats. Gonzo listar filerna och laddar ned dem.",
  "setup.protocol.lead.web":
    "Webbfiler laddas ned utan inställningar. Lägg bara till en webbplats om den kräver en inloggningscookie eller ett huvud, eller fortsätt.",
} satisfies Record<keyof typeof setup, string>;
