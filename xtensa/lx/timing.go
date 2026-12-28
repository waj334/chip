package lx

import "sync/atomic"

var _tickCount uint32

//sigo:extern runtime.checksleep
func checksleep(uint64)

//sigo:extern runtime.gctick
func gctick()

// Tick advances the scheduler clock by one millisecond. The platform's timer
// interrupt calls it.
//
// The clock is nanotime: by default this tick count, which loses the ticks
// a core misses while its interrupts are masked. Platforms with a
// free-running counter override nanotime (a strong runtime.nanotime) and
// the tick then only wakes sleepers and preempts.
func Tick() {
	atomic.AddUint32(&_tickCount, 1)
	checksleep(nanotime())
	gctick()
	gosched()
}

// Preempt asks the scheduler to switch goroutines on this core at the end
// of the current interrupt: the tick of cores other than core 0, which keep
// no time.
func Preempt() {
	gosched()
}

//sigo:export nanotime runtime.nanotime
//sigo:linkage nanotime weak
func nanotime() uint64 {
	return uint64(atomic.LoadUint32(&_tickCount)) * 1_000_000
}
