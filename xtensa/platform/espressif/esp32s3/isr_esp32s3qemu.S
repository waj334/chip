//go:build xtensa

// The ESP32S3QEMU variant has the chip's interrupt sources. Generated isr_
// files are picked by the exact CPU variant name, so this variant needs its
// own file; it reuses the generated ESP32S3 table rather than generating a
// second one (whose Go constants would collide with interrupts_esp32s3.go,
// which both variants build).
#include "isr_esp32s3.S"
