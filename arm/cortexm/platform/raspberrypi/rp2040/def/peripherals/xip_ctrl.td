#ifndef _PERIPHERALS_XIP_CTRL_TD
#define _PERIPHERALS_XIP_CTRL_TD

include "base.td"

def XIP_CTRLPeripheral : PeripheralType<"XIP_CTRL", "QSPI flash execute-in-place block"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "When 1, enable the cache. When the cache is disabled, all XIP accesses will go straight to the flash, without querying the cache. When enabled, cacheable XIP accesses will query the cache, and the flash will not be accessed if the tag matches and the valid bit is set. If the cache is enabled, cache-as-SRAM accesses have no effect on the cache data RAM, and will produce a bus error response.">,
      Field<"ERR_BADWRITE", 1, 1, ReadWrite, "When 1, writes to any alias other than 0x0 (caching, allocating) will produce a bus fault. When 0, these writes are silently ignored. In either case, writes to the 0x0 alias will deallocate on tag match, as usual.">,
      Field<"POWER_DOWN", 3, 1, ReadWrite, "When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN to 0, i.e. the cache cannot be enabled when powered down. Cache-as-SRAM accesses will produce a bus error response when the cache is powered down.">,
    ], "Cache control">,
    Register<"FLUSH", 0x4, 32, [
      Field<"FLUSH", 0, 1, ReadWriteOneToClear, "Write 1 to flush the cache. This clears the tag memory, but the data memory retains its contents. (This means cache-as-SRAM contents is not affected by flush or reset.) Reading will hold the bus (stall the processor) until the flush completes. Alternatively STAT can be polled until completion.">,
    ], "Cache Flush control">,
    Register<"STAT", 0x8, 32, [
      Field<"FLUSH_READY", 0, 1, Read, "Reads as 0 while a cache flush is in progress, and 1 otherwise. The cache is flushed whenever the XIP block is reset, and also when requested via the FLUSH register.">,
      Field<"FIFO_EMPTY", 1, 1, Read, "When 1, indicates the XIP streaming FIFO is completely empty.">,
      Field<"FIFO_FULL", 2, 1, Read, "When 1, indicates the XIP streaming FIFO is completely full. The streaming FIFO is 2 entries deep, so the full and empty flag allow its level to be ascertained.">,
    ], "Cache Status">,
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
def XIP_CTRL : XIP_CTRLInstance<"XIP_CTRL", 0x14000000>;

#endif // _PERIPHERALS_XIP_CTRL_TD
