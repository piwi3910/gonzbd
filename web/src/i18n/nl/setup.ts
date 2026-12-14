import type { setup } from "../en/setup.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSetup = {
  "setup.pill.account": "Account",
  "setup.pill.server": "Server",
  "setup.pill.storage": "Opslag",
  "setup.pill.apps": "Apps",
  "setup.pill.done": "Klaar",
  "setup.loadFailed": "De installatie kon niet worden geladen",
  "setup.continue": "Doorgaan",
  "setup.skipForNow": "Nu overslaan",
  "setup.server.import.title": "Kom je van SABnzbd?",
  "setup.server.import.body":
    "Upload sabnzbd.ini om elke server met zijn inloggegevens te importeren. Je ziet een voorbeeld voordat er iets wordt opgeslagen.",
  "setup.server.import.upload": "sabnzbd.ini uploaden",
  "setup.server.host": "Host",
  "setup.server.port": "Poort",
  "setup.server.username": "Gebruikersnaam",
  "setup.server.password": "Wachtwoord",
  "setup.server.maxConns": "Maximaal aantal verbindingen",
  "setup.server.maxConns.hint":
    "De limiet van je abonnement; de tuner zoekt zelf het beste aantal",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Het certificaat controleren",
  "setup.server.added": "Er is een server toegevoegd en getest",
  "setup.server.addedHint":
    "Je kunt meer servers, back-upservers en blokaccounts toevoegen op het scherm Servers.",
  "setup.server.testing": "Testen…",
  "setup.server.testContinue": "Testen en doorgaan",
  "setup.storage.categoryNameRequired": "Geef de categorie een naam.",
  "setup.storage.incomplete": "Map voor onvolledige downloads",
  "setup.storage.complete": "Map voor voltooide downloads",
  "setup.storage.lead":
    "gonzbd controleert of het naar beide mappen kan schrijven en hoeveel ruimte er is. De controle maakt of schrijft niets.",
  "setup.storage.checkFailed": "De mappen konden niet worden gecontroleerd",
  "setup.storage.categories": "Categorieën",
  "setup.storage.categoriesLead":
    "Een categorie legt voltooide downloads in een eigen map. De app die je downloads toevoegt stuurt zijn eigen categorieën mee, dus voeg de categorieën toe die je gebruikt, bijvoorbeeld tv en films.",
  "setup.storage.noCategory": "Nog geen categorie.",
  "setup.storage.category": "Categorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Map",
  "setup.apps.lead":
    "Andere tools bereiken gonzbd via de API. Voeg in die tool een downloadclient toe met dit adres en je volledige API-sleutel (die staat op het tabblad API-toegang van de instellingen). Kies in de andere tool SABnzbd als type downloadclient.",
  "setup.apps.hostPort": "Host en poort",
  "setup.apps.apiKey": "API-sleutel",
  "setup.apps.showKey": "De API-sleutel tonen",
  "setup.apps.connected": "Er is een client verbonden",
  "setup.apps.connectedBody":
    "{client} heeft de API aangeroepen met de volledige API-sleutel.",
  "setup.apps.waiting":
    "Wachten op de eerste aanroep van de API. Deze pagina merkt dat vanzelf.",
  "setup.done.ready":
    "Je kunt beginnen met downloaden. Alles hier kun je later aanpassen in de instellingen.",
  "setup.done.readyNamed":
    "{username}, je kunt beginnen met downloaden. Alles hier kun je later aanpassen in de instellingen.",
  "setup.done.stepDone": "Klaar",
  "setup.done.stepSkipped": "Overgeslagen",
  "setup.done.stepNotDone": "Niet gedaan",
  "setup.done.open": "Naar het dashboard",
  "setup.account.exists": "Het beheerdersaccount bestaat",
  "setup.account.signedInAs": "Je bent ingelogd als {username}. ",
  "setup.account.body":
    "{signedIn}Sleutels beheer je onder Instellingen, Gebruikers.",
  "setup.title.account": "Je beheerdersaccount",
  "setup.title.server": "Voeg je eerste Usenet-server toe",
  "setup.title.storage": "Controleer de mappen en voeg categorieën toe",
  "setup.title.apps": "Koppel een app",
  "setup.title.done": "Alles is klaar",
  "setup.main.free": "{size} vrij",
  "setup.main.firstRun": "Eerste start",
  "setup.main.heading": "Stel gonzbd in in ongeveer twee minuten",
  "setup.main.intro":
    "Neem een SABnzbd-configuratie mee en het grootste deel vult zichzelf in: servers, sleutels, categorieën en paden. Wachtrijen en geschiedenis worden niet geïmporteerd.",
  "setup.main.stateFolder": "Statusmap",
  "setup.main.step": "Stap {step} van {total}",
  "setup.main.skipSetup": "Installatie overslaan",
  "setup.main.loading": "Installatie laden…",
} satisfies Record<keyof typeof setup, string>;
