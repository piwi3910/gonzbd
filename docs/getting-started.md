# Getting started

This page takes you from nothing to a first download that Sonarr or Radarr
asked for.

## What you need

- A Usenet provider account: host, port, user name, password, and the number
  of connections your plan allows. Gonzo does not provide access to Usenet.
- A host that runs Docker (or Kubernetes, or a Linux machine you can build on).
  See [Docker](install-docker.md), [Kubernetes](install-kubernetes.md) and
  [standalone](install-standalone.md).
- Disk space for the downloads, on a local filesystem. Keep the incomplete and
  complete folders on one filesystem so publishing is an atomic rename.
- Optionally Sonarr, Radarr or another tool that speaks the SABnzbd API.

## First run

Start Gonzo as described in [Docker](install-docker.md) (the shortest path is
`docker run` or Compose), then open `http://localhost:8080`.

> **Images.**
> Release images are published to `ghcr.io/piwi3910/gonzo` for linux/amd64
> and linux/arm64: `latest` follows the newest release and a version tag such
> as `v0.1.0` pins one. To build the image yourself instead, run
> `docker build -t gonzo:local .` in a clone of the repository.

The first visit shows the **setup wizard**. It asks you to create the admin
account (the password needs at least 8 characters), then which protocols you
will use: Usenet, BitTorrent, Debrid, Remote sources and Web sites (one card each,
lit while it is on). Each one you
choose gets a step with the same form as its tab on Sources, so a BitTorrent-only or
debrid-only setup is never asked for a Usenet server. The wizard then checks the
download folders, offers categories and ends with the values to paste into
Sonarr and Radarr: the SABnzbd API, and the qBittorrent API when you chose
BitTorrent (host, port, URL base and user name, each with a copy button; the
password is an API key or the one set under **Settings, Integrations**). Coming
from SABnzbd? Upload `sabnzbd.ini` on the protocol step: it chooses Usenet before it
opens the import. **Import from another app** opens the same page without a choice, to
bring in NZBGet, qBittorrent, Transmission or JDownloader settings. Everything the wizard sets can be
changed later in **Settings** or on the protocol's tab of **Sources**.

## Add a Usenet server

1. Open **Servers** and add a server: host, port, TLS, user name and password.
2. Set the connection count to the allowance of your plan. It is a ceiling,
   not a target: Gonzo tunes the connections it really uses. Several entries
   on the same account can share one allowance.
3. Use **Test** to check the login. Add a second provider as a fallback if you
   have one, and set the priority levels.

## Connect an app through the SABnzbd API

Gonzo answers the SABnzbd API at `/api` and `/sabnzbd/api`, so an app that
supports SABnzbd as a download client works without a plugin.

1. In **Settings, Storage and categories** create a category per app, for example `tv`
   and `movies`.
2. In **Settings, API access** reveal and copy the **main API key**. (The
   NZB-only key can only add jobs; apps that read the queue and history need
   the main key.)
3. In the app, add a **SABnzbd** download client: host and port of Gonzo,
   the API key, and the category. Press Test.

Details for Sonarr and Radarr, including path mapping, are in
[Sonarr and Radarr](sonarr-radarr.md). Coming from SABnzbd? Import its
configuration first: [Moving from SABnzbd](sabnzbd-migration.md).

## Your first download

Add an NZB with the **Add** button in the UI, drop it (or a torrent, magnet or link file) into the watched folder,
or let the app send it. The job appears in the queue, downloads, is verified
and repaired with PAR2, extracted and published into the complete folder (or
the category's folder). Open the job to see its files, servers, log and the
reason when something waits or fails.

Next: [Using Gonzo](usage.md), [Configuration](configuration.md),
[Operations](operations.md).
