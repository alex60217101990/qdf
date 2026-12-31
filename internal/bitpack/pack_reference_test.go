package bitpack

import (
	"bytes"
	"testing"
)

// refPack is the bit-at-a-time definition of the layout Pack promises:
// element i occupies bits [i*w, (i+1)*w) of out, LSB-first within each byte.
// Slow and obviously right, so Pack is checked against the layout itself.
func refPack(out []byte, vals []uint64, w int) {
	for i, v := range vals {
		for b := range w {
			if v>>uint(b)&1 == 1 {
				bit := i*w + b
				out[bit/8] |= 1 << uint(bit%8)
			}
		}
	}
}

// TestPackMatchesReferenceLayout checks Pack bit for bit against refPack at
// every width it accepts, then round-trips through Unpack.
//
// Mutation testing (gremlins) found that nothing in this package pinned Pack's
// output: dropping the carry of a previous value's leftover bits (acc |= turned
// into acc =) survived, because the existing tests used byte-aligned widths
// where no bits are left over.
func TestPackMatchesReferenceLayout(t *testing.T) {
	x := uint64(0x9E3779B97F4A7C15)
	for w := 1; w <= 56; w++ {
		for _, n := range []int{1, 2, 3, 7, 8, 9, 63, 64, 65, 257} {
			mask := uint64(1)<<uint(w) - 1
			vals := make([]uint64, n)
			for i := range vals {
				x ^= x << 13
				x ^= x >> 7
				x ^= x << 17
				vals[i] = x // high bits beyond w set on purpose: Pack must mask them
			}
			size := (n*w + 7) / 8
			got := make([]byte, size)
			want := make([]byte, size)
			Pack(got, vals, w)
			masked := make([]uint64, n)
			for i, v := range vals {
				masked[i] = v & mask
			}
			refPack(want, masked, w)
			if !bytes.Equal(got, want) {
				t.Fatalf("w=%d n=%d: Pack layout differs from the reference", w, n)
			}

			back := make([]uint64, n)
			Unpack(back, got, w)
			for i := range back {
				if back[i] != masked[i] {
					t.Fatalf("w=%d n=%d: Unpack[%d]=%#x want %#x", w, n, i, back[i], masked[i])
				}
			}
		}
	}
}
