//go:build nrf52840

// Package nfct drives the nRF52840 13.56 MHz NFC-A (ISO/IEC 14443-3A) Tag
// peripheral (NRF_NFCT) wired to NFC1 (P0.09) and NFC2 (P0.10).
package nfct

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/ficr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/nfct"
	corehal "pkg.si-go.dev/chip/core/hal"
)

const (
	MaxFrameBytes = 256

	// NFCT INTENSET / INTENCLR bits.
	intenFieldDetected uint32 = 1 << 1
	intenFieldLost     uint32 = 1 << 2
	intenTxFrameEnd    uint32 = 1 << 4
	intenRxFrameEnd    uint32 = 1 << 6
	intenError         uint32 = 1 << 7
	intenRxError       uint32 = 1 << 10
	intenCollision     uint32 = 1 << 18
	intenSelected      uint32 = 1 << 19

	// SHORTS bits.
	shortFieldDetectedActivate uint32 = 1 << 0
	shortFieldLostSense        uint32 = 1 << 1
	shortTxFrameEndEnRxData    uint32 = 1 << 5
)

// Callbacks receives interrupt-level NFC-A field, anti-collision selection,
// and frame events without heap allocations.
type Callbacks struct {
	Context         unsafe.Pointer
	OnFieldDetected func(ctx unsafe.Pointer)
	OnFieldLost     func(ctx unsafe.Pointer)
	OnSelected      func(ctx unsafe.Pointer)
	// OnRxFrame receives a CRC-stripped ISO14443-A command frame in rx and may
	// populate txBuf with a response:
	//   - If txBits == 4: transmits a 4-bit Type 2 Tag ACK/NAK without CRC.
	//   - If txBits >= 8 (multiple of 8): transmits txBits/8 bytes (appending
	//     hardware CRC-16 when appendCRC is true).
	//   - If txBits <= 0: re-arms RX without transmitting.
	OnRxFrame func(ctx unsafe.Pointer, rx []byte, txBuf []byte) (txBits int, appendCRC bool)
}

// Config configures the NFC-A tag's UID (4, 7, or 10 bytes) and SEL_RES protocol type.
type Config struct {
	// UID holds a 4-, 7-, or 10-byte NFCID1. Leave empty to derive a 7-byte
	// Nordic-prefixed (0x5F) factory UID from FICR.
	UID []byte
	// SelResProtocol selects bits 6..5 of SEL_RES (SAK):
	//   0x00 = NFC Forum Type 2 Tag (default)
	//   0x01 = NFC Forum Type 4A Tag (ISO-DEP / ISO14443-4)
	SelResProtocol uint8
	Callbacks      Callbacks
}

// Nfct is the nRF52840 NFCT near-field communication tag peripheral.
type Nfct struct {
	cb         Callbacks
	enabled    bool
	fieldOn    bool
	selected   bool
	dmaBuf     [MaxFrameBytes]byte
	respBuf    [MaxFrameBytes]byte
	configured [10]byte
	uidLen     uint8
}

var (
	nfctInstance Nfct

	// NFCT is the NFC tag peripheral instance.
	NFCT = &nfctInstance
)

// FactoryUID7 returns a 7-byte NFC Forum UID derived from FICR.NFC.TAGHEADER
// and FICR.DEVICEID (manufacturer byte 0x5F = Nordic Semiconductor ASA).
func FactoryUID7() [7]byte {
	h0 := ficr.Ficr.Nfc.Tagheader0.Load()
	h1 := ficr.Ficr.Nfc.Tagheader1.Load()
	h2 := ficr.Ficr.Nfc.Tagheader2.Load()
	mfg := byte(h0 & 0xFF)
	if mfg == 0xFF || mfg == 0x00 {
		mfg = 0x5F // Nordic Semiconductor IC manufacturer code
	}
	id := nrf52840.DeviceID()
	var uid [7]byte
	uid[0] = mfg
	uid[1] = byte(h0>>8) ^ byte(id)
	uid[2] = byte(h0>>16) ^ byte(id>>8)
	uid[3] = byte(h1) ^ byte(id>>16)
	uid[4] = byte(h1>>8) ^ byte(id>>24)
	uid[5] = byte(h2) ^ byte(id>>32)
	uid[6] = byte(h2>>8) ^ byte(id>>40)
	return uid
}

