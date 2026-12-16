//go:build imxrt1062

// Package pwm drives the four Enhanced FlexPWM modules (PWM1..PWM4) on the NXP
// i.MX RT1062, each providing 4 independent 16-bit submodules (0..3) with
// outputs A, B, and X clocked from the 150 MHz IPG bus.
package pwm

import (
	"time"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/pwm1"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

// Output selects one of a FlexPWM submodule's output signals (A, B, or X).
type Output uint8

const (
	OutputA Output = 0
	OutputB Output = 1
	OutputX Output = 2
)

// Config configures a FlexPWM submodule timebase. Zero Frequency/Period defaults
// to 1 kHz edge-aligned.
type Config struct {
	Frequency uint32
	Period    time.Duration
	Alignment corepwm.Alignment
}

// PinConfig configures a pin's FlexPWM channel and submodule timebase.
type PinConfig struct {
	Frequency uint32
	Period    time.Duration
	Alignment corepwm.Alignment
	Polarity  corepwm.Polarity
}

// Submodule represents one 16-bit FlexPWM submodule (module 0..3, sub 0..3).
// It implements core/hal/pwm.Group.
type Submodule struct {
	mod       uint8
	sub       uint8
	configured bool
	align     corepwm.Alignment
	prescShift uint8
	modulo    uint16 // full-scale ticks (100% duty)
	freqHz    uint32
	duty      [3]uint16
	polarity  [3]corepwm.Polarity
	enabled   [3]bool
}

// Channel drives one output (A, B, or X) of a FlexPWM Submodule.
// It implements core/hal/pwm.Channel.
type Channel struct {
	sm  *Submodule
	out Output
}

var submodules [4][4]Submodule

func init() {
	for m := uint8(0); m < 4; m++ {
		for s := uint8(0); s < 4; s++ {
			submodules[m][s].mod = m
			submodules[m][s].sub = s
		}
	}
}

var (
	_ corepwm.Group   = (*Submodule)(nil)
	_ corepwm.Channel = (*Channel)(nil)
)

// Submodule register byte offsets within one 0x60-byte submodule stride (verified in pwm1.td).
const (
	smStride      = 0x60
	smOffINIT     = 0x02
	smOffCTRL2    = 0x04
	smOffCTRL     = 0x06
	smOffVAL0     = 0x0A
	smOffVAL1     = 0x0E
	smOffVAL2     = 0x12
	smOffVAL3     = 0x16
	smOffVAL4     = 0x1A
	smOffVAL5     = 0x1E
	smOffOCTRL    = 0x22
	smOffDISMAP0  = 0x2C
	smOffDISMAP1  = 0x2E
	smOffDTCNT0   = 0x30
	smOffDTCNT1   = 0x32
)

func smReg16(mod, sub uint8, off uintptr) *uint16 {
	base := uintptr(unsafe.Pointer(pwm1.Instances[mod]))
	return (*uint16)(unsafe.Pointer(base + uintptr(sub)*smStride + off))
}

func ungatePWM(mod uint8) {
	// PWM1..4 are CCGR4 CG8..CG11 (bits 16..23).
	ccm.Ccm.Ccgr4.StoreBits(3 << (16 + uint(mod)*2))
}

// GetSubmodule returns submodule sub (0..3) of FlexPWM module mod (1..4).
func GetSubmodule(mod, sub int) (*Submodule, error) {
	if mod < 1 || mod > 4 || sub < 0 || sub > 3 {
		return nil, corehal.ErrInvalidParameter
	}
	return &submodules[mod-1][sub], nil
}

// Channel returns the Channel handle for output out (OutputA, OutputB, OutputX).
func (sm *Submodule) Channel(out Output) *Channel {
	return &Channel{sm: sm, out: out}
}

// ConfigurePin routes p to its hardware FlexPWM submodule output, configures the
// submodule timebase (defaulting to 1 kHz if unset), and returns the Channel.
func ConfigurePin(p pin.Pin, cfg PinConfig) (*Channel, error) {
	if !p.Valid() {
		return nil, corehal.ErrInvalidPinout
	}
	for i := range flexpwmPinMuxes {
		m := &flexpwmPinMuxes[i]
		if m.p != p {
			continue
		}
		sm := &submodules[m.mod][m.sub]
		if !sm.configured || cfg.Frequency != 0 || cfg.Period > 0 {
			if err := sm.Configure(Config{
				Frequency: cfg.Frequency,
				Period:    cfg.Period,
				Alignment: cfg.Alignment,
			}); err != nil {
				return nil, err
			}
		}
		sm.setPolarity(m.out, cfg.Polarity)
		p.SetPadControl((2 << pin.PadSpeedShift) | (6 << pin.PadDSEShift))
		p.SetAltMux(m.alt, false)
		pin.SelectDaisy(m.daisyOff, m.daisyVal)
		return &Channel{sm: sm, out: m.out}, nil
	}
	return nil, corehal.ErrInvalidPinout
}

// Configure sets up the submodule's carrier frequency and alignment.
func (sm *Submodule) Configure(cfg Config) error {
	hz := cfg.Frequency
	if hz == 0 && cfg.Period > 0 {
		hz = uint32((uint64(time.Second) + uint64(cfg.Period)/2) / uint64(cfg.Period))
		if hz == 0 {
			hz = 1
		}
	}
	if hz == 0 {
		hz = 1000
	}

	ungatePWM(sm.mod)
	hw := pwm1.Instances[sm.mod]
	subBit := uint16(1) << sm.sub

	// Unconnected FAULT0..3 inputs read logic 0 at reset, latching FSTS0.FFLAG;
	// set active-high fault polarity (FLVL=0xF) and clear latched fault flags.
	hw.Fctrl0.Store(0xF000)
	hw.Fsts0.Store(0x000F)
	hw.Ffilt0.Store(0)

	// Clear any pending LDOK on this submodule without disturbing sibling RUN/IPOL bits.
	hw.Mctrl.Store((hw.Mctrl.Load() & 0xFF0F) | (subBit << 4)) // CLDOK

	// Independent A/B outputs (INDEP=1, bit 13), IPG bus clock (CLK_SEL=0), DBGEN=1, WAITEN=1.
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffCTRL2), (1<<13)|(1<<15)|(1<<14))
	// Disable fault inputs and deadtime so independent channels drive full 0..100% duty.
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffDISMAP0), 0)
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffDISMAP1), 0)
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffDTCNT0), 0)
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffDTCNT1), 0)

	sm.align = cfg.Alignment
	sm.configured = true
	if err := sm.SetFrequency(hz); err != nil {
		return err
	}

	// Start submodule counter (MCTRL.RUN bits 11:8).
	hw.Mctrl.StoreBits(subBit << 8)
	return nil
}

