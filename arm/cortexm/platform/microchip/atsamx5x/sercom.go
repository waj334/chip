//go:build atsamx5x

package atsamx5x

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/i2cm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mclk"
)

type SERCOM int8

type SERCOMHandler func()

var (
	SERCOM00HandlerFunc SERCOMHandler
	SERCOM01HandlerFunc SERCOMHandler
	SERCOM02HandlerFunc SERCOMHandler
	SERCOM03HandlerFunc SERCOMHandler

	SERCOM10HandlerFunc SERCOMHandler
	SERCOM11HandlerFunc SERCOMHandler
	SERCOM12HandlerFunc SERCOMHandler
	SERCOM13HandlerFunc SERCOMHandler

	SERCOM20HandlerFunc SERCOMHandler
	SERCOM21HandlerFunc SERCOMHandler
	SERCOM22HandlerFunc SERCOMHandler
	SERCOM23HandlerFunc SERCOMHandler

	SERCOM30HandlerFunc SERCOMHandler
	SERCOM31HandlerFunc SERCOMHandler
	SERCOM32HandlerFunc SERCOMHandler
	SERCOM33HandlerFunc SERCOMHandler

	SERCOM40HandlerFunc SERCOMHandler
	SERCOM41HandlerFunc SERCOMHandler
	SERCOM42HandlerFunc SERCOMHandler
	SERCOM43HandlerFunc SERCOMHandler

	SERCOM50HandlerFunc SERCOMHandler
	SERCOM51HandlerFunc SERCOMHandler
	SERCOM52HandlerFunc SERCOMHandler
	SERCOM53HandlerFunc SERCOMHandler

	SERCOM60HandlerFunc SERCOMHandler
	SERCOM61HandlerFunc SERCOMHandler
	SERCOM62HandlerFunc SERCOMHandler
	SERCOM63HandlerFunc SERCOMHandler

	SERCOM70HandlerFunc SERCOMHandler
	SERCOM71HandlerFunc SERCOMHandler
	SERCOM72HandlerFunc SERCOMHandler
	SERCOM73HandlerFunc SERCOMHandler

	SERCOMHandlers = [8][4]*SERCOMHandler{
		{&SERCOM00HandlerFunc, &SERCOM01HandlerFunc, &SERCOM02HandlerFunc, &SERCOM03HandlerFunc},
		{&SERCOM10HandlerFunc, &SERCOM11HandlerFunc, &SERCOM12HandlerFunc, &SERCOM13HandlerFunc},
		{&SERCOM20HandlerFunc, &SERCOM21HandlerFunc, &SERCOM22HandlerFunc, &SERCOM23HandlerFunc},
		{&SERCOM30HandlerFunc, &SERCOM31HandlerFunc, &SERCOM32HandlerFunc, &SERCOM33HandlerFunc},
		{&SERCOM40HandlerFunc, &SERCOM41HandlerFunc, &SERCOM42HandlerFunc, &SERCOM43HandlerFunc},
		{&SERCOM50HandlerFunc, &SERCOM51HandlerFunc, &SERCOM52HandlerFunc, &SERCOM53HandlerFunc},
		{&SERCOM60HandlerFunc, &SERCOM61HandlerFunc, &SERCOM62HandlerFunc, &SERCOM63HandlerFunc},
		{&SERCOM70HandlerFunc, &SERCOM71HandlerFunc, &SERCOM72HandlerFunc, &SERCOM73HandlerFunc},
	}
)

func (s SERCOM) SetEnabled(enable bool) {
	switch s {
	case 0:
		mclk.Mclk.Apbamask.SetSercom0(enable)
	case 1:
		mclk.Mclk.Apbamask.SetSercom1(enable)
	case 2:
		mclk.Mclk.Apbbmask.SetSercom2(enable)
	case 3:
		mclk.Mclk.Apbbmask.SetSercom3(enable)
	case 4:
		mclk.Mclk.Apbdmask.SetSercom4(enable)
	case 5:
		mclk.Mclk.Apbdmask.SetSercom5(enable)
	case 6:
		mclk.Mclk.Apbdmask.SetSercom6(enable)
	case 7:
		mclk.Mclk.Apbdmask.SetSercom7(enable)
	}
}