func (c *Nfct) Start(cfg Config) error {
	uid := cfg.UID
	var defUID [7]byte
	if len(uid) == 0 {
		defUID = FactoryUID7()
		uid = defUID[:]
	}
	if len(uid) != 4 && len(uid) != 7 && len(uid) != 10 {
		return corehal.ErrInvalidParameter
	}

	nrf52840.EnsureHFXO()
	nrf52840.IrqNfct.Disable()

	hw := nfct.Nfct
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Shorts.Store(0)
	hw.Tasksdisable.Store(1)

	c.cb = cfg.Callbacks
	c.uidLen = uint8(len(uid))
	copy(c.configured[:], uid)

	// Program NFCID1 registers and SENSRES.NFCIDSIZE (0=4B, 1=7B, 2=10B).
	var nfcidSize uint32
	switch len(uid) {
	case 4:
		nfcidSize = 0
		hw.Nfcid1last.Store(uint32(uid[0])<<24 | uint32(uid[1])<<16 | uint32(uid[2])<<8 | uint32(uid[3]))
	case 7:
		nfcidSize = 1
		hw.Nfcid12ndlast.Store(uint32(uid[0])<<16 | uint32(uid[1])<<8 | uint32(uid[2]))
		hw.Nfcid1last.Store(uint32(uid[3])<<24 | uint32(uid[4])<<16 | uint32(uid[5])<<8 | uint32(uid[6]))
	case 10:
		nfcidSize = 2
		hw.Nfcid13rdlast.Store(uint32(uid[0])<<16 | uint32(uid[1])<<8 | uint32(uid[2]))
		hw.Nfcid12ndlast.Store(uint32(uid[3])<<16 | uint32(uid[4])<<8 | uint32(uid[5]))
		hw.Nfcid1last.Store(uint32(uid[6])<<24 | uint32(uid[7])<<16 | uint32(uid[8])<<8 | uint32(uid[9]))
	}

	// SENSRES: BITFRAMESDD = 00001b (bit 0 = SDD00001), PLATFCONFIG = 0, NFCIDSIZE (bits 7:6).
	hw.Sensres.Store(0x01 | (nfcidSize << 6))
	// SELRES: PROTOCOL (bits 6:5).
	hw.Selres.Store(uint32(cfg.SelResProtocol&0x03) << 5)
	// Enable hardware anti-collision resolution (MODE=0 enabled).
	hw.Autocolresconfig.Store(0)

	// ISO14443-3A frame delay timing window (nRF52840 PS §6.13.6).
	hw.Framedelaymin.Store(0x00000480)
	hw.Framedelaymax.Store(0x00007FFF)
	hw.Framedelaymode.Store(2) // WindowGrid

	c.clearAllEvents()
	hw.Shorts.Store(shortFieldDetectedActivate | shortFieldLostSense | shortTxFrameEndEnRxData)
	hw.Intenset.Store(intenFieldDetected | intenFieldLost | intenSelected | intenRxFrameEnd | intenRxError | intenTxFrameEnd | intenError)

	c.enabled = true
	c.fieldOn = false
	c.selected = false

	nrf52840.IrqNfct.SetPriority(0x40)
	nrf52840.IrqNfct.Enable()
	hw.Taskssense.Store(1)
	return nil
}

func (c *Nfct) Stop() {
	nrf52840.IrqNfct.Disable()
	hw := nfct.Nfct
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Shorts.Store(0)
	hw.Tasksdisable.Store(1)
	c.enabled = false
	c.fieldOn = false
	c.selected = false
}

// UID returns the active configured NFCID1 bytes.
func (c *Nfct) UID() []byte {
	return c.configured[:c.uidLen]
}

// FieldPresent reports whether an external 13.56 MHz NFC reader field is detected.
func (c *Nfct) FieldPresent() bool {
	return (nfct.Nfct.Fieldpresent.Load() & 1) != 0
}

// Selected reports whether an NFC reader has completed ISO14443-3A anti-collision selection.
func (c *Nfct) Selected() bool {
	return c.selected
}

func (c *Nfct) clearAllEvents() {
	hw := nfct.Nfct
	hw.Eventsready.Store(0)
	hw.Eventsfielddetected.Store(0)
	hw.Eventsfieldlost.Store(0)
	hw.Eventstxframestart.Store(0)
	hw.Eventstxframeend.Store(0)
	hw.Eventsrxframestart.Store(0)
	hw.Eventsrxframeend.Store(0)
	hw.Eventserror.Store(0)
	hw.Eventsrxerror.Store(0)
	hw.Eventscollision.Store(0)
	hw.Eventsselected.Store(0)
}

