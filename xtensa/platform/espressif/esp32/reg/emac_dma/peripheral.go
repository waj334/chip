//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package emac_dma

import (
	"unsafe"
	"volatile"
)

var (
	EmacDma = (*_emacDma)(unsafe.Pointer(uintptr(0x3ff69000)))
)

type _emacDma struct {
	Dmabusmode       RegisterDmabusmodeType
	Dmatxpolldemand  RegisterDmatxpolldemandType
	Dmarxpolldemand  RegisterDmarxpolldemandType
	Dmarxbaseaddr    RegisterDmarxbaseaddrType
	Dmatxbaseaddr    RegisterDmatxbaseaddrType
	Dmastatus        RegisterDmastatusType
	Dmaoperationmode RegisterDmaoperationmodeType
	Dmainen          RegisterDmainenType
	Dmamissedfr      RegisterDmamissedfrType
	Dmarintwdtimer   RegisterDmarintwdtimerType
	_                [32]byte
	Dmatxcurrdesc    RegisterDmatxcurrdescType
	Dmarxcurrdesc    RegisterDmarxcurrdescType
	Dmatxcurraddrbuf RegisterDmatxcurraddrbufType
	Dmarxcurraddrbuf RegisterDmarxcurraddrbufType
}

// RegisterDmabusmodeType Bus mode configuration
type RegisterDmabusmodeType uint32

func (r *RegisterDmabusmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmabusmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmabusmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmabusmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmabusmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmabusmodeFieldSwrstShift = 0
	RegisterDmabusmodeFieldSwrstMask  = 0x1
)

// GetSwrst When this bit is set the MAC DMA Controller resets the logic and all internal registers of the MAC. It is cleared automatically after the reset operation is complete in all of the ETH_MAC clock domains. Before reprogramming any register of the ETH_MAC you should read a zero (0) value in this bit.
func (r *RegisterDmabusmodeType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldSwrstMask) != 0
}

// SetSwrst When this bit is set the MAC DMA Controller resets the logic and all internal registers of the MAC. It is cleared automatically after the reset operation is complete in all of the ETH_MAC clock domains. Before reprogramming any register of the ETH_MAC you should read a zero (0) value in this bit.
func (r *RegisterDmabusmodeType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldSwrstMask)
	}
}

const (
	RegisterDmabusmodeFieldDmaarbschShift = 1
	RegisterDmabusmodeFieldDmaarbschMask  = 0x2
)

// GetDmaarbsch This bit specifies the arbitration scheme between the transmit and receive paths.1'b0: weighted round-robin with RX:TX or TX:RX priority specified in PR (bit[15:14]). 1'b1 Fixed priority (Rx priority to Tx).
func (r *RegisterDmabusmodeType) GetDmaarbsch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldDmaarbschMask) != 0
}

// SetDmaarbsch This bit specifies the arbitration scheme between the transmit and receive paths.1'b0: weighted round-robin with RX:TX or TX:RX priority specified in PR (bit[15:14]). 1'b1 Fixed priority (Rx priority to Tx).
func (r *RegisterDmabusmodeType) SetDmaarbsch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldDmaarbschMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldDmaarbschMask)
	}
}

const (
	RegisterDmabusmodeFieldDescskiplenShift = 2
	RegisterDmabusmodeFieldDescskiplenMask  = 0x7c
)

// GetDescskiplen This bit specifies the number of Word to skip between two unchained descriptors.The address skipping starts from the end of current descriptor to the start of next descriptor. When the DSL(DESC_SKIP_LEN) value is equal to zero the descriptor table is taken as contiguous by the DMA in Ring mode.
func (r *RegisterDmabusmodeType) GetDescskiplen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldDescskiplenMask) >> RegisterDmabusmodeFieldDescskiplenShift)
}

// SetDescskiplen This bit specifies the number of Word to skip between two unchained descriptors.The address skipping starts from the end of current descriptor to the start of next descriptor. When the DSL(DESC_SKIP_LEN) value is equal to zero the descriptor table is taken as contiguous by the DMA in Ring mode.
func (r *RegisterDmabusmodeType) SetDescskiplen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldDescskiplenMask)|(uint32(value)<<RegisterDmabusmodeFieldDescskiplenShift))
}

const (
	RegisterDmabusmodeFieldAltdescsizeShift = 7
	RegisterDmabusmodeFieldAltdescsizeMask  = 0x80
)

// GetAltdescsize When set the size of the alternate descriptor increases to 32 bytes.
func (r *RegisterDmabusmodeType) GetAltdescsize() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldAltdescsizeMask) != 0
}

// SetAltdescsize When set the size of the alternate descriptor increases to 32 bytes.
func (r *RegisterDmabusmodeType) SetAltdescsize(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldAltdescsizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldAltdescsizeMask)
	}
}

const (
	RegisterDmabusmodeFieldProgburstlenShift = 8
	RegisterDmabusmodeFieldProgburstlenMask  = 0x3f00
)

// GetProgburstlen These bits indicate the maximum number of beats to be transferred in one DMA transaction. If the number of beats to be transferred is more than 32 then perform the following steps: 1. Set the PBLx8 mode 2. Set the PBL(PROG_BURST_LEN).
func (r *RegisterDmabusmodeType) GetProgburstlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldProgburstlenMask) >> RegisterDmabusmodeFieldProgburstlenShift)
}

// SetProgburstlen These bits indicate the maximum number of beats to be transferred in one DMA transaction. If the number of beats to be transferred is more than 32 then perform the following steps: 1. Set the PBLx8 mode 2. Set the PBL(PROG_BURST_LEN).
func (r *RegisterDmabusmodeType) SetProgburstlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldProgburstlenMask)|(uint32(value)<<RegisterDmabusmodeFieldProgburstlenShift))
}

const (
	RegisterDmabusmodeFieldPriratioShift = 14
	RegisterDmabusmodeFieldPriratioMask  = 0xc000
)

// GetPriratio These bits control the priority ratio in the weighted round-robin arbitration between the Rx DMA and Tx DMA. These bits are valid only when Bit 1 (DA) is reset. The priority ratio Rx:Tx represented by each bit: 2'b00 -- 1: 1 2'b01 -- 2: 0 2'b10 -- 3: 1 2'b11 -- 4: 1
func (r *RegisterDmabusmodeType) GetPriratio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldPriratioMask) >> RegisterDmabusmodeFieldPriratioShift)
}

// SetPriratio These bits control the priority ratio in the weighted round-robin arbitration between the Rx DMA and Tx DMA. These bits are valid only when Bit 1 (DA) is reset. The priority ratio Rx:Tx represented by each bit: 2'b00 -- 1: 1 2'b01 -- 2: 0 2'b10 -- 3: 1 2'b11 -- 4: 1
func (r *RegisterDmabusmodeType) SetPriratio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldPriratioMask)|(uint32(value)<<RegisterDmabusmodeFieldPriratioShift))
}

const (
	RegisterDmabusmodeFieldFixedburstShift = 16
	RegisterDmabusmodeFieldFixedburstMask  = 0x10000
)

// GetFixedburst This bit controls whether the AHB master interface performs fixed burst transfers or not. When set the AHB interface uses only SINGLE INCR4 INCR8 or INCR16 during start of the normal burst transfers. When reset the AHB interface uses SINGLE and INCR burst transfer Operations.
func (r *RegisterDmabusmodeType) GetFixedburst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldFixedburstMask) != 0
}

// SetFixedburst This bit controls whether the AHB master interface performs fixed burst transfers or not. When set the AHB interface uses only SINGLE INCR4 INCR8 or INCR16 during start of the normal burst transfers. When reset the AHB interface uses SINGLE and INCR burst transfer Operations.
func (r *RegisterDmabusmodeType) SetFixedburst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldFixedburstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldFixedburstMask)
	}
}

