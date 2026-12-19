//go:build !(gdbstub && arm && cortexm && thumb2)

package cortexm

func pollDebugStandalone() {}

func debugIPI() {}

func debugInitCore() {}
