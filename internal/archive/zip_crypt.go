package archive

import (
	"archive/zip"
	"crypto/aes"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha1" //nolint:gosec // WinZip AES (AE-1, AE-2) is defined with HMAC-SHA1 and PBKDF2-HMAC-SHA1
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
)

// Decryption of encrypted ZIP entries: traditional PKWARE encryption
// ("ZipCrypto") and WinZip AES (AE-1, AE-2; APPNOTE appendix E, WinZip's
// "AES Encryption Information"). Both are small and implemented here on top of
// archive/zip's raw access to an entry's bytes. Passwords are used as UTF-8
// bytes and never put in an error.

const (
	zipCrypto = iota + 1
	zipWinZipAES
)

const extraAES = 0x9901

// zipAESInfo is the 0x9901 extra field of a WinZip AES entry.
type zipAESInfo struct {
	version  uint16 // 1 (AE-1) or 2 (AE-2)
	strength byte   // 1: AES-128, 2: AES-192, 3: AES-256
	method   uint16 // the compression method of the data
}

func parseZipAES(extra []byte) (*zipAESInfo, error) {
	for len(extra) >= 4 {
		id, n := binary.LittleEndian.Uint16(extra), int(binary.LittleEndian.Uint16(extra[2:]))
		extra = extra[4:]
		if n > len(extra) {
			break
		}
		if id == extraAES {
			if n != 7 || string(extra[2:4]) != "AE" {
				return nil, errors.New("malformed WinZip AES extra field")
			}
			a := &zipAESInfo{
				version:  binary.LittleEndian.Uint16(extra),
				strength: extra[4],
				method:   binary.LittleEndian.Uint16(extra[5:]),
			}
			if a.version != 1 && a.version != 2 {
				return nil, fmt.Errorf("unknown WinZip AES version %d", a.version)
			}
			if a.strength < 1 || a.strength > 3 {
				return nil, fmt.Errorf("unknown WinZip AES strength %d", a.strength)
			}
			return a, nil
		}
		extra = extra[n:]
	}
	return nil, errors.New("encrypted with method 99 but no WinZip AES extra field")
}

func (a *zipAESInfo) keyLen() int  { return 8 + int(a.strength)*8 } // 16, 24, 32
func (a *zipAESInfo) saltLen() int { return 4 + int(a.strength)*4 } // 8, 12, 16

// zipDecrypt is a reader of an entry's decrypted (still compressed) bytes.
type zipDecrypt struct {
	cryptoKind int
	src        io.Reader
	remaining  int64 // ciphertext bytes still to read

	// ZipCrypto state.
	k0, k1, k2 uint32

	// AES state.
	block   cipherBlock
	counter [16]byte
	stream  [16]byte
	used    int
	mac     hash.Hash
	raw     io.Reader
}

type cipherBlock interface{ Encrypt(dst, src []byte) }

func decryptZIP(f *zip.File, raw io.Reader, a *zipAESInfo, password string) (*zipDecrypt, error) {
	if a != nil {
		return newAESDecrypt(f, raw, a, password)
	}
	return newZipCryptoDecrypt(f, raw, password)
}

// ---- ZipCrypto ----

func (d *zipDecrypt) update(b byte) {
	d.k0 = crc32.IEEETable[(d.k0^uint32(b))&0xff] ^ d.k0>>8
	d.k1 = (d.k1+d.k0&0xff)*134775813 + 1
	d.k2 = crc32.IEEETable[(d.k2^d.k1>>24)&0xff] ^ d.k2>>8
}

func (d *zipDecrypt) next() byte {
	t := d.k2 | 2
	return byte((t * (t ^ 1)) >> 8 & 0xff)
}

