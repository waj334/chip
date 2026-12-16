//go:build imxrt1062 && psram

package imxrt1062

// Select external FlexSPI2 QSPI PSRAM (0x70000000) for the Go heap when built
// with -tags psram.
//
//sigo:define HEAP_REGION PSRAM

const autoInitPSRAM = true
