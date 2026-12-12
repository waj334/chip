//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package sdhost

import (
	"unsafe"
	"volatile"
)

var (
	Sdhost = (*_sdhost)(unsafe.Pointer(uintptr(0x60028000)))
)

type _sdhost struct {
	Ctrl       RegisterCtrlType
	_          [4]byte
	Clkdiv     RegisterClkdivType
	Clksrc     RegisterClksrcType
	Clkena     RegisterClkenaType
	Tmout      RegisterTmoutType
	Ctype      RegisterCtypeType
	Blksiz     RegisterBlksizType
	Bytcnt     RegisterBytcntType
	Intmask    RegisterIntmaskType
	Cmdarg     RegisterCmdargType
	Cmd        RegisterCmdType
	Resp0      RegisterResp0Type
	Resp1      RegisterResp1Type
	Resp2      RegisterResp2Type
	Resp3      RegisterResp3Type
	Mintsts    RegisterMintstsType
	Rintsts    RegisterRintstsType
	Status     RegisterStatusType
	Fifoth     RegisterFifothType
	Cdetect    RegisterCdetectType
	Wrtprt     RegisterWrtprtType
	_          [4]byte
	Tcbcnt     RegisterTcbcntType
	Tbbcnt     RegisterTbbcntType
	Debnce     RegisterDebnceType
	Usrid      RegisterUsridType
	Verid      RegisterVeridType
	Hcon       RegisterHconType
	Uhs        RegisterUhsType
	Rstn       RegisterRstnType
	_          [4]byte
	Bmod       RegisterBmodType
	Pldmnd     RegisterPldmndType
	Dbaddr     RegisterDbaddrType
	Idsts      RegisterIdstsType
	Idinten    RegisterIdintenType
	Dscaddr    RegisterDscaddrType
	Bufaddr    RegisterBufaddrType
	_          [100]byte
	Cardthrctl RegisterCardthrctlType
	_          [8]byte
	Emmcddr    RegisterEmmcddrType
	Enshift    RegisterEnshiftType
	_          [236]byte
	Buffifo    RegisterBuffifoType
	_          [1532]byte
	Clkedgesel RegisterClkedgeselType
}

// RegisterCtrlType Control register
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfd0)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfd0)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldControllerresetShift = 0
	RegisterCtrlFieldControllerresetMask  = 0x1
)

// GetControllerreset To reset controller, firmware should set this bit. This bit is auto-cleared after two AHB and two sdhost_cclk_in clock cycles.
func (r *RegisterCtrlType) GetControllerreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldControllerresetMask) != 0
}

// SetControllerreset To reset controller, firmware should set this bit. This bit is auto-cleared after two AHB and two sdhost_cclk_in clock cycles.
//
// SetControllerreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetControllerreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfd0)|RegisterCtrlFieldControllerresetMask)
}

const (
	RegisterCtrlFieldFiforesetShift = 1
	RegisterCtrlFieldFiforesetMask  = 0x2
)

// GetFiforeset To reset FIFO, firmware should set bit to 1. This bit is auto-cleared after completion of reset operation. Note: FIFO pointers will be out of reset after 2 cycles of system clocks in addition to synchronization delay (2 cycles of card clock), after the fifo_reset is cleared.
func (r *RegisterCtrlType) GetFiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFiforesetMask) != 0
}

// SetFiforeset To reset FIFO, firmware should set bit to 1. This bit is auto-cleared after completion of reset operation. Note: FIFO pointers will be out of reset after 2 cycles of system clocks in addition to synchronization delay (2 cycles of card clock), after the fifo_reset is cleared.
//
// SetFiforeset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetFiforeset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfd0)|RegisterCtrlFieldFiforesetMask)
}

const (
	RegisterCtrlFieldDmaresetShift = 2
	RegisterCtrlFieldDmaresetMask  = 0x4
)

// GetDmareset To reset DMA interface, firmware should set bit to 1. This bit is auto-cleared after two AHB clocks.
func (r *RegisterCtrlType) GetDmareset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDmaresetMask) != 0
}

// SetDmareset To reset DMA interface, firmware should set bit to 1. This bit is auto-cleared after two AHB clocks.
//
// SetDmareset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetDmareset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfd0)|RegisterCtrlFieldDmaresetMask)
}

const (
	RegisterCtrlFieldIntenableShift = 4
	RegisterCtrlFieldIntenableMask  = 0x10
)

// GetIntenable Global interrupt enable/disable bit. 0: Disable; 1: Enable.
func (r *RegisterCtrlType) GetIntenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldIntenableMask) != 0
}

// SetIntenable Global interrupt enable/disable bit. 0: Disable; 1: Enable.
func (r *RegisterCtrlType) SetIntenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfc0)|RegisterCtrlFieldIntenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfc0)&^RegisterCtrlFieldIntenableMask)
	}
}

const (
	RegisterCtrlFieldReadwaitShift = 6
	RegisterCtrlFieldReadwaitMask  = 0x40
)

// GetReadwait For sending read-wait to SDIO cards.
func (r *RegisterCtrlType) GetReadwait() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldReadwaitMask) != 0
}

// SetReadwait For sending read-wait to SDIO cards.
func (r *RegisterCtrlType) SetReadwait(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf90)|RegisterCtrlFieldReadwaitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf90)&^RegisterCtrlFieldReadwaitMask)
	}
}

const (
	RegisterCtrlFieldSendirqresponseShift = 7
	RegisterCtrlFieldSendirqresponseMask  = 0x80
)

// GetSendirqresponse Bit automatically clears once response is sent. To wait for MMC card interrupts, host issues CMD40 and waits for interrupt response from MMC card(s). In the meantime, if host wants SD/MMC to exit waiting for interrupt state, it can set this bit, at which time SD/MMC command state-machine sends CMD40 response on bus and returns to idle state.
func (r *RegisterCtrlType) GetSendirqresponse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSendirqresponseMask) != 0
}

// SetSendirqresponse Bit automatically clears once response is sent. To wait for MMC card interrupts, host issues CMD40 and waits for interrupt response from MMC card(s). In the meantime, if host wants SD/MMC to exit waiting for interrupt state, it can set this bit, at which time SD/MMC command state-machine sends CMD40 response on bus and returns to idle state.
func (r *RegisterCtrlType) SetSendirqresponse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf50)|RegisterCtrlFieldSendirqresponseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf50)&^RegisterCtrlFieldSendirqresponseMask)
	}
}

const (
	RegisterCtrlFieldAbortreaddataShift = 8
	RegisterCtrlFieldAbortreaddataMask  = 0x100
)

// GetAbortreaddata After a suspend-command is issued during a read-operation, software polls the card to find when the suspend-event occurred. Once the suspend-event has occurred, software sets the bit which will reset the data state machine that is waiting for the next block of data. This bit is automatically cleared once the data state machine is reset to idle.
func (r *RegisterCtrlType) GetAbortreaddata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldAbortreaddataMask) != 0
}

// SetAbortreaddata After a suspend-command is issued during a read-operation, software polls the card to find when the suspend-event occurred. Once the suspend-event has occurred, software sets the bit which will reset the data state machine that is waiting for the next block of data. This bit is automatically cleared once the data state machine is reset to idle.
func (r *RegisterCtrlType) SetAbortreaddata(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xed0)|RegisterCtrlFieldAbortreaddataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xed0)&^RegisterCtrlFieldAbortreaddataMask)
	}
}

const (
	RegisterCtrlFieldSendccsdShift = 9
	RegisterCtrlFieldSendccsdMask  = 0x200
)

// GetSendccsd When set, SD/MMC sends CCSD to the CE-ATA device. Software sets this bit only if the current command is expecting CCS (that is, RW_BLK), and if interrupts are enabled for the CE-ATA device. Once the CCSD pattern is sent to the device, SD/MMC automatically clears the SDHOST_SEND_CCSD bit. It also sets the Command Done (CD) bit in the SDHOST_RINTSTS_REG register, and generates an interrupt for the host, in case the Command Done interrupt is not masked. NOTE: Once the SDHOST_SEND_CCSD bit is set, it takes two card clock cycles to drive the CCSD on the CMD line. Due to this, within the boundary conditions the CCSD may be sent to the CE-ATA device, even if the device has signalled CCS.
func (r *RegisterCtrlType) GetSendccsd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSendccsdMask) != 0
}

// SetSendccsd When set, SD/MMC sends CCSD to the CE-ATA device. Software sets this bit only if the current command is expecting CCS (that is, RW_BLK), and if interrupts are enabled for the CE-ATA device. Once the CCSD pattern is sent to the device, SD/MMC automatically clears the SDHOST_SEND_CCSD bit. It also sets the Command Done (CD) bit in the SDHOST_RINTSTS_REG register, and generates an interrupt for the host, in case the Command Done interrupt is not masked. NOTE: Once the SDHOST_SEND_CCSD bit is set, it takes two card clock cycles to drive the CCSD on the CMD line. Due to this, within the boundary conditions the CCSD may be sent to the CE-ATA device, even if the device has signalled CCS.
func (r *RegisterCtrlType) SetSendccsd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdd0)|RegisterCtrlFieldSendccsdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdd0)&^RegisterCtrlFieldSendccsdMask)
	}
}

const (
	RegisterCtrlFieldSendautostopccsdShift = 10
	RegisterCtrlFieldSendautostopccsdMask  = 0x400
)

// GetSendautostopccsd Always Set SDHOST_SEND_AUTO_STOP_CCSD and SDHOST_SEND_CCSD bits together; SDHOST_SEND_AUTO_STOP_CCSD should not be set independently of send_ccsd. When set, SD/MMC automatically sends an internally-generated STOP command (CMD12) to the CE-ATA device. After sending this internally-generated STOP command, the Auto Command Done (ACD) bit in SDHOST_RINTSTS_REG is set and an interrupt is generated for the host, in case the ACD interrupt is not masked. After sending the Command Completion Signal Disable (CCSD), SD/MMC automatically clears the SDHOST_SEND_AUTO_STOP_CCSD bit.
func (r *RegisterCtrlType) GetSendautostopccsd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSendautostopccsdMask) != 0
}

// SetSendautostopccsd Always Set SDHOST_SEND_AUTO_STOP_CCSD and SDHOST_SEND_CCSD bits together; SDHOST_SEND_AUTO_STOP_CCSD should not be set independently of send_ccsd. When set, SD/MMC automatically sends an internally-generated STOP command (CMD12) to the CE-ATA device. After sending this internally-generated STOP command, the Auto Command Done (ACD) bit in SDHOST_RINTSTS_REG is set and an interrupt is generated for the host, in case the ACD interrupt is not masked. After sending the Command Completion Signal Disable (CCSD), SD/MMC automatically clears the SDHOST_SEND_AUTO_STOP_CCSD bit.
func (r *RegisterCtrlType) SetSendautostopccsd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbd0)|RegisterCtrlFieldSendautostopccsdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbd0)&^RegisterCtrlFieldSendautostopccsdMask)
	}
}

const (
	RegisterCtrlFieldCeatadeviceinterruptstatusShift = 11
	RegisterCtrlFieldCeatadeviceinterruptstatusMask  = 0x800
)

// GetCeatadeviceinterruptstatus Software should appropriately write to this bit after the power-on reset or any other reset to the CE-ATA device. After reset, the CE-ATA device's interrupt is usually disabled (nIEN = 1). If the host enables the CE-ATA device's interrupt, then software should set this bit.
func (r *RegisterCtrlType) GetCeatadeviceinterruptstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCeatadeviceinterruptstatusMask) != 0
}

// SetCeatadeviceinterruptstatus Software should appropriately write to this bit after the power-on reset or any other reset to the CE-ATA device. After reset, the CE-ATA device's interrupt is usually disabled (nIEN = 1). If the host enables the CE-ATA device's interrupt, then software should set this bit.
func (r *RegisterCtrlType) SetCeatadeviceinterruptstatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d0)|RegisterCtrlFieldCeatadeviceinterruptstatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d0)&^RegisterCtrlFieldCeatadeviceinterruptstatusMask)
	}
}

