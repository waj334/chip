package qspi

import (
	"sync"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/quadspi"
)

var driverState _state

type _state struct {
	mutex  sync.Mutex
	config Config

	data  []byte
	index int32 // bytes processed
	done  int32 // 0 = not done, 1 = done
	dir   int32 // 0 = none, 1 = read, 2 = write

	lastError error
}

//sigo:interrupt quadspiHandler QuadspiHandler
func quadspiHandler() {
	state := &driverState
	sr := quadspi.Quadspi.Sr
	fcr := &quadspi.Quadspi.Fcr
	cr := &quadspi.Quadspi.Cr

	if volatile.LoadInt32(&state.done) != 0 {
		// Stale interrupt — mask everything and bail.
		cr.SetFtie(false)
		cr.SetTcie(false)
		cr.SetSmie(false)
		cr.SetTeie(false)
		fcr.StoreBits(0x1B) // clear TOF | SMF | TCF | TEF
		return
	}

	dir := volatile.LoadInt32(&state.dir)
	data := state.data
	length := len(data)
	index := int(volatile.LoadInt32(&state.index))

	// FIFO service. FTF follows the live FIFO level, so read it from the
	// register on every pass rather than from the sr snapshot.
	if sr.GetFtf() {
		dr := (*uint8)(unsafe.Pointer(&quadspi.Quadspi.Dr))
		switch dir {
		case 2:
			// Indirect write: fill the FIFO while it has room.
			for index < length && quadspi.Quadspi.Sr.GetFtf() {
				volatile.StoreUint8(dr, data[index])
				index++
			}
			if index >= length {
				// Everything is queued; only TCF (or TEF) is left.
				cr.SetFtie(false)
			}
		case 1:
			// Indirect read: drain what has arrived. A read longer than the
			// FIFO stalls until it is drained.
			for index < length && quadspi.Quadspi.Sr.GetFlevel() != 0 {
				data[index] = volatile.LoadUint8(dr)
				index++
			}
		default:
			cr.SetFtie(false)
		}
		volatile.StoreInt32(&state.index, int32(index))
	}

	if sr.GetTcf() {
		// For indirect RX, TCF can arrive while the final bytes are still sitting
		// in the FIFO below/around the FIFO threshold. Drain them before done.
		if dir == 1 {
			for index < length && quadspi.Quadspi.Sr.GetFlevel() != 0 {
				// Perform byte reads.
				data[index] = volatile.LoadUint8((*uint8)(unsafe.Pointer(&quadspi.Quadspi.Dr)))
				index++
			}
			volatile.StoreInt32(&state.index, int32(index))
		}

		fcr.ClearCtcf()

		cr.SetFtie(false)
		cr.SetTcie(false)
		cr.SetTeie(false)

		volatile.StoreInt32(&state.done, 1)
	}

	// Errors.
	if sr.GetTef() {
		fcr.ClearCtef()
		state.lastError = ErrTransfer
		cr.SetFtie(false)
		cr.SetTcie(false)
		cr.SetSmie(false)
		cr.SetTeie(false)
		volatile.StoreInt32(&state.done, 1)
		return
	}

	// Terminal flags.
	if sr.GetTcf() {
		fcr.ClearCtcf()
		cr.SetFtie(false)
		cr.SetTcie(false)
		cr.SetTeie(false)
		volatile.StoreInt32(&state.done, 1)
	}

	if sr.GetSmf() {
		fcr.ClearCsmf()
		cr.SetSmie(false)
		cr.SetTeie(false)
		volatile.StoreInt32(&state.done, 1)
	}

	if sr.GetTof() {
		fcr.ClearCtof()
		// Memory-mapped idle timeout — informational; nobody's waiting.
	}
}
