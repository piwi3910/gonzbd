import type { setup } from "../en/setup.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svSetup = {
  "setup.pill.account": "Konto",
  "setup.pill.server": "Server",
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
    "gonzbd kontrollerar att det kan skriva till båda mapparna och hur mycket utrymme de har. Kontrollen skapar eller skriver ingenting.",
  "setup.storage.checkFailed": "Det gick inte att kontrollera mapparna",
  "setup.storage.categories": "Kategorier",
  "setup.storage.categoriesLead":
    "En kategori lägger färdiga nedladdningar i en egen mapp. Appen som lägger till dina nedladdningar skickar sin egen, så lägg till de du använder, till exempel tv och movies.",
  "setup.storage.noCategory": "Ingen kategori ännu.",
  "setup.storage.category": "Kategori",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Mapp",
  "setup.apps.lead":
    "Andra verktyg når gonzbd via dess API. Lägg i verktyget till en nedladdningsklient med den här adressen och din fullständiga API-nyckel (den finns i panelen API-åtkomst under Inställningar). Välj SABnzbd som typ av nedladdningsklient i det andra verktyget.",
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
  "setup.main.heading": "Konfigurera gonzbd på ungefär två minuter",
  "setup.main.intro":
    "Ta med en SABnzbd-konfiguration så fylls det mesta i åt dig: servrar, nycklar, kategorier och sökvägar. Köer och historik importeras inte.",
  "setup.main.stateFolder": "Tillståndsmapp",
  "setup.main.step": "Steg {step} av {total}",
  "setup.main.skipSetup": "Hoppa över installationen",
  "setup.main.loading": "Läser in installationen…",
} satisfies Record<keyof typeof setup, string>;
