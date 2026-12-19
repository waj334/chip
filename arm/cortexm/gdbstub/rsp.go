//go:build arm && cortexm && thumb2

package gdbstub

import "sync/atomic"

type rspAction uint8

const (
	rspActionNone rspAction = iota
	rspActionContinue
	rspActionStep
	rspActionDetach
)

const (
	rxRingSize  = 512
	rxRingMask  = rxRingSize - 1
	maxPktBytes = 528 // matches qSupported PacketSize=210 (0x210 = 528)
	maxMemChunk = 256
)

const hexChars = "0123456789abcdef"

var (
	rxRing [rxRingSize]byte
	rxHead atomic.Uint32
	rxTail atomic.Uint32

	pktBuf     [maxPktBytes]byte
	replyBuf   [maxPktBytes]byte
	wireTxBuf  [maxPktBytes + 8]byte
	memScratch [maxMemChunk]byte

	noAckMode bool
)

// OnRxPacket is called from the USB RX ISR when bytes arrive on the debug Bulk
// (or CDC) OUT endpoint.
func OnRxPacket(data []byte) {
	running := inTrap.Load() == 0
	head := rxHead.Load()
	tail := rxTail.Load()

	for i := 0; i < len(data); i++ {
		b := data[i]
		if running && b == 0x03 {
			RequestAsyncHalt()
			continue
		}
		if head-tail < rxRingSize {
			rxRing[head&rxRingMask] = b
			head++
		}
	}
	rxHead.Store(head)
}

// ResetSessionState resets RSP framing/ack state across USB bus resets.
func ResetSessionState() {
	noAckMode = false
	attached.Store(0)
	rxTail.Store(rxHead.Load())
}

func rxPopByteBlocking() byte {
	for {
		tail := rxTail.Load()
		head := rxHead.Load()
		if tail != head {
			b := rxRing[tail&rxRingMask]
			rxTail.Store(tail + 1)
			return b
		}
		pm := disableIRQs()
		if rxTail.Load() == rxHead.Load() {
			wfi()
		}
		restoreIRQs(pm)
	}
}

func hexVal(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func parseHexUint32(buf []byte) (val uint32, consumed int) {
	for consumed < len(buf) {
		n, ok := hexVal(buf[consumed])
		if !ok {
			break
		}
		val = (val << 4) | uint32(n)
		consumed++
	}
	return val, consumed
}

func parseLEHex32(buf []byte) (uint32, bool) {
	if len(buf) < 8 {
		return 0, false
	}
	var out uint32
	for i := 0; i < 4; i++ {
		hi, ok1 := hexVal(buf[i*2])
		lo, ok2 := hexVal(buf[i*2+1])
		if !ok1 || !ok2 {
			return 0, false
		}
		out |= uint32((hi<<4)|lo) << (uint(i) * 8)
	}
	return out, true
}

func appendLEHex32(dst []byte, v uint32) int {
	for i := 0; i < 4; i++ {
		b := byte(v >> (uint(i) * 8))
		dst[i*2] = hexChars[b>>4]
		dst[i*2+1] = hexChars[b&0xF]
	}
	return 8
}

func appendBEHex32Trim(dst []byte, v uint32) int {
	if v == 0 {
		dst[0] = '0'
		return 1
	}
	started := false
	n := 0
	for shift := 28; shift >= 0; shift -= 4 {
		nib := byte((v >> uint(shift)) & 0xF)
		if nib != 0 || started {
			started = true
			dst[n] = hexChars[nib]
			n++
		}
	}
	return n
}

func appendStr(dst []byte, s string) int {
	for i := 0; i < len(s); i++ {
		dst[i] = s[i]
	}
	return len(s)
}

func hasPrefix(buf []byte, prefix string) bool {
	if len(buf) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if buf[i] != prefix[i] {
			return false
		}
	}
	return true
}

func equalsStr(buf []byte, s string) bool {
	return len(buf) == len(s) && hasPrefix(buf, s)
}

func sendRawByte(b byte) {
	wireTxBuf[0] = b
	transportSendAll(wireTxBuf[:1])
}

func sendReply(payload []byte) {
	pos := 0
	wireTxBuf[pos] = '$'
	pos++
	var csum uint8
	for i := 0; i < len(payload); i++ {
		b := payload[i]
		csum += b
		wireTxBuf[pos] = b
		pos++
	}
	wireTxBuf[pos] = '#'
	wireTxBuf[pos+1] = hexChars[csum>>4]
	wireTxBuf[pos+2] = hexChars[csum&0xF]
	pos += 3
	transportSendAll(wireTxBuf[:pos])
}

