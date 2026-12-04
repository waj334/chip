package cortexm

import "unsafe"

//sigo:export __lock___libc_recursive_mutex
var lockLibcRecursiveMutex [1]byte

//sigo:export __retarget_lock_init
func retargetLockInit(lock unsafe.Pointer) {}

//sigo:export __retarget_lock_init_recursive
func retargetLockInitRecursive(lock unsafe.Pointer) {}

//sigo:export __retarget_lock_close
func retargetLockClose(lock unsafe.Pointer) {}

//sigo:export __retarget_lock_close_recursive
func retargetLockCloseRecursive(lock unsafe.Pointer) {}

//sigo:export __retarget_lock_acquire_recursive
func retargetLockAcquireRecursive(lock unsafe.Pointer) {
	libcLockAcquire()
}

//sigo:export __retarget_lock_release_recursive
func retargetLockReleaseRecursive(lock unsafe.Pointer) {
	libcLockRelease()
}

//sigo:export __retarget_lock_acquire
func retargetLockAcquire(lock unsafe.Pointer) { libcLockAcquire() }

//sigo:export __retarget_lock_release
func retargetLockRelease(lock unsafe.Pointer) { libcLockRelease() }

//sigo:extern memcpy
func memcpy(dst, src unsafe.Pointer, num uintptr) unsafe.Pointer

//sigo:extern memset
func memset(ptr unsafe.Pointer, value int, num uintptr) unsafe.Pointer
