package par2

import "hash/crc32"

// The functions below follow zlib's crc32_combine: a CRC of concatenated data
// is derived from the CRCs of the parts and the length of the second part,
// without touching the data.

func gf2MatrixTimes(mat *[32]uint32, vec uint32) uint32 {
	var sum uint32
	for i := 0; vec != 0; i, vec = i+1, vec>>1 {
		if vec&1 != 0 {
			sum ^= mat[i]
		}
	}
	return sum
}

func gf2MatrixSquare(square, mat *[32]uint32) {
	for n := 0; n < 32; n++ {
		square[n] = gf2MatrixTimes(mat, mat[n])
	}
}

// crc32Shift applies n zero bytes to a CRC value (the linear part of zlib's
// combine).
func crc32Shift(crc uint32, n int64) uint32 {
	if n <= 0 {
		return crc
	}
	var even, odd [32]uint32
	odd[0] = 0xedb88320
	row := uint32(1)
	for i := 1; i < 32; i++ {
		odd[i] = row
		row <<= 1
	}
	gf2MatrixSquare(&even, &odd)
	gf2MatrixSquare(&odd, &even)
	for {
		gf2MatrixSquare(&even, &odd)
		if n&1 != 0 {
			crc = gf2MatrixTimes(&even, crc)
		}
		n >>= 1
		if n == 0 {
			break
		}
		gf2MatrixSquare(&odd, &even)
		if n&1 != 0 {
			crc = gf2MatrixTimes(&odd, crc)
		}
		n >>= 1
		if n == 0 {
			break
		}
	}
	return crc
}

// CRC32Combine returns the CRC32 (IEEE) of A||B given crc(A), crc(B), len(B).
func CRC32Combine(crc1, crc2 uint32, len2 int64) uint32 { return crc32Combine(crc1, crc2, len2) }

// crc32Combine returns the CRC32 (IEEE) of A||B given crc(A), crc(B), len(B).
func crc32Combine(crc1, crc2 uint32, len2 int64) uint32 {
	if len2 <= 0 {
		return crc1
	}
	return crc32Shift(crc1, len2) ^ crc2
}

// crc32PadZeros returns the CRC32 of data followed by n zero bytes, given
// crc(data), in O(log n).
func crc32PadZeros(crc uint32, n int64) uint32 {
	if n <= 0 {
		return crc
	}
	return crc32Shift(crc, n) ^ crc32Shift(0xFFFFFFFF, n) ^ 0xFFFFFFFF
}

func crc32Of(p []byte) uint32 { return crc32.ChecksumIEEE(p) }
