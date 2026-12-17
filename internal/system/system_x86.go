//go:build 386 || amd64

package system

import "golang.org/x/sys/cpu"

// The x86-64 psABI levels are cumulative. x/sys/cpu checks XCR0 for AVX and AVX-512.
// https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex
func x86_64Level() string {
	x := &cpu.X86
	if !x.HasCX16 || !x.HasLAHF || !x.HasPOPCNT || !x.HasSSE3 ||
		!x.HasSSE41 || !x.HasSSE42 || !x.HasSSSE3 {
		return X86_64
	}
	if !x.HasAVX || !x.HasAVX2 || !x.HasBMI1 || !x.HasBMI2 || !x.HasF16C ||
		!x.HasFMA || !x.HasLZCNT || !x.HasMOVBE || !x.HasOSXSAVE {
		return X86_64_V2
	}
	if !x.HasAVX512F || !x.HasAVX512BW || !x.HasAVX512CD || !x.HasAVX512DQ || !x.HasAVX512VL {
		return X86_64_V3
	}
	return X86_64_V4
}
