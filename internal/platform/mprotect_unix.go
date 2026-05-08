// MprotectCodeSegment for unix platforms that don't use MAP_JIT.
// Darwin ARM64 (including iOS) provides its own implementation in
// mmap_darwin_arm64.go.

//go:build unix && !((darwin || ios) && arm64)

package platform

import "golang.org/x/sys/unix"

// MprotectCodeSegment is like unix.Mprotect with RX permission.
func MprotectCodeSegment(b []byte) (err error) {
	return unix.Mprotect(b, unix.PROT_READ|unix.PROT_EXEC)
}