func sendReplyStr(s string) {
	n := appendStr(replyBuf[:], s)
	sendReply(replyBuf[:n])
}

// sendStopReply reports stopCore's stop, naming its thread (core n is
// thread n+1) on a multi-core chip.
func sendStopReply() {
	st := &stops[stopCore]
	n := 0
	replyBuf[n] = 'T'
	replyBuf[n+1] = hexChars[(st.signal>>4)&0xF]
	replyBuf[n+2] = hexChars[st.signal&0xF]
	n += 3

	switch st.watchKind {
	case watchWrite:
		n += appendStr(replyBuf[n:], "watch:")
		n += appendBEHex32Trim(replyBuf[n:], st.watchAddr)
		replyBuf[n] = ';'
		n++
	case watchRead:
		n += appendStr(replyBuf[n:], "rwatch:")
		n += appendBEHex32Trim(replyBuf[n:], st.watchAddr)
		replyBuf[n] = ';'
		n++
	case watchAccess:
		n += appendStr(replyBuf[n:], "awatch:")
		n += appendBEHex32Trim(replyBuf[n:], st.watchAddr)
		replyBuf[n] = ';'
		n++
	default:
		if st.swBreak {
			n += appendStr(replyBuf[n:], "swbreak:;")
		} else if st.hwBreak {
			n += appendStr(replyBuf[n:], "hwbreak:;")
		}
	}
	if numCores > 1 {
		n += appendStr(replyBuf[n:], "thread:")
		n += appendBEHex32Trim(replyBuf[n:], stopCore+1)
		replyBuf[n] = ';'
		n++
	}

	if sp, ok := readGDBReg(stopCore, 13); ok {
		n += appendStr(replyBuf[n:], "0d:")
		n += appendLEHex32(replyBuf[n:], sp)
		replyBuf[n] = ';'
		n++
	}
	if lr, ok := readGDBReg(stopCore, 14); ok {
		n += appendStr(replyBuf[n:], "0e:")
		n += appendLEHex32(replyBuf[n:], lr)
		replyBuf[n] = ';'
		n++
	}
	if pc, ok := readGDBReg(stopCore, 15); ok {
		n += appendStr(replyBuf[n:], "0f:")
		n += appendLEHex32(replyBuf[n:], pc)
		replyBuf[n] = ';'
		n++
	}
	sendReply(replyBuf[:n])
}

func readRSPPacket() []byte {
	for {
		b := rxPopByteBlocking()
		if b == 0x03 {
			// Already halted; ignore stray Ctrl-C or re-report if not yet attached.
			continue
		}
		if b != '$' {
			continue
		}

		n := 0
		var csum uint8
		overflow := false
		restarted := false

		for {
			c := rxPopByteBlocking()
			if c == '$' {
				// Aborted frame; restart immediately from new '$'.
				n = 0
				csum = 0
				overflow = false
				continue
			}
			if c == '#' {
				break
			}
			csum += c
			if n < len(pktBuf) {
				pktBuf[n] = c
				n++
			} else {
				overflow = true
			}
		}
		if restarted {
			continue
		}

		c1 := rxPopByteBlocking()
		c2 := rxPopByteBlocking()
		hi, ok1 := hexVal(c1)
		lo, ok2 := hexVal(c2)
		if !ok1 || !ok2 || ((hi<<4)|lo) != csum {
			if !noAckMode {
				sendRawByte('-')
			}
			continue
		}
		if hasPrefix(pktBuf[:n], "qSupported") {
			// A fresh GDB handshake always starts with ACK mode enabled.
			noAckMode = false
		}
		if !noAckMode {
			sendRawByte('+')
		}
		if overflow {
			sendReplyStr("E01")
			continue
		}
		return pktBuf[:n]
	}
}

