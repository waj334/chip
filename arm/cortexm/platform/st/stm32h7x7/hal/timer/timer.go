//go:build stm32h7x7

package timer

import (
	"sync"
	"time"

	stm32h7x7 "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rcc"
	tim "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/tim2_3_4_5"

	coretimer "pkg.si-go.dev/chip/core/hal/timer"
)

var _ coretimer.OneShot = TIM2

const (
	TIM2 TIM = iota
	TIM3
	TIM4
	TIM5
)

const (
	timerCount = 4

	// CCR1 is reserved for a replaceable, allocation-free one-shot alarm.
	// The runtime sleep queue should use this channel.
	oneShotChannel = 0

	// CCR2-CCR4 service the additive general-purpose alarm API.
	firstGeneralChannel = 1
	lastGeneralChannel  = 3

	timerWrap = uint64(1) << 32
)

// TIMx_SR is rc_w0: writing zero clears a flag, writing one preserves it.
const (
	srUIF   = uint32(1 << 0)
	srCC1IF = uint32(1 << 1)
	srCC2IF = uint32(1 << 2)
	srCC3IF = uint32(1 << 3)
	srCC4IF = uint32(1 << 4)
	srTIF   = uint32(1 << 6)
	srCC1OF = uint32(1 << 9)
	srCC2OF = uint32(1 << 10)
	srCC3OF = uint32(1 << 11)
	srCC4OF = uint32(1 << 12)

	srCompareFlags = srCC1IF | srCC2IF | srCC3IF | srCC4IF
	srIRQFlags     = srUIF | srCompareFlags
	srWritableMask = srIRQFlags | srTIF | srCC1OF | srCC2OF | srCC3OF | srCC4OF
)

// TIM identifies one STM32H7x7 32-bit general-purpose timer (TIM2..TIM5).
type TIM uint8

// AlarmFunc is invoked with the extended 64-bit timer tick at which the
// callback is serviced.
type AlarmFunc = func(t uint64)

type oneShotAlarm struct {
	deadline uint64
	callback AlarmFunc
	armed    bool
}

// alarmEntry is used only by the additive general-purpose alarm API. CCR1's
// replaceable one-shot never allocates and never consumes an alarmEntry.
type alarmEntry struct {
	deadline uint64
	callback AlarmFunc
	channel  int
	next     *alarmEntry
}

var (
	// base extends each 32-bit hardware counter to 64 bits. It is advanced by
	// timerWrap whenever the update interrupt reports a counter rollover.
	base [timerCount]uint64

	// oneShots use CCR1 and are replaced in-place by SetOneShot.
	oneShots [timerCount]oneShotAlarm

	// alarms contains active additive alarms. Index zero is intentionally
	// unused because CCR1 belongs to oneShots.
	alarms [timerCount][4]*alarmEntry

	// alarmQueues contains additive alarms that are not currently assigned to
	// CCR2-CCR4. Each queue is sorted by deadline.
	alarmQueues [timerCount]*alarmEntry
)

// The additive alarm API is allocation-free at both init time and runtime.
// Entries are drawn from a static typed array in .bss so callback closures
// remain reachable by the GC while an alarm is pending.
const alarmPoolSize = timerCount*3 + 20

var (
	alarmPool            [alarmPoolSize]alarmEntry
	alarmFreeHead        *alarmEntry
	alarmPoolInitialized bool
)

func ensureAlarmPoolLocked() {
	if alarmPoolInitialized {
		return
	}
	for i := 0; i < alarmPoolSize-1; i++ {
		alarmPool[i].next = &alarmPool[i+1]
	}
	alarmPool[alarmPoolSize-1].next = nil
	alarmFreeHead = &alarmPool[0]
	alarmPoolInitialized = true
}

func allocAlarmLocked() *alarmEntry {
	ensureAlarmPoolLocked()
	entry := alarmFreeHead
	if entry == nil {
		return nil
	}
	alarmFreeHead = entry.next
	*entry = alarmEntry{channel: -1}
	return entry
}

func freeAlarm(entry *alarmEntry) {
	if entry == nil {
		return
	}

	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()
	ensureAlarmPoolLocked()
	entry.callback = nil
	entry.channel = -1
	entry.next = alarmFreeHead
	alarmFreeHead = entry
	criticalSection.End()
}