const (
	RegisterDmabusmodeFieldRxdmapblShift = 17
	RegisterDmabusmodeFieldRxdmapblMask  = 0x7e0000
)

// GetRxdmapbl This field indicates the maximum number of beats to be transferred in one Rx DMA transaction. This is the maximum value that is used in a single block Read or Write.The Rx DMA always attempts to burst as specified in the RPBL(RX_DMA_PBL) bit each time it starts a burst transfer on the host bus. You can program RPBL with values of 1 2 4 8 16 and 32. Any other value results in undefined behavior. This field is valid and applicable only when USP(USE_SEP_PBL) is set high.
func (r *RegisterDmabusmodeType) GetRxdmapbl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldRxdmapblMask) >> RegisterDmabusmodeFieldRxdmapblShift)
}

// SetRxdmapbl This field indicates the maximum number of beats to be transferred in one Rx DMA transaction. This is the maximum value that is used in a single block Read or Write.The Rx DMA always attempts to burst as specified in the RPBL(RX_DMA_PBL) bit each time it starts a burst transfer on the host bus. You can program RPBL with values of 1 2 4 8 16 and 32. Any other value results in undefined behavior. This field is valid and applicable only when USP(USE_SEP_PBL) is set high.
func (r *RegisterDmabusmodeType) SetRxdmapbl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldRxdmapblMask)|(uint32(value)<<RegisterDmabusmodeFieldRxdmapblShift))
}

const (
	RegisterDmabusmodeFieldUseseppblShift = 23
	RegisterDmabusmodeFieldUseseppblMask  = 0x800000
)

// GetUseseppbl When set high this bit configures the Rx DMA to use the value configured in Bits[22:17] as PBL. The PBL value in Bits[13:8] is applicable only to the Tx DMA operations. When reset to low the PBL value in Bits[13:8] is applicable for both DMA engines.
func (r *RegisterDmabusmodeType) GetUseseppbl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldUseseppblMask) != 0
}

// SetUseseppbl When set high this bit configures the Rx DMA to use the value configured in Bits[22:17] as PBL. The PBL value in Bits[13:8] is applicable only to the Tx DMA operations. When reset to low the PBL value in Bits[13:8] is applicable for both DMA engines.
func (r *RegisterDmabusmodeType) SetUseseppbl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldUseseppblMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldUseseppblMask)
	}
}

const (
	RegisterDmabusmodeFieldPblx8modeShift = 24
	RegisterDmabusmodeFieldPblx8modeMask  = 0x1000000
)

// GetPblx8mode When set high this bit multiplies the programmed PBL value (Bits[22:17] and Bits[13:8]) eight times. Therefore the DMA transfers the data in 8 16 32 64 128 and 256 beats depending on the PBL value.
func (r *RegisterDmabusmodeType) GetPblx8mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldPblx8modeMask) != 0
}

// SetPblx8mode When set high this bit multiplies the programmed PBL value (Bits[22:17] and Bits[13:8]) eight times. Therefore the DMA transfers the data in 8 16 32 64 128 and 256 beats depending on the PBL value.
func (r *RegisterDmabusmodeType) SetPblx8mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldPblx8modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldPblx8modeMask)
	}
}

const (
	RegisterDmabusmodeFieldDmaaddralibeaShift = 25
	RegisterDmabusmodeFieldDmaaddralibeaMask  = 0x2000000
)

// GetDmaaddralibea When this bit is set high and the FIXED_BURST bit is 1 the AHB interface generates all bursts aligned to the start address LS bits. If the FIXED_BURST bit is 0 the first burst (accessing the start address of data buffer) is not aligned but subsequent bursts are aligned to the address.
func (r *RegisterDmabusmodeType) GetDmaaddralibea() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldDmaaddralibeaMask) != 0
}

// SetDmaaddralibea When this bit is set high and the FIXED_BURST bit is 1 the AHB interface generates all bursts aligned to the start address LS bits. If the FIXED_BURST bit is 0 the first burst (accessing the start address of data buffer) is not aligned but subsequent bursts are aligned to the address.
func (r *RegisterDmabusmodeType) SetDmaaddralibea(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldDmaaddralibeaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldDmaaddralibeaMask)
	}
}

const (
	RegisterDmabusmodeFieldDmamixedburstShift = 26
	RegisterDmabusmodeFieldDmamixedburstMask  = 0x4000000
)

// GetDmamixedburst When this bit is set high and the FIXED_BURST bit is low the AHB master interface starts all bursts of a length more than 16 with INCR (undefined burst) whereas it reverts to fixed burst transfers (INCRx and SINGLE) for burst length of 16 and less.
func (r *RegisterDmabusmodeType) GetDmamixedburst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmabusmodeFieldDmamixedburstMask) != 0
}

// SetDmamixedburst When this bit is set high and the FIXED_BURST bit is low the AHB master interface starts all bursts of a length more than 16 with INCR (undefined burst) whereas it reverts to fixed burst transfers (INCRx and SINGLE) for burst length of 16 and less.
func (r *RegisterDmabusmodeType) SetDmamixedburst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmabusmodeFieldDmamixedburstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmabusmodeFieldDmamixedburstMask)
	}
}

// RegisterDmatxpolldemandType When these bits are written with any value the DMA reads the current descriptor to which the Register (Current Host Transmit Descriptor Register) is pointing. If that descriptor is not available (owned by the Host) the transmission returns to the suspend state and Bit[2] (TU) of Status Register is asserted. If the descriptor is available the transmission resumes.
type RegisterDmatxpolldemandType uint32

func (r *RegisterDmatxpolldemandType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxpolldemandType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxpolldemandType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxpolldemandType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxpolldemandType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmarxpolldemandType When these bits are written with any value the DMA reads the current descriptor to which the Current Host Receive Descriptor Register is pointing. If that descriptor is not available (owned by the Host) the reception returns to the Suspended state and Bit[7] (RU) of Status Register is asserted. If the descriptor is available the Rx DMA returns to the active state.
type RegisterDmarxpolldemandType uint32

func (r *RegisterDmarxpolldemandType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxpolldemandType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxpolldemandType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxpolldemandType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxpolldemandType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmarxbaseaddrType This field contains the base address of the first descriptor in the Receive Descriptor list. The LSB Bits[1:0] are ignored and internally taken as all-zero by the DMA. Therefore these LSB bits are read-only.
type RegisterDmarxbaseaddrType uint32

func (r *RegisterDmarxbaseaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxbaseaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxbaseaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxbaseaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxbaseaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmatxbaseaddrType This field contains the base address of the first descriptor in the Transmit Descriptor list. The LSB Bits[1:0] are ignored and are internally taken as all-zero by the DMA.Therefore these LSB bits are read-only.
type RegisterDmatxbaseaddrType uint32

func (r *RegisterDmatxbaseaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxbaseaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxbaseaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxbaseaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxbaseaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmastatusType State of interrupts, errors and other events
type RegisterDmastatusType uint32

func (r *RegisterDmastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmastatusFieldTransintShift = 0
	RegisterDmastatusFieldTransintMask  = 0x1
)

// GetTransint This bit indicates that the frame transmission is complete. When transmission is complete Bit[31] (OWN) of TDES0 is reset and the specific frame status information is updated in the Descriptor.
func (r *RegisterDmastatusType) GetTransint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransintMask) != 0
}

// SetTransint This bit indicates that the frame transmission is complete. When transmission is complete Bit[31] (OWN) of TDES0 is reset and the specific frame status information is updated in the Descriptor.
func (r *RegisterDmastatusType) SetTransint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTransintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransintMask)
	}
}

const (
	RegisterDmastatusFieldTransprocstopShift = 1
	RegisterDmastatusFieldTransprocstopMask  = 0x2
)

