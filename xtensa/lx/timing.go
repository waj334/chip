package lx

import "sync/atomic"

var _tickCount uint32

//sigo:extern runtime.checksleep
func checksleep(uint64)

// Tick advances the scheduler clock by one millisecond. The platform's timer
// interrupt calls it.
func Tick() {
	ticks := atomic.AddUint32(&_tickCount, 1)
	checksleep(uint64(ticks) * 1_000_000)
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