type Direction bool

type Config struct {
	Enable bool
}

func (t TIM) Configure(config Config) error {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	t.disableIRQ()
	clearSoftwareState(t)
	t.resetPeripheral()
	t.setClockEnabled(config.Enable)

	if !config.Enable {
		criticalSection.End()
		return nil
	}

	_t := tim.Instances[t]

	// Keep the timer stopped while its time base and compare channels are
	// initialized.
	_t.Cr1.SetCen(false)
	_t.Dier.SetUie(false)
	_t.Dier.SetCc1ie(false)
	_t.Dier.SetCc2ie(false)
	_t.Dier.SetCc3ie(false)
	_t.Dier.SetCc4ie(false)

	// Configure a 1 MHz counter: one tick per microsecond.
	prescaler := (hal.Pclk1FrequencyHz * hal.TimerMultiplier(hal.D2ppre1)) / 1_000_000
	_t.Psc.SetPsc(uint16(prescaler - 1))
	_t.Cr1.SetArpe(true)
	_t.Arr.Store(0xFFFF_FFFF)
	_t.Cnt.Store(0)
	_t.Ccr1.Store(0xFFFF_FFFF)
	_t.Ccr2.Store(0xFFFF_FFFF)
	_t.Ccr3.Store(0xFFFF_FFFF)
	_t.Ccr4.Store(0xFFFF_FFFF)

	// Latch PSC/ARR. UG also sets UIF, so clear every status flag before
	// enabling the update interrupt; initialization is not a real rollover.
	_t.Egr.SetUg(true)
	_t.Sr.Store(0)
	base[t] = 0

	_t.Dier.SetUie(true)
	t.enableIRQ()

	_t.Cr1.SetCen(true)
	for !_t.Cr1.GetCen() {
	}

	criticalSection.End()
	return nil
}

// Reset changes the extended timer value and cancels every pending alarm.
func (t TIM) Reset(tick uint64) {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	_t := tim.Instances[t]
	_t.Cr1.SetCen(false)

	disableAllCompareInterrupts(t)
	_t.Sr.Store(0)
	clearSoftwareState(t)

	base[t] = tick &^ uint64(0xFFFF_FFFF)
	_t.Cnt.Store(uint32(tick))

	_t.Dier.SetUie(true)
	_t.Cr1.SetCen(true)
	for !_t.Cr1.GetCen() {
	}

	criticalSection.End()
}

func (t TIM) Stop() {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	_t := tim.Instances[t]
	_t.Cr1.SetCen(false)
	for _t.Cr1.GetCen() {
	}

	criticalSection.End()
}

func (t TIM) Tick() uint64 {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()
	result := t.tickLocked()
	criticalSection.End()
	return result
}

func (t TIM) Now() time.Time {
	return (time.Time{}).Add(t.Resolution() * time.Duration(t.Tick()))
}

func (t TIM) Resolution() time.Duration {
	return time.Microsecond
}

// SetOneShot installs or replaces the allocation-free one-shot alarm on CCR1.
//
// The callback is always delivered asynchronously from the timer interrupt,
// including when deadline has already passed. This property is required by
// the runtime sleep path: it can arm the alarm while interrupts are disabled,
// mark the goroutine parked, and only then restore interrupts without risking
// a synchronous wake-before-park race.
func (t TIM) SetOneShot(deadline uint64, fn AlarmFunc) {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	if fn == nil {
		cancelOneShotLocked(t)
		criticalSection.End()
		return
	}

	oneShots[t] = oneShotAlarm{
		deadline: deadline,
		callback: fn,
		armed:    true,
	}
	armCompare(t, oneShotChannel, deadline)

	criticalSection.End()
}

func (t TIM) CancelOneShot() {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()
	cancelOneShotLocked(t)
	criticalSection.End()
}

