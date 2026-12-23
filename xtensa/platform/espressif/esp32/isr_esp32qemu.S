//go:build xtensa

// The ESP32QEMU variant shares the chip's interrupt sources. Generated isr_
// files are picked by the exact CPU variant name, so this variant includes
// the generated ESP32 table.
#include "isr_esp32.S"