// GetTransprocstop This bit is set when the transmission is stopped.
func (r *RegisterDmastatusType) GetTransprocstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransprocstopMask) != 0
}

// SetTransprocstop This bit is set when the transmission is stopped.
func (r *RegisterDmastatusType) SetTransprocstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTransprocstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransprocstopMask)
	}
}

const (
	RegisterDmastatusFieldTransbufunavailShift = 2
	RegisterDmastatusFieldTransbufunavailMask  = 0x4
)

// GetTransbufunavail This bit indicates that the host owns the Next Descriptor in the Transmit List and the DMA cannot acquire it. Transmission is suspended. Bits[22:20] explain the Transmit Process state transitions. To resume processing Transmit descriptors the host should change the ownership of the descriptor by setting TDES0[31] and then issue a Transmit Poll Demand Command.
func (r *RegisterDmastatusType) GetTransbufunavail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransbufunavailMask) != 0
}

// SetTransbufunavail This bit indicates that the host owns the Next Descriptor in the Transmit List and the DMA cannot acquire it. Transmission is suspended. Bits[22:20] explain the Transmit Process state transitions. To resume processing Transmit descriptors the host should change the ownership of the descriptor by setting TDES0[31] and then issue a Transmit Poll Demand Command.
func (r *RegisterDmastatusType) SetTransbufunavail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTransbufunavailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransbufunavailMask)
	}
}

const (
	RegisterDmastatusFieldTransjabbertoShift = 3
	RegisterDmastatusFieldTransjabbertoMask  = 0x8
)

// GetTransjabberto This bit indicates that the Transmit Jabber Timer expired which happens when the frame size exceeds 2 048 (10 240 bytes when the Jumbo frame is enabled). When the Jabber Timeout occurs the transmission process is aborted and placed in the Stopped state. This causes the Transmit Jabber Timeout TDES0[14] flag to assert.
func (r *RegisterDmastatusType) GetTransjabberto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransjabbertoMask) != 0
}

// SetTransjabberto This bit indicates that the Transmit Jabber Timer expired which happens when the frame size exceeds 2 048 (10 240 bytes when the Jumbo frame is enabled). When the Jabber Timeout occurs the transmission process is aborted and placed in the Stopped state. This causes the Transmit Jabber Timeout TDES0[14] flag to assert.
func (r *RegisterDmastatusType) SetTransjabberto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTransjabbertoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransjabbertoMask)
	}
}

const (
	RegisterDmastatusFieldRecvovflowShift = 4
	RegisterDmastatusFieldRecvovflowMask  = 0x10
)

// GetRecvovflow This bit indicates that the Receive Buffer had an Overflow during frame reception. If the partial frame is transferred to the application the overflow status is set in RDES0[11].
func (r *RegisterDmastatusType) GetRecvovflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvovflowMask) != 0
}

// SetRecvovflow This bit indicates that the Receive Buffer had an Overflow during frame reception. If the partial frame is transferred to the application the overflow status is set in RDES0[11].
func (r *RegisterDmastatusType) SetRecvovflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldRecvovflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvovflowMask)
	}
}

const (
	RegisterDmastatusFieldTransundflowShift = 5
	RegisterDmastatusFieldTransundflowMask  = 0x20
)

// GetTransundflow This bit indicates that the Transmit Buffer had an Underflow during frame transmission. Transmission is suspended and an Underflow Error TDES0[1] is set.
func (r *RegisterDmastatusType) GetTransundflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransundflowMask) != 0
}

// SetTransundflow This bit indicates that the Transmit Buffer had an Underflow during frame transmission. Transmission is suspended and an Underflow Error TDES0[1] is set.
func (r *RegisterDmastatusType) SetTransundflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTransundflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransundflowMask)
	}
}

const (
	RegisterDmastatusFieldRecvintShift = 6
	RegisterDmastatusFieldRecvintMask  = 0x40
)

// GetRecvint This bit indicates that the frame reception is complete. When reception is complete the Bit[31] of RDES1 (Disable Interrupt on Completion) is reset in the last Descriptor and the specific frame status information is updated in the descriptor. The reception remains in the Running state.
func (r *RegisterDmastatusType) GetRecvint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvintMask) != 0
}

// SetRecvint This bit indicates that the frame reception is complete. When reception is complete the Bit[31] of RDES1 (Disable Interrupt on Completion) is reset in the last Descriptor and the specific frame status information is updated in the descriptor. The reception remains in the Running state.
func (r *RegisterDmastatusType) SetRecvint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldRecvintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvintMask)
	}
}

const (
	RegisterDmastatusFieldRecvbufunavailShift = 7
	RegisterDmastatusFieldRecvbufunavailMask  = 0x80
)

// GetRecvbufunavail This bit indicates that the host owns the Next Descriptor in the Receive List and the DMA cannot acquire it. The Receive Process is suspended. To resume processing Receive descriptors the host should change the ownership of the descriptor and issue a Receive Poll Demand command. If no Receive Poll Demand is issued the Receive Process resumes when the next recognized incoming frame is received. This bit is set only when the previous Receive Descriptor is owned by the DMA.
func (r *RegisterDmastatusType) GetRecvbufunavail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvbufunavailMask) != 0
}

// SetRecvbufunavail This bit indicates that the host owns the Next Descriptor in the Receive List and the DMA cannot acquire it. The Receive Process is suspended. To resume processing Receive descriptors the host should change the ownership of the descriptor and issue a Receive Poll Demand command. If no Receive Poll Demand is issued the Receive Process resumes when the next recognized incoming frame is received. This bit is set only when the previous Receive Descriptor is owned by the DMA.
func (r *RegisterDmastatusType) SetRecvbufunavail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldRecvbufunavailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvbufunavailMask)
	}
}

const (
	RegisterDmastatusFieldRecvprocstopShift = 8
	RegisterDmastatusFieldRecvprocstopMask  = 0x100
)

// GetRecvprocstop This bit is asserted when the Receive Process enters the Stopped state.
func (r *RegisterDmastatusType) GetRecvprocstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvprocstopMask) != 0
}

// SetRecvprocstop This bit is asserted when the Receive Process enters the Stopped state.
func (r *RegisterDmastatusType) SetRecvprocstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldRecvprocstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvprocstopMask)
	}
}

const (
	RegisterDmastatusFieldRecvwdttoShift = 9
	RegisterDmastatusFieldRecvwdttoMask  = 0x200
)

// GetRecvwdtto When set this bit indicates that the Receive Watchdog Timer expired while receiving the current frame and the current frame is truncated after the watchdog timeout.
func (r *RegisterDmastatusType) GetRecvwdtto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvwdttoMask) != 0
}

// SetRecvwdtto When set this bit indicates that the Receive Watchdog Timer expired while receiving the current frame and the current frame is truncated after the watchdog timeout.
func (r *RegisterDmastatusType) SetRecvwdtto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldRecvwdttoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvwdttoMask)
	}
}

const (
	RegisterDmastatusFieldEarlytransintShift = 10
	RegisterDmastatusFieldEarlytransintMask  = 0x400
)

// GetEarlytransint This bit indicates that the frame to be transmitted is fully transferred to the MTL Transmit FIFO.
func (r *RegisterDmastatusType) GetEarlytransint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldEarlytransintMask) != 0
}

// SetEarlytransint This bit indicates that the frame to be transmitted is fully transferred to the MTL Transmit FIFO.
func (r *RegisterDmastatusType) SetEarlytransint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldEarlytransintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldEarlytransintMask)
	}
}

const (
	RegisterDmastatusFieldFatalbuserrintShift = 13
	RegisterDmastatusFieldFatalbuserrintMask  = 0x2000
)

