package cortexm

import "fmt"

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false

//sigo:extern currentLastExcReturn runtime.currentLastExcReturn
func currentLastExcReturn() uintptr

//sigo:extern currentLastRestorePSP runtime.currentLastRestorePSP
func currentLastRestorePSP() uintptr

//go:export hardfault runtime.hardfault
func hardfault(estack *exceptionFrame) {
	allowAllocFromInterrupt = false
	fmt.Printf("core=%d lastExcReturn=%#x\n", CoreID(), currentLastExcReturn())
	fmt.Printf("lastRestorePSP=%#x\n", currentLastRestorePSP())
	fmt.Println("---- STACK FRAME ----")
	estack.Dump()
	fmt.Println("---------------------")
	abort()
}
