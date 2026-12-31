// Package bitflag provides a tiny generic bit-test helper for bit-flag enums
// over any unsigned integer type, so flag enums (e.g. a comparison operator built
// from less/equal/greater bits) read by intent rather than as a raw `&`
// expression. All, Set, Clear and Toggle lived here too until deadcode showed no
// caller in any module of the repository.
package bitflag

// Flag is any unsigned integer usable as a bit set.
type Flag interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

// Has reports whether v has ANY of the bits in f set (v & f != 0). For a
// single-bit f this is the usual membership test.
func Has[F Flag](v, f F) bool { return v&f != 0 }
