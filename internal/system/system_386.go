package system

import "golang.org/x/sys/cpu"

func (s *System) GetCpuArchitecture() (string, error) {
	if !hasCMOV() {
		return I586, nil
	}
	// Some 32-bit CPUs such as Core Duo support SSE2 without long mode.
	if !hasLM() || !cpu.X86.HasSSE2 {
		return I686, nil
	}
	return x86_64Level(), nil
}

// Implemented at system_386.s
func hasLM() bool
func hasCMOV() bool
