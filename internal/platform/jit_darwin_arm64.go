//go:build (darwin || ios) && arm64

package platform

/*
#include <dlfcn.h>
#include <libkern/OSCacheControl.h>

// pthread_jit_write_protect_np is marked unavailable in the iOS SDK
// headers, but the symbol IS present in libSystem at runtime (it is
// the mechanism WebKit/JSC uses for JIT on iOS).  We look it up via
// dlsym to bypass the compile-time availability check.

typedef void (*jit_wp_fn)(int);

static jit_wp_fn _jit_wp;

static void jit_init(void) {
	_jit_wp = (jit_wp_fn)dlsym(RTLD_DEFAULT,
		"pthread_jit_write_protect_np");
}

static void jit_write_protect(int enabled) {
	if (_jit_wp) {
		_jit_wp(enabled);
	}
}

static void icache_invalidate(void *start, unsigned long len) {
	sys_icache_invalidate(start, len);
}
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

var jitInitOnce sync.Once

func ensureJITInit() {
	jitInitOnce.Do(func() { C.jit_init() })
}

// jitEnabled tracks whether the current process supports MAP_JIT.
// Set once by mmapCodeSegment and read by BeginCodeWrite /
// EndCodeWrite / MprotectCodeSegment.
var jitEnabled bool

// BeginCodeWrite locks the current goroutine to its OS thread and
// toggles per-thread JIT write protection to write mode. Code may be
// copied into MAP_JIT segments until EndCodeWrite is called.
//
// Must be paired with EndCodeWrite (use defer).
func BeginCodeWrite() {
	if !jitEnabled {
		return
	}
	ensureJITInit()
	runtime.LockOSThread()
	C.jit_write_protect(0) // 0 = write mode
}

// EndCodeWrite toggles per-thread JIT write protection back to execute
// mode and unlocks the OS thread.
func EndCodeWrite() {
	if !jitEnabled {
		return
	}
	C.jit_write_protect(1) // 1 = execute mode
	runtime.UnlockOSThread()
}

// clearCacheARM64 flushes the instruction cache for the given byte
// range so newly written code is visible to the CPU.
func clearCacheARM64(b []byte) {
	if len(b) == 0 {
		return
	}
	C.icache_invalidate(unsafe.Pointer(&b[0]), C.ulong(len(b)))
}
