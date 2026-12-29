# Torrent network, VPN and kill switch

A torrent is a peer-to-peer download, so the other side of every connection is a
stranger. This page explains what they see, how to keep torrent traffic on a VPN
or a proxy, what the kill switch does, and how the listening port works. The
settings are on the BitTorrent tab of Sources, "Torrent network".

## What peers and trackers see

- **Peers** see the address the connection comes from, and the port the client
  listens on. With the default (no VPN or proxy chosen) that is the public
  address of the network Gonzo runs on.
- **Trackers** see the same address, plus the info hash of the torrent, the
  listening port and the client name (`gonzo`). A magnet link or `.torrent` file
  can carry a passkey that ties your account at a private tracker to the address.
- **The file list of a magnet link** that you add through **Add download** is fetched
  before the job exists, so you can choose its files. That lookup is traffic like a
  download, to the trackers and peers (and the DHT) the magnet link names, with the same
  address, route and kill switch: with the path down nothing is sent, and the lookup asks
  for the file list only, never for a piece of any file. It ends as soon as the list is
  there, after 3 minutes, or when you close the dialog.
- **Name lookups** of the torrent client are not sent to the custom DNS servers of Settings, Network
  (`dns_servers`). With an interface chosen the client resolves names from that interface's address, and
  with a SOCKS5 proxy the proxy resolves them; the DNS servers you set for Gonzo's other connections are
  never asked for torrent traffic, so no lookup leaves the chosen path.
- The **IPv6 switch** of Settings, Network (`ipv6`) does not apply to the torrent client either; it follows
  the interface and SOCKS5 choice on this page.
- **The DHT**, when it is on, publishes your address as a peer of the torrent.
- While a torrent downloads, Gonzo also **uploads** the pieces it already has to
  other peers; that is how the protocol works. You share data while you download.
- A VPN or a proxy changes the address they see to the address of that VPN or
  proxy. It does not make you anonymous, and it does not change what you share.

**Legal responsibility for what is downloaded and shared stays with you.** Gonzo
does not check what a torrent contains or whether you may have it, and nothing on
this page is legal advice. Binding torrent traffic to a VPN is a way to keep your
own address off the swarm, not a permission to download or share anything.

## The three routes

The BitTorrent tab of Sources, "Torrent network" has a mode:

| Mode          | Where torrent traffic goes                                                                                                                    |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| **Direct**    | The default route of the machine or container. This is the default, and it exposes the address. The page says so in plain words.              |
| **Interface** | Only through one network interface, for example a WireGuard or OpenVPN device. Every torrent socket is bound to an address of that interface. |
| **SOCKS5**    | Only through a SOCKS5 proxy: `socks5://[user:password@]host:port`. The password is a secret: masked, not logged, sealed in a backup.          |

What each route binds and what it switches off:

| Part of the client                                        | Direct                                           | Interface                                                                           | SOCKS5                               |
| --------------------------------------------------------- | ------------------------------------------------ | ----------------------------------------------------------------------------------- | ------------------------------------ |
| Listening sockets (TCP and uTP, with the DHT)             | Every address                                    | The interface's address only; a family the interface has no address for is not used | **None.** No incoming connections    |
| Outgoing peer connections, TCP                            | Default route                                    | Dialed from the interface's address (Gonzo's own dialers)                           | Through the proxy                    |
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
  without any rule). If the interface goes away or loses its address, Gonzo
  stops (the kill switch).
- **DNS in interface mode.** The names of HTTP trackers and of the DHT bootstrap
  nodes are looked up with queries sent from the interface's address. The names of
  UDP trackers are resolved by the system resolver, which Gonzo cannot bind: a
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