// SetAlarm adds an independent general-purpose alarm serviced by CCR2-CCR4.
// It returns false if fn is nil or the fixed alarm pool is exhausted. No
// callback is invoked synchronously on failure.
//
// The runtime sleep queue should use SetOneShot instead: its timer represents
// one replaceable queue-head deadline, not an accumulating set of alarms.
func (t TIM) SetAlarm(deadline uint64, fn AlarmFunc) bool {
	if fn == nil {
		return false
	}

	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	entry := allocAlarmLocked()
	if entry == nil {
		criticalSection.End()
		return false
	}

	entry.deadline = deadline
	entry.callback = fn
	scheduleAlarmLocked(t, entry)
	criticalSection.End()
	return true
}

func (t TIM) tickLocked() uint64 {
	_t := tim.Instances[t]

	// Read CNT on both sides of SR. If a wrap happens after the first counter
	// read but before SR is sampled, UIF catches it. If it happens after SR is
	// sampled, the second counter read becomes smaller than the first.
	before := readCounter(t)
	status := _t.Sr.Load()
	after := readCounter(t)

	resultBase := base[t]
	if status&srUIF != 0 || after < before {
		resultBase += timerWrap
	}

	return resultBase + uint64(after)
}

//sigo:interrupt tim2Handler Tim2Handler
func tim2Handler() {
	interrupt(TIM2)
}

//sigo:interrupt tim3Handler Tim3Handler
func tim3Handler() {
	interrupt(TIM3)
}

//sigo:interrupt tim4Handler Tim4Handler
func tim4Handler() {
	interrupt(TIM4)
}

//sigo:interrupt tim5Handler Tim5Handler
func tim5Handler() {
	interrupt(TIM5)
}

func interrupt(instance TIM) {
	criticalSection := sync.NewCriticalSection(nil)
	criticalSection.Begin()

	_t := tim.Instances[instance]

	// Snapshot all enabled interrupt causes, then clear exactly those rc_w0
	// flags with one direct register write. Newly asserted, unrelated flags are
	// preserved because clearStatusFlags writes one to every unselected flag.
	before := readCounter(instance)
	status := _t.Sr.Load()
	clearStatusFlags(instance, status&srIRQFlags)
	after := readCounter(instance)

	if status&srUIF != 0 {
		base[instance] += timerWrap
	} else if after < before {
		// The wrap occurred after SR was sampled. Its UIF was deliberately
		// preserved by the first clear, so account for it and clear it now.
		base[instance] += timerWrap
		clearStatusFlags(instance, srUIF)
	}

	now := base[instance] + uint64(after)

	ccFired := [4]bool{
		status&srCC1IF != 0,
		status&srCC2IF != 0,
		status&srCC3IF != 0,
		status&srCC4IF != 0,
	}

	// CCR1: replaceable allocation-free one-shot.
	var oneShotCallback AlarmFunc
	oneShot := &oneShots[instance]
	if oneShot.armed {
		if now >= oneShot.deadline {
			oneShotCallback = oneShot.callback
			*oneShot = oneShotAlarm{}
			disableCompareInterrupt(instance, oneShotChannel)
		} else if ccFired[oneShotChannel] {
			// Only the low 32 bits are stored in CCR. A long-range deadline can
			// therefore match during an earlier wrap; arm it again for the next.
			armCompare(instance, oneShotChannel, oneShot.deadline)
		}
	} else if ccFired[oneShotChannel] {
		disableCompareInterrupt(instance, oneShotChannel)
	}

	// CCR2-CCR4: additive alarms. Due alarms are detached into a local list;
	// callbacks run after leaving the critical section. A promoted queued alarm
	// that is already overdue is consumed immediately in the same pass.
	var firedHead *alarmEntry
	var firedTail *alarmEntry

	for ch := firstGeneralChannel; ch <= lastGeneralChannel; ch++ {
		for {
			entry := alarms[instance][ch]
			if entry == nil {
				if ccFired[ch] {
					disableCompareInterrupt(instance, ch)
				}
				break
			}

			if now < entry.deadline {
				if ccFired[ch] {
					// Low-word match from an earlier 32-bit counter epoch.
					armCompare(instance, ch, entry.deadline)
				}
				break
			}

			disableCompareInterrupt(instance, ch)
			alarms[instance][ch] = nil
			entry.channel = -1
			entry.next = nil

			if firedTail == nil {
				firedHead = entry
				firedTail = entry
			} else {
				firedTail.next = entry
				firedTail = entry
			}

			promoteQueuedAlarmLocked(instance, ch)
			ccFired[ch] = false
		}
	}

	criticalSection.End()

	// Callbacks can safely re-arm alarms because no timer critical section is
	// held. Clear/free state before invoking each callback so callback-driven
	// rearming can immediately reuse the pool entry or CCR1.
	if oneShotCallback != nil {
		oneShotCallback(now)
	}

	for firedHead != nil {
		entry := firedHead
		firedHead = entry.next

		callback := entry.callback
		freeAlarm(entry)

		if callback != nil {
			callback(now)
		}
	}
}