func (sm *Submodule) setPolarity(out Output, pol corepwm.Polarity) {
	if out > OutputX {
		return
	}
	sm.polarity[out] = pol
	octrl := volatile.LoadUint16(smReg16(sm.mod, sm.sub, smOffOCTRL))
	var bit uint16
	switch out {
	case OutputA:
		bit = 1 << 10 // POLA
	case OutputB:
		bit = 1 << 9 // POLB
	case OutputX:
		bit = 1 << 8 // POLX
	}
	if pol == corepwm.ActiveLow {
		octrl |= bit
	} else {
		octrl &^= bit
	}
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffOCTRL), octrl)
}

// SetFrequency updates the submodule carrier frequency while preserving each
// output's duty ratio.
func (sm *Submodule) SetFrequency(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	if !sm.configured {
		return sm.Configure(Config{Frequency: hz})
	}

	srcHz := imxrt1062.IPGFrequency()
	var (
		presc  uint8
		modulo uint32
	)
	for p := uint8(0); p <= 7; p++ {
		ticks := (srcHz >> p) / hz
		if sm.align == corepwm.CenterAligned {
			// Center-aligned spans -half..+half (2*half ticks), so half <= 32767.
			if ticks >= 4 && ticks <= 65534 {
				presc = p
				modulo = (ticks / 2) * 2
				break
			}
		} else {
			if ticks >= 2 && ticks <= 65535 {
				presc = p
				modulo = ticks
				break
			}
		}
		if p == 7 {
			presc = 7
			if sm.align == corepwm.CenterAligned {
				modulo = 65534
			} else {
				modulo = 65535
			}
		}
	}

	oldMax := uint32(sm.modulo)
	newMax := uint16(modulo)
	for i := 0; i < 3; i++ {
		if oldMax > 0 {
			sm.duty[i] = uint16(corepwm.RescaleTicks(uint32(sm.duty[i]), oldMax, uint32(newMax)))
		}
	}
	sm.prescShift = presc
	sm.modulo = newMax
	sm.freqHz = (srcHz >> presc) / uint32(newMax)

	sm.commitValues()
	return nil
}

