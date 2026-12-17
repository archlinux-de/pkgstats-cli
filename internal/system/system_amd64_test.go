package system_test

import (
	"slices"
	"testing"

	"pkgstats-cli/internal/system"

	"golang.org/x/sys/cpu"
)

func TestGetCpuArchitecture(t *testing.T) {
	cpuArch, err := system.NewSystem().GetCpuArchitecture()
	if err != nil {
		t.Error(err)
	}
	if !slices.Contains([]string{system.X86_64, system.X86_64_V2, system.X86_64_V3, system.X86_64_V4}, cpuArch) {
		t.Error(cpuArch)
	}
}

func TestX86_64Levels(t *testing.T) {
	// Simulate a v4 CPU even on hosts without AVX-512.
	x := &cpu.X86
	saved := *x
	t.Cleanup(func() { *x = saved })

	tests := []struct {
		name string
		flag *bool
		want string
	}{
		{"CMPXCHG16B", &x.HasCX16, system.X86_64},
		{"LAHF-SAHF", &x.HasLAHF, system.X86_64},
		{"POPCNT", &x.HasPOPCNT, system.X86_64},
		{"SSE3", &x.HasSSE3, system.X86_64},
		{"SSE4_1", &x.HasSSE41, system.X86_64},
		{"SSE4_2", &x.HasSSE42, system.X86_64},
		{"SSSE3", &x.HasSSSE3, system.X86_64},
		{"AVX", &x.HasAVX, system.X86_64_V2},
		{"AVX2", &x.HasAVX2, system.X86_64_V2},
		{"BMI1", &x.HasBMI1, system.X86_64_V2},
		{"BMI2", &x.HasBMI2, system.X86_64_V2},
		{"F16C", &x.HasF16C, system.X86_64_V2},
		{"FMA", &x.HasFMA, system.X86_64_V2},
		{"LZCNT", &x.HasLZCNT, system.X86_64_V2},
		{"MOVBE", &x.HasMOVBE, system.X86_64_V2},
		{"OSXSAVE", &x.HasOSXSAVE, system.X86_64_V2},
		{"AVX512F", &x.HasAVX512F, system.X86_64_V3},
		{"AVX512BW", &x.HasAVX512BW, system.X86_64_V3},
		{"AVX512CD", &x.HasAVX512CD, system.X86_64_V3},
		{"AVX512DQ", &x.HasAVX512DQ, system.X86_64_V3},
		{"AVX512VL", &x.HasAVX512VL, system.X86_64_V3},
	}

	for _, tt := range tests {
		*tt.flag = true
	}
	s := system.NewSystem()
	if got, err := s.GetCpuArchitecture(); err != nil || got != system.X86_64_V4 {
		t.Fatalf("all features: got %q, %v, want %s", got, err, system.X86_64_V4)
	}
	for _, tt := range tests {
		*tt.flag = false
		got, err := s.GetCpuArchitecture()
		*tt.flag = true
		if err != nil || got != tt.want {
			t.Errorf("without %s: got %q, %v, want %s", tt.name, got, err, tt.want)
		}
	}
}
