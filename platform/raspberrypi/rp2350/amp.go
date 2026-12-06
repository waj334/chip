//go:build rp2350 && !smp

package rp2350

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/otp"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/psm"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
)

const (
	picobinMarkerStart    uint32 = 0xffffded3
	picobinItemEntryPoint uint32 = 0x00000344
)

// IsCoreRISCV reports whether core (0 or 1) is currently executing in Hazard3
// RISC-V mode (true) or ARM Cortex-M33 mode (false) according to OTP.ARCHSEL_STATUS.
func IsCoreRISCV(core uint32) bool {
	switch core {
	case 0:
		return bool(otp.Otp.Archselstatus.GetCore0())
	case 1:
		return bool(otp.Otp.Archselstatus.GetCore1())
	default:
		return false
	}
}

func setCore1Architecture(riscv bool) bool {
	otp.Otp.Archsel.SetCore1(otp.RegisterArchselFieldCore1EnumType(riscv))
	DSB()

	psm.Psm.Frceon.SetProc1(true)
	psm.Psm.Frceoff.SetProc1(true)
	start := Micros()
	for psm.Psm.Done.GetProc1() {
		if Micros()-start > 100_000 {
			return false
		}
	}

	psm.Psm.Frceoff.SetProc1(false)
	start = Micros()
	for !psm.Psm.Done.GetProc1() {
		if Micros()-start > 100_000 {
			return false
		}
	}

	return IsCoreRISCV(1) == riscv
}

func ampFifoDrain() {
	for sio.Sio.Fifost.Load()&sio.RegisterFifostFieldVldMask != 0 {
		_ = sio.Sio.Fiford.Load()
	}
	sio.Sio.Fifost.Store(0xFF)
}

func ampFifoWriteTimeout(v, start, timeoutUs uint32) bool {
	for sio.Sio.Fifost.Load()&sio.RegisterFifostFieldRdyMask == 0 {
		if Micros()-start > timeoutUs {
			return false
		}
	}
	sio.Sio.Fifowr.Store(v)
	SendEvent()
	return true
}

func ampFifoReadTimeout(start, timeoutUs uint32) (uint32, bool) {
	for sio.Sio.Fifost.Load()&sio.RegisterFifostFieldVldMask == 0 {
		if Micros()-start > timeoutUs {
			return 0, false
		}
	}
	return sio.Sio.Fiford.Load(), true
}

func ampLaunchCore1FIFO(vec, sp, entry uint32) bool {
	const timeoutUs = 500_000
	cmds := [6]uint32{0, 0, 1, vec, sp, entry}
	seq := 0
	start := Micros()
	for seq < len(cmds) {
		if Micros()-start > timeoutUs {
			return false
		}
		cmd := cmds[seq]
		if cmd == 0 {
			ampFifoDrain()
			SendEvent()
		}
		if !ampFifoWriteTimeout(cmd, start, timeoutUs) {
			return false
		}
		resp, ok := ampFifoReadTimeout(start, timeoutUs)
		if !ok {
			return false
		}
		if resp == cmd {
			seq++
		} else {
			seq = 0
		}
	}
	return true
}

// ParseRISCVImageEntry scans the first 4 KB at flashBase for a PICOBIN
// 1BS_ENTRY_POINT item and returns (entryPC, initialSP, true) when found.
func ParseRISCVImageEntry(flashBase uintptr) (entryPC, initialSP uint32, ok bool) {
	for off := uintptr(0); off+20 <= 0x1000; off += 4 {
		w0 := volatile.LoadUint32((*uint32)(unsafe.Pointer(flashBase + off)))
		if w0 != picobinMarkerStart {
			continue
		}
		w2 := volatile.LoadUint32((*uint32)(unsafe.Pointer(flashBase + off + 8)))
		if w2 == picobinItemEntryPoint {
			entryPC = volatile.LoadUint32((*uint32)(unsafe.Pointer(flashBase + off + 12)))
			initialSP = volatile.LoadUint32((*uint32)(unsafe.Pointer(flashBase + off + 16)))
			return entryPC, initialSP, true
		}
	}
	return 0, 0, false
}

// LaunchCore1RISCV switches Core 1 into Hazard3 RISC-V mode via OTP.ARCHSEL +
// PSM warm reset and launches it at entryPC via the bootrom SIO FIFO protocol.
func LaunchCore1RISCV(entryPC, initialSP, trapVectors uint32) bool {
	if !setCore1Architecture(true) {
		return false
	}
	return ampLaunchCore1FIFO(trapVectors|1, initialSP, entryPC)
}

// LaunchCore1RISCVImage switches Core 1 into Hazard3 RISC-V mode and boots a
// standalone Hazard3 image linked at flashBase (reading _start and __stack_top
// from its embedded PICOBIN block when present).
func LaunchCore1RISCVImage(flashBase uintptr) bool {
	entryPC, initialSP, ok := ParseRISCVImageEntry(flashBase)
	if !ok {
		entryPC = uint32(flashBase)
		initialSP = 0x20080000
	}
	trapVectors := (uint32(flashBase) + 0xFF) &^ 0xFF
	return LaunchCore1RISCV(entryPC, initialSP, trapVectors|1)
}

// LaunchCore1ARM switches Core 1 into ARM Cortex-M33 mode via OTP.ARCHSEL +
// PSM warm reset and launches it via the bootrom SIO FIFO protocol.
func LaunchCore1ARM(vectorTable, initialSP, entryPC uint32) bool {
	if !setCore1Architecture(false) {
		return false
	}
	return ampLaunchCore1FIFO(vectorTable, initialSP, entryPC|1)
}

// LaunchCore1ARMImage switches Core 1 into ARM Cortex-M33 mode and boots a
// standalone Cortex-M33 image whose vector table starts at vectorTableAddr.
func LaunchCore1ARMImage(vectorTableAddr uintptr) bool {
	sp := volatile.LoadUint32((*uint32)(unsafe.Pointer(vectorTableAddr)))
	resetHandler := volatile.LoadUint32((*uint32)(unsafe.Pointer(vectorTableAddr + 4)))
	return LaunchCore1ARM(uint32(vectorTableAddr), sp, resetHandler)
}
