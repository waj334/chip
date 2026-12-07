//go:build rp2040 && !smp

package rp2040

func xipParkPeer() uint32    { return 0 }
func xipUnparkPeer(_ uint32) {}
