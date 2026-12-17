//go:build arm && cortexm && thumb2

package gdbstub

import (
	"sync/atomic"
	"unsafe"

	"pkg.si-go.dev/chip/core/hal/usb"
)

// USB interface identity shared between the target stub and host sigoc discovery.
const (
	USBInterfaceClass    uint8  = 0xFF // Vendor Specific
	USBInterfaceSubClass uint8  = 0x53 // 'S'
	USBInterfaceProtocol uint8  = 0x47 // 'G'
	USBInterfaceName     string = "SiGo GDB"
	USBWinUSBGUID        string = "{CDB3B5AD-293B-4663-AA36-1AAE46463776}"

	StandaloneVendorID  uint16 = 0x1209
	StandaloneProductID uint16 = 0x5347

	standaloneMSOSVendorCode uint8 = 0x20
)

// SendChunkFunc transmits one Bulk IN chunk on ep.
type SendChunkFunc func(ctx unsafe.Pointer, ep uint8, data []byte, zlpIfExact bool)

// SetFrozenFunc toggles debug-freeze state on an attached composite USB device.
type SetFrozenFunc func(ctx unsafe.Pointer, frozen bool)

var (
	transportCtx        unsafe.Pointer
	transportSendFn     SendChunkFunc
	transportFreezeFn   SetFrozenFunc
	transportEP         uint8
	transportMaxPkt     uint16 = 64
	transportBound      atomic.Uint32
	transportConfigured atomic.Uint32
	txBusy              atomic.Uint32
)

// TransportBound reports whether a composite or standalone USB transport has bound.
func TransportBound() bool {
	return transportBound.Load() != 0
}

// BindCompositeTransport binds gdbstub's RSP stream to a composite USB function
// (called by drivers/usb/composite when -tags gdbstub is active).
func BindCompositeTransport(
	ctx unsafe.Pointer,
	ep uint8,
	maxPkt uint16,
	sendFn SendChunkFunc,
	freezeFn SetFrozenFunc,
) {
	if maxPkt == 0 {
		maxPkt = 64
	}
	transportCtx = ctx
	transportEP = ep
	transportMaxPkt = maxPkt
	transportSendFn = sendFn
	transportFreezeFn = freezeFn
	transportBound.Store(1)
}

// SetTransportConfigured updates the live USB configuration state and Bulk
// endpoint max packet size (64 for Full-Speed, 512 for High-Speed).
func SetTransportConfigured(configured bool, maxPkt uint16) {
	if maxPkt != 0 {
		transportMaxPkt = maxPkt
	}
	if configured {
		txBusy.Store(0)
		transportConfigured.Store(1)
	} else {
		transportConfigured.Store(0)
		txBusy.Store(0)
	}
}

// OnBusReset clears pending TX waits and resets RSP framing across USB bus resets.
func OnBusReset() {
	transportConfigured.Store(0)
	txBusy.Store(0)
	ResetSessionState()
	ElevateUSBPriorities()
}

// OnTxComplete notifies a halted DebugMonitor TX wait loop that the Bulk IN
// chunk finished transmitting on the wire.
func OnTxComplete() {
	txBusy.Store(0)
}

func transportSetFrozen(frozen bool) {
	if transportFreezeFn != nil {
		transportFreezeFn(transportCtx, frozen)
	}
}

func transportSendAll(data []byte) {
	if len(data) == 0 || transportSendFn == nil || transportConfigured.Load() == 0 {
		return
	}
	// Send in <= 64-byte chunks so every transfer fits inside any controller's
	// per-endpoint FIFO/staging buffer (Full-Speed 64B, RP2350 256B, DWC2 256B).
	const limit = 64

	off := 0
	for off < len(data) {
		if transportConfigured.Load() == 0 {
			return
		}
		n := len(data) - off
		if n > limit {
			n = limit
		}
		isLast := (off + n) == len(data)
		zlp := isLast && uint16(n) == transportMaxPkt

		pm := disableIRQs()
		if transportConfigured.Load() == 0 {
			restoreIRQs(pm)
			return
		}
		txBusy.Store(1)
		transportSendFn(transportCtx, transportEP, data[off:off+n], zlp)
		restoreIRQs(pm)

		for {
			pm = disableIRQs()
			if txBusy.Load() == 0 || transportConfigured.Load() == 0 {
				restoreIRQs(pm)
				break
			}
			wfi()
			restoreIRQs(pm)
		}
		off += n
	}
}