// GetFatalbuserrint This bit indicates that a bus error occurred as described in Bits [25:23]. When this bit is set the corresponding DMA engine disables all of its bus accesses.
func (r *RegisterDmastatusType) GetFatalbuserrint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldFatalbuserrintMask) != 0
}

// SetFatalbuserrint This bit indicates that a bus error occurred as described in Bits [25:23]. When this bit is set the corresponding DMA engine disables all of its bus accesses.
func (r *RegisterDmastatusType) SetFatalbuserrint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldFatalbuserrintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldFatalbuserrintMask)
	}
}

const (
	RegisterDmastatusFieldEarlyrecvintShift = 14
	RegisterDmastatusFieldEarlyrecvintMask  = 0x4000
)

// GetEarlyrecvint This bit indicates that the DMA filled the first data buffer of the packet. This bit is cleared when the software writes 1 to this bit or when Bit[6] (RI) of this register is set (whichever occurs earlier).
func (r *RegisterDmastatusType) GetEarlyrecvint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldEarlyrecvintMask) != 0
}

// SetEarlyrecvint This bit indicates that the DMA filled the first data buffer of the packet. This bit is cleared when the software writes 1 to this bit or when Bit[6] (RI) of this register is set (whichever occurs earlier).
func (r *RegisterDmastatusType) SetEarlyrecvint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldEarlyrecvintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldEarlyrecvintMask)
	}
}

const (
	RegisterDmastatusFieldAbnintsummShift = 15
	RegisterDmastatusFieldAbnintsummMask  = 0x8000
)

// GetAbnintsumm Abnormal Interrupt Summary bit value is the logical OR of the following when the corresponding interrupt bits are enabled in Interrupt Enable Register: Bit[1]: Transmit Process Stopped. Bit[3]: Transmit Jabber Timeout. Bit[4]: Receive FIFO Overflow. Bit[5]: Transmit Underflow. Bit[7]: Receive Buffer Unavailable. Bit[8]: Receive Process Stopped. Bit[9]: Receive Watchdog Timeout. Bit[10]: Early Transmit Interrupt. Bit[13]: Fatal Bus Error. Only unmasked bits affect the Abnormal Interrupt Summary bit. This is a sticky bit and must be cleared (by writing 1 to this bit) each time a corresponding bit which causes AIS to be set is cleared.
func (r *RegisterDmastatusType) GetAbnintsumm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldAbnintsummMask) != 0
}

// SetAbnintsumm Abnormal Interrupt Summary bit value is the logical OR of the following when the corresponding interrupt bits are enabled in Interrupt Enable Register: Bit[1]: Transmit Process Stopped. Bit[3]: Transmit Jabber Timeout. Bit[4]: Receive FIFO Overflow. Bit[5]: Transmit Underflow. Bit[7]: Receive Buffer Unavailable. Bit[8]: Receive Process Stopped. Bit[9]: Receive Watchdog Timeout. Bit[10]: Early Transmit Interrupt. Bit[13]: Fatal Bus Error. Only unmasked bits affect the Abnormal Interrupt Summary bit. This is a sticky bit and must be cleared (by writing 1 to this bit) each time a corresponding bit which causes AIS to be set is cleared.
func (r *RegisterDmastatusType) SetAbnintsumm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldAbnintsummMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldAbnintsummMask)
	}
}

const (
	RegisterDmastatusFieldNormintsummShift = 16
	RegisterDmastatusFieldNormintsummMask  = 0x10000
)

// GetNormintsumm Normal Interrupt Summary bit value is the logical OR of the following bits when the corresponding interrupt bits are enabled in Interrupt Enable Register: Bit[0]: Transmit Interrupt. Bit[2]: Transmit Buffer Unavailable. Bit[6]: Receive Interrupt. Bit[14]: Early Receive Interrupt. Only unmasked bits affect the Normal Interrupt Summary bit.This is a sticky bit and must be cleared (by writing 1 to this bit) each time a corresponding bit which causes NIS to be set is cleared.
func (r *RegisterDmastatusType) GetNormintsumm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldNormintsummMask) != 0
}

// SetNormintsumm Normal Interrupt Summary bit value is the logical OR of the following bits when the corresponding interrupt bits are enabled in Interrupt Enable Register: Bit[0]: Transmit Interrupt. Bit[2]: Transmit Buffer Unavailable. Bit[6]: Receive Interrupt. Bit[14]: Early Receive Interrupt. Only unmasked bits affect the Normal Interrupt Summary bit.This is a sticky bit and must be cleared (by writing 1 to this bit) each time a corresponding bit which causes NIS to be set is cleared.
func (r *RegisterDmastatusType) SetNormintsumm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldNormintsummMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldNormintsummMask)
	}
}

const (
	RegisterDmastatusFieldRecvprocstateShift = 17
	RegisterDmastatusFieldRecvprocstateMask  = 0xe0000
)

// GetRecvprocstate This field indicates the Receive DMA FSM state. This field does not generate an interrupt. 3'b000: Stopped. Reset or Stop Receive Command issued. 3'b001: Running. Fetching Receive Transfer Descriptor. 3'b010: Reserved for future use. 3'b011: Running. Waiting for RX packets. 3'b100: Suspended. Receive Descriptor Unavailable. 3'b101: Running. Closing Receive Descriptor. 3'b110: TIME_STAMP write state. 3'b111: Running. Transferring the TX packets data from receive buffer to host memory.
func (r *RegisterDmastatusType) GetRecvprocstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldRecvprocstateMask) >> RegisterDmastatusFieldRecvprocstateShift)
}

// SetRecvprocstate This field indicates the Receive DMA FSM state. This field does not generate an interrupt. 3'b000: Stopped. Reset or Stop Receive Command issued. 3'b001: Running. Fetching Receive Transfer Descriptor. 3'b010: Reserved for future use. 3'b011: Running. Waiting for RX packets. 3'b100: Suspended. Receive Descriptor Unavailable. 3'b101: Running. Closing Receive Descriptor. 3'b110: TIME_STAMP write state. 3'b111: Running. Transferring the TX packets data from receive buffer to host memory.
func (r *RegisterDmastatusType) SetRecvprocstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldRecvprocstateMask)|(uint32(value)<<RegisterDmastatusFieldRecvprocstateShift))
}

const (
	RegisterDmastatusFieldTransprocstateShift = 20
	RegisterDmastatusFieldTransprocstateMask  = 0x700000
)

// GetTransprocstate This field indicates the Transmit DMA FSM state. This field does not generate an interrupt. 3'b000: Stopped. Reset or Stop Transmit Command issued. 3'b001: Running. Fetching Transmit Transfer Descriptor. 3'b010: Reserved for future use. 3'b011: Running. Waiting for TX packets. 3'b100: Suspended. Receive Descriptor Unavailable. 3'b101: Running. Closing Transmit Descriptor. 3'b110: TIME_STAMP write state. 3'b111: Running. Transferring the TX packets data from transmit buffer to host memory.
func (r *RegisterDmastatusType) GetTransprocstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTransprocstateMask) >> RegisterDmastatusFieldTransprocstateShift)
}

// SetTransprocstate This field indicates the Transmit DMA FSM state. This field does not generate an interrupt. 3'b000: Stopped. Reset or Stop Transmit Command issued. 3'b001: Running. Fetching Transmit Transfer Descriptor. 3'b010: Reserved for future use. 3'b011: Running. Waiting for TX packets. 3'b100: Suspended. Receive Descriptor Unavailable. 3'b101: Running. Closing Transmit Descriptor. 3'b110: TIME_STAMP write state. 3'b111: Running. Transferring the TX packets data from transmit buffer to host memory.
func (r *RegisterDmastatusType) SetTransprocstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTransprocstateMask)|(uint32(value)<<RegisterDmastatusFieldTransprocstateShift))
}

