package timer

import "time"

// AlarmFunc is invoked with the timer tick at which an alarm is serviced.
type AlarmFunc = func(tick uint64)

type Timer interface {
	Reset(tick uint64)
	Stop()

	Tick() uint64
	Now() time.Time
	Resolution() time.Duration
}

// OneShotTimer is a hardware or software timer capable of arming a single
// replaceable one-shot callback at a target tick deadline without allocating.
type OneShotTimer interface {
	Tick() uint64
	Resolution() time.Duration
	SetOneShot(deadline uint64, fn AlarmFunc)
	CancelOneShot()
}
