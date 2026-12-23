# Torrent network, VPN and kill switch

A torrent is a peer-to-peer download, so the other side of every connection is a
stranger. This page explains what they see, how to keep torrent traffic on a VPN
or a proxy, what the kill switch does, and how the listening port works. The
settings are in Settings, Downloads, "Torrent network".

## What peers and trackers see

- **Peers** see the address the connection comes from, and the port the client
  listens on. With the default (no VPN or proxy chosen) that is the public
  address of the network gonzbd runs on.
- **Trackers** see the same address, plus the info hash of the torrent, the
  listening port and the client name (`gonzbd`). A magnet link or `.torrent` file
  can carry a passkey that ties your account at a private tracker to the address.
- **The file list of a magnet link** that you add through **Add download** is fetched
  before the job exists, so you can choose its files. That lookup is traffic like a
  download, to the trackers and peers (and the DHT) the magnet link names, with the same
  address, route and kill switch: with the path down nothing is sent, and the lookup asks
  for the file list only, never for a piece of any file. It ends as soon as the list is
  there, after 3 minutes, or when you close the dialog.
- **The DHT**, when it is on, publishes your address as a peer of the torrent.
- While a torrent downloads, gonzbd also **uploads** the pieces it already has to
  other peers; that is how the protocol works. You share data while you download.
- A VPN or a proxy changes the address they see to the address of that VPN or
  proxy. It does not make you anonymous, and it does not change what you share.

**Legal responsibility for what is downloaded and shared stays with you.** gonzbd
does not check what a torrent contains or whether you may have it, and nothing on
this page is legal advice. Binding torrent traffic to a VPN is a way to keep your
own address off the swarm, not a permission to download or share anything.

## The three routes

Settings, Downloads, "Torrent network" has a mode:

| Mode          | Where torrent traffic goes                                                                                                                    |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| **Direct**    | The default route of the machine or container. This is the default, and it exposes the address. The page says so in plain words.              |
| **Interface** | Only through one network interface, for example a WireGuard or OpenVPN device. Every torrent socket is bound to an address of that interface. |
| **SOCKS5**    | Only through a SOCKS5 proxy: `socks5://[user:password@]host:port`. The password is a secret: masked, not logged, sealed in a backup.          |

What each route binds and what it switches off:

| Part of the client                                        | Direct                                           | Interface                                                                           | SOCKS5                               |
| --------------------------------------------------------- | ------------------------------------------------ | ----------------------------------------------------------------------------------- | ------------------------------------ |
| Listening sockets (TCP and uTP, with the DHT)             | Every address                                    | The interface's address only; a family the interface has no address for is not used | **None.** No incoming connections    |
| Outgoing peer connections, TCP                            | Default route                                    | Dialed from the interface's address (gonzbd's own dialers)                          | Through the proxy                    |
| Outgoing peer connections, uTP                            | Default route                                    | Dialed from the interface's address                                                 | **Off.** SOCKS5 carries TCP only     |
| DHT                                                       | On                                               | On, on the interface's address; its bootstrap names are looked up from it           | **Off**                              |
| HTTP trackers                                             | Default route, outbound proxy and address policy | Dialed from the interface's address; names looked up from it                        | Through the proxy                    |
| UDP trackers                                              | Default route                                    | A socket bound to the interface's address (see the DNS note below)                  | **Off.** Only HTTP trackers are used |
| UPnP and NAT-PMP port mapping                             | Off, unless you switch it on                     | Off. The library would send it out of the default route                             | Off                                  |
| Web seeds, WebTorrent, local discovery, `xs`/`as` sources | Off (always)                                     | Off                                                                                 | Off                                  |

Notes:

- **Interface mode binds by address, not by device.** A socket bound to the
  address of `wg0` sends from that address. Whether the packets then leave through
  `wg0` is decided by the routing of the machine, so the VPN needs a route or a
  policy rule for that source address (the shared network namespace below does it
  without any rule). If the interface goes away or loses its address, gonzbd
  stops (the kill switch).
- **DNS in interface mode.** The names of HTTP trackers and of the DHT bootstrap
  nodes are looked up with queries sent from the interface's address. The names of
  UDP trackers are resolved by the system resolver, which gonzbd cannot bind: a
  lookup of that name can leave through the default route, and the packets to the
  tracker leave through the interface. In a container that shares the VPN's
  network namespace there is no other route, so nothing can leak.
