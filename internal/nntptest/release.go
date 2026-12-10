package nntptest

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"math/rand/v2"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

// DefaultArticleSize is the payload size of one article when
// ReleaseSpec.ArticleSize is zero.
const DefaultArticleSize = 384000

// ReleaseSpec describes a release to generate.
type ReleaseSpec struct {
	Name        string
	Files       []FileSpec
	ArticleSize int // payload bytes per article; default DefaultArticleSize
}

// FileSpec describes one file of a release.
type FileSpec struct {
	Name string
	Size int
	// Data, when non-nil, is posted as the file's content instead of Size
	// seeded random bytes (for PAR2 sets, archives and other real files).
	Data []byte
}

// ReleaseFile is a generated file with its original bytes.
type ReleaseFile struct {
	Name string
	Data []byte
}

// Release is a generated release: file contents, the encoded articles that
// carry them and an NZB describing them.
type Release struct {
	Files    []ReleaseFile
	Articles map[string][]byte // message-id -> yEnc body, dot-stuffed, CRLF
	NZB      []byte
	// IDs lists the message-ids of each posted file in part order (part n is
	// IDs[name][n-1]), keyed by the name the file is posted under.
	IDs map[string][]string
	// Posted maps a file's real name to the (obfuscated) name it is posted
	// under; nil unless the release was obfuscated. Files keep real names.
	Posted map[string]string
}

// GenerateRelease builds a release deterministically from seed: the same seed
// and spec always yield byte-identical files, ids, articles and NZB.
func GenerateRelease(seed int64, s ReleaseSpec) Release {
	var seedBytes [8]byte
	binary.LittleEndian.PutUint64(seedBytes[:], uint64(seed)) //nolint:gosec // bit pattern reuse is intended
	rng := rand.NewChaCha8(sha256.Sum256(seedBytes[:]))

	size := s.ArticleSize
	if size <= 0 {
		size = DefaultArticleSize
	}
	rel := Release{Articles: map[string][]byte{}, IDs: map[string][]string{}}
	var nzb bytes.Buffer
	nzb.WriteString(xml.Header)
	nzb.WriteString(`<!DOCTYPE nzb PUBLIC "-//newzBin//DTD NZB 1.1//EN" "http://www.newzbin.com/DTD/nzb/nzb-1.1.dtd">` + "\n")
	nzb.WriteString(`<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">` + "\n")
	for _, f := range s.Files {
		data := f.Data
		if data == nil {
			data = make([]byte, f.Size)
			_, _ = rng.Read(data)
		}
		rel.Files = append(rel.Files, ReleaseFile{Name: f.Name, Data: data})

		parts := max(1, (len(data)+size-1)/size)
		type seg struct {
			id    string
			bytes int
		}
		segs := make([]seg, 0, parts)
		for p := 1; p <= parts; p++ {
			lo := (p - 1) * size
			hi := min(lo+size, len(data))
			var raw [12]byte
			_, _ = rng.Read(raw[:])
			id := hex.EncodeToString(raw[:]) + "@nntptest"
			body := yenc.Encode(yenc.PartInfo{
				Name: f.Name, Part: p, Total: parts, FileSize: int64(len(data)),
				Begin: int64(lo) + 1, End: int64(hi),
			}, data[lo:hi])
			rel.Articles[id] = body
			rel.IDs[f.Name] = append(rel.IDs[f.Name], id)
			segs = append(segs, seg{id, len(body)})
		}

		subject := fmt.Sprintf(`%s - "%s" yEnc (1/%d)`, s.Name, f.Name, parts)
		fmt.Fprintf(&nzb, `  <file poster="gonzbd@nntptest" date="1700000000" subject="%s">`+"\n", escape(subject))
		nzb.WriteString("    <groups><group>alt.binaries.test</group></groups>\n    <segments>\n")
		for i, sg := range segs {
			fmt.Fprintf(&nzb, `      <segment bytes="%d" number="%d">%s</segment>`+"\n", sg.bytes, i+1, escape(sg.id))
		}
		nzb.WriteString("    </segments>\n  </file>\n")
	}
	nzb.WriteString("</nzb>\n")
	rel.NZB = nzb.Bytes()
	return rel
}

func escape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