// -----------------------------------------------------------------------------
// Minimal standalone 1-EP Vendor Bulk WinUSB responder (used by init_standalone.go
// when user firmware does not configure its own composite/CDC/HID USB device).
// -----------------------------------------------------------------------------

const (
	stdReqGetDescriptor    uint8 = 0x06
	stdReqGetConfiguration uint8 = 0x08
	stdReqSetAddress       uint8 = 0x05
	stdReqSetConfiguration uint8 = 0x09
	stdReqGetInterface     uint8 = 0x0A
	stdReqSetInterface     uint8 = 0x0B
	stdReqGetStatus        uint8 = 0x00

	stdDescDevice          uint8 = 0x01
	stdDescConfiguration   uint8 = 0x02
	stdDescString          uint8 = 0x03
	stdDescInterface       uint8 = 0x04
	stdDescEndpoint        uint8 = 0x05
	stdDescDeviceQualifier uint8 = 0x06
	stdDescOtherSpeed      uint8 = 0x07
	stdDescBOS             uint8 = 0x0F
	stdDescDeviceCap       uint8 = 0x10

	standaloneEP uint8 = 1
)

var standaloneMSOS20UUID = [16]byte{
	0xDF, 0x60, 0xDD, 0xD8, 0x89, 0x45, 0xC7, 0x4C,
	0x9C, 0xD2, 0x65, 0x9D, 0x9E, 0x64, 0x8A, 0x9F,
}

type standaloneUSB struct {
	ctrl       usb.DeviceController
	active     atomic.Uint32
	ep0Buf     [68]byte
	serialBuf  [32]byte
	cfgBuf     [32]byte
	msosBuf    [168]byte
	msosLen    uint16
}

var standaloneDev standaloneUSB

func standaloneSendChunk(ctx unsafe.Pointer, ep uint8, data []byte, zlpIfExact bool) {
	s := (*standaloneUSB)(ctx)
	if s.ctrl != nil {
		s.ctrl.Send(ep, data, zlpIfExact)
	}
}

func startStandaloneController(ctrl usb.DeviceController) {
	if ctrl == nil || TransportBound() {
		return
	}
	standaloneDev.ctrl = ctrl
	standaloneDev.msosLen = buildStandaloneMSOS20(&standaloneDev.msosBuf)
	standaloneDev.active.Store(1)

	maxPkt := uint16(64)
	if ctrl.Speed() == usb.HighSpeed {
		maxPkt = 512
	}
	BindCompositeTransport(
		unsafe.Pointer(&standaloneDev),
		standaloneEP,
		maxPkt,
		standaloneSendChunk,
		nil,
	)

	ctrl.SetCallbacks(usb.DeviceCallbacks{
		Context:            unsafe.Pointer(&standaloneDev),
		OnBusReset:         standaloneOnBusReset,
		OnSetup:            standaloneOnSetup,
		OnTransferComplete: standaloneOnTransfer,
	})
	_ = ctrl.Start()
	ElevateUSBPriorities()
}

// StopStandaloneForComposite detaches the standalone fallback responder if an
// application later starts its own composite.Device on the USB controller.
func StopStandaloneForComposite() {
	if standaloneDev.active.Swap(0) == 0 {
		return
	}
	SetTransportConfigured(false, 64)
	if standaloneDev.ctrl != nil {
		standaloneDev.ctrl.Stop()
	}
}

func standaloneOnBusReset(ctx unsafe.Pointer) {
	_ = ctx
	OnBusReset()
}

