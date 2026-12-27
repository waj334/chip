//go:build !cortexm7 && !cortexm55 && !cortexm85

package cortexm

import "cache"

type DCache = cache.NoCache

// EnableICache is a no-op on Cortex-M cores without an L1 instruction cache.
func EnableICache() {}

// EnableDCache is a no-op on Cortex-M cores without an L1 data cache.
func EnableDCache() {}
