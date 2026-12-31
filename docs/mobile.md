# On the phone: install, share and add

Gonzo installs as an app (Settings, Phone and desktop app). Once it is installed it
appears in the share sheet, so a link or an NZB file reaches Add download in one tap.

The phone Overview has the same split as the desktop one ([Overview](usage.md#overview)): the speed and the queue, the active downloads by protocol and the volume of the last 24 hours by protocol first, then a section for each protocol in use with a few figures (Usenet: servers up, connections and article health; BitTorrent: peers, upload and ratio over every active torrent, and how many seed; Debrid: conversions and what the accounts delivered; web and remote files: transfers and sources). A section starts with the protocol's name, a link to its page, and the same state line as the sidebar ([Using Gonzo](usage.md#sources)); one in trouble is a link. The phone shows the same download speed as the desktop top bar and the browser tab, in your speed unit, which a screen reader says in full (see [Which speed is which](usage.md#which-speed-is-which)).

![The phone Overview: active downloads and volume by protocol, then a section for each protocol in use](assets/dashboard-protocols-phone.png)

The bottom bar has Overview, Downloads, History and More. More lists Sources (one item for the protocols, with a tab each for Usenet, BitTorrent, Debrid, Remote sources and Web sites in a row that scrolls sideways), Statistics, the Scheduler, Diagnostics, the Activity log and Settings; a protocol that is not set up is marked on its tab, and Sources has one warning mark when a protocol in use is in trouble ([Sources](usage.md#sources)).

## Share to Gonzo

Share a link, a text with links or an `.nzb` file from your browser or files app and
pick **Gonzo**. Add download opens with the item in place:

| What you share                                       | Where it lands                                           |
| ---------------------------------------------------- | -------------------------------------------------------- |
| One link (also a link at the end of the shared text) | The paste box of the Add download zone                   |
| Several links                                        | The **Link list**, one per line                          |
| An `.nzb` file                                       | The list of Add download                                 |
| A magnet link or a `.torrent` file                   | The paste box or the list of Add download, like any link |

The category is the one Add download chooses for anything else: the guess from the
name, or the default category. **Nothing is added until you confirm.** A shared link is
only put in its field; Gonzo does not fetch or check it until you press the button
there, and a shared file is checked for duplicates but not submitted. You must be signed
in: a share that arrives while you are signed out waits for the sign-in (ten minutes at
most).

### Where it works

The Web Share Target API is a manifest member, `share_target`. The W3C draft says a
target "receives data as a `POST` request" when files are involved, and MDN: "To accept
shared files, the HTTP method must be `POST`, the `enctype` must be `multipart/form-data`,
and a `files` entry defining the types of accepted files must be provided." MDN also says
"Your PWA can only act as a web share target if it has been installed." Browser support
(MDN browser compatibility data):

| Browser                                                        | Share target                               |
| -------------------------------------------------------------- | ------------------------------------------ |
| Chrome 89 and later (desktop), Chrome for Android 76 and later | Yes, once installed                        |
| Edge 89 and later                                              | Yes, once installed                        |
| Samsung Internet 12 and later                                  | Yes                                        |
| Firefox, Firefox for Android                                   | No: the member is parsed and has no effect |
| Safari on macOS and iOS                                        | No                                         |

Install first (Settings, Phone and desktop app, or the browser's install menu); the
browser registers the share target when it installs the app. A release that changes the
share target is picked up by the browser on its own; if Gonzo is missing from the share
sheet after an update, reinstall the app.

### How it works

The manifest sends the share as a `POST` to `share-target` under the app's address. The
service worker answers that request itself: it keeps the share in the browser's cache
for ten minutes, answers with a redirect (303) to the app, and the app reads the share
once, removes it and opens Add download. The Gonzo server has no route for shares and
never sees one. Without the service worker (a hard reload, a first visit) the browser
cannot deliver a share; open the app once and share again.

A web page can also send a form to `share-target`, as any site can post to any address.
The result is the same as a share you started: Add download opens filled in, and nothing
happens until you confirm it. Gonzo only reads a share in the top-level page (never in a
frame), only accepts `http`/`https` links and `.nzb` files, and keeps at most 20 files of
20 MiB and 64 KiB of text.

## Notifications with buttons

With push turned on for the installed app (Settings, Phone and desktop app), a notification can
carry buttons, so a job is fixed without opening Gonzo:

- **Job failed:** Retry and Open.
- **Job completed:** Open and Remove from history (the output files stay).
- **Queue paused** by hand or on a timer: Resume and Open.
- **Job held** for a password or a duplicate to check: Resume and Open. The other hold reasons (a
  full disk, a quota, an unwanted file, the health check) and a summary of several holds have Open
  only. After Resume the notification says the job was resumed.

A button works once, only on the device the push was sent to, and for 24 hours. The full list,
the hold reasons and how the buttons are made safe are in
[Notifications](notifications.md#buttons-on-web-push-notifications).

## iOS: the bookmarklet

iOS has no share target for web apps. Add this bookmarklet to Safari instead: it opens
Gonzo's Add download with the page you are on. Replace `https://gonzo.example` with the
address of your Gonzo (no trailing slash):

```text
javascript:(function(){window.open('https://gonzo.example/?add='+encodeURIComponent(location.href)+'#/add','_blank')})()
```

1. Bookmark any page in Safari, then edit the bookmark: set its name to "Add to Gonzo" and
   replace its address with the line above.
2. On a page with an NZB link, open the bookmark. Gonzo opens with the address in
   the paste box of Add download. You are already signed in there; press the button to add it.

The bookmarklet carries only the address of the page. It contains no API key and no
token, and Gonzo takes nothing from it that you do not see in Add download. For a link
to an NZB, long-press the link, choose Copy, and paste the address into the paste box of Add download
(or paste into the page with the keyboard shortcut on a desktop).

## Phone layout

On a phone (up to 600 px wide) Gonzo shows the bottom navigation, and every control
you tap (buttons, tabs, switches, checkboxes, rows' actions) is at least 44 by 44 px.
