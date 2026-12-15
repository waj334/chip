//go:build stm32h7

package hal

import "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/dbgmcu"

// Silicon revisions in DBGMCU_IDC.REV_ID (RM0433, RM0399).
const (
	RevisionY uint16 = 0x1003
	RevisionV uint16 = 0x2003
)

// Revision returns the silicon revision ID.
func Revision() uint16 { return dbgmcu.Dbgmcu.Idc.GetRevid() }

// isRevisionY reports whether the chip is revision Y: no VOS0 overdrive, so
// the CPU tops out at 400 MHz in VOS1.
func isRevisionY() bool { return Revision() == RevisionY }

// The default clock tree on revision Y. PLL1 runs at 800 MHz instead of
// 960 MHz, so every PLL1 output (and the buses derived from it) is 5/6 of the
// revision V default: CPU 400 MHz, HCLK 200 MHz.
const (
	revYDivn1    uint16 = 50
	revYScaleNum uint64 = 5
	revYScaleDen uint64 = 6
)

// scaleRevY applies the revision Y PLL1 ratio to a frequency derived from
// PLL1.
func scaleRevY(hz uint64) uint64 { return hz * revYScaleNum / revYScaleDen }
