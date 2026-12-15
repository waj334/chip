//go:build esp32s2

// The app's entry from the second-stage bootloader, which maps the flash
// segments but leaves the caches as the ROM set them. Configure them as
// ESP-IDF's default does, through the mask ROM: SRAM blocks 0 and 1 (the
// 16 KB below IRAM's origin) become an 8 KB instruction cache, which also
// serves DROM, and an 8 KB data cache (for PSRAM), both 4-way with 32-byte
// lines. Then enter _start, which resets the register windows the
// bootloader's call left. This code runs from SRAM, so it may change the
// instruction cache.

#define CACHE_MEMORY_ICACHE_LOW 1
#define CACHE_MEMORY_DCACHE_LOW 4
#define CACHE_SIZE_8KB          0
#define CACHE_4WAYS_ASSOC       0
#define CACHE_LINE_SIZE_32B     1

.section .iram1.esp32s2_start, "ax", @progbits
.literal_position
.literal .Lallocate_sram, Cache_Allocate_SRAM
.literal .Lsuspend_icache, Cache_Suspend_ICache
.literal .Lset_icache_mode, Cache_Set_ICache_Mode
.literal .Linvalidate_icache, Cache_Invalidate_ICache_All
.literal .Lresume_icache, Cache_Resume_ICache
.literal .Lset_dcache_mode, Cache_Set_DCache_Mode
.literal .Linvalidate_dcache, Cache_Invalidate_DCache_All
.literal .Lenable_dcache, Cache_Enable_DCache
.literal .Lstart, _start

.balign 4
.global _esp32s2_start
.type _esp32s2_start, @function
_esp32s2_start:
    entry a1, 32
    movi  a10, CACHE_MEMORY_ICACHE_LOW
    movi  a11, CACHE_MEMORY_DCACHE_LOW
    movi  a12, 0
    movi  a13, 0
    l32r  a8, .Lallocate_sram
    callx8 a8

    l32r  a8, .Lsuspend_icache
    callx8 a8
    movi  a10, CACHE_SIZE_8KB
    movi  a11, CACHE_4WAYS_ASSOC
    movi  a12, CACHE_LINE_SIZE_32B
    l32r  a8, .Lset_icache_mode
    callx8 a8
    l32r  a8, .Linvalidate_icache
    callx8 a8
    movi  a10, 0            // no autoload
    l32r  a8, .Lresume_icache
    callx8 a8

    movi  a10, CACHE_SIZE_8KB
    movi  a11, CACHE_4WAYS_ASSOC
    movi  a12, CACHE_LINE_SIZE_32B
    l32r  a8, .Lset_dcache_mode
    callx8 a8
    l32r  a8, .Linvalidate_dcache
    callx8 a8
    movi  a10, 0            // no autoload
    l32r  a8, .Lenable_dcache
    callx8 a8

    l32r  a8, .Lstart
    jx    a8
.size _esp32s2_start, .-_esp32s2_start
