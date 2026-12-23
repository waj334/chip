//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package emac_mac

import (
	"unsafe"
	"volatile"
)

var (
	EmacMac = (*_emacMac)(unsafe.Pointer(uintptr(0x3ff6a000)))
)

type _emacMac struct {
	Emacconfig           RegisterEmacconfigType
	Emacff               RegisterEmacffType
	_                    [8]byte
	Emacgmiiaddr         RegisterEmacgmiiaddrType
	Emacmiidata          RegisterEmacmiidataType
	Emacfc               RegisterEmacfcType
	_                    [8]byte
	Emacdebug            RegisterEmacdebugType
	Pmtrwuffr            RegisterPmtrwuffrType
	Pmtcsr               RegisterPmtcsrType
	Emaclpicrs           RegisterEmaclpicrsType
	Emaclpitimerscontrol RegisterEmaclpitimerscontrolType
	Emacints             RegisterEmacintsType
	Emacintmask          RegisterEmacintmaskType
	Emacaddr0high        RegisterEmacaddr0highType
	Emacaddr0low         RegisterEmacaddr0lowType
	Emacaddr1high        RegisterEmacaddr1highType
	Emacaddr1low         RegisterEmacaddr1lowType
	Emacaddr2high        RegisterEmacaddr2highType
	Emacaddr2low         RegisterEmacaddr2lowType
	Emacaddr3high        RegisterEmacaddr3highType
	Emacaddr3low         RegisterEmacaddr3lowType
	Emacaddr4high        RegisterEmacaddr4highType
	Emacaddr4low         RegisterEmacaddr4lowType
	Emacaddr5high        RegisterEmacaddr5highType
	Emacaddr5low         RegisterEmacaddr5lowType
	Emacaddr6high        RegisterEmacaddr6highType
	Emacaddr6low         RegisterEmacaddr6lowType
	Emacaddr7high        RegisterEmacaddr7highType
	Emacaddr7low         RegisterEmacaddr7lowType
	_                    [88]byte
	Emaccstatus          RegisterEmaccstatusType
	Emacwdogto           RegisterEmacwdogtoType
}

// RegisterEmacconfigType MAC configuration
type RegisterEmacconfigType uint32

func (r *RegisterEmacconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacconfigFieldPltfShift = 0
	RegisterEmacconfigFieldPltfMask  = 0x3
)

// GetPltf These bits control the number of preamble bytes that are added to the beginning of every Transmit frame. The preamble reduction occurs only when the MAC is operating in the full-duplex mode.2'b00: 7 bytes of preamble. 2'b01: 5 bytes of preamble. 2'b10: 3 bytes of preamble.
func (r *RegisterEmacconfigType) GetPltf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldPltfMask) >> RegisterEmacconfigFieldPltfShift)
}

// SetPltf These bits control the number of preamble bytes that are added to the beginning of every Transmit frame. The preamble reduction occurs only when the MAC is operating in the full-duplex mode.2'b00: 7 bytes of preamble. 2'b01: 5 bytes of preamble. 2'b10: 3 bytes of preamble.
func (r *RegisterEmacconfigType) SetPltf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldPltfMask)|(uint32(value)<<RegisterEmacconfigFieldPltfShift))
}

const (
	RegisterEmacconfigFieldRxShift = 2
	RegisterEmacconfigFieldRxMask  = 0x4
)

// GetRx When this bit is set the receiver state machine of the MAC is enabled for receiving frames from the MII. When this bit is reset the MAC receive state machine is disabled after the completion of the reception of the current frame and does not receive any further frames from the MII.
func (r *RegisterEmacconfigType) GetRx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldRxMask) != 0
}

// SetRx When this bit is set the receiver state machine of the MAC is enabled for receiving frames from the MII. When this bit is reset the MAC receive state machine is disabled after the completion of the reception of the current frame and does not receive any further frames from the MII.
func (r *RegisterEmacconfigType) SetRx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldRxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldRxMask)
	}
}

const (
	RegisterEmacconfigFieldTxShift = 3
	RegisterEmacconfigFieldTxMask  = 0x8
)

// GetTx When this bit is set the transmit state machine of the MAC is enabled for transmission on the MII. When this bit is reset the MAC transmit state machine is disabled after the completion of the transmission of the current frame and does not transmit any further frames.
func (r *RegisterEmacconfigType) GetTx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldTxMask) != 0
}

// SetTx When this bit is set the transmit state machine of the MAC is enabled for transmission on the MII. When this bit is reset the MAC transmit state machine is disabled after the completion of the transmission of the current frame and does not transmit any further frames.
func (r *RegisterEmacconfigType) SetTx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldTxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldTxMask)
	}
}

const (
	RegisterEmacconfigFieldDeferralcheckShift = 4
	RegisterEmacconfigFieldDeferralcheckMask  = 0x10
)

// GetDeferralcheck Deferral Check.
func (r *RegisterEmacconfigType) GetDeferralcheck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldDeferralcheckMask) != 0
}

// SetDeferralcheck Deferral Check.
func (r *RegisterEmacconfigType) SetDeferralcheck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldDeferralcheckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldDeferralcheckMask)
	}
}

const (
	RegisterEmacconfigFieldBackofflimitShift = 5
	RegisterEmacconfigFieldBackofflimitMask  = 0x60
)

// GetBackofflimit The Back-Off limit determines the random integer number (r) of slot time delays (512 bit times for 10/100 Mbps) for which the MAC waits before rescheduling a transmission attempt during retries after a collision. This bit is applicable only in the half-duplex mode. 00: k= min (n 10). 01: k = min (n 8). 10: k = min (n 4). 11: k = min (n 1) n = retransmission attempt. The random integer r takes the value in the Range 0 ~ 2000.
func (r *RegisterEmacconfigType) GetBackofflimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldBackofflimitMask) >> RegisterEmacconfigFieldBackofflimitShift)
}

// SetBackofflimit The Back-Off limit determines the random integer number (r) of slot time delays (512 bit times for 10/100 Mbps) for which the MAC waits before rescheduling a transmission attempt during retries after a collision. This bit is applicable only in the half-duplex mode. 00: k= min (n 10). 01: k = min (n 8). 10: k = min (n 4). 11: k = min (n 1) n = retransmission attempt. The random integer r takes the value in the Range 0 ~ 2000.
func (r *RegisterEmacconfigType) SetBackofflimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldBackofflimitMask)|(uint32(value)<<RegisterEmacconfigFieldBackofflimitShift))
}

const (
	RegisterEmacconfigFieldPadcrcstripShift = 7
	RegisterEmacconfigFieldPadcrcstripMask  = 0x80
)

// GetPadcrcstrip When this bit is set the MAC strips the Pad or FCS field on the incoming frames only if the value of the length field is less than 1 536 bytes. All received frames with length field greater than or equal to 1 536 bytes are passed to the application without stripping the Pad or FCS field. When this bit is reset the MAC passes all incoming frames without modifying them to the Host.
func (r *RegisterEmacconfigType) GetPadcrcstrip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldPadcrcstripMask) != 0
}

// SetPadcrcstrip When this bit is set the MAC strips the Pad or FCS field on the incoming frames only if the value of the length field is less than 1 536 bytes. All received frames with length field greater than or equal to 1 536 bytes are passed to the application without stripping the Pad or FCS field. When this bit is reset the MAC passes all incoming frames without modifying them to the Host.
func (r *RegisterEmacconfigType) SetPadcrcstrip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldPadcrcstripMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldPadcrcstripMask)
	}
}

const (
	RegisterEmacconfigFieldRetryShift = 9
	RegisterEmacconfigFieldRetryMask  = 0x200
)

// GetRetry When this bit is set the MAC attempts only one transmission. When a collision occurs on the MII interface the MAC ignores the current frame transmission and reports a Frame Abort with excessive collision error in the transmit frame status. When this bit is reset the MAC attempts retries based on the settings of the BL field (Bits [6:5]). This bit is applicable only in the half-duplex Mode.
func (r *RegisterEmacconfigType) GetRetry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldRetryMask) != 0
}

// SetRetry When this bit is set the MAC attempts only one transmission. When a collision occurs on the MII interface the MAC ignores the current frame transmission and reports a Frame Abort with excessive collision error in the transmit frame status. When this bit is reset the MAC attempts retries based on the settings of the BL field (Bits [6:5]). This bit is applicable only in the half-duplex Mode.
func (r *RegisterEmacconfigType) SetRetry(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldRetryMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldRetryMask)
	}
}

const (
	RegisterEmacconfigFieldRxipcoffloadShift = 10
	RegisterEmacconfigFieldRxipcoffloadMask  = 0x400
)

// GetRxipcoffload When this bit is set the MAC calculates the 16-bit one's complement of the one's complement sum of all received Ethernet frame payloads. It also checks whether the IPv4 Header checksum (assumed to be bytes 25/26 or 29/30 (VLAN-tagged) of the received Ethernet frame) is correct for the received frame and gives the status in the receive status word. The MAC also appends the 16-bit checksum calculated for the IP header datagram payload (bytes after the IPv4 header) and appends it to the Ethernet frame transferred to the application (when Type 2 COE is deselected). When this bit is reset this function is disabled.
func (r *RegisterEmacconfigType) GetRxipcoffload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldRxipcoffloadMask) != 0
}

// SetRxipcoffload When this bit is set the MAC calculates the 16-bit one's complement of the one's complement sum of all received Ethernet frame payloads. It also checks whether the IPv4 Header checksum (assumed to be bytes 25/26 or 29/30 (VLAN-tagged) of the received Ethernet frame) is correct for the received frame and gives the status in the receive status word. The MAC also appends the 16-bit checksum calculated for the IP header datagram payload (bytes after the IPv4 header) and appends it to the Ethernet frame transferred to the application (when Type 2 COE is deselected). When this bit is reset this function is disabled.
func (r *RegisterEmacconfigType) SetRxipcoffload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldRxipcoffloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldRxipcoffloadMask)
	}
}

const (
	RegisterEmacconfigFieldDuplexShift = 11
	RegisterEmacconfigFieldDuplexMask  = 0x800
)

// GetDuplex When this bit is set the MAC operates in the full-duplex mode where it can transmit and receive simultaneously. This bit is read only with default value of 1'b1 in the full-duplex-mode.
func (r *RegisterEmacconfigType) GetDuplex() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldDuplexMask) != 0
}

// SetDuplex When this bit is set the MAC operates in the full-duplex mode where it can transmit and receive simultaneously. This bit is read only with default value of 1'b1 in the full-duplex-mode.
func (r *RegisterEmacconfigType) SetDuplex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldDuplexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldDuplexMask)
	}
}

const (
	RegisterEmacconfigFieldLoopbackShift = 12
	RegisterEmacconfigFieldLoopbackMask  = 0x1000
)

// GetLoopback When this bit is set the MAC operates in the loopback mode MII. The MII Receive clock input (CLK_RX) is required for the loopback to work properly because the transmit clock is not looped-back internally.
func (r *RegisterEmacconfigType) GetLoopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldLoopbackMask) != 0
}

// SetLoopback When this bit is set the MAC operates in the loopback mode MII. The MII Receive clock input (CLK_RX) is required for the loopback to work properly because the transmit clock is not looped-back internally.
func (r *RegisterEmacconfigType) SetLoopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldLoopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldLoopbackMask)
	}
}

const (
	RegisterEmacconfigFieldRxownShift = 13
	RegisterEmacconfigFieldRxownMask  = 0x2000
)

// GetRxown When this bit is set the MAC disables the reception of frames when the TX_EN is asserted in the half-duplex mode. When this bit is reset the MAC receives all packets that are given by the PHY while transmitting. This bit is not applicable if the MAC is operating in the full duplex mode.
func (r *RegisterEmacconfigType) GetRxown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldRxownMask) != 0
}

// SetRxown When this bit is set the MAC disables the reception of frames when the TX_EN is asserted in the half-duplex mode. When this bit is reset the MAC receives all packets that are given by the PHY while transmitting. This bit is not applicable if the MAC is operating in the full duplex mode.
func (r *RegisterEmacconfigType) SetRxown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldRxownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldRxownMask)
	}
}

const (
	RegisterEmacconfigFieldFespeedShift = 14
	RegisterEmacconfigFieldFespeedMask  = 0x4000
)

// GetFespeed This bit selects the speed in the MII RMII interface. 0: 10 Mbps. 1: 100 Mbps.
func (r *RegisterEmacconfigType) GetFespeed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldFespeedMask) != 0
}

// SetFespeed This bit selects the speed in the MII RMII interface. 0: 10 Mbps. 1: 100 Mbps.
func (r *RegisterEmacconfigType) SetFespeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldFespeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldFespeedMask)
	}
}

const (
	RegisterEmacconfigFieldMiiShift = 15
	RegisterEmacconfigFieldMiiMask  = 0x8000
)

