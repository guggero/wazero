//go:build unix

package platform

import "golang.org/x/sys/unix"

func munmapCodeSegment(code []byte) error {
	return unix.Munmap(code)
}

