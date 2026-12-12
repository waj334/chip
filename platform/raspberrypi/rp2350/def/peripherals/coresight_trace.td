#ifndef _PERIPHERALS_CORESIGHT_TRACE_TD
#define _PERIPHERALS_CORESIGHT_TRACE_TD

include "base.td"

def CORESIGHT_TRACEPeripheral : PeripheralType<"CORESIGHT_TRACE", "Coresight block - RP specific registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL_STATUS", 0x0, 32, [
      Field<"TRACE_CAPTURE_FIFO_FLUSH", 0, 1, ReadWrite, "Set to 1 to continuously hold the trace FIFO in a flushed state and prevent overflow. Before clearing this flag, configure and start a DMA channel with the correct DREQ for the TRACE_CAPTURE_FIFO register. Clear this flag to begin sampling trace data, and set once again once the trace capture buffer is full. You must configure the TPIU in order to generate trace packets to be captured, as well as components like the ETM further upstream to generate the event stream propagated to the TPIU.">,
      Field<"TRACE_CAPTURE_FIFO_OVERFLOW", 1, 1, ReadWrite, "This status flag is set high when trace data has been dropped due to the FIFO being full at the point trace data was sampled. Write 1 to acknowledge and clear the bit.">,
    ], "Control and status register">,
    Register<"TRACE_CAPTURE_FIFO", 0x4, 32, [
      Field<"RDATA", 0, 32, ReadClear, "Read from an 8 x 32-bit FIFO containing trace data captured from the TPIU. Hardware pushes to the FIFO on rising edges of clk_sys, when either of the following is true: * TPIU TRACECTL output is low (normal trace data) * TPIU TRACETCL output is high, and TPIU TRACEDATA0 and TRACEDATA1 are both low (trigger packet) These conditions are in accordance with Arm Coresight Architecture Spec v3.0 section D3.3.3: Decoding requirements for Trace Capture Devices The data captured into the FIFO is the full 32-bit TRACEDATA bus output by the TPIU. Note that the TPIU is a DDR output at half of clk_sys, therefore this interface can capture the full 32-bit TPIU DDR output bandwidth as it samples once per active edge of the TPIU output clock.">,
    ], "FIFO for trace data captured from the TPIU">,
  ];
}

class CORESIGHT_TRACEInstance<string Name, int Base> : PeripheralInstance<Name, Base, CORESIGHT_TRACEPeripheral>;
def CORESIGHT_TRACE : CORESIGHT_TRACEInstance<"CORESIGHT_TRACE", 0x50700000>;

#endif // _PERIPHERALS_CORESIGHT_TRACE_TD