func standaloneOnTransfer(ctx unsafe.Pointer, ep uint8, dirIn bool, data []byte) {
	s := (*standaloneUSB)(ctx)
	if ep == 0 {
		return
	}
	if ep == standaloneEP {
		if dirIn {
			OnTxComplete()
		} else {
			if len(data) > 0 {
				OnRxPacket(data)
			}
			s.ctrl.ArmOut(standaloneEP)
		}
	}
}

func standaloneEP0Send(ctrl usb.DeviceController, data []byte, wLength uint16) {
	n := len(data)
	zlp := false
	if int(wLength) < n {
		n = int(wLength)
	} else if int(wLength) > n {
		zlp = true
	}
	ctrl.ArmOut(0)
	ctrl.Send(0, data[:n], zlp)
}

func standaloneOnSetup(ctx unsafe.Pointer, setup usb.SetupPacket) {
	s := (*standaloneUSB)(ctx)
	ctrl := s.ctrl
	if ctrl == nil {
		return
	}

	reqType := setup.RequestType & 0x60
	recip := setup.RequestType & 0x1F
	dirIn := (setup.RequestType & 0x80) != 0

	// MS OS 2.0 WinUSB Vendor request on EP0.
	if reqType == 0x40 && dirIn && setup.Request == standaloneMSOSVendorCode && setup.Index == 0x0007 {
		standaloneEP0Send(ctrl, s.msosBuf[:s.msosLen], setup.Length)
		return
	}

	if reqType != 0x00 {
		ctrl.Stall(0)
		return
	}

	switch setup.Request {
	case stdReqSetAddress:
		ctrl.SetAddress(uint8(setup.Value & 0x7F))
		ctrl.SendZLP(0)

	case stdReqGetDescriptor:
		if !dirIn {
			ctrl.Stall(0)
			return
		}
		descType := uint8(setup.Value >> 8)
		descIdx := uint8(setup.Value & 0xFF)
		hs := ctrl.Speed() == usb.HighSpeed
		switch descType {
		case stdDescDevice:
			standaloneEP0Send(ctrl, buildStandaloneDeviceDesc(&s.ep0Buf, stdDescDevice), setup.Length)
		case stdDescDeviceQualifier:
			standaloneEP0Send(ctrl, buildStandaloneDeviceDesc(&s.ep0Buf, stdDescDeviceQualifier), setup.Length)
		case stdDescConfiguration:
			standaloneEP0Send(ctrl, buildStandaloneConfigDesc(&s.cfgBuf, stdDescConfiguration, hs), setup.Length)
		case stdDescOtherSpeed:
			standaloneEP0Send(ctrl, buildStandaloneConfigDesc(&s.cfgBuf, stdDescOtherSpeed, !hs), setup.Length)
		case stdDescBOS:
			standaloneEP0Send(ctrl, buildStandaloneBOSDesc(&s.ep0Buf, s.msosLen), setup.Length)
		case stdDescString:
			data, ok := buildStandaloneStringDesc(s, descIdx)
			if !ok {
				ctrl.Stall(0)
				return
			}
			standaloneEP0Send(ctrl, data, setup.Length)
		default:
			ctrl.Stall(0)
		}

	case stdReqSetConfiguration:
		cfgVal := uint8(setup.Value & 0xFF)
		if cfgVal == 0 {
			SetTransportConfigured(false, 64)
			ctrl.SendZLP(0)
			return
		}
		if cfgVal != 1 {
			ctrl.Stall(0)
			return
		}
		maxPkt := uint16(64)
		if ctrl.Speed() == usb.HighSpeed {
			maxPkt = 512
		}
		ctrl.ConfigureEndpoint(standaloneEP, usb.EndpointBulk, true, true, maxPkt)
		ctrl.ArmOut(standaloneEP)
		SetTransportConfigured(true, maxPkt)
		ctrl.SendZLP(0)

	case stdReqGetConfiguration:
		if transportConfigured.Load() != 0 {
			s.ep0Buf[0] = 1
		} else {
			s.ep0Buf[0] = 0
		}
		standaloneEP0Send(ctrl, s.ep0Buf[:1], setup.Length)

	case stdReqGetStatus:
		s.ep0Buf[0] = 0
		s.ep0Buf[1] = 0
		standaloneEP0Send(ctrl, s.ep0Buf[:2], setup.Length)

	case stdReqGetInterface:
		if recip == 1 && setup.Index == 0 {
			s.ep0Buf[0] = 0
			standaloneEP0Send(ctrl, s.ep0Buf[:1], setup.Length)
			return
		}
		ctrl.Stall(0)

	case stdReqSetInterface:
		if recip == 1 && setup.Index == 0 && setup.Value == 0 {
			ctrl.SendZLP(0)
			return
		}
		ctrl.Stall(0)

	default:
		ctrl.Stall(0)
	}
}