func (s SERCOM) Baud(hz uint) uint8 {
	return uint8((SercomRefFrequency / (2 * uint32(hz))) - 1)
}

func (s SERCOM) BaudFP(hz uint) (uint16, uint8) {
	ratio := (uint64(SercomRefFrequency) * 1000) / (uint64(hz) * 16)
	baud := ratio / 1000
	fp := ((ratio - (baud * 1000)) * 8) / 1000
	return uint16(baud), uint8(fp)
}

func (s SERCOM) Synchronize() {
	inst := i2cm.Instances[s]
	for inst.Syncbusy.GetSwrst() || inst.Syncbusy.GetEnable() || inst.Syncbusy.GetSysop() {
	}
}

func (s SERCOM) Irq0() cortexm.Interrupt {
	return IrqSercom00 + cortexm.Interrupt(s)*4
}

func (s SERCOM) Irq1() cortexm.Interrupt {
	return s.Irq0() + 1
}

func (s SERCOM) Irq2() cortexm.Interrupt {
	return s.Irq0() + 2
}

func (s SERCOM) IrqMisc() cortexm.Interrupt {
	return s.Irq0() + 3
}

func (s *SERCOMHandler) Set(fn func()) {
	*s = fn
}

//sigo:interrupt sercom00Handler Sercom00Handler
func sercom00Handler() {
	if SERCOM00HandlerFunc != nil {
		SERCOM00HandlerFunc()
	}
}

//sigo:interrupt sercom01Handler Sercom01Handler
func sercom01Handler() {
	if SERCOM01HandlerFunc != nil {
		SERCOM01HandlerFunc()
	}
}

//sigo:interrupt sercom02Handler Sercom02Handler
func sercom02Handler() {
	if SERCOM02HandlerFunc != nil {
		SERCOM02HandlerFunc()
	}
}

//sigo:interrupt sercom0OtherHandler Sercom0OtherHandler
func sercom0OtherHandler() {
	if SERCOM03HandlerFunc != nil {
		SERCOM03HandlerFunc()
	}
}

//sigo:interrupt sercom10Handler Sercom10Handler
func sercom10Handler() {
	if SERCOM10HandlerFunc != nil {
		SERCOM10HandlerFunc()
	}
}

//sigo:interrupt sercom11Handler Sercom11Handler
func sercom11Handler() {
	if SERCOM11HandlerFunc != nil {
		SERCOM11HandlerFunc()
	}
}

//sigo:interrupt sercom12Handler Sercom12Handler
func sercom12Handler() {
	if SERCOM12HandlerFunc != nil {
		SERCOM12HandlerFunc()
	}
}

//sigo:interrupt sercom1OtherHandler Sercom1OtherHandler
func sercom1OtherHandler() {
	if SERCOM13HandlerFunc != nil {
		SERCOM13HandlerFunc()
	}
}

//sigo:interrupt sercom20Handler Sercom20Handler
func sercom20Handler() {
	if SERCOM20HandlerFunc != nil {
		SERCOM20HandlerFunc()
	}
}

//sigo:interrupt sercom21Handler Sercom21Handler
func sercom21Handler() {
	if SERCOM21HandlerFunc != nil {
		SERCOM21HandlerFunc()
	}
}

//sigo:interrupt sercom22Handler Sercom22Handler
func sercom22Handler() {
	if SERCOM22HandlerFunc != nil {
		SERCOM22HandlerFunc()
	}
}

//sigo:interrupt sercom2OtherHandler Sercom2OtherHandler
func sercom2OtherHandler() {
	if SERCOM23HandlerFunc != nil {
		SERCOM23HandlerFunc()
	}
}

