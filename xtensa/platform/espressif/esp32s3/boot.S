// The app's entry from the second-stage bootloader. The bootloader maps the
// flash segments but leaves the instruction cache disabled (ESP-IDF's
// call_start_cpu0 enables it from IRAM), so code at IROM cannot run yet.
// Configure and enable it (16 KB, 8 ways, 32-byte lines, as ESP-IDF does)
// through the mask ROM, then enter _start, which resets the register
// windows the bootloader's call left.

.section .iram1.esp32s3_start, "ax", @progbits
.literal_position
.literal .Lconfig_icache, rom_config_instruction_cache_mode
.literal .Lenable_icache, Cache_Enable_ICache
.literal .Lstart, _start

.balign 4
.global _esp32s3_start
.type _esp32s3_start, @function
_esp32s3_start:
    entry a1, 32
    movi  a10, 1
    slli  a10, a10, 14      // 16 KB
    movi  a11, 8
    movi  a12, 32
    l32r  a8, .Lconfig_icache
    callx8 a8
    movi  a10, 0            // no autoload
    l32r  a8, .Lenable_icache
    callx8 a8
    l32r  a8, .Lstart
    jx    a8
.size _esp32s3_start, .-_esp32s3_start
