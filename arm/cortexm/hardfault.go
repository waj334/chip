package cortexm

import "fmt"

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false

//go:export hardfault runtime.hardfault
func hardfault(estack *exceptionFrame) {
	allowAllocFromInterrupt = false
	fmt.Printf("lastExcReturn=%#x\n", lastExcReturn)
	fmt.Printf("lastRestorePSP=%#x\n", lastRestorePSP)
	fmt.Println("---- STACK FRAME ----")
	estack.Dump()
	fmt.Println("---------------------")
	abort()
}