func buildStandaloneDeviceDesc(dst *[68]byte, descType uint8) []byte {
	dst[1] = descType
	dst[2] = 0x01 // USB 2.01 (enables BOS / MS OS 2.0 query)
	dst[3] = 0x02
	dst[4] = 0x00 // Per-interface class
	dst[5] = 0x00
	dst[6] = 0x00
	dst[7] = 64
	if descType == stdDescDeviceQualifier {
		dst[0] = 10
		dst[8] = 1
		dst[9] = 0
		return dst[:10]
	}
	dst[0] = 18
	dst[8] = byte(StandaloneVendorID & 0xFF)
	dst[9] = byte(StandaloneVendorID >> 8)
	dst[10] = byte(StandaloneProductID & 0xFF)
	dst[11] = byte(StandaloneProductID >> 8)
	dst[12] = 0x00
	dst[13] = 0x01
	dst[14] = 1 // Manufacturer
	dst[15] = 2 // Product
	dst[16] = 3 // Serial
	dst[17] = 1 // bNumConfigurations
	return dst[:18]
}

func buildStandaloneConfigDesc(dst *[32]byte, descType uint8, hs bool) []byte {
	maxPkt := uint16(64)
	if hs {
		maxPkt = 512
	}
	// Configuration Descriptor (9 bytes)
	dst[0] = 9
	dst[1] = descType
	dst[2] = 32
	dst[3] = 0
	dst[4] = 1    // bNumInterfaces
	dst[5] = 1    // bConfigurationValue
	dst[6] = 0    // iConfiguration
	dst[7] = 0x80 // Bus-powered
	dst[8] = 250  // 500 mA

	// Interface Descriptor (9 bytes)
	dst[9] = 9
	dst[10] = stdDescInterface
	dst[11] = 0 // bInterfaceNumber
	dst[12] = 0 // bAlternateSetting
	dst[13] = 2 // bNumEndpoints (Bulk OUT + Bulk IN)
	dst[14] = USBInterfaceClass
	dst[15] = USBInterfaceSubClass
	dst[16] = USBInterfaceProtocol
	dst[17] = 4 // iInterface ("SiGo GDB")

	// Bulk OUT Endpoint (7 bytes)
	dst[18] = 7
	dst[19] = stdDescEndpoint
	dst[20] = standaloneEP
	dst[21] = 0x02 // bmAttributes: Bulk
	dst[22] = byte(maxPkt)
	dst[23] = byte(maxPkt >> 8)
	dst[24] = 0

	// Bulk IN Endpoint (7 bytes)
	dst[25] = 7
	dst[26] = stdDescEndpoint
	dst[27] = 0x80 | standaloneEP
	dst[28] = 0x02 // bmAttributes: Bulk
	dst[29] = byte(maxPkt)
	dst[30] = byte(maxPkt >> 8)
	dst[31] = 0
	return dst[:32]
}

