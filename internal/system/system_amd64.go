package system

func (s *System) GetCpuArchitecture() (string, error) {
	return x86_64Level(), nil
}
