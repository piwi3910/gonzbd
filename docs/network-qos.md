# Traffic marking (DSCP) and router QoS

gonzbd can mark the packets it sends with a DSCP value, one value per kind of
traffic, so a router that queues by class can give downloads a low priority
(or the web interface a high one) without matching ports or IP addresses.
Marking is **off by default**. It is in Settings, Network and proxy, under
"Traffic marking (DSCP)".

## What it marks

| Class                         | Traffic                                                                                                  | Suggested |
| ----------------------------- | -------------------------------------------------------------------------------------------------------- | --------- |
| Usenet downloads              | Every NNTP connection to a news server, alternative endpoints included                                   | CS1       |
| Other outbound downloads      | HTTP fetches of NZB files by address, and later the other download sources                               | CS1       |
| Indexer and integration calls | Calls to indexers (Prowlarr and others), RSS feeds, integrations and webhooks                            | not set   |
| Web UI and API responses      | What gonzbd serves: the web interface, the native API and the SABnzbd API, on the connections it accepts | not set   |

Each class takes a name (CS0 to CS7, AF11 to AF43, EF, LE) or a number from 0
to 63. A class left on "Not marked" is not touched. CS1 and LE (RFC 8622) are
the low-priority code points: CAKE puts both in its Bulk tin.

How it is set:

- On IPv4 gonzbd sets `IP_TOS`, on IPv6 `IPV6_TCLASS`, on the socket when the
  connection is made (or accepted, for the web class). The DSCP value sits in
  the upper six bits; the two ECN bits are left as they are.
- Through a SOCKS5 or HTTP proxy only the socket gonzbd opens, the one to the
  proxy, is marked. What the proxy sends on to the server is the proxy's own
  traffic.
- A change applies to **new connections**, without a restart. A connection
  that is already open keeps the value it was made with, so a long NNTP
  connection takes the new value when it is next opened.
- With marking off, or a class not marked, gonzbd sets no socket option at all.

If the platform or the container refuses the socket option, gonzbd logs one
warning per class and keeps working unmarked. Diagnostics shows each class: off,
waiting for a connection, marked (the value was set and read back from the
socket) or refused by the system, with what the system said. Marking is
supported on Linux, macOS and FreeBSD builds; on other platforms every class
shows as refused.

## What marking can and cannot do

- It marks **only the packets gonzbd sends**. For Usenet those are the
  requests, which are small. The articles that make up the download arrive from
  the provider with whatever mark the provider's network gave them, usually
  none, and gonzbd cannot change that.
- To queue the incoming data by class, the router has to do it: remember the
  mark on the connection when gonzbd's packet passes through, and put it on
  the replies. The recipes below do that. Without it, marking is useful for the
  upload direction (requests, and the web interface served to other devices)
  only.
- Marks do not survive every path. Routers and providers can clear or rewrite
  DSCP, and some Wi-Fi and switch hardware maps it to its own classes. Marking
  only helps on the hops that trust it, normally your own router.
- Marking does not change how much the line carries. It only lets your router
  decide which traffic goes first when the line is full.

If your router cannot do this, the alternative is to match the NAS: give the
IP address of the machine that runs gonzbd, or the news server's port (563 for
TLS, 119 for plain), a low priority in the router. This needs no marking in
gonzbd. See each recipe.

## Router recipes

The commands below are starting points: change interface names, rates and
marks to your network, and read the linked vendor pages first. They are not
tested against your router.

### OpenWrt: qosify, or CAKE with act_ctinfo

**qosify.** qosify is OpenWrt's "QoS implementation based on eBPF + CAKE": its
own classifier sets the DSCP field and CAKE shapes by it. Its default
configuration keeps the DSCP of TCP packets (it only sets `dscp_default_udp`;
`dscp_default_tcp` has no default) and defines a `bulk` class with `LE`. In
`/etc/config/qosify` the interface section enables shaping:

```
config interface wan
	option name wan
	option disabled 0
	option bandwidth_up 100mbit
	option bandwidth_down 100mbit
	option ingress 1
	option egress 1
	option mode diffserv4
	option nat 1
```

With `mode diffserv4`, CAKE puts CS1 and LE in its Bulk tin, so gonzbd's
requests marked CS1 leave at low priority.

For the incoming data, qosify classifies by the address or port of the other
side (on ingress it looks at the source address and port of the packet; on
egress at the destination), from a mapping file listed under `defaults`
(`list defaults /etc/qosify/*.conf`). Each line is a match and a class. To put
all Usenet traffic in the bulk class in both directions, create
`/etc/qosify/00-usenet.conf`:

```
tcp:563 bulk
tcp:119 bulk
```

(A news server address, one line per address, works the same way.) Run
`/etc/init.d/qosify restart` afterwards. This uses the port, not gonzbd's mark,
so it is the "match the ports" alternative described above. A `+` in front of
the class (for example `+bulk`) makes qosify set it only when the packet has no
DSCP yet.

**CAKE with act_ctinfo.** Linux can copy the DSCP kept in a connection's
connmark back onto incoming packets with the `ctinfo` tc action (tc-ctinfo(8):
"designed to assist in restoring packet classifications on ingress,
classifications which may then be used by qdiscs such as CAKE"). The example in that manual page, for an IFB device
`ifb4eth0` carrying CAKE and the WAN interface `eth0`, is:

```
tc qdisc add dev ifb4eth0 handle ffff: ingress
tc qdisc add dev ifb4eth0 root cake bandwidth 40mbit
ip link set dev ifb4eth0 up
tc filter add dev eth0 parent ffff: protocol all prio 10 u32 \
    match u32 0 0 flowid 1:1 action \
    ctinfo dscp 0xfc000000 0x01000000 \
    mirred egress redirect dev ifb4eth0
```

`dscp 0xfc000000 0x01000000` means: the DSCP is in the top six bits of the
connmark (bits 26 to 31) and is restored only when bit 24 of the connmark is
set. Your firewall must therefore store the DSCP of gonzbd's outgoing packets
in those connmark bits and set bit 24 when the connection is new; the manual
page shows an iptables version of that conditional marking, and with nftables
you write the equivalent. That step depends on your firewall setup, so check it
with `tc -s qdisc show dev eth0 ingress`, which counts the restored marks.
Use CAKE with `diffserv4` (or `diffserv3`) on the IFB device and on the egress
interface; CAKE's `wash` option applies "to clear all extra diffserv (but not
ECN bits), after priority queuing has taken place", so use it where the marks
should not leave your network.

### MikroTik RouterOS: mangle and queue tree

RouterOS can match the DSCP of a packet (the mangle matcher `dscp` takes a
number from 0 to 63, so CS1 is `8`), mark the **connection**, then mark the
packets of that connection and give them a queue. The vendor's "Mangle" page
says the marks "exist only inside the router: they are not sent to the
network". The commands below follow its client example (mark the connection of
a client, then its packets with `connection-mark` and `passthrough=no`, then a
queue tree with `parent=global`) and the FastTrack change it shows, with the
match changed to `dscp=8`:

```
/ip/firewall/filter
set [ find comment="defconf: fasttrack" ] connection-mark=no-mark

/ip/firewall/mangle
add chain=forward dscp=8 connection-mark=no-mark \
    action=mark-connection new-connection-mark=gonzbd-bulk
add chain=forward connection-mark=gonzbd-bulk \
    action=mark-packet new-packet-mark=gonzbd-bulk passthrough=no

/queue/tree
add name=gonzbd-bulk parent=global packet-mark=gonzbd-bulk max-limit=80M
```

What the vendor pages say about each part:

- "FastTracked packets bypass the mangle rules and the queues": keep the marked
  connections out of FastTrack, as the first command does for the default
  FastTrack rule (if your rule has another comment, the command changes
  nothing; check it with
  `/ip/firewall/filter/print where action=fasttrack-connection`).