func scheduleAlarmLocked(instance TIM, entry *alarmEntry) {
	// Fill a free general-purpose compare channel first.
	for ch := firstGeneralChannel; ch <= lastGeneralChannel; ch++ {
		if alarms[instance][ch] == nil {
			assignAlarmToChannelLocked(instance, ch, entry)
			return
		}
	}

	// All channels are occupied. Keep the three earliest deadlines active.
	// If the new alarm is earlier than the latest active alarm, swap it into
	// that channel and place the displaced alarm into the sorted queue.
	latestChannel := firstGeneralChannel
	for ch := firstGeneralChannel + 1; ch <= lastGeneralChannel; ch++ {
		if alarms[instance][ch].deadline > alarms[instance][latestChannel].deadline {
			latestChannel = ch
		}
	}

	if entry.deadline < alarms[instance][latestChannel].deadline {
		displaced := alarms[instance][latestChannel]
		displaced.channel = -1
		displaced.next = nil
		insertQueuedAlarm(instance, displaced)

		assignAlarmToChannelLocked(instance, latestChannel, entry)
		return
	}

	insertQueuedAlarm(instance, entry)
}

func assignAlarmToChannelLocked(instance TIM, channel int, entry *alarmEntry) {
	entry.channel = channel
	entry.next = nil
	alarms[instance][channel] = entry
	armCompare(instance, channel, entry.deadline)
}

func promoteQueuedAlarmLocked(instance TIM, channel int) {
	entry := alarmQueues[instance]
	if entry == nil {
		return
	}

	alarmQueues[instance] = entry.next
	entry.next = nil
	assignAlarmToChannelLocked(instance, channel, entry)
}

func insertQueuedAlarm(instance TIM, entry *alarmEntry) {
	entry.channel = -1

	head := alarmQueues[instance]
	if head == nil || entry.deadline < head.deadline {
		entry.next = head
		alarmQueues[instance] = entry
		return
	}

	current := head
	for current.next != nil && current.next.deadline <= entry.deadline {
		current = current.next
	}

	entry.next = current.next
	current.next = entry
}

func cancelOneShotLocked(t TIM) {
	oneShots[t] = oneShotAlarm{}
	disableCompareInterrupt(t, oneShotChannel)
	clearStatusFlags(t, compareFlagMask(oneShotChannel))
}

func clearSoftwareState(t TIM) {
	oneShots[t] = oneShotAlarm{}
	base[t] = 0

	for ch := firstGeneralChannel; ch <= lastGeneralChannel; ch++ {
		entry := alarms[t][ch]
		alarms[t][ch] = nil
		freeAlarm(entry)
	}

	entry := alarmQueues[t]
	alarmQueues[t] = nil
	for entry != nil {
		next := entry.next
		freeAlarm(entry)
		entry = next
	}
}

func disableAllCompareInterrupts(t TIM) {
	_t := tim.Instances[t]
	_t.Dier.SetCc1ie(false)
	_t.Dier.SetCc2ie(false)
	_t.Dier.SetCc3ie(false)
	_t.Dier.SetCc4ie(false)
}

func disableCompareInterrupt(t TIM, channel int) {
	_t := tim.Instances[t]
	switch channel {
	case 0:
		_t.Dier.SetCc1ie(false)
	case 1:
		_t.Dier.SetCc2ie(false)
	case 2:
		_t.Dier.SetCc3ie(false)
	case 3:
		_t.Dier.SetCc4ie(false)
	}
}