// GetMii This bit selects the Ethernet line speed. It should be set to 1 for 10 or 100 Mbps operations.In 10 or 100 Mbps operations this bit along with FES(EMACFESPEED) bit it selects the exact linespeed. In the 10/100 Mbps-only operations the bit is always 1.
func (r *RegisterEmacconfigType) GetMii() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldMiiMask) != 0
}

// SetMii This bit selects the Ethernet line speed. It should be set to 1 for 10 or 100 Mbps operations.In 10 or 100 Mbps operations this bit along with FES(EMACFESPEED) bit it selects the exact linespeed. In the 10/100 Mbps-only operations the bit is always 1.
func (r *RegisterEmacconfigType) SetMii(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldMiiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldMiiMask)
	}
}

const (
	RegisterEmacconfigFieldDisablecrsShift = 16
	RegisterEmacconfigFieldDisablecrsMask  = 0x10000
)

// GetDisablecrs When set high this bit makes the MAC transmitter ignore the MII CRS signal during frame transmission in the half-duplex mode. This request results in no errors generated because of Loss of Carrier or No Carrier during such transmission. When this bit is low the MAC transmitter generates such errors because of Carrier Sense and can even abort the transmissions.
func (r *RegisterEmacconfigType) GetDisablecrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldDisablecrsMask) != 0
}

// SetDisablecrs When set high this bit makes the MAC transmitter ignore the MII CRS signal during frame transmission in the half-duplex mode. This request results in no errors generated because of Loss of Carrier or No Carrier during such transmission. When this bit is low the MAC transmitter generates such errors because of Carrier Sense and can even abort the transmissions.
func (r *RegisterEmacconfigType) SetDisablecrs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldDisablecrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldDisablecrsMask)
	}
}

const (
	RegisterEmacconfigFieldInterframegapShift = 17
	RegisterEmacconfigFieldInterframegapMask  = 0xe0000
)

// GetInterframegap These bits control the minimum IFG between frames during transmission. 3'b000: 96 bit times. 3'b001: 88 bit times. 3'b010: 80 bit times. 3'b111: 40 bit times. In the half-duplex mode the minimum IFG can be configured only for 64 bit times (IFG = 100). Lower values are not considered.
func (r *RegisterEmacconfigType) GetInterframegap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldInterframegapMask) >> RegisterEmacconfigFieldInterframegapShift)
}

// SetInterframegap These bits control the minimum IFG between frames during transmission. 3'b000: 96 bit times. 3'b001: 88 bit times. 3'b010: 80 bit times. 3'b111: 40 bit times. In the half-duplex mode the minimum IFG can be configured only for 64 bit times (IFG = 100). Lower values are not considered.
func (r *RegisterEmacconfigType) SetInterframegap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldInterframegapMask)|(uint32(value)<<RegisterEmacconfigFieldInterframegapShift))
}

const (
	RegisterEmacconfigFieldJumboframeShift = 20
	RegisterEmacconfigFieldJumboframeMask  = 0x100000
)

// GetJumboframe When this bit is set the MAC allows Jumbo frames of 9 018 bytes (9 022 bytes for VLAN tagged frames) without reporting a giant frame error in the receive frame status.
func (r *RegisterEmacconfigType) GetJumboframe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldJumboframeMask) != 0
}

// SetJumboframe When this bit is set the MAC allows Jumbo frames of 9 018 bytes (9 022 bytes for VLAN tagged frames) without reporting a giant frame error in the receive frame status.
func (r *RegisterEmacconfigType) SetJumboframe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldJumboframeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldJumboframeMask)
	}
}

const (
	RegisterEmacconfigFieldJabberShift = 22
	RegisterEmacconfigFieldJabberMask  = 0x400000
)

// GetJabber When this bit is set the MAC disables the jabber timer on the transmitter. The MAC can transfer frames of up to 16 383 bytes. When this bit is reset the MAC cuts off the transmitter if the application sends out more than 2 048 bytes of data (10 240 if JE is set high) during Transmission.
func (r *RegisterEmacconfigType) GetJabber() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldJabberMask) != 0
}

// SetJabber When this bit is set the MAC disables the jabber timer on the transmitter. The MAC can transfer frames of up to 16 383 bytes. When this bit is reset the MAC cuts off the transmitter if the application sends out more than 2 048 bytes of data (10 240 if JE is set high) during Transmission.
func (r *RegisterEmacconfigType) SetJabber(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldJabberMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldJabberMask)
	}
}

const (
	RegisterEmacconfigFieldWatchdogShift = 23
	RegisterEmacconfigFieldWatchdogMask  = 0x800000
)

// GetWatchdog When this bit is set the MAC disables the watchdog timer on the receiver. The MAC can receive frames of up to 16 383 bytes. When this bit is reset the MAC does not allow a receive frame which more than 2 048 bytes (10 240 if JE is set high) or the value programmed in Register (Watchdog Timeout Register). The MAC cuts off any bytes received after the watchdog limit number of bytes.
func (r *RegisterEmacconfigType) GetWatchdog() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldWatchdogMask) != 0
}

// SetWatchdog When this bit is set the MAC disables the watchdog timer on the receiver. The MAC can receive frames of up to 16 383 bytes. When this bit is reset the MAC does not allow a receive frame which more than 2 048 bytes (10 240 if JE is set high) or the value programmed in Register (Watchdog Timeout Register). The MAC cuts off any bytes received after the watchdog limit number of bytes.
func (r *RegisterEmacconfigType) SetWatchdog(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldWatchdogMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldWatchdogMask)
	}
}

const (
	RegisterEmacconfigFieldAss2kpShift = 27
	RegisterEmacconfigFieldAss2kpMask  = 0x8000000
)

// GetAss2kp When set the MAC considers all frames with up to 2 000 bytes length as normal packets.When Bit[20] (JE) is not set the MAC considers all received frames of size more than 2K bytes as Giant frames. When this bit is reset and Bit[20] (JE) is not set the MAC considers all received frames of size more than 1 518 bytes (1 522 bytes for tagged) as Giant frames. When Bit[20] is set setting this bit has no effect on Giant Frame status.
func (r *RegisterEmacconfigType) GetAss2kp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldAss2kpMask) != 0
}

// SetAss2kp When set the MAC considers all frames with up to 2 000 bytes length as normal packets.When Bit[20] (JE) is not set the MAC considers all received frames of size more than 2K bytes as Giant frames. When this bit is reset and Bit[20] (JE) is not set the MAC considers all received frames of size more than 1 518 bytes (1 522 bytes for tagged) as Giant frames. When Bit[20] is set setting this bit has no effect on Giant Frame status.
func (r *RegisterEmacconfigType) SetAss2kp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacconfigFieldAss2kpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldAss2kpMask)
	}
}

const (
	RegisterEmacconfigFieldSaircShift = 28
	RegisterEmacconfigFieldSaircMask  = 0x70000000
)

// GetSairc This field controls the source address insertion or replacement for all transmitted frames.Bit[30] specifies which MAC Address register (0 or 1) is used for source address insertion or replacement based on the values of Bits [29:28]: 2'b0x: The input signals mti_sa_ctrl_i and ati_sa_ctrl_i control the SA field generation. 2'b10: If Bit[30] is set to 0 the MAC inserts the content of the MAC Address 0 registers in the SA field of all transmitted frames. If Bit[30] is set to 1 the MAC inserts the content of the MAC Address 1 registers in the SA field of all transmitted frames. 2'b11: If Bit[30] is set to 0 the MAC replaces the content of the MAC Address 0 registers in the SA field of all transmitted frames. If Bit[30] is set to 1 the MAC replaces the content of the MAC Address 1 registers in the SA field of all transmitted frames.
func (r *RegisterEmacconfigType) GetSairc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacconfigFieldSaircMask) >> RegisterEmacconfigFieldSaircShift)
}

// SetSairc This field controls the source address insertion or replacement for all transmitted frames.Bit[30] specifies which MAC Address register (0 or 1) is used for source address insertion or replacement based on the values of Bits [29:28]: 2'b0x: The input signals mti_sa_ctrl_i and ati_sa_ctrl_i control the SA field generation. 2'b10: If Bit[30] is set to 0 the MAC inserts the content of the MAC Address 0 registers in the SA field of all transmitted frames. If Bit[30] is set to 1 the MAC inserts the content of the MAC Address 1 registers in the SA field of all transmitted frames. 2'b11: If Bit[30] is set to 0 the MAC replaces the content of the MAC Address 0 registers in the SA field of all transmitted frames. If Bit[30] is set to 1 the MAC replaces the content of the MAC Address 1 registers in the SA field of all transmitted frames.
func (r *RegisterEmacconfigType) SetSairc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacconfigFieldSaircMask)|(uint32(value)<<RegisterEmacconfigFieldSaircShift))
}

// RegisterEmacffType Frame filter settings
type RegisterEmacffType uint32

func (r *RegisterEmacffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacffFieldPmodeShift = 0
	RegisterEmacffFieldPmodeMask  = 0x1
)

// GetPmode When this bit is set the Address Filter module passes all incoming frames irrespective of the destination or source address. The SA or DA Filter Fails status bits of the Receive Status Word are always cleared when PR(PRI_RATIO) is set.
func (r *RegisterEmacffType) GetPmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldPmodeMask) != 0
}

// SetPmode When this bit is set the Address Filter module passes all incoming frames irrespective of the destination or source address. The SA or DA Filter Fails status bits of the Receive Status Word are always cleared when PR(PRI_RATIO) is set.
func (r *RegisterEmacffType) SetPmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldPmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldPmodeMask)
	}
}

const (
	RegisterEmacffFieldDaifShift = 3
	RegisterEmacffFieldDaifMask  = 0x8
)

// GetDaif When this bit is set the Address Check block operates in inverse filtering mode for the DA address comparison for both unicast and multicast frames. When reset normal filtering of frames is performed.
func (r *RegisterEmacffType) GetDaif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldDaifMask) != 0
}

// SetDaif When this bit is set the Address Check block operates in inverse filtering mode for the DA address comparison for both unicast and multicast frames. When reset normal filtering of frames is performed.
func (r *RegisterEmacffType) SetDaif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldDaifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldDaifMask)
	}
}

const (
	RegisterEmacffFieldPamShift = 4
	RegisterEmacffFieldPamMask  = 0x10
)

// GetPam When set this bit indicates that all received frames with a multicast destination address (first bit in the destination address field is '1') are passed.
func (r *RegisterEmacffType) GetPam() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldPamMask) != 0
}

// SetPam When set this bit indicates that all received frames with a multicast destination address (first bit in the destination address field is '1') are passed.
func (r *RegisterEmacffType) SetPam(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldPamMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldPamMask)
	}
}

const (
	RegisterEmacffFieldDbfShift = 5
	RegisterEmacffFieldDbfMask  = 0x20
)

// GetDbf When this bit is set the AFM(Address Filtering Module) module blocks all incoming broadcast frames. In addition it overrides all other filter settings. When this bit is reset the AFM module passes all received broadcast Frames.
func (r *RegisterEmacffType) GetDbf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldDbfMask) != 0
}

// SetDbf When this bit is set the AFM(Address Filtering Module) module blocks all incoming broadcast frames. In addition it overrides all other filter settings. When this bit is reset the AFM module passes all received broadcast Frames.
func (r *RegisterEmacffType) SetDbf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldDbfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldDbfMask)
	}
}

const (
	RegisterEmacffFieldPcfShift = 6
	RegisterEmacffFieldPcfMask  = 0xc0
)

// GetPcf These bits control the forwarding of all control frames (including unicast and multicast Pause frames). 2'b00: MAC filters all control frames from reaching the application. 2'b01: MAC forwards all control frames except Pause frames to application even if they fail the Address filter. 2'b10: MAC forwards all control frames to application even if they fail the Address Filter. 2'b11: MAC forwards control frames that pass the Address Filter.The following conditions should be true for the Pause frames processing: Condition 1: The MAC is in the full-duplex mode and flow control is enabled by setting Bit 2 (RFE) of Register (Flow Control Register) to 1. Condition 2: The destination address (DA) of the received frame matches the special multicast address or the MAC Address 0 when Bit 3 (UP) of the Register(Flow Control Register) is set. Condition 3: The Type field of the received frame is 0x8808 and the OPCODE field is 0x0001.
func (r *RegisterEmacffType) GetPcf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldPcfMask) >> RegisterEmacffFieldPcfShift)
}