const (
	RegisterDmastatusFieldErrorbitsShift = 23
	RegisterDmastatusFieldErrorbitsMask  = 0x3800000
)

// GetErrorbits This field indicates the type of error that caused a Bus Error for example error response on the AHB interface. This field is valid only when Bit[13] (FBI) is set. This field does not generate an interrupt. 3'b000: Error during Rx DMA Write Data Transfer. 3'b011: Error during Tx DMA Read Data Transfer. 3'b100: Error during Rx DMA Descriptor Write Access. 3'b101: Error during Tx DMA Descriptor Write Access. 3'b110: Error during Rx DMA Descriptor Read Access. 3'b111: Error during Tx DMA Descriptor Read Access.
func (r *RegisterDmastatusType) GetErrorbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldErrorbitsMask) >> RegisterDmastatusFieldErrorbitsShift)
}

// SetErrorbits This field indicates the type of error that caused a Bus Error for example error response on the AHB interface. This field is valid only when Bit[13] (FBI) is set. This field does not generate an interrupt. 3'b000: Error during Rx DMA Write Data Transfer. 3'b011: Error during Tx DMA Read Data Transfer. 3'b100: Error during Rx DMA Descriptor Write Access. 3'b101: Error during Tx DMA Descriptor Write Access. 3'b110: Error during Rx DMA Descriptor Read Access. 3'b111: Error during Tx DMA Descriptor Read Access.
func (r *RegisterDmastatusType) SetErrorbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldErrorbitsMask)|(uint32(value)<<RegisterDmastatusFieldErrorbitsShift))
}

const (
	RegisterDmastatusFieldPmtintShift = 28
	RegisterDmastatusFieldPmtintMask  = 0x10000000
)

// GetPmtint This bit indicates an interrupt event in the PMT module of the ETH_MAC. The software must read the PMT Control and Status Register in the MAC to get the exact cause of interrupt and clear its source to reset this bit to 1'b0.
func (r *RegisterDmastatusType) GetPmtint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldPmtintMask) != 0
}

// SetPmtint This bit indicates an interrupt event in the PMT module of the ETH_MAC. The software must read the PMT Control and Status Register in the MAC to get the exact cause of interrupt and clear its source to reset this bit to 1'b0.
func (r *RegisterDmastatusType) SetPmtint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldPmtintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldPmtintMask)
	}
}

const (
	RegisterDmastatusFieldTstriintShift = 29
	RegisterDmastatusFieldTstriintMask  = 0x20000000
)

// GetTstriint This bit indicates an interrupt event in the Timestamp Generator block of the ETH_MAC.The software must read the corresponding registers in the ETH_MAC to get the exact cause of the interrupt and clear its source to reset this bit to 1'b0.
func (r *RegisterDmastatusType) GetTstriint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldTstriintMask) != 0
}

// SetTstriint This bit indicates an interrupt event in the Timestamp Generator block of the ETH_MAC.The software must read the corresponding registers in the ETH_MAC to get the exact cause of the interrupt and clear its source to reset this bit to 1'b0.
func (r *RegisterDmastatusType) SetTstriint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastatusFieldTstriintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastatusFieldTstriintMask)
	}
}

// RegisterDmaoperationmodeType Receive and Transmit operating modes and command
type RegisterDmaoperationmodeType uint32

func (r *RegisterDmaoperationmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoperationmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoperationmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoperationmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoperationmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoperationmodeFieldStartstoprxShift = 1
	RegisterDmaoperationmodeFieldStartstoprxMask  = 0x2
)

// GetStartstoprx When this bit is set the Receive process is placed in the Running state. The DMA attempts to acquire the descriptor from the Receive list and processes the incoming frames.When this bit is cleared the Rx DMA operation is stopped after the transfer of the current frame.
func (r *RegisterDmaoperationmodeType) GetStartstoprx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldStartstoprxMask) != 0
}

// SetStartstoprx When this bit is set the Receive process is placed in the Running state. The DMA attempts to acquire the descriptor from the Receive list and processes the incoming frames.When this bit is cleared the Rx DMA operation is stopped after the transfer of the current frame.
func (r *RegisterDmaoperationmodeType) SetStartstoprx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldStartstoprxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldStartstoprxMask)
	}
}

const (
	RegisterDmaoperationmodeFieldOptsecondframeShift = 2
	RegisterDmaoperationmodeFieldOptsecondframeMask  = 0x4
)

// GetOptsecondframe When this bit is set it instructs the DMA to process the second frame of the Transmit data even before the status for the first frame is obtained.
func (r *RegisterDmaoperationmodeType) GetOptsecondframe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldOptsecondframeMask) != 0
}

// SetOptsecondframe When this bit is set it instructs the DMA to process the second frame of the Transmit data even before the status for the first frame is obtained.
func (r *RegisterDmaoperationmodeType) SetOptsecondframe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldOptsecondframeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldOptsecondframeMask)
	}
}

const (
	RegisterDmaoperationmodeFieldRxthreshctrlShift = 3
	RegisterDmaoperationmodeFieldRxthreshctrlMask  = 0x18
)

// GetRxthreshctrl These two bits control the threshold level of the MTL Receive FIFO. Transfer (request) to DMA starts when the frame size within the MTL Receive FIFO is larger than the threshold. 2'b00: 64， 2'b01: 32， 2'b10: 96， 2'b11: 128 .
func (r *RegisterDmaoperationmodeType) GetRxthreshctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldRxthreshctrlMask) >> RegisterDmaoperationmodeFieldRxthreshctrlShift)
}

// SetRxthreshctrl These two bits control the threshold level of the MTL Receive FIFO. Transfer (request) to DMA starts when the frame size within the MTL Receive FIFO is larger than the threshold. 2'b00: 64， 2'b01: 32， 2'b10: 96， 2'b11: 128 .
func (r *RegisterDmaoperationmodeType) SetRxthreshctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldRxthreshctrlMask)|(uint32(value)<<RegisterDmaoperationmodeFieldRxthreshctrlShift))
}

const (
	RegisterDmaoperationmodeFieldDropgfrmShift = 5
	RegisterDmaoperationmodeFieldDropgfrmMask  = 0x20
)

// GetDropgfrm When set the MAC drops the received giant frames in the Rx FIFO that is frames that are larger than the computed giant frame limit.
func (r *RegisterDmaoperationmodeType) GetDropgfrm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldDropgfrmMask) != 0
}

// SetDropgfrm When set the MAC drops the received giant frames in the Rx FIFO that is frames that are larger than the computed giant frame limit.
func (r *RegisterDmaoperationmodeType) SetDropgfrm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldDropgfrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldDropgfrmMask)
	}
}

const (
	RegisterDmaoperationmodeFieldFwdundergfShift = 6
	RegisterDmaoperationmodeFieldFwdundergfMask  = 0x40
)

// GetFwdundergf When set the Rx FIFO forwards Undersized frames (that is frames with no Error and length less than 64 bytes) including pad-bytes and CRC.
func (r *RegisterDmaoperationmodeType) GetFwdundergf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldFwdundergfMask) != 0
}

// SetFwdundergf When set the Rx FIFO forwards Undersized frames (that is frames with no Error and length less than 64 bytes) including pad-bytes and CRC.
func (r *RegisterDmaoperationmodeType) SetFwdundergf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldFwdundergfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldFwdundergfMask)
	}
}

const (
	RegisterDmaoperationmodeFieldFwderrframeShift = 7
	RegisterDmaoperationmodeFieldFwderrframeMask  = 0x80
)

// GetFwderrframe When this bit is reset the Rx FIFO drops frames with error status (CRC error collision error giant frame watchdog timeout or overflow).
func (r *RegisterDmaoperationmodeType) GetFwderrframe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldFwderrframeMask) != 0
}

