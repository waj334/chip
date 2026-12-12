//go:build stm32h7x7

// Package rtc drives the STM32H7x7 hardware real-time clock (RTC).
//
// RTC implements core/hal/rtc.RTC. Configure enables the RTC clock domain using
// the 32.768 kHz LSE crystal (with optional automatic fallback to the 32 kHz
// LSI oscillator) and preserves an already-running calendar across warm resets
// and VBAT retention unless Config.ForceReset is set.
package rtc

import (
	"sync"
	"time"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/pwr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rcc"
	regrtc "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rtc"
	corehal "pkg.si-go.dev/chip/core/hal"
	corertc "pkg.si-go.dev/chip/core/hal/rtc"
)

// isrFlags are the RTC_ISR status flags that clear on writing 0 and ignore
// writing 1. ISR is written with these bits set, so a store changes only INIT
// and whichever flag is left out: a read-modify-write would write 0 to, and so
// clear, any flag that set after the read.
const isrFlags = regrtc.RegisterRtcisrFieldRsfMask |
	regrtc.RegisterRtcisrFieldAlrafMask | regrtc.RegisterRtcisrFieldAlrbfMask |
	regrtc.RegisterRtcisrFieldWutfMask | regrtc.RegisterRtcisrFieldTsfMask |
	regrtc.RegisterRtcisrFieldTsovfMask | regrtc.RegisterRtcisrFieldTamp1fMask |
	regrtc.RegisterRtcisrFieldTamp2fMask | regrtc.RegisterRtcisrFieldTamp3fMask |
	regrtc.RegisterRtcisrFieldItsfMask

// BackupRegisterCount is the number of 32-bit RTC backup registers (BKP0R..BKP31R).
const BackupRegisterCount = 32

const (
	rtcSrcNone = 0
	rtcSrcLSE  = 1
	rtcSrcLSI  = 2

	lsePredivA uint8  = 127
	lsePredivS uint16 = 255 // 32768 / ((127+1) * (255+1)) = 1 Hz

	lsiPredivA uint8  = 127
	lsiPredivS uint16 = 249 // 32000 / ((127+1) * (249+1)) = 1 Hz

	backupUnlockTimeout = 10 * time.Millisecond
	lseStartupTimeout   = 500 * time.Millisecond
	lsiStartupTimeout   = 100 * time.Millisecond
	initModeTimeout     = 100 * time.Millisecond
	rsfSyncTimeout      = 100 * time.Millisecond
	rsfReadTimeout      = 50 * time.Millisecond
)

// ClockSource selects the oscillator driving the RTC.
type ClockSource uint8

const (
	// ClockAuto prefers the 32.768 kHz LSE crystal and falls back to the
	// internal 32 kHz LSI oscillator if LSE does not start.
	ClockAuto ClockSource = iota
	// ClockLSE selects the external 32.768 kHz LSE crystal.
	ClockLSE
	// ClockLSI selects the internal 32 kHz LSI oscillator.
	ClockLSI
)

// String returns a human-readable name for the clock source.
func (c ClockSource) String() string {
	switch c {
	case ClockLSE:
		return "LSE"
	case ClockLSI:
		return "LSI"
	default:
		return "auto"
	}
}

// LSEDrive selects the LSE crystal oscillator drive capability (RCC_BDCR.LSEDRV).
type LSEDrive uint8

const (
	// LSEDriveMediumLow is the default drive level (hardware LSEDRV = 1).
	LSEDriveMediumLow LSEDrive = iota
	// LSEDriveLow selects the lowest drive level (hardware LSEDRV = 0).
	LSEDriveLow
	// LSEDriveMediumHigh selects medium-high drive (hardware LSEDRV = 2).
	LSEDriveMediumHigh
	// LSEDriveHigh selects the highest drive level (hardware LSEDRV = 3).
	LSEDriveHigh
)

func (d LSEDrive) hwValue() uint8 {
	switch d {
	case LSEDriveLow:
		return 0
	case LSEDriveMediumHigh:
		return 2
	case LSEDriveHigh:
		return 3
	default:
		return 1
	}
}

