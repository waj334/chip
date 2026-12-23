//go:build esp32 && !smp

package esp32

func startIPI()             {}
func handleIPI(core uint32) {}
