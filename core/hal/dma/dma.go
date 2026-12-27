// Package dma defines the general-purpose DMA channel contract shared by
// platform DMA controllers.
package dma

import "unsafe"

// Channel controls a configured DMA channel or stream for address-to-address
// transfers. Platform HALs own hardware-specific configuration (request lines,
// word widths, increment modes, circular buffering) via their own Configure
// methods.
type Channel interface {
	// Start begins transferring count elements from src to dst using the
	// channel's last configuration.
	Start(dst, src unsafe.Pointer, count uint32)

	// Busy reports whether a transfer is currently in progress.
	Busy() bool

	// Remaining returns the number of elements left to transfer.
	Remaining() uint32

	// Err reports whether a bus or transfer error occurred on the last transfer.
	Err() bool

	// Wait yields until the active transfer completes.
	Wait()

	// Abort stops any active transfer and waits for the channel to become idle.
	Abort()
}