// SetPeriod updates the carrier period while preserving relative duty ratios.
func (sm *Submodule) SetPeriod(period time.Duration) error {
	if period <= 0 {
		return corehal.ErrInvalidParameter
	}
	hz := uint32((uint64(time.Second) + uint64(period)/2) / uint64(period))
	if hz == 0 {
		hz = 1
	}
	return sm.SetFrequency(hz)
}

func (sm *Submodule) Frequency() uint32 { return sm.freqHz }

func (sm *Submodule) Period() time.Duration {
	if sm.freqHz == 0 {
		return 0
	}
	return time.Duration((uint64(time.Second) + uint64(sm.freqHz)/2) / uint64(sm.freqHz))
}

func (sm *Submodule) Max() uint32 { return uint32(sm.modulo) }

func (sm *Submodule) commitValues() {
	hw := pwm1.Instances[sm.mod]
	subBit := uint16(1) << sm.sub
	hw.Mctrl.Store((hw.Mctrl.Load() & 0xFF0F) | (subBit << 4)) // CLDOK

	// FULL=1 (bit 10) full-cycle reload, PRSC=prescShift (bits 6:4).
	ctrl := uint16(1<<10) | (uint16(sm.prescShift&0x7) << 4)
	volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffCTRL), ctrl)

	mod := sm.modulo
	if sm.align == corepwm.CenterAligned {
		half := int16(mod / 2)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffINIT), uint16(-half))
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL0), 0)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL1), uint16(half-1))

		halfA := int16(sm.duty[OutputA] / 2)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL2), uint16(-halfA))
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL3), uint16(halfA))

		halfB := int16(sm.duty[OutputB] / 2)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL4), uint16(-halfB))
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL5), uint16(halfB))
	} else {
		// Edge-aligned: counter runs 0 .. mod-1.
		// Output A sets on VAL2=0, clears on VAL3=dutyA (dutyA==mod never clears -> 100%; dutyA==0 clears immediately -> 0%).
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffINIT), 0)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL1), mod-1)
		// Output X sets at INIT (0) and clears at VAL0 (when OCTRL.POLX inverted/normal).
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL0), sm.duty[OutputX])
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL2), 0)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL3), sm.duty[OutputA])
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL4), 0)
		volatile.StoreUint16(smReg16(sm.mod, sm.sub, smOffVAL5), sm.duty[OutputB])
	}

	// Set LDOK (bits 3:0) while keeping RUN/IPOL and sibling LDOK bits intact.
	hw.Mctrl.Store((hw.Mctrl.Load() & 0xFF0F) | subBit)
}

func (c *Channel) outenBit() uint16 {
	sub := uint(c.sm.sub)
	switch c.out {
	case OutputA:
		return 1 << (8 + sub) // PWMA_EN bits 11:8
	case OutputB:
		return 1 << (4 + sub) // PWMB_EN bits 7:4
	default:
		return 1 << sub // PWMX_EN bits 3:0
	}
}

func (c *Channel) Enable(enabled bool) {
	c.sm.enabled[c.out] = enabled
	hw := pwm1.Instances[c.sm.mod]
	bit := c.outenBit()
	if enabled {
		hw.Outen.StoreBits(bit)
	} else {
		hw.Outen.ClearBits(bit)
	}
}

func (c *Channel) Enabled() bool { return c.sm.enabled[c.out] }
func (c *Channel) Max() uint32   { return c.sm.Max() }
func (c *Channel) Duty() uint32  { return uint32(c.sm.duty[c.out]) }

func (c *Channel) Set(ticks uint32) {
	max := uint32(c.sm.modulo)
	if ticks > max {
		ticks = max
	}
	c.sm.duty[c.out] = uint16(ticks)
	c.sm.commitValues()
}

func (c *Channel) SetDuty(num, denom uint32) error {
	ticks, ok := corepwm.ScaleDuty(num, denom, c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) SetPulseWidth(width time.Duration) error {
	ticks, ok := corepwm.PulseWidthToTicks(width, c.Period(), c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) Frequency() uint32     { return c.sm.Frequency() }
func (c *Channel) Period() time.Duration { return c.sm.Period() }

// Input reads the live logic level observed on the channel's PWM_A/PWM_B/PWM_X
// input path in SMxOCTRL (requires SION=1 when observing the pad's own output).
func (c *Channel) Input() bool {
	octrl := volatile.LoadUint16(smReg16(c.sm.mod, c.sm.sub, smOffOCTRL))
	switch c.out {
	case OutputA:
		return octrl&(1<<15) != 0
	case OutputB:
		return octrl&(1<<14) != 0
	default:
		return octrl&(1<<13) != 0
	}
}
