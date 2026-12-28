package cortexm

import (
	"unsafe"
)

//sigo:extern main.main
func main()

//sigo:extern runtime.initgc
func initgc()

//sigo:extern runtime.startGC
func startGC()

//sigo:extern __libc_init_array
func __libc_init_array()

//sigo:extern __bss_start
var __bss_start byte

//sigo:extern __bss_end
var __bss_end byte

//sigo:extern __bss_size
var __bss_size byte

//sigo:extern __data_start
var __data_start byte

//sigo:extern __data_end
var __data_end byte

//sigo:extern __data_size
var __data_size byte

//sigo:extern __data_source
var __data_source byte

// preinit runs before initMemory. Use only for hardware setup that:
//   - depends on no globals (constants are fine)
//   - writes to no globals (only registers)
//
// Typical use: external memory bring-up so initMemory can run if .bss
// is in external RAM.
//
//sigo:export _preinit
//sigo:linkage weak
func preinit() {}

// postinit runs after initMemory but before initgc. Globals are valid
// at this point — both reading and writing. Use this for clock setup,
// peripheral source mux configuration, or anything else that benefits
// from .data/.bss being ready.
//
//sigo:export _postinit
//sigo:linkage weak
func postinit() {}

func initMemory() {
	dataStart := unsafe.Pointer(&__data_start)
	dataSource := unsafe.Pointer(&__data_source)
	dataSize := uintptr(unsafe.Pointer(&__data_size))

	bssStart := unsafe.Pointer(&__bss_start)
	bssSize := uintptr(unsafe.Pointer(&__bss_size))

	// Copy initialized globals from their flash LMA into RAM.
	memcpy(dataStart, dataSource, dataSize)

	// Zero uninitialized globals.
	memset(bssStart, 0, bssSize)
}

//sigo:interrupt _entry ResetHandler
//sigo:required _entry
func _entry() {
	DisableInterrupts()

	// Point VTOR at this image's vector table (e.g. when linked at a bootloader offset).
	initVTOR()

	// Make accesses near address 0 fault, if the build relies on that.
	initNilGuard()

	// Run pre-initialization code.
	preinit()

	// Initialize the global variables.
	initMemory()

	// Initialize the FPU if it was enabled during the build.
	initFPU()

	// Run post-initialization code.
	postinit()

	// Init the GC
	initgc()

	// Initialize all the global variables.
	__libc_init_array()

	go func() {
		// Start the garbage collector (no-op when built with -gc=none).
		startGC()

		// Run the main program.
		main()

		// Report a successful exit to the host, if the platform can.
		if ExitHook != nil {
			ExitHook(0)
		}

		// Stop if main returns.
		abort()
	}()

	// Start the SysTick counter.
	initSysTick()

	// Release secondary SMP cores into EntrySecondary if configured.
	startSecondaryCores()

	// Unmask interrupts and enter the scheduler; never return from ResetHandler
	// (bootloaders such as RP2040 enter ResetHandler with PRIMASK=1 and non-EXC_RETURN LR).
	EnableInterrupts(0)
	gosched()

	for {
		WFE()
		pollDebugStandalone()
		gosched()
	}
}
