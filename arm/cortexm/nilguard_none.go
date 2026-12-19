//go:build !nilguard || !armv7m

package cortexm

func initNilGuard() {}

func recoverNilFault(*basicExceptionFrame) bool { return false }
