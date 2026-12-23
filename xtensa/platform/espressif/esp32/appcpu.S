//go:build xtensa && smp

// Core 1's entry. The ROM holds core 1 in a loop until
// ets_set_appcpu_boot_addr gives it an address, then calls it as a
// windowed function on its own boot stack. _lx_start_secondary sets up the
// core from scratch and never returns, so the ROM's register windows are
// dropped: mask interrupts, make the current window the only one, then
// pass core index 1 (ESP32's PRID is 0xABAB on core 1, not its index).

.section .iram1.esp32_start_cpu1, "ax", @progbits
.literal_position
.literal .Lstart_secondary, _lx_start_secondary

.balign 4
.global _esp32_start_cpu1
.type _esp32_start_cpu1, @function
_esp32_start_cpu1:
    rsil  a0, 15
    movi  a0, 0
    wsr   a0, windowbase
    rsync
    movi  a0, 1
    wsr   a0, windowstart
    rsync
    l32r  a3, .Lstart_secondary
    movi  a2, 1
    jx    a3
.size _esp32_start_cpu1, .-_esp32_start_cpu1
