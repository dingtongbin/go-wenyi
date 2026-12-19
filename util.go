// SPDX-License-Identifier: Apache-2.0

package wenyi

import "unsafe"

var emptyCString = [1]byte{}

// cstr returns a NUL-terminated byte buffer for a C string argument. Callers
// must keep the returned slice alive across the purego call with
// runtime.KeepAlive.
func cstr(s string) (*byte, []byte) {
	if s == "" {
		return &emptyCString[0], nil
	}
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return &buf[0], buf
}

// cBytes returns a pointer to the UTF-8 bytes for length-delimited C arguments.
// No terminator is added. Callers keep the original slice alive.
func cBytes(s string) *byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.StringData(s)
}

// cStringN copies n bytes from a borrowed C string pointer into a Go string.
func cStringN(ptr *byte, n uint32) string {
	if ptr == nil || n == 0 {
		return ""
	}
	return string(unsafe.Slice(ptr, int(n)))
}

// cGoString copies a NUL-terminated C string pointer into a Go string. The
// scan is bounded so a malformed foreign pointer cannot read without limit.
func cGoString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	const maxCString = 1 << 20
	base := unsafe.Pointer(ptr)
	for n := 0; n < maxCString; n++ {
		if *(*byte)(unsafe.Add(base, n)) == 0 {
			return string(unsafe.Slice(ptr, n))
		}
	}
	return ""
}

func boolToU8(v bool) uint8 {
	if v {
		return 1
	}
	return 0
}