func rspCommandLoop() rspAction {
	for {
		pkt := readRSPPacket()
		if len(pkt) == 0 {
			sendReply(nil)
			continue
		}

		switch pkt[0] {
		case '?':
			attached.Store(1)
			sendStopReply()

		case 'q':
			handleQuery(pkt)

		case 'Q':
			if equalsStr(pkt, "QStartNoAckMode") {
				sendReplyStr("OK")
				noAckMode = true
			} else {
				sendReply(nil)
			}

		case 'H':
			// Hg<tid> picks the registers g, G, p and P use; Hc<tid> the core
			// c and s resume. 0 and -1 (any, all) keep the choice.
			if len(pkt) < 2 {
				sendReplyStr("E01")
				continue
			}
			if core, ok := parseThread(pkt[2:]); ok {
				if pkt[1] == 'g' {
					selCore = core
				} else {
					contCore = core
				}
			}
			sendReplyStr("OK")

		case 'T':
			if tid, used := parseHexUint32(pkt[1:]); used > 0 && tid > numCores {
				sendReplyStr("E01")
				continue
			}
			sendReplyStr("OK")

		case 'g':
			if !coreAvailable(selCore) {
				sendReplyStr("E01")
				continue
			}
			n := 0
			for r := 0; r <= regPSP; r++ {
				v, _ := readGDBReg(selCore, r)
				n += appendLEHex32(replyBuf[n:], v)
			}
			sendReply(replyBuf[:n])

		case 'G':
			hexData := pkt[1:]
			ok := true
			if !coreAvailable(selCore) {
				sendReplyStr("E01")
				continue
			}
			for r := 0; r < numGDBRegs && (r+1)*8 <= len(hexData); r++ {
				v, parsed := parseLEHex32(hexData[r*8 : (r+1)*8])
				if !parsed || !writeGDBReg(selCore, r, v) {
					ok = false
					break
				}
			}
			if ok {
				sendReplyStr("OK")
			} else {
				sendReplyStr("E01")
			}

		case 'p':
			regNum, used := parseHexUint32(pkt[1:])
			if used == 0 {
				sendReplyStr("E01")
				continue
			}
			if !coreAvailable(selCore) {
				sendReplyStr("E01")
				continue
			}
			v, ok := readGDBReg(selCore, int(regNum))
			if !ok {
				sendReplyStr("E01")
				continue
			}
			n := appendLEHex32(replyBuf[:], v)
			sendReply(replyBuf[:n])

		case 'P':
			regNum, used := parseHexUint32(pkt[1:])
			if used == 0 || 1+used >= len(pkt) || pkt[1+used] != '=' {
				sendReplyStr("E01")
				continue
			}
			v, ok := parseLEHex32(pkt[1+used+1:])
			if !ok || !coreAvailable(selCore) || !writeGDBReg(selCore, int(regNum), v) {
				sendReplyStr("E01")
				continue
			}
			sendReplyStr("OK")

		case 'm':
			handleMemRead(pkt[1:])

		case 'M':
			handleMemWriteHex(pkt[1:])

		case 'X':
			handleMemWriteBin(pkt[1:])

		case 'Z', 'z':
			handleBreakWatch(pkt[0] == 'Z', pkt[1:])

		case 'c', 'C':
			if pkt[0] == 'c' && len(pkt) > 1 {
				if addr, used := parseHexUint32(pkt[1:]); used > 0 && coreAvailable(contCore) {
					_ = writeGDBReg(contCore, 15, addr)
				}
			}
			attached.Store(1)
			return rspActionContinue

		case 's', 'S':
			if haltingDebugEnabled() {
				sendReplyStr(errHaltingDebug)
				break
			}
			if pkt[0] == 's' && len(pkt) > 1 {
				if addr, used := parseHexUint32(pkt[1:]); used > 0 && coreAvailable(contCore) {
					_ = writeGDBReg(contCore, 15, addr)
				}
			}
			attached.Store(1)
			stepCore = contCore
			return rspActionStep

		case 'v':
			if act := handleVPacket(pkt); act != rspActionNone {
				return act
			}

		case 'D':
			clearAllBreakpointsAndWatchpoints()
			attached.Store(0)
			sendReplyStr("OK")
			noAckMode = false
			return rspActionDetach

		case 'k':
			clearAllBreakpointsAndWatchpoints()
			attached.Store(0)
			noAckMode = false
			return rspActionDetach

		case 'R':
			systemReset()

		default:
			sendReply(nil)
		}
	}
}