//sigo:interrupt sercom30Handler Sercom30Handler
func sercom30Handler() {
	if SERCOM30HandlerFunc != nil {
		SERCOM30HandlerFunc()
	}
}

//sigo:interrupt sercom31Handler Sercom31Handler
func sercom31Handler() {
	if SERCOM31HandlerFunc != nil {
		SERCOM31HandlerFunc()
	}
}

//sigo:interrupt sercom32Handler Sercom32Handler
func sercom32Handler() {
	if SERCOM32HandlerFunc != nil {
		SERCOM32HandlerFunc()
	}
}

//sigo:interrupt sercom3OtherHandler Sercom3OtherHandler
func sercom3OtherHandler() {
	if SERCOM33HandlerFunc != nil {
		SERCOM33HandlerFunc()
	}
}

//sigo:interrupt sercom40Handler Sercom40Handler
func sercom40Handler() {
	if SERCOM40HandlerFunc != nil {
		SERCOM40HandlerFunc()
	}
}

//sigo:interrupt sercom41Handler Sercom41Handler
func sercom41Handler() {
	if SERCOM41HandlerFunc != nil {
		SERCOM41HandlerFunc()
	}
}

//sigo:interrupt sercom42Handler Sercom42Handler
func sercom42Handler() {
	if SERCOM42HandlerFunc != nil {
		SERCOM42HandlerFunc()
	}
}

//sigo:interrupt sercom4OtherHandler Sercom4OtherHandler
func sercom4OtherHandler() {
	if SERCOM43HandlerFunc != nil {
		SERCOM43HandlerFunc()
	}
}

//sigo:interrupt sercom50Handler Sercom50Handler
func sercom50Handler() {
	if SERCOM50HandlerFunc != nil {
		SERCOM50HandlerFunc()
	}
}

//sigo:interrupt sercom51Handler Sercom51Handler
func sercom51Handler() {
	if SERCOM51HandlerFunc != nil {
		SERCOM51HandlerFunc()
	}
}

//sigo:interrupt sercom52Handler Sercom52Handler
func sercom52Handler() {
	if SERCOM52HandlerFunc != nil {
		SERCOM52HandlerFunc()
	}
}

//sigo:interrupt sercom5OtherHandler Sercom5OtherHandler
func sercom5OtherHandler() {
	if SERCOM53HandlerFunc != nil {
		SERCOM53HandlerFunc()
	}
}

//sigo:interrupt sercom60Handler Sercom60Handler
func sercom60Handler() {
	if SERCOM60HandlerFunc != nil {
		SERCOM60HandlerFunc()
	}
}

//sigo:interrupt sercom61Handler Sercom61Handler
func sercom61Handler() {
	if SERCOM61HandlerFunc != nil {
		SERCOM61HandlerFunc()
	}
}

//sigo:interrupt sercom62Handler Sercom62Handler
func sercom62Handler() {
	if SERCOM62HandlerFunc != nil {
		SERCOM62HandlerFunc()
	}
}

//sigo:interrupt sercom6OtherHandler Sercom6OtherHandler
func sercom6OtherHandler() {
	if SERCOM63HandlerFunc != nil {
		SERCOM63HandlerFunc()
	}
}

//sigo:interrupt sercom70Handler Sercom70Handler
func sercom70Handler() {
	if SERCOM70HandlerFunc != nil {
		SERCOM70HandlerFunc()
	}
}

//sigo:interrupt sercom71Handler Sercom71Handler
func sercom71Handler() {
	if SERCOM71HandlerFunc != nil {
		SERCOM71HandlerFunc()
	}
}

//sigo:interrupt sercom72Handler Sercom72Handler
func sercom72Handler() {
	if SERCOM72HandlerFunc != nil {
		SERCOM72HandlerFunc()
	}
}

//sigo:interrupt sercom7OtherHandler Sercom7OtherHandler
func sercom7OtherHandler() {
	if SERCOM73HandlerFunc != nil {
		SERCOM73HandlerFunc()
	}
}
