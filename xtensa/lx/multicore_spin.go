//go:build smp && atomics

package lx

import "sync/atomic"

type paddedSpinWord struct {
	locked uint32
	_pad   [15]uint32
}

var spinLocks [16]paddedSpinWord

// defaultSpinLock implements cross-core mutual exclusion with S32C1I
// (compare-and-swap) over 64-byte-padded words, polling with plain loads
// while the lock is held.
//
//sigo:export defaultSpinLock runtime.archSpinLock
//sigo:linkage defaultSpinLock weak
func defaultSpinLock(id uint32) {
	ptr := &spinLocks[id&15].locked
	for !atomic.CompareAndSwapUint32(ptr, 0, 1) {
		for atomic.LoadUint32(ptr) != 0 {
		}
	}
}

//sigo:export defaultSpinUnlock runtime.archSpinUnlock
//sigo:linkage defaultSpinUnlock weak
func defaultSpinUnlock(id uint32) {
	atomic.StoreUint32(&spinLocks[id&15].locked, 0)
}
