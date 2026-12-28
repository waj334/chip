package lx

import "unsafe"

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

//sigo:extern __bss_size
var __bss_size byte

//sigo:extern __data_start
var __data_start byte

//sigo:extern __data_size
var __data_size byte

//sigo:extern __data_source
var __data_source byte

// preinit runs before initMemory. Use only for hardware setup that depends
// on no globals and writes to no globals (only registers).
//
//sigo:export _preinit
//sigo:linkage weak
func preinit() {}

// postinit runs after initMemory but before initgc, with globals valid. Use
// it for clock setup and similar.
//
//sigo:export _postinit
//sigo:linkage weak
func postinit() {}

// startTimer starts the platform's scheduler tick, which calls Tick every
// millisecond. Platforms override it.
//
//sigo:export _lx_start_timer
//sigo:linkage weak
func startTimer() {}

func initMemory() {
	dataStart := unsafe.Pointer(&__data_start)
	dataSource := unsafe.Pointer(&__data_source)
	dataSize := uintptr(unsafe.Pointer(&__data_size))

	// Copy initialized globals from their load address when they differ
	// (an image that runs from RAM loads .data in place).
	if dataStart != dataSource {
		memcpy(dataStart, dataSource, dataSize)
	}

	// Zero uninitialized globals.
	memset(unsafe.Pointer(&__bss_start), 0, uintptr(unsafe.Pointer(&__bss_size)))
}

// entry is called by _start (start.S) with the stack, VECBASE and register windows set and
// interrupts masked.
//
//sigo:export _lx_entry
//sigo:required _lx_entry
func entry() {
	preinit()
	initMemory()
	postinit()
	initgc()

	// Run package initializers.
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

	startTimer()
	startSecondaryCores()

	// Unmask interrupts and enter the scheduler. This boot context is never
	// resumed once a goroutine runs.
	EnableInterrupts(0)
	gosched()

	for {
		waitForEvent()
		gosched()
	}
}