- The packet-mark rule matches the connection mark, which both directions of
  the connection carry, so the replies (the downloaded data) get the packet
  mark too. This is the router-side copy of the mark that the incoming data
  needs.
- "With `parent=global`, the queue limits marked traffic in all directions."
  `max-limit` is the highest rate the queue allows, here a cap for gonzbd's
  traffic.
- For priority instead of a cap, the vendor's "Give priority to voice traffic"
  example puts child queues under one parent queue: "`priority=1` is the
  highest and `priority=8` is the lowest. When the connection is full, each
  child first gets its `limit-at`, and then the queue with the higher priority
  gets the rest first." Follow that example with the gonzbd queue as the
  `priority=8` child and your other traffic in a better one. Its parent is the
  WAN interface queue and its packet-mark rule sits in the `postrouting` chain
  with `out-interface-list=WAN`, so it orders the upload direction.
- `/ip/firewall/mangle/print stats` shows whether the rules match; the
  connection list shows marked connections with
  `/ip/firewall/connection/print where connection-mark=gonzbd-bulk`.

If you prefer not to mark, match the NAS instead: use
`src-address=<gonzbd address>` or `dst-port=563` in the first mangle rule in
place of `dscp=8`.

### OPNsense and pfSense

Both can match a DSCP value in a firewall rule and send the match to a queue or
pipe of the traffic shaper.

- **OPNsense.** In a firewall rule, "Match TOS / DSCP" ("Only match packets
  which have the given TOS/DSCP marker") selects packets by the mark, and the
  "Traffic shaper" option ("Shape packets using the selected pipe or queue in
  the rule direction") and its reverse form put them in a pipe or queue. Create
  the pipes and queues under Firewall, Shaper first. The rule matches only
  packets that carry the mark, and the provider's packets do not, so for the
  incoming data use the reverse-direction shaping option of the rule and check
  the Firewall, Shaper status page to see that the traffic arrives in the
  queue.
- **pfSense.** The "Diffserv Code Point" field in a rule's Advanced Options
  matches a value, and the queue or limiter is chosen in the same section.
  Netgate states: "pfSense software only matches exact values", "only matches
  the first packet of a connection" and "can only match DiffServ values, it
  does not implement setting or changing values", so a rule matches the mark of
  gonzbd's first packet only, and a mark that changes later in the connection
  is not seen. Check that the incoming data really lands in the queue before
  you rely on it. Shaper assignment is normally done with a Match action rule on
  the Floating tab.

When the router cannot match the mark, use the address or the ports instead:
a rule for the address of the gonzbd host, or for destination port 563 and
119, with the low-priority queue.

## Settings and API

`GET` and `PUT /api/v1/settings/network/dscp` read and change the setting (see
the [API reference](api-reference.md)); the setting is stored as `dscp` in the
settings table. The class values are in [configuration.md](configuration.md).

## Sources

The recipes were written from these vendor pages:

- OpenWrt qosify README and default configuration:
  <https://github.com/openwrt/qosify/blob/master/README> and
  <https://github.com/openwrt/openwrt/blob/main/package/network/config/qosify/files/qosify.conf>
- tc-ctinfo(8): <https://man7.org/linux/man-pages/man8/tc-ctinfo.8.html>
- tc-cake(8): <https://man7.org/linux/man-pages/man8/tc-cake.8.html>
- MikroTik, Mangle: <https://manual.mikrotik.com/docs/firewall-and-quality-of-service/firewall/mangle/>
- MikroTik, Queue tree: <https://manual.mikrotik.com/docs/firewall-and-quality-of-service/queues/queue-tree/>
- MikroTik, `/ip/firewall/mangle` reference: <https://manual.mikrotik.com/docs/cli-reference/ip/firewall/mangle/>
- OPNsense, Rules: <https://docs.opnsense.org/manual/firewall.html>
- Netgate, DiffServ identifiers: <https://docs.netgate.com/pfsense/en/latest/trafficshaper/dscp.html>
