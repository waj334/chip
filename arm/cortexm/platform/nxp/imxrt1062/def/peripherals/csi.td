#ifndef _PERIPHERALS_CSI_TD
#define _PERIPHERALS_CSI_TD

include "base.td"

def CSIPeripheral : PeripheralType<"CSI", "CSI"> {
  let accessWidth = 32;
  let registers = [
    Register<"CSICR1", 0x0, 32, [
      Field<"PIXEL_BIT", 0, 1, ReadWrite, "Pixel Bit", [
        Enum<"PIXEL_BIT_0", 0, "8-bit data for each pixel">,
        Enum<"PIXEL_BIT_1", 1, "10-bit data for each pixel">,
      ]>,
      Field<"REDGE", 1, 1, ReadWrite, "Valid Pixel Clock Edge Select", [
        Enum<"REDGE_0", 0, "Pixel data is latched at the falling edge of CSI_PIXCLK">,
        Enum<"REDGE_1", 1, "Pixel data is latched at the rising edge of CSI_PIXCLK">,
      ]>,
      Field<"INV_PCLK", 2, 1, ReadWrite, "Invert Pixel Clock Input", [
        Enum<"INV_PCLK_0", 0, "CSI_PIXCLK is directly applied to internal circuitry">,
        Enum<"INV_PCLK_1", 1, "CSI_PIXCLK is inverted before applied to internal circuitry">,
      ]>,
      Field<"INV_DATA", 3, 1, ReadWrite, "Invert Data Input. This bit enables or disables internal inverters on the data lines.", [
        Enum<"INV_DATA_0", 0, "CSI_D[7:0] data lines are directly applied to internal circuitry">,
        Enum<"INV_DATA_1", 1, "CSI_D[7:0] data lines are inverted before applied to internal circuitry">,
      ]>,
      Field<"GCLK_MODE", 4, 1, ReadWrite, "Gated Clock Mode Enable", [
        Enum<"GCLK_MODE_0", 0, "Non-gated clock mode. All incoming pixel clocks are valid. HSYNC is ignored.">,
        Enum<"GCLK_MODE_1", 1, "Gated clock mode. Pixel clock signal is valid only when HSYNC is active.">,
      ]>,
      Field<"CLR_RXFIFO", 5, 1, ReadWrite, "Asynchronous RXFIFO Clear">,
      Field<"CLR_STATFIFO", 6, 1, ReadWrite, "Asynchronous STATFIFO Clear">,
      Field<"PACK_DIR", 7, 1, ReadWrite, "Data Packing Direction", [
        Enum<"PACK_DIR_0", 0, "Pack from LSB first. For image data, 0x11, 0x22, 0x33, 0x44, it will appear as 0x44332211 in RX FIFO. For stat data, 0xAAAA, 0xBBBB, it will appear as 0xBBBBAAAA in STAT FIFO.">,
        Enum<"PACK_DIR_1", 1, "Pack from MSB first. For image data, 0x11, 0x22, 0x33, 0x44, it will appear as 0x11223344 in RX FIFO. For stat data, 0xAAAA, 0xBBBB, it will appear as 0xAAAABBBB in STAT FIFO.">,
      ]>,
      Field<"FCC", 8, 1, ReadWrite, "FIFO Clear Control", [
        Enum<"FCC_0", 0, "Asynchronous FIFO clear is selected.">,
        Enum<"FCC_1", 1, "Synchronous FIFO clear is selected.">,
      ]>,
      Field<"CCIR_EN", 10, 1, ReadWrite, "CCIR656 Interface Enable", [
        Enum<"CCIR_EN_0", 0, "Traditional interface is selected. Timing interface logic is used to latch data.">,
        Enum<"CCIR_EN_1", 1, "CCIR656 interface is selected.">,
      ]>,
      Field<"HSYNC_POL", 11, 1, ReadWrite, "HSYNC Polarity Select", [
        Enum<"HSYNC_POL_0", 0, "HSYNC is active low">,
        Enum<"HSYNC_POL_1", 1, "HSYNC is active high">,
      ]>,
      Field<"SOF_INTEN", 16, 1, ReadWrite, "Start Of Frame (SOF) Interrupt Enable. This bit enables the SOF interrupt.", [
        Enum<"SOF_INTEN_0", 0, "SOF interrupt disable">,
        Enum<"SOF_INTEN_1", 1, "SOF interrupt enable">,
      ]>,
      Field<"SOF_POL", 17, 1, ReadWrite, "SOF Interrupt Polarity. This bit controls the condition that generates an SOF interrupt.", [
        Enum<"SOF_POL_0", 0, "SOF interrupt is generated on SOF falling edge">,
        Enum<"SOF_POL_1", 1, "SOF interrupt is generated on SOF rising edge">,
      ]>,
      Field<"RXFF_INTEN", 18, 1, ReadWrite, "RxFIFO Full Interrupt Enable. This bit enables the RxFIFO full interrupt.", [
        Enum<"RXFF_INTEN_0", 0, "RxFIFO full interrupt disable">,
        Enum<"RXFF_INTEN_1", 1, "RxFIFO full interrupt enable">,
      ]>,
      Field<"FB1_DMA_DONE_INTEN", 19, 1, ReadWrite, "Frame Buffer1 DMA Transfer Done Interrupt Enable", [
        Enum<"FB1_DMA_DONE_INTEN_0", 0, "Frame Buffer1 DMA Transfer Done interrupt disable">,
        Enum<"FB1_DMA_DONE_INTEN_1", 1, "Frame Buffer1 DMA Transfer Done interrupt enable">,
      ]>,
      Field<"FB2_DMA_DONE_INTEN", 20, 1, ReadWrite, "Frame Buffer2 DMA Transfer Done Interrupt Enable", [
        Enum<"FB2_DMA_DONE_INTEN_0", 0, "Frame Buffer2 DMA Transfer Done interrupt disable">,
        Enum<"FB2_DMA_DONE_INTEN_1", 1, "Frame Buffer2 DMA Transfer Done interrupt enable">,
      ]>,
      Field<"STATFF_INTEN", 21, 1, ReadWrite, "STATFIFO Full Interrupt Enable. This bit enables the STAT FIFO interrupt.", [
        Enum<"STATFF_INTEN_0", 0, "STATFIFO full interrupt disable">,
        Enum<"STATFF_INTEN_1", 1, "STATFIFO full interrupt enable">,
      ]>,
      Field<"SFF_DMA_DONE_INTEN", 22, 1, ReadWrite, "STATFIFO DMA Transfer Done Interrupt Enable", [
        Enum<"SFF_DMA_DONE_INTEN_0", 0, "STATFIFO DMA Transfer Done interrupt disable">,
        Enum<"SFF_DMA_DONE_INTEN_1", 1, "STATFIFO DMA Transfer Done interrupt enable">,
      ]>,
      Field<"RF_OR_INTEN", 24, 1, ReadWrite, "RxFIFO Overrun Interrupt Enable. This bit enables the RX FIFO overrun interrupt.", [
        Enum<"RF_OR_INTEN_0", 0, "RxFIFO overrun interrupt is disabled">,
        Enum<"RF_OR_INTEN_1", 1, "RxFIFO overrun interrupt is enabled">,
      ]>,
      Field<"SF_OR_INTEN", 25, 1, ReadWrite, "STAT FIFO Overrun Interrupt Enable. This bit enables the STATFIFO overrun interrupt.", [
        Enum<"SF_OR_INTEN_0", 0, "STATFIFO overrun interrupt is disabled">,
        Enum<"SF_OR_INTEN_1", 1, "STATFIFO overrun interrupt is enabled">,
      ]>,
      Field<"COF_INT_EN", 26, 1, ReadWrite, "Change Of Image Field (COF) Interrupt Enable", [
        Enum<"COF_INT_EN_0", 0, "COF interrupt is disabled">,
        Enum<"COF_INT_EN_1", 1, "COF interrupt is enabled">,
      ]>,
      Field<"CCIR_MODE", 27, 1, ReadWrite, "CCIR Mode Select", [
        Enum<"CCIR_MODE_0", 0, "Progressive mode is selected">,
        Enum<"CCIR_MODE_1", 1, "Interlace mode is selected">,
      ]>,
      Field<"PRP_IF_EN", 28, 1, ReadWrite, "CSI-PrP Interface Enable", [
        Enum<"PrP_IF_EN_0", 0, "CSI to PrP bus is disabled">,
        Enum<"PrP_IF_EN_1", 1, "CSI to PrP bus is enabled">,
      ]>,
      Field<"EOF_INT_EN", 29, 1, ReadWrite, "End-of-Frame Interrupt Enable. This bit enables and disables the EOF interrupt.", [
        Enum<"EOF_INT_EN_0", 0, "EOF interrupt is disabled.">,
        Enum<"EOF_INT_EN_1", 1, "EOF interrupt is generated when RX count value is reached.">,
      ]>,
      Field<"EXT_VSYNC", 30, 1, ReadWrite, "External VSYNC Enable", [
        Enum<"EXT_VSYNC_0", 0, "Internal VSYNC mode">,
        Enum<"EXT_VSYNC_1", 1, "External VSYNC mode">,
      ]>,
      Field<"SWAP16_EN", 31, 1, ReadWrite, "SWAP 16-Bit Enable", [
        Enum<"SWAP16_EN_0", 0, "Disable swapping">,
        Enum<"SWAP16_EN_1", 1, "Enable swapping">,
      ]>,
    ], "CSI Control Register 1">,
    Register<"CSICR2", 0x4, 32, [
      Field<"HSC", 0, 8, ReadWrite, "Horizontal Skip Count">,
      Field<"VSC", 8, 8, ReadWrite, "Vertical Skip Count. Contains the number of rows to skip. SCE must be 1, otherwise VSC is ignored.">,
      Field<"LVRM", 16, 3, ReadWrite, "Live View Resolution Mode. Selects the grid size used for live view resolution.", [
        Enum<"LVRM_0", 0, "512 x 384">,
        Enum<"LVRM_1", 1, "448 x 336">,
        Enum<"LVRM_2", 2, "384 x 288">,
        Enum<"LVRM_3", 3, "384 x 256">,
        Enum<"LVRM_4", 4, "320 x 240">,
        Enum<"LVRM_5", 5, "288 x 216">,
        Enum<"LVRM_6", 6, "400 x 300">,
      ]>,
      Field<"BTS", 19, 2, ReadWrite, "Bayer Tile Start. Controls the Bayer pattern starting point.", [
        Enum<"BTS_0", 0, "GR">,
        Enum<"BTS_1", 1, "RG">,
        Enum<"BTS_2", 2, "BG">,
        Enum<"BTS_3", 3, "GB">,
      ]>,
      Field<"SCE", 23, 1, ReadWrite, "Skip Count Enable. Enables or disables the skip count feature.", [
        Enum<"SCE_0", 0, "Skip count disable">,
        Enum<"SCE_1", 1, "Skip count enable">,
      ]>,
      Field<"AFS", 24, 2, ReadWrite, "Auto Focus Spread. Selects which green pixels are used for auto-focus.", [
        Enum<"AFS_0", 0, "Abs Diff on consecutive green pixels">,
        Enum<"AFS_1", 1, "Abs Diff on every third green pixels">,
      ]>,
      Field<"DRM", 26, 1, ReadWrite, "Double Resolution Mode. Controls size of statistics grid.", [
        Enum<"DRM_0", 0, "Stats grid of 8 x 6">,
        Enum<"DRM_1", 1, "Stats grid of 8 x 12">,
      ]>,
      Field<"DMA_BURST_TYPE_SFF", 28, 2, ReadWrite, "Burst Type of DMA Transfer from STATFIFO. Selects the burst type of DMA transfer from STATFIFO.", [
        Enum<"DMA_BURST_TYPE_SFF_1", 1, "INCR4">,
        Enum<"DMA_BURST_TYPE_SFF_3", 3, "INCR16">,
      ]>,
      Field<"DMA_BURST_TYPE_RFF", 30, 2, ReadWrite, "Burst Type of DMA Transfer from RxFIFO. Selects the burst type of DMA transfer from RxFIFO.", [
        Enum<"DMA_BURST_TYPE_RFF_1", 1, "INCR4">,
        Enum<"DMA_BURST_TYPE_RFF_3", 3, "INCR16">,
      ]>,
    ], "CSI Control Register 2">,
    Register<"CSICR3", 0x8, 32, [
      Field<"ECC_AUTO_EN", 0, 1, ReadWrite, "Automatic Error Correction Enable", [
        Enum<"ECC_AUTO_EN_0", 0, "Auto Error correction is disabled.">,
        Enum<"ECC_AUTO_EN_1", 1, "Auto Error correction is enabled.">,
      ]>,
      Field<"ECC_INT_EN", 1, 1, ReadWrite, "Error Detection Interrupt Enable", [
        Enum<"ECC_INT_EN_0", 0, "No interrupt is generated when error is detected. Only the status bit ECC_INT is set.">,
        Enum<"ECC_INT_EN_1", 1, "Interrupt is generated when error is detected.">,
      ]>,
      Field<"ZERO_PACK_EN", 2, 1, ReadWrite, "Dummy Zero Packing Enable", [
        Enum<"ZERO_PACK_EN_0", 0, "Zero packing disabled">,
        Enum<"ZERO_PACK_EN_1", 1, "Zero packing enabled">,
      ]>,
      Field<"TWO_8BIT_SENSOR", 3, 1, ReadWrite, "Two 8-bit Sensor Mode", [
        Enum<"TWO_8BIT_SENSOR_0", 0, "Only one sensor is connected.">,
        Enum<"TWO_8BIT_SENSOR_1", 1, "Two 8-bit sensors are connected or one 16-bit sensor is connected.">,
      ]>,
      Field<"RXFF_LEVEL", 4, 3, ReadWrite, "RxFIFO Full Level", [
        Enum<"RxFF_LEVEL_0", 0, "4 Double words">,
        Enum<"RxFF_LEVEL_1", 1, "8 Double words">,
        Enum<"RxFF_LEVEL_2", 2, "16 Double words">,
        Enum<"RxFF_LEVEL_3", 3, "24 Double words">,
        Enum<"RxFF_LEVEL_4", 4, "32 Double words">,
        Enum<"RxFF_LEVEL_5", 5, "48 Double words">,
        Enum<"RxFF_LEVEL_6", 6, "64 Double words">,
        Enum<"RxFF_LEVEL_7", 7, "96 Double words">,
      ]>,
      Field<"HRESP_ERR_EN", 7, 1, ReadWrite, "Hresponse Error Enable. This bit enables the hresponse error interrupt.", [
        Enum<"HRESP_ERR_EN_0", 0, "Disable hresponse error interrupt">,
        Enum<"HRESP_ERR_EN_1", 1, "Enable hresponse error interrupt">,
      ]>,
      Field<"STATFF_LEVEL", 8, 3, ReadWrite, "STATFIFO Full Level", [
        Enum<"STATFF_LEVEL_0", 0, "4 Double words">,
        Enum<"STATFF_LEVEL_1", 1, "8 Double words">,
        Enum<"STATFF_LEVEL_2", 2, "12 Double words">,
        Enum<"STATFF_LEVEL_3", 3, "16 Double words">,
        Enum<"STATFF_LEVEL_4", 4, "24 Double words">,
        Enum<"STATFF_LEVEL_5", 5, "32 Double words">,
        Enum<"STATFF_LEVEL_6", 6, "48 Double words">,
        Enum<"STATFF_LEVEL_7", 7, "64 Double words">,
      ]>,
      Field<"DMA_REQ_EN_SFF", 11, 1, ReadWrite, "DMA Request Enable for STATFIFO", [
        Enum<"DMA_REQ_EN_SFF_0", 0, "Disable the dma request">,
        Enum<"DMA_REQ_EN_SFF_1", 1, "Enable the dma request">,
      ]>,
      Field<"DMA_REQ_EN_RFF", 12, 1, ReadWrite, "DMA Request Enable for RxFIFO", [
        Enum<"DMA_REQ_EN_RFF_0", 0, "Disable the dma request">,
        Enum<"DMA_REQ_EN_RFF_1", 1, "Enable the dma request">,
      ]>,
      Field<"DMA_REFLASH_SFF", 13, 1, ReadWrite, "Reflash DMA Controller for STATFIFO", [
        Enum<"DMA_REFLASH_SFF_0", 0, "No reflashing">,
        Enum<"DMA_REFLASH_SFF_1", 1, "Reflash the embedded DMA controller">,
      ]>,
      Field<"DMA_REFLASH_RFF", 14, 1, ReadWrite, "Reflash DMA Controller for RxFIFO", [
        Enum<"DMA_REFLASH_RFF_0", 0, "No reflashing">,
        Enum<"DMA_REFLASH_RFF_1", 1, "Reflash the embedded DMA controller">,
      ]>,
      Field<"FRMCNT_RST", 15, 1, ReadWrite, "Frame Count Reset. Resets the Frame Counter. (Cleared automatically after reset is done)", [
        Enum<"FRMCNT_RST_0", 0, "Do not reset">,
        Enum<"FRMCNT_RST_1", 1, "Reset frame counter immediately">,
      ]>,
      Field<"FRMCNT", 16, 16, ReadWrite, "Frame Counter">,
    ], "CSI Control Register 3">,
    Register<"CSISTATFIFO", 0xc, 32, [
      Field<"STAT", 0, 32, Read, "Static data from sensor">,
    ], "CSI Statistic FIFO Register">,
    Register<"CSIRFIFO", 0x10, 32, [
      Field<"IMAGE", 0, 32, Read, "Received image data">,
    ], "CSI RX FIFO Register">,
    Register<"CSIRXCNT", 0x14, 32, [
      Field<"RXCNT", 0, 22, ReadWrite, "RxFIFO Count">,
    ], "CSI RX Count Register">,
    Register<"CSISR", 0x18, 32, [
      Field<"DRDY", 0, 1, ReadWrite, "RXFIFO Data Ready", [
        Enum<"DRDY_0", 0, "No data (word) is ready">,
        Enum<"DRDY_1", 1, "At least 1 datum (word) is ready in RXFIFO.">,
      ]>,
      Field<"ECC_INT", 1, 1, ReadWrite, "CCIR Error Interrupt", [
        Enum<"ECC_INT_0", 0, "No error detected">,
        Enum<"ECC_INT_1", 1, "Error is detected in CCIR coding">,
      ]>,
      Field<"HRESP_ERR_INT", 7, 1, ReadWrite, "Hresponse Error Interrupt Status", [
        Enum<"HRESP_ERR_INT_0", 0, "No hresponse error.">,
        Enum<"HRESP_ERR_INT_1", 1, "Hresponse error is detected.">,
      ]>,
      Field<"COF_INT", 13, 1, ReadWrite, "Change Of Field Interrupt Status", [
        Enum<"COF_INT_0", 0, "Video field has no change.">,
        Enum<"COF_INT_1", 1, "Change of video field is detected.">,
      ]>,
      Field<"F1_INT", 14, 1, ReadWrite, "CCIR Field 1 Interrupt Status", [
        Enum<"F1_INT_0", 0, "Field 1 of video is not detected.">,
        Enum<"F1_INT_1", 1, "Field 1 of video is about to start.">,
      ]>,
      Field<"F2_INT", 15, 1, ReadWrite, "CCIR Field 2 Interrupt Status", [
        Enum<"F2_INT_0", 0, "Field 2 of video is not detected">,
        Enum<"F2_INT_1", 1, "Field 2 of video is about to start">,
      ]>,
      Field<"SOF_INT", 16, 1, ReadWrite, "Start of Frame Interrupt Status. Indicates when SOF is detected. (Cleared by writing 1)", [
        Enum<"SOF_INT_0", 0, "SOF is not detected.">,
        Enum<"SOF_INT_1", 1, "SOF is detected.">,
      ]>,
      Field<"EOF_INT", 17, 1, ReadWrite, "End of Frame (EOF) Interrupt Status. Indicates when EOF is detected. (Cleared by writing 1)", [
        Enum<"EOF_INT_0", 0, "EOF is not detected.">,
        Enum<"EOF_INT_1", 1, "EOF is detected.">,
      ]>,
      Field<"RXFF_INT", 18, 1, ReadWrite, "RXFIFO Full Interrupt Status", [
        Enum<"RxFF_INT_0", 0, "RxFIFO is not full.">,
        Enum<"RxFF_INT_1", 1, "RxFIFO is full.">,
      ]>,
      Field<"DMA_TSF_DONE_FB1", 19, 1, ReadWrite, "DMA Transfer Done in Frame Buffer1", [
        Enum<"DMA_TSF_DONE_FB1_0", 0, "DMA transfer is not completed.">,
        Enum<"DMA_TSF_DONE_FB1_1", 1, "DMA transfer is completed.">,
      ]>,
      Field<"DMA_TSF_DONE_FB2", 20, 1, ReadWrite, "DMA Transfer Done in Frame Buffer2", [
        Enum<"DMA_TSF_DONE_FB2_0", 0, "DMA transfer is not completed.">,
        Enum<"DMA_TSF_DONE_FB2_1", 1, "DMA transfer is completed.">,
      ]>,
      Field<"STATFF_INT", 21, 1, ReadWrite, "STATFIFO Full Interrupt Status", [
        Enum<"STATFF_INT_0", 0, "STATFIFO is not full.">,
        Enum<"STATFF_INT_1", 1, "STATFIFO is full.">,
      ]>,
      Field<"DMA_TSF_DONE_SFF", 22, 1, ReadWrite, "DMA Transfer Done from StatFIFO", [
        Enum<"DMA_TSF_DONE_SFF_0", 0, "DMA transfer is not completed.">,
        Enum<"DMA_TSF_DONE_SFF_1", 1, "DMA transfer is completed.">,
      ]>,
      Field<"RF_OR_INT", 24, 1, ReadWrite, "RxFIFO Overrun Interrupt Status", [
        Enum<"RF_OR_INT_0", 0, "RXFIFO has not overflowed.">,
        Enum<"RF_OR_INT_1", 1, "RXFIFO has overflowed.">,
      ]>,
      Field<"SF_OR_INT", 25, 1, ReadWrite, "STATFIFO Overrun Interrupt Status", [
        Enum<"SF_OR_INT_0", 0, "STATFIFO has not overflowed.">,
        Enum<"SF_OR_INT_1", 1, "STATFIFO has overflowed.">,
      ]>,
      Field<"DMA_FIELD1_DONE", 26, 1, ReadWrite, "When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).">,
      Field<"DMA_FIELD0_DONE", 27, 1, ReadWrite, "When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).">,
      Field<"BASEADDR_CHHANGE_ERROR", 28, 1, ReadWrite, "When using base address switching enable, this bit will be 1 when switching occur before DMA complete">,
    ], "CSI Status Register">,
    Register<"CSIDMASA_STATFIFO", 0x20, 32, [
      Field<"DMA_START_ADDR_SFF", 2, 30, ReadWrite, "DMA Start Address for STATFIFO">,
    ], "CSI DMA Start Address Register - for STATFIFO">,
    Register<"CSIDMATS_STATFIFO", 0x24, 32, [
      Field<"DMA_TSF_SIZE_SFF", 0, 32, ReadWrite, "DMA Transfer Size for STATFIFO">,
    ], "CSI DMA Transfer Size Register - for STATFIFO">,
    Register<"CSIDMASA_FB1", 0x28, 32, [
      Field<"DMA_START_ADDR_FB1", 2, 30, ReadWrite, "DMA Start Address in Frame Buffer1">,
    ], "CSI DMA Start Address Register - for Frame Buffer1">,
    Register<"CSIDMASA_FB2", 0x2c, 32, [
      Field<"DMA_START_ADDR_FB2", 2, 30, ReadWrite, "DMA Start Address in Frame Buffer2">,
    ], "CSI DMA Transfer Size Register - for Frame Buffer2">,
    Register<"CSIFBUF_PARA", 0x30, 32, [
      Field<"FBUF_STRIDE", 0, 16, ReadWrite, "Frame Buffer Parameter">,
      Field<"DEINTERLACE_STRIDE", 16, 16, ReadWrite, "DEINTERLACE_STRIDE is only used in the deinterlace mode">,
    ], "CSI Frame Buffer Parameter Register">,
    Register<"CSIIMAG_PARA", 0x34, 32, [
      Field<"IMAGE_HEIGHT", 0, 16, ReadWrite, "Image Height. Indicates how many pixels in a column of the image from the sensor.">,
      Field<"IMAGE_WIDTH", 16, 16, ReadWrite, "Image Width">,
    ], "CSI Image Parameter Register">,
    Register<"CSICR18", 0x48, 32, [
      Field<"DEINTERLACE_EN", 2, 1, ReadWrite, "This bit is used to select the output method When input is standard CCIR656 video.", [
        Enum<"DEINTERLACE_EN_0", 0, "Deinterlace disabled">,
        Enum<"DEINTERLACE_EN_1", 1, "Deinterlace enabled">,
      ]>,
      Field<"PARALLEL24_EN", 3, 1, ReadWrite, "When input is parallel rgb888/yuv444 24bit, this bit can be enabled.">,
      Field<"BASEADDR_SWITCH_EN", 4, 1, ReadWrite, "When this bit is enabled, CSI DMA will switch the base address according to BASEADDR_SWITCH_SEL rather than atomically by DMA completed">,
      Field<"BASEADDR_SWITCH_SEL", 5, 1, ReadWrite, "CSI 2 base addresses switching method. When using this bit, BASEADDR_SWITCH_EN is 1.", [
        Enum<"BASEADDR_SWITCH_SEL_0", 0, "Switching base address at the edge of the vsync">,
        Enum<"BASEADDR_SWITCH_SEL_1", 1, "Switching base address at the edge of the first data of each frame">,
      ]>,
      Field<"FIELD0_DONE_IE", 6, 1, ReadWrite, "In interlace mode, fileld 0 means interrupt enabled.", [
        Enum<"FIELD0_DONE_IE_0", 0, "Interrupt disabled">,
        Enum<"FIELD0_DONE_IE_1", 1, "Interrupt enabled">,
      ]>,
      Field<"DMA_FIELD1_DONE_IE", 7, 1, ReadWrite, "When in interlace mode, field 1 done interrupt enable.", [
        Enum<"DMA_FIELD1_DONE_IE_0", 0, "Interrupt disabled">,
        Enum<"DMA_FIELD1_DONE_IE_1", 1, "Interrupt enabled">,
      ]>,
      Field<"LAST_DMA_REQ_SEL", 8, 1, ReadWrite, "Choosing the last DMA request condition.", [
        Enum<"LAST_DMA_REQ_SEL_0", 0, "fifo_full_level">,
        Enum<"LAST_DMA_REQ_SEL_1", 1, "hburst_length">,
      ]>,
      Field<"BASEADDR_CHANGE_ERROR_IE", 9, 1, ReadWrite, "Base address change error interrupt enable signal.">,
      Field<"RGB888A_FORMAT_SEL", 10, 1, ReadWrite, "Output is 32-bit format.", [
        Enum<"RGB888A_FORMAT_SEL_0", 0, "{8'h0, data[23:0]}">,
        Enum<"RGB888A_FORMAT_SEL_1", 1, "{data[23:0], 8'h0}">,
      ]>,
      Field<"AHB_HPROT", 12, 4, ReadWrite, "Hprot value in AHB bus protocol.">,
      Field<"MASK_OPTION", 18, 2, ReadWrite, "These bits used to choose the method to mask the CSI input.", [
        Enum<"MASK_OPTION_0", 0, "Writing to memory from first completely frame, when using this option, the CSI_ENABLE should be 1.">,
        Enum<"MASK_OPTION_1", 1, "Writing to memory when CSI_ENABLE is 1.">,
        Enum<"MASK_OPTION_2", 2, "Writing to memory from second completely frame, when using this option, the CSI_ENABLE should be 1.">,
        Enum<"MASK_OPTION_3", 3, "Writing to memory when data comes in, not matter the CSI_ENABLE is 1 or 0.">,
      ]>,
      Field<"CSI_ENABLE", 31, 1, ReadWrite, "CSI global enable signal">,
    ], "CSI Control Register 18">,
    Register<"CSICR19", 0x4c, 32, [
      Field<"DMA_RFIFO_HIGHEST_FIFO_LEVEL", 0, 8, ReadWrite, "This byte stores the highest FIFO level achieved by CSI FIFO timely and will be clear by writing 8'ff to it">,
    ], "CSI Control Register 19">,
  ];
}

class CSIInstance<string Name, int Base> : PeripheralInstance<Name, Base, CSIPeripheral>;
def CSI : CSIInstance<"CSI", 0x402bc000>;

#endif // _PERIPHERALS_CSI_TD