// RegisterClkdivType Clock divider configuration register
type RegisterClkdivType uint32

func (r *RegisterClkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkdivFieldClkdivider0Shift = 0
	RegisterClkdivFieldClkdivider0Mask  = 0xff
)

// GetClkdivider0 Clock divider0 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) GetClkdivider0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldClkdivider0Mask) >> RegisterClkdivFieldClkdivider0Shift)
}

// SetClkdivider0 Clock divider0 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) SetClkdivider0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldClkdivider0Mask)|(uint32(value)<<RegisterClkdivFieldClkdivider0Shift))
}

const (
	RegisterClkdivFieldClkdivider1Shift = 8
	RegisterClkdivFieldClkdivider1Mask  = 0xff00
)

// GetClkdivider1 Clock divider1 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) GetClkdivider1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldClkdivider1Mask) >> RegisterClkdivFieldClkdivider1Shift)
}

// SetClkdivider1 Clock divider1 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) SetClkdivider1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldClkdivider1Mask)|(uint32(value)<<RegisterClkdivFieldClkdivider1Shift))
}

const (
	RegisterClkdivFieldClkdivider2Shift = 16
	RegisterClkdivFieldClkdivider2Mask  = 0xff0000
)

// GetClkdivider2 Clock divider2 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) GetClkdivider2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldClkdivider2Mask) >> RegisterClkdivFieldClkdivider2Shift)
}

// SetClkdivider2 Clock divider2 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) SetClkdivider2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldClkdivider2Mask)|(uint32(value)<<RegisterClkdivFieldClkdivider2Shift))
}

const (
	RegisterClkdivFieldClkdivider3Shift = 24
	RegisterClkdivFieldClkdivider3Mask  = 0xff000000
)

// GetClkdivider3 Clock divider3 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) GetClkdivider3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldClkdivider3Mask) >> RegisterClkdivFieldClkdivider3Shift)
}

// SetClkdivider3 Clock divider3 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.
func (r *RegisterClkdivType) SetClkdivider3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldClkdivider3Mask)|(uint32(value)<<RegisterClkdivFieldClkdivider3Shift))
}

// RegisterClksrcType Clock source selection register
type RegisterClksrcType uint32

func (r *RegisterClksrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClksrcFieldClksrcShift = 0
	RegisterClksrcFieldClksrcMask  = 0xf
)

// GetClksrc Clock divider source for two SD cards is supported. Each card has two bits assigned to it. For example, bit[1:0] are assigned for card 0, bit[3:2] are assigned for card 1. Card 0 maps and internally routes clock divider[0:3] outputs to cclk_out[1:0] pins, depending on bit value. 00 : Clock divider 0; 01 : Clock divider 1; 10 : Clock divider 2; 11 : Clock divider 3.
func (r *RegisterClksrcType) GetClksrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClksrcFieldClksrcMask) >> RegisterClksrcFieldClksrcShift)
}

// SetClksrc Clock divider source for two SD cards is supported. Each card has two bits assigned to it. For example, bit[1:0] are assigned for card 0, bit[3:2] are assigned for card 1. Card 0 maps and internally routes clock divider[0:3] outputs to cclk_out[1:0] pins, depending on bit value. 00 : Clock divider 0; 01 : Clock divider 1; 10 : Clock divider 2; 11 : Clock divider 3.
func (r *RegisterClksrcType) SetClksrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClksrcFieldClksrcMask)|(uint32(value)<<RegisterClksrcFieldClksrcShift))
}

// RegisterClkenaType Clock enable register
type RegisterClkenaType uint32

func (r *RegisterClkenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkenaFieldCclkenableShift = 0
	RegisterClkenaFieldCclkenableMask  = 0x3
)

// GetCclkenable Clock-enable control for two SD card clocks and one MMC card clock is supported. One bit per card. 0: Clock disabled; 1: Clock enabled.
func (r *RegisterClkenaType) GetCclkenable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkenaFieldCclkenableMask) >> RegisterClkenaFieldCclkenableShift)
}

// SetCclkenable Clock-enable control for two SD card clocks and one MMC card clock is supported. One bit per card. 0: Clock disabled; 1: Clock enabled.
func (r *RegisterClkenaType) SetCclkenable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkenaFieldCclkenableMask)|(uint32(value)<<RegisterClkenaFieldCclkenableShift))
}

const (
	RegisterClkenaFieldLpenableShift = 16
	RegisterClkenaFieldLpenableMask  = 0x30000
)

// GetLpenable Disable clock when the card is in IDLE state. One bit per card. 0: clock disabled; 1: clock enabled.
func (r *RegisterClkenaType) GetLpenable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkenaFieldLpenableMask) >> RegisterClkenaFieldLpenableShift)
}

// SetLpenable Disable clock when the card is in IDLE state. One bit per card. 0: clock disabled; 1: clock enabled.
func (r *RegisterClkenaType) SetLpenable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkenaFieldLpenableMask)|(uint32(value)<<RegisterClkenaFieldLpenableShift))
}

// RegisterTmoutType Data and response timeout configuration register
type RegisterTmoutType uint32

func (r *RegisterTmoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmoutFieldResponsetimeoutShift = 0
	RegisterTmoutFieldResponsetimeoutMask  = 0xff
)

// GetResponsetimeout Response timeout value. Value is specified in terms of number of card output clocks, i.e., sdhost_cclk_out.
func (r *RegisterTmoutType) GetResponsetimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmoutFieldResponsetimeoutMask) >> RegisterTmoutFieldResponsetimeoutShift)
}

// SetResponsetimeout Response timeout value. Value is specified in terms of number of card output clocks, i.e., sdhost_cclk_out.
func (r *RegisterTmoutType) SetResponsetimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTmoutFieldResponsetimeoutMask)|(uint32(value)<<RegisterTmoutFieldResponsetimeoutShift))
}

const (
	RegisterTmoutFieldDatatimeoutShift = 8
	RegisterTmoutFieldDatatimeoutMask  = 0xffffff00
)

// GetDatatimeout Value for card data read timeout. This value is also used for data starvation by host timeout. The timeout counter is started only after the card clock is stopped. This value is specified in number of card output clocks, i.e. sdhost_cclk_out of the selected card. NOTE: The software timer should be used if the timeout value is in the order of 100 ms. In this case, read data timeout interrupt needs to be disabled.
func (r *RegisterTmoutType) GetDatatimeout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmoutFieldDatatimeoutMask) >> RegisterTmoutFieldDatatimeoutShift)
}

// SetDatatimeout Value for card data read timeout. This value is also used for data starvation by host timeout. The timeout counter is started only after the card clock is stopped. This value is specified in number of card output clocks, i.e. sdhost_cclk_out of the selected card. NOTE: The software timer should be used if the timeout value is in the order of 100 ms. In this case, read data timeout interrupt needs to be disabled.
func (r *RegisterTmoutType) SetDatatimeout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTmoutFieldDatatimeoutMask)|(uint32(value)<<RegisterTmoutFieldDatatimeoutShift))
}

// RegisterCtypeType Card bus width configuration register
type RegisterCtypeType uint32

func (r *RegisterCtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtypeFieldCardwidth4Shift = 0
	RegisterCtypeFieldCardwidth4Mask  = 0x3
)

// GetCardwidth4 One bit per card indicates if card is 1-bit or 4-bit mode. 0: 1-bit mode; 1: 4-bit mode. Bit[1:0] correspond to card[1:0] respectively.
func (r *RegisterCtypeType) GetCardwidth4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtypeFieldCardwidth4Mask) >> RegisterCtypeFieldCardwidth4Shift)
}

// SetCardwidth4 One bit per card indicates if card is 1-bit or 4-bit mode. 0: 1-bit mode; 1: 4-bit mode. Bit[1:0] correspond to card[1:0] respectively.
func (r *RegisterCtypeType) SetCardwidth4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtypeFieldCardwidth4Mask)|(uint32(value)<<RegisterCtypeFieldCardwidth4Shift))
}

const (
	RegisterCtypeFieldCardwidth8Shift = 16
	RegisterCtypeFieldCardwidth8Mask  = 0x30000
)

// GetCardwidth8 One bit per card indicates if card is in 8-bit mode. 0: Non 8-bit mode; 1: 8-bit mode. Bit[17:16] correspond to card[1:0] respectively.
func (r *RegisterCtypeType) GetCardwidth8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtypeFieldCardwidth8Mask) >> RegisterCtypeFieldCardwidth8Shift)
}

// SetCardwidth8 One bit per card indicates if card is in 8-bit mode. 0: Non 8-bit mode; 1: 8-bit mode. Bit[17:16] correspond to card[1:0] respectively.
func (r *RegisterCtypeType) SetCardwidth8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtypeFieldCardwidth8Mask)|(uint32(value)<<RegisterCtypeFieldCardwidth8Shift))
}

// RegisterBlksizType Card data block size configuration register
type RegisterBlksizType uint32

func (r *RegisterBlksizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlksizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlksizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlksizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlksizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlksizFieldBlocksizeShift = 0
	RegisterBlksizFieldBlocksizeMask  = 0xffff
)

// GetBlocksize Block size.
func (r *RegisterBlksizType) GetBlocksize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlksizFieldBlocksizeMask) >> RegisterBlksizFieldBlocksizeShift)
}

// SetBlocksize Block size.
func (r *RegisterBlksizType) SetBlocksize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlksizFieldBlocksizeMask)|(uint32(value)<<RegisterBlksizFieldBlocksizeShift))
}

// RegisterBytcntType Data transfer length configuration register
type RegisterBytcntType uint32

func (r *RegisterBytcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBytcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBytcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBytcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBytcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBytcntFieldBytecountShift = 0
	RegisterBytcntFieldBytecountMask  = 0xffffffff
)

// GetBytecount Number of bytes to be transferred, should be an integral multiple of Block Size for block transfers. For data transfers of undefined byte lengths, byte count should be set to 0. When byte count is set to 0, it is the responsibility of host to explicitly send stop/abort command to terminate data transfer.
func (r *RegisterBytcntType) GetBytecount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBytcntFieldBytecountMask) >> RegisterBytcntFieldBytecountShift)
}

// SetBytecount Number of bytes to be transferred, should be an integral multiple of Block Size for block transfers. For data transfers of undefined byte lengths, byte count should be set to 0. When byte count is set to 0, it is the responsibility of host to explicitly send stop/abort command to terminate data transfer.
func (r *RegisterBytcntType) SetBytecount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBytcntFieldBytecountMask)|(uint32(value)<<RegisterBytcntFieldBytecountShift))
}

// RegisterIntmaskType SDIO interrupt mask register
type RegisterIntmaskType uint32

func (r *RegisterIntmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntmaskFieldIntmaskShift = 0
	RegisterIntmaskFieldIntmaskMask  = 0xffff
)

// GetIntmask These bits used to mask unwanted interrupts. A value of 0 masks interrupt, and a value of 1 enables the interrupt. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): Rx Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation-by-host timeout; Bit 9 (DRTO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.
func (r *RegisterIntmaskType) GetIntmask() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntmaskFieldIntmaskMask) >> RegisterIntmaskFieldIntmaskShift)
}

// SetIntmask These bits used to mask unwanted interrupts. A value of 0 masks interrupt, and a value of 1 enables the interrupt. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): Rx Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation-by-host timeout; Bit 9 (DRTO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.
func (r *RegisterIntmaskType) SetIntmask(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntmaskFieldIntmaskMask)|(uint32(value)<<RegisterIntmaskFieldIntmaskShift))
}