func handleQuery(pkt []byte) {
	switch {
	case hasPrefix(pkt, "qSupported"):
		attached.Store(1)
		sendReplyStr("PacketSize=210;QStartNoAckMode+;swbreak+;hwbreak+")
	case equalsStr(pkt, "qC"):
		n := appendStr(replyBuf[:], "QC")
		n += appendBEHex32Trim(replyBuf[n:], stopCore+1)
		sendReply(replyBuf[:n])
	case equalsStr(pkt, "qfThreadInfo"):
		// A thread per core: core n is thread n+1.
		n := appendStr(replyBuf[:], "m1")
		for c := uint32(1); c < numCores; c++ {
			replyBuf[n] = ','
			n++
			n += appendBEHex32Trim(replyBuf[n:], c+1)
		}
		sendReply(replyBuf[:n])
	case equalsStr(pkt, "qsThreadInfo"):
		sendReplyStr("l")
	case hasPrefix(pkt, "qAttached"):
		sendReplyStr("1")
	case equalsStr(pkt, "qOffsets"):
		sendReply(nil)
	case hasPrefix(pkt, "qRcmd,"):
		// Support 'monitor reset' ("7265736574" in hex).
		cmdHex := pkt[6:]
		if hasPrefix(cmdHex, "7265736574") {
			sendReplyStr("OK")
			systemReset()
			return
		}
		sendReply(nil)
	default:
		sendReply(nil)
	}
}

func handleVPacket(pkt []byte) rspAction {
	if equalsStr(pkt, "vCont?") {
		sendReplyStr("vCont;c;C;s;S;t")
		return rspActionNone
	}
	if hasPrefix(pkt, "vCont;") {
		rest := pkt[6:]
		if len(rest) == 0 {
			sendReply(nil)
			return rspActionNone
		}
		switch rest[0] {
		case 's', 'S':
			if haltingDebugEnabled() {
				sendReplyStr(errHaltingDebug)
				return rspActionNone
			}
			attached.Store(1)
			// vCont;s:<tid>[;c]: step that thread's core; the other cores
			// stay parked.
			stepCore = contCore
			if _, tid, ok := cutByte(rest, ':'); ok {
				if end := indexByte(tid, ';'); end >= 0 {
					tid = tid[:end]
				}
				if core, ok := parseThread(tid); ok {
					stepCore = core
				}
			}
			return rspActionStep
		case 'c', 'C':
			attached.Store(1)
			return rspActionContinue
		case 't':
			sendStopReply()
			return rspActionNone
		}
	}
	if hasPrefix(pkt, "vKill") {
		clearAllBreakpointsAndWatchpoints()
		attached.Store(0)
		sendReplyStr("OK")
		noAckMode = false
		return rspActionDetach
	}
	sendReply(nil)
	return rspActionNone
}

// parseThread parses an RSP thread id: core n is thread n+1. ok is false for
// 0 and -1 (any, all) and for an id that names no core.
func parseThread(b []byte) (uint32, bool) {
	if len(b) == 0 || b[0] == '-' {
		return 0, false
	}
	tid, used := parseHexUint32(b)
	if used == 0 || tid == 0 || tid > numCores {
		return 0, false
	}
	return tid - 1, true
}

func indexByte(b []byte, c byte) int {
	for i := range b {
		if b[i] == c {
			return i
		}
	}
	return -1
}

func cutByte(b []byte, c byte) (before, after []byte, found bool) {
	if i := indexByte(b, c); i >= 0 {
		return b[:i], b[i+1:], true
	}
	return b, nil, false
}

func parseAddrLen(body []byte, sep byte) (addr, length uint32, rest []byte, ok bool) {
	a, n1 := parseHexUint32(body)
	if n1 == 0 || n1 >= len(body) || body[n1] != ',' {
		return 0, 0, nil, false
	}
	afterComma := body[n1+1:]
	l, n2 := parseHexUint32(afterComma)
	if n2 == 0 {
		return 0, 0, nil, false
	}
	if sep == 0 {
		return a, l, afterComma[n2:], true
	}
	if n2 >= len(afterComma) || afterComma[n2] != sep {
		return 0, 0, nil, false
	}
	return a, l, afterComma[n2+1:], true
}