// SetFwderrframe When this bit is reset the Rx FIFO drops frames with error status (CRC error collision error giant frame watchdog timeout or overflow).
func (r *RegisterDmaoperationmodeType) SetFwderrframe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldFwderrframeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldFwderrframeMask)
	}
}

const (
	RegisterDmaoperationmodeFieldStartstoptransmissioncommandShift = 13
	RegisterDmaoperationmodeFieldStartstoptransmissioncommandMask  = 0x2000
)

// GetStartstoptransmissioncommand When this bit is set transmission is placed in the Running state and the DMA checks the Transmit List at the current position for a frame to be transmitted.When this bit is reset the transmission process is placed in the Stopped state after completing the transmission of the current frame.
func (r *RegisterDmaoperationmodeType) GetStartstoptransmissioncommand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldStartstoptransmissioncommandMask) != 0
}

// SetStartstoptransmissioncommand When this bit is set transmission is placed in the Running state and the DMA checks the Transmit List at the current position for a frame to be transmitted.When this bit is reset the transmission process is placed in the Stopped state after completing the transmission of the current frame.
func (r *RegisterDmaoperationmodeType) SetStartstoptransmissioncommand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldStartstoptransmissioncommandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldStartstoptransmissioncommandMask)
	}
}

const (
	RegisterDmaoperationmodeFieldTxthreshctrlShift = 14
	RegisterDmaoperationmodeFieldTxthreshctrlMask  = 0x1c000
)

// GetTxthreshctrl These bits control the threshold level of the MTL Transmit FIFO. Transmission starts when the frame size within the MTL Transmit FIFO is larger than the threshold. In addition full frames with a length less than the threshold are also transmitted. These bits are used only when Tx_Str_fwd is reset. 3'b000: 64 3'b001: 128 3'b010: 192 3'b011: 256 3'b100: 40 3'b101: 32 3'b110: 24 3'b111: 16 .
func (r *RegisterDmaoperationmodeType) GetTxthreshctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldTxthreshctrlMask) >> RegisterDmaoperationmodeFieldTxthreshctrlShift)
}

// SetTxthreshctrl These bits control the threshold level of the MTL Transmit FIFO. Transmission starts when the frame size within the MTL Transmit FIFO is larger than the threshold. In addition full frames with a length less than the threshold are also transmitted. These bits are used only when Tx_Str_fwd is reset. 3'b000: 64 3'b001: 128 3'b010: 192 3'b011: 256 3'b100: 40 3'b101: 32 3'b110: 24 3'b111: 16 .
func (r *RegisterDmaoperationmodeType) SetTxthreshctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldTxthreshctrlMask)|(uint32(value)<<RegisterDmaoperationmodeFieldTxthreshctrlShift))
}

const (
	RegisterDmaoperationmodeFieldFlushtxfifoShift = 20
	RegisterDmaoperationmodeFieldFlushtxfifoMask  = 0x100000
)

// GetFlushtxfifo When this bit is set the transmit FIFO controller logic is reset to its default values and thus all data in the Tx FIFO is lost or flushed. This bit is cleared internally when the flushing operation is complete.
func (r *RegisterDmaoperationmodeType) GetFlushtxfifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldFlushtxfifoMask) != 0
}

// SetFlushtxfifo When this bit is set the transmit FIFO controller logic is reset to its default values and thus all data in the Tx FIFO is lost or flushed. This bit is cleared internally when the flushing operation is complete.
func (r *RegisterDmaoperationmodeType) SetFlushtxfifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldFlushtxfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldFlushtxfifoMask)
	}
}

const (
	RegisterDmaoperationmodeFieldTxstrfwdShift = 21
	RegisterDmaoperationmodeFieldTxstrfwdMask  = 0x200000
)

// GetTxstrfwd When this bit is set transmission starts when a full frame resides in the MTL Transmit FIFO. When this bit is set the Tx_Thresh_Ctrl values specified in Tx_Thresh_Ctrl are ignored.
func (r *RegisterDmaoperationmodeType) GetTxstrfwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldTxstrfwdMask) != 0
}

// SetTxstrfwd When this bit is set transmission starts when a full frame resides in the MTL Transmit FIFO. When this bit is set the Tx_Thresh_Ctrl values specified in Tx_Thresh_Ctrl are ignored.
func (r *RegisterDmaoperationmodeType) SetTxstrfwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldTxstrfwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldTxstrfwdMask)
	}
}

const (
	RegisterDmaoperationmodeFieldDisflushrecvframesShift = 24
	RegisterDmaoperationmodeFieldDisflushrecvframesMask  = 0x1000000
)

// GetDisflushrecvframes When this bit is set the Rx DMA does not flush any frames because of the unavailability of receive descriptors or buffers.
func (r *RegisterDmaoperationmodeType) GetDisflushrecvframes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldDisflushrecvframesMask) != 0
}

// SetDisflushrecvframes When this bit is set the Rx DMA does not flush any frames because of the unavailability of receive descriptors or buffers.
func (r *RegisterDmaoperationmodeType) SetDisflushrecvframes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldDisflushrecvframesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldDisflushrecvframesMask)
	}
}

const (
	RegisterDmaoperationmodeFieldRxstoreforwardShift = 25
	RegisterDmaoperationmodeFieldRxstoreforwardMask  = 0x2000000
)

// GetRxstoreforward When this bit is set the MTL reads a frame from the Rx FIFO only after the complete frame has been written to it.
func (r *RegisterDmaoperationmodeType) GetRxstoreforward() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldRxstoreforwardMask) != 0
}

// SetRxstoreforward When this bit is set the MTL reads a frame from the Rx FIFO only after the complete frame has been written to it.
func (r *RegisterDmaoperationmodeType) SetRxstoreforward(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldRxstoreforwardMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldRxstoreforwardMask)
	}
}

const (
	RegisterDmaoperationmodeFieldDisdroptcpiperrframShift = 26
	RegisterDmaoperationmodeFieldDisdroptcpiperrframMask  = 0x4000000
)

// GetDisdroptcpiperrfram When this bit is set the MAC does not drop the frames which only have errors detected by the Receive Checksum engine.When this bit is reset all error frames are dropped if the Fwd_Err_Frame bit is reset.
func (r *RegisterDmaoperationmodeType) GetDisdroptcpiperrfram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoperationmodeFieldDisdroptcpiperrframMask) != 0
}

// SetDisdroptcpiperrfram When this bit is set the MAC does not drop the frames which only have errors detected by the Receive Checksum engine.When this bit is reset all error frames are dropped if the Fwd_Err_Frame bit is reset.
func (r *RegisterDmaoperationmodeType) SetDisdroptcpiperrfram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoperationmodeFieldDisdroptcpiperrframMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoperationmodeFieldDisdroptcpiperrframMask)
	}
}

type RegisterDmainenType uint32

func (r *RegisterDmainenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainenFieldDmaintieShift = 0
	RegisterDmainenFieldDmaintieMask  = 0x1
)

// GetDmaintie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Transmit Interrupt is enabled. When this bit is reset the Transmit Interrupt is disabled.
func (r *RegisterDmainenType) GetDmaintie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmaintieMask) != 0
}

// SetDmaintie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Transmit Interrupt is enabled. When this bit is reset the Transmit Interrupt is disabled.
func (r *RegisterDmainenType) SetDmaintie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmaintieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmaintieMask)
	}
}

const (
	RegisterDmainenFieldDmaintseShift = 1
	RegisterDmainenFieldDmaintseMask  = 0x2
)

// GetDmaintse When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmission Stopped Interrupt is enabled. When this bit is reset the Transmission Stopped Interrupt is disabled.
func (r *RegisterDmainenType) GetDmaintse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmaintseMask) != 0
}