const (
	RegisterIntmaskFieldSdiointmaskShift = 16
	RegisterIntmaskFieldSdiointmaskMask  = 0x30000
)

// GetSdiointmask SDIO interrupt mask, one bit for each card. Bit[17:16] correspond to card[15:0] respectively. When masked, SDIO interrupt detection for that card is disabled. 0 masks an interrupt, and 1 enables an interrupt.
func (r *RegisterIntmaskType) GetSdiointmask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntmaskFieldSdiointmaskMask) >> RegisterIntmaskFieldSdiointmaskShift)
}

// SetSdiointmask SDIO interrupt mask, one bit for each card. Bit[17:16] correspond to card[15:0] respectively. When masked, SDIO interrupt detection for that card is disabled. 0 masks an interrupt, and 1 enables an interrupt.
func (r *RegisterIntmaskType) SetSdiointmask(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntmaskFieldSdiointmaskMask)|(uint32(value)<<RegisterIntmaskFieldSdiointmaskShift))
}

// RegisterCmdargType Command argument data register
type RegisterCmdargType uint32

func (r *RegisterCmdargType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdargType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdargType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdargType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdargType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdargFieldCmdargShift = 0
	RegisterCmdargFieldCmdargMask  = 0xffffffff
)

// GetCmdarg Value indicates command argument to be passed to the card.
func (r *RegisterCmdargType) GetCmdarg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdargFieldCmdargMask) >> RegisterCmdargFieldCmdargShift)
}

// SetCmdarg Value indicates command argument to be passed to the card.
func (r *RegisterCmdargType) SetCmdarg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdargFieldCmdargMask)|(uint32(value)<<RegisterCmdargFieldCmdargShift))
}

// RegisterCmdType Command and boot configuration register
type RegisterCmdType uint32

func (r *RegisterCmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCmdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCmdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffff)&^mask)
}

func (r *RegisterCmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdFieldIndexShift = 0
	RegisterCmdFieldIndexMask  = 0x3f
)

// GetIndex Command index.
func (r *RegisterCmdType) GetIndex() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldIndexMask) >> RegisterCmdFieldIndexShift)
}

// SetIndex Command index.
func (r *RegisterCmdType) SetIndex(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffc0)|(uint32(value)<<RegisterCmdFieldIndexShift))
}

const (
	RegisterCmdFieldResponseexpectShift = 6
	RegisterCmdFieldResponseexpectMask  = 0x40
)

// GetResponseexpect 0: No response expected from card; 1: Response expected from card.
func (r *RegisterCmdType) GetResponseexpect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldResponseexpectMask) != 0
}

// SetResponseexpect 0: No response expected from card; 1: Response expected from card.
func (r *RegisterCmdType) SetResponseexpect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffbf)|RegisterCmdFieldResponseexpectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffbf)&^RegisterCmdFieldResponseexpectMask)
	}
}

const (
	RegisterCmdFieldResponselengthShift = 7
	RegisterCmdFieldResponselengthMask  = 0x80
)

// GetResponselength 0: Short response expected from card; 1: Long response expected from card.
func (r *RegisterCmdType) GetResponselength() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldResponselengthMask) != 0
}

// SetResponselength 0: Short response expected from card; 1: Long response expected from card.
func (r *RegisterCmdType) SetResponselength(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffff7f)|RegisterCmdFieldResponselengthMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffff7f)&^RegisterCmdFieldResponselengthMask)
	}
}

const (
	RegisterCmdFieldCheckresponsecrcShift = 8
	RegisterCmdFieldCheckresponsecrcMask  = 0x100
)

// GetCheckresponsecrc 0: Do not check; 1: Check response CRC. Some of command responses do not return valid CRC bits. Software should disable CRC checks for those commands in order to disable CRC checking by controller.
func (r *RegisterCmdType) GetCheckresponsecrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldCheckresponsecrcMask) != 0
}

// SetCheckresponsecrc 0: Do not check; 1: Check response CRC. Some of command responses do not return valid CRC bits. Software should disable CRC checks for those commands in order to disable CRC checking by controller.
func (r *RegisterCmdType) SetCheckresponsecrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffeff)|RegisterCmdFieldCheckresponsecrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffeff)&^RegisterCmdFieldCheckresponsecrcMask)
	}
}

const (
	RegisterCmdFieldDataexpectedShift = 9
	RegisterCmdFieldDataexpectedMask  = 0x200
)

// GetDataexpected 0: No data transfer expected; 1: Data transfer expected.
func (r *RegisterCmdType) GetDataexpected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldDataexpectedMask) != 0
}

// SetDataexpected 0: No data transfer expected; 1: Data transfer expected.
func (r *RegisterCmdType) SetDataexpected(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffdff)|RegisterCmdFieldDataexpectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffdff)&^RegisterCmdFieldDataexpectedMask)
	}
}

const (
	RegisterCmdFieldReadwriteShift = 10
	RegisterCmdFieldReadwriteMask  = 0x400
)

// GetReadwrite 0: Read from card; 1: Write to card. Don't care if no data is expected from card.
func (r *RegisterCmdType) GetReadwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldReadwriteMask) != 0
}

// SetReadwrite 0: Read from card; 1: Write to card. Don't care if no data is expected from card.
func (r *RegisterCmdType) SetReadwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffbff)|RegisterCmdFieldReadwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fffbff)&^RegisterCmdFieldReadwriteMask)
	}
}

const (
	RegisterCmdFieldTransfermodeShift = 11
	RegisterCmdFieldTransfermodeMask  = 0x800
)

// GetTransfermode 0: Block data transfer command; 1: Stream data transfer command. Don't care if no data expected.
func (r *RegisterCmdType) GetTransfermode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldTransfermodeMask) != 0
}

// SetTransfermode 0: Block data transfer command; 1: Stream data transfer command. Don't care if no data expected.
func (r *RegisterCmdType) SetTransfermode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fff7ff)|RegisterCmdFieldTransfermodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20fff7ff)&^RegisterCmdFieldTransfermodeMask)
	}
}

const (
	RegisterCmdFieldSendautostopShift = 12
	RegisterCmdFieldSendautostopMask  = 0x1000
)

// GetSendautostop 0: No stop command is sent at the end of data transfer; 1: Send stop command at the end of data transfer.
func (r *RegisterCmdType) GetSendautostop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldSendautostopMask) != 0
}

// SetSendautostop 0: No stop command is sent at the end of data transfer; 1: Send stop command at the end of data transfer.
func (r *RegisterCmdType) SetSendautostop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffefff)|RegisterCmdFieldSendautostopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffefff)&^RegisterCmdFieldSendautostopMask)
	}
}

const (
	RegisterCmdFieldWaitprvdatacompleteShift = 13
	RegisterCmdFieldWaitprvdatacompleteMask  = 0x2000
)

// GetWaitprvdatacomplete 0: Send command at once, even if previous data transfer has not completed; 1: Wait for previous data transfer to complete before sending Command. The SDHOST_WAIT_PRVDATA_COMPLETE] = 0 option is typically used to query status of card during data transfer or to stop current data transfer. SDHOST_CARD_NUMBERr should be same as in previous command.
func (r *RegisterCmdType) GetWaitprvdatacomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldWaitprvdatacompleteMask) != 0
}

// SetWaitprvdatacomplete 0: Send command at once, even if previous data transfer has not completed; 1: Wait for previous data transfer to complete before sending Command. The SDHOST_WAIT_PRVDATA_COMPLETE] = 0 option is typically used to query status of card during data transfer or to stop current data transfer. SDHOST_CARD_NUMBERr should be same as in previous command.
func (r *RegisterCmdType) SetWaitprvdatacomplete(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffdfff)|RegisterCmdFieldWaitprvdatacompleteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffdfff)&^RegisterCmdFieldWaitprvdatacompleteMask)
	}
}

const (
	RegisterCmdFieldStopabortcmdShift = 14
	RegisterCmdFieldStopabortcmdMask  = 0x4000
)

// GetStopabortcmd 0: Neither stop nor abort command can stop current data transfer. If abort is sent to function-number currently selected or not in data-transfer mode, then bit should be set to 0; 1: Stop or abort command intended to stop current data transfer in progress. When open-ended or predefined data transfer is in progress, and host issues stop or abort command to stop data transfer, bit should be set so that command/data state-machines of CIU can return correctly to idle state.
func (r *RegisterCmdType) GetStopabortcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldStopabortcmdMask) != 0
}

// SetStopabortcmd 0: Neither stop nor abort command can stop current data transfer. If abort is sent to function-number currently selected or not in data-transfer mode, then bit should be set to 0; 1: Stop or abort command intended to stop current data transfer in progress. When open-ended or predefined data transfer is in progress, and host issues stop or abort command to stop data transfer, bit should be set so that command/data state-machines of CIU can return correctly to idle state.
func (r *RegisterCmdType) SetStopabortcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffbfff)|RegisterCmdFieldStopabortcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffbfff)&^RegisterCmdFieldStopabortcmdMask)
	}
}

const (
	RegisterCmdFieldSendinitializationShift = 15
	RegisterCmdFieldSendinitializationMask  = 0x8000
)

// GetSendinitialization 0: Do not send initialization sequence (80 clocks of 1) before sending this command; 1: Send initialization sequence before sending this command. After powered on, 80 clocks must be sent to card for initialization before sending any commands to card. Bit should be set while sending first command to card so that controller will initialize clocks before sending command to card.
func (r *RegisterCmdType) GetSendinitialization() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldSendinitializationMask) != 0
}

// SetSendinitialization 0: Do not send initialization sequence (80 clocks of 1) before sending this command; 1: Send initialization sequence before sending this command. After powered on, 80 clocks must be sent to card for initialization before sending any commands to card. Bit should be set while sending first command to card so that controller will initialize clocks before sending command to card.
func (r *RegisterCmdType) SetSendinitialization(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ff7fff)|RegisterCmdFieldSendinitializationMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ff7fff)&^RegisterCmdFieldSendinitializationMask)
	}
}

const (
	RegisterCmdFieldCardnumberShift = 16
	RegisterCmdFieldCardnumberMask  = 0x1f0000
)

// GetCardnumber Card number in use. Represents physical slot number of card being accessed. In SD-only mode, up to two cards are supported.
func (r *RegisterCmdType) GetCardnumber() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldCardnumberMask) >> RegisterCmdFieldCardnumberShift)
}

// SetCardnumber Card number in use. Represents physical slot number of card being accessed. In SD-only mode, up to two cards are supported.
func (r *RegisterCmdType) SetCardnumber(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20e0ffff)|(uint32(value)<<RegisterCmdFieldCardnumberShift))
}

const (
	RegisterCmdFieldUpdateclockregistersonlyShift = 21
	RegisterCmdFieldUpdateclockregistersonlyMask  = 0x200000
)

// GetUpdateclockregistersonly 0: Normal command sequence; 1: Do not send commands, just update clock register value into card clock domain. Following register values are transferred into card clock domain: CLKDIV, CLRSRC, and CLKENA. Changes card clocks (change frequency, truncate off or on, and set low-frequency mode). This is provided in order to change clock frequency or stop clock without having to send command to cards. During normal command sequence, when sdhost_update_clock_registers_only = 0, following control registers are transferred from BIU to CIU: CMD, CMDARG, TMOUT, CTYPE, BLKSIZ, and BYTCNT. CIU uses new register values for new command sequence to card(s). When bit is set, there are no Command Done interrupts because no command is sent to SD_MMC_CEATA cards.
func (r *RegisterCmdType) GetUpdateclockregistersonly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldUpdateclockregistersonlyMask) != 0
}

