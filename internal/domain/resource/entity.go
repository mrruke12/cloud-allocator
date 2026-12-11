package resource

type Resources struct {
	CPU  int
	RAM  int
	Disk int
}

func NewResources(cpu, ram, disk int) (Resources, error) {
	if cpu < 0 || ram < 0 || disk < 0 {
		return Resources{}, ErrorNegativeResources
	}

	return Resources{
		CPU:  cpu,
		RAM:  ram,
		Disk: disk,
	}, nil
}
