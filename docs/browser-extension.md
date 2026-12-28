# Browser extension

The Gonzo browser extension adds **Download with Gonzo** to the right-click
menu of links. It works in Chrome 120 or newer, Edge and other Chromium browsers
(Manifest V3) and in Firefox 142 or newer. Its texts are in English and Dutch and
follow the browser's language. It sends the link to your own Gonzo server through the
[native API](api.md); Gonzo fetches the NZB itself.

The extension is a separate download. It is built in CI from the `extension/`
folder of this repository and is **not** part of the Gonzo container image or
binary: the image still has no Node.js, and the extension adds no dependency to
Gonzo. A Gonzo server needs no change to work with it.

## Install

Until the store listings exist (see [Publishing to the stores](#publishing-to-the-stores)),
install a build from the [releases page](https://github.com/piwi3910/gonzo/releases)
or from the `browser-extension` artifact of a CI run:

- **Chrome, Edge, Brave:** unzip `chrome.zip`, open `chrome://extensions`,
  switch on developer mode, choose **Load unpacked** and pick the folder.
- **Firefox:** open `about:debugging#/runtime/this-firefox`, choose **Load
  Temporary Add-on** and pick `firefox.zip`. Firefox removes a temporary add-on
  when it closes; a permanent install needs the signed build from Firefox
  Add-ons.

## Set up

1. In Gonzo, get a key. Use the NZB key (it adds jobs and nothing else; it is
   shown on the Sonarr and Radarr page, see [Sonarr and Radarr](sonarr-radarr.md))
   or make a per-app key with the `add_only` scope under **Settings, API access,
   API keys per app** (it adds jobs and reads, which also lets the menu offer your
   categories). See [API keys per client](users.md#api-keys-per-client).
2. Open the extension's options (in Chrome, right-click the extension, **Options**).
   Enter the address of Gonzo, for example `https://gonzo.example.org`, and the key.
3. Choose **Save and test connection**. The browser asks for access to that one
   address; allow it. The extension then checks the connection and shows the
   result on the page and as a notification: connected, an unknown key, a key
   without the add scope, or an address that does not answer.

An NZB-only key cannot list categories, so with it the menu has no category
choice and links go to the default category. Use an add-only key to choose a
category from the menu.

## Use

- Right-click a link, choose **Download with Gonzo**, then a category (or
  **Default category**). The result is a browser notification.
- Select text that holds several links, right-click, choose **Download links in
  selection with Gonzo**. Only the selected text is read, and only the
  `http`, `https` and `magnet:` links in it are sent.
- **Magnet** and **.torrent** links are sent too. Gonzo answers them with "not
  supported yet" until it takes more than Usenet; the notification says so.

One link goes through the normal URL add endpoint (`POST /api/v1/jobs`); several
links (at most 100 at a time), magnet links and `.torrent` links go through
[`POST /api/v1/jobs/links`](usage.md). A link is fetched by Gonzo, so it needs to
be reachable from Gonzo; a link that only works with your browser's login to an
indexer does not (use the indexer's own API-key link).

### Catching downloads and magnet clicks (off by default)

In the options, three switches hand over what the browser would otherwise save
or open:

| Switch               | What it does                                                                  | Extra permission asked when switched on         |
| -------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------- |
| `.nzb` downloads     | An `.nzb` download is cancelled and its address sent to Gonzo.                | `downloads`                                     |
| `.torrent` downloads | The same for `.torrent` files. Gonzo downloads them as torrents.              | `downloads`                                     |
| Magnet link clicks   | A click on a `magnet:` link is sent to Gonzo instead of asking for a handler. | `scripting` and access to web pages (see below) |

If Gonzo does not take a downloaded file (wrong key, server down, a refusal),
the extension starts the download again for the browser, so the file is not lost.
A switch that is turned off gives its permission back.

## Permissions

Only three permissions are granted at install. Everything else is requested at
run time, when you switch the feature on, and only for what the feature needs.
There is no `<all_urls>` host permission and no `tabs`, `history`, `cookies`,
`webRequest` or `activeTab` permission.

| Permission                                                                     | When                                        | Why                                                                                                                                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `contextMenus`                                                                 | install                                     | The **Download with Gonzo** entries in the right-click menu.                                                                                                                                                                                                                                                                           |
| `storage`                                                                      | install                                     | Keeps the address, the key and the three switches in `storage.local`. Never `storage.sync`: the key stays on this device and is not copied to the browser vendor's cloud.                                                                                                                                                              |
| `notifications`                                                                | install                                     | Shows the result of a send and of the connection test.                                                                                                                                                                                                                                                                                 |
| Access to the address of Gonzo only (`https://host:port/*`)                    | when you save the address                   | Lets the extension call your Gonzo. Declared as `optional_host_permissions`, which the manifest lists as `http://*/*` and `https://*/*` only so that any address can be asked for; nothing is granted at install and the request names the one origin you typed. Changing the address gives the old origin back.                       |
| `downloads` (optional)                                                         | switching on `.nzb` or `.torrent` downloads | Sees that a download started, cancels it and starts it again if Gonzo refuses it.                                                                                                                                                                                                                                                      |
| `scripting` (optional) and access to `http://*/*` and `https://*/*` (optional) | switching on magnet link clicks             | A click on a page can only be seen from inside that page. A small script, registered only while the switch is on, looks at the target of a click and acts only if it is a `magnet:` link. It reads nothing else on the page and ignores clicks a page makes by script. Switching the option off removes the script and the permission. |

Nothing is read from a page unless you act: the link you right-click, the text
you select, the download you start or, with the magnet switch on, the magnet link
you click.

## What is sent where

The extension sends data **only to the Gonzo address you enter**, and to nobody
else: there is no developer server, no analytics, no crash reporting, no update
ping of its own and no remote code.

- To Gonzo: the link you chose (or the links in the text you selected), the
  category you chose, and your key in the `X-Api-Key` header. The connection test
  sends a harmless example address to the duplicate check, which stores nothing.
- Kept on your device in `storage.local`: the address, the key and the switches.
  The key is stored as text; it is protected by your browser profile, not
  encrypted by the extension.
- Use `https://` for Gonzo when it is not on your own network, because a key sent
  over `http://` can be read on the way (see [reverse proxy](reverse-proxy.md)).

A key with the NZB-only scope can only add jobs, so a stolen key cannot read or
change anything else.

## Build from source

The extension has its own `extension/package.json` and is built with Vite (as
`web/` is) and checked with oxlint, TypeScript and `scripts/checkdist.ts`, which checks both built folders the way a store review does (Manifest V3, messages in every locale, every named file present, icon sizes, known permissions only, no inline or remote scripts, no `eval`, and the Firefox id and data-collection declaration). It has no
runtime dependency.

```sh
cd extension
npm ci
npm test            # unit tests
npm run lint        # oxlint, tsc, a build and the check of dist/chrome and dist/firefox
npm run package     # dist/chrome.zip and dist/firefox.zip
npm run test:e2e    # loads the build into Chromium (npx playwright install chromium first)
```

`EXT_VERSION=v0.10.0 npm run package` stamps a release version. One source builds
both browsers; the manifest differs only where Manifest V3 still does:

- Chrome and Edge run the background code as a **service worker**
  (`background.service_worker`). Firefox does not support that key and runs an
  **event page** (`background.scripts`).
- Firefox needs `browser_specific_settings.gecko` (the add-on id, the first
  Firefox version that has `data_collection_permissions`, and that declaration,
  here `none`: nothing goes to the developer). Chrome gets none of it.

CI (`.github/workflows/extension.yml`) runs the tests, lint (with the check of the built folders) and
the end-to-end test on every change under `extension/`, and uploads
`chrome.zip` and `firefox.zip` as the `browser-extension` artifact. The release
workflow builds them again from the tag and attaches both to the GitHub release.

## Publishing to the stores

The release build and the packages are automated; **publishing is a manual step
that needs accounts only the project owner can create.** Nothing is published
by CI.

### Chrome Web Store (also installs in Edge and other Chromium browsers)

1. Register a developer account at the Chrome Web Store developer dashboard
   (one-time fee, a verified email, two-step sign-in).
2. Create a new item and upload `chrome.zip` from the release.
3. Fill in the listing (texts below), upload at least one 1280x800 or 640x400
   screenshot of the options page and the context menu, and the 128 px icon.
4. On the **Privacy** tab give the single purpose, justify each permission with
   the table above, state that the extension does not sell or transfer user data,
   and add the privacy statement below.
5. Submit for review. Later releases: upload the new zip as a new version.
   Microsoft Edge Add-ons accepts the same `chrome.zip` through its own partner
   account if you want a listing there too.

### Firefox Add-ons (AMO)

1. Create an account at addons.mozilla.org and open the Developer Hub.
2. Submit a new add-on, choose **On this site** (listed), and upload
   `firefox.zip`. The add-on id `gonzo-extension@piwi3910.github.io` is in the
   manifest; keep it for every version.
3. The build is not minified, but AMO asks for the source of bundled code: upload
   a source zip of the repository (`git archive`) and note that the build is
   `cd extension && npm ci && npm run package`.
4. Fill in the listing and the privacy statement, then submit. Signing and
   review are done by Mozilla; the signed file is what users install.

### Listing texts

**English**

- Name: Download with Gonzo
- Summary: Send NZB links to your own Gonzo server from the right-click menu.
- Description: Right-click a link and choose Download with Gonzo, with a choice of
  category. Select text with several links to send them all. Optionally catch
  .nzb downloads and magnet clicks. Needs a Gonzo server of your own (a
  self-hosted Usenet downloader) and the NZB key or an add-only API key. The
  extension talks only to the address you enter. No tracking, no analytics.

**Nederlands**

- Naam: Downloaden met Gonzo
- Samenvatting: Stuur NZB-links vanuit het rechtsklikmenu naar je eigen Gonzo-server.
- Beschrijving: Klik met rechts op een link en kies Downloaden met Gonzo, met een
  keuze uit categorieën. Selecteer tekst met meerdere links om ze allemaal te
  versturen. Optioneel worden .nzb-downloads en klikken op magnetlinks onderschept.
  Je hebt een eigen Gonzo-server nodig (een zelf gehoste Usenet-downloader) en een
  alleen-NZB-sleutel of toevoeg-sleutel. De extensie praat alleen met het adres dat
  je invult. Geen tracking, geen analyse.

### Privacy statement

**English:** The extension does not collect, store or transmit data to the
developer or to any third party. It sends links you choose, the category you
choose and your Gonzo API key to the Gonzo server address that you enter, and
to no other address. The address, the key and your settings are stored on your
device (`storage.local`) and are never synced. The extension reads no page content
except the link you right-click, the text you select, the download you start (when
download catching is on) or the magnet link you click (when magnet catching is
on). It uses no analytics, no advertising and no remote code.

**Nederlands:** De extensie verzamelt, bewaart of verstuurt geen gegevens naar de
ontwikkelaar of een derde partij. Ze stuurt links die jij kiest, de gekozen
categorie en je Gonzo-API-sleutel naar het Gonzo-serveradres dat je invult, en
naar geen enkel ander adres. Het adres, de sleutel en je instellingen staan op je
eigen apparaat (`storage.local`) en worden nooit gesynchroniseerd. De extensie leest
geen pagina-inhoud behalve de link waarop je rechtsklikt, de tekst die je selecteert,
de download die je start (als het onderscheppen van downloads aan staat) of de
magnetlink waarop je klikt (als het onderscheppen van magnetlinks aan staat). Er is
geen analyse, geen advertentie en geen code die van buiten wordt geladen.