func enableCompareInterrupt(t TIM, channel int) {
	_t := tim.Instances[t]
	switch channel {
	case 0:
		_t.Dier.SetCc1ie(true)
	case 1:
		_t.Dier.SetCc2ie(true)
	case 2:
		_t.Dier.SetCc3ie(true)
	case 3:
		_t.Dier.SetCc4ie(true)
	}
}

func armCompare(t TIM, channel int, deadline uint64) {
	_t := tim.Instances[t]

	// Disable first so a stale flag cannot dispatch the replacement alarm.
	disableCompareInterrupt(t, channel)

	compare := uint32(deadline)
	switch channel {
	case 0:
		_t.Ccr1.Store(compare)
	case 1:
		_t.Ccr2.Store(compare)
	case 2:
		_t.Ccr3.Store(compare)
	case 3:
		_t.Ccr4.Store(compare)
	}

	clearStatusFlags(t, compareFlagMask(channel))
	enableCompareInterrupt(t, channel)

	// CNT only asserts a compare event on equality. If programming latency has
	// already carried the counter past the requested deadline, synthesize the
	// compare event. Because callers hold an interrupt critical section, the
	// callback cannot run until the surrounding state transition is complete.
	if deadline <= t.tickLocked() {
		generateCompareEvent(t, channel)
	}
}

func generateCompareEvent(t TIM, channel int) {
	_t := tim.Instances[t]
	switch channel {
	case 0:
		_t.Egr.SetCc1g(true)
	case 1:
		_t.Egr.SetCc2g(true)
	case 2:
		_t.Egr.SetCc3g(true)
	case 3:
		_t.Egr.SetCc4g(true)
	}
}

func compareFlagMask(channel int) uint32 {
	switch channel {
	case 0:
		return srCC1IF
	case 1:
		return srCC2IF
	case 2:
		return srCC3IF
	case 3:
		return srCC4IF
	default:
		return 0
	}
}

// clearStatusFlags clears only mask. All other writable rc_w0 status bits are
// written as one and are therefore preserved. Reserved bits are written zero.
func clearStatusFlags(t TIM, mask uint32) {
	if mask == 0 {
		return
	}
	tim.Instances[t].Sr.Store(srWritableMask &^ mask)
}

func readCounter(t TIM) uint32 {
	// The register is natively 32-bit; a single Load avoids a torn high/low
	// field read while the counter is running.
	return tim.Instances[t].Cnt.Load()
}

func (t TIM) disableIRQ() {
	switch t {
	case TIM2:
		stm32h7x7.IrqTim2.Disable()
	case TIM3:
		stm32h7x7.IrqTim3.Disable()
	case TIM4:
		stm32h7x7.IrqTim4.Disable()
	case TIM5:
		stm32h7x7.IrqTim5.Disable()
	}
}

func (t TIM) enableIRQ() {
	switch t {
	case TIM2:
		stm32h7x7.IrqTim2.Enable()
	case TIM3:
		stm32h7x7.IrqTim3.Enable()
	case TIM4:
		stm32h7x7.IrqTim4.Enable()
	case TIM5:
		stm32h7x7.IrqTim5.Enable()
	}
}

func (t TIM) resetPeripheral() {
	switch t {
	case TIM2:
		rcc.Rcc.Apb1lrstr.SetTim2rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim2rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim2rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim2rst() {
		}
	case TIM3:
		rcc.Rcc.Apb1lrstr.SetTim3rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim3rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim3rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim3rst() {
		}
	case TIM4:
		rcc.Rcc.Apb1lrstr.SetTim4rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim4rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim4rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim4rst() {
		}
	case TIM5:
		rcc.Rcc.Apb1lrstr.SetTim5rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim5rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim5rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim5rst() {
		}
	}
}

func (t TIM) setClockEnabled(enabled bool) {
	switch t {
	case TIM2:
		rcc.Rcc.Apb1lenr.SetTim2en(enabled)
	case TIM3:
		rcc.Rcc.Apb1lenr.SetTim3en(enabled)
	case TIM4:
		rcc.Rcc.Apb1lenr.SetTim4en(enabled)
	case TIM5:
		rcc.Rcc.Apb1lenr.SetTim5en(enabled)
	}
}
