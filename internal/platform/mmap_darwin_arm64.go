//go:build (darwin || ios) && arm64

package platform

import "golang.org/x/sys/unix"

func mmapCodeSegment(size int) ([]byte, error) {
	// First try MAP_JIT which allows per-thread W^X toggling via
	// pthread_jit_write_protect_np. This is required on iOS (which
	// forbids mprotect to PROT_EXEC on non-JIT pages) and preferred
	// on macOS Apple Silicon.
	//
	// MAP_JIT pages start with all three permissions (RWX) managed by
	// the APRR hardware. The actual writability/executability is
	// controlled per-thread by pthread_jit_write_protect_np (called
	// from BeginCodeWrite / EndCodeWrite).
	b, err := unix.Mmap(
		-1, 0, size,
		unix.PROT_READ|unix.PROT_WRITE|unix.PROT_EXEC,
		unix.MAP_ANON|unix.MAP_PRIVATE|unix.MAP_JIT,
	)
	if err == nil {
		jitEnabled = true
		return b, nil
	}

	// Fall back to plain RW allocation (will need mprotect later).
	// This covers older macOS versions that don't support MAP_JIT.
	return unix.Mmap(
		-1, 0, size,
		unix.PROT_READ|unix.PROT_WRITE,
		unix.MAP_ANON|unix.MAP_PRIVATE,
	)
}

// MprotectCodeSegment makes the code segment executable. For MAP_JIT
// segments this flushes the instruction cache (the W^X toggle is
// handled by EndCodeWrite). For non-JIT segments it falls back to the
// classic mprotect path.
func MprotectCodeSegment(b []byte) error {
	if jitEnabled {
		// MAP_JIT pages are already RWX-capable. EndCodeWrite
		// toggled the thread to execute mode. We just need to
		// ensure the instruction cache sees the new code.
		clearCacheARM64(b)
		return nil
	}
	// Non-JIT fallback: classic mprotect.
	return unix.Mprotect(b, unix.PROT_READ|unix.PROT_EXEC)
}
