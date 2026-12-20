//go:build arm && !riscv && !xtensa && atsamx5x && atsame54n19a

package atsamx5x

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	// IrqReset Reset Vector, invoked on Power up and warm reset.
	IrqReset cortexm.Interrupt = -15

	// IrqNmi Non maskable Interrupt, cannot be stopped or preempted.
	IrqNmi cortexm.Interrupt = -14

	// IrqHardfault Hard Fault, all classes of Fault.
	IrqHardfault cortexm.Interrupt = -13

	// IrqMemoryManage Memory Management, MPU mismatch, including Access Violation and No Match.
	IrqMemoryManage cortexm.Interrupt = -12

	// IrqBusFault Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
	IrqBusFault cortexm.Interrupt = -11

	// IrqUsageFault Usage Fault, i.e. Undef Instruction, Illegal State Transition
	IrqUsageFault cortexm.Interrupt = -10

	// IrqSvCall System Service Call via SVC instruction.
	IrqSvCall cortexm.Interrupt = -5

	// IrqDebugMonitor Debug Monitor.
	IrqDebugMonitor cortexm.Interrupt = -4

	// IrqPendSv Pendable request for system service.
	IrqPendSv cortexm.Interrupt = -2

	// IrqSysTick System Tick Timer.
	IrqSysTick cortexm.Interrupt = -1

	// IrqPm Power Manager
	IrqPm cortexm.Interrupt = 0

	// IrqMclk Main Clock
	IrqMclk cortexm.Interrupt = 1

	// IrqOscctrlXosc0 External Oscillator 0
	IrqOscctrlXosc0 cortexm.Interrupt = 2

	// IrqOscctrlXosc1 External Oscillator 1
	IrqOscctrlXosc1 cortexm.Interrupt = 3

	// IrqOscctrlDfll Digital Frequency Locked Loop
	IrqOscctrlDfll cortexm.Interrupt = 4

	// IrqOscctrlDpll0 Digital Phase Locked Loop 0
	IrqOscctrlDpll0 cortexm.Interrupt = 5

	// IrqOscctrlDpll1 Digital Phase Locked Loop 1
	IrqOscctrlDpll1 cortexm.Interrupt = 6

	// IrqOsc32kctrl 32Khz Oscillator Controller
	IrqOsc32kctrl cortexm.Interrupt = 7

	// IrqSupcOther Suppyly controller
	IrqSupcOther cortexm.Interrupt = 8

	// IrqSupcBoddet Brown Out Detection
	IrqSupcBoddet cortexm.Interrupt = 9

	// IrqWdt Watch Dog Timer
	IrqWdt cortexm.Interrupt = 10

	// IrqRtc Real Time Counter
	IrqRtc cortexm.Interrupt = 11

	// IrqEicExtint0 EIC Channel 0
	IrqEicExtint0 cortexm.Interrupt = 12

	// IrqEicExtint1 EIC Channel 1
	IrqEicExtint1 cortexm.Interrupt = 13

	// IrqEicExtint2 EIC Channel 2
	IrqEicExtint2 cortexm.Interrupt = 14

	// IrqEicExtint3 EIC Channel 3
	IrqEicExtint3 cortexm.Interrupt = 15

	// IrqEicExtint4 EIC Channel 4
	IrqEicExtint4 cortexm.Interrupt = 16

	// IrqEicExtint5 EIC Channel 5
	IrqEicExtint5 cortexm.Interrupt = 17

	// IrqEicExtint6 EIC Channel 6
	IrqEicExtint6 cortexm.Interrupt = 18

	// IrqEicExtint7 EIC Channel 7
	IrqEicExtint7 cortexm.Interrupt = 19

	// IrqEicExtint8 EIC Channel 8
	IrqEicExtint8 cortexm.Interrupt = 20

	// IrqEicExtint9 EIC Channel 9
	IrqEicExtint9 cortexm.Interrupt = 21

	// IrqEicExtint10 EIC Channel 10
	IrqEicExtint10 cortexm.Interrupt = 22

	// IrqEicExtint11 EIC Channel 11
	IrqEicExtint11 cortexm.Interrupt = 23

	// IrqEicExtint12 EIC Channel 12
	IrqEicExtint12 cortexm.Interrupt = 24

	// IrqEicExtint13 EIC Channel 13
	IrqEicExtint13 cortexm.Interrupt = 25

	// IrqEicExtint14 EIC Channel 14
	IrqEicExtint14 cortexm.Interrupt = 26

	// IrqEicExtint15 EIC Channel 15
	IrqEicExtint15 cortexm.Interrupt = 27

	// IrqFreqm Frequency Meter
	IrqFreqm cortexm.Interrupt = 28

	// IrqNvmctrl0 Non-Volatile Memory Controller
	IrqNvmctrl0 cortexm.Interrupt = 29

	// IrqNvmctrl1 NVMCTRL SmartEEPROM Interrupts
	IrqNvmctrl1 cortexm.Interrupt = 30

	// IrqDmac0 DMA Channel 0
	IrqDmac0 cortexm.Interrupt = 31

	// IrqDmac1 DMA Channel 1
	IrqDmac1 cortexm.Interrupt = 32

	// IrqDmac2 DMA Channel 2
	IrqDmac2 cortexm.Interrupt = 33

	// IrqDmac3 DMA Channel 3
	IrqDmac3 cortexm.Interrupt = 34

	// IrqDmacOther DMA Channel 4..X
	IrqDmacOther cortexm.Interrupt = 35

	// IrqEvsys0 Event System Channel 0
	IrqEvsys0 cortexm.Interrupt = 36

	// IrqEvsys1 Event System Channel 1
	IrqEvsys1 cortexm.Interrupt = 37

	// IrqEvsys2 Event System Channel 2
	IrqEvsys2 cortexm.Interrupt = 38

	// IrqEvsys3 Event System Channel 3
	IrqEvsys3 cortexm.Interrupt = 39

	// IrqEvsysOther Event System Channel 4..X
	IrqEvsysOther cortexm.Interrupt = 40

	// IrqPac Peripheral Access Controller
	IrqPac cortexm.Interrupt = 41

	// IrqRamecc RAM Error Correction Code
	IrqRamecc cortexm.Interrupt = 45

	// IrqSercom00 Serial Communication Interface 0
	IrqSercom00 cortexm.Interrupt = 46

	// IrqSercom01 Serial Communication Interface 0
	IrqSercom01 cortexm.Interrupt = 47

	// IrqSercom02 Serial Communication Interface 0
	IrqSercom02 cortexm.Interrupt = 48

	// IrqSercom0Other Serial Communication Interface 0
	IrqSercom0Other cortexm.Interrupt = 49

	// IrqSercom10 Serial Communication Interface 1
	IrqSercom10 cortexm.Interrupt = 50

	// IrqSercom11 Serial Communication Interface 1
	IrqSercom11 cortexm.Interrupt = 51

	// IrqSercom12 Serial Communication Interface 1
	IrqSercom12 cortexm.Interrupt = 52

	// IrqSercom1Other Serial Communication Interface 1
	IrqSercom1Other cortexm.Interrupt = 53

	// IrqSercom20 Serial Communication Interface 2
	IrqSercom20 cortexm.Interrupt = 54

	// IrqSercom21 Serial Communication Interface 2
	IrqSercom21 cortexm.Interrupt = 55

	// IrqSercom22 Serial Communication Interface 2
	IrqSercom22 cortexm.Interrupt = 56

	// IrqSercom2Other Serial Communication Interface 2
	IrqSercom2Other cortexm.Interrupt = 57

	// IrqSercom30 Serial Communication Interface 3
	IrqSercom30 cortexm.Interrupt = 58

	// IrqSercom31 Serial Communication Interface 3
	IrqSercom31 cortexm.Interrupt = 59

	// IrqSercom32 Serial Communication Interface 3
	IrqSercom32 cortexm.Interrupt = 60

	// IrqSercom3Other Serial Communication Interface 3
	IrqSercom3Other cortexm.Interrupt = 61

	// IrqSercom40 Serial Communication Interface 4
	IrqSercom40 cortexm.Interrupt = 62

	// IrqSercom41 Serial Communication Interface 4
	IrqSercom41 cortexm.Interrupt = 63

	// IrqSercom42 Serial Communication Interface 4
	IrqSercom42 cortexm.Interrupt = 64

	// IrqSercom4Other Serial Communication Interface 4
	IrqSercom4Other cortexm.Interrupt = 65

	// IrqSercom50 Serial Communication Interface 5
	IrqSercom50 cortexm.Interrupt = 66

	// IrqSercom51 Serial Communication Interface 5
	IrqSercom51 cortexm.Interrupt = 67

	// IrqSercom52 Serial Communication Interface 5
	IrqSercom52 cortexm.Interrupt = 68

	// IrqSercom5Other Serial Communication Interface 5
	IrqSercom5Other cortexm.Interrupt = 69

	// IrqSercom60 Serial Communication Interface 6
	IrqSercom60 cortexm.Interrupt = 70

	// IrqSercom61 Serial Communication Interface 6
	IrqSercom61 cortexm.Interrupt = 71

	// IrqSercom62 Serial Communication Interface 6
	IrqSercom62 cortexm.Interrupt = 72

	// IrqSercom6Other Serial Communication Interface 6
	IrqSercom6Other cortexm.Interrupt = 73

	// IrqSercom70 Serial Communication Interface 7
	IrqSercom70 cortexm.Interrupt = 74

	// IrqSercom71 Serial Communication Interface 7
	IrqSercom71 cortexm.Interrupt = 75

	// IrqSercom72 Serial Communication Interface 7
	IrqSercom72 cortexm.Interrupt = 76

	// IrqSercom7Other Serial Communication Interface 7
	IrqSercom7Other cortexm.Interrupt = 77

	// IrqCan0 Controller Area Network 0
	IrqCan0 cortexm.Interrupt = 78

	// IrqCan1 Controller Area Network 1
	IrqCan1 cortexm.Interrupt = 79

	// IrqUsbOther Universal Serial Bus
	IrqUsbOther cortexm.Interrupt = 80

	// IrqUsbSofHsof USB Start of Frame
	IrqUsbSofHsof cortexm.Interrupt = 81

	// IrqUsbTrcpt0 USB Transfer Complete 0
	IrqUsbTrcpt0 cortexm.Interrupt = 82

	// IrqUsbTrcpt1 USB Transfer Complete 1
	IrqUsbTrcpt1 cortexm.Interrupt = 83

	// IrqGmac Ethernet MAC
	IrqGmac cortexm.Interrupt = 84

	// IrqTcc0Other Timer Counter Control 0
	IrqTcc0Other cortexm.Interrupt = 85

	// IrqTcc0Mc0 TCC Match/Compare 0
	IrqTcc0Mc0 cortexm.Interrupt = 86

	// IrqTcc0Mc1 TCC Match/Compare 1
	IrqTcc0Mc1 cortexm.Interrupt = 87

	// IrqTcc0Mc2 TCC Match/Compare 2
	IrqTcc0Mc2 cortexm.Interrupt = 88

	// IrqTcc0Mc3 TCC Match/Compare 3
	IrqTcc0Mc3 cortexm.Interrupt = 89

	// IrqTcc0Mc4 TCC Match/Compare 4
	IrqTcc0Mc4 cortexm.Interrupt = 90

	// IrqTcc0Mc5 TCC Match/Compare 5
	IrqTcc0Mc5 cortexm.Interrupt = 91

	// IrqTcc1Other Timer Counter Control 1
	IrqTcc1Other cortexm.Interrupt = 92

	// IrqTcc1Mc0 TCC Match/Compare 0
	IrqTcc1Mc0 cortexm.Interrupt = 93

	// IrqTcc1Mc1 TCC Match/Compare 1
	IrqTcc1Mc1 cortexm.Interrupt = 94

	// IrqTcc1Mc2 TCC Match/Compare 2
	IrqTcc1Mc2 cortexm.Interrupt = 95

	// IrqTcc1Mc3 TCC Match/Compare 3
	IrqTcc1Mc3 cortexm.Interrupt = 96

	// IrqTcc2Other Timer Counter Control 2
	IrqTcc2Other cortexm.Interrupt = 97

	// IrqTcc2Mc0 TCC Match/Compare 0
	IrqTcc2Mc0 cortexm.Interrupt = 98

	// IrqTcc2Mc1 TCC Match/Compare 1
	IrqTcc2Mc1 cortexm.Interrupt = 99

	// IrqTcc2Mc2 TCC Match/Compare 2
	IrqTcc2Mc2 cortexm.Interrupt = 100

	// IrqTcc3Other Timer Counter Control 3
	IrqTcc3Other cortexm.Interrupt = 101

	// IrqTcc3Mc0 TCC Match/Compare 0
	IrqTcc3Mc0 cortexm.Interrupt = 102

	// IrqTcc3Mc1 TCC Match/Compare 1
	IrqTcc3Mc1 cortexm.Interrupt = 103

	// IrqTcc4Other Timer Counter Control 4
	IrqTcc4Other cortexm.Interrupt = 104

	// IrqTcc4Mc0 TCC Match/Compare 0
	IrqTcc4Mc0 cortexm.Interrupt = 105

	// IrqTcc4Mc1 TCC Match/Compare 1
	IrqTcc4Mc1 cortexm.Interrupt = 106

	// IrqTc0 Timer Counter 0
	IrqTc0 cortexm.Interrupt = 107

	// IrqTc1 Timer Counter 1
	IrqTc1 cortexm.Interrupt = 108

	// IrqTc2 Timer Counter 2
	IrqTc2 cortexm.Interrupt = 109

	// IrqTc3 Timer Counter 3
	IrqTc3 cortexm.Interrupt = 110

	// IrqTc4 Timer Counter 4
	IrqTc4 cortexm.Interrupt = 111

	// IrqTc5 Timer Counter 5
	IrqTc5 cortexm.Interrupt = 112

	// IrqTc6 Timer Counter 6
	IrqTc6 cortexm.Interrupt = 113

	// IrqTc7 Timer Counter 7
	IrqTc7 cortexm.Interrupt = 114

	// IrqPdecOther Position Decoder
	IrqPdecOther cortexm.Interrupt = 115

	// IrqPdecMc0 PDEC Match/Compare 0
	IrqPdecMc0 cortexm.Interrupt = 116

	// IrqPdecMc1 PDEC Match Compare 1
	IrqPdecMc1 cortexm.Interrupt = 117

	// IrqAdc0Other Analog To Digital Converter 0
	IrqAdc0Other cortexm.Interrupt = 118

	// IrqAdc0Resrdy ADC0 Result Ready
	IrqAdc0Resrdy cortexm.Interrupt = 119

	// IrqAdc1Other Analog To Digital Converter 1
	IrqAdc1Other cortexm.Interrupt = 120

	// IrqAdc1Resrdy ADC1 Result Ready
	IrqAdc1Resrdy cortexm.Interrupt = 121

	// IrqAc Analog Comparator
	IrqAc cortexm.Interrupt = 122

	// IrqDacOther Digital to Analog Converter
	IrqDacOther cortexm.Interrupt = 123

	// IrqDacEmpty0 DAC Buffer 0 Empty
	IrqDacEmpty0 cortexm.Interrupt = 124

	// IrqDacEmpty1 DAC Buffer 1 Empty
	IrqDacEmpty1 cortexm.Interrupt = 125

	// IrqDacResrdy0 DAC Filter 0 Result Ready
	IrqDacResrdy0 cortexm.Interrupt = 126

	// IrqDacResrdy1 DAC Filter 1 Result Ready
	IrqDacResrdy1 cortexm.Interrupt = 127

	// IrqI2s Inter-IC Sound Interface
	IrqI2s cortexm.Interrupt = 128

	// IrqPcc Parallel Capture Controller
	IrqPcc cortexm.Interrupt = 129

	// IrqAes Advanced Encryption Standard
	IrqAes cortexm.Interrupt = 130

	// IrqTrng True Random Generator
	IrqTrng cortexm.Interrupt = 131

	// IrqIcm Integrity Check Monitor
	IrqIcm cortexm.Interrupt = 132

	// IrqPukcc Public-Key Cryptography Controller
	IrqPukcc cortexm.Interrupt = 133

	// IrqQspi Quad SPI interface
	IrqQspi cortexm.Interrupt = 134

	// IrqSdhc0 SD/MMC Host Controller 0
	IrqSdhc0 cortexm.Interrupt = 135

	// IrqSdhc1 SD/MMC Host Controller 1
	IrqSdhc1 cortexm.Interrupt = 136
)
