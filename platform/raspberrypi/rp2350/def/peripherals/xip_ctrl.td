#ifndef _PERIPHERALS_XIP_CTRL_TD
#define _PERIPHERALS_XIP_CTRL_TD

include "base.td"

def XIP_CTRLPeripheral : PeripheralType<"XIP_CTRL", "QSPI flash execute-in-place block"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"EN_SECURE", 0, 1, ReadWrite, "When 1, enable the cache for Secure accesses. When enabled, Secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit. There is no cache-as-SRAM address window. Cache lines are allocated for SRAM-like use by individually pinning them, and keeping the cache enabled.">,
      Field<"EN_NONSECURE", 1, 1, ReadWrite, "When 1, enable the cache for Non-secure accesses. When enabled, Non-secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit.">,
      Field<"POWER_DOWN", 3, 1, ReadWrite, "When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN_SECURE and CTRL_EN_NONSECURE to 0, i.e. the cache cannot be enabled when powered down.">,
      Field<"NO_UNCACHED_SEC", 4, 1, ReadWrite, "When 1, Secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.">,
      Field<"NO_UNCACHED_NONSEC", 5, 1, ReadWrite, "When 1, Non-secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.">,
      Field<"NO_UNTRANSLATED_SEC", 6, 1, ReadWrite, "When 1, Secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.">,
      Field<"NO_UNTRANSLATED_NONSEC", 7, 1, ReadWrite, "When 1, Non-secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.">,
      Field<"MAINT_NONSEC", 8, 1, ReadWrite, "When 0, Non-secure accesses to the cache maintenance address window (addr[27] == 1, addr[26] == 0) will generate a bus error. When 1, Non-secure accesses can perform cache maintenance operations by writing to the cache maintenance address window. Cache maintenance operations may be used to corrupt Secure data by invalidating cache lines inappropriately, or map Secure content into a Non-secure region by pinning cache lines. Therefore this bit should generally be set to 0, unless Secure code is not using the cache. Care should also be taken to clear the cache data memory and tag memory before granting maintenance operations to Non-secure code.">,
      Field<"SPLIT_WAYS", 9, 1, ReadWrite, "When 1, route all cached+Secure accesses to way 0 of the cache, and route all cached+Non-secure accesses to way 1 of the cache. This partitions the cache into two half-sized direct-mapped regions, such that Non-secure code can not observe cache line state changes caused by Secure execution. A full cache flush is required when changing the value of SPLIT_WAYS. The flush should be performed whilst SPLIT_WAYS is 0, so that both cache ways are accessible for invalidation.">,
      Field<"WRITABLE_M0", 10, 1, ReadWrite, "If 1, enable writes to XIP memory window 0 (addresses 0x10000000 through 0x10ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 0. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.">,
      Field<"WRITABLE_M1", 11, 1, ReadWrite, "If 1, enable writes to XIP memory window 1 (addresses 0x11000000 through 0x11ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 1. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.">,
    ], "Cache control register. Read-only from a Non-secure context.">,
    Register<"STAT", 0x8, 32, [
      Field<"FIFO_EMPTY", 1, 1, Read, "When 1, indicates the XIP streaming FIFO is completely empty.">,
      Field<"FIFO_FULL", 2, 1, Read, "When 1, indicates the XIP streaming FIFO is completely full. The streaming FIFO is 2 entries deep, so the full and empty flag allow its level to be ascertained.">,
    ], "">,
    Register<"CTR_HIT", 0xc, 32, [
      Field<"CTR_HIT", 0, 32, ReadWriteOneToClear, "A 32 bit saturating counter that increments upon each cache hit, i.e. when an XIP access is serviced directly from cached data. Write any value to clear.">,
    ], "Cache Hit counter">,
    Register<"CTR_ACC", 0x10, 32, [
      Field<"CTR_ACC", 0, 32, ReadWriteOneToClear, "A 32 bit saturating counter that increments upon each XIP access, whether the cache is hit or not. This includes noncacheable accesses. Write any value to clear.">,
    ], "Cache Access counter">,
    Register<"STREAM_ADDR", 0x14, 32, [
      Field<"STREAM_ADDR", 2, 30, ReadWrite, "The address of the next word to be streamed from flash to the streaming FIFO. Increments automatically after each flash access. Write the initial access address here before starting a streaming read.">,
    ], "FIFO stream address">,
    Register<"STREAM_CTR", 0x18, 32, [
      Field<"STREAM_CTR", 0, 22, ReadWrite, "Write a nonzero value to start a streaming read. This will then progress in the background, using flash idle cycles to transfer a linear data block from flash to the streaming FIFO. Decrements automatically (1 at a time) as the stream progresses, and halts on reaching 0. Write 0 to halt an in-progress stream, and discard any in-flight read, so that a new stream can immediately be started (after draining the FIFO and reinitialising STREAM_ADDR)">,
    ], "FIFO stream control">,
    Register<"STREAM_FIFO", 0x1c, 32, [
      Field<"STREAM_FIFO", 0, 32, Read, "Streamed data is buffered here, for retrieval by the system DMA. This FIFO can also be accessed via the XIP_AUX slave, to avoid exposing the DMA to bus stalls caused by other XIP traffic.">,
    ], "FIFO stream data">,
  ];
}

class XIP_CTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, XIP_CTRLPeripheral>;
def XIP_CTRL : XIP_CTRLInstance<"XIP_CTRL", 0x400c8000>;

#endif // _PERIPHERALS_XIP_CTRL_TD