// SetUpdateclockregistersonly 0: Normal command sequence; 1: Do not send commands, just update clock register value into card clock domain. Following register values are transferred into card clock domain: CLKDIV, CLRSRC, and CLKENA. Changes card clocks (change frequency, truncate off or on, and set low-frequency mode). This is provided in order to change clock frequency or stop clock without having to send command to cards. During normal command sequence, when sdhost_update_clock_registers_only = 0, following control registers are transferred from BIU to CIU: CMD, CMDARG, TMOUT, CTYPE, BLKSIZ, and BYTCNT. CIU uses new register values for new command sequence to card(s). When bit is set, there are no Command Done interrupts because no command is sent to SD_MMC_CEATA cards.
func (r *RegisterCmdType) SetUpdateclockregistersonly(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20dfffff)|RegisterCmdFieldUpdateclockregistersonlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20dfffff)&^RegisterCmdFieldUpdateclockregistersonlyMask)
	}
}

const (
	RegisterCmdFieldReadceatadeviceShift = 22
	RegisterCmdFieldReadceatadeviceMask  = 0x400000
)

// GetReadceatadevice Read access flag. 0: Host is not performing read access (RW_REG or RW_BLK)towards CE-ATA device; 1: Host is performing read access (RW_REG or RW_BLK) towards CE-ATA device. Software should set this bit to indicate that CE-ATA device is being accessed for read transfer. This bit is used to disable read data timeout indication while performing CE-ATA read transfers. Maximum value of I/O transmission delay can be no less than 10 seconds. SD/MMC should not indicate read data timeout while waiting for data from CE-ATA device.
func (r *RegisterCmdType) GetReadceatadevice() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldReadceatadeviceMask) != 0
}

// SetReadceatadevice Read access flag. 0: Host is not performing read access (RW_REG or RW_BLK)towards CE-ATA device; 1: Host is performing read access (RW_REG or RW_BLK) towards CE-ATA device. Software should set this bit to indicate that CE-ATA device is being accessed for read transfer. This bit is used to disable read data timeout indication while performing CE-ATA read transfers. Maximum value of I/O transmission delay can be no less than 10 seconds. SD/MMC should not indicate read data timeout while waiting for data from CE-ATA device.
func (r *RegisterCmdType) SetReadceatadevice(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20bfffff)|RegisterCmdFieldReadceatadeviceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20bfffff)&^RegisterCmdFieldReadceatadeviceMask)
	}
}

const (
	RegisterCmdFieldCcsexpectedShift = 23
	RegisterCmdFieldCcsexpectedMask  = 0x800000
)

// GetCcsexpected Expected Command Completion Signal (CCS) configuration. 0: Interrupts are not enabled in CE-ATA device (nIEN = 1 in ATA control register), or command does not expect CCS from device; 1: Interrupts are enabled in CE-ATA device (nIEN = 0), and RW_BLK command expects command completion signal from CE-ATA device. If the command expects Command Completion Signal (CCS) from the CE-ATA device, the software should set this control bit. SD/MMC sets Data Transfer Over (DTO) bit in RINTSTS register and generates interrupt to host if Data Transfer Over interrupt is not masked.
func (r *RegisterCmdType) GetCcsexpected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldCcsexpectedMask) != 0
}

// SetCcsexpected Expected Command Completion Signal (CCS) configuration. 0: Interrupts are not enabled in CE-ATA device (nIEN = 1 in ATA control register), or command does not expect CCS from device; 1: Interrupts are enabled in CE-ATA device (nIEN = 0), and RW_BLK command expects command completion signal from CE-ATA device. If the command expects Command Completion Signal (CCS) from the CE-ATA device, the software should set this control bit. SD/MMC sets Data Transfer Over (DTO) bit in RINTSTS register and generates interrupt to host if Data Transfer Over interrupt is not masked.
func (r *RegisterCmdType) SetCcsexpected(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x207fffff)|RegisterCmdFieldCcsexpectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x207fffff)&^RegisterCmdFieldCcsexpectedMask)
	}
}

const (
	RegisterCmdFieldUseholeShift = 29
	RegisterCmdFieldUseholeMask  = 0x20000000
)

// GetUsehole Use Hold Register. 0: CMD and DATA sent to card bypassing HOLD Register; 1: CMD and DATA sent to card through the HOLD Register.
func (r *RegisterCmdType) GetUsehole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldUseholeMask) != 0
}

// SetUsehole Use Hold Register. 0: CMD and DATA sent to card bypassing HOLD Register; 1: CMD and DATA sent to card through the HOLD Register.
func (r *RegisterCmdType) SetUsehole(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCmdFieldUseholeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^RegisterCmdFieldUseholeMask)
	}
}

const (
	RegisterCmdFieldStartcmdShift = 31
	RegisterCmdFieldStartcmdMask  = 0x80000000
)

// GetStartcmd Start command. Once command is served by the CIU, this bit is automatically cleared. When this bit is set, host should not attempt to write to any command registers. If a write is attempted, hardware lock error is set in raw interrupt register. Once command is sent and a response is received from SD_MMC_CEATA cards, Command Done bit is set in the raw interrupt Register.
func (r *RegisterCmdType) GetStartcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldStartcmdMask) != 0
}

// SetStartcmd Start command. Once command is served by the CIU, this bit is automatically cleared. When this bit is set, host should not attempt to write to any command registers. If a write is attempted, hardware lock error is set in raw interrupt register. Once command is sent and a response is received from SD_MMC_CEATA cards, Command Done bit is set in the raw interrupt Register.
//
// SetStartcmd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetStartcmd() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x20ffffff)|RegisterCmdFieldStartcmdMask)
}

// RegisterResp0Type Response data register
type RegisterResp0Type uint32

func (r *RegisterResp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResp0FieldResponse0Shift = 0
	RegisterResp0FieldResponse0Mask  = 0xffffffff
)

// GetResponse0 Bit[31:0] of response.
func (r *RegisterResp0Type) GetResponse0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterResp0FieldResponse0Mask) >> RegisterResp0FieldResponse0Shift)
}

// RegisterResp1Type Long response data register
type RegisterResp1Type uint32

func (r *RegisterResp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResp1FieldResponse1Shift = 0
	RegisterResp1FieldResponse1Mask  = 0xffffffff
)

// GetResponse1 Bit[63:32] of long response.
func (r *RegisterResp1Type) GetResponse1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterResp1FieldResponse1Mask) >> RegisterResp1FieldResponse1Shift)
}

// RegisterResp2Type Long response data register
type RegisterResp2Type uint32

func (r *RegisterResp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResp2FieldResponse2Shift = 0
	RegisterResp2FieldResponse2Mask  = 0xffffffff
)

// GetResponse2 Bit[95:64] of long response.
func (r *RegisterResp2Type) GetResponse2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterResp2FieldResponse2Mask) >> RegisterResp2FieldResponse2Shift)
}

// RegisterResp3Type Long response data register
type RegisterResp3Type uint32

func (r *RegisterResp3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResp3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResp3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResp3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResp3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResp3FieldResponse3Shift = 0
	RegisterResp3FieldResponse3Mask  = 0xffffffff
)

// GetResponse3 Bit[127:96] of long response.
func (r *RegisterResp3Type) GetResponse3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterResp3FieldResponse3Mask) >> RegisterResp3FieldResponse3Shift)
}

// RegisterMintstsType Masked interrupt status register
type RegisterMintstsType uint32

func (r *RegisterMintstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMintstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMintstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMintstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMintstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMintstsFieldIntstatusmskShift = 0
	RegisterMintstsFieldIntstatusmskMask  = 0xffff
)

// GetIntstatusmsk Interrupt enabled only if corresponding bit in interrupt mask register is set. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): RX Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation by host timeout (HTO); Bit 9 (DTRO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.
func (r *RegisterMintstsType) GetIntstatusmsk() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMintstsFieldIntstatusmskMask) >> RegisterMintstsFieldIntstatusmskShift)
}

const (
	RegisterMintstsFieldSdiointerruptmskShift = 16
	RegisterMintstsFieldSdiointerruptmskMask  = 0x30000
)

// GetSdiointerruptmsk Interrupt from SDIO card, one bit for each card. Bit[17:16] correspond to card1 and card0, respectively. SDIO interrupt for card is enabled only if corresponding sdhost_sdio_int_mask bit is set in Interrupt mask register (Setting mask bit enables interrupt).
func (r *RegisterMintstsType) GetSdiointerruptmsk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMintstsFieldSdiointerruptmskMask) >> RegisterMintstsFieldSdiointerruptmskShift)
}

// RegisterRintstsType Raw interrupt status register
type RegisterRintstsType uint32

func (r *RegisterRintstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRintstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterRintstsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterRintstsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterRintstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRintstsFieldIntstatusrawShift = 0
	RegisterRintstsFieldIntstatusrawMask  = 0xffff
)

// GetIntstatusraw Setting a bit clears the corresponding interrupt and writing 0 has no effect. Bits are logged regardless of interrupt mask status. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): RX Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation by host timeout (HTO); Bit 9 (DTRO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.
func (r *RegisterRintstsType) GetIntstatusraw() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRintstsFieldIntstatusrawMask) >> RegisterRintstsFieldIntstatusrawShift)
}

// ClearIntstatusraw Setting a bit clears the corresponding interrupt and writing 0 has no effect. Bits are logged regardless of interrupt mask status. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): RX Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation by host timeout (HTO); Bit 9 (DTRO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.
//
// ClearIntstatusraw clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterRintstsType) ClearIntstatusraw(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterRintstsFieldIntstatusrawShift) & RegisterRintstsFieldIntstatusrawMask))
}

const (
	RegisterRintstsFieldSdiointerruptrawShift = 16
	RegisterRintstsFieldSdiointerruptrawMask  = 0x30000
)

// GetSdiointerruptraw Interrupt from SDIO card, one bit for each card. Bit[17:16] correspond to card1 and card0, respectively. Setting a bit clears the corresponding interrupt bit and writing 0 has no effect. 0: No SDIO interrupt from card; 1: SDIO interrupt from card.
func (r *RegisterRintstsType) GetSdiointerruptraw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRintstsFieldSdiointerruptrawMask) >> RegisterRintstsFieldSdiointerruptrawShift)
}

// ClearSdiointerruptraw Interrupt from SDIO card, one bit for each card. Bit[17:16] correspond to card1 and card0, respectively. Setting a bit clears the corresponding interrupt bit and writing 0 has no effect. 0: No SDIO interrupt from card; 1: SDIO interrupt from card.
//
// ClearSdiointerruptraw clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterRintstsType) ClearSdiointerruptraw(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterRintstsFieldSdiointerruptrawShift) & RegisterRintstsFieldSdiointerruptrawMask))
}

// RegisterStatusType SD/MMC status register
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldFiforxwatermarkShift = 0
	RegisterStatusFieldFiforxwatermarkMask  = 0x1
)

// GetFiforxwatermark FIFO reached Receive watermark level, not qualified with data transfer.
func (r *RegisterStatusType) GetFiforxwatermark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFiforxwatermarkMask) != 0
}

const (
	RegisterStatusFieldFifotxwatermarkShift = 1
	RegisterStatusFieldFifotxwatermarkMask  = 0x2
)

// GetFifotxwatermark FIFO reached Transmit watermark level, not qualified with data transfer.
func (r *RegisterStatusType) GetFifotxwatermark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFifotxwatermarkMask) != 0
}

const (
	RegisterStatusFieldFifoemptyShift = 2
	RegisterStatusFieldFifoemptyMask  = 0x4
)

// GetFifoempty FIFO is empty status.
func (r *RegisterStatusType) GetFifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFifoemptyMask) != 0
}

const (
	RegisterStatusFieldFifofullShift = 3
	RegisterStatusFieldFifofullMask  = 0x8
)

// GetFifofull FIFO is full status.
func (r *RegisterStatusType) GetFifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFifofullMask) != 0
}

