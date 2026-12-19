package cortexm

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false

//sigo:extern currentLastExcReturn runtime.currentLastExcReturn
func currentLastExcReturn() uintptr

//sigo:extern currentLastRestorePSP runtime.currentLastRestorePSP
func currentLastRestorePSP() uintptr

//go:export hardfault runtime.hardfault
func hardfault(estack *exceptionFrame) {
	if recoverNilFault(&estack.basicExceptionFrame) {
		return
	}
	allowAllocFromInterrupt = false
	print("core=", CoreID(), " ")
	printHexLine("lastExcReturn=", currentLastExcReturn())
	printHexLine("lastRestorePSP=", currentLastRestorePSP())
	print("---- STACK FRAME ----\n")
	estack.Dump()
	print("---------------------\n")
	abort()
}