// Config configures the STM32H7x7 hardware RTC. The zero value selects
// ClockAuto with medium-low LSE drive and preserves an already-running RTC
// across warm resets.
type Config struct {
	ClockSource ClockSource
	LSEBypass   bool
	LSEDrive    LSEDrive
	ForceReset  bool
}

// Rtc drives the STM32H7x7 real-time clock peripheral.
type Rtc struct {
	mutex      sync.Mutex
	configured bool
	source     ClockSource
	predivA    uint8
	predivS    uint16
}

var rtcInstance Rtc

// RTC is the STM32H7x7 hardware RTC instance.
var RTC = &rtcInstance

var _ corertc.RTC = (*Rtc)(nil)

// Configure enables the RTC peripheral clock and configures its oscillator.
// When Config.ForceReset is false and the RTC is already running from a
// matching oscillator (e.g. across a warm reset or VBAT retention), its
// configuration and calendar are preserved.
func (r *Rtc) Configure(config Config) error {
	r.mutex.Lock()

	rcc.Rcc.Apb4enr.SetRtcapben(true)
	_ = rcc.Rcc.Apb4enr.Load()

	if err := unlockBackupDomain(); err != nil {
		r.mutex.Unlock()
		return err
	}

	// Preserve an already-running RTC across warm resets when compatible.
	if !config.ForceReset && rcc.Rcc.Bdcr.GetRtcen() {
		switch rcc.Rcc.Bdcr.GetRtcsrc() {
		case rtcSrcLSE:
			if (config.ClockSource == ClockAuto || config.ClockSource == ClockLSE) && rcc.Rcc.Bdcr.GetLserdy() {
				r.source = ClockLSE
				r.predivA = lsePredivA
				r.predivS = lsePredivS
				hal.RtcSourceFrequencyHz = hal.DefaultLseFrequencyHz
				r.configured = true
				r.mutex.Unlock()
				return nil
			}
		case rtcSrcLSI:
			if (config.ClockSource == ClockAuto || config.ClockSource == ClockLSI) && rcc.Rcc.Csr.GetLsirdy() {
				r.source = ClockLSI
				r.predivA = lsiPredivA
				r.predivS = lsiPredivS
				hal.RtcSourceFrequencyHz = hal.LsiFrequencyHz
				r.configured = true
				r.mutex.Unlock()
				return nil
			}
		}
	}

	// RTCSRC can only be changed when unset or after a backup domain reset.
	if config.ForceReset || rcc.Rcc.Bdcr.GetRtcsrc() != rtcSrcNone {
		rcc.Rcc.Bdcr.SetVswrst(true)
		cortexm.DSB()
		rcc.Rcc.Bdcr.SetVswrst(false)
		cortexm.DSB()
	}

	if config.ClockSource == ClockAuto || config.ClockSource == ClockLSE {
		if startLSE(config.LSEBypass, config.LSEDrive) {
			rcc.Rcc.Bdcr.SetRtcsrc(rtcSrcLSE)
			rcc.Rcc.Bdcr.SetRtcen(true)
			r.source = ClockLSE
			r.predivA = lsePredivA
			r.predivS = lsePredivS
			hal.RtcSourceFrequencyHz = hal.DefaultLseFrequencyHz
			r.configured = true
			r.mutex.Unlock()
			return nil
		}
		rcc.Rcc.Bdcr.SetLseon(false)
		if config.ClockSource == ClockLSE {
			r.mutex.Unlock()
			return corehal.ErrTimeout
		}
	}

	if config.ClockSource == ClockAuto || config.ClockSource == ClockLSI {
		if !startLSI() {
			r.mutex.Unlock()
			return corehal.ErrTimeout
		}
		rcc.Rcc.Bdcr.SetRtcsrc(rtcSrcLSI)
		rcc.Rcc.Bdcr.SetRtcen(true)
		r.source = ClockLSI
		r.predivA = lsiPredivA
		r.predivS = lsiPredivS
		hal.RtcSourceFrequencyHz = hal.LsiFrequencyHz
		r.configured = true
		r.mutex.Unlock()
		return nil
	}

	r.mutex.Unlock()
	return corehal.ErrInvalidConfig
}