// SetPcf These bits control the forwarding of all control frames (including unicast and multicast Pause frames). 2'b00: MAC filters all control frames from reaching the application. 2'b01: MAC forwards all control frames except Pause frames to application even if they fail the Address filter. 2'b10: MAC forwards all control frames to application even if they fail the Address Filter. 2'b11: MAC forwards control frames that pass the Address Filter.The following conditions should be true for the Pause frames processing: Condition 1: The MAC is in the full-duplex mode and flow control is enabled by setting Bit 2 (RFE) of Register (Flow Control Register) to 1. Condition 2: The destination address (DA) of the received frame matches the special multicast address or the MAC Address 0 when Bit 3 (UP) of the Register(Flow Control Register) is set. Condition 3: The Type field of the received frame is 0x8808 and the OPCODE field is 0x0001.
func (r *RegisterEmacffType) SetPcf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldPcfMask)|(uint32(value)<<RegisterEmacffFieldPcfShift))
}

const (
	RegisterEmacffFieldSaifShift = 8
	RegisterEmacffFieldSaifMask  = 0x100
)

// GetSaif When this bit is set the Address Check block operates in inverse filtering mode for the SA address comparison. The frames whose SA matches the SA registers are marked as failing the SA Address filter. When this bit is reset frames whose SA does not match the SA registers are marked as failing the SA Address filter.
func (r *RegisterEmacffType) GetSaif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldSaifMask) != 0
}

// SetSaif When this bit is set the Address Check block operates in inverse filtering mode for the SA address comparison. The frames whose SA matches the SA registers are marked as failing the SA Address filter. When this bit is reset frames whose SA does not match the SA registers are marked as failing the SA Address filter.
func (r *RegisterEmacffType) SetSaif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldSaifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldSaifMask)
	}
}

const (
	RegisterEmacffFieldSafeShift = 9
	RegisterEmacffFieldSafeMask  = 0x200
)

// GetSafe When this bit is set the MAC compares the SA field of the received frames with the values programmed in the enabled SA registers. If the comparison fails the MAC drops the frame. When this bit is reset the MAC forwards the received frame to the application with updated SAF bit of the Rx Status depending on the SA address comparison.
func (r *RegisterEmacffType) GetSafe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldSafeMask) != 0
}

// SetSafe When this bit is set the MAC compares the SA field of the received frames with the values programmed in the enabled SA registers. If the comparison fails the MAC drops the frame. When this bit is reset the MAC forwards the received frame to the application with updated SAF bit of the Rx Status depending on the SA address comparison.
func (r *RegisterEmacffType) SetSafe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldSafeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldSafeMask)
	}
}

const (
	RegisterEmacffFieldReceiveallShift = 31
	RegisterEmacffFieldReceiveallMask  = 0x80000000
)

// GetReceiveall When this bit is set the MAC Receiver module passes all received frames irrespective of whether they pass the address filter or not to the Application. The result of the SA or DA filtering is updated (pass or fail) in the corresponding bits in the Receive Status Word. When this bit is reset the Receiver module passes only those frames to the Application that pass the SA or DA address Filter.
func (r *RegisterEmacffType) GetReceiveall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacffFieldReceiveallMask) != 0
}

// SetReceiveall When this bit is set the MAC Receiver module passes all received frames irrespective of whether they pass the address filter or not to the Application. The result of the SA or DA filtering is updated (pass or fail) in the corresponding bits in the Receive Status Word. When this bit is reset the Receiver module passes only those frames to the Application that pass the SA or DA address Filter.
func (r *RegisterEmacffType) SetReceiveall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacffFieldReceiveallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacffFieldReceiveallMask)
	}
}

// RegisterEmacgmiiaddrType PHY configuration access
type RegisterEmacgmiiaddrType uint32

func (r *RegisterEmacgmiiaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacgmiiaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacgmiiaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacgmiiaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacgmiiaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacgmiiaddrFieldMiibusyShift = 0
	RegisterEmacgmiiaddrFieldMiibusyMask  = 0x1
)

// GetMiibusy This bit should read logic 0 before writing to PHY Addr Register and PHY data Register.During a PHY register access the software sets this bit to 1'b1 to indicate that a Read or Write access is in progress. PHY data Register is invalid until this bit is cleared by the MAC. Therefore PHY data Register (MII Data) should be kept valid until the MAC clears this bit during a PHY Write operation. Similarly for a read operation the contents of Register 5 are not valid until this bit is cleared. The subsequent read or write operation should happen only after the previous operation is complete. Because there is no acknowledgment from the PHY to MAC after a read or write operation is completed there is no change in the functionality of this bit even when the PHY is not Present.
func (r *RegisterEmacgmiiaddrType) GetMiibusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacgmiiaddrFieldMiibusyMask) != 0
}

// SetMiibusy This bit should read logic 0 before writing to PHY Addr Register and PHY data Register.During a PHY register access the software sets this bit to 1'b1 to indicate that a Read or Write access is in progress. PHY data Register is invalid until this bit is cleared by the MAC. Therefore PHY data Register (MII Data) should be kept valid until the MAC clears this bit during a PHY Write operation. Similarly for a read operation the contents of Register 5 are not valid until this bit is cleared. The subsequent read or write operation should happen only after the previous operation is complete. Because there is no acknowledgment from the PHY to MAC after a read or write operation is completed there is no change in the functionality of this bit even when the PHY is not Present.
func (r *RegisterEmacgmiiaddrType) SetMiibusy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacgmiiaddrFieldMiibusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacgmiiaddrFieldMiibusyMask)
	}
}

const (
	RegisterEmacgmiiaddrFieldMiiwriteShift = 1
	RegisterEmacgmiiaddrFieldMiiwriteMask  = 0x2
)

// GetMiiwrite When set this bit indicates to the PHY that this is a Write operation using the MII Data register. If this bit is not set it indicates that this is a Read operation that is placing the data in the MII Data register.
func (r *RegisterEmacgmiiaddrType) GetMiiwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacgmiiaddrFieldMiiwriteMask) != 0
}

// SetMiiwrite When set this bit indicates to the PHY that this is a Write operation using the MII Data register. If this bit is not set it indicates that this is a Read operation that is placing the data in the MII Data register.
func (r *RegisterEmacgmiiaddrType) SetMiiwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacgmiiaddrFieldMiiwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacgmiiaddrFieldMiiwriteMask)
	}
}

const (
	RegisterEmacgmiiaddrFieldMiicsrclkShift = 2
	RegisterEmacgmiiaddrFieldMiicsrclkMask  = 0x3c
)

// GetMiicsrclk CSR clock range: 1.0 MHz ~ 2.5 MHz. 4'b0000: When the APB clock frequency is 80 MHz the MDC clock frequency is APB CLK/42 4'b0011: When the APB clock frequency is 40 MHz the MDC clock frequency is APB CLK/26.
func (r *RegisterEmacgmiiaddrType) GetMiicsrclk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacgmiiaddrFieldMiicsrclkMask) >> RegisterEmacgmiiaddrFieldMiicsrclkShift)
}

// SetMiicsrclk CSR clock range: 1.0 MHz ~ 2.5 MHz. 4'b0000: When the APB clock frequency is 80 MHz the MDC clock frequency is APB CLK/42 4'b0011: When the APB clock frequency is 40 MHz the MDC clock frequency is APB CLK/26.
func (r *RegisterEmacgmiiaddrType) SetMiicsrclk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacgmiiaddrFieldMiicsrclkMask)|(uint32(value)<<RegisterEmacgmiiaddrFieldMiicsrclkShift))
}

const (
	RegisterEmacgmiiaddrFieldMiiregShift = 6
	RegisterEmacgmiiaddrFieldMiiregMask  = 0x7c0
)

// GetMiireg These bits select the desired MII register in the selected PHY device.
func (r *RegisterEmacgmiiaddrType) GetMiireg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacgmiiaddrFieldMiiregMask) >> RegisterEmacgmiiaddrFieldMiiregShift)
}

// SetMiireg These bits select the desired MII register in the selected PHY device.
func (r *RegisterEmacgmiiaddrType) SetMiireg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacgmiiaddrFieldMiiregMask)|(uint32(value)<<RegisterEmacgmiiaddrFieldMiiregShift))
}

const (
	RegisterEmacgmiiaddrFieldMiidevShift = 11
	RegisterEmacgmiiaddrFieldMiidevMask  = 0xf800
)

// GetMiidev This field indicates which of the 32 possible PHY devices are being accessed.
func (r *RegisterEmacgmiiaddrType) GetMiidev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacgmiiaddrFieldMiidevMask) >> RegisterEmacgmiiaddrFieldMiidevShift)
}

// SetMiidev This field indicates which of the 32 possible PHY devices are being accessed.
func (r *RegisterEmacgmiiaddrType) SetMiidev(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacgmiiaddrFieldMiidevMask)|(uint32(value)<<RegisterEmacgmiiaddrFieldMiidevShift))
}

// RegisterEmacmiidataType PHY data read write
type RegisterEmacmiidataType uint32

func (r *RegisterEmacmiidataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacmiidataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacmiidataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacmiidataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacmiidataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacmiidataFieldMiidataShift = 0
	RegisterEmacmiidataFieldMiidataMask  = 0xffff
)

// GetMiidata This field contains the 16-bit data value read from the PHY after a Management Read operation or the 16-bit data value to be written to the PHY before a Management Write operation.
func (r *RegisterEmacmiidataType) GetMiidata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacmiidataFieldMiidataMask) >> RegisterEmacmiidataFieldMiidataShift)
}

// SetMiidata This field contains the 16-bit data value read from the PHY after a Management Read operation or the 16-bit data value to be written to the PHY before a Management Write operation.
func (r *RegisterEmacmiidataType) SetMiidata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacmiidataFieldMiidataMask)|(uint32(value)<<RegisterEmacmiidataFieldMiidataShift))
}

// RegisterEmacfcType Frame flow control
type RegisterEmacfcType uint32

func (r *RegisterEmacfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacfcFieldFcbbaShift = 0
	RegisterEmacfcFieldFcbbaMask  = 0x1
)

// GetFcbba This bit initiates a Pause frame in the full-duplex mode and activates the backpressure function in the half-duplex mode if the TFCE bit is set. In the full-duplex mode this bit should be read as 1'b0 before writing to the Flow Control register. To initiate a Pause frame the Application must set this bit to 1'b1. During a transfer of the Control Frame this bit continues to be set to signify that a frame transmission is in progress. After the completion of Pause frame transmission the MAC resets this bit to 1'b0. The Flow Control register should not be written to until this bit is cleared. In the half-duplex mode when this bit is set (and TFCE is set) then backpressure is asserted by the MAC. During backpressure when the MAC receives a new frame the transmitter starts sending a JAM pattern resulting in a collision. When the MAC is configured for the full-duplex mode the BPA(backpressure activate) is automatically disabled.
func (r *RegisterEmacfcType) GetFcbba() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldFcbbaMask) != 0
}

// SetFcbba This bit initiates a Pause frame in the full-duplex mode and activates the backpressure function in the half-duplex mode if the TFCE bit is set. In the full-duplex mode this bit should be read as 1'b0 before writing to the Flow Control register. To initiate a Pause frame the Application must set this bit to 1'b1. During a transfer of the Control Frame this bit continues to be set to signify that a frame transmission is in progress. After the completion of Pause frame transmission the MAC resets this bit to 1'b0. The Flow Control register should not be written to until this bit is cleared. In the half-duplex mode when this bit is set (and TFCE is set) then backpressure is asserted by the MAC. During backpressure when the MAC receives a new frame the transmitter starts sending a JAM pattern resulting in a collision. When the MAC is configured for the full-duplex mode the BPA(backpressure activate) is automatically disabled.
func (r *RegisterEmacfcType) SetFcbba(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacfcFieldFcbbaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldFcbbaMask)
	}
}

const (
	RegisterEmacfcFieldTfceShift = 1
	RegisterEmacfcFieldTfceMask  = 0x2
)

// GetTfce In the full-duplex mode when this bit is set the MAC enables the flow control operation to transmit Pause frames. When this bit is reset the flow control operation in the MAC is disabled and the MAC does not transmit any Pause frames. In the half-duplex mode when this bit is set the MAC enables the backpressure operation. When this bit is reset the backpressure feature is Disabled.
func (r *RegisterEmacfcType) GetTfce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldTfceMask) != 0
}

// SetTfce In the full-duplex mode when this bit is set the MAC enables the flow control operation to transmit Pause frames. When this bit is reset the flow control operation in the MAC is disabled and the MAC does not transmit any Pause frames. In the half-duplex mode when this bit is set the MAC enables the backpressure operation. When this bit is reset the backpressure feature is Disabled.
func (r *RegisterEmacfcType) SetTfce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacfcFieldTfceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldTfceMask)
	}
}

const (
	RegisterEmacfcFieldRfceShift = 2
	RegisterEmacfcFieldRfceMask  = 0x4
)

// GetRfce When this bit is set the MAC decodes the received Pause frame and disables its transmitter for a specified (Pause) time. When this bit is reset the decode function of the Pause frame is disabled.
func (r *RegisterEmacfcType) GetRfce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldRfceMask) != 0
}

