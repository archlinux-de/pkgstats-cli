package system

import (
	"strings"

	"golang.org/x/sys/cpu"
)

func (s *System) GetCpuArchitecture() (string, error) {
	// A 32-bit kernel can report armv7l even on a 64-bit CPU.
	arm := &cpu.ARM
	if arm.HasPMULL || arm.HasCRC32 || arm.HasAES || arm.HasSHA1 || arm.HasSHA2 {
		return AARCH64, nil
	}

	machine, err := s.GetArchitecture()
	if err != nil {
		return "", err
	}
	switch {
	case machine == AARCH64 || machine == "armv8l":
		return AARCH64, nil
	case strings.HasPrefix(machine, ARMV7):
		return ARMV7, nil
	case strings.HasPrefix(machine, ARMV6):
		return ARMV6, nil
	default:
		return ARMV5, nil
	}
}