const (
	RegisterStatusFieldCommandfsmstatesShift = 4
	RegisterStatusFieldCommandfsmstatesMask  = 0xf0
)

// GetCommandfsmstates Command FSM states. 0: Idle; 1: Send init sequence; 2: Send cmd start bit; 3: Send cmd tx bit; 4: Send cmd index + arg; 5: Send cmd crc7; 6: Send cmd end bit; 7: Receive resp start bit; 8: Receive resp IRQ response; 9: Receive resp tx bit; 10: Receive resp cmd idx; 11: Receive resp data; 12: Receive resp crc7; 13: Receive resp end bit; 14: Cmd path wait NCC; 15: Wait, cmd-to-response turnaround.
func (r *RegisterStatusType) GetCommandfsmstates() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCommandfsmstatesMask) >> RegisterStatusFieldCommandfsmstatesShift)
}

const (
	RegisterStatusFieldData3statusShift = 8
	RegisterStatusFieldData3statusMask  = 0x100
)

// GetData3status Raw selected sdhost_card_data[3], checks whether card is present. 0: card not present; 1: card present.
func (r *RegisterStatusType) GetData3status() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldData3statusMask) != 0
}

const (
	RegisterStatusFieldDatabusyShift = 9
	RegisterStatusFieldDatabusyMask  = 0x200
)

// GetDatabusy Inverted version of raw selected sdhost_card_data[0]. 0: Card data not busy; 1: Card data busy.
func (r *RegisterStatusType) GetDatabusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDatabusyMask) != 0
}

const (
	RegisterStatusFieldDatastatemcbusyShift = 10
	RegisterStatusFieldDatastatemcbusyMask  = 0x400
)

// GetDatastatemcbusy Data transmit or receive state-machine is busy.
func (r *RegisterStatusType) GetDatastatemcbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDatastatemcbusyMask) != 0
}

const (
	RegisterStatusFieldResponseindexShift = 11
	RegisterStatusFieldResponseindexMask  = 0x1f800
)

// GetResponseindex Index of previous response, including any auto-stop sent by core.
func (r *RegisterStatusType) GetResponseindex() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldResponseindexMask) >> RegisterStatusFieldResponseindexShift)
}

const (
	RegisterStatusFieldFifocountShift = 17
	RegisterStatusFieldFifocountMask  = 0x3ffe0000
)

// GetFifocount FIFO count, number of filled locations in FIFO.
func (r *RegisterStatusType) GetFifocount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFifocountMask) >> RegisterStatusFieldFifocountShift)
}

// RegisterFifothType FIFO configuration register
type RegisterFifothType uint32

func (r *RegisterFifothType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifothType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifothType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifothType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifothType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifothFieldTxwmarkShift = 0
	RegisterFifothFieldTxwmarkMask  = 0xfff
)

// GetTxwmark FIFO threshold watermark level when transmitting data to card. When FIFO data count is less than or equal to this number, DMA/FIFO request is raised. If Interrupt is enabled, then interrupt occurs. During end of packet, request or interrupt is generated, regardless of threshold programming.In non-DMA mode, when transmit FIFO threshold (TXDR) interrupt is enabled, then interrupt is generated instead of DMA request. During end of packet, on last interrupt, host is responsible for filling FIFO with only required remaining bytes (not before FIFO is full or after CIU completes data transfers, because FIFO may not be empty). In DMA mode, at end of packet, if last transfer is less than burst size, DMA controller does single cycles until required bytes are transferred.
func (r *RegisterFifothType) GetTxwmark() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFifothFieldTxwmarkMask) >> RegisterFifothFieldTxwmarkShift)
}

// SetTxwmark FIFO threshold watermark level when transmitting data to card. When FIFO data count is less than or equal to this number, DMA/FIFO request is raised. If Interrupt is enabled, then interrupt occurs. During end of packet, request or interrupt is generated, regardless of threshold programming.In non-DMA mode, when transmit FIFO threshold (TXDR) interrupt is enabled, then interrupt is generated instead of DMA request. During end of packet, on last interrupt, host is responsible for filling FIFO with only required remaining bytes (not before FIFO is full or after CIU completes data transfers, because FIFO may not be empty). In DMA mode, at end of packet, if last transfer is less than burst size, DMA controller does single cycles until required bytes are transferred.
func (r *RegisterFifothType) SetTxwmark(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifothFieldTxwmarkMask)|(uint32(value)<<RegisterFifothFieldTxwmarkShift))
}

const (
	RegisterFifothFieldRxwmarkShift = 16
	RegisterFifothFieldRxwmarkMask  = 0x7ff0000
)

// GetRxwmark FIFO threshold watermark level when receiving data to card.When FIFO data count reaches greater than this number , DMA/FIFO request is raised. During end of packet, request is generated regardless of threshold programming in order to complete any remaining data.In non-DMA mode, when receiver FIFO threshold (RXDR) interrupt is enabled, then interrupt is generated instead of DMA request.During end of packet, interrupt is not generated if threshold programming is larger than any remaining data. It is responsibility of host to read remaining bytes on seeing Data Transfer Done interrupt.In DMA mode, at end of packet, even if remaining bytes are less than threshold, DMA request does single transfers to flush out any remaining bytes before Data Transfer Done interrupt is set.
func (r *RegisterFifothType) GetRxwmark() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFifothFieldRxwmarkMask) >> RegisterFifothFieldRxwmarkShift)
}

// SetRxwmark FIFO threshold watermark level when receiving data to card.When FIFO data count reaches greater than this number , DMA/FIFO request is raised. During end of packet, request is generated regardless of threshold programming in order to complete any remaining data.In non-DMA mode, when receiver FIFO threshold (RXDR) interrupt is enabled, then interrupt is generated instead of DMA request.During end of packet, interrupt is not generated if threshold programming is larger than any remaining data. It is responsibility of host to read remaining bytes on seeing Data Transfer Done interrupt.In DMA mode, at end of packet, even if remaining bytes are less than threshold, DMA request does single transfers to flush out any remaining bytes before Data Transfer Done interrupt is set.
func (r *RegisterFifothType) SetRxwmark(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifothFieldRxwmarkMask)|(uint32(value)<<RegisterFifothFieldRxwmarkShift))
}

const (
	RegisterFifothFieldDmamultipletransactionsizeShift = 28
	RegisterFifothFieldDmamultipletransactionsizeMask  = 0x70000000
)

// GetDmamultipletransactionsize Burst size of multiple transaction, should be programmed same as DMA controller multiple-transaction-size SDHOST_SRC/DEST_MSIZE. 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer.
func (r *RegisterFifothType) GetDmamultipletransactionsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifothFieldDmamultipletransactionsizeMask) >> RegisterFifothFieldDmamultipletransactionsizeShift)
}

// SetDmamultipletransactionsize Burst size of multiple transaction, should be programmed same as DMA controller multiple-transaction-size SDHOST_SRC/DEST_MSIZE. 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer.
func (r *RegisterFifothType) SetDmamultipletransactionsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifothFieldDmamultipletransactionsizeMask)|(uint32(value)<<RegisterFifothFieldDmamultipletransactionsizeShift))
}

// RegisterCdetectType Card detect register
type RegisterCdetectType uint32

func (r *RegisterCdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCdetectFieldCarddetectnShift = 0
	RegisterCdetectFieldCarddetectnMask  = 0x3
)

// GetCarddetectn Value on sdhost_card_detect_n input ports (1 bit per card), read-only bits. 0 represents presence of card. Only NUM_CARDS number of bits are implemented.
func (r *RegisterCdetectType) GetCarddetectn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCdetectFieldCarddetectnMask) >> RegisterCdetectFieldCarddetectnShift)
}

// RegisterWrtprtType Card write protection (WP) status register
type RegisterWrtprtType uint32

func (r *RegisterWrtprtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrtprtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrtprtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrtprtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrtprtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrtprtFieldWriteprotectShift = 0
	RegisterWrtprtFieldWriteprotectMask  = 0x3
)

// GetWriteprotect Value on sdhost_card_write_prt input ports (1 bit per card). 1 represents write protection. Only NUM_CARDS number of bits are implemented.
func (r *RegisterWrtprtType) GetWriteprotect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWrtprtFieldWriteprotectMask) >> RegisterWrtprtFieldWriteprotectShift)
}

// RegisterTcbcntType Transferred byte count register
type RegisterTcbcntType uint32

func (r *RegisterTcbcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcbcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcbcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcbcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcbcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcbcntFieldTcbcntShift = 0
	RegisterTcbcntFieldTcbcntMask  = 0xffffffff
)

// GetTcbcnt Number of bytes transferred by CIU unit to card.
func (r *RegisterTcbcntType) GetTcbcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTcbcntFieldTcbcntMask) >> RegisterTcbcntFieldTcbcntShift)
}

// RegisterTbbcntType Transferred byte count register
type RegisterTbbcntType uint32

func (r *RegisterTbbcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbbcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbbcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbbcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbbcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbbcntFieldTbbcntShift = 0
	RegisterTbbcntFieldTbbcntMask  = 0xffffffff
)

// GetTbbcnt Number of bytes transferred between Host/DMA memory and BIU FIFO.
func (r *RegisterTbbcntType) GetTbbcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbbcntFieldTbbcntMask) >> RegisterTbbcntFieldTbbcntShift)
}

// RegisterDebnceType Debounce filter time configuration register
type RegisterDebnceType uint32

func (r *RegisterDebnceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebnceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebnceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebnceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebnceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebnceFieldDebouncecountShift = 0
	RegisterDebnceFieldDebouncecountMask  = 0xffffff
)

// GetDebouncecount Number of host clocks (clk) used by debounce filter logic. The typical debounce time is 5 \verb+~+ 25 ms to prevent the card instability when the card is inserted or removed.
func (r *RegisterDebnceType) GetDebouncecount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDebnceFieldDebouncecountMask) >> RegisterDebnceFieldDebouncecountShift)
}

// SetDebouncecount Number of host clocks (clk) used by debounce filter logic. The typical debounce time is 5 \verb+~+ 25 ms to prevent the card instability when the card is inserted or removed.
func (r *RegisterDebnceType) SetDebouncecount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebnceFieldDebouncecountMask)|(uint32(value)<<RegisterDebnceFieldDebouncecountShift))
}

// RegisterUsridType User ID (scratchpad) register
type RegisterUsridType uint32

func (r *RegisterUsridType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsridType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsridType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsridType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsridType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsridFieldUsridShift = 0
	RegisterUsridFieldUsridMask  = 0xffffffff
)

// GetUsrid User identification register, value set by user. Can also be used as a scratchpad register by user.
func (r *RegisterUsridType) GetUsrid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUsridFieldUsridMask) >> RegisterUsridFieldUsridShift)
}

// SetUsrid User identification register, value set by user. Can also be used as a scratchpad register by user.
func (r *RegisterUsridType) SetUsrid(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsridFieldUsridMask)|(uint32(value)<<RegisterUsridFieldUsridShift))
}

// RegisterVeridType Version ID (scratchpad) register
type RegisterVeridType uint32

func (r *RegisterVeridType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVeridType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVeridType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVeridType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVeridType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVeridFieldVersionidShift = 0
	RegisterVeridFieldVersionidMask  = 0xffffffff
)

// GetVersionid Hardware version register. Can also be read by fireware.
func (r *RegisterVeridType) GetVersionid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldVersionidMask) >> RegisterVeridFieldVersionidShift)
}

// RegisterHconType Hardware feature register
type RegisterHconType uint32

func (r *RegisterHconType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHconType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHconType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHconType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHconType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHconFieldCardtypeShift = 0
	RegisterHconFieldCardtypeMask  = 0x1
)

// GetCardtype Hardware support SDIO and MMC.
func (r *RegisterHconType) GetCardtype() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldCardtypeMask) != 0
}