// SetRfce When this bit is set the MAC decodes the received Pause frame and disables its transmitter for a specified (Pause) time. When this bit is reset the decode function of the Pause frame is disabled.
func (r *RegisterEmacfcType) SetRfce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacfcFieldRfceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldRfceMask)
	}
}

const (
	RegisterEmacfcFieldUpfdShift = 3
	RegisterEmacfcFieldUpfdMask  = 0x8
)

// GetUpfd A pause frame is processed when it has the unique multicast address specified in the IEEE Std 802.3. When this bit is set the MAC can also detect Pause frames with unicast address of the station. This unicast address should be as specified in the EMACADDR0 High Register and EMACADDR0 Low Register. When this bit is reset the MAC only detects Pause frames with unique multicast address.
func (r *RegisterEmacfcType) GetUpfd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldUpfdMask) != 0
}

// SetUpfd A pause frame is processed when it has the unique multicast address specified in the IEEE Std 802.3. When this bit is set the MAC can also detect Pause frames with unicast address of the station. This unicast address should be as specified in the EMACADDR0 High Register and EMACADDR0 Low Register. When this bit is reset the MAC only detects Pause frames with unique multicast address.
func (r *RegisterEmacfcType) SetUpfd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacfcFieldUpfdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldUpfdMask)
	}
}

const (
	RegisterEmacfcFieldPltShift = 4
	RegisterEmacfcFieldPltMask  = 0x30
)

// GetPlt This field configures the threshold of the Pause timer automatic retransmission of the Pause frame.The threshold values should be always less than the Pause Time configured in Bits[31:16]. For example if PT = 100H (256 slot-times) and PLT = 01 then a second Pause frame is automatically transmitted at 228 (256-28) slot times after the first Pause frame is transmitted. The following list provides the threshold values for different values: 2'b00: The threshold is Pause time minus 4 slot times (PT-4 slot times). 2'b01: The threshold is Pause time minus 28 slot times (PT-28 slot times). 2'b10: The threshold is Pause time minus 144 slot times (PT-144 slot times). 2'b11: The threshold is Pause time minus 256 slot times (PT-256 slot times). The slot time is defined as the time taken to transmit 512 bits (64 bytes) on the MII interface.
func (r *RegisterEmacfcType) GetPlt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldPltMask) >> RegisterEmacfcFieldPltShift)
}

// SetPlt This field configures the threshold of the Pause timer automatic retransmission of the Pause frame.The threshold values should be always less than the Pause Time configured in Bits[31:16]. For example if PT = 100H (256 slot-times) and PLT = 01 then a second Pause frame is automatically transmitted at 228 (256-28) slot times after the first Pause frame is transmitted. The following list provides the threshold values for different values: 2'b00: The threshold is Pause time minus 4 slot times (PT-4 slot times). 2'b01: The threshold is Pause time minus 28 slot times (PT-28 slot times). 2'b10: The threshold is Pause time minus 144 slot times (PT-144 slot times). 2'b11: The threshold is Pause time minus 256 slot times (PT-256 slot times). The slot time is defined as the time taken to transmit 512 bits (64 bytes) on the MII interface.
func (r *RegisterEmacfcType) SetPlt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldPltMask)|(uint32(value)<<RegisterEmacfcFieldPltShift))
}

const (
	RegisterEmacfcFieldDzpqShift = 7
	RegisterEmacfcFieldDzpqMask  = 0x80
)

// GetDzpq When this bit is set it disables the automatic generation of the Zero-Quanta Pause frames on the de-assertion of the flow-control signal from the FIFO layer. When this bit is reset normal operation with automatic Zero-Quanta Pause frame generation is enabled.
func (r *RegisterEmacfcType) GetDzpq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldDzpqMask) != 0
}

// SetDzpq When this bit is set it disables the automatic generation of the Zero-Quanta Pause frames on the de-assertion of the flow-control signal from the FIFO layer. When this bit is reset normal operation with automatic Zero-Quanta Pause frame generation is enabled.
func (r *RegisterEmacfcType) SetDzpq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacfcFieldDzpqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldDzpqMask)
	}
}

const (
	RegisterEmacfcFieldPausetimeShift = 16
	RegisterEmacfcFieldPausetimeMask  = 0xffff0000
)

// GetPausetime This field holds the value to be used in the Pause Time field in the transmit control frame. If the Pause Time bits is configured to be double-synchronized to the MII clock domain then consecutive writes to this register should be performed only after at least four clock cycles in the destination clock domain.
func (r *RegisterEmacfcType) GetPausetime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacfcFieldPausetimeMask) >> RegisterEmacfcFieldPausetimeShift)
}

// SetPausetime This field holds the value to be used in the Pause Time field in the transmit control frame. If the Pause Time bits is configured to be double-synchronized to the MII clock domain then consecutive writes to this register should be performed only after at least four clock cycles in the destination clock domain.
func (r *RegisterEmacfcType) SetPausetime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacfcFieldPausetimeMask)|(uint32(value)<<RegisterEmacfcFieldPausetimeShift))
}

// RegisterEmacdebugType Status debugging bits
type RegisterEmacdebugType uint32

func (r *RegisterEmacdebugType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacdebugType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacdebugType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacdebugType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacdebugType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacdebugFieldMacrpesShift = 0
	RegisterEmacdebugFieldMacrpesMask  = 0x1
)

// GetMacrpes When high this bit indicates that the MAC MII receive protocol engine is actively receiving data and not in IDLE state.
func (r *RegisterEmacdebugType) GetMacrpes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMacrpesMask) != 0
}

// SetMacrpes When high this bit indicates that the MAC MII receive protocol engine is actively receiving data and not in IDLE state.
func (r *RegisterEmacdebugType) SetMacrpes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMacrpesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMacrpesMask)
	}
}

const (
	RegisterEmacdebugFieldMacrffcsShift = 1
	RegisterEmacdebugFieldMacrffcsMask  = 0x6
)

// GetMacrffcs When high this field indicates the active state of the FIFO Read and Write controllers of the MAC Receive Frame Controller Module. MACRFFCS[1] represents the status of FIFO Read controller. MACRFFCS[0] represents the status of small FIFO Write controller.
func (r *RegisterEmacdebugType) GetMacrffcs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMacrffcsMask) >> RegisterEmacdebugFieldMacrffcsShift)
}

// SetMacrffcs When high this field indicates the active state of the FIFO Read and Write controllers of the MAC Receive Frame Controller Module. MACRFFCS[1] represents the status of FIFO Read controller. MACRFFCS[0] represents the status of small FIFO Write controller.
func (r *RegisterEmacdebugType) SetMacrffcs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMacrffcsMask)|(uint32(value)<<RegisterEmacdebugFieldMacrffcsShift))
}

const (
	RegisterEmacdebugFieldMtlrfwcasShift = 4
	RegisterEmacdebugFieldMtlrfwcasMask  = 0x10
)

// GetMtlrfwcas When high this bit indicates that the MTL Rx FIFO Write Controller is active and is transferring a received frame to the FIFO.
func (r *RegisterEmacdebugType) GetMtlrfwcas() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtlrfwcasMask) != 0
}

// SetMtlrfwcas When high this bit indicates that the MTL Rx FIFO Write Controller is active and is transferring a received frame to the FIFO.
func (r *RegisterEmacdebugType) SetMtlrfwcas(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMtlrfwcasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtlrfwcasMask)
	}
}

const (
	RegisterEmacdebugFieldMtlrfrcsShift = 5
	RegisterEmacdebugFieldMtlrfrcsMask  = 0x60
)

// GetMtlrfrcs This field gives the state of the Rx FIFO read Controller: 2'b00: IDLE state.2'b01: Reading frame data.2'b10: Reading frame status (or timestamp).2'b11: Flushing the frame data and status.
func (r *RegisterEmacdebugType) GetMtlrfrcs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtlrfrcsMask) >> RegisterEmacdebugFieldMtlrfrcsShift)
}

// SetMtlrfrcs This field gives the state of the Rx FIFO read Controller: 2'b00: IDLE state.2'b01: Reading frame data.2'b10: Reading frame status (or timestamp).2'b11: Flushing the frame data and status.
func (r *RegisterEmacdebugType) SetMtlrfrcs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtlrfrcsMask)|(uint32(value)<<RegisterEmacdebugFieldMtlrfrcsShift))
}

const (
	RegisterEmacdebugFieldMtlrfflsShift = 8
	RegisterEmacdebugFieldMtlrfflsMask  = 0x300
)

// GetMtlrffls This field gives the status of the fill-level of the Rx FIFO: 2'b00: Rx FIFO Empty. 2'b01: Rx FIFO fill-level below flow-control deactivate threshold. 2'b10: Rx FIFO fill-level above flow-control activate threshold. 2'b11: Rx FIFO Full.
func (r *RegisterEmacdebugType) GetMtlrffls() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtlrfflsMask) >> RegisterEmacdebugFieldMtlrfflsShift)
}

// SetMtlrffls This field gives the status of the fill-level of the Rx FIFO: 2'b00: Rx FIFO Empty. 2'b01: Rx FIFO fill-level below flow-control deactivate threshold. 2'b10: Rx FIFO fill-level above flow-control activate threshold. 2'b11: Rx FIFO Full.
func (r *RegisterEmacdebugType) SetMtlrffls(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtlrfflsMask)|(uint32(value)<<RegisterEmacdebugFieldMtlrfflsShift))
}

const (
	RegisterEmacdebugFieldMactpesShift = 16
	RegisterEmacdebugFieldMactpesMask  = 0x10000
)

// GetMactpes When high this bit indicates that the MAC MII transmit protocol engine is actively transmitting data and is not in the IDLE state.
func (r *RegisterEmacdebugType) GetMactpes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMactpesMask) != 0
}

// SetMactpes When high this bit indicates that the MAC MII transmit protocol engine is actively transmitting data and is not in the IDLE state.
func (r *RegisterEmacdebugType) SetMactpes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMactpesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMactpesMask)
	}
}

const (
	RegisterEmacdebugFieldMactfcsShift = 17
	RegisterEmacdebugFieldMactfcsMask  = 0x60000
)

// GetMactfcs This field indicates the state of the MAC Transmit Frame Controller module: 2'b00: IDLE state. 2'b01: Waiting for status of previous frame or IFG or backoff period to be over. 2'b10: Generating and transmitting a Pause frame (in the full-duplex mode). 2'b11: Transferring input frame for transmission.
func (r *RegisterEmacdebugType) GetMactfcs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMactfcsMask) >> RegisterEmacdebugFieldMactfcsShift)
}

// SetMactfcs This field indicates the state of the MAC Transmit Frame Controller module: 2'b00: IDLE state. 2'b01: Waiting for status of previous frame or IFG or backoff period to be over. 2'b10: Generating and transmitting a Pause frame (in the full-duplex mode). 2'b11: Transferring input frame for transmission.
func (r *RegisterEmacdebugType) SetMactfcs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMactfcsMask)|(uint32(value)<<RegisterEmacdebugFieldMactfcsShift))
}

const (
	RegisterEmacdebugFieldMactpShift = 19
	RegisterEmacdebugFieldMactpMask  = 0x80000
)

// GetMactp When high this bit indicates that the MAC transmitter is in the Pause condition (in the full-duplex-mode) and hence does not schedule any frame for transmission.
func (r *RegisterEmacdebugType) GetMactp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMactpMask) != 0
}

// SetMactp When high this bit indicates that the MAC transmitter is in the Pause condition (in the full-duplex-mode) and hence does not schedule any frame for transmission.
func (r *RegisterEmacdebugType) SetMactp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMactpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMactpMask)
	}
}

const (
	RegisterEmacdebugFieldMtltfrcsShift = 20
	RegisterEmacdebugFieldMtltfrcsMask  = 0x300000
)

// GetMtltfrcs This field indicates the state of the Tx FIFO Read Controller: 2'b00: IDLE state. 2'b01: READ state (transferring data to the MAC transmitter). 2'b10: Waiting for TxStatus from the MAC transmitter. 2'b11: Writing the received TxStatus or flushing the Tx FIFO.
func (r *RegisterEmacdebugType) GetMtltfrcs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtltfrcsMask) >> RegisterEmacdebugFieldMtltfrcsShift)
}

// SetMtltfrcs This field indicates the state of the Tx FIFO Read Controller: 2'b00: IDLE state. 2'b01: READ state (transferring data to the MAC transmitter). 2'b10: Waiting for TxStatus from the MAC transmitter. 2'b11: Writing the received TxStatus or flushing the Tx FIFO.
func (r *RegisterEmacdebugType) SetMtltfrcs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtltfrcsMask)|(uint32(value)<<RegisterEmacdebugFieldMtltfrcsShift))
}

const (
	RegisterEmacdebugFieldMtltfwcsShift = 22
	RegisterEmacdebugFieldMtltfwcsMask  = 0x400000
)

// GetMtltfwcs When high this bit indicates that the MTL Tx FIFO Write Controller is active and is transferring data to the Tx FIFO.
func (r *RegisterEmacdebugType) GetMtltfwcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtltfwcsMask) != 0
}

