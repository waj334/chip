#ifndef _PERIPHERALS_PIO0_TD
#define _PERIPHERALS_PIO0_TD

include "base.td"

def PIO0Peripheral : PeripheralType<"PIO0", "Programmable IO block"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"SM_ENABLE", 0, 4, ReadWrite, "Enable/disable each of the four state machines by writing 1/0 to each of these four bits. When disabled, a state machine will cease executing instructions, except those written directly to SMx_INSTR by the system. Multiple bits can be set/cleared at once to run/halt multiple state machines simultaneously.">,
      Field<"SM_RESTART", 4, 4, ReadWriteOneToSet, "Write 1 to instantly clear internal SM state which may be otherwise difficult to access and will affect future execution. Specifically, the following are cleared: input and output shift counters; the contents of the input shift register; the delay counter; the waiting-on-IRQ state; any stalled instruction written to SMx_INSTR or run by OUT/MOV EXEC; any pin write left asserted due to OUT_STICKY. The contents of the output shift register and the X/Y scratch registers are not affected.">,
      Field<"CLKDIV_RESTART", 8, 4, ReadWriteOneToSet, "Restart a state machine's clock divider from an initial phase of 0. Clock dividers are free-running, so once started, their output (including fractional jitter) is completely determined by the integer/fractional divisor configured in SMx_CLKDIV. This means that, if multiple clock dividers with the same divisor are restarted simultaneously, by writing multiple 1 bits to this field, the execution clocks of those state machines will run in precise lockstep. Note that setting/clearing SM_ENABLE does not stop the clock divider from running, so once multiple state machines' clocks are synchronised, it is safe to disable/reenable a state machine, whilst keeping the clock dividers in sync. Note also that CLKDIV_RESTART can be written to whilst the state machine is running, and this is useful to resynchronise clock dividers after the divisors (SMx_CLKDIV) have been changed on-the-fly.">,
      Field<"PREV_PIO_MASK", 16, 4, ReadWriteOneToSet, "A mask of state machines in the neighbouring lower-numbered PIO block in the system (or the highest-numbered PIO block if this is PIO block 0) to which to apply the operations specified by OP_CLKDIV_RESTART, OP_ENABLE, OP_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.">,
      Field<"NEXT_PIO_MASK", 20, 4, ReadWriteOneToSet, "A mask of state machines in the neighbouring higher-numbered PIO block in the system (or PIO block 0 if this is the highest-numbered PIO block) to which to apply the operations specified by NEXTPREV_CLKDIV_RESTART, NEXTPREV_SM_ENABLE, and NEXTPREV_SM_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Note that in a system with two PIOs, NEXT_PIO_MASK and PREV_PIO_MASK actually indicate the same PIO block. In this case the effects are applied cumulatively (as though the masks were OR'd together). Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.">,
      Field<"NEXTPREV_SM_ENABLE", 24, 1, ReadWriteOneToSet, "Write 1 to enable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to setting the corresponding SM_ENABLE bits in those PIOs' CTRL registers. If both OTHERS_SM_ENABLE and OTHERS_SM_DISABLE are set, the disable takes precedence.">,
      Field<"NEXTPREV_SM_DISABLE", 25, 1, ReadWriteOneToSet, "Write 1 to disable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to clearing the corresponding SM_ENABLE bits in those PIOs' CTRL registers.">,
      Field<"NEXTPREV_CLKDIV_RESTART", 26, 1, ReadWriteOneToSet, "Write 1 to restart the clock dividers of state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to writing 1 to the corresponding CLKDIV_RESTART bits in those PIOs' CTRL registers.">,
    ], "PIO control register">,
    Register<"FSTAT", 0x4, 32, [
      Field<"RXFULL", 0, 4, Read, "State machine RX FIFO is full">,
      Field<"RXEMPTY", 8, 4, Read, "State machine RX FIFO is empty">,
      Field<"TXFULL", 16, 4, Read, "State machine TX FIFO is full">,
      Field<"TXEMPTY", 24, 4, Read, "State machine TX FIFO is empty">,
    ], "FIFO status register">,
    Register<"FDEBUG", 0x8, 32, [
      Field<"RXSTALL", 0, 4, ReadWriteOneToClear, "State machine has stalled on full RX FIFO during a blocking PUSH, or an IN with autopush enabled. This flag is also set when a nonblocking PUSH to a full FIFO took place, in which case the state machine has dropped data. Write 1 to clear.">,
      Field<"RXUNDER", 8, 4, ReadWriteOneToClear, "RX FIFO underflow (i.e. read-on-empty by the system) has occurred. Write 1 to clear. Note that read-on-empty does not perturb the state of the FIFO in any way, but the data returned by reading from an empty FIFO is undefined, so this flag generally only becomes set due to some kind of software error.">,
      Field<"TXOVER", 16, 4, ReadWriteOneToClear, "TX FIFO overflow (i.e. write-on-full by the system) has occurred. Write 1 to clear. Note that write-on-full does not alter the state or contents of the FIFO in any way, but the data that the system attempted to write is dropped, so if this flag is set, your software has quite likely dropped some data on the floor.">,
      Field<"TXSTALL", 24, 4, ReadWriteOneToClear, "State machine has stalled on empty TX FIFO during a blocking PULL, or an OUT with autopull enabled. Write 1 to clear.">,
    ], "FIFO debug register">,
    Register<"FLEVEL", 0xc, 32, [
      Field<"TX0", 0, 4, Read>,
      Field<"RX0", 4, 4, Read>,
      Field<"TX1", 8, 4, Read>,
      Field<"RX1", 12, 4, Read>,
      Field<"TX2", 16, 4, Read>,
      Field<"RX2", 20, 4, Read>,
      Field<"TX3", 24, 4, Read>,
      Field<"RX3", 28, 4, Read>,
    ], "FIFO levels">,
    Register<"TXF0", 0x10, 32, [
      Field<"TXF0", 0, 32, Write>,
    ], "Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.">,
    Register<"TXF1", 0x14, 32, [
      Field<"TXF1", 0, 32, Write>,
    ], "Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.">,
    Register<"TXF2", 0x18, 32, [
      Field<"TXF2", 0, 32, Write>,
    ], "Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.">,
    Register<"TXF3", 0x1c, 32, [
      Field<"TXF3", 0, 32, Write>,
    ], "Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.">,
    Register<"RXF0", 0x20, 32, [
      Field<"RXF0", 0, 32, Read>,
    ], "Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.">,
    Register<"RXF1", 0x24, 32, [
      Field<"RXF1", 0, 32, Read>,
    ], "Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.">,
    Register<"RXF2", 0x28, 32, [
      Field<"RXF2", 0, 32, Read>,
    ], "Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.">,
    Register<"RXF3", 0x2c, 32, [
      Field<"RXF3", 0, 32, Read>,
    ], "Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.">,
    Register<"IRQ", 0x30, 32, [
      Field<"IRQ", 0, 8, ReadWriteOneToClear>,
    ], "State machine IRQ flags register. Write 1 to clear. There are eight state machine IRQ flags, which can be set, cleared, and waited on by the state machines. There's no fixed association between flags and state machines -- any state machine can use any flag. Any of the eight flags can be used for timing synchronisation between state machines, using IRQ and WAIT instructions. Any combination of the eight flags can also routed out to either of the two system-level interrupt requests, alongside FIFO status interrupts -- see e.g. IRQ0_INTE.">,
    Register<"IRQ_FORCE", 0x34, 32, [
      Field<"IRQ_FORCE", 0, 8, Write>,
    ], "Writing a 1 to each of these bits will forcibly assert the corresponding IRQ. Note this is different to the INTF register: writing here affects PIO internal state. INTF just asserts the processor-facing IRQ signal for testing ISRs, and is not visible to the state machines.">,
    Register<"INPUT_SYNC_BYPASS", 0x38, 32, [
      Field<"INPUT_SYNC_BYPASS", 0, 32, ReadWrite>,
    ], "There is a 2-flipflop synchronizer on each GPIO input, which protects PIO logic from metastabilities. This increases input delay, and for fast synchronous IO (e.g. SPI) these synchronizers may need to be bypassed. Each bit in this register corresponds to one GPIO. 0 -> input is synchronized (default) 1 -> synchronizer is bypassed If in doubt, leave this register as all zeroes.">,
    Register<"DBG_PADOUT", 0x3c, 32, [
      Field<"DBG_PADOUT", 0, 32, Read>,
    ], "Read to sample the pad output values PIO is currently driving to the GPIOs. On RP2040 there are 30 GPIOs, so the two most significant bits are hardwired to 0.">,
    Register<"DBG_PADOE", 0x40, 32, [
      Field<"DBG_PADOE", 0, 32, Read>,
    ], "Read to sample the pad output enables (direction) PIO is currently driving to the GPIOs. On RP2040 there are 30 GPIOs, so the two most significant bits are hardwired to 0.">,
    Register<"DBG_CFGINFO", 0x44, 32, [
      Field<"FIFO_DEPTH", 0, 6, Read, "The depth of the state machine TX/RX FIFOs, measured in words. Joining fifos via SHIFTCTRL_FJOIN gives one FIFO with double this depth.">,
      Field<"SM_COUNT", 8, 4, Read, "The number of state machines this PIO instance is equipped with.">,
      Field<"IMEM_SIZE", 16, 6, Read, "The size of the instruction memory, measured in units of one instruction">,
      Field<"VERSION", 28, 4, Read, "Version of the core PIO hardware.", [
        Enum<"v0", 0, "Version 0 (RP2040)">,
        Enum<"v1", 1, "Version 1 (RP2350)">,
      ]>,
    ], "The PIO hardware has some free parameters that may vary between chip products. These should be provided in the chip datasheet, but are also exposed here.">,
    Register<"INSTR_MEM0", 0x48, 32, [
      Field<"INSTR_MEM0", 0, 16, Write>,
    ], "Write-only access to instruction memory location 0">,
    Register<"INSTR_MEM1", 0x4c, 32, [
      Field<"INSTR_MEM1", 0, 16, Write>,
    ], "Write-only access to instruction memory location 1">,
    Register<"INSTR_MEM2", 0x50, 32, [
      Field<"INSTR_MEM2", 0, 16, Write>,
    ], "Write-only access to instruction memory location 2">,
    Register<"INSTR_MEM3", 0x54, 32, [
      Field<"INSTR_MEM3", 0, 16, Write>,
    ], "Write-only access to instruction memory location 3">,
    Register<"INSTR_MEM4", 0x58, 32, [
      Field<"INSTR_MEM4", 0, 16, Write>,
    ], "Write-only access to instruction memory location 4">,
    Register<"INSTR_MEM5", 0x5c, 32, [
      Field<"INSTR_MEM5", 0, 16, Write>,
    ], "Write-only access to instruction memory location 5">,
    Register<"INSTR_MEM6", 0x60, 32, [
      Field<"INSTR_MEM6", 0, 16, Write>,
    ], "Write-only access to instruction memory location 6">,
    Register<"INSTR_MEM7", 0x64, 32, [
      Field<"INSTR_MEM7", 0, 16, Write>,
    ], "Write-only access to instruction memory location 7">,
    Register<"INSTR_MEM8", 0x68, 32, [
      Field<"INSTR_MEM8", 0, 16, Write>,
    ], "Write-only access to instruction memory location 8">,
    Register<"INSTR_MEM9", 0x6c, 32, [
      Field<"INSTR_MEM9", 0, 16, Write>,
    ], "Write-only access to instruction memory location 9">,
    Register<"INSTR_MEM10", 0x70, 32, [
      Field<"INSTR_MEM10", 0, 16, Write>,
    ], "Write-only access to instruction memory location 10">,
    Register<"INSTR_MEM11", 0x74, 32, [
      Field<"INSTR_MEM11", 0, 16, Write>,
    ], "Write-only access to instruction memory location 11">,
    Register<"INSTR_MEM12", 0x78, 32, [
      Field<"INSTR_MEM12", 0, 16, Write>,
    ], "Write-only access to instruction memory location 12">,
    Register<"INSTR_MEM13", 0x7c, 32, [
      Field<"INSTR_MEM13", 0, 16, Write>,
    ], "Write-only access to instruction memory location 13">,
    Register<"INSTR_MEM14", 0x80, 32, [
      Field<"INSTR_MEM14", 0, 16, Write>,
    ], "Write-only access to instruction memory location 14">,
    Register<"INSTR_MEM15", 0x84, 32, [
      Field<"INSTR_MEM15", 0, 16, Write>,
    ], "Write-only access to instruction memory location 15">,
    Register<"INSTR_MEM16", 0x88, 32, [
      Field<"INSTR_MEM16", 0, 16, Write>,
    ], "Write-only access to instruction memory location 16">,
    Register<"INSTR_MEM17", 0x8c, 32, [
      Field<"INSTR_MEM17", 0, 16, Write>,
    ], "Write-only access to instruction memory location 17">,
    Register<"INSTR_MEM18", 0x90, 32, [
      Field<"INSTR_MEM18", 0, 16, Write>,
    ], "Write-only access to instruction memory location 18">,
    Register<"INSTR_MEM19", 0x94, 32, [
      Field<"INSTR_MEM19", 0, 16, Write>,
    ], "Write-only access to instruction memory location 19">,
    Register<"INSTR_MEM20", 0x98, 32, [
      Field<"INSTR_MEM20", 0, 16, Write>,
    ], "Write-only access to instruction memory location 20">,
    Register<"INSTR_MEM21", 0x9c, 32, [
      Field<"INSTR_MEM21", 0, 16, Write>,
    ], "Write-only access to instruction memory location 21">,
    Register<"INSTR_MEM22", 0xa0, 32, [
      Field<"INSTR_MEM22", 0, 16, Write>,
    ], "Write-only access to instruction memory location 22">,
    Register<"INSTR_MEM23", 0xa4, 32, [
      Field<"INSTR_MEM23", 0, 16, Write>,
    ], "Write-only access to instruction memory location 23">,
    Register<"INSTR_MEM24", 0xa8, 32, [
      Field<"INSTR_MEM24", 0, 16, Write>,
    ], "Write-only access to instruction memory location 24">,
    Register<"INSTR_MEM25", 0xac, 32, [
      Field<"INSTR_MEM25", 0, 16, Write>,
    ], "Write-only access to instruction memory location 25">,
    Register<"INSTR_MEM26", 0xb0, 32, [
      Field<"INSTR_MEM26", 0, 16, Write>,
    ], "Write-only access to instruction memory location 26">,
    Register<"INSTR_MEM27", 0xb4, 32, [
      Field<"INSTR_MEM27", 0, 16, Write>,
    ], "Write-only access to instruction memory location 27">,
    Register<"INSTR_MEM28", 0xb8, 32, [
      Field<"INSTR_MEM28", 0, 16, Write>,
    ], "Write-only access to instruction memory location 28">,
    Register<"INSTR_MEM29", 0xbc, 32, [
      Field<"INSTR_MEM29", 0, 16, Write>,
    ], "Write-only access to instruction memory location 29">,
    Register<"INSTR_MEM30", 0xc0, 32, [
      Field<"INSTR_MEM30", 0, 16, Write>,
    ], "Write-only access to instruction memory location 30">,
    Register<"INSTR_MEM31", 0xc4, 32, [
      Field<"INSTR_MEM31", 0, 16, Write>,
    ], "Write-only access to instruction memory location 31">,
    Register<"SM0_CLKDIV", 0xc8, 32, [
      Field<"FRAC", 8, 8, ReadWrite, "Fractional part of clock divisor">,
      Field<"INT", 16, 16, ReadWrite, "Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.">,
    ], "Clock divisor register for state machine 0 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)">,
    Register<"SM0_EXECCTRL", 0xcc, 32, [
      Field<"STATUS_N", 0, 5, ReadWrite, "Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.", [
        Enum<"IRQ", 0, "Index 0-7 of an IRQ flag in this PIO block">,
        Enum<"IRQ_PREVPIO", 8, "Index 0-7 of an IRQ flag in the next lower-numbered PIO block">,
        Enum<"IRQ_NEXTPIO", 16, "Index 0-7 of an IRQ flag in the next higher-numbered PIO block">,
      ]>,
      Field<"STATUS_SEL", 5, 2, ReadWrite, "Comparison used for the MOV x, STATUS instruction.", [
        Enum<"TXLEVEL", 0, "All-ones if TX FIFO level < N, otherwise all-zeroes">,
        Enum<"RXLEVEL", 1, "All-ones if RX FIFO level < N, otherwise all-zeroes">,
        Enum<"IRQ", 2, "All-ones if the indexed IRQ flag is raised, otherwise all-zeroes">,
      ]>,
      Field<"WRAP_BOTTOM", 7, 5, ReadWrite, "After reaching wrap_top, execution is wrapped to this address.">,
      Field<"WRAP_TOP", 12, 5, ReadWrite, "After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.">,
      Field<"OUT_STICKY", 17, 1, ReadWrite, "Continuously assert the most recent OUT/SET to the pins">,
      Field<"INLINE_OUT_EN", 18, 1, ReadWrite, "If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)">,
      Field<"OUT_EN_SEL", 19, 5, ReadWrite, "Which data bit to use for inline OUT enable">,
      Field<"JMP_PIN", 24, 5, ReadWrite, "The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.">,
      Field<"SIDE_PINDIR", 29, 1, ReadWrite, "If 1, side-set data is asserted to pin directions, instead of pin values">,
      Field<"SIDE_EN", 30, 1, ReadWrite, "If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.">,
      Field<"EXEC_STALLED", 31, 1, Read, "If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.">,
    ], "Execution/behavioural settings for state machine 0">,
    Register<"SM0_SHIFTCTRL", 0xd0, 32, [
      Field<"IN_COUNT", 0, 5, ReadWrite, "Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.">,
      Field<"FJOIN_RX_GET", 14, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"FJOIN_RX_PUT", 15, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"AUTOPUSH", 16, 1, ReadWrite, "Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.">,
      Field<"AUTOPULL", 17, 1, ReadWrite, "Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.">,
      Field<"IN_SHIFTDIR", 18, 1, ReadWrite, "1 = shift input shift register to right (data enters from left). 0 = to left.">,
      Field<"OUT_SHIFTDIR", 19, 1, ReadWrite, "1 = shift out of output shift register to right. 0 = to left.">,
      Field<"PUSH_THRESH", 20, 5, ReadWrite, "Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.">,
      Field<"PULL_THRESH", 25, 5, ReadWrite, "Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.">,
      Field<"FJOIN_TX", 30, 1, ReadWrite, "When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
      Field<"FJOIN_RX", 31, 1, ReadWrite, "When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
    ], "Control behaviour of the input/output shift registers for state machine 0">,
    Register<"SM0_ADDR", 0xd4, 32, [
      Field<"SM0_ADDR", 0, 5, Read>,
    ], "Current instruction address of state machine 0">,
    Register<"SM0_INSTR", 0xd8, 32, [
      Field<"SM0_INSTR", 0, 16, ReadWrite>,
    ], "Read to see the instruction currently addressed by state machine 0's program counter Write to execute an instruction immediately (including jumps) and then resume execution.">,
    Register<"SM0_PINCTRL", 0xdc, 32, [
      Field<"OUT_BASE", 0, 5, ReadWrite, "The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.">,
      Field<"SET_BASE", 5, 5, ReadWrite, "The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.">,
      Field<"SIDESET_BASE", 10, 5, ReadWrite, "The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.">,
      Field<"IN_BASE", 15, 5, ReadWrite, "The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.">,
      Field<"OUT_COUNT", 20, 6, ReadWrite, "The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.">,
      Field<"SET_COUNT", 26, 3, ReadWrite, "The number of pins asserted by a SET. In the range 0 to 5 inclusive.">,
      Field<"SIDESET_COUNT", 29, 3, ReadWrite, "The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).">,
    ], "State machine pin control">,
    Register<"SM1_CLKDIV", 0xe0, 32, [
      Field<"FRAC", 8, 8, ReadWrite, "Fractional part of clock divisor">,
      Field<"INT", 16, 16, ReadWrite, "Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.">,
    ], "Clock divisor register for state machine 1 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)">,
    Register<"SM1_EXECCTRL", 0xe4, 32, [
      Field<"STATUS_N", 0, 5, ReadWrite, "Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.", [
        Enum<"IRQ", 0, "Index 0-7 of an IRQ flag in this PIO block">,
        Enum<"IRQ_PREVPIO", 8, "Index 0-7 of an IRQ flag in the next lower-numbered PIO block">,
        Enum<"IRQ_NEXTPIO", 16, "Index 0-7 of an IRQ flag in the next higher-numbered PIO block">,
      ]>,
      Field<"STATUS_SEL", 5, 2, ReadWrite, "Comparison used for the MOV x, STATUS instruction.", [
        Enum<"TXLEVEL", 0, "All-ones if TX FIFO level < N, otherwise all-zeroes">,
        Enum<"RXLEVEL", 1, "All-ones if RX FIFO level < N, otherwise all-zeroes">,
        Enum<"IRQ", 2, "All-ones if the indexed IRQ flag is raised, otherwise all-zeroes">,
      ]>,
      Field<"WRAP_BOTTOM", 7, 5, ReadWrite, "After reaching wrap_top, execution is wrapped to this address.">,
      Field<"WRAP_TOP", 12, 5, ReadWrite, "After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.">,
      Field<"OUT_STICKY", 17, 1, ReadWrite, "Continuously assert the most recent OUT/SET to the pins">,
      Field<"INLINE_OUT_EN", 18, 1, ReadWrite, "If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)">,
      Field<"OUT_EN_SEL", 19, 5, ReadWrite, "Which data bit to use for inline OUT enable">,
      Field<"JMP_PIN", 24, 5, ReadWrite, "The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.">,
      Field<"SIDE_PINDIR", 29, 1, ReadWrite, "If 1, side-set data is asserted to pin directions, instead of pin values">,
      Field<"SIDE_EN", 30, 1, ReadWrite, "If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.">,
      Field<"EXEC_STALLED", 31, 1, Read, "If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.">,
    ], "Execution/behavioural settings for state machine 1">,
    Register<"SM1_SHIFTCTRL", 0xe8, 32, [
      Field<"IN_COUNT", 0, 5, ReadWrite, "Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.">,
      Field<"FJOIN_RX_GET", 14, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"FJOIN_RX_PUT", 15, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"AUTOPUSH", 16, 1, ReadWrite, "Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.">,
      Field<"AUTOPULL", 17, 1, ReadWrite, "Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.">,
      Field<"IN_SHIFTDIR", 18, 1, ReadWrite, "1 = shift input shift register to right (data enters from left). 0 = to left.">,
      Field<"OUT_SHIFTDIR", 19, 1, ReadWrite, "1 = shift out of output shift register to right. 0 = to left.">,
      Field<"PUSH_THRESH", 20, 5, ReadWrite, "Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.">,
      Field<"PULL_THRESH", 25, 5, ReadWrite, "Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.">,
      Field<"FJOIN_TX", 30, 1, ReadWrite, "When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
      Field<"FJOIN_RX", 31, 1, ReadWrite, "When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
    ], "Control behaviour of the input/output shift registers for state machine 1">,
    Register<"SM1_ADDR", 0xec, 32, [
      Field<"SM1_ADDR", 0, 5, Read>,
    ], "Current instruction address of state machine 1">,
    Register<"SM1_INSTR", 0xf0, 32, [
      Field<"SM1_INSTR", 0, 16, ReadWrite>,
    ], "Read to see the instruction currently addressed by state machine 1's program counter Write to execute an instruction immediately (including jumps) and then resume execution.">,
    Register<"SM1_PINCTRL", 0xf4, 32, [
      Field<"OUT_BASE", 0, 5, ReadWrite, "The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.">,
      Field<"SET_BASE", 5, 5, ReadWrite, "The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.">,
      Field<"SIDESET_BASE", 10, 5, ReadWrite, "The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.">,
      Field<"IN_BASE", 15, 5, ReadWrite, "The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.">,
      Field<"OUT_COUNT", 20, 6, ReadWrite, "The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.">,
      Field<"SET_COUNT", 26, 3, ReadWrite, "The number of pins asserted by a SET. In the range 0 to 5 inclusive.">,
      Field<"SIDESET_COUNT", 29, 3, ReadWrite, "The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).">,
    ], "State machine pin control">,
    Register<"SM2_CLKDIV", 0xf8, 32, [
      Field<"FRAC", 8, 8, ReadWrite, "Fractional part of clock divisor">,
      Field<"INT", 16, 16, ReadWrite, "Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.">,
    ], "Clock divisor register for state machine 2 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)">,
    Register<"SM2_EXECCTRL", 0xfc, 32, [
      Field<"STATUS_N", 0, 5, ReadWrite, "Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.", [
        Enum<"IRQ", 0, "Index 0-7 of an IRQ flag in this PIO block">,
        Enum<"IRQ_PREVPIO", 8, "Index 0-7 of an IRQ flag in the next lower-numbered PIO block">,
        Enum<"IRQ_NEXTPIO", 16, "Index 0-7 of an IRQ flag in the next higher-numbered PIO block">,
      ]>,
      Field<"STATUS_SEL", 5, 2, ReadWrite, "Comparison used for the MOV x, STATUS instruction.", [
        Enum<"TXLEVEL", 0, "All-ones if TX FIFO level < N, otherwise all-zeroes">,
        Enum<"RXLEVEL", 1, "All-ones if RX FIFO level < N, otherwise all-zeroes">,
        Enum<"IRQ", 2, "All-ones if the indexed IRQ flag is raised, otherwise all-zeroes">,
      ]>,
      Field<"WRAP_BOTTOM", 7, 5, ReadWrite, "After reaching wrap_top, execution is wrapped to this address.">,
      Field<"WRAP_TOP", 12, 5, ReadWrite, "After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.">,
      Field<"OUT_STICKY", 17, 1, ReadWrite, "Continuously assert the most recent OUT/SET to the pins">,
      Field<"INLINE_OUT_EN", 18, 1, ReadWrite, "If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)">,
      Field<"OUT_EN_SEL", 19, 5, ReadWrite, "Which data bit to use for inline OUT enable">,
      Field<"JMP_PIN", 24, 5, ReadWrite, "The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.">,
      Field<"SIDE_PINDIR", 29, 1, ReadWrite, "If 1, side-set data is asserted to pin directions, instead of pin values">,
      Field<"SIDE_EN", 30, 1, ReadWrite, "If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.">,
      Field<"EXEC_STALLED", 31, 1, Read, "If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.">,
    ], "Execution/behavioural settings for state machine 2">,
    Register<"SM2_SHIFTCTRL", 0x100, 32, [
      Field<"IN_COUNT", 0, 5, ReadWrite, "Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.">,
      Field<"FJOIN_RX_GET", 14, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"FJOIN_RX_PUT", 15, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"AUTOPUSH", 16, 1, ReadWrite, "Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.">,
      Field<"AUTOPULL", 17, 1, ReadWrite, "Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.">,
      Field<"IN_SHIFTDIR", 18, 1, ReadWrite, "1 = shift input shift register to right (data enters from left). 0 = to left.">,
      Field<"OUT_SHIFTDIR", 19, 1, ReadWrite, "1 = shift out of output shift register to right. 0 = to left.">,
      Field<"PUSH_THRESH", 20, 5, ReadWrite, "Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.">,
      Field<"PULL_THRESH", 25, 5, ReadWrite, "Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.">,
      Field<"FJOIN_TX", 30, 1, ReadWrite, "When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
      Field<"FJOIN_RX", 31, 1, ReadWrite, "When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
    ], "Control behaviour of the input/output shift registers for state machine 2">,
    Register<"SM2_ADDR", 0x104, 32, [
      Field<"SM2_ADDR", 0, 5, Read>,
    ], "Current instruction address of state machine 2">,
    Register<"SM2_INSTR", 0x108, 32, [
      Field<"SM2_INSTR", 0, 16, ReadWrite>,
    ], "Read to see the instruction currently addressed by state machine 2's program counter Write to execute an instruction immediately (including jumps) and then resume execution.">,
    Register<"SM2_PINCTRL", 0x10c, 32, [
      Field<"OUT_BASE", 0, 5, ReadWrite, "The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.">,
      Field<"SET_BASE", 5, 5, ReadWrite, "The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.">,
      Field<"SIDESET_BASE", 10, 5, ReadWrite, "The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.">,
      Field<"IN_BASE", 15, 5, ReadWrite, "The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.">,
      Field<"OUT_COUNT", 20, 6, ReadWrite, "The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.">,
      Field<"SET_COUNT", 26, 3, ReadWrite, "The number of pins asserted by a SET. In the range 0 to 5 inclusive.">,
      Field<"SIDESET_COUNT", 29, 3, ReadWrite, "The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).">,
    ], "State machine pin control">,
    Register<"SM3_CLKDIV", 0x110, 32, [
      Field<"FRAC", 8, 8, ReadWrite, "Fractional part of clock divisor">,
      Field<"INT", 16, 16, ReadWrite, "Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.">,
    ], "Clock divisor register for state machine 3 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)">,
    Register<"SM3_EXECCTRL", 0x114, 32, [
      Field<"STATUS_N", 0, 5, ReadWrite, "Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.", [
        Enum<"IRQ", 0, "Index 0-7 of an IRQ flag in this PIO block">,
        Enum<"IRQ_PREVPIO", 8, "Index 0-7 of an IRQ flag in the next lower-numbered PIO block">,
        Enum<"IRQ_NEXTPIO", 16, "Index 0-7 of an IRQ flag in the next higher-numbered PIO block">,
      ]>,
      Field<"STATUS_SEL", 5, 2, ReadWrite, "Comparison used for the MOV x, STATUS instruction.", [
        Enum<"TXLEVEL", 0, "All-ones if TX FIFO level < N, otherwise all-zeroes">,
        Enum<"RXLEVEL", 1, "All-ones if RX FIFO level < N, otherwise all-zeroes">,
        Enum<"IRQ", 2, "All-ones if the indexed IRQ flag is raised, otherwise all-zeroes">,
      ]>,
      Field<"WRAP_BOTTOM", 7, 5, ReadWrite, "After reaching wrap_top, execution is wrapped to this address.">,
      Field<"WRAP_TOP", 12, 5, ReadWrite, "After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.">,
      Field<"OUT_STICKY", 17, 1, ReadWrite, "Continuously assert the most recent OUT/SET to the pins">,
      Field<"INLINE_OUT_EN", 18, 1, ReadWrite, "If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)">,
      Field<"OUT_EN_SEL", 19, 5, ReadWrite, "Which data bit to use for inline OUT enable">,
      Field<"JMP_PIN", 24, 5, ReadWrite, "The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.">,
      Field<"SIDE_PINDIR", 29, 1, ReadWrite, "If 1, side-set data is asserted to pin directions, instead of pin values">,
      Field<"SIDE_EN", 30, 1, ReadWrite, "If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.">,
      Field<"EXEC_STALLED", 31, 1, Read, "If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.">,
    ], "Execution/behavioural settings for state machine 3">,
    Register<"SM3_SHIFTCTRL", 0x118, 32, [
      Field<"IN_COUNT", 0, 5, ReadWrite, "Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.">,
      Field<"FJOIN_RX_GET", 14, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"FJOIN_RX_PUT", 15, 1, ReadWrite, "If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.">,
      Field<"AUTOPUSH", 16, 1, ReadWrite, "Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.">,
      Field<"AUTOPULL", 17, 1, ReadWrite, "Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.">,
      Field<"IN_SHIFTDIR", 18, 1, ReadWrite, "1 = shift input shift register to right (data enters from left). 0 = to left.">,
      Field<"OUT_SHIFTDIR", 19, 1, ReadWrite, "1 = shift out of output shift register to right. 0 = to left.">,
      Field<"PUSH_THRESH", 20, 5, ReadWrite, "Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.">,
      Field<"PULL_THRESH", 25, 5, ReadWrite, "Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.">,
      Field<"FJOIN_TX", 30, 1, ReadWrite, "When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
      Field<"FJOIN_RX", 31, 1, ReadWrite, "When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.">,
    ], "Control behaviour of the input/output shift registers for state machine 3">,
    Register<"SM3_ADDR", 0x11c, 32, [
      Field<"SM3_ADDR", 0, 5, Read>,
    ], "Current instruction address of state machine 3">,
    Register<"SM3_INSTR", 0x120, 32, [
      Field<"SM3_INSTR", 0, 16, ReadWrite>,
    ], "Read to see the instruction currently addressed by state machine 3's program counter Write to execute an instruction immediately (including jumps) and then resume execution.">,
    Register<"SM3_PINCTRL", 0x124, 32, [
      Field<"OUT_BASE", 0, 5, ReadWrite, "The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.">,
      Field<"SET_BASE", 5, 5, ReadWrite, "The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.">,
      Field<"SIDESET_BASE", 10, 5, ReadWrite, "The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.">,
      Field<"IN_BASE", 15, 5, ReadWrite, "The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.">,
      Field<"OUT_COUNT", 20, 6, ReadWrite, "The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.">,
      Field<"SET_COUNT", 26, 3, ReadWrite, "The number of pins asserted by a SET. In the range 0 to 5 inclusive.">,
      Field<"SIDESET_COUNT", 29, 3, ReadWrite, "The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).">,
    ], "State machine pin control">,
    Register<"RXF0_PUTGET0", 0x128, 32, [
      Field<"RXF0_PUTGET0", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 0 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF0_PUTGET1", 0x12c, 32, [
      Field<"RXF0_PUTGET1", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 1 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF0_PUTGET2", 0x130, 32, [
      Field<"RXF0_PUTGET2", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 2 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF0_PUTGET3", 0x134, 32, [
      Field<"RXF0_PUTGET3", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 3 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF1_PUTGET0", 0x138, 32, [
      Field<"RXF1_PUTGET0", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 0 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF1_PUTGET1", 0x13c, 32, [
      Field<"RXF1_PUTGET1", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 1 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF1_PUTGET2", 0x140, 32, [
      Field<"RXF1_PUTGET2", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 2 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF1_PUTGET3", 0x144, 32, [
      Field<"RXF1_PUTGET3", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 3 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF2_PUTGET0", 0x148, 32, [
      Field<"RXF2_PUTGET0", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 0 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF2_PUTGET1", 0x14c, 32, [
      Field<"RXF2_PUTGET1", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 1 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF2_PUTGET2", 0x150, 32, [
      Field<"RXF2_PUTGET2", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 2 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF2_PUTGET3", 0x154, 32, [
      Field<"RXF2_PUTGET3", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 3 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF3_PUTGET0", 0x158, 32, [
      Field<"RXF3_PUTGET0", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 0 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF3_PUTGET1", 0x15c, 32, [
      Field<"RXF3_PUTGET1", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 1 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF3_PUTGET2", 0x160, 32, [
      Field<"RXF3_PUTGET2", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 2 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"RXF3_PUTGET3", 0x164, 32, [
      Field<"RXF3_PUTGET3", 0, 32, ReadWrite>,
    ], "Direct read/write access to entry 3 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.">,
    Register<"GPIOBASE", 0x168, 32, [
      Field<"GPIOBASE", 4, 1, ReadWrite>,
    ], "Relocate GPIO 0 (from PIO's point of view) in the system GPIO numbering, to access more than 32 GPIOs from PIO. Only the values 0 and 16 are supported (only bit 4 is writable).">,
    Register<"INTR", 0x16c, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, Read>,
      Field<"SM1_RXNEMPTY", 1, 1, Read>,
      Field<"SM2_RXNEMPTY", 2, 1, Read>,
      Field<"SM3_RXNEMPTY", 3, 1, Read>,
      Field<"SM0_TXNFULL", 4, 1, Read>,
      Field<"SM1_TXNFULL", 5, 1, Read>,
      Field<"SM2_TXNFULL", 6, 1, Read>,
      Field<"SM3_TXNFULL", 7, 1, Read>,
      Field<"SM0", 8, 1, Read>,
      Field<"SM1", 9, 1, Read>,
      Field<"SM2", 10, 1, Read>,
      Field<"SM3", 11, 1, Read>,
      Field<"SM4", 12, 1, Read>,
      Field<"SM5", 13, 1, Read>,
      Field<"SM6", 14, 1, Read>,
      Field<"SM7", 15, 1, Read>,
    ], "Raw Interrupts">,
    Register<"IRQ0_INTE", 0x170, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, ReadWrite>,
      Field<"SM1_RXNEMPTY", 1, 1, ReadWrite>,
      Field<"SM2_RXNEMPTY", 2, 1, ReadWrite>,
      Field<"SM3_RXNEMPTY", 3, 1, ReadWrite>,
      Field<"SM0_TXNFULL", 4, 1, ReadWrite>,
      Field<"SM1_TXNFULL", 5, 1, ReadWrite>,
      Field<"SM2_TXNFULL", 6, 1, ReadWrite>,
      Field<"SM3_TXNFULL", 7, 1, ReadWrite>,
      Field<"SM0", 8, 1, ReadWrite>,
      Field<"SM1", 9, 1, ReadWrite>,
      Field<"SM2", 10, 1, ReadWrite>,
      Field<"SM3", 11, 1, ReadWrite>,
      Field<"SM4", 12, 1, ReadWrite>,
      Field<"SM5", 13, 1, ReadWrite>,
      Field<"SM6", 14, 1, ReadWrite>,
      Field<"SM7", 15, 1, ReadWrite>,
    ], "Interrupt Enable for irq0">,
    Register<"IRQ0_INTF", 0x174, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, ReadWrite>,
      Field<"SM1_RXNEMPTY", 1, 1, ReadWrite>,
      Field<"SM2_RXNEMPTY", 2, 1, ReadWrite>,
      Field<"SM3_RXNEMPTY", 3, 1, ReadWrite>,
      Field<"SM0_TXNFULL", 4, 1, ReadWrite>,
      Field<"SM1_TXNFULL", 5, 1, ReadWrite>,
      Field<"SM2_TXNFULL", 6, 1, ReadWrite>,
      Field<"SM3_TXNFULL", 7, 1, ReadWrite>,
      Field<"SM0", 8, 1, ReadWrite>,
      Field<"SM1", 9, 1, ReadWrite>,
      Field<"SM2", 10, 1, ReadWrite>,
      Field<"SM3", 11, 1, ReadWrite>,
      Field<"SM4", 12, 1, ReadWrite>,
      Field<"SM5", 13, 1, ReadWrite>,
      Field<"SM6", 14, 1, ReadWrite>,
      Field<"SM7", 15, 1, ReadWrite>,
    ], "Interrupt Force for irq0">,
    Register<"IRQ0_INTS", 0x178, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, Read>,
      Field<"SM1_RXNEMPTY", 1, 1, Read>,
      Field<"SM2_RXNEMPTY", 2, 1, Read>,
      Field<"SM3_RXNEMPTY", 3, 1, Read>,
      Field<"SM0_TXNFULL", 4, 1, Read>,
      Field<"SM1_TXNFULL", 5, 1, Read>,
      Field<"SM2_TXNFULL", 6, 1, Read>,
      Field<"SM3_TXNFULL", 7, 1, Read>,
      Field<"SM0", 8, 1, Read>,
      Field<"SM1", 9, 1, Read>,
      Field<"SM2", 10, 1, Read>,
      Field<"SM3", 11, 1, Read>,
      Field<"SM4", 12, 1, Read>,
      Field<"SM5", 13, 1, Read>,
      Field<"SM6", 14, 1, Read>,
      Field<"SM7", 15, 1, Read>,
    ], "Interrupt status after masking & forcing for irq0">,
    Register<"IRQ1_INTE", 0x17c, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, ReadWrite>,
      Field<"SM1_RXNEMPTY", 1, 1, ReadWrite>,
      Field<"SM2_RXNEMPTY", 2, 1, ReadWrite>,
      Field<"SM3_RXNEMPTY", 3, 1, ReadWrite>,
      Field<"SM0_TXNFULL", 4, 1, ReadWrite>,
      Field<"SM1_TXNFULL", 5, 1, ReadWrite>,
      Field<"SM2_TXNFULL", 6, 1, ReadWrite>,
      Field<"SM3_TXNFULL", 7, 1, ReadWrite>,
      Field<"SM0", 8, 1, ReadWrite>,
      Field<"SM1", 9, 1, ReadWrite>,
      Field<"SM2", 10, 1, ReadWrite>,
      Field<"SM3", 11, 1, ReadWrite>,
      Field<"SM4", 12, 1, ReadWrite>,
      Field<"SM5", 13, 1, ReadWrite>,
      Field<"SM6", 14, 1, ReadWrite>,
      Field<"SM7", 15, 1, ReadWrite>,
    ], "Interrupt Enable for irq1">,
    Register<"IRQ1_INTF", 0x180, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, ReadWrite>,
      Field<"SM1_RXNEMPTY", 1, 1, ReadWrite>,
      Field<"SM2_RXNEMPTY", 2, 1, ReadWrite>,
      Field<"SM3_RXNEMPTY", 3, 1, ReadWrite>,
      Field<"SM0_TXNFULL", 4, 1, ReadWrite>,
      Field<"SM1_TXNFULL", 5, 1, ReadWrite>,
      Field<"SM2_TXNFULL", 6, 1, ReadWrite>,
      Field<"SM3_TXNFULL", 7, 1, ReadWrite>,
      Field<"SM0", 8, 1, ReadWrite>,
      Field<"SM1", 9, 1, ReadWrite>,
      Field<"SM2", 10, 1, ReadWrite>,
      Field<"SM3", 11, 1, ReadWrite>,
      Field<"SM4", 12, 1, ReadWrite>,
      Field<"SM5", 13, 1, ReadWrite>,
      Field<"SM6", 14, 1, ReadWrite>,
      Field<"SM7", 15, 1, ReadWrite>,
    ], "Interrupt Force for irq1">,
    Register<"IRQ1_INTS", 0x184, 32, [
      Field<"SM0_RXNEMPTY", 0, 1, Read>,
      Field<"SM1_RXNEMPTY", 1, 1, Read>,
      Field<"SM2_RXNEMPTY", 2, 1, Read>,
      Field<"SM3_RXNEMPTY", 3, 1, Read>,
      Field<"SM0_TXNFULL", 4, 1, Read>,
      Field<"SM1_TXNFULL", 5, 1, Read>,
      Field<"SM2_TXNFULL", 6, 1, Read>,
      Field<"SM3_TXNFULL", 7, 1, Read>,
      Field<"SM0", 8, 1, Read>,
      Field<"SM1", 9, 1, Read>,
      Field<"SM2", 10, 1, Read>,
      Field<"SM3", 11, 1, Read>,
      Field<"SM4", 12, 1, Read>,
      Field<"SM5", 13, 1, Read>,
      Field<"SM6", 14, 1, Read>,
      Field<"SM7", 15, 1, Read>,
    ], "Interrupt status after masking & forcing for irq1">,
  ];
}

class PIO0Instance<string Name, int Base> : PeripheralInstance<Name, Base, PIO0Peripheral>;
def PIO0 : PIO0Instance<"PIO0", 0x50200000>;
def PIO1 : PIO0Instance<"PIO1", 0x50300000>;
def PIO2 : PIO0Instance<"PIO2", 0x50400000>;

#endif // _PERIPHERALS_PIO0_TD
