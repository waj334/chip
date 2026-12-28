package rv32

import "sync/atomic"

var _tickCount uint32

//sigo:extern runtime.checksleep
func checksleep(uint64)

//sigo:extern runtime.gctick
func gctick()

// Tick advances the scheduler clock by one millisecond. The platform's timer
// interrupt on Core 0 calls it.
func Tick() {
	ticks := atomic.AddUint32(&_tickCount, 1)
	checksleep(uint64(ticks) * 1_000_000)
	gctick()
	gosched()
}

// SecondaryTick triggers a periodic scheduler preemption check on secondary
// SMP cores without advancing the global wall-clock tick counter.
func SecondaryTick() {
	gosched()
}

//sigo:export nanotime runtime.nanotime
//sigo:linkage nanotime weak
func nanotime() uint64 {
	return uint64(atomic.LoadUint32(&_tickCount)) * 1_000_000
}
