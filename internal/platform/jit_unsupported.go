//go:build !((darwin || ios) && arm64)

package platform

// BeginCodeWrite prepares for writing to mmap'd code segments.
// On platforms without JIT restrictions this is a no-op.
func BeginCodeWrite() {}

// EndCodeWrite completes writing to mmap'd code segments.
// On platforms without JIT restrictions this is a no-op.
func EndCodeWrite() {}