// SetMtltfwcs When high this bit indicates that the MTL Tx FIFO Write Controller is active and is transferring data to the Tx FIFO.
func (r *RegisterEmacdebugType) SetMtltfwcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMtltfwcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtltfwcsMask)
	}
}

const (
	RegisterEmacdebugFieldMtltfnesShift = 24
	RegisterEmacdebugFieldMtltfnesMask  = 0x1000000
)

// GetMtltfnes When high this bit indicates that the MTL Tx FIFO is not empty and some data is left for Transmission.
func (r *RegisterEmacdebugType) GetMtltfnes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtltfnesMask) != 0
}

// SetMtltfnes When high this bit indicates that the MTL Tx FIFO is not empty and some data is left for Transmission.
func (r *RegisterEmacdebugType) SetMtltfnes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMtltfnesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtltfnesMask)
	}
}

const (
	RegisterEmacdebugFieldMtltsffsShift = 25
	RegisterEmacdebugFieldMtltsffsMask  = 0x2000000
)

// GetMtltsffs When high this bit indicates that the MTL TxStatus FIFO is full. Therefore the MTL cannot accept any more frames for transmission.
func (r *RegisterEmacdebugType) GetMtltsffs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacdebugFieldMtltsffsMask) != 0
}

// SetMtltsffs When high this bit indicates that the MTL TxStatus FIFO is full. Therefore the MTL cannot accept any more frames for transmission.
func (r *RegisterEmacdebugType) SetMtltsffs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacdebugFieldMtltsffsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacdebugFieldMtltsffsMask)
	}
}

// RegisterPmtrwuffrType The MSB (31st bit) must be zero.Bit j[30:0] is the byte mask. If Bit 1/2/3/4 (byte number) of the byte mask is set the CRC block processes the Filter 1/2/3/4 Offset + j of the incoming packet(PWKPTR is 0/1/2/3).RWKPTR is 0:Filter 0 Byte Mask .RWKPTR is 1:Filter 1 Byte Mask RWKPTR is 2:Filter 2 Byte Mask RWKPTR is 3:Filter 3 Byte Mask RWKPTR is 4:Bit 3/11/19/27 specifies the address type defining the destination address type of the pattern.When the bit is set the pattern applies to only multicast packets
type RegisterPmtrwuffrType uint32

func (r *RegisterPmtrwuffrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPmtrwuffrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPmtrwuffrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPmtrwuffrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPmtrwuffrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPmtcsrType PMT Control and Status
type RegisterPmtcsrType uint32

func (r *RegisterPmtcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPmtcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPmtcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPmtcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPmtcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPmtcsrFieldPwrdwnShift = 0
	RegisterPmtcsrFieldPwrdwnMask  = 0x1
)

// GetPwrdwn When set the MAC receiver drops all received frames until it receives the expected magic packet or remote wake-up frame.This bit must only be set when MGKPKTEN GLBLUCAST or RWKPKTEN bit is set high.
func (r *RegisterPmtcsrType) GetPwrdwn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldPwrdwnMask) != 0
}

// SetPwrdwn When set the MAC receiver drops all received frames until it receives the expected magic packet or remote wake-up frame.This bit must only be set when MGKPKTEN GLBLUCAST or RWKPKTEN bit is set high.
func (r *RegisterPmtcsrType) SetPwrdwn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldPwrdwnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldPwrdwnMask)
	}
}

const (
	RegisterPmtcsrFieldMgkpktenShift = 1
	RegisterPmtcsrFieldMgkpktenMask  = 0x2
)

// GetMgkpkten When set enables generation of a power management event because of magic packet reception.
func (r *RegisterPmtcsrType) GetMgkpkten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldMgkpktenMask) != 0
}

// SetMgkpkten When set enables generation of a power management event because of magic packet reception.
func (r *RegisterPmtcsrType) SetMgkpkten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldMgkpktenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldMgkpktenMask)
	}
}

const (
	RegisterPmtcsrFieldRwkpktenShift = 2
	RegisterPmtcsrFieldRwkpktenMask  = 0x4
)

// GetRwkpkten When set enables generation of a power management event because of remote wake-up frame reception
func (r *RegisterPmtcsrType) GetRwkpkten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldRwkpktenMask) != 0
}

// SetRwkpkten When set enables generation of a power management event because of remote wake-up frame reception
func (r *RegisterPmtcsrType) SetRwkpkten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldRwkpktenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldRwkpktenMask)
	}
}

const (
	RegisterPmtcsrFieldMgkprcvdShift = 5
	RegisterPmtcsrFieldMgkprcvdMask  = 0x20
)

// GetMgkprcvd When set this bit indicates that the power management event is generated because of the reception of a magic packet. This bit is cleared by a Read into this register.
func (r *RegisterPmtcsrType) GetMgkprcvd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldMgkprcvdMask) != 0
}

// SetMgkprcvd When set this bit indicates that the power management event is generated because of the reception of a magic packet. This bit is cleared by a Read into this register.
func (r *RegisterPmtcsrType) SetMgkprcvd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldMgkprcvdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldMgkprcvdMask)
	}
}

const (
	RegisterPmtcsrFieldRwkprcvdShift = 6
	RegisterPmtcsrFieldRwkprcvdMask  = 0x40
)

// GetRwkprcvd When set this bit indicates the power management event is generated because of the reception of a remote wake-up frame. This bit is cleared by a Read into this register.
func (r *RegisterPmtcsrType) GetRwkprcvd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldRwkprcvdMask) != 0
}

// SetRwkprcvd When set this bit indicates the power management event is generated because of the reception of a remote wake-up frame. This bit is cleared by a Read into this register.
func (r *RegisterPmtcsrType) SetRwkprcvd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldRwkprcvdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldRwkprcvdMask)
	}
}

const (
	RegisterPmtcsrFieldGlblucastShift = 9
	RegisterPmtcsrFieldGlblucastMask  = 0x200
)

// GetGlblucast When set enables any unicast packet filtered by the MAC (DAFilter) address recognition to be a remote wake-up frame.
func (r *RegisterPmtcsrType) GetGlblucast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldGlblucastMask) != 0
}

// SetGlblucast When set enables any unicast packet filtered by the MAC (DAFilter) address recognition to be a remote wake-up frame.
func (r *RegisterPmtcsrType) SetGlblucast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldGlblucastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldGlblucastMask)
	}
}

const (
	RegisterPmtcsrFieldRwkptrShift = 24
	RegisterPmtcsrFieldRwkptrMask  = 0x1f000000
)

// GetRwkptr The maximum value of the pointer is 7 the detail information please refer to PMT_RWUFFR.
func (r *RegisterPmtcsrType) GetRwkptr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldRwkptrMask) >> RegisterPmtcsrFieldRwkptrShift)
}

// SetRwkptr The maximum value of the pointer is 7 the detail information please refer to PMT_RWUFFR.
func (r *RegisterPmtcsrType) SetRwkptr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldRwkptrMask)|(uint32(value)<<RegisterPmtcsrFieldRwkptrShift))
}

const (
	RegisterPmtcsrFieldRwkfiltrstShift = 31
	RegisterPmtcsrFieldRwkfiltrstMask  = 0x80000000
)

// GetRwkfiltrst When this bit is set it resets the RWKPTR register to 3’b000.
func (r *RegisterPmtcsrType) GetRwkfiltrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPmtcsrFieldRwkfiltrstMask) != 0
}

// SetRwkfiltrst When this bit is set it resets the RWKPTR register to 3’b000.
func (r *RegisterPmtcsrType) SetRwkfiltrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPmtcsrFieldRwkfiltrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPmtcsrFieldRwkfiltrstMask)
	}
}

// RegisterEmaclpicrsType LPI Control and Status
type RegisterEmaclpicrsType uint32

func (r *RegisterEmaclpicrsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmaclpicrsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmaclpicrsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmaclpicrsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmaclpicrsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmaclpicrsFieldTlpienShift = 0
	RegisterEmaclpicrsFieldTlpienMask  = 0x1
)

// GetTlpien When set this bit indicates that the MAC Transmitter has entered the LPI state because of the setting of the LPIEN bit. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) GetTlpien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldTlpienMask) != 0
}

// SetTlpien When set this bit indicates that the MAC Transmitter has entered the LPI state because of the setting of the LPIEN bit. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) SetTlpien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldTlpienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldTlpienMask)
	}
}

const (
	RegisterEmaclpicrsFieldTlpiexShift = 1
	RegisterEmaclpicrsFieldTlpiexMask  = 0x2
)

// GetTlpiex When set this bit indicates that the MAC transmitter has exited the LPI state after the user has cleared the LPIEN bit and the LPI_TW_Timer has expired.This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) GetTlpiex() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldTlpiexMask) != 0
}

// SetTlpiex When set this bit indicates that the MAC transmitter has exited the LPI state after the user has cleared the LPIEN bit and the LPI_TW_Timer has expired.This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) SetTlpiex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldTlpiexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldTlpiexMask)
	}
}

const (
	RegisterEmaclpicrsFieldRlpienShift = 2
	RegisterEmaclpicrsFieldRlpienMask  = 0x4
)

// GetRlpien When set this bit indicates that the MAC Receiver has received an LPI pattern and entered the LPI state. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) GetRlpien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldRlpienMask) != 0
}

// SetRlpien When set this bit indicates that the MAC Receiver has received an LPI pattern and entered the LPI state. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) SetRlpien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldRlpienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldRlpienMask)
	}
}

const (
	RegisterEmaclpicrsFieldRlpiexShift = 3
	RegisterEmaclpicrsFieldRlpiexMask  = 0x8
)

// GetRlpiex When set this bit indicates that the MAC Receiver has stopped receiving the LPI pattern on the MII interface exited the LPI state and resumed the normal reception. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) GetRlpiex() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldRlpiexMask) != 0
}

// SetRlpiex When set this bit indicates that the MAC Receiver has stopped receiving the LPI pattern on the MII interface exited the LPI state and resumed the normal reception. This bit is cleared by a read into this register.
func (r *RegisterEmaclpicrsType) SetRlpiex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldRlpiexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldRlpiexMask)
	}
}

const (
	RegisterEmaclpicrsFieldTlpistShift = 8
	RegisterEmaclpicrsFieldTlpistMask  = 0x100
)

// GetTlpist When set this bit indicates that the MAC is transmitting the LPI pattern on the MII interface.
func (r *RegisterEmaclpicrsType) GetTlpist() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldTlpistMask) != 0
}

// SetTlpist When set this bit indicates that the MAC is transmitting the LPI pattern on the MII interface.
func (r *RegisterEmaclpicrsType) SetTlpist(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldTlpistMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldTlpistMask)
	}
}

const (
	RegisterEmaclpicrsFieldRlpistShift = 9
	RegisterEmaclpicrsFieldRlpistMask  = 0x200
)

// GetRlpist When set this bit indicates that the MAC is receiving the LPI pattern on the MII interface.
func (r *RegisterEmaclpicrsType) GetRlpist() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldRlpistMask) != 0
}

// SetRlpist When set this bit indicates that the MAC is receiving the LPI pattern on the MII interface.
func (r *RegisterEmaclpicrsType) SetRlpist(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldRlpistMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldRlpistMask)
	}
}

const (
	RegisterEmaclpicrsFieldLpienShift = 16
	RegisterEmaclpicrsFieldLpienMask  = 0x10000
)

// GetLpien When set this bit instructs the MAC Transmitter to enter the LPI state. When reset this bit instructs the MAC to exit the LPI state and resume normal transmission.This bit is cleared when the LPITXA bit is set and the MAC exits the LPI state because of the arrival of a new packet for transmission.
func (r *RegisterEmaclpicrsType) GetLpien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldLpienMask) != 0
}

// SetLpien When set this bit instructs the MAC Transmitter to enter the LPI state. When reset this bit instructs the MAC to exit the LPI state and resume normal transmission.This bit is cleared when the LPITXA bit is set and the MAC exits the LPI state because of the arrival of a new packet for transmission.
func (r *RegisterEmaclpicrsType) SetLpien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldLpienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldLpienMask)
	}
}

const (
	RegisterEmaclpicrsFieldPlsShift = 17
	RegisterEmaclpicrsFieldPlsMask  = 0x20000
)

// GetPls This bit indicates the link status of the PHY.When set the link is considered to be okay (up) and when reset the link is considered to be down.
func (r *RegisterEmaclpicrsType) GetPls() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldPlsMask) != 0
}

// SetPls This bit indicates the link status of the PHY.When set the link is considered to be okay (up) and when reset the link is considered to be down.
func (r *RegisterEmaclpicrsType) SetPls(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldPlsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldPlsMask)
	}
}

const (
	RegisterEmaclpicrsFieldLpitxaShift = 19
	RegisterEmaclpicrsFieldLpitxaMask  = 0x80000
)