// ClockSource returns the active oscillator selected by Configure.
func (r *Rtc) ClockSource() ClockSource {
	r.mutex.Lock()
	src := r.source
	r.mutex.Unlock()
	return src
}

// Ready reports whether the RTC is configured and its calendar has been
// initialized (RTC_ISR.INITS is set).
func (r *Rtc) Ready() bool {
	r.mutex.Lock()
	ready := r.configured && regrtc.Rtc.Rtcisr.GetInits()
	r.mutex.Unlock()
	return ready
}

// Set programs the STM32H7x7 RTC calendar registers with t (converted to UTC).
// Supported years are 2000..2099.
func (r *Rtc) Set(t time.Time) error {
	r.mutex.Lock()
	if !r.configured {
		r.mutex.Unlock()
		return corehal.ErrNotReady
	}

	t = t.UTC()
	year, month, day := t.Date()
	hour, min, sec := t.Clock()
	yr := year - 2000
	if yr < 0 || yr > 99 {
		r.mutex.Unlock()
		return corehal.ErrInvalidParameter
	}

	if err := unlockBackupDomain(); err != nil {
		r.mutex.Unlock()
		return err
	}

	// STM32 WDU encoding: 1 = Monday .. 7 = Sunday.
	wdu := uint32(t.Weekday())
	if wdu == 0 {
		wdu = 7
	}

	// Disable RTC register write protection (RM0399).
	regrtc.Rtc.Rtcwpr.Store(0xCA)
	regrtc.Rtc.Rtcwpr.Store(0x53)

	// Enter initialization mode.
	regrtc.Rtc.Rtcisr.Store(isrFlags | regrtc.RegisterRtcisrFieldInitMask)
	deadline := time.Now().Add(initModeTimeout)
	for !regrtc.Rtc.Rtcisr.GetInitf() {
		if time.Now().After(deadline) {
			regrtc.Rtc.Rtcisr.Store(isrFlags)
			regrtc.Rtc.Rtcwpr.Store(0xFF)
			r.mutex.Unlock()
			return corehal.ErrTimeout
		}
		time.Sleep(time.Millisecond)
	}

	// RM0399: program PREDIV_S first, then PREDIV_A in a second write.
	prer := (uint32(r.predivA) << 16) | uint32(r.predivS)
	regrtc.Rtc.Rtcprer.Store(uint32(r.predivS))
	regrtc.Rtc.Rtcprer.Store(prer)

	// Ensure 24-hour format (FMT = 0).
	regrtc.Rtc.Rtccr.SetFmt(false)

	tr := (uint32(hour/10) << 20) | (uint32(hour%10) << 16) |
		(uint32(min/10) << 12) | (uint32(min%10) << 8) |
		(uint32(sec/10) << 4) | uint32(sec%10)
	dr := (uint32(yr/10) << 20) | (uint32(yr%10) << 16) |
		(wdu << 13) |
		(uint32(int(month)/10) << 12) | (uint32(int(month)%10) << 8) |
		(uint32(day/10) << 4) | uint32(day%10)

	regrtc.Rtc.Rtctr.Store(tr)
	regrtc.Rtc.Rtcdr.Store(dr)

	// Exit initialization mode and wait for shadow register synchronization.
	regrtc.Rtc.Rtcisr.Store(isrFlags)
	if !regrtc.Rtc.Rtccr.GetBypshad() {
		regrtc.Rtc.Rtcisr.Store(isrFlags &^ regrtc.RegisterRtcisrFieldRsfMask)
		deadline = time.Now().Add(rsfSyncTimeout)
		for !regrtc.Rtc.Rtcisr.GetRsf() {
			if time.Now().After(deadline) {
				regrtc.Rtc.Rtcwpr.Store(0xFF)
				r.mutex.Unlock()
				return corehal.ErrTimeout
			}
			time.Sleep(time.Millisecond)
		}
	}

	regrtc.Rtc.Rtcwpr.Store(0xFF)
	r.mutex.Unlock()
	return nil
}