// SetDmaintse When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmission Stopped Interrupt is enabled. When this bit is reset the Transmission Stopped Interrupt is disabled.
func (r *RegisterDmainenType) SetDmaintse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmaintseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmaintseMask)
	}
}

const (
	RegisterDmainenFieldDmaintbueShift = 2
	RegisterDmainenFieldDmaintbueMask  = 0x4
)

// GetDmaintbue When this bit is set with Normal Interrupt Summary Enable (Bit 16) the Transmit Buffer Unavailable Interrupt is enabled. When this bit is reset the Transmit Buffer Unavailable Interrupt is Disabled.
func (r *RegisterDmainenType) GetDmaintbue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmaintbueMask) != 0
}

// SetDmaintbue When this bit is set with Normal Interrupt Summary Enable (Bit 16) the Transmit Buffer Unavailable Interrupt is enabled. When this bit is reset the Transmit Buffer Unavailable Interrupt is Disabled.
func (r *RegisterDmainenType) SetDmaintbue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmaintbueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmaintbueMask)
	}
}

const (
	RegisterDmainenFieldDmaintjteShift = 3
	RegisterDmainenFieldDmaintjteMask  = 0x8
)

// GetDmaintjte When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmit Jabber Timeout Interrupt is enabled. When this bit is reset the Transmit Jabber Timeout Interrupt is disabled.
func (r *RegisterDmainenType) GetDmaintjte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmaintjteMask) != 0
}

// SetDmaintjte When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmit Jabber Timeout Interrupt is enabled. When this bit is reset the Transmit Jabber Timeout Interrupt is disabled.
func (r *RegisterDmainenType) SetDmaintjte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmaintjteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmaintjteMask)
	}
}

const (
	RegisterDmainenFieldDmainoieShift = 4
	RegisterDmainenFieldDmainoieMask  = 0x10
)

// GetDmainoie When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Overflow Interrupt is enabled. When this bit is reset the Overflow Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainoie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainoieMask) != 0
}

// SetDmainoie When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Overflow Interrupt is enabled. When this bit is reset the Overflow Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainoie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainoieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainoieMask)
	}
}

const (
	RegisterDmainenFieldDmainuieShift = 5
	RegisterDmainenFieldDmainuieMask  = 0x20
)

// GetDmainuie When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmit Underflow Interrupt is enabled. When this bit is reset the Underflow Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainuieMask) != 0
}

// SetDmainuie When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Transmit Underflow Interrupt is enabled. When this bit is reset the Underflow Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainuieMask)
	}
}

const (
	RegisterDmainenFieldDmainrieShift = 6
	RegisterDmainenFieldDmainrieMask  = 0x40
)

// GetDmainrie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Receive Interrupt is enabled. When this bit is reset the Receive Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainrie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainrieMask) != 0
}

// SetDmainrie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Receive Interrupt is enabled. When this bit is reset the Receive Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainrie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainrieMask)
	}
}

const (
	RegisterDmainenFieldDmainrbueShift = 7
	RegisterDmainenFieldDmainrbueMask  = 0x80
)

// GetDmainrbue When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Buffer Unavailable Interrupt is enabled. When this bit is reset the Receive Buffer Unavailable Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainrbue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainrbueMask) != 0
}

// SetDmainrbue When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Buffer Unavailable Interrupt is enabled. When this bit is reset the Receive Buffer Unavailable Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainrbue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainrbueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainrbueMask)
	}
}

const (
	RegisterDmainenFieldDmainrseShift = 8
	RegisterDmainenFieldDmainrseMask  = 0x100
)

// GetDmainrse When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Stopped Interrupt is enabled. When this bit is reset the Receive Stopped Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainrse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainrseMask) != 0
}

// SetDmainrse When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Stopped Interrupt is enabled. When this bit is reset the Receive Stopped Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainrse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainrseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainrseMask)
	}
}

const (
	RegisterDmainenFieldDmainrwteShift = 9
	RegisterDmainenFieldDmainrwteMask  = 0x200
)

// GetDmainrwte When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Watchdog Timeout Interrupt is enabled. When this bit is reset the Receive Watchdog Timeout Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainrwte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainrwteMask) != 0
}

// SetDmainrwte When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Receive Watchdog Timeout Interrupt is enabled. When this bit is reset the Receive Watchdog Timeout Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainrwte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainrwteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainrwteMask)
	}
}

const (
	RegisterDmainenFieldDmainetieShift = 10
	RegisterDmainenFieldDmainetieMask  = 0x400
)

// GetDmainetie When this bit is set with an Abnormal Interrupt Summary Enable (Bit[15]) the Early Transmit Interrupt is enabled. When this bit is reset the Early Transmit Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainetie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainetieMask) != 0
}

// SetDmainetie When this bit is set with an Abnormal Interrupt Summary Enable (Bit[15]) the Early Transmit Interrupt is enabled. When this bit is reset the Early Transmit Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainetie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainetieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainetieMask)
	}
}

const (
	RegisterDmainenFieldDmainfbeeShift = 13
	RegisterDmainenFieldDmainfbeeMask  = 0x2000
)

// GetDmainfbee When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Fatal Bus Error Interrupt is enabled. When this bit is reset the Fatal Bus Error Enable Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainfbee() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainfbeeMask) != 0
}

// SetDmainfbee When this bit is set with Abnormal Interrupt Summary Enable (Bit[15]) the Fatal Bus Error Interrupt is enabled. When this bit is reset the Fatal Bus Error Enable Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainfbee(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainfbeeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainfbeeMask)
	}
}

const (
	RegisterDmainenFieldDmainerieShift = 14
	RegisterDmainenFieldDmainerieMask  = 0x4000
)

// GetDmainerie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Early Receive Interrupt is enabled. When this bit is reset the Early Receive Interrupt is disabled.
func (r *RegisterDmainenType) GetDmainerie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainerieMask) != 0
}

// SetDmainerie When this bit is set with Normal Interrupt Summary Enable (Bit[16]) the Early Receive Interrupt is enabled. When this bit is reset the Early Receive Interrupt is disabled.
func (r *RegisterDmainenType) SetDmainerie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainerieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainerieMask)
	}
}

const (
	RegisterDmainenFieldDmainaiseShift = 15
	RegisterDmainenFieldDmainaiseMask  = 0x8000
)

// GetDmainaise When this bit is set abnormal interrupt summary is enabled. When this bit is reset the abnormal interrupt summary is disabled. This bit enables the following interrupts in Status Register: Bit[1]: Transmit Process Stopped. Bit[3]: Transmit Jabber Timeout. Bit[4]: Receive Overflow. Bit[5]: Transmit Underflow. Bit[7]: Receive Buffer Unavailable. Bit[8]: Receive Process Stopped. Bit[9]: Receive Watchdog Timeout. Bit[10]: Early Transmit Interrupt. Bit[13]: Fatal Bus Error.
func (r *RegisterDmainenType) GetDmainaise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainaiseMask) != 0
}

// SetDmainaise When this bit is set abnormal interrupt summary is enabled. When this bit is reset the abnormal interrupt summary is disabled. This bit enables the following interrupts in Status Register: Bit[1]: Transmit Process Stopped. Bit[3]: Transmit Jabber Timeout. Bit[4]: Receive Overflow. Bit[5]: Transmit Underflow. Bit[7]: Receive Buffer Unavailable. Bit[8]: Receive Process Stopped. Bit[9]: Receive Watchdog Timeout. Bit[10]: Early Transmit Interrupt. Bit[13]: Fatal Bus Error.
func (r *RegisterDmainenType) SetDmainaise(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainaiseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainaiseMask)
	}
}

const (
	RegisterDmainenFieldDmainniseShift = 16
	RegisterDmainenFieldDmainniseMask  = 0x10000
)

