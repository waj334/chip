//go:build stm32h747ag_cm4 || stm32h747ig_cm4 || stm32h747bg_cm4 || stm32h747xg_cm4 || stm32h747zi_cm4 || stm32h747ai_cm4 || stm32h747ii_cm4 || stm32h747bi_cm4 || stm32h747xi_cm4 || stm32h757zi_cm4 || stm32h757ai_cm4 || stm32h757ii_cm4 || stm32h757bi_cm4 || stm32h757xi_cm4

package stm32h7x7

import (
	_ "pkg.si-go.dev/chip/arm/cortexm"
	_ "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm4/def"
)