func handleMemRead(body []byte) {
	addr, length, _, ok := parseAddrLen(body, 0)
	if !ok {
		sendReplyStr("E01")
		return
	}
	if length == 0 {
		sendReply(nil)
		return
	}
	if length > maxMemChunk {
		length = maxMemChunk
	}
	if !readMemorySafe(addr, memScratch[:length]) {
		sendReplyStr("E14")
		return
	}
	for i := uint32(0); i < length; i++ {
		b := memScratch[i]
		replyBuf[i*2] = hexChars[b>>4]
		replyBuf[i*2+1] = hexChars[b&0xF]
	}
	sendReply(replyBuf[:length*2])
}

func handleMemWriteHex(body []byte) {
	addr, length, hexBytes, ok := parseAddrLen(body, ':')
	if !ok || length > maxMemChunk || uint32(len(hexBytes)) < length*2 {
		sendReplyStr("E01")
		return
	}
	if length == 0 {
		sendReplyStr("OK")
		return
	}
	for i := uint32(0); i < length; i++ {
		hi, ok1 := hexVal(hexBytes[i*2])
		lo, ok2 := hexVal(hexBytes[i*2+1])
		if !ok1 || !ok2 {
			sendReplyStr("E01")
			return
		}
		memScratch[i] = (hi << 4) | lo
	}
	if !writeMemorySafe(addr, memScratch[:length]) {
		sendReplyStr("E14")
		return
	}
	sendReplyStr("OK")
}

func handleMemWriteBin(body []byte) {
	addr, length, binBytes, ok := parseAddrLen(body, ':')
	if !ok || length > maxMemChunk {
		sendReplyStr("E01")
		return
	}
	if length == 0 {
		sendReplyStr("OK")
		return
	}
	out := uint32(0)
	for i := 0; i < len(binBytes) && out < length; i++ {
		b := binBytes[i]
		if b == 0x7d {
			i++
			if i >= len(binBytes) {
				sendReplyStr("E01")
				return
			}
			b = binBytes[i] ^ 0x20
		}
		memScratch[out] = b
		out++
	}
	if out != length {
		sendReplyStr("E01")
		return
	}
	if !writeMemorySafe(addr, memScratch[:length]) {
		sendReplyStr("E14")
		return
	}
	sendReplyStr("OK")
}

// errHaltingDebug refuses breakpoints, watchpoints and steps while another
// debugger holds halting debug: GDB shows the text after "E.".
const errHaltingDebug = "E.halting debug is enabled (DHCSR.C_DEBUGEN, held by a probe or, on a Teensy 4.x, its bootloader chip), so breakpoints and steps would halt the core instead of entering the stub"

// haltingDebugEnabled reports whether a debugger holds DHCSR.C_DEBUGEN. Debug
// events then halt the core rather than enter DebugMonitor; on a Teensy 4.x
// the MKL02 bootloader chip holds it and takes a halt as a request to reboot
// into HalfKay.
func haltingDebugEnabled() bool {
	return (mmioLoad32(regDHCSR) & dhcsrDebugEn) != 0
}

func handleBreakWatch(insert bool, body []byte) {
	if len(body) < 3 || body[1] != ',' {
		sendReplyStr("E01")
		return
	}
	btype := body[0]
	addr, kindOrLen, _, ok := parseAddrLen(body[2:], 0)
	if !ok {
		sendReplyStr("E01")
		return
	}

	if insert && btype >= '0' && btype <= '4' && haltingDebugEnabled() {
		sendReplyStr(errHaltingDebug)
		return
	}

	var success bool
	switch btype {
	case '0':
		if insert {
			success = insertSWBreakpoint(addr)
		} else {
			success = removeSWBreakpoint(addr)
		}
	case '1':
		if insert {
			success = insertHWBreakpoint(addr)
		} else {
			success = removeHWBreakpoint(addr)
		}
	case '2':
		if insert {
			success = insertWatchpoint(addr, kindOrLen, watchWrite)
		} else {
			success = removeWatchpoint(addr, kindOrLen, watchWrite)
		}
	case '3':
		if insert {
			success = insertWatchpoint(addr, kindOrLen, watchRead)
		} else {
			success = removeWatchpoint(addr, kindOrLen, watchRead)
		}
	case '4':
		if insert {
			success = insertWatchpoint(addr, kindOrLen, watchAccess)
		} else {
			success = removeWatchpoint(addr, kindOrLen, watchAccess)
		}
	default:
		// Unsupported breakpoint type: return empty packet per RSP spec.
		sendReply(nil)
		return
	}

	if success {
		sendReplyStr("OK")
	} else {
		sendReplyStr("E01")
	}
}