// GetLpitxa This bit controls the behavior of the MAC when it is entering or coming out of the LPI mode on the transmit side.If the LPITXA and LPIEN bits are set to 1 the MAC enters the LPI mode only after all outstanding frames and pending frames have been transmitted. The MAC comes out of the LPI mode when the application sends any frame.When this bit is 0 the LPIEN bit directly controls behavior of the MAC when it is entering or coming out of the LPI mode.
func (r *RegisterEmaclpicrsType) GetLpitxa() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpicrsFieldLpitxaMask) != 0
}

// SetLpitxa This bit controls the behavior of the MAC when it is entering or coming out of the LPI mode on the transmit side.If the LPITXA and LPIEN bits are set to 1 the MAC enters the LPI mode only after all outstanding frames and pending frames have been transmitted. The MAC comes out of the LPI mode when the application sends any frame.When this bit is 0 the LPIEN bit directly controls behavior of the MAC when it is entering or coming out of the LPI mode.
func (r *RegisterEmaclpicrsType) SetLpitxa(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaclpicrsFieldLpitxaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpicrsFieldLpitxaMask)
	}
}

// RegisterEmaclpitimerscontrolType LPI Timers Control
type RegisterEmaclpitimerscontrolType uint32

func (r *RegisterEmaclpitimerscontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmaclpitimerscontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmaclpitimerscontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmaclpitimerscontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmaclpitimerscontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmaclpitimerscontrolFieldLpitwtimerShift = 0
	RegisterEmaclpitimerscontrolFieldLpitwtimerMask  = 0xffff
)

// GetLpitwtimer This field specifies the minimum time (in microseconds) for which the MAC waits after it stops transmitting the LPI pattern to the PHY and before it resumes the normal transmission. The TLPIEX status bit is set after the expiry of this timer.
func (r *RegisterEmaclpitimerscontrolType) GetLpitwtimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpitimerscontrolFieldLpitwtimerMask) >> RegisterEmaclpitimerscontrolFieldLpitwtimerShift)
}

// SetLpitwtimer This field specifies the minimum time (in microseconds) for which the MAC waits after it stops transmitting the LPI pattern to the PHY and before it resumes the normal transmission. The TLPIEX status bit is set after the expiry of this timer.
func (r *RegisterEmaclpitimerscontrolType) SetLpitwtimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpitimerscontrolFieldLpitwtimerMask)|(uint32(value)<<RegisterEmaclpitimerscontrolFieldLpitwtimerShift))
}

const (
	RegisterEmaclpitimerscontrolFieldLpilstimerShift = 16
	RegisterEmaclpitimerscontrolFieldLpilstimerMask  = 0x3ff0000
)

// GetLpilstimer This field specifies the minimum time (in milliseconds) for which the link status from the PHY should be up (OKAY) before the LPI pattern can be transmitted to the PHY. The MAC does not transmit the LPI pattern even when the LPIEN bit is set unless the LPI_LS_Timer reaches the programmed terminal count. The default value of the LPI_LS_Timer is 1000 (1 sec) as defined in the IEEE standard.
func (r *RegisterEmaclpitimerscontrolType) GetLpilstimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmaclpitimerscontrolFieldLpilstimerMask) >> RegisterEmaclpitimerscontrolFieldLpilstimerShift)
}

// SetLpilstimer This field specifies the minimum time (in milliseconds) for which the link status from the PHY should be up (OKAY) before the LPI pattern can be transmitted to the PHY. The MAC does not transmit the LPI pattern even when the LPIEN bit is set unless the LPI_LS_Timer reaches the programmed terminal count. The default value of the LPI_LS_Timer is 1000 (1 sec) as defined in the IEEE standard.
func (r *RegisterEmaclpitimerscontrolType) SetLpilstimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmaclpitimerscontrolFieldLpilstimerMask)|(uint32(value)<<RegisterEmaclpitimerscontrolFieldLpilstimerShift))
}

// RegisterEmacintsType Interrupt status
type RegisterEmacintsType uint32

func (r *RegisterEmacintsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacintsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacintsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacintsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacintsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacintsFieldPmtintsShift = 3
	RegisterEmacintsFieldPmtintsMask  = 0x8
)

// GetPmtints This bit is set when a magic packet or remote wake-up frame is received in the power-down mode (see Bit[5] and Bit[6] in the PMT Control and Status Register). This bit is cleared when both Bits[6:5] are cleared because of a read operation to the PMT Control and Status register. This bit is valid only when you select the optional PMT module during core configuration.
func (r *RegisterEmacintsType) GetPmtints() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacintsFieldPmtintsMask) != 0
}

// SetPmtints This bit is set when a magic packet or remote wake-up frame is received in the power-down mode (see Bit[5] and Bit[6] in the PMT Control and Status Register). This bit is cleared when both Bits[6:5] are cleared because of a read operation to the PMT Control and Status register. This bit is valid only when you select the optional PMT module during core configuration.
func (r *RegisterEmacintsType) SetPmtints(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacintsFieldPmtintsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacintsFieldPmtintsMask)
	}
}

const (
	RegisterEmacintsFieldLpiisShift = 10
	RegisterEmacintsFieldLpiisMask  = 0x400
)

// GetLpiis When the Energy Efficient Ethernet feature is enabled this bit is set for any LPI state entry or exit in the MAC Transmitter or Receiver. This bit is cleared on reading Bit[0] of Register (LPI Control and Status Register).
func (r *RegisterEmacintsType) GetLpiis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacintsFieldLpiisMask) != 0
}

// SetLpiis When the Energy Efficient Ethernet feature is enabled this bit is set for any LPI state entry or exit in the MAC Transmitter or Receiver. This bit is cleared on reading Bit[0] of Register (LPI Control and Status Register).
func (r *RegisterEmacintsType) SetLpiis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacintsFieldLpiisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacintsFieldLpiisMask)
	}
}

// RegisterEmacintmaskType Interrupt mask
type RegisterEmacintmaskType uint32

func (r *RegisterEmacintmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacintmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacintmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacintmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacintmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacintmaskFieldPmtintmaskShift = 3
	RegisterEmacintmaskFieldPmtintmaskMask  = 0x8
)

// GetPmtintmask When set this bit disables the assertion of the interrupt signal because of the setting of PMT Interrupt Status bit in Register (Interrupt Status Register).
func (r *RegisterEmacintmaskType) GetPmtintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacintmaskFieldPmtintmaskMask) != 0
}

// SetPmtintmask When set this bit disables the assertion of the interrupt signal because of the setting of PMT Interrupt Status bit in Register (Interrupt Status Register).
func (r *RegisterEmacintmaskType) SetPmtintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacintmaskFieldPmtintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacintmaskFieldPmtintmaskMask)
	}
}

const (
	RegisterEmacintmaskFieldLpiintmaskShift = 10
	RegisterEmacintmaskFieldLpiintmaskMask  = 0x400
)

// GetLpiintmask When set this bit disables the assertion of the interrupt signal because of the setting of the LPI Interrupt Status bit in Register (Interrupt Status Register).
func (r *RegisterEmacintmaskType) GetLpiintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacintmaskFieldLpiintmaskMask) != 0
}

// SetLpiintmask When set this bit disables the assertion of the interrupt signal because of the setting of the LPI Interrupt Status bit in Register (Interrupt Status Register).
func (r *RegisterEmacintmaskType) SetLpiintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacintmaskFieldLpiintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacintmaskFieldLpiintmaskMask)
	}
}

// RegisterEmacaddr0highType Upper 16 bits of the first 6-byte MAC address
type RegisterEmacaddr0highType uint32

func (r *RegisterEmacaddr0highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr0highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr0highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr0highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr0highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr0highFieldAddress0hiShift = 0
	RegisterEmacaddr0highFieldAddress0hiMask  = 0xffff
)

// GetAddress0hi This field contains the upper 16 bits (47:32) of the first 6-byte MAC address.The MAC uses this field for filtering the received frames and inserting the MAC address in the Transmit Flow Control (Pause) Frames.
func (r *RegisterEmacaddr0highType) GetAddress0hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr0highFieldAddress0hiMask) >> RegisterEmacaddr0highFieldAddress0hiShift)
}

// SetAddress0hi This field contains the upper 16 bits (47:32) of the first 6-byte MAC address.The MAC uses this field for filtering the received frames and inserting the MAC address in the Transmit Flow Control (Pause) Frames.
func (r *RegisterEmacaddr0highType) SetAddress0hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr0highFieldAddress0hiMask)|(uint32(value)<<RegisterEmacaddr0highFieldAddress0hiShift))
}

const (
	RegisterEmacaddr0highFieldAddressenable0Shift = 31
	RegisterEmacaddr0highFieldAddressenable0Mask  = 0x80000000
)

// GetAddressenable0 This bit is always set to 1.
func (r *RegisterEmacaddr0highType) GetAddressenable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr0highFieldAddressenable0Mask) != 0
}

// SetAddressenable0 This bit is always set to 1.
func (r *RegisterEmacaddr0highType) SetAddressenable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr0highFieldAddressenable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr0highFieldAddressenable0Mask)
	}
}

// RegisterEmacaddr0lowType This field contains the lower 32 bits of the first 6-byte MAC address. This is used by the MAC for filtering the received frames and inserting the MAC address in the Transmit Flow Control (Pause) Frames.
type RegisterEmacaddr0lowType uint32

func (r *RegisterEmacaddr0lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr0lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr0lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr0lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr0lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr1highType Upper 16 bits of the second 6-byte MAC address
type RegisterEmacaddr1highType uint32

func (r *RegisterEmacaddr1highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr1highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr1highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr1highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr1highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr1highFieldMacaddress1hiShift = 0
	RegisterEmacaddr1highFieldMacaddress1hiMask  = 0xffff
)

// GetMacaddress1hi This field contains the upper 16 bits Bits[47:32] of the second 6-byte MAC Address.
func (r *RegisterEmacaddr1highType) GetMacaddress1hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr1highFieldMacaddress1hiMask) >> RegisterEmacaddr1highFieldMacaddress1hiShift)
}

// SetMacaddress1hi This field contains the upper 16 bits Bits[47:32] of the second 6-byte MAC Address.
func (r *RegisterEmacaddr1highType) SetMacaddress1hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr1highFieldMacaddress1hiMask)|(uint32(value)<<RegisterEmacaddr1highFieldMacaddress1hiShift))
}

const (
	RegisterEmacaddr1highFieldMaskbytecontrolShift = 24
	RegisterEmacaddr1highFieldMaskbytecontrolMask  = 0x3f000000
)

// GetMaskbytecontrol These bits are mask control bits for comparison of each of the EMACADDR1 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR1 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR1 High [15:8]. Bit[28]: EMACADDR1 High [7:0]. Bit[27]: EMACADDR1 Low [31:24]. Bit[24]: EMACADDR1 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr1highType) GetMaskbytecontrol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr1highFieldMaskbytecontrolMask) >> RegisterEmacaddr1highFieldMaskbytecontrolShift)
}

// SetMaskbytecontrol These bits are mask control bits for comparison of each of the EMACADDR1 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR1 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR1 High [15:8]. Bit[28]: EMACADDR1 High [7:0]. Bit[27]: EMACADDR1 Low [31:24]. Bit[24]: EMACADDR1 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr1highType) SetMaskbytecontrol(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr1highFieldMaskbytecontrolMask)|(uint32(value)<<RegisterEmacaddr1highFieldMaskbytecontrolShift))
}

const (
	RegisterEmacaddr1highFieldSourceaddressShift = 30
	RegisterEmacaddr1highFieldSourceaddressMask  = 0x40000000
)

// GetSourceaddress When this bit is set the EMACADDR1[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR1[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr1highType) GetSourceaddress() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr1highFieldSourceaddressMask) != 0
}

// SetSourceaddress When this bit is set the EMACADDR1[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR1[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr1highType) SetSourceaddress(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr1highFieldSourceaddressMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr1highFieldSourceaddressMask)
	}
}

const (
	RegisterEmacaddr1highFieldAddressenable1Shift = 31
	RegisterEmacaddr1highFieldAddressenable1Mask  = 0x80000000
)

// GetAddressenable1 When this bit is set the address filter module uses the second MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr1highType) GetAddressenable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr1highFieldAddressenable1Mask) != 0
}

// SetAddressenable1 When this bit is set the address filter module uses the second MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr1highType) SetAddressenable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr1highFieldAddressenable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr1highFieldAddressenable1Mask)
	}
}

// RegisterEmacaddr1lowType This field contains the lower 32 bits of the second 6-byte MAC address.The content of this field is undefined so the register needs to be configured after the initialization Process.
type RegisterEmacaddr1lowType uint32