// GetDmainnise When this bit is set normal interrupt summary is enabled. When this bit is reset normal interrupt summary is disabled. This bit enables the following interrupts in Status Register: Bit[0]: Transmit Interrupt. Bit[2]: Transmit Buffer Unavailable. Bit[6]: Receive Interrupt. Bit[14]: Early Receive Interrupt.
func (r *RegisterDmainenType) GetDmainnise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainenFieldDmainniseMask) != 0
}

// SetDmainnise When this bit is set normal interrupt summary is enabled. When this bit is reset normal interrupt summary is disabled. This bit enables the following interrupts in Status Register: Bit[0]: Transmit Interrupt. Bit[2]: Transmit Buffer Unavailable. Bit[6]: Receive Interrupt. Bit[14]: Early Receive Interrupt.
func (r *RegisterDmainenType) SetDmainnise(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainenFieldDmainniseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainenFieldDmainniseMask)
	}
}

// RegisterDmamissedfrType Missed Frame and Buffer Overflow Counter Register
type RegisterDmamissedfrType uint32

func (r *RegisterDmamissedfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmamissedfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmamissedfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmamissedfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmamissedfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmamissedfrFieldMissedfcShift = 0
	RegisterDmamissedfrFieldMissedfcMask  = 0xffff
)

// GetMissedfc This field indicates the number of frames missed by the controller because of the Host Receive Buffer being unavailable. This counter is incremented each time the DMA discards an incoming frame. The counter is cleared when this register is read.
func (r *RegisterDmamissedfrType) GetMissedfc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmamissedfrFieldMissedfcMask) >> RegisterDmamissedfrFieldMissedfcShift)
}

// SetMissedfc This field indicates the number of frames missed by the controller because of the Host Receive Buffer being unavailable. This counter is incremented each time the DMA discards an incoming frame. The counter is cleared when this register is read.
func (r *RegisterDmamissedfrType) SetMissedfc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmamissedfrFieldMissedfcMask)|(uint32(value)<<RegisterDmamissedfrFieldMissedfcShift))
}

const (
	RegisterDmamissedfrFieldOverflowbmfcShift = 16
	RegisterDmamissedfrFieldOverflowbmfcMask  = 0x10000
)

// GetOverflowbmfc This bit is set every time Missed Frame Counter (Bits[15:0]) overflows that is the DMA discards an incoming frame because of the Host Receive Buffer being unavailable with the missed frame counter at maximum value. In such a scenario the Missed frame counter is reset to all-zeros and this bit indicates that the rollover happened.
func (r *RegisterDmamissedfrType) GetOverflowbmfc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmamissedfrFieldOverflowbmfcMask) != 0
}

// SetOverflowbmfc This bit is set every time Missed Frame Counter (Bits[15:0]) overflows that is the DMA discards an incoming frame because of the Host Receive Buffer being unavailable with the missed frame counter at maximum value. In such a scenario the Missed frame counter is reset to all-zeros and this bit indicates that the rollover happened.
func (r *RegisterDmamissedfrType) SetOverflowbmfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmamissedfrFieldOverflowbmfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmamissedfrFieldOverflowbmfcMask)
	}
}

const (
	RegisterDmamissedfrFieldOverflowfcShift = 17
	RegisterDmamissedfrFieldOverflowfcMask  = 0xffe0000
)

// GetOverflowfc This field indicates the number of frames missed by the application. This counter is incremented each time the MTL FIFO overflows. The counter is cleared when this register is read.
func (r *RegisterDmamissedfrType) GetOverflowfc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmamissedfrFieldOverflowfcMask) >> RegisterDmamissedfrFieldOverflowfcShift)
}

// SetOverflowfc This field indicates the number of frames missed by the application. This counter is incremented each time the MTL FIFO overflows. The counter is cleared when this register is read.
func (r *RegisterDmamissedfrType) SetOverflowfc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmamissedfrFieldOverflowfcMask)|(uint32(value)<<RegisterDmamissedfrFieldOverflowfcShift))
}

const (
	RegisterDmamissedfrFieldOverflowbfocShift = 28
	RegisterDmamissedfrFieldOverflowbfocMask  = 0x10000000
)

// GetOverflowbfoc This bit is set every time the Overflow Frame Counter (Bits[27:17]) overflows that is the Rx FIFO overflows with the overflow frame counter at maximum value. In such a scenario the overflow frame counter is reset to all-zeros and this bit indicates that the rollover happened.
func (r *RegisterDmamissedfrType) GetOverflowbfoc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmamissedfrFieldOverflowbfocMask) != 0
}

// SetOverflowbfoc This bit is set every time the Overflow Frame Counter (Bits[27:17]) overflows that is the Rx FIFO overflows with the overflow frame counter at maximum value. In such a scenario the overflow frame counter is reset to all-zeros and this bit indicates that the rollover happened.
func (r *RegisterDmamissedfrType) SetOverflowbfoc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmamissedfrFieldOverflowbfocMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmamissedfrFieldOverflowbfocMask)
	}
}

// RegisterDmarintwdtimerType Watchdog timer count on receive
type RegisterDmarintwdtimerType uint32

func (r *RegisterDmarintwdtimerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarintwdtimerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarintwdtimerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarintwdtimerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarintwdtimerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarintwdtimerFieldRiwtcShift = 0
	RegisterDmarintwdtimerFieldRiwtcMask  = 0xff
)

// GetRiwtc This bit indicates the number of system clock cycles multiplied by 256 for which the watchdog timer is set. The watchdog timer gets triggered with the programmed value after the Rx DMA completes the transfer of a frame for which the RI(RECV_INT) status bit is not set because of the setting in the corresponding descriptor RDES1[31]. When the watchdog timer runs out the RI bit is set and the timer is stopped. The watchdog timer is reset when the RI bit is set high because of automatic setting of RI as per RDES1[31] of any received frame.
func (r *RegisterDmarintwdtimerType) GetRiwtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmarintwdtimerFieldRiwtcMask) >> RegisterDmarintwdtimerFieldRiwtcShift)
}

// SetRiwtc This bit indicates the number of system clock cycles multiplied by 256 for which the watchdog timer is set. The watchdog timer gets triggered with the programmed value after the Rx DMA completes the transfer of a frame for which the RI(RECV_INT) status bit is not set because of the setting in the corresponding descriptor RDES1[31]. When the watchdog timer runs out the RI bit is set and the timer is stopped. The watchdog timer is reset when the RI bit is set high because of automatic setting of RI as per RDES1[31] of any received frame.
func (r *RegisterDmarintwdtimerType) SetRiwtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmarintwdtimerFieldRiwtcMask)|(uint32(value)<<RegisterDmarintwdtimerFieldRiwtcShift))
}

// RegisterDmatxcurrdescType The address of the current receive descriptor list. Cleared on Reset.Pointer updated by the DMA during operation.
type RegisterDmatxcurrdescType uint32

func (r *RegisterDmatxcurrdescType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxcurrdescType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxcurrdescType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxcurrdescType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxcurrdescType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmarxcurrdescType The address of the current receive descriptor list. Cleared on Reset.Pointer updated by the DMA during operation.
type RegisterDmarxcurrdescType uint32

func (r *RegisterDmarxcurrdescType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxcurrdescType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxcurrdescType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxcurrdescType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxcurrdescType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmatxcurraddrbufType The address of the current receive descriptor list. Cleared on Reset.Pointer updated by the DMA during operation.
type RegisterDmatxcurraddrbufType uint32

func (r *RegisterDmatxcurraddrbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxcurraddrbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxcurraddrbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxcurraddrbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxcurraddrbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmarxcurraddrbufType The address of the current receive descriptor list. Cleared on Reset.Pointer updated by the DMA during operation.
type RegisterDmarxcurraddrbufType uint32

func (r *RegisterDmarxcurraddrbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxcurraddrbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxcurraddrbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxcurraddrbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxcurraddrbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
