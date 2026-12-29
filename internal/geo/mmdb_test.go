package geo

import (
	"bytes"
	"encoding/binary"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
)

// writeFixture writes a tiny MMDB (record size 24, IPv6 tree) that maps each
// prefix to a country code, so the tests need neither the 8 MB DB-IP file nor
// the network. IPv4 prefixes live under ::/96, as MaxMind DB readers expect.
func writeFixture(t *testing.T, dbType string, entries map[string]string) string {
	t.Helper()
	type node struct{ child [2]int } // 0: none, >0: node index+1 ... see val
	// Children hold: -1 empty, or a node index (>=0), or a data ref (<=-2: -(2+offset)).
	nodes := []*node{{child: [2]int{-1, -1}}}
	var data bytes.Buffer
	offsets := map[string]int{}
	str := func(b *bytes.Buffer, s string) { b.WriteByte(0x40 | byte(len(s))); b.WriteString(s) } //nolint:gosec // a fixture of a few nodes: nothing overflows
	for _, cc := range entries {
		if _, ok := offsets[cc]; ok {
			continue
		}
		offsets[cc] = data.Len()
		data.WriteByte(0xE1) // map, 1 pair
		str(&data, "country")
		data.WriteByte(0xE1)
		str(&data, "iso_code")
		str(&data, cc)
	}
	for p, cc := range entries {
		pre := netip.MustParsePrefix(p)
		addr, bits := pre.Addr(), pre.Bits()
		if addr.Is4() {
			a4 := addr.As4()
			var a16 [16]byte
			copy(a16[12:], a4[:])
			addr, bits = netip.AddrFrom16(a16), bits+96
		}
		a := addr.As16()
		cur := 0
		for i := 0; i < bits; i++ {
			bit := int(a[i/8]>>(7-uint(i%8))) & 1
			if i == bits-1 {
				nodes[cur].child[bit] = -(2 + offsets[cc])
				break
			}
			next := nodes[cur].child[bit]
			if next < 0 {
				nodes = append(nodes, &node{child: [2]int{-1, -1}})
				next = len(nodes) - 1
				nodes[cur].child[bit] = next
			}
			cur = next
		}
	}
	n := len(nodes)
	rec := func(c int) uint32 {
		switch {
		case c == -1:
			return uint32(n) //nolint:gosec // a fixture of a few nodes: nothing overflows
		case c >= 0:
			return uint32(c) //nolint:gosec // a fixture of a few nodes: nothing overflows
		}
		return uint32(n + 16 + (-c - 2)) //nolint:gosec // a fixture of a few nodes
	}
	var out bytes.Buffer
	for _, nd := range nodes {
		l, r := rec(nd.child[0]), rec(nd.child[1])
		out.Write([]byte{byte(l >> 16), byte(l >> 8), byte(l), byte(r >> 16), byte(r >> 8), byte(r)}) //nolint:gosec // a fixture of a few nodes: nothing overflows
	}
	out.Write(make([]byte, 16))
	out.Write(data.Bytes())
	out.WriteString("\xab\xcd\xefMaxMind.com")
	u16 := func(k string, v uint16) { str(&out, k); out.Write([]byte{0xA2, byte(v >> 8), byte(v)}) } //nolint:gosec // a fixture of a few nodes: nothing overflows
	u32 := func(k string, v uint32) {
		str(&out, k)
		out.WriteByte(0xC4)
		_ = binary.Write(&out, binary.BigEndian, v)
	}
	out.WriteByte(0xE7)
	u32("node_count", uint32(n)) //nolint:gosec // a fixture of a few nodes: nothing overflows
	u16("record_size", 24)
	u16("ip_version", 6)
	str(&out, "database_type")
	str(&out, dbType)
	u16("binary_format_major_version", 2)
	u16("binary_format_minor_version", 0)
	u32("build_epoch", 1796092673)
	path := filepath.Join(t.TempDir(), "fixture.mmdb")
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixture(t *testing.T) *DB {
	t.Helper()
	path := writeFixture(t, "DBIP-Country-Lite", map[string]string{
		"8.8.8.0/24":         "US",
		"1.0.0.0/8":          "AU",
		"10.0.0.0/8":         "ZZ", // a private range the database wrongly lists: Lookup still says unknown
		"127.0.0.0/8":        "ZZ",
		"2001:4860::/32":     "CA",
		"2a00:1450::/32":     "ie",
		"::ffff:9.9.9.0/120": "CH",
	})
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
