//go:build esp32s3 && !smp

package esp32s3

func startIPI()             {}
func handleIPI(core uint32) {}