func (r *RegisterEmacaddr1lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr1lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr1lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr1lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr1lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr2highType Upper 16 bits of the third 6-byte MAC address
type RegisterEmacaddr2highType uint32

func (r *RegisterEmacaddr2highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr2highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr2highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr2highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr2highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr2highFieldMacaddress2hiShift = 0
	RegisterEmacaddr2highFieldMacaddress2hiMask  = 0xffff
)

// GetMacaddress2hi This field contains the upper 16 bits Bits[47:32] of the third 6-byte MAC address.
func (r *RegisterEmacaddr2highType) GetMacaddress2hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr2highFieldMacaddress2hiMask) >> RegisterEmacaddr2highFieldMacaddress2hiShift)
}

// SetMacaddress2hi This field contains the upper 16 bits Bits[47:32] of the third 6-byte MAC address.
func (r *RegisterEmacaddr2highType) SetMacaddress2hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr2highFieldMacaddress2hiMask)|(uint32(value)<<RegisterEmacaddr2highFieldMacaddress2hiShift))
}

const (
	RegisterEmacaddr2highFieldMaskbytecontrol2Shift = 24
	RegisterEmacaddr2highFieldMaskbytecontrol2Mask  = 0x3f000000
)

// GetMaskbytecontrol2 These bits are mask control bits for comparison of each of the EMACADDR2 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR2 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR2 High [15:8]. Bit[28]: EMACADDR2 High [7:0]. Bit[27]: EMACADDR2 Low [31:24]. Bit[24]: EMACADDR2 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr2highType) GetMaskbytecontrol2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr2highFieldMaskbytecontrol2Mask) >> RegisterEmacaddr2highFieldMaskbytecontrol2Shift)
}

// SetMaskbytecontrol2 These bits are mask control bits for comparison of each of the EMACADDR2 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR2 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR2 High [15:8]. Bit[28]: EMACADDR2 High [7:0]. Bit[27]: EMACADDR2 Low [31:24]. Bit[24]: EMACADDR2 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr2highType) SetMaskbytecontrol2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr2highFieldMaskbytecontrol2Mask)|(uint32(value)<<RegisterEmacaddr2highFieldMaskbytecontrol2Shift))
}

const (
	RegisterEmacaddr2highFieldSourceaddress2Shift = 30
	RegisterEmacaddr2highFieldSourceaddress2Mask  = 0x40000000
)

// GetSourceaddress2 When this bit is set the EMACADDR2[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR2[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr2highType) GetSourceaddress2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr2highFieldSourceaddress2Mask) != 0
}

// SetSourceaddress2 When this bit is set the EMACADDR2[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR2[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr2highType) SetSourceaddress2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr2highFieldSourceaddress2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr2highFieldSourceaddress2Mask)
	}
}

const (
	RegisterEmacaddr2highFieldAddressenable2Shift = 31
	RegisterEmacaddr2highFieldAddressenable2Mask  = 0x80000000
)

// GetAddressenable2 When this bit is set the address filter module uses the third MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr2highType) GetAddressenable2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr2highFieldAddressenable2Mask) != 0
}

// SetAddressenable2 When this bit is set the address filter module uses the third MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr2highType) SetAddressenable2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr2highFieldAddressenable2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr2highFieldAddressenable2Mask)
	}
}

// RegisterEmacaddr2lowType This field contains the lower 32 bits of the third 6-byte MAC address. The content of this field is undefined so the register needs to be configured after the initialization process.
type RegisterEmacaddr2lowType uint32

func (r *RegisterEmacaddr2lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr2lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr2lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr2lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr2lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr3highType Upper 16 bits of the fourth 6-byte MAC address
type RegisterEmacaddr3highType uint32

func (r *RegisterEmacaddr3highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr3highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr3highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr3highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr3highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr3highFieldMacaddress3hiShift = 0
	RegisterEmacaddr3highFieldMacaddress3hiMask  = 0xffff
)

// GetMacaddress3hi This field contains the upper 16 bits Bits[47:32] of the fourth 6-byte MAC address.
func (r *RegisterEmacaddr3highType) GetMacaddress3hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr3highFieldMacaddress3hiMask) >> RegisterEmacaddr3highFieldMacaddress3hiShift)
}

// SetMacaddress3hi This field contains the upper 16 bits Bits[47:32] of the fourth 6-byte MAC address.
func (r *RegisterEmacaddr3highType) SetMacaddress3hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr3highFieldMacaddress3hiMask)|(uint32(value)<<RegisterEmacaddr3highFieldMacaddress3hiShift))
}

const (
	RegisterEmacaddr3highFieldMaskbytecontrol3Shift = 24
	RegisterEmacaddr3highFieldMaskbytecontrol3Mask  = 0x3f000000
)

// GetMaskbytecontrol3 These bits are mask control bits for comparison of each of the EMACADDR3 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR3 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR3 High [15:8]. Bit[28]: EMACADDR3 High [7:0]. Bit[27]: EMACADDR3 Low [31:24]. Bit[24]: EMACADDR3 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr3highType) GetMaskbytecontrol3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr3highFieldMaskbytecontrol3Mask) >> RegisterEmacaddr3highFieldMaskbytecontrol3Shift)
}

// SetMaskbytecontrol3 These bits are mask control bits for comparison of each of the EMACADDR3 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR3 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR3 High [15:8]. Bit[28]: EMACADDR3 High [7:0]. Bit[27]: EMACADDR3 Low [31:24]. Bit[24]: EMACADDR3 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr3highType) SetMaskbytecontrol3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr3highFieldMaskbytecontrol3Mask)|(uint32(value)<<RegisterEmacaddr3highFieldMaskbytecontrol3Shift))
}

const (
	RegisterEmacaddr3highFieldSourceaddress3Shift = 30
	RegisterEmacaddr3highFieldSourceaddress3Mask  = 0x40000000
)

// GetSourceaddress3 When this bit is set the EMACADDR3[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR3[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr3highType) GetSourceaddress3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr3highFieldSourceaddress3Mask) != 0
}

// SetSourceaddress3 When this bit is set the EMACADDR3[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR3[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr3highType) SetSourceaddress3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr3highFieldSourceaddress3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr3highFieldSourceaddress3Mask)
	}
}

const (
	RegisterEmacaddr3highFieldAddressenable3Shift = 31
	RegisterEmacaddr3highFieldAddressenable3Mask  = 0x80000000
)

// GetAddressenable3 When this bit is set the address filter module uses the fourth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr3highType) GetAddressenable3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr3highFieldAddressenable3Mask) != 0
}

// SetAddressenable3 When this bit is set the address filter module uses the fourth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr3highType) SetAddressenable3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr3highFieldAddressenable3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr3highFieldAddressenable3Mask)
	}
}

// RegisterEmacaddr3lowType This field contains the lower 32 bits of the fourth 6-byte MAC address.The content of this field is undefined so the register needs to be configured after the initialization Process.
type RegisterEmacaddr3lowType uint32

func (r *RegisterEmacaddr3lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr3lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr3lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr3lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr3lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr4highType Upper 16 bits of the fifth 6-byte MAC address
type RegisterEmacaddr4highType uint32

func (r *RegisterEmacaddr4highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr4highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr4highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr4highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr4highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr4highFieldMacaddress4hiShift = 0
	RegisterEmacaddr4highFieldMacaddress4hiMask  = 0xffff
)

// GetMacaddress4hi This field contains the upper 16 bits Bits[47:32] of the fifth 6-byte MAC address.
func (r *RegisterEmacaddr4highType) GetMacaddress4hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr4highFieldMacaddress4hiMask) >> RegisterEmacaddr4highFieldMacaddress4hiShift)
}

// SetMacaddress4hi This field contains the upper 16 bits Bits[47:32] of the fifth 6-byte MAC address.
func (r *RegisterEmacaddr4highType) SetMacaddress4hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr4highFieldMacaddress4hiMask)|(uint32(value)<<RegisterEmacaddr4highFieldMacaddress4hiShift))
}

const (
	RegisterEmacaddr4highFieldMaskbytecontrol4Shift = 24
	RegisterEmacaddr4highFieldMaskbytecontrol4Mask  = 0x3f000000
)

// GetMaskbytecontrol4 These bits are mask control bits for comparison of each of the EMACADDR4 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR4 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR4 High [15:8]. Bit[28]: EMACADDR4 High [7:0]. Bit[27]: EMACADDR4 Low [31:24]. Bit[24]: EMACADDR4 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr4highType) GetMaskbytecontrol4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr4highFieldMaskbytecontrol4Mask) >> RegisterEmacaddr4highFieldMaskbytecontrol4Shift)
}

// SetMaskbytecontrol4 These bits are mask control bits for comparison of each of the EMACADDR4 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR4 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR4 High [15:8]. Bit[28]: EMACADDR4 High [7:0]. Bit[27]: EMACADDR4 Low [31:24]. Bit[24]: EMACADDR4 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr4highType) SetMaskbytecontrol4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr4highFieldMaskbytecontrol4Mask)|(uint32(value)<<RegisterEmacaddr4highFieldMaskbytecontrol4Shift))
}

const (
	RegisterEmacaddr4highFieldSourceaddress4Shift = 30
	RegisterEmacaddr4highFieldSourceaddress4Mask  = 0x40000000
)

// GetSourceaddress4 When this bit is set the EMACADDR4[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR4[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr4highType) GetSourceaddress4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr4highFieldSourceaddress4Mask) != 0
}

// SetSourceaddress4 When this bit is set the EMACADDR4[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR4[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr4highType) SetSourceaddress4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr4highFieldSourceaddress4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr4highFieldSourceaddress4Mask)
	}
}

const (
	RegisterEmacaddr4highFieldAddressenable4Shift = 31
	RegisterEmacaddr4highFieldAddressenable4Mask  = 0x80000000
)

// GetAddressenable4 When this bit is set the address filter module uses the fifth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr4highType) GetAddressenable4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr4highFieldAddressenable4Mask) != 0
}

// SetAddressenable4 When this bit is set the address filter module uses the fifth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr4highType) SetAddressenable4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr4highFieldAddressenable4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr4highFieldAddressenable4Mask)
	}
}

// RegisterEmacaddr4lowType This field contains the lower 32 bits of the fifth 6-byte MAC address. The content of this field is undefined so the register needs to be configured after the initialization process.
type RegisterEmacaddr4lowType uint32

func (r *RegisterEmacaddr4lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr4lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr4lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr4lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr4lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr5highType Upper 16 bits of the sixth 6-byte MAC address
type RegisterEmacaddr5highType uint32

func (r *RegisterEmacaddr5highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr5highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr5highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr5highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr5highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr5highFieldMacaddress5hiShift = 0
	RegisterEmacaddr5highFieldMacaddress5hiMask  = 0xffff
)

// GetMacaddress5hi This field contains the upper 16 bits Bits[47:32] of the sixth 6-byte MAC address.
func (r *RegisterEmacaddr5highType) GetMacaddress5hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr5highFieldMacaddress5hiMask) >> RegisterEmacaddr5highFieldMacaddress5hiShift)
}

// SetMacaddress5hi This field contains the upper 16 bits Bits[47:32] of the sixth 6-byte MAC address.
func (r *RegisterEmacaddr5highType) SetMacaddress5hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr5highFieldMacaddress5hiMask)|(uint32(value)<<RegisterEmacaddr5highFieldMacaddress5hiShift))
}

const (
	RegisterEmacaddr5highFieldMaskbytecontrol5Shift = 24
	RegisterEmacaddr5highFieldMaskbytecontrol5Mask  = 0x3f000000
)

// GetMaskbytecontrol5 These bits are mask control bits for comparison of each of the EMACADDR5 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR5 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR5 High [15:8]. Bit[28]: EMACADDR5 High [7:0]. Bit[27]: EMACADDR5 Low [31:24]. Bit[24]: EMACADDR5 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr5highType) GetMaskbytecontrol5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr5highFieldMaskbytecontrol5Mask) >> RegisterEmacaddr5highFieldMaskbytecontrol5Shift)
}

// SetMaskbytecontrol5 These bits are mask control bits for comparison of each of the EMACADDR5 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR5 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR5 High [15:8]. Bit[28]: EMACADDR5 High [7:0]. Bit[27]: EMACADDR5 Low [31:24]. Bit[24]: EMACADDR5 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr5highType) SetMaskbytecontrol5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr5highFieldMaskbytecontrol5Mask)|(uint32(value)<<RegisterEmacaddr5highFieldMaskbytecontrol5Shift))
}

const (
	RegisterEmacaddr5highFieldSourceaddress5Shift = 30
	RegisterEmacaddr5highFieldSourceaddress5Mask  = 0x40000000
)

// GetSourceaddress5 When this bit is set the EMACADDR5[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR5[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr5highType) GetSourceaddress5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr5highFieldSourceaddress5Mask) != 0
}

// SetSourceaddress5 When this bit is set the EMACADDR5[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR5[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr5highType) SetSourceaddress5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr5highFieldSourceaddress5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr5highFieldSourceaddress5Mask)
	}
}

const (
	RegisterEmacaddr5highFieldAddressenable5Shift = 31
	RegisterEmacaddr5highFieldAddressenable5Mask  = 0x80000000
)