func newZipCryptoDecrypt(f *zip.File, raw io.Reader, password string) (*zipDecrypt, error) {
	if f.CompressedSize64 < 12 {
		return nil, corrupt(f.Name, errors.New("encrypted entry is shorter than its 12 byte header"))
	}
	d := &zipDecrypt{cryptoKind: zipCrypto, src: raw, remaining: int64(f.CompressedSize64) - 12, k0: 0x12345678, k1: 0x23456789, k2: 0x34567890} //nolint:gosec // sizes beyond int64 fail the reads
	for i := range len(password) {
		d.update(password[i])
	}
	var hdr [12]byte
	if _, err := io.ReadFull(raw, hdr[:]); err != nil {
		return nil, corrupt(f.Name, err)
	}
	for i := range hdr {
		hdr[i] ^= d.next()
		d.update(hdr[i])
	}
	// The last header byte is the high byte of the CRC, or of the DOS time
	// when the sizes follow the data (flag bit 3). Writers differ, so either
	// is accepted; the entry's CRC is checked at its end anyway.
	if hdr[11] != byte(f.CRC32>>24) && !(f.Flags&0x8 != 0 && hdr[11] == byte(f.ModifiedTime>>8)) { //nolint:staticcheck // the raw DOS time is what the check byte is made from
		return nil, fmt.Errorf("%w: the ZIP password does not match", ErrWrongPassword)
	}
	return d, nil
}

// ---- WinZip AES ----

func newAESDecrypt(f *zip.File, raw io.Reader, a *zipAESInfo, password string) (*zipDecrypt, error) {
	salt := a.saltLen()
	overhead := int64(salt + 2 + 10)
	if int64(f.CompressedSize64) < overhead { //nolint:gosec // see above
		return nil, corrupt(f.Name, errors.New("encrypted entry is shorter than its AES header and authentication code"))
	}
	hdr := make([]byte, salt+2)
	if _, err := io.ReadFull(raw, hdr); err != nil {
		return nil, corrupt(f.Name, err)
	}
	kl := a.keyLen()
	dk, err := pbkdf2.Key(sha1.New, password, hdr[:salt], 1000, 2*kl+2)
	if err != nil {
		return nil, fmt.Errorf("archive: ZIP key derivation: %w", err)
	}
	if subtle.ConstantTimeCompare(dk[2*kl:], hdr[salt:]) != 1 {
		return nil, fmt.Errorf("%w: the ZIP password does not match", ErrWrongPassword)
	}
	blk, err := aes.NewCipher(dk[:kl])
	if err != nil {
		return nil, fmt.Errorf("archive: ZIP AES key: %w", err)
	}
	d := &zipDecrypt{
		cryptoKind: zipWinZipAES,
		src:        raw,
		remaining:  int64(f.CompressedSize64) - overhead, //nolint:gosec // see above
		block:      blk,
		used:       16,
		mac:        hmac.New(sha1.New, dk[kl:2*kl]),
		raw:        raw,
	}
	d.counter[0] = 1 // the counter is little endian and starts at 1
	return d, nil
}

func (d *zipDecrypt) Read(p []byte) (int, error) {
	if d.remaining <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > d.remaining {
		p = p[:d.remaining]
	}
	n, err := d.src.Read(p)
	d.remaining -= int64(n)
	if n > 0 {
		if d.cryptoKind == zipCrypto {
			for i := range n {
				p[i] ^= d.next()
				d.update(p[i])
			}
		} else {
			_, _ = d.mac.Write(p[:n])
			d.ctr(p[:n])
		}
	}
	if errors.Is(err, io.EOF) && d.remaining > 0 {
		return n, io.ErrUnexpectedEOF
	}
	return n, err
}

// ctr XORs p with the AES-CTR key stream (little endian counter).
func (d *zipDecrypt) ctr(p []byte) {
	for len(p) > 0 {
		if d.used == 16 {
			d.block.Encrypt(d.stream[:], d.counter[:])
			for j := range d.counter {
				d.counter[j]++
				if d.counter[j] != 0 {
					break
				}
			}
			d.used = 0
		}
		n := subtle.XORBytes(p, p, d.stream[d.used:])
		p = p[n:]
		d.used += n
	}
}

// finish checks the AES authentication code after the data has been read.
func (d *zipDecrypt) finish() error {
	if d.cryptoKind != zipWinZipAES {
		return nil
	}
	if _, err := io.Copy(io.Discard, d); err != nil { // ciphertext the decompressor did not need
		return corrupt("", err)
	}
	var tag [10]byte
	if _, err := io.ReadFull(d.raw, tag[:]); err != nil {
		return corrupt("", fmt.Errorf("authentication code: %w", err))
	}
	if !hmac.Equal(d.mac.Sum(nil)[:10], tag[:]) {
		return corrupt("", errors.New("the AES authentication code does not match: the data is damaged"))
	}
	return nil
}
