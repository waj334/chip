package cortexm

// Fault dumps print with the runtime's print builtins rather than fmt, so a
// program that never formats text does not carry fmt just for its fault
// handler.

const hexDigits = "0123456789abcdef"

// printHexLine prints label followed by v as 0x-prefixed hexadecimal and a
// newline.
func printHexLine(label string, v uintptr) {
	var buf [2 + 2*8]byte
	buf[0], buf[1] = '0', 'x'
	n := 2
	started := false
	for shift := 28; shift >= 0; shift -= 4 {
		d := (v >> uint(shift)) & 0xF
		if d != 0 || started || shift == 0 {
			started = true
			buf[n] = hexDigits[d]
			n++
		}
	}
	print(label, string(buf[:n]), "\n")
}