const (
	RegisterHconFieldCardnumShift = 1
	RegisterHconFieldCardnumMask  = 0x3e
)

// GetCardnum Support card number is 2.
func (r *RegisterHconType) GetCardnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldCardnumMask) >> RegisterHconFieldCardnumShift)
}

const (
	RegisterHconFieldBustypeShift = 6
	RegisterHconFieldBustypeMask  = 0x40
)

// GetBustype Register config is APB bus.
func (r *RegisterHconType) GetBustype() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldBustypeMask) != 0
}

const (
	RegisterHconFieldDatawidthShift = 7
	RegisterHconFieldDatawidthMask  = 0x380
)

// GetDatawidth Regisger data widht is 32.
func (r *RegisterHconType) GetDatawidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldDatawidthMask) >> RegisterHconFieldDatawidthShift)
}

const (
	RegisterHconFieldAddrwidthShift = 10
	RegisterHconFieldAddrwidthMask  = 0xfc00
)

// GetAddrwidth Register address width is 32.
func (r *RegisterHconType) GetAddrwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldAddrwidthMask) >> RegisterHconFieldAddrwidthShift)
}

const (
	RegisterHconFieldDmawidthShift = 18
	RegisterHconFieldDmawidthMask  = 0x1c0000
)

// GetDmawidth DMA data witdth is 32.
func (r *RegisterHconType) GetDmawidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldDmawidthMask) >> RegisterHconFieldDmawidthShift)
}

const (
	RegisterHconFieldRamindiseShift = 21
	RegisterHconFieldRamindiseMask  = 0x200000
)

// GetRamindise Inside RAM in SDMMC module.
func (r *RegisterHconType) GetRamindise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldRamindiseMask) != 0
}

const (
	RegisterHconFieldHoldShift = 22
	RegisterHconFieldHoldMask  = 0x400000
)

// GetHold Have a hold regiser in data path .
func (r *RegisterHconType) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldHoldMask) != 0
}

const (
	RegisterHconFieldNumclkdivShift = 24
	RegisterHconFieldNumclkdivMask  = 0x3000000
)

// GetNumclkdiv Have 4 clk divider in design .
func (r *RegisterHconType) GetNumclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHconFieldNumclkdivMask) >> RegisterHconFieldNumclkdivShift)
}

// RegisterUhsType UHS-1 register
type RegisterUhsType uint32

func (r *RegisterUhsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUhsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUhsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUhsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUhsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUhsFieldDdrShift = 16
	RegisterUhsFieldDdrMask  = 0x30000
)

// GetDdr DDR mode selecton,1 bit for each card. 0-Non-DDR mdoe. 1-DDR mdoe.
func (r *RegisterUhsType) GetDdr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUhsFieldDdrMask) >> RegisterUhsFieldDdrShift)
}

// SetDdr DDR mode selecton,1 bit for each card. 0-Non-DDR mdoe. 1-DDR mdoe.
func (r *RegisterUhsType) SetDdr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUhsFieldDdrMask)|(uint32(value)<<RegisterUhsFieldDdrShift))
}

// RegisterRstnType Card reset register
type RegisterRstnType uint32

func (r *RegisterRstnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRstnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRstnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRstnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRstnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRstnFieldCardresetShift = 0
	RegisterRstnFieldCardresetMask  = 0x3
)

// GetCardreset Hardware reset. 1: Active mode; 0: Reset. These bits cause the cards to enter pre-idle state, which requires them to be re-initialized. SDHOST_RST_CARD_RESET[0] should be set to 1'b0 to reset card0, SDHOST_RST_CARD_RESET[1] should be set to 1'b0 to reset card1.
func (r *RegisterRstnType) GetCardreset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRstnFieldCardresetMask) >> RegisterRstnFieldCardresetShift)
}

// SetCardreset Hardware reset. 1: Active mode; 0: Reset. These bits cause the cards to enter pre-idle state, which requires them to be re-initialized. SDHOST_RST_CARD_RESET[0] should be set to 1'b0 to reset card0, SDHOST_RST_CARD_RESET[1] should be set to 1'b0 to reset card1.
func (r *RegisterRstnType) SetCardreset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRstnFieldCardresetMask)|(uint32(value)<<RegisterRstnFieldCardresetShift))
}

// RegisterBmodType Burst mode transfer configuration register
type RegisterBmodType uint32

func (r *RegisterBmodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBmodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterBmodType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x782)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterBmodType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x782)&^mask)
}

func (r *RegisterBmodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBmodFieldSwrShift = 0
	RegisterBmodFieldSwrMask  = 0x1
)

// GetSwr Software Reset. When set, the DMA Controller resets all its internal registers. It is automatically cleared after one clock cycle.
func (r *RegisterBmodType) GetSwr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBmodFieldSwrMask) != 0
}

// SetSwr Software Reset. When set, the DMA Controller resets all its internal registers. It is automatically cleared after one clock cycle.
//
// SetSwr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterBmodType) SetSwr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x782)|RegisterBmodFieldSwrMask)
}

const (
	RegisterBmodFieldFbShift = 1
	RegisterBmodFieldFbMask  = 0x2
)

// GetFb Fixed Burst. Controls whether the AHB Master interface performs fixed burst transfers or not. When set, the AHB will use only SINGLE, INCR4, INCR8 or INCR16 during start of normal burst transfers. When reset, the AHB will use SINGLE and INCR burst transfer operations.
func (r *RegisterBmodType) GetFb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBmodFieldFbMask) != 0
}

// SetFb Fixed Burst. Controls whether the AHB Master interface performs fixed burst transfers or not. When set, the AHB will use only SINGLE, INCR4, INCR8 or INCR16 during start of normal burst transfers. When reset, the AHB will use SINGLE and INCR burst transfer operations.
func (r *RegisterBmodType) SetFb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x780)|RegisterBmodFieldFbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x780)&^RegisterBmodFieldFbMask)
	}
}

const (
	RegisterBmodFieldDeShift = 7
	RegisterBmodFieldDeMask  = 0x80
)

// GetDe IDMAC Enable. When set, the IDMAC is enabled.
func (r *RegisterBmodType) GetDe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBmodFieldDeMask) != 0
}

// SetDe IDMAC Enable. When set, the IDMAC is enabled.
func (r *RegisterBmodType) SetDe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x702)|RegisterBmodFieldDeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x702)&^RegisterBmodFieldDeMask)
	}
}

const (
	RegisterBmodFieldPblShift = 8
	RegisterBmodFieldPblMask  = 0x700
)

// GetPbl Programmable Burst Length. These bits indicate the maximum number of beats to be performed in one IDMAC???Internal DMA Control???transaction. The IDMAC will always attempt to burst as specified in PBL each time it starts a burst transfer on the host bus. The permissible values are 1, 4, 8, 16, 32, 64, 128 and 256. This value is the mirror of MSIZE of FIFOTH register. In order to change this value, write the required value to FIFOTH register. This is an encode value as follows: 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer. PBL is a read-only value and is applicable only for data access, it does not apply to descriptor access.
func (r *RegisterBmodType) GetPbl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmodFieldPblMask) >> RegisterBmodFieldPblShift)
}

// SetPbl Programmable Burst Length. These bits indicate the maximum number of beats to be performed in one IDMAC???Internal DMA Control???transaction. The IDMAC will always attempt to burst as specified in PBL each time it starts a burst transfer on the host bus. The permissible values are 1, 4, 8, 16, 32, 64, 128 and 256. This value is the mirror of MSIZE of FIFOTH register. In order to change this value, write the required value to FIFOTH register. This is an encode value as follows: 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer. PBL is a read-only value and is applicable only for data access, it does not apply to descriptor access.
func (r *RegisterBmodType) SetPbl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x82)|(uint32(value)<<RegisterBmodFieldPblShift))
}

// RegisterPldmndType Poll demand configuration register
type RegisterPldmndType uint32

func (r *RegisterPldmndType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPldmndType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPldmndType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPldmndType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPldmndType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPldmndFieldPdShift = 0
	RegisterPldmndFieldPdMask  = 0xffffffff
)

// SetPd Poll Demand. If the OWNER bit of a descriptor is not set, the FSM goes to the Suspend state. The host needs to write any value into this register for the IDMAC FSM to resume normal descriptor fetch operation. This is a write only .
func (r *RegisterPldmndType) SetPd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPldmndFieldPdMask)|(uint32(value)<<RegisterPldmndFieldPdShift))
}

// RegisterDbaddrType Descriptor base address register
type RegisterDbaddrType uint32

func (r *RegisterDbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbaddrFieldDbaddrShift = 0
	RegisterDbaddrFieldDbaddrMask  = 0xffffffff
)

// GetDbaddr Start of Descriptor List. Contains the base address of the First Descriptor. The LSB bits [1:0] are ignored and taken as all-zero by the IDMAC internally. Hence these LSB bits may be treated as read-only.
func (r *RegisterDbaddrType) GetDbaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbaddrFieldDbaddrMask) >> RegisterDbaddrFieldDbaddrShift)
}

// SetDbaddr Start of Descriptor List. Contains the base address of the First Descriptor. The LSB bits [1:0] are ignored and taken as all-zero by the IDMAC internally. Hence these LSB bits may be treated as read-only.
func (r *RegisterDbaddrType) SetDbaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbaddrFieldDbaddrMask)|(uint32(value)<<RegisterDbaddrFieldDbaddrShift))
}

// RegisterIdstsType IDMAC status register
type RegisterIdstsType uint32

func (r *RegisterIdstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIdstsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIdstsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)&^mask)
}

func (r *RegisterIdstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdstsFieldTiShift = 0
	RegisterIdstsFieldTiMask  = 0x1
)

// GetTi Transmit Interrupt. Indicates that data transmission is finished for a descriptor. Writing 1 clears this bit.
func (r *RegisterIdstsType) GetTi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldTiMask) != 0
}

// ClearTi Transmit Interrupt. Indicates that data transmission is finished for a descriptor. Writing 1 clears this bit.
//
// ClearTi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearTi() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldTiMask)
}

const (
	RegisterIdstsFieldRiShift = 1
	RegisterIdstsFieldRiMask  = 0x2
)

// GetRi Receive Interrupt. Indicates the completion of data reception for a descriptor. Writing 1 clears this bit.
func (r *RegisterIdstsType) GetRi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldRiMask) != 0
}

// ClearRi Receive Interrupt. Indicates the completion of data reception for a descriptor. Writing 1 clears this bit.
//
// ClearRi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearRi() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldRiMask)
}

const (
	RegisterIdstsFieldFbeShift = 2
	RegisterIdstsFieldFbeMask  = 0x4
)

// GetFbe Fatal Bus Error Interrupt. Indicates that a Bus Error occurred (IDSTS[12:10]) . When this bit is set, the DMA disables all its bus accesses. Writing 1 clears this bit.
func (r *RegisterIdstsType) GetFbe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldFbeMask) != 0
}

// ClearFbe Fatal Bus Error Interrupt. Indicates that a Bus Error occurred (IDSTS[12:10]) . When this bit is set, the DMA disables all its bus accesses. Writing 1 clears this bit.
//
// ClearFbe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearFbe() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldFbeMask)
}

const (
	RegisterIdstsFieldDuShift = 4
	RegisterIdstsFieldDuMask  = 0x10
)

// GetDu Descriptor Unavailable Interrupt. This bit is set when the descriptor is unavailable due to OWNER bit = 0 (DES0[31] = 0). Writing 1 clears this bit.
func (r *RegisterIdstsType) GetDu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldDuMask) != 0
}

// ClearDu Descriptor Unavailable Interrupt. This bit is set when the descriptor is unavailable due to OWNER bit = 0 (DES0[31] = 0). Writing 1 clears this bit.
//
// ClearDu clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearDu() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldDuMask)
}

