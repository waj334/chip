//go:build nrf52840

// Package ppi manages the nRF52840 Programmable Peripheral Interconnect (PPI),
// allowing peripheral events (EEP) to trigger peripheral tasks (TEP + FORK) in
// hardware with deterministic 16 MHz cycle latency and zero CPU intervention.
package ppi

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/ppi"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// Channel identifies a programmable (0..19) or pre-programmed (20..31) PPI channel.
type Channel uint8

const (
	NumProgrammableChannels = 20

	// Fixed pre-programmed radio/timer PPI channels built into nRF52840 silicon:
	PreprogTimer0Compare0RadioTxEn    Channel = 20 // TIMER0->EVENTS_COMPARE[0] -> RADIO->TASKS_TXEN
	PreprogTimer0Compare0RadioRxEn    Channel = 21 // TIMER0->EVENTS_COMPARE[0] -> RADIO->TASKS_RXEN
	PreprogTimer0Compare1RadioDisable Channel = 22 // TIMER0->EVENTS_COMPARE[1] -> RADIO->TASKS_DISABLE
	PreprogRadioBccMatchAarStart      Channel = 23 // RADIO->EVENTS_BCMATCH     -> AAR->TASKS_START
	PreprogRadioReadyCcmKsgen         Channel = 24 // RADIO->EVENTS_READY       -> CCM->TASKS_KSGEN
	PreprogRadioAddressCcmCrypt       Channel = 25 // RADIO->EVENTS_ADDRESS     -> CCM->TASKS_CRYPT
	PreprogRadioAddressTimer0Capture1 Channel = 26 // RADIO->EVENTS_ADDRESS     -> TIMER0->TASKS_CAPTURE[1]
	PreprogRadioEndTimer0Capture2     Channel = 27 // RADIO->EVENTS_END         -> TIMER0->TASKS_CAPTURE[2]
	PreprogRtc0Compare0RadioTxEn      Channel = 28 // RTC0->EVENTS_COMPARE[0]   -> RADIO->TASKS_TXEN
	PreprogRtc0Compare0RadioRxEn      Channel = 29 // RTC0->EVENTS_COMPARE[0]   -> RADIO->TASKS_RXEN
	PreprogRtc0Compare0Timer0Clear    Channel = 30 // RTC0->EVENTS_COMPARE[0]   -> TIMER0->TASKS_CLEAR
	PreprogRtc0Compare0Timer0Start    Channel = 31 // RTC0->EVENTS_COMPARE[0]   -> TIMER0->TASKS_START
)

var (
	lock      nrf52840.IRQLock
	allocMask uint32
)

// Alloc reserves a free programmable PPI channel (0..19).
func Alloc() (Channel, error) {
	state := lock.Lock()
	defer lock.Unlock(state)

	for i := uint8(0); i < NumProgrammableChannels; i++ {
		bit := uint32(1) << i
		if allocMask&bit == 0 {
			allocMask |= bit
			return Channel(i), nil
		}
	}
	return 0xFF, corehal.ErrBusy
}

// Free disables and releases programmable PPI channel ch.
func (ch Channel) Free() {
	if ch >= NumProgrammableChannels {
		return
	}
	ch.Disable()
	state := lock.Lock()
	ppi.Ppi.Ch[ch].Eep.Store(0)
	ppi.Ppi.Ch[ch].Tep.Store(0)
	ppi.Ppi.Fork[ch].Tep.Store(0)
	allocMask &^= uint32(1) << ch
	lock.Unlock(state)
}

// Bind wires eventReg (EEP) to taskReg (TEP) on programmable channel ch (0..19).
func (ch Channel) Bind(eventReg, taskReg unsafe.Pointer) error {
	if ch >= NumProgrammableChannels {
		return corehal.ErrInvalidParameter
	}
	ppi.Ppi.Ch[ch].Eep.Store(uint32(uintptr(eventReg)))
	ppi.Ppi.Ch[ch].Tep.Store(uint32(uintptr(taskReg)))
	return nil
}

// BindFork attaches an optional secondary task endpoint (FORK[ch].TEP) to ch (0..31).
func (ch Channel) BindFork(taskReg unsafe.Pointer) error {
	if ch >= 32 {
		return corehal.ErrInvalidParameter
	}
	ppi.Ppi.Fork[ch].Tep.Store(uint32(uintptr(taskReg)))
	return nil
}

// Enable enables PPI channel ch (0..31).
func (ch Channel) Enable() {
	if ch < 32 {
		ppi.Ppi.Chenset.Store(uint32(1) << ch)
	}
}

// Disable disables PPI channel ch (0..31).
func (ch Channel) Disable() {
	if ch < 32 {
		ppi.Ppi.Chenclr.Store(uint32(1) << ch)
	}
}
