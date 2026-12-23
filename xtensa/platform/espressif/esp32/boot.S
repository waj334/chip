//go:build xtensa

// The app's entry from the second-stage bootloader. The ESP32 bootloader
// leaves core 0's flash cache enabled and jumps here from IRAM; jump to
// _start, which resets the register windows and enters the runtime.

.section .iram1.esp32_start, "ax", @progbits
.literal_position
.literal .Lstart, _start

.balign 4
.global _esp32_start
.type _esp32_start, @function
_esp32_start:
    l32r  a8, .Lstart
    jx    a8
.size _esp32_start, .-_esp32_start