func buildStandaloneBOSDesc(dst *[68]byte, msosLen uint16) []byte {
	// BOS Header (5 bytes) + MS OS 2.0 Platform Capability (28 bytes) = 33 bytes
	dst[0] = 5
	dst[1] = stdDescBOS
	dst[2] = 33
	dst[3] = 0
	dst[4] = 1

	dst[5] = 28
	dst[6] = stdDescDeviceCap
	dst[7] = 0x05 // Platform capability
	dst[8] = 0x00
	for i := 0; i < 16; i++ {
		dst[9+i] = standaloneMSOS20UUID[i]
	}
	// Windows 8.1+ (0x06030000 LE)
	dst[25] = 0x00
	dst[26] = 0x00
	dst[27] = 0x03
	dst[28] = 0x06
	dst[29] = byte(msosLen)
	dst[30] = byte(msosLen >> 8)
	dst[31] = standaloneMSOSVendorCode
	dst[32] = 0x00
	return dst[:33]
}

func buildStandaloneMSOS20(dst *[168]byte) uint16 {
	const propName = "DeviceInterfaceGUIDs"
	pos := 0
	put16 := func(v uint16) {
		dst[pos] = byte(v)
		dst[pos+1] = byte(v >> 8)
		pos += 2
	}

	// Set header (10 bytes)
	put16(10)
	put16(0x0000)
	put16(0x0000)
	put16(0x0603)
	put16(0) // patched below

	// Compatible ID "WINUSB" (20 bytes)
	put16(20)
	put16(0x0003)
	dst[pos+0] = 'W'
	dst[pos+1] = 'I'
	dst[pos+2] = 'N'
	dst[pos+3] = 'U'
	dst[pos+4] = 'S'
	dst[pos+5] = 'B'
	for i := 6; i < 16; i++ {
		dst[pos+i] = 0
	}
	pos += 16

	// REG_MULTI_SZ DeviceInterfaceGUIDs
	nameBytes := uint16((len(propName) + 1) * 2)
	dataBytes := uint16((len(USBWinUSBGUID) + 2) * 2)
	put16(10 + nameBytes + dataBytes)
	put16(0x0004)
	put16(0x0007) // REG_MULTI_SZ
	put16(nameBytes)
	for i := 0; i < len(propName); i++ {
		dst[pos] = propName[i]
		dst[pos+1] = 0
		pos += 2
	}
	put16(0)
	put16(dataBytes)
	for i := 0; i < len(USBWinUSBGUID); i++ {
		dst[pos] = USBWinUSBGUID[i]
		dst[pos+1] = 0
		pos += 2
	}
	put16(0)
	put16(0)

	total := uint16(pos)
	dst[8] = byte(total)
	dst[9] = byte(total >> 8)
	return total
}

func writeASCIIUTF16String(dst *[68]byte, s string) []byte {
	n := len(s)
	if n > 32 {
		n = 32
	}
	total := 2 + n*2
	dst[0] = byte(total)
	dst[1] = stdDescString
	for i := 0; i < n; i++ {
		dst[2+i*2] = s[i]
		dst[2+i*2+1] = 0
	}
	return dst[:total]
}

func buildStandaloneStringDesc(s *standaloneUSB, idx uint8) ([]byte, bool) {
	switch idx {
	case 0:
		s.ep0Buf[0] = 4
		s.ep0Buf[1] = stdDescString
		s.ep0Buf[2] = 0x09
		s.ep0Buf[3] = 0x04
		return s.ep0Buf[:4], true
	case 1:
		return writeASCIIUTF16String(&s.ep0Buf, "SiGo"), true
	case 2:
		return writeASCIIUTF16String(&s.ep0Buf, "SiGo GDB Device"), true
	case 3:
		n := s.ctrl.SerialNumber(s.serialBuf[:])
		if n <= 0 {
			return writeASCIIUTF16String(&s.ep0Buf, "SIGO-GDB"), true
		}
		if n > 32 {
			n = 32
		}
		total := 2 + n*2
		s.ep0Buf[0] = byte(total)
		s.ep0Buf[1] = stdDescString
		for i := 0; i < n; i++ {
			s.ep0Buf[2+i*2] = s.serialBuf[i]
			s.ep0Buf[2+i*2+1] = 0
		}
		return s.ep0Buf[:total], true
	case 4:
		return writeASCIIUTF16String(&s.ep0Buf, USBInterfaceName), true
	default:
		return nil, false
	}
}
