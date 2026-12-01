//go:build atsame5x && (atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame54n19a || atsame54n20a || atsame54p19a || atsame54p20a)

package can

import "pkg.si-go.dev/chip/arm/cortexm/platform/mcp/atsamx5x"

var (
	CAN0 = &_can{
		index: 0,
	}

	CAN1 = &_can{
		index: 1,
	}

	instances = [2]*_can{
		CAN0,
		CAN1,
	}
)

func enableCanIRQ(index int8) {
	if index == 0 {
		atsamx5x.IrqCan0.Enable()
	} else {
		atsamx5x.IrqCan1.Enable()
	}
}

//sigo:interrupt can0Handler Can0Handler
func can0Handler() {
	canEvent(0)
}

//sigo:interrupt can1Handler Can1Handler
func can1Handler() {
	canEvent(1)
}