// GetAddressenable5 When this bit is set the address filter module uses the sixth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr5highType) GetAddressenable5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr5highFieldAddressenable5Mask) != 0
}

// SetAddressenable5 When this bit is set the address filter module uses the sixth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr5highType) SetAddressenable5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr5highFieldAddressenable5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr5highFieldAddressenable5Mask)
	}
}

// RegisterEmacaddr5lowType This field contains the lower 32 bits of the sixth 6-byte MAC address. The content of this field is undefined so the register needs to be configured after the initialization process.
type RegisterEmacaddr5lowType uint32

func (r *RegisterEmacaddr5lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr5lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr5lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr5lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr5lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr6highType Upper 16 bits of the seventh 6-byte MAC address
type RegisterEmacaddr6highType uint32

func (r *RegisterEmacaddr6highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr6highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr6highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr6highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr6highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr6highFieldMacaddress6hiShift = 0
	RegisterEmacaddr6highFieldMacaddress6hiMask  = 0xffff
)

// GetMacaddress6hi This field contains the upper 16 bits Bits[47:32] of the seventh 6-byte MAC Address.
func (r *RegisterEmacaddr6highType) GetMacaddress6hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr6highFieldMacaddress6hiMask) >> RegisterEmacaddr6highFieldMacaddress6hiShift)
}

// SetMacaddress6hi This field contains the upper 16 bits Bits[47:32] of the seventh 6-byte MAC Address.
func (r *RegisterEmacaddr6highType) SetMacaddress6hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr6highFieldMacaddress6hiMask)|(uint32(value)<<RegisterEmacaddr6highFieldMacaddress6hiShift))
}

const (
	RegisterEmacaddr6highFieldMaskbytecontrol6Shift = 24
	RegisterEmacaddr6highFieldMaskbytecontrol6Mask  = 0x3f000000
)

// GetMaskbytecontrol6 These bits are mask control bits for comparison of each of the EMACADDR6 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR6 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR6 High [15:8]. Bit[28]: EMACADDR6 High [7:0]. Bit[27]: EMACADDR6 Low [31:24]. Bit[24]: EMACADDR6 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr6highType) GetMaskbytecontrol6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr6highFieldMaskbytecontrol6Mask) >> RegisterEmacaddr6highFieldMaskbytecontrol6Shift)
}

// SetMaskbytecontrol6 These bits are mask control bits for comparison of each of the EMACADDR6 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR6 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR6 High [15:8]. Bit[28]: EMACADDR6 High [7:0]. Bit[27]: EMACADDR6 Low [31:24]. Bit[24]: EMACADDR6 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr6highType) SetMaskbytecontrol6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr6highFieldMaskbytecontrol6Mask)|(uint32(value)<<RegisterEmacaddr6highFieldMaskbytecontrol6Shift))
}

const (
	RegisterEmacaddr6highFieldSourceaddress6Shift = 30
	RegisterEmacaddr6highFieldSourceaddress6Mask  = 0x40000000
)

// GetSourceaddress6 When this bit is set the EMACADDR6[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR6[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr6highType) GetSourceaddress6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr6highFieldSourceaddress6Mask) != 0
}

// SetSourceaddress6 When this bit is set the EMACADDR6[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR6[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr6highType) SetSourceaddress6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr6highFieldSourceaddress6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr6highFieldSourceaddress6Mask)
	}
}

const (
	RegisterEmacaddr6highFieldAddressenable6Shift = 31
	RegisterEmacaddr6highFieldAddressenable6Mask  = 0x80000000
)

// GetAddressenable6 When this bit is set the address filter module uses the seventh MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr6highType) GetAddressenable6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr6highFieldAddressenable6Mask) != 0
}

// SetAddressenable6 When this bit is set the address filter module uses the seventh MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr6highType) SetAddressenable6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr6highFieldAddressenable6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr6highFieldAddressenable6Mask)
	}
}

// RegisterEmacaddr6lowType This field contains the lower 32 bits of the seventh 6-byte MAC address.The content of this field is undefined so the register needs to be configured after the initialization Process.
type RegisterEmacaddr6lowType uint32

func (r *RegisterEmacaddr6lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr6lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr6lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr6lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr6lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmacaddr7highType Upper 16 bits of the eighth 6-byte MAC address
type RegisterEmacaddr7highType uint32

func (r *RegisterEmacaddr7highType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr7highType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr7highType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr7highType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr7highType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacaddr7highFieldMacaddress7hiShift = 0
	RegisterEmacaddr7highFieldMacaddress7hiMask  = 0xffff
)

// GetMacaddress7hi This field contains the upper 16 bits Bits[47:32] of the eighth 6-byte MAC Address.
func (r *RegisterEmacaddr7highType) GetMacaddress7hi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr7highFieldMacaddress7hiMask) >> RegisterEmacaddr7highFieldMacaddress7hiShift)
}

// SetMacaddress7hi This field contains the upper 16 bits Bits[47:32] of the eighth 6-byte MAC Address.
func (r *RegisterEmacaddr7highType) SetMacaddress7hi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr7highFieldMacaddress7hiMask)|(uint32(value)<<RegisterEmacaddr7highFieldMacaddress7hiShift))
}

const (
	RegisterEmacaddr7highFieldMaskbytecontrol7Shift = 24
	RegisterEmacaddr7highFieldMaskbytecontrol7Mask  = 0x3f000000
)

// GetMaskbytecontrol7 These bits are mask control bits for comparison of each of the EMACADDR7 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR7 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR7 High [15:8]. Bit[28]: EMACADDR7 High [7:0]. Bit[27]: EMACADDR7 Low [31:24]. Bit[24]: EMACADDR7 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr7highType) GetMaskbytecontrol7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr7highFieldMaskbytecontrol7Mask) >> RegisterEmacaddr7highFieldMaskbytecontrol7Shift)
}

// SetMaskbytecontrol7 These bits are mask control bits for comparison of each of the EMACADDR7 bytes. When set high the MAC does not compare the corresponding byte of received DA or SA with the contents of EMACADDR7 registers. Each bit controls the masking of the bytes as follows: Bit[29]: EMACADDR7 High [15:8]. Bit[28]: EMACADDR7 High [7:0]. Bit[27]: EMACADDR7 Low [31:24]. Bit[24]: EMACADDR7 Low [7:0].You can filter a group of addresses (known as group address filtering) by masking one or more bytes of the address.
func (r *RegisterEmacaddr7highType) SetMaskbytecontrol7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr7highFieldMaskbytecontrol7Mask)|(uint32(value)<<RegisterEmacaddr7highFieldMaskbytecontrol7Shift))
}

const (
	RegisterEmacaddr7highFieldSourceaddress7Shift = 30
	RegisterEmacaddr7highFieldSourceaddress7Mask  = 0x40000000
)

// GetSourceaddress7 When this bit is set the EMACADDR7[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR7[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr7highType) GetSourceaddress7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr7highFieldSourceaddress7Mask) != 0
}

// SetSourceaddress7 When this bit is set the EMACADDR7[47:0] is used to compare with the SA fields of the received frame. When this bit is reset the EMACADDR7[47:0] is used to compare with the DA fields of the received frame.
func (r *RegisterEmacaddr7highType) SetSourceaddress7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr7highFieldSourceaddress7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr7highFieldSourceaddress7Mask)
	}
}

const (
	RegisterEmacaddr7highFieldAddressenable7Shift = 31
	RegisterEmacaddr7highFieldAddressenable7Mask  = 0x80000000
)

// GetAddressenable7 When this bit is set the address filter module uses the eighth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr7highType) GetAddressenable7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacaddr7highFieldAddressenable7Mask) != 0
}

// SetAddressenable7 When this bit is set the address filter module uses the eighth MAC address for perfect filtering. When this bit is reset the address filter module ignores the address for filtering.
func (r *RegisterEmacaddr7highType) SetAddressenable7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacaddr7highFieldAddressenable7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacaddr7highFieldAddressenable7Mask)
	}
}

// RegisterEmacaddr7lowType This field contains the lower 32 bits of the eighth 6-byte MAC address.The content of this field is undefined so the register needs to be configured after the initialization Process.
type RegisterEmacaddr7lowType uint32

func (r *RegisterEmacaddr7lowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacaddr7lowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacaddr7lowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacaddr7lowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacaddr7lowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEmaccstatusType Link communication status
type RegisterEmaccstatusType uint32

func (r *RegisterEmaccstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmaccstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmaccstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmaccstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmaccstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmaccstatusFieldLinkmodeShift = 0
	RegisterEmaccstatusFieldLinkmodeMask  = 0x1
)

// GetLinkmode This bit indicates the current mode of operation of the link: 1'b0: Half-duplex mode. 1'b1: Full-duplex mode.
func (r *RegisterEmaccstatusType) GetLinkmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaccstatusFieldLinkmodeMask) != 0
}

// SetLinkmode This bit indicates the current mode of operation of the link: 1'b0: Half-duplex mode. 1'b1: Full-duplex mode.
func (r *RegisterEmaccstatusType) SetLinkmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaccstatusFieldLinkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaccstatusFieldLinkmodeMask)
	}
}

const (
	RegisterEmaccstatusFieldLinkspeedShift = 1
	RegisterEmaccstatusFieldLinkspeedMask  = 0x6
)

// GetLinkspeed This bit indicates the current speed of the link: 2'b00: 2.5 MHz. 2'b01: 25 MHz. 2'b10: 125 MHz.
func (r *RegisterEmaccstatusType) GetLinkspeed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmaccstatusFieldLinkspeedMask) >> RegisterEmaccstatusFieldLinkspeedShift)
}

// SetLinkspeed This bit indicates the current speed of the link: 2'b00: 2.5 MHz. 2'b01: 25 MHz. 2'b10: 125 MHz.
func (r *RegisterEmaccstatusType) SetLinkspeed(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmaccstatusFieldLinkspeedMask)|(uint32(value)<<RegisterEmaccstatusFieldLinkspeedShift))
}

const (
	RegisterEmaccstatusFieldJabbertimeoutShift = 4
	RegisterEmaccstatusFieldJabbertimeoutMask  = 0x10
)

// GetJabbertimeout This bit indicates whether there is jabber timeout error (1'b1) in the received Frame.
func (r *RegisterEmaccstatusType) GetJabbertimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmaccstatusFieldJabbertimeoutMask) != 0
}

// SetJabbertimeout This bit indicates whether there is jabber timeout error (1'b1) in the received Frame.
func (r *RegisterEmaccstatusType) SetJabbertimeout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmaccstatusFieldJabbertimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmaccstatusFieldJabbertimeoutMask)
	}
}

// RegisterEmacwdogtoType Watchdog timeout control
type RegisterEmacwdogtoType uint32

func (r *RegisterEmacwdogtoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmacwdogtoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmacwdogtoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmacwdogtoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmacwdogtoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmacwdogtoFieldWdogtoShift = 0
	RegisterEmacwdogtoFieldWdogtoMask  = 0x3fff
)

// GetWdogto When Bit[16] (PWE) is set and Bit[23] (WD) of EMACCONFIG_REG is reset this field is used as watchdog timeout for a received frame. If the length of a received frame exceeds the value of this field such frame is terminated and declared as an error frame.
func (r *RegisterEmacwdogtoType) GetWdogto() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEmacwdogtoFieldWdogtoMask) >> RegisterEmacwdogtoFieldWdogtoShift)
}

// SetWdogto When Bit[16] (PWE) is set and Bit[23] (WD) of EMACCONFIG_REG is reset this field is used as watchdog timeout for a received frame. If the length of a received frame exceeds the value of this field such frame is terminated and declared as an error frame.
func (r *RegisterEmacwdogtoType) SetWdogto(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmacwdogtoFieldWdogtoMask)|(uint32(value)<<RegisterEmacwdogtoFieldWdogtoShift))
}

const (
	RegisterEmacwdogtoFieldPwdogenShift = 16
	RegisterEmacwdogtoFieldPwdogenMask  = 0x10000
)

// GetPwdogen When this bit is set and Bit[23] (WD) of EMACCONFIG_REG is reset the WTO field (Bits[13:0]) is used as watchdog timeout for a received frame. When this bit is cleared the watchdog timeout for a received frame is controlled by the setting of Bit[23] (WD) and Bit[20] (JE) in EMACCONFIG_REG.
func (r *RegisterEmacwdogtoType) GetPwdogen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmacwdogtoFieldPwdogenMask) != 0
}

// SetPwdogen When this bit is set and Bit[23] (WD) of EMACCONFIG_REG is reset the WTO field (Bits[13:0]) is used as watchdog timeout for a received frame. When this bit is cleared the watchdog timeout for a received frame is controlled by the setting of Bit[23] (WD) and Bit[20] (JE) in EMACCONFIG_REG.
func (r *RegisterEmacwdogtoType) SetPwdogen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmacwdogtoFieldPwdogenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmacwdogtoFieldPwdogenMask)
	}
}
