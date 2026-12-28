// Messages of the setup area. Keys: setup.<component>.<name>, camelCase (docs/translations.md).
export const setup = {
  "setup.pill.account": "Account",
  "setup.pill.protocols": "Protocols",
  "setup.pill.storage": "Storage",
  "setup.pill.apps": "Apps",
  "setup.pill.done": "Done",
  "setup.loadFailed": "Could not load the setup",
  "setup.continue": "Continue",
  "setup.skipForNow": "Skip for now",
  "setup.server.import.title": "Coming from SABnzbd?",
  "setup.server.import.body":
    "Upload sabnzbd.ini to import every server with its credentials. You will see a preview before anything is saved.",
  "setup.server.import.upload": "Upload sabnzbd.ini",
  "setup.server.host": "Host",
  "setup.server.port": "Port",
  "setup.server.username": "Username",
  "setup.server.password": "Password",
  "setup.server.maxConns": "Max connections",
  "setup.server.maxConns.hint":
    "Your plan's limit; the tuner finds the best count",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Validate the certificate",
  "setup.server.added": "A server is added and tested",
  "setup.server.addedHint":
    "You can add more servers, fallbacks and block accounts on the Servers screen.",
  "setup.server.testing": "Testing…",
  "setup.server.testContinue": "Test and continue",
  "setup.storage.categoryNameRequired": "Give the category a name.",
  "setup.storage.incomplete": "Incomplete folder",
  "setup.storage.complete": "Complete folder",
  "setup.storage.lead":
    "Gonzo checks that it can write to both folders and how much room they have. Nothing is created or written by the check.",
  "setup.storage.checkFailed": "Could not check the folders",
  "setup.storage.categories": "Categories",
  "setup.storage.categoriesLead":
    "A category files finished downloads in its own folder. The app that adds your downloads sends its own, so add the ones you use, for example tv and movies.",
  "setup.storage.noCategory": "No category yet.",
  "setup.storage.category": "Category",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Folder",
  "setup.apps.lead":
    "Other tools reach Gonzo through its API. In the tool, add a download client with the values below. This page notices the first call by itself.",
  "setup.apps.sab.title": "SABnzbd API",
  "setup.apps.sab.lead":
    "For Usenet downloads. Choose SABnzbd as the download client type and use your Full API key (it is on the API access pane of Settings).",
  "setup.apps.copy": "Copy {what}",
  "setup.apps.copied": "Copied",
  "setup.apps.copyFailed": "Could not copy",
  "setup.apps.qbit.title": "qBittorrent API",
  "setup.apps.qbit.lead":
    "For torrents. Choose qBittorrent as the download client type in the other tool and enter these values.",
  "setup.apps.qbit.off": "The qBittorrent-compatible API is off.",
  "setup.apps.qbit.open": "Turn it on under Integrations",
  "setup.apps.qbit.password":
    "Password: an API key (main or per-app), or the password set under Integrations. With a key the user name is ignored.",
  "setup.apps.hostPort": "Host and port",
  "setup.apps.apiKey": "API key",
  "setup.apps.showKey": "Show the API key",
  "setup.apps.connected": "A client is connected",
  "setup.apps.connectedBody": "{client} called the API with the Full API key.",
  "setup.apps.waiting":
    "Waiting for the first call to the API. This page notices it by itself.",
  "setup.done.ready":
    "You are ready to download. Everything here can be changed later in Settings.",
  "setup.done.readyNamed":
    "{username}, you are ready to download. Everything here can be changed later in Settings.",
  "setup.done.stepDone": "Done",
  "setup.done.stepSkipped": "Skipped",
  "setup.done.stepNotDone": "Not done",
  "setup.done.open": "Open the dashboard",
  "setup.account.exists": "The administrator account exists",
  "setup.account.signedInAs": "You are signed in as {username}.",
  "setup.account.body": "Keys are managed under Settings, Users.",
  "setup.title.account": "Your administrator account",
  "setup.title.protocols": "Choose what you will download",
  "setup.title.torrent": "Set up BitTorrent",
  "setup.title.debrid": "Add a debrid account",
  "setup.title.remote": "Add a remote source",
  "setup.title.web": "Set up web sites",
  "setup.protocols.lead":
    "Pick every protocol you will use. Each one gets its own step and the others stay out of your way. You can set up another one later from its page.",
  "setup.protocols.legend": "Protocols",
  "setup.protocols.none": "Choose at least one protocol, or skip this step.",
  "setup.protocols.hint.nzb":
    "NZB files, downloaded from your Usenet provider.",
  "setup.protocols.hint.torrent":
    "Torrent files and magnet links, with an optional VPN or proxy.",
  "setup.protocols.hint.debrid":
    "A debrid service fetches torrents and hoster links for you.",
  "setup.protocols.hint.remote": "Files on FTP, SFTP, WebDAV or S3 servers.",
  "setup.protocols.hint.http": "Links to files on the web.",
  "setup.protocol.ready": "This step is done",
  "setup.protocol.lead.torrent":
    "Choose where torrent traffic leaves from. Direct shows your own address to peers; a VPN interface or a SOCKS5 proxy hides it. Indexers and seeding are on the BitTorrent page. Continue keeps what is shown here.",
  "setup.protocol.lead.debrid":
    "Add the API token of a debrid service. It is stored as a secret and can be tested before you continue.",
  "setup.protocol.lead.remote":
    "Add an FTP, SFTP, WebDAV or S3 location. Gonzo lists its files and downloads them.",
  "setup.protocol.lead.web":
    "Web files download without any setup. Add a site only when it needs a login cookie or a header, or continue.",
  "setup.title.server": "Add your first Usenet server",
  "setup.title.storage": "Check the folders and add categories",
  "setup.title.apps": "Connect an app",
  "setup.title.done": "You are all set",
  "setup.main.free": "{size} free",
  "setup.main.firstRun": "First run",
  "setup.main.heading": "Set up Gonzo in about two minutes",
  "setup.main.intro":
    "Choose the protocols you will use and Gonzo walks you through each one. Bring a SABnzbd config and servers, keys, categories and paths fill themselves in. Queues and history are not imported.",
  "setup.main.stateFolder": "State folder",
  "setup.main.step": "Step {step} of {total}",
  "setup.main.skipSetup": "Skip setup",
  "setup.main.loading": "Loading the setup…",
} as const;