// Now reads the current UTC time (including sub-second fraction) from the RTC.
// It returns core/hal.ErrNotReady if Configure has not been called or the
// calendar has not been initialized yet.
func (r *Rtc) Now() (time.Time, error) {
	r.mutex.Lock()
	if !r.configured || !regrtc.Rtc.Rtcisr.GetInits() {
		r.mutex.Unlock()
		return time.Time{}, corehal.ErrNotReady
	}
	if !regrtc.Rtc.Rtccr.GetBypshad() {
		deadline := time.Now().Add(rsfReadTimeout)
		for !regrtc.Rtc.Rtcisr.GetRsf() {
			if time.Now().After(deadline) {
				r.mutex.Unlock()
				return time.Time{}, corehal.ErrTimeout
			}
			time.Sleep(time.Millisecond)
		}
	}

	// Reading SSR freezes TR and DR in the shadow registers until DR is read,
	// ensuring all three values come from the same calendar tick.
	ssr := regrtc.Rtc.Rtcssr.Load() & 0xffff
	tr := regrtc.Rtc.Rtctr.Load()
	dr := regrtc.Rtc.Rtcdr.Load()
	predivS := uint32(r.predivS)
	r.mutex.Unlock()

	hour := int(((tr>>20)&0x3)*10 + ((tr >> 16) & 0xf))
	min := int(((tr>>12)&0x7)*10 + ((tr >> 8) & 0xf))
	sec := int(((tr>>4)&0x7)*10 + (tr & 0xf))

	year := 2000 + int(((dr>>20)&0xf)*10+((dr>>16)&0xf))
	month := int(((dr>>12)&0x1)*10 + ((dr >> 8) & 0xf))
	day := int(((dr>>4)&0x3)*10 + (dr & 0xf))
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, corehal.ErrInvalidState
	}

	var nsec int
	if ssr <= predivS {
		nsec = int((uint64(predivS-ssr) * uint64(time.Second)) / uint64(predivS+1))
	}

	return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.UTC), nil
}

// ReadBackup reads 32-bit backup register index (0..BackupRegisterCount-1).
func (r *Rtc) ReadBackup(index int) (uint32, error) {
	if index < 0 || index >= BackupRegisterCount {
		return 0, corehal.ErrInvalidParameter
	}
	r.mutex.Lock()
	if !r.configured {
		r.mutex.Unlock()
		return 0, corehal.ErrNotReady
	}
	addr := (*uint32)(unsafe.Add(unsafe.Pointer(&regrtc.Rtc.Rtcbkp0r), uintptr(index)*4))
	val := volatile.LoadUint32(addr)
	r.mutex.Unlock()
	return val, nil
}

// WriteBackup writes value to 32-bit backup register index (0..BackupRegisterCount-1).
func (r *Rtc) WriteBackup(index int, value uint32) error {
	if index < 0 || index >= BackupRegisterCount {
		return corehal.ErrInvalidParameter
	}
	r.mutex.Lock()
	if !r.configured {
		r.mutex.Unlock()
		return corehal.ErrNotReady
	}
	if err := unlockBackupDomain(); err != nil {
		r.mutex.Unlock()
		return err
	}
	addr := (*uint32)(unsafe.Add(unsafe.Pointer(&regrtc.Rtc.Rtcbkp0r), uintptr(index)*4))
	volatile.StoreUint32(addr, value)
	r.mutex.Unlock()
	return nil
}

func unlockBackupDomain() error {
	pwr.Pwr.Cr1.SetDbp(true)
	deadline := time.Now().Add(backupUnlockTimeout)
	for !pwr.Pwr.Cr1.GetDbp() {
		if time.Now().After(deadline) {
			return corehal.ErrTimeout
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

func startLSE(bypass bool, drive LSEDrive) bool {
	if !rcc.Rcc.Bdcr.GetLseon() {
		rcc.Rcc.Bdcr.SetLsebyp(bypass)
		if !bypass {
			rcc.Rcc.Bdcr.SetLsedrv(drive.hwValue())
		}
		rcc.Rcc.Bdcr.SetLseon(true)
	}
	deadline := time.Now().Add(lseStartupTimeout)
	for !rcc.Rcc.Bdcr.GetLserdy() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

func startLSI() bool {
	rcc.Rcc.Csr.SetLsion(true)
	deadline := time.Now().Add(lsiStartupTimeout)
	for !rcc.Rcc.Csr.GetLsirdy() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}
