//go:build atsame5x && (atsame51g18a || atsame51g19a)

package can

import "pkg.si-go.dev/chip/arm/cortexm/platform/mcp/atsamx5x"

var (
	CAN0 = &_can{
		index: 0,
	}

	instances = [1]*_can{
		CAN0,
	}
)

func enableCanIRQ(index int8) {
	if index == 0 {
		atsamx5x.IrqCan0.Enable()
	}
}

//sigo:interrupt can0Handler Can0Handler
func can0Handler() {
	canEvent(0)
}
