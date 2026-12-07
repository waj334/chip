//go:build nrf52840

// Package radio provides multiprotocol arbitration and low-level hardware control
// of the nRF52840 2.4 GHz multi-standard transceiver (NRF_RADIO) across BLE 5.4
// (1M, 2M, Coded S=2/S=8, Direction Finding CTE), IEEE 802.15.4 (250 kbps O-QPSK
// with Energy Detection and CCA), ANT (1 Mbps GFSK), Enhanced ShockBurst (ESB),
// and custom 2.4 GHz proprietary protocols.
package radio

import (
	"runtime"
	"sync"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/radio"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// Protocol identifies the active wireless stack holding NRF_RADIO.
type Protocol uint8

const (
	ProtoNone Protocol = iota
	ProtoBLE
	ProtoMesh
	ProtoIEEE802154
	ProtoThread
	ProtoZigbee
	ProtoANT
	ProtoESB
	ProtoProprietary
)

// Mode corresponds to NRF_RADIO.MODE values.
type Mode uint32

const (
	ModeNrf1Mbit          Mode = 0
	ModeNrf2Mbit          Mode = 1
	ModeBle1Mbit          Mode = 3
	ModeBle2Mbit          Mode = 4
	ModeBleLR125Kbit      Mode = 5 // BLE Coded PHY S=8 (125 kbps)
	ModeBleLR500Kbit      Mode = 6 // BLE Coded PHY S=2 (500 kbps)
	ModeIeee802154_250Kbit Mode = 15
)

// TxPower represents NRF_RADIO.TXPOWER values in dBm (two's complement 8-bit).
type TxPower uint32

const (
	TxPowerPos8dBm  TxPower = 0x08
	TxPowerPos7dBm  TxPower = 0x07
	TxPowerPos6dBm  TxPower = 0x06
	TxPowerPos5dBm  TxPower = 0x05
	TxPowerPos4dBm  TxPower = 0x04
	TxPowerPos3dBm  TxPower = 0x03
	TxPowerPos2dBm  TxPower = 0x02
	TxPower0dBm     TxPower = 0x00
	TxPowerNeg4dBm  TxPower = 0xFC
	TxPowerNeg8dBm  TxPower = 0xF8
	TxPowerNeg12dBm TxPower = 0xF4
	TxPowerNeg16dBm TxPower = 0xF0
	TxPowerNeg20dBm TxPower = 0xEC
	TxPowerNeg40dBm TxPower = 0xD8
)

// CCA modes for IEEE 802.15.4 Clear Channel Assessment.
const (
	CCAModeEdThreshold        uint8 = 0
	CCAModeCarrierSense       uint8 = 1
	CCAModeCarrierAndEd       uint8 = 2
	CCAModeCarrierOrEd        uint8 = 3
)

// Direction Finding (BLE 5.1-5.4 AoA / AoD CTE) register offsets from 0x40001000.
const (
	radioBase        uintptr = 0x4000_1000
	regOffsetDFEMODE uintptr = 0x900
	regOffsetCTECONF uintptr = 0x904
	regOffsetDFECTRL uintptr = 0x910
)

var (
	arbMutex   sync.Mutex
	curOwner   Protocol
	irqHandler func()
)

// Acquire claims exclusive access to NRF_RADIO for owner, ensuring the 64 MHz
// crystal oscillator (HFXO) is active and power-cycling NRF_RADIO to clear any
// previous protocol's internal modem state.
func Acquire(owner Protocol) error {
	if owner == ProtoNone {
		return corehal.ErrInvalidParameter
	}
	arbMutex.Lock()
	defer arbMutex.Unlock()

	if curOwner != ProtoNone && curOwner != owner {
		return corehal.ErrBusy
	}
	nrf52840.EnsureHFXO()
	if curOwner != owner {
		PowerCycle()
		curOwner = owner
	}
	return nil
}

// Release relinquishes NRF_RADIO ownership if held by owner, disabling the
// radio transmitter/receiver and clearing radio interrupts.
func Release(owner Protocol) {
	arbMutex.Lock()
	defer arbMutex.Unlock()

	if curOwner != owner {
		return
	}
	nrf52840.IrqRadio.Disable()
	irqHandler = nil
	Disable()
	curOwner = ProtoNone
}

// Owner returns the protocol currently holding NRF_RADIO.
func Owner() Protocol {
	arbMutex.Lock()
	o := curOwner
	arbMutex.Unlock()
	return o
}

// PowerCycle resets all NRF_RADIO registers and internal modem state machines
// (recommended by Nordic when switching between BLE, 802.15.4, and proprietary modes).
func PowerCycle() {
	nrf52840.IrqRadio.Disable()
	hw := radio.Radio
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Shorts.Store(0)
	hw.Power.Store(0)
	cortexm.DSB()
	nrf52840.DelayMicros(2)
	hw.Power.Store(1)
	cortexm.DSB()
}

// Disable transitions NRF_RADIO to the DISABLED state (STATE == 0) and clears SHORTS.
func Disable() {
	hw := radio.Radio
	hw.Shorts.Store(0)
	if hw.State.Load() == 0 {
		return
	}
	hw.Eventsdisabled.Store(0)
	hw.Tasksdisable.Store(1)
	start := nrf52840.Micros()
	for hw.Eventsdisabled.Load() == 0 && hw.State.Load() != 0 {
		if nrf52840.Micros()-start > 2_000 {
			break
		}
	}
	hw.Eventsdisabled.Store(0)
}

// SetIRQHandler registers fn as the NRF_RADIO interrupt handler and enables
// the specified INTENSET mask on IrqRadio. Pass fn == nil or mask == 0 to disable.
func SetIRQHandler(mask uint32, fn func()) {
	nrf52840.IrqRadio.Disable()
	hw := radio.Radio
	hw.Intenclr.Store(0xFFFFFFFF)
	irqHandler = fn
	if fn != nil && mask != 0 {
		hw.Intenset.Store(mask)
		nrf52840.IrqRadio.SetPriority(0x20)
		nrf52840.IrqRadio.Enable()
	}
}

//sigo:interrupt radioIRQ RadioHandler
func radioIRQ() {
	if fn := irqHandler; fn != nil {
		fn()
	}
}

// SetFastRampUp configures MODECNF0 for fast 40 us TX/RX ramp-up (RU=1) and the
// default TX center-frequency output during ramp-up.
func SetFastRampUp(fast bool) {
	if fast {
		radio.Radio.Modecnf0.Store(1 | (2 << 8)) // RU=Fast, DTX=Center
	} else {
		radio.Radio.Modecnf0.Store(2 << 8)
	}
}

// SetFrequencyMHz programs NRF_RADIO.FREQUENCY for freqMHz in [2360, 2500] MHz.
func SetFrequencyMHz(freqMHz uint16) error {
	switch {
	case freqMHz >= 2400 && freqMHz <= 2500:
		radio.Radio.Frequency.Store(uint32(freqMHz - 2400))
		return nil
	case freqMHz >= 2360 && freqMHz < 2400:
		// MAP=Low (bit 8 = 1): 2360 + FREQUENCY MHz.
		radio.Radio.Frequency.Store(uint32(freqMHz-2360) | (1 << 8))
		return nil
	default:
		return corehal.ErrInvalidParameter
	}
}

// ConfigureCTE configures BLE 5.1-5.4 Constant Tone Extension (AoA/AoD) registers.
// mode: 0=Disabled, 2=AoD, 3=AoA; duration8usUnits: 2..20 (16..160 us).
func ConfigureCTE(mode uint8, duration8usUnits uint8, inlineRX bool) {
	dfeMode := (*uint32)(unsafe.Pointer(radioBase + regOffsetDFEMODE))
	cteConf := (*uint32)(unsafe.Pointer(radioBase + regOffsetCTECONF))
	dfeCtrl := (*uint32)(unsafe.Pointer(radioBase + regOffsetDFECTRL))

	if mode == 0 {
		volatile.StoreUint32(dfeMode, 0)
		volatile.StoreUint32(cteConf, 0)
		return
	}
	if duration8usUnits < 2 {
		duration8usUnits = 2
	}
	if duration8usUnits > 20 {
		duration8usUnits = 20
	}
	volatile.StoreUint32(dfeMode, uint32(mode&0x3))
	volatile.StoreUint32(dfeCtrl, uint32(duration8usUnits)&0x3F|(1<<7)) // CTEINEXTENSION=1
	if inlineRX {
		volatile.StoreUint32(cteConf, 1)
	} else {
		volatile.StoreUint32(cteConf, 0)
	}
}

// TransmitPacket transmits the pre-formatted radio packet at pktPtr (which MUST
// reside in Data RAM) using READY->START->END->DISABLE shortcuts and blocks
// until completion or timeoutUs.
func TransmitPacket(pktPtr unsafe.Pointer, timeoutUs uint32) error {
	if !nrf52840.InDataRAM(pktPtr) {
		return corehal.ErrInvalidParameter
	}
	Disable()
	hw := radio.Radio
	hw.Packetptr.Store(uint32(uintptr(pktPtr)))
	hw.Eventsready.Store(0)
	hw.Eventsend.Store(0)
	hw.Eventsphyend.Store(0)
	hw.Eventsdisabled.Store(0)
	// SHORTS: READY_START (bit 0) | END_DISABLE (bit 1); for 802.15.4 / Coded PHY,
	// PHYEND_DISABLE (bit 20) ensures post-END FEC/term symbols finish cleanly.
	mode := Mode(hw.Mode.Load())
	if mode == ModeIeee802154_250Kbit || mode == ModeBleLR125Kbit || mode == ModeBleLR500Kbit {
		hw.Shorts.Store((1 << radio.RegisterShortsFieldReadystartShift) | (1 << radio.RegisterShortsFieldPhyenddisableShift))
	} else {
		hw.Shorts.Store((1 << radio.RegisterShortsFieldReadystartShift) | (1 << radio.RegisterShortsFieldEnddisableShift))
	}
	cortexm.DSB()
	hw.Taskstxen.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsdisabled.Load() == 0 {
		if timeoutUs > 0 && nrf52840.Micros()-start > timeoutUs {
			Disable()
			return corehal.ErrTimeout
		}
		if nrf52840.Micros()-start > 300 {
			runtime.Gosched()
		}
	}
	hw.Eventsdisabled.Store(0)
	hw.Shorts.Store(0)
	return nil
}

// ReceivePacket listens for a single packet into pktPtr (in Data RAM) for up to
// timeoutUs, sampling RSSI automatically upon address/SFD match. It returns the
// sampled RSSI in dBm, whether the hardware CRC passed, and nil/ErrTimeout.
func ReceivePacket(pktPtr unsafe.Pointer, timeoutUs uint32) (rssi int8, crcOK bool, err error) {
	if !nrf52840.InDataRAM(pktPtr) {
		return 0, false, corehal.ErrInvalidParameter
	}
	Disable()
	hw := radio.Radio
	hw.Packetptr.Store(uint32(uintptr(pktPtr)))
	hw.Eventsready.Store(0)
	hw.Eventsaddress.Store(0)
	hw.Eventsframestart.Store(0)
	hw.Eventsend.Store(0)
	hw.Eventsphyend.Store(0)
	hw.Eventsdisabled.Store(0)
	hw.Eventsrssiend.Store(0)

	mode := Mode(hw.Mode.Load())
	if mode == ModeIeee802154_250Kbit {
		// 802.15.4 uses READY_START (bit 0) | PHYEND_DISABLE (bit 20).
		// Note: in 802.15.4 mode, ADDRESS_RSSISTART (bit 4) is not triggered; start RSSI when FRAMESTART fires.
		hw.Shorts.Store((1 << radio.RegisterShortsFieldReadystartShift) | (1 << radio.RegisterShortsFieldPhyenddisableShift))
	} else if mode == ModeBleLR125Kbit || mode == ModeBleLR500Kbit {
		hw.Shorts.Store((1 << radio.RegisterShortsFieldReadystartShift) | (1 << radio.RegisterShortsFieldAddressrssistartShift) | (1 << radio.RegisterShortsFieldPhyenddisableShift))
	} else {
		// READY_START (bit 0) | END_DISABLE (bit 1) | ADDRESS_RSSISTART (bit 4) | DISABLED_RSSISTOP (bit 8)
		hw.Shorts.Store((1 << radio.RegisterShortsFieldReadystartShift) | (1 << radio.RegisterShortsFieldEnddisableShift) | (1 << radio.RegisterShortsFieldAddressrssistartShift) | (1 << radio.RegisterShortsFieldDisabledrssistopShift))
	}
	cortexm.DSB()
	hw.Tasksrxen.Store(1)

	rssiStarted := mode != ModeIeee802154_250Kbit
	start := nrf52840.Micros()
	for hw.Eventsdisabled.Load() == 0 {
		if !rssiStarted && hw.Eventsframestart.Load() != 0 {
			hw.Tasksrssistart.Store(1)
			rssiStarted = true
		}
		elapsed := nrf52840.Micros() - start
		if timeoutUs > 0 && elapsed > timeoutUs {
			Disable()
			return 0, false, corehal.ErrTimeout
		}
		if elapsed > 300 {
			runtime.Gosched()
		}
	}
	if mode == ModeIeee802154_250Kbit {
		hw.Tasksrssistop.Store(1)
	}
	hw.Eventsdisabled.Store(0)
	hw.Shorts.Store(0)

	sample := hw.Rssisample.Load() & 0x7F
	rssi = -int8(sample)
	crcOK = (hw.Crcstatus.Load() & 1) != 0
	return rssi, crcOK, nil
}

// MeasureEnergy802154 performs an IEEE 802.15.4 Energy Detection scan over
// iterations*128 us periods (radio must be configured in ModeIeee802154_250Kbit)
// and returns the raw EDSAMPLE (0..255) and converted IEEE 802.15.4 ED level.
func MeasureEnergy802154(iterations uint32) (uint8, error) {
	if iterations == 0 {
		iterations = 1
	}
	Disable()
	hw := radio.Radio
	hw.Edcnt.Store(iterations - 1)
	hw.Eventsready.Store(0)
	hw.Eventsedend.Store(0)
	hw.Shorts.Store(1 << 15) // READY_EDSTART
	hw.Tasksrxen.Store(1)

	timeoutUs := iterations*160 + 1000
	start := nrf52840.Micros()
	for hw.Eventsedend.Load() == 0 {
		if nrf52840.Micros()-start > timeoutUs {
			Disable()
			return 0, corehal.ErrTimeout
		}
	}
	hw.Eventsedend.Store(0)
	raw := hw.Edsample.Load() & 0xFF
	Disable()
	// Scale per Nordic 802.15.4 ED formula (ED_RFC = min(255, raw * 4)).
	scaled := raw * 4
	if scaled > 255 {
		scaled = 255
	}
	return uint8(scaled), nil
}

// PerformCCA802154 executes an IEEE 802.15.4 Clear Channel Assessment (128 us)
// using mode (0=ED, 1=Carrier, 2=Carrier&ED, 3=Carrier|ED) and edThreshold.
func PerformCCA802154(mode uint8, edThreshold uint8) (busy bool, err error) {
	Disable()
	hw := radio.Radio
	ccactrl := uint32(mode&0x7) | (uint32(edThreshold) << 8) | (uint32(2) << 16) | (uint32(2) << 24)
	hw.Ccactrl.Store(ccactrl)
	hw.Eventsready.Store(0)
	hw.Eventsccaidle.Store(0)
	hw.Eventsccabusy.Store(0)
	// READY_CCASTART (bit 17) | CCABUSY_DISABLE (bit 18? Manual disable is safer across revisions).
	hw.Tasksrxen.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsready.Load() == 0 {
		if nrf52840.Micros()-start > 500 {
			Disable()
			return true, corehal.ErrTimeout
		}
	}
	hw.Eventsready.Store(0)
	hw.Tasksccastart.Store(1)

	for {
		if hw.Eventsccaidle.Load() != 0 {
			hw.Eventsccaidle.Store(0)
			Disable()
			return false, nil
		}
		if hw.Eventsccabusy.Load() != 0 {
			hw.Eventsccabusy.Store(0)
			Disable()
			return true, nil
		}
		if nrf52840.Micros()-start > 1_000 {
			Disable()
			return true, corehal.ErrTimeout
		}
	}
}