const (
	RegisterIdstsFieldCesShift = 5
	RegisterIdstsFieldCesMask  = 0x20
)

// GetCes Card Error Summary. Indicates the status of the transaction to/from the card, also present in RINTSTS. Indicates the logical OR of the following bits: EBE : End Bit Error; RTO : Response Timeout/Boot Ack Timeout; RCRC : Response CRC; SBE : Start Bit Error; DRTO : Data Read Timeout/BDS timeout; DCRC : Data CRC for Receive; RE : Response Error. Writing 1 clears this bit. The abort condition of the IDMAC depends on the setting of this CES bit. If the CES bit is enabled, then the IDMAC aborts on a response error.
func (r *RegisterIdstsType) GetCes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldCesMask) != 0
}

// ClearCes Card Error Summary. Indicates the status of the transaction to/from the card, also present in RINTSTS. Indicates the logical OR of the following bits: EBE : End Bit Error; RTO : Response Timeout/Boot Ack Timeout; RCRC : Response CRC; SBE : Start Bit Error; DRTO : Data Read Timeout/BDS timeout; DCRC : Data CRC for Receive; RE : Response Error. Writing 1 clears this bit. The abort condition of the IDMAC depends on the setting of this CES bit. If the CES bit is enabled, then the IDMAC aborts on a response error.
//
// ClearCes clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearCes() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldCesMask)
}

const (
	RegisterIdstsFieldNisShift = 8
	RegisterIdstsFieldNisMask  = 0x100
)

// GetNis Normal Interrupt Summary. Logical OR of the following: IDSTS[0] : Transmit Interrupt, IDSTS[1] : Receive Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes NIS to be set is cleared. Writing 1 clears this bit.
func (r *RegisterIdstsType) GetNis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldNisMask) != 0
}

// ClearNis Normal Interrupt Summary. Logical OR of the following: IDSTS[0] : Transmit Interrupt, IDSTS[1] : Receive Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes NIS to be set is cleared. Writing 1 clears this bit.
//
// ClearNis clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearNis() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldNisMask)
}

const (
	RegisterIdstsFieldAisShift = 9
	RegisterIdstsFieldAisMask  = 0x200
)

// GetAis Abnormal Interrupt Summary. Logical OR of the following: IDSTS[2] : Fatal Bus Interrupt, IDSTS[4] : DU bit Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes AIS to be set is cleared. Writing 1 clears this bit.
func (r *RegisterIdstsType) GetAis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldAisMask) != 0
}

// ClearAis Abnormal Interrupt Summary. Logical OR of the following: IDSTS[2] : Fatal Bus Interrupt, IDSTS[4] : DU bit Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes AIS to be set is cleared. Writing 1 clears this bit.
//
// ClearAis clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearAis() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|RegisterIdstsFieldAisMask)
}

const (
	RegisterIdstsFieldFbecodeShift = 10
	RegisterIdstsFieldFbecodeMask  = 0x1c00
)

// GetFbecode Fatal Bus Error Code. Indicates the type of error that caused a Bus Error. Valid only when the Fatal Bus Error bit IDSTS[2] is set. This field does not generate an interrupt. 001: Host Abort received during transmission; 010: Host Abort received during reception; Others: Reserved.
func (r *RegisterIdstsType) GetFbecode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldFbecodeMask) >> RegisterIdstsFieldFbecodeShift)
}

// ClearFbecode Fatal Bus Error Code. Indicates the type of error that caused a Bus Error. Valid only when the Fatal Bus Error bit IDSTS[2] is set. This field does not generate an interrupt. 001: Host Abort received during transmission; 010: Host Abort received during reception; Others: Reserved.
//
// ClearFbecode clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIdstsType) ClearFbecode(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000)|((uint32(bits)<<RegisterIdstsFieldFbecodeShift)&RegisterIdstsFieldFbecodeMask))
}

const (
	RegisterIdstsFieldFsmShift = 13
	RegisterIdstsFieldFsmMask  = 0x1e000
)

// GetFsm DMAC FSM present state. 0: DMA_IDLE (idle state); 1: DMA_SUSPEND (suspend state); 2: DESC_RD (descriptor reading state); 3: DESC_CHK (descriptor checking state); 4: DMA_RD_REQ_WAIT (read-data request waiting state); 5: DMA_WR_REQ_WAIT (write-data request waiting state); 6: DMA_RD (data-read state); 7: DMA_WR (data-write state); 8: DESC_CLOSE (descriptor close state).
func (r *RegisterIdstsType) GetFsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdstsFieldFsmMask) >> RegisterIdstsFieldFsmShift)
}

// SetFsm DMAC FSM present state. 0: DMA_IDLE (idle state); 1: DMA_SUSPEND (suspend state); 2: DESC_RD (descriptor reading state); 3: DESC_CHK (descriptor checking state); 4: DMA_RD_REQ_WAIT (read-data request waiting state); 5: DMA_WR_REQ_WAIT (write-data request waiting state); 6: DMA_RD (data-read state); 7: DMA_WR (data-write state); 8: DESC_CLOSE (descriptor close state).
func (r *RegisterIdstsType) SetFsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterIdstsFieldFsmShift))
}

// RegisterIdintenType IDMAC interrupt enable register
type RegisterIdintenType uint32

func (r *RegisterIdintenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdintenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdintenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdintenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdintenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdintenFieldTiShift = 0
	RegisterIdintenFieldTiMask  = 0x1
)

// GetTi Transmit Interrupt Enable. When set with Normal Interrupt Summary Enable, Transmit Interrupt is enabled. When reset, Transmit Interrupt is disabled.
func (r *RegisterIdintenType) GetTi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldTiMask) != 0
}

// SetTi Transmit Interrupt Enable. When set with Normal Interrupt Summary Enable, Transmit Interrupt is enabled. When reset, Transmit Interrupt is disabled.
func (r *RegisterIdintenType) SetTi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldTiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldTiMask)
	}
}

const (
	RegisterIdintenFieldRiShift = 1
	RegisterIdintenFieldRiMask  = 0x2
)

// GetRi Receive Interrupt Enable. When set with Normal Interrupt Summary Enable, Receive Interrupt is enabled. When reset, Receive Interrupt is disabled.
func (r *RegisterIdintenType) GetRi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldRiMask) != 0
}

// SetRi Receive Interrupt Enable. When set with Normal Interrupt Summary Enable, Receive Interrupt is enabled. When reset, Receive Interrupt is disabled.
func (r *RegisterIdintenType) SetRi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldRiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldRiMask)
	}
}

const (
	RegisterIdintenFieldFbeShift = 2
	RegisterIdintenFieldFbeMask  = 0x4
)

// GetFbe Fatal Bus Error Enable. When set with Abnormal Interrupt Summary Enable, the Fatal Bus Error Interrupt is enabled. When reset, Fatal Bus Error Enable Interrupt is disabled.
func (r *RegisterIdintenType) GetFbe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldFbeMask) != 0
}

// SetFbe Fatal Bus Error Enable. When set with Abnormal Interrupt Summary Enable, the Fatal Bus Error Interrupt is enabled. When reset, Fatal Bus Error Enable Interrupt is disabled.
func (r *RegisterIdintenType) SetFbe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldFbeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldFbeMask)
	}
}

const (
	RegisterIdintenFieldDuShift = 4
	RegisterIdintenFieldDuMask  = 0x10
)

// GetDu Descriptor Unavailable Interrupt. When set along with Abnormal Interrupt Summary Enable, the DU interrupt is enabled.
func (r *RegisterIdintenType) GetDu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldDuMask) != 0
}

// SetDu Descriptor Unavailable Interrupt. When set along with Abnormal Interrupt Summary Enable, the DU interrupt is enabled.
func (r *RegisterIdintenType) SetDu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldDuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldDuMask)
	}
}

const (
	RegisterIdintenFieldCesShift = 5
	RegisterIdintenFieldCesMask  = 0x20
)

// GetCes Card Error summary Interrupt Enable. When set, it enables the Card Interrupt summary.
func (r *RegisterIdintenType) GetCes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldCesMask) != 0
}

// SetCes Card Error summary Interrupt Enable. When set, it enables the Card Interrupt summary.
func (r *RegisterIdintenType) SetCes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldCesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldCesMask)
	}
}

const (
	RegisterIdintenFieldNiShift = 8
	RegisterIdintenFieldNiMask  = 0x100
)

// GetNi Normal Interrupt Summary Enable. When set, a normal interrupt is enabled. When reset, a normal interrupt is disabled. This bit enables the following bits: IDINTEN[0]: Transmit Interrupt; IDINTEN[1]: Receive Interrupt.
func (r *RegisterIdintenType) GetNi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldNiMask) != 0
}

// SetNi Normal Interrupt Summary Enable. When set, a normal interrupt is enabled. When reset, a normal interrupt is disabled. This bit enables the following bits: IDINTEN[0]: Transmit Interrupt; IDINTEN[1]: Receive Interrupt.
func (r *RegisterIdintenType) SetNi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldNiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldNiMask)
	}
}

const (
	RegisterIdintenFieldAiShift = 9
	RegisterIdintenFieldAiMask  = 0x200
)

// GetAi Abnormal Interrupt Summary Enable. When set, an abnormal interrupt is enabled. This bit enables the following bits: IDINTEN[2]: Fatal Bus Error Interrupt; IDINTEN[4]: DU Interrupt.
func (r *RegisterIdintenType) GetAi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdintenFieldAiMask) != 0
}

// SetAi Abnormal Interrupt Summary Enable. When set, an abnormal interrupt is enabled. This bit enables the following bits: IDINTEN[2]: Fatal Bus Error Interrupt; IDINTEN[4]: DU Interrupt.
func (r *RegisterIdintenType) SetAi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdintenFieldAiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdintenFieldAiMask)
	}
}

// RegisterDscaddrType Host descriptor address pointer
type RegisterDscaddrType uint32

func (r *RegisterDscaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDscaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDscaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDscaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDscaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDscaddrFieldDscaddrShift = 0
	RegisterDscaddrFieldDscaddrMask  = 0xffffffff
)

// GetDscaddr Host Descriptor Address Pointer, updated by IDMAC during operation and cleared on reset. This register points to the start address of the current descriptor read by the IDMAC.
func (r *RegisterDscaddrType) GetDscaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDscaddrFieldDscaddrMask) >> RegisterDscaddrFieldDscaddrShift)
}

// RegisterBufaddrType Host buffer address pointer register
type RegisterBufaddrType uint32

func (r *RegisterBufaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBufaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBufaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBufaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBufaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBufaddrFieldBufaddrShift = 0
	RegisterBufaddrFieldBufaddrMask  = 0xffffffff
)

// GetBufaddr Host Buffer Address Pointer, updated by IDMAC during operation and cleared on reset. This register points to the current Data Buffer Address being accessed by the IDMAC.
func (r *RegisterBufaddrType) GetBufaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBufaddrFieldBufaddrMask) >> RegisterBufaddrFieldBufaddrShift)
}

// RegisterCardthrctlType Card Threshold Control register
type RegisterCardthrctlType uint32

func (r *RegisterCardthrctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCardthrctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCardthrctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCardthrctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCardthrctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCardthrctlFieldCardrdthrenShift = 0
	RegisterCardthrctlFieldCardrdthrenMask  = 0x1
)

// GetCardrdthren Card read threshold enable. 1'b0-Card read threshold disabled. 1'b1-Card read threshold enabled.
func (r *RegisterCardthrctlType) GetCardrdthren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCardthrctlFieldCardrdthrenMask) != 0
}

// SetCardrdthren Card read threshold enable. 1'b0-Card read threshold disabled. 1'b1-Card read threshold enabled.
func (r *RegisterCardthrctlType) SetCardrdthren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCardthrctlFieldCardrdthrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCardthrctlFieldCardrdthrenMask)
	}
}

