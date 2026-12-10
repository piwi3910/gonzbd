package yenc

import "testing"

// BenchmarkDecodeArticle measures decode+CRC throughput on a typical ~750 KB
// Usenet article, reusing one destination buffer as the download pipeline
// does. MB/s is of encoded article bytes consumed.
func BenchmarkDecodeArticle(b *testing.B) {
	const dataSize = 720000 // encodes to roughly 750 KB with typical random data
	data := randomData(newRand(6), dataSize)
	body := encodeUnstuffed(PartInfo{Name: "bench.bin", Part: 1, Total: 1, FileSize: dataSize, Begin: 1, End: dataSize}, data)
	dst := make([]byte, 0, len(body))

	b.Run("rapidyenc", func(b *testing.B) {
		b.SetBytes(int64(len(body)))
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := DecodeArticle(body, dst[:0]); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("go-oracle", func(b *testing.B) {
		b.SetBytes(int64(len(body)))
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := decodeOracle(body); err != nil {
				b.Fatal(err)
			}
		}
	})
}