With an interface or a proxy chosen, Gonzo looks at that path every 2 seconds, also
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
   gets one entry when the path goes down and one when it is back (`torrent.killswitch` with `params.state` `down` or `up`,
   and a `reason` code when down); a path that stays down adds nothing, and the event goes to the notification channels
   that tick **Torrent kill switch** ([Notifications](notifications.md#events)). The jobs stay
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
(2 seconds) the old path may be in a state Gonzo has not seen yet; binding to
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

In a container, set `GONZO_TORRENT_PORT` to the port the mapping publishes (a container cannot see
its own mapping): Gonzo then listens on that port, ignores the stored setting, and the Listening port field
is read-only with a note that the container environment sets it. Publish the same number on both sides of
the mapping, TCP and UDP:

```yaml
environment:
  GONZO_TORRENT_PORT: "51413"
ports:
  - "51413:51413"
  - "51413:51413/udp"
```

A value that is not a port from 1024 to 65535 stops startup with a message naming the variable.

**The check** (the "Check port" button, `POST /api/v1/settings/torrent-network/check`)
is **local only. It calls no outside service,** so it cannot tell whether the
port is open from the internet (for that, use [the test from the internet](#test-from-the-internet)
below). It reports what it can know:

- _listening_: the client runs and holds the port now;
- _free_: no torrent runs and the port can be bound on the address the client would use;
- _in use_: another program holds the port;
- _no listener_: the SOCKS5 mode has none;
- _path down_: the kill switch is active, so nothing is bound;
- how many **incoming peer connections** have been seen since Gonzo started. This
  is the proof that needs no outside service: if peers connected to you, the port
  works.

### Test from the internet

The "Test from the internet" button asks an outside service to connect back to your
listening port and tells you whether it got through: **open**, **closed** or
**could not be tested**, with the public address the service tested. It is
**optional, off by default and runs only when you press the button**: Gonzo never
tests by itself, on a schedule or at start-up.

What it contacts. One HTTP request to the service named in "Port test service" (the
setting `torrent_port_check_url`, with `{port}` where the port goes). The default is
`https://ifconfig.co/port/{port}`, which answers `{"ip": "...", "port": 51413,
"reachable": true}`: it connects to the port on the address the request came from
and says whether it succeeded. Gonzo reads the answer strictly. Anything else (another
format, another port, an HTTP error, a redirect, no answer within 15 seconds) is
shown as "could not be tested" with the reason, never as open or closed.

What it reveals. The service sees your public address (the one the request leaves
from, which is the address peers see) and the port, and tries to connect to them. It
learns that this address runs something on a torrent port, which is what peers
and trackers learn as well. Gonzo sends no name, key, torrent or other detail, and
logs only the address and the result. The first time you press the button, and again
whenever you change the service, a notice names the service's host and what it learns;
nothing is sent until you confirm. The confirmation is stored (`torrent_port_check_confirmed`,
the confirmed host).

Where it leaves from. The request goes out the way torrent traffic does: from the
address of the bound interface in interface mode, by the default route in direct mode,
under the same address policy and outbound HTTP proxy as tracker requests. So it tests
the address peers see, not the one the browser has.

When it does not run. The torrent client must be running and holding the port, so
start a torrent first (Gonzo does not open the port just for the test). In SOCKS5
mode nothing listens and the button is off. While the kill switch holds the torrents
back (the path is down) the test is refused with the reason. In all three cases nothing
is sent.

To change the service, enter another address in "Port test service" (any service that
answers the same JSON for the requesting address, with `{port}` in the address; leave it
empty for the default) and save; you confirm the new host on the next press. To not use
the test, do not press the button: nothing else calls it. You can also test with a
port-check service from another network by yourself while a torrent is running.

**UPnP and NAT-PMP** (a switch, off by default) let the client ask the router to
forward the port. They apply to the direct route only. Leave them off on a server:
the router decides who may open ports, and a VPN has its own way to forward one.

## Checking the trackers of your torrents

`POST /api/v1/diagnostics/trackers/check` (admin scope) tells you which trackers of the torrents that
are in the client right now (downloading or seeding) answer, and `GET /api/v1/diagnostics/trackers`
(read scope) returns the result of the last check without sending anything.

The tracker addresses of those torrents are grouped by scheme, host and port, and each group is tried
once: an HTTP or HTTPS tracker gets a `HEAD` request to the root of its host (any HTTP answer counts as
reachable, so a tracker that answers "not found" to the root is fine), a UDP tracker gets the connect
request of BEP 15. The result of a host is `reachable`, `timed_out`, `refused`, `unresolved`, `failed`
(for example a TLS error, or an address the address policy refuses) or `not_checkable`. The result lists
the host, the port, the scheme and the number of torrents that name it, with the hosts that do not answer
first. The announce path and its query, where a private tracker keeps your passkey, are never sent,
kept or shown, and a tracker address that is not an `http`, `https` or `udp` address with a usable port
is ignored (a `.torrent` file or a magnet link can name anything).

The tries leave the way the client's tracker requests leave, never by another route:

- **Interface:** bound to the interface's address; a family the interface has no address for is not
  used, and nothing falls back to the default route.
- **SOCKS5:** through the proxy, which resolves the tracker's name. UDP trackers are `not_checkable`
  there, as the client does not use them on that route either.
- **Direct:** the default route (and the outbound HTTP proxy for HTTP trackers), as the client does.

While the kill switch holds (the path is down, or has not been looked at yet) nothing is sent: the answer
is `state` `skipped` with the reason `path_down` and the `mode` of the path. A check tries at most 8 hosts
at a time, gives each 8 seconds and looks at most 64 hosts (`unchecked` counts the rest). The result is
kept: a new check within 30 seconds of the last one that sent something answers the kept result with
`cached` true, so pressing the button repeatedly does not call the trackers repeatedly.

## Checking the torrent path for a DNS leak

`GET /api/v1/diagnostics/dns-leak` (read scope) answers whether the name lookups of the torrent client
leave the way its other traffic does. It is a local check: Gonzo reads the resolver list of the machine
(`/etc/resolv.conf`) and asks the kernel through which interface a packet to each resolver would leave
(the question `ip route get <resolver> from <address>` answers, routing rules included). Nothing is sent
to the resolvers, and no outside service is contacted, so there is no button to confirm and no address
to name. A test that asks an outside service what resolver it saw is a different thing; Gonzo's only
such test is the [port test](#test-from-the-internet), and it needs your confirmation.

- **Direct** mode has no torrent path to leak from: the state is `not_applicable`, not `ok`.
- **Interface** mode lists each resolver twice, for the two ways the client looks names up: `bound` (the
  names of HTTP trackers and of the DHT bootstrap nodes, asked from the interface's address) and
  `system` (the names of UDP trackers, asked by the system resolver, which Gonzo cannot bind). A resolver
  whose packets leave by the torrent interface is `ok` (`on_interface`); one reached by another
  interface is a `leak` (`other_interface`, with `via` naming that interface). It is `unknown` where
  it cannot be told from here: a resolver on this machine (`loopback_stub`, as systemd-resolved or
  dnsmasq: where the stub asks is its own business), a resolver with no route (`no_route`), one of the
  other IP family than the bound address (`family_mismatch`), or a platform that cannot answer the
  routing question (`unsupported`; only Linux can). The state of the whole is the worst of them.
- **SOCKS5** mode: the proxy resolves every name, so no resolver of the machine is asked (`proxy`,
  `ok`). A proxy named by a name, not an address, has that name looked up by the system resolver
  (`proxy_name`, `unknown`).
- While the path is down (the kill switch holds) the state is `unknown` with the reason `path_down`
  and the `mode` of the path, and nothing is looked at.

The names are looked up by the resolvers of the machine. A custom DNS server set for Gonzo's own
connections does not apply to torrent lookups: the torrent client keeps to the route you chose and does
not use it. The result is not kept: every call looks again, and it is cheap. Every state, reason and
use is a code (the web app words them); the only free values are the resolver addresses and interface
names.

## Running Gonzo behind a VPN

The strongest set-up is to give Gonzo the **network namespace of a VPN
container**, so that it has no network other than the VPN. The kill switch of the
VPN container (the one of gluetun below blocks traffic outside the tunnel) and
Gonzo's own then back each other up. With a shared namespace _all_ of Gonzo's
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
      - "8080:8080" # the web interface of gonzo: published by the VPN container

  gonzo:
    image: ghcr.io/piwi3910/gonzo:latest
    restart: unless-stopped
    network_mode: "service:vpn" # no network of its own: the VPN container's
    depends_on: [vpn]
    user: "1000:1000"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    volumes:
      - /srv/gonzo/config:/config
      - /srv/downloads:/downloads
```

The services that share a namespace cannot publish ports themselves, so the web
interface port goes on the `vpn` service. Gonzo then sees the tunnel device (for
gluetun `tun0`, or `wg0` for WireGuard) in its interface list. Choose it in
"Torrent network" with the mode **Interface**: torrent sockets are then also bound
to the tunnel's address, and the page shows the kill-switch state. The VPN
provider documents which settings it needs; the VPN container's page is the place
for them.

### TrueNAS

The same arrangement works as a custom app on TrueNAS releases that take a Docker
Compose YAML for a custom app: paste the two services above, change the paths to
datasets (the same mount as your other downloaders), and run Gonzo with the user
and group that own the download dataset. Two things differ:

- Publish the web interface port on the VPN service, not on Gonzo.
- Mounts and users follow the app's rules: the `/config` dataset must be writable
  by the user Gonzo runs as.
- Set the environment variable `GONZO_TORRENT_PORT` to the port you publish (for
  example `51413`) and publish that port on both sides, TCP and UDP (`51413:51413`
  and `51413:51413/udp`; in the form-based app, add the port twice with the same
  container and node port, once per protocol).

If your TrueNAS release only has the form-based custom app, which cannot share a
namespace with a second app, use one of these instead:

- the **SOCKS5** mode, against a SOCKS5 proxy that runs inside your VPN (many VPN
  providers offer one, or a SOCKS5 server can run next to a VPN client); or
- the **Interface** mode with the app on the host network and a WireGuard
  interface on the host that does not take over the default route. The host then
  needs a rule that sends traffic from the interface's address through the tunnel
  (`ip rule add from <wireguard address> table 100` and
  `ip route add default dev wg0 table 100`, for example from the `PostUp` lines of
  the tunnel). Gonzo binds the torrent sockets to that address, and the rule
  routes them. This is for people who know their routing; test it with a torrent
  and check which address a tracker or a peer sees.

Gonzo cannot test your VPN for you. After setting it up, add a torrent and check
which address your tracker or a peer sees, and test the kill switch by stopping
the VPN container: the torrents must show "Paused: VPN or proxy down".

## Peers, encryption, DHT and PEX

The torrent network settings (`PUT /api/v1/settings/torrent-network`, [API](api.md#torrents)) also
hold how the client deals with peers (GONZBD-346):

- **Peers per torrent** (`max_peers_per_torrent`, 1 to 500, default 50) is the most peers one torrent
  connects to. A torrent's own limit overrides it. A change reaches running torrents within a second.
- **Encryption** (`encryption`): `prefer` (the default) asks every peer for encryption and still talks
  to peers that offer none; `require` refuses a peer without encryption, so fewer peers qualify;
  `disable` uses plain connections only.
- **DHT** and **peer exchange** (`dht`, `pex`, both on by default) let the client find peers without a
  tracker. A **private torrent** (the `private` flag of the .torrent file, BEP 27) never uses either
  of them whatever the switches say: its peers come from its tracker only. Switching them off is for
  public torrents when you want trackers as the only source.

Encryption, DHT and PEX apply when the client starts next, after the last torrent job has left it.
Until then the answer has `restart_required: true`. Pause or finish the running torrents to apply them
sooner. Encryption hides what is transferred from the network between you and the peer; it does not
hide that you use BitTorrent, and it is no replacement for the route (VPN or proxy) above.

## Status

`GET /api/v1/settings/torrent-network` returns the mode, the interface, the proxy
(password masked), the port, the interfaces of the machine with their addresses
and `status`: `state` is `direct` (no path configured: the default route is used and
the address is exposed), `up` or `down` (kill switch), with `reason` and `route`.
A torrent job in the queue has `held_by.kind` `network` while the path is down.
See [API](api.md#torrents).