const (
	RegisterCardthrctlFieldCardclrintenShift = 1
	RegisterCardthrctlFieldCardclrintenMask  = 0x2
)

// GetCardclrinten Busy clear interrupt generation: 1'b0-Busy clear interrypt disabled. 1'b1-Busy clear interrypt enabled.
func (r *RegisterCardthrctlType) GetCardclrinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCardthrctlFieldCardclrintenMask) != 0
}

// SetCardclrinten Busy clear interrupt generation: 1'b0-Busy clear interrypt disabled. 1'b1-Busy clear interrypt enabled.
func (r *RegisterCardthrctlType) SetCardclrinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCardthrctlFieldCardclrintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCardthrctlFieldCardclrintenMask)
	}
}

const (
	RegisterCardthrctlFieldCardwrthrenShift = 2
	RegisterCardthrctlFieldCardwrthrenMask  = 0x4
)

// GetCardwrthren Applicable when HS400 mode is enabled. 1'b0-Card write Threshold disabled. 1'b1-Card write Threshold enabled.
func (r *RegisterCardthrctlType) GetCardwrthren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCardthrctlFieldCardwrthrenMask) != 0
}

// SetCardwrthren Applicable when HS400 mode is enabled. 1'b0-Card write Threshold disabled. 1'b1-Card write Threshold enabled.
func (r *RegisterCardthrctlType) SetCardwrthren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCardthrctlFieldCardwrthrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCardthrctlFieldCardwrthrenMask)
	}
}

const (
	RegisterCardthrctlFieldCardthresholdShift = 16
	RegisterCardthrctlFieldCardthresholdMask  = 0xffff0000
)

// GetCardthreshold The inside FIFO size is 512,This register is applicable when SDHOST_CARDERTHREN_REG is set to 1 or SDHOST_CARDRDTHREN_REG set to 1.
func (r *RegisterCardthrctlType) GetCardthreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCardthrctlFieldCardthresholdMask) >> RegisterCardthrctlFieldCardthresholdShift)
}

// SetCardthreshold The inside FIFO size is 512,This register is applicable when SDHOST_CARDERTHREN_REG is set to 1 or SDHOST_CARDRDTHREN_REG set to 1.
func (r *RegisterCardthrctlType) SetCardthreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCardthrctlFieldCardthresholdMask)|(uint32(value)<<RegisterCardthrctlFieldCardthresholdShift))
}

// RegisterEmmcddrType eMMC DDR register
type RegisterEmmcddrType uint32

func (r *RegisterEmmcddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEmmcddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEmmcddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEmmcddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEmmcddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEmmcddrFieldHalfstartbitShift = 0
	RegisterEmmcddrFieldHalfstartbitMask  = 0x3
)

// GetHalfstartbit Control for start bit detection mechanism duration of start bit.Each bit refers to one slot.Set this bit to 1 for eMMC4.5 and above,set to 0 for SD applications.For eMMC4.5,start bit can be: 1'b0-Full cycle. 1'b1-less than one full cycle.
func (r *RegisterEmmcddrType) GetHalfstartbit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEmmcddrFieldHalfstartbitMask) >> RegisterEmmcddrFieldHalfstartbitShift)
}

// SetHalfstartbit Control for start bit detection mechanism duration of start bit.Each bit refers to one slot.Set this bit to 1 for eMMC4.5 and above,set to 0 for SD applications.For eMMC4.5,start bit can be: 1'b0-Full cycle. 1'b1-less than one full cycle.
func (r *RegisterEmmcddrType) SetHalfstartbit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEmmcddrFieldHalfstartbitMask)|(uint32(value)<<RegisterEmmcddrFieldHalfstartbitShift))
}

const (
	RegisterEmmcddrFieldHs400modeShift = 31
	RegisterEmmcddrFieldHs400modeMask  = 0x80000000
)

// GetHs400mode Set 1 to enable HS400 mode.
func (r *RegisterEmmcddrType) GetHs400mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEmmcddrFieldHs400modeMask) != 0
}

// SetHs400mode Set 1 to enable HS400 mode.
func (r *RegisterEmmcddrType) SetHs400mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEmmcddrFieldHs400modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEmmcddrFieldHs400modeMask)
	}
}

// RegisterEnshiftType Enable Phase Shift register
type RegisterEnshiftType uint32

func (r *RegisterEnshiftType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnshiftType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnshiftType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnshiftType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnshiftType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnshiftFieldEnableshiftShift = 0
	RegisterEnshiftFieldEnableshiftMask  = 0xf
)

// GetEnableshift Control for the amount of phase shift provided on the default enables in the design.Two bits assigned for each card. 2'b00-Default phase shift. 2'b01-Enables shifted to next immediate positive edge. 2'b10-Enables shifted to next immediate negative edge. 2'b11-Reserved.
func (r *RegisterEnshiftType) GetEnableshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEnshiftFieldEnableshiftMask) >> RegisterEnshiftFieldEnableshiftShift)
}

// SetEnableshift Control for the amount of phase shift provided on the default enables in the design.Two bits assigned for each card. 2'b00-Default phase shift. 2'b01-Enables shifted to next immediate positive edge. 2'b10-Enables shifted to next immediate negative edge. 2'b11-Reserved.
func (r *RegisterEnshiftType) SetEnableshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnshiftFieldEnableshiftMask)|(uint32(value)<<RegisterEnshiftFieldEnableshiftShift))
}

// RegisterBuffifoType CPU write and read transmit data by FIFO
type RegisterBuffifoType uint32

func (r *RegisterBuffifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBuffifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBuffifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBuffifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBuffifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBuffifoFieldBuffifoShift = 0
	RegisterBuffifoFieldBuffifoMask  = 0xffffffff
)

// GetBuffifo CPU write and read transmit data by FIFO. This register points to the current Data FIFO .
func (r *RegisterBuffifoType) GetBuffifo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBuffifoFieldBuffifoMask) >> RegisterBuffifoFieldBuffifoShift)
}

// SetBuffifo CPU write and read transmit data by FIFO. This register points to the current Data FIFO .
func (r *RegisterBuffifoType) SetBuffifo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBuffifoFieldBuffifoMask)|(uint32(value)<<RegisterBuffifoFieldBuffifoShift))
}

// RegisterClkedgeselType SDIO control register.
type RegisterClkedgeselType uint32

func (r *RegisterClkedgeselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkedgeselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkedgeselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkedgeselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkedgeselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkedgeselFieldCclkinedgedrvselShift = 0
	RegisterClkedgeselFieldCclkinedgedrvselMask  = 0x7
)

// GetCclkinedgedrvsel It's used to select the clock phase of the output signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) GetCclkinedgedrvsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCclkinedgedrvselMask) >> RegisterClkedgeselFieldCclkinedgedrvselShift)
}

// SetCclkinedgedrvsel It's used to select the clock phase of the output signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) SetCclkinedgedrvsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCclkinedgedrvselMask)|(uint32(value)<<RegisterClkedgeselFieldCclkinedgedrvselShift))
}

const (
	RegisterClkedgeselFieldCclkinedgesamselShift = 3
	RegisterClkedgeselFieldCclkinedgesamselMask  = 0x38
)

// GetCclkinedgesamsel It's used to select the clock phase of the input signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) GetCclkinedgesamsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCclkinedgesamselMask) >> RegisterClkedgeselFieldCclkinedgesamselShift)
}

// SetCclkinedgesamsel It's used to select the clock phase of the input signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) SetCclkinedgesamsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCclkinedgesamselMask)|(uint32(value)<<RegisterClkedgeselFieldCclkinedgesamselShift))
}

const (
	RegisterClkedgeselFieldCclkinedgeslfselShift = 6
	RegisterClkedgeselFieldCclkinedgeslfselMask  = 0x1c0
)

// GetCclkinedgeslfsel It's used to select the clock phase of the internal signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) GetCclkinedgeslfsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCclkinedgeslfselMask) >> RegisterClkedgeselFieldCclkinedgeslfselShift)
}

// SetCclkinedgeslfsel It's used to select the clock phase of the internal signal from phase 0, phase 90, phase 180, phase 270.
func (r *RegisterClkedgeselType) SetCclkinedgeslfsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCclkinedgeslfselMask)|(uint32(value)<<RegisterClkedgeselFieldCclkinedgeslfselShift))
}

const (
	RegisterClkedgeselFieldCcllkinedgehShift = 9
	RegisterClkedgeselFieldCcllkinedgehMask  = 0x1e00
)

// GetCcllkinedgeh The high level of the divider clock. The value should be smaller than CCLKIN_EDGE_L.
func (r *RegisterClkedgeselType) GetCcllkinedgeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCcllkinedgehMask) >> RegisterClkedgeselFieldCcllkinedgehShift)
}

// SetCcllkinedgeh The high level of the divider clock. The value should be smaller than CCLKIN_EDGE_L.
func (r *RegisterClkedgeselType) SetCcllkinedgeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCcllkinedgehMask)|(uint32(value)<<RegisterClkedgeselFieldCcllkinedgehShift))
}

const (
	RegisterClkedgeselFieldCcllkinedgelShift = 13
	RegisterClkedgeselFieldCcllkinedgelMask  = 0x1e000
)

// GetCcllkinedgel The low level of the divider clock. The value should be larger than CCLKIN_EDGE_H.
func (r *RegisterClkedgeselType) GetCcllkinedgel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCcllkinedgelMask) >> RegisterClkedgeselFieldCcllkinedgelShift)
}

// SetCcllkinedgel The low level of the divider clock. The value should be larger than CCLKIN_EDGE_H.
func (r *RegisterClkedgeselType) SetCcllkinedgel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCcllkinedgelMask)|(uint32(value)<<RegisterClkedgeselFieldCcllkinedgelShift))
}

const (
	RegisterClkedgeselFieldCcllkinedgenShift = 17
	RegisterClkedgeselFieldCcllkinedgenMask  = 0x1e0000
)

// GetCcllkinedgen The clock division of cclk_in.
func (r *RegisterClkedgeselType) GetCcllkinedgen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCcllkinedgenMask) >> RegisterClkedgeselFieldCcllkinedgenShift)
}

// SetCcllkinedgen The clock division of cclk_in.
func (r *RegisterClkedgeselType) SetCcllkinedgen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCcllkinedgenMask)|(uint32(value)<<RegisterClkedgeselFieldCcllkinedgenShift))
}

const (
	RegisterClkedgeselFieldEsdiomodeShift = 21
	RegisterClkedgeselFieldEsdiomodeMask  = 0x200000
)

// GetEsdiomode Enable esdio mode.
func (r *RegisterClkedgeselType) GetEsdiomode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldEsdiomodeMask) != 0
}

// SetEsdiomode Enable esdio mode.
func (r *RegisterClkedgeselType) SetEsdiomode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkedgeselFieldEsdiomodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldEsdiomodeMask)
	}
}

const (
	RegisterClkedgeselFieldEsdmodeShift = 22
	RegisterClkedgeselFieldEsdmodeMask  = 0x400000
)

// GetEsdmode Enable esd mode.
func (r *RegisterClkedgeselType) GetEsdmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldEsdmodeMask) != 0
}

// SetEsdmode Enable esd mode.
func (r *RegisterClkedgeselType) SetEsdmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkedgeselFieldEsdmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldEsdmodeMask)
	}
}

const (
	RegisterClkedgeselFieldCclkenShift = 23
	RegisterClkedgeselFieldCclkenMask  = 0x800000
)

// GetCclken Sdio clock enable.
func (r *RegisterClkedgeselType) GetCclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkedgeselFieldCclkenMask) != 0
}

// SetCclken Sdio clock enable.
func (r *RegisterClkedgeselType) SetCclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkedgeselFieldCclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkedgeselFieldCclkenMask)
	}
}