- **Through SOCKS5 the address policy for trackers does not apply,** because the
  proxy opens the connection: a tracker address on the proxy's own network is
  reachable. Choose a proxy you trust with that.
- **Trackers you add or change follow the same rules.** A tracker added to a running
  torrent ([Usage](usage.md#torrents), Trackers tab) is asked through the same route as the
  torrent's own: the address policy and the outbound proxy on the direct route, the bound
  interface, or the SOCKS5 proxy. Over SOCKS5 a UDP tracker is listed with the error that it
  cannot be reached, as before. A tracker address can hold your passkey, so it is shown and
  logged with the passkey replaced.
- **Nothing listens in SOCKS5 mode,** so peers cannot connect to you, and the
  listening port setting has no effect. Downloading works with outgoing
  connections only, usually with fewer peers.

## The kill switch

With an interface or a proxy chosen, gonzbd looks at that path every 2 seconds, also
while no torrent runs, so that a queued torrent knows whether it may start (a proxy
is asked at most every 5 seconds, with a greeting and login check that contacts no
other host; with no path chosen nothing is looked at). The path is **down** when:

- the interface does not exist, is down, or has no usable address, or
- the proxy does not answer, is not a SOCKS5 proxy, or refuses the login, or
- the configuration is incomplete (no interface chosen, no proxy set).

When the path is down:

1. **The torrent client is closed at once**, with all its sockets: the listeners,
   the DHT, the tracker requests and every peer connection. Nothing is sent
   through the default route, because there is no client left to send it.
2. **Torrent jobs show "Paused: VPN or proxy down (reason)"** in the queue and on
   the job, and the Settings page shows "Kill switch active". The activity log
   gets one entry when the path goes down and one when it is back. The jobs stay
   where they are; the verified pieces were written to disk before the client
   closed.
3. **Torrent jobs that are queued do not start,** and do not take a download slot.
   Usenet, web file, remote and debrid downloads are not affected.

**It fails closed at start.** With a path configured and down, the client is not
started at all, also at the first torrent job after a restart. There is no moment
where it runs on the default route first.

**It resumes by itself.** When the path is back, the client starts again on the
interface's current address (a VPN reconnect often changes it) and the jobs
continue from their verified pieces. The resume is automatic on purpose: the
files are intact, a VPN that drops and returns is routine, and asking a person to
press resume would only leave the queue idle. If you want to stop torrents, pause
the job or switch the mode.

**Seeding follows the same path** (GONZBD-229). A finished torrent that seeds
([Usage](usage.md#seeding-finished-torrents)) lives in the same client: when the
kill switch closes it, the upload stops with it and nothing is sent over the default
route; when the path is back, or after a change of the mode, the interface, the
proxy or the port, the torrents that seed continue by themselves in the new client
from the files they have. The limits are checked again once they continue, so the
time spent with the path down counts towards a seed time limit.

A change of the mode, the interface, the proxy or the listening port restarts the
client at once, so a running torrent moves to the new route within a few seconds.

The kill switch cannot be stricter than the network it runs in. Between two looks
(2 seconds) the old path may be in a state gonzbd has not seen yet; binding to
the interface's address means a socket does not send from any other address, and
a container in the VPN's own network namespace has no other route at all, which is
the strongest set-up (below).

## The listening port and the reachability check

`torrent_listen_port` (1024 to 65535, default 51413, TCP and UDP) is the port the
client listens on while a torrent job runs. It is the same setting as in the
download settings. For peers to connect to you, that port must be reachable from
the internet: forward it on the router to the machine, publish it on the container
(`ports: ["51413:51413", "51413:51413/udp"]`), or, behind a VPN that gives you a
forwarded port, set `torrent_listen_port` to that port. Downloading also works
without incoming connections.

**The check** (the "Check port" button, `POST /api/v1/settings/torrent-network/check`)
is **local only. gonzbd calls no outside service,** by default or on a button,
so it cannot tell whether the port is open from the internet. It reports what it
can know:

- _listening_: the client runs and holds the port now;
- _free_: no torrent runs and the port can be bound on the address the client would use;
- _in use_: another program holds the port;
- _no listener_: the SOCKS5 mode has none;
- _path down_: the kill switch is active, so nothing is bound;
- how many **incoming peer connections** have been seen since gonzbd started. This
  is the only proof from outside there is: if peers connected to you, the port
  works. To test it from outside yourself, use a port-check service from another
  network while a torrent is running.

**UPnP and NAT-PMP** (a switch, off by default) let the client ask the router to
forward the port. They apply to the direct route only. Leave them off on a server:
the router decides who may open ports, and a VPN has its own way to forward one.

## Running gonzbd behind a VPN

The strongest set-up is to give gonzbd the **network namespace of a VPN
container**, so that it has no network other than the VPN. The kill switch of the
VPN container (the one of gluetun below blocks traffic outside the tunnel) and
gonzbd's own then back each other up. With a shared namespace _all_ of gonzbd's
traffic goes through the VPN: the news servers and indexers too. If you only want
torrents on the VPN, use the SOCKS5 mode against a proxy that sits in the VPN, or
the interface mode on a host that has a VPN interface with its own source-based
routing.

### Docker and compose

```yaml
services:
  vpn:
    image: qmcgaw/gluetun
    restart: unless-stopped
    cap_add: [NET_ADMIN]
    devices: ["/dev/net/tun:/dev/net/tun"]
    environment:
      VPN_SERVICE_PROVIDER: your-provider # see the gluetun wiki for the settings of yours
      VPN_TYPE: wireguard
      WIREGUARD_PRIVATE_KEY: ${WIREGUARD_PRIVATE_KEY}
      # A port the provider forwards to you, if it does: let it in here and
      # set torrent_listen_port to the same number.
      # FIREWALL_VPN_INPUT_PORTS: "51413"
    ports:
      - "8080:8080" # the web interface of gonzbd: published by the VPN container

  gonzbd:
    image: ghcr.io/piwi3910/gonzbd:latest
    restart: unless-stopped
    network_mode: "service:vpn" # no network of its own: the VPN container's
    depends_on: [vpn]
    user: "1000:1000"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    volumes:
      - /srv/gonzbd/config:/config
      - /srv/downloads:/downloads
```

The services that share a namespace cannot publish ports themselves, so the web
interface port goes on the `vpn` service. gonzbd then sees the tunnel device (for
gluetun `tun0`, or `wg0` for WireGuard) in its interface list. Choose it in
"Torrent network" with the mode **Interface**: torrent sockets are then also bound
to the tunnel's address, and the page shows the kill-switch state. The VPN
provider documents which settings it needs; the VPN container's page is the place
for them.

### TrueNAS

The same arrangement works as a custom app on TrueNAS releases that take a Docker
Compose YAML for a custom app: paste the two services above, change the paths to
datasets (the same mount as your other downloaders), and run gonzbd with the user
and group that own the download dataset. Two things differ:

- Publish the web interface port on the VPN service, not on gonzbd.
- Mounts and users follow the app's rules: the `/config` dataset must be writable
  by the user gonzbd runs as.

If your TrueNAS release only has the form-based custom app, which cannot share a
namespace with a second app, use one of these instead:

- the **SOCKS5** mode, against a SOCKS5 proxy that runs inside your VPN (many VPN
  providers offer one, or a SOCKS5 server can run next to a VPN client); or
- the **Interface** mode with the app on the host network and a WireGuard
  interface on the host that does not take over the default route. The host then
  needs a rule that sends traffic from the interface's address through the tunnel
  (`ip rule add from <wireguard address> table 100` and
  `ip route add default dev wg0 table 100`, for example from the `PostUp` lines of
  the tunnel). gonzbd binds the torrent sockets to that address, and the rule
  routes them. This is for people who know their routing; test it with a torrent
  and check which address a tracker or a peer sees.

gonzbd cannot test your VPN for you. After setting it up, add a torrent and check
which address your tracker or a peer sees, and test the kill switch by stopping
the VPN container: the torrents must show "Paused: VPN or proxy down".

## Status

`GET /api/v1/settings/torrent-network` returns the mode, the interface, the proxy
(password masked), the port, the interfaces of the machine with their addresses
and `status`: `state` is `direct` (no path configured: the default route is used and
the address is exposed), `up` or `down` (kill switch), with `reason` and `route`.
A torrent job in the queue has `held_by.kind` `network` while the path is down.
See [API](api.md#torrents).
