import type { setup } from "../en/setup.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSetup = {
  "setup.pill.account": "Account",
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
    "Gonzo controleert of het naar beide mappen kan schrijven en hoeveel ruimte er is. De controle maakt of schrijft niets.",
  "setup.storage.checkFailed": "De mappen konden niet worden gecontroleerd",
  "setup.storage.categories": "Categorieën",
  "setup.storage.categoriesLead":
    "Een categorie legt voltooide downloads in een eigen map. De app die je downloads toevoegt stuurt zijn eigen categorieën mee, dus voeg de categorieën toe die je gebruikt, bijvoorbeeld tv en films.",
  "setup.storage.noCategory": "Nog geen categorie.",
  "setup.storage.category": "Categorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Map",
  "setup.apps.lead":
    "Andere tools bereiken Gonzo via de API. Voeg in die tool een downloadclient toe met de waarden hieronder. Deze pagina merkt de eerste aanroep zelf op.",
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
  "setup.account.signedInAs": "Je bent ingelogd als {username}.",
  "setup.account.body": "Sleutels beheer je onder Instellingen, Gebruikers.",
  "setup.title.account": "Je beheerdersaccount",
  "setup.title.server": "Voeg je eerste Usenet-server toe",
  "setup.title.storage": "Controleer de mappen en voeg categorieën toe",
  "setup.title.apps": "Koppel een app",
  "setup.title.done": "Alles is klaar",
  "setup.main.free": "{size} vrij",
  "setup.main.firstRun": "Eerste start",
  "setup.main.heading": "Stel Gonzo in in ongeveer twee minuten",
  "setup.main.intro":
    "Kies de protocollen die je gaat gebruiken en Gonzo loopt ze één voor één met je door. Neem een SABnzbd-configuratie mee en servers, sleutels, categorieën en paden vullen zichzelf in. Wachtrijen en geschiedenis worden niet geïmporteerd.",
  "setup.main.stateFolder": "Statusmap",
  "setup.main.step": "Stap {step} van {total}",
  "setup.main.skipSetup": "Installatie overslaan",
  "setup.main.loading": "Installatie laden…",
  "setup.pill.protocols": "Protocollen",
  "setup.apps.sab.title": "SABnzbd-API",
  "setup.apps.sab.lead":
    "Voor Usenet-downloads. Kies SABnzbd als type downloadclient en gebruik je volledige API-sleutel (die staat op het tabblad API-toegang van de instellingen).",
  "setup.apps.copy": "{what} kopiëren",
  "setup.apps.copied": "Gekopieerd",
  "setup.apps.copyFailed": "Kopiëren is niet gelukt",
  "setup.apps.qbit.title": "qBittorrent-API",
  "setup.apps.qbit.lead":
    "Voor torrents. Kies in de andere tool qBittorrent als type downloadclient en vul deze waarden in.",
  "setup.apps.qbit.off": "De qBittorrent-compatibele API staat uit.",
  "setup.apps.qbit.open": "Zet hem aan onder Integraties",
  "setup.apps.qbit.password":
    "Wachtwoord: een API-sleutel (hoofdsleutel of sleutel per app), of het wachtwoord dat onder Integraties is ingesteld. Bij een sleutel wordt de gebruikersnaam genegeerd.",
  "setup.title.protocols": "Kies wat je gaat downloaden",
  "setup.title.torrent": "BitTorrent instellen",
  "setup.title.debrid": "Een debrid-account toevoegen",
  "setup.title.remote": "Een externe bron toevoegen",
  "setup.title.web": "Websites instellen",
  "setup.protocols.lead":
    "Kies elk protocol dat je gaat gebruiken. Elk krijgt een eigen stap en de andere blijven uit de weg. Je kunt later een ander instellen vanaf de pagina ervan.",
  "setup.protocols.legend": "Protocollen",
  "setup.protocols.none": "Kies minstens één protocol, of sla deze stap over.",
  "setup.protocols.hint.nzb":
    "NZB-bestanden, gedownload van je Usenet-provider.",
  "setup.protocols.hint.torrent":
    "Torrentbestanden en magneetlinks, met optioneel een vpn of proxy.",
  "setup.protocols.hint.debrid":
    "Een debrid-dienst haalt torrents en hosterlinks voor je op.",
  "setup.protocols.hint.remote":
    "Bestanden op FTP-, SFTP-, WebDAV- of S3-servers.",
  "setup.protocols.hint.http": "Links naar bestanden op het web.",
  "setup.protocol.ready": "Deze stap is klaar",
  "setup.protocol.lead.torrent":
    "Kies waar het torrentverkeer vertrekt. Direct toont je eigen adres aan peers; een vpn-interface of een SOCKS5-proxy verbergt het. Indexers en seeden staan op de pagina BitTorrent. Doorgaan behoudt wat hier staat.",
  "setup.protocol.lead.debrid":
    "Voeg de API-token van een debrid-dienst toe. Hij wordt als geheim opgeslagen en je kunt hem testen voordat je verdergaat.",
  "setup.protocol.lead.remote":
    "Voeg een FTP-, SFTP-, WebDAV- of S3-locatie toe. Gonzo toont de bestanden en downloadt ze.",
  "setup.protocol.lead.web":
    "Webbestanden downloaden zonder instelling. Voeg alleen een site toe als die een inlogcookie of een header nodig heeft, of ga verder.",
} satisfies Record<keyof typeof setup, string>;