func (c *Nfct) armRx() {
	hw := nfct.Nfct
	hw.Packetptr.Store(uint32(uintptr(unsafe.Pointer(&c.dmaBuf[0]))))
	hw.Maxlen.Store(MaxFrameBytes)
	// RXD.FRAMECONFIG: PARITY=1 (bit 0), SOF=1 (bit 2), CRCMODERX=1 (bit 4).
	hw.Rxd.Frameconfig.Store((1 << 0) | (1 << 2) | (1 << 4))
	hw.Eventsrxframeend.Store(0)
	hw.Eventsrxerror.Store(0)
	cortexm.DSB()
	hw.Tasksenablerxdata.Store(1)
}

func (c *Nfct) startTxBits(data []byte, txBits int, appendCRC bool) {
	hw := nfct.Nfct
	byteLen := (txBits + 7) / 8
	if byteLen > len(c.dmaBuf) {
		byteLen = len(c.dmaBuf)
	}
	copy(c.dmaBuf[:byteLen], data[:byteLen])
	hw.Packetptr.Store(uint32(uintptr(unsafe.Pointer(&c.dmaBuf[0]))))
	hw.Maxlen.Store(MaxFrameBytes)

	// TXD.FRAMECONFIG: PARITY=1 (bit 0), DISCARDMODE=DiscardStart (1 << 1), SOF=1 (bit 2), CRCMODETX (bit 4).
	txCfg := uint32((1 << 0) | (1 << 1) | (1 << 2))
	if appendCRC {
		txCfg |= 1 << 4
	}
	hw.Txd.Frameconfig.Store(txCfg)
	// TXD.AMOUNT: bits 2..0 = TXDATABITS, bits 11..3 = TXDATABYTES.
	fullBytes := uint32(txBits / 8)
	remBits := uint32(txBits % 8)
	hw.Txd.Amount.Store(remBits | (fullBytes << 3))
	hw.Eventstxframeend.Store(0)
	// Pre-arm Packetptr/Maxlen RX configuration so TXFRAMEEND_ENABLERXDATA shortcut lands into dmaBuf.
	hw.Rxd.Frameconfig.Store((1 << 0) | (1 << 2) | (1 << 4))
	cortexm.DSB()
	hw.Tasksstarttx.Store(1)
}

func (c *Nfct) handleIRQ() {
	hw := nfct.Nfct

	if hw.Eventsfielddetected.Load() != 0 {
		hw.Eventsfielddetected.Store(0)
		c.fieldOn = true
		// Errata 116 / standard activation: SHORTS already triggers TASKS_ACTIVATE.
		if c.cb.OnFieldDetected != nil {
			c.cb.OnFieldDetected(c.cb.Context)
		}
	}

	if hw.Eventsselected.Load() != 0 {
		hw.Eventsselected.Store(0)
		c.selected = true
		c.armRx()
		if c.cb.OnSelected != nil {
			c.cb.OnSelected(c.cb.Context)
		}
	}

	if hw.Eventsrxframeend.Load() != 0 {
		hw.Eventsrxframeend.Store(0)
		rxStatus := hw.Framestatus.Rx.Load()
		hw.Framestatus.Rx.Store(rxStatus)
		if rxStatus == 0 {
			amt := hw.Rxd.Amount.Load()
			rxBytes := int((amt >> 3) & 0x1FF)
			// Hardware includes 2 CRC-16 bytes in RXD.AMOUNT when CRCMODERX=1.
			if rxBytes >= 2 {
				rxBytes -= 2
			}
			if rxBytes > 0 && rxBytes <= len(c.dmaBuf) && c.cb.OnRxFrame != nil {
				txBits, addCRC := c.cb.OnRxFrame(c.cb.Context, c.dmaBuf[:rxBytes], c.respBuf[:])
				if txBits > 0 {
					c.startTxBits(c.respBuf[:], txBits, addCRC)
				} else {
					c.armRx()
				}
			} else {
				c.armRx()
			}
		} else {
			c.armRx()
		}
	}

	if hw.Eventsrxerror.Load() != 0 {
		hw.Eventsrxerror.Store(0)
		hw.Framestatus.Rx.Store(hw.Framestatus.Rx.Load())
		if c.selected {
			c.armRx()
		}
	}

	if hw.Eventstxframeend.Load() != 0 {
		hw.Eventstxframeend.Store(0)
	}

	if hw.Eventserror.Load() != 0 {
		hw.Eventserror.Store(0)
		errStat := hw.Errorstatus.Load()
		hw.Errorstatus.Store(errStat)
	}

	if hw.Eventsfieldlost.Load() != 0 {
		hw.Eventsfieldlost.Store(0)
		c.fieldOn = false
		c.selected = false
		if c.cb.OnFieldLost != nil {
			c.cb.OnFieldLost(c.cb.Context)
		}
	}
}

//sigo:interrupt nfctHandler NfctHandler
func nfctHandler() {
	NFCT.handleIRQ()
}
