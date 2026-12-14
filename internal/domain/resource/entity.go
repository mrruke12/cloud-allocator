package resource

type Resources struct {
	CPU  int
	RAM  int
	Disk int
}

func NewResources(cpu, ram, disk int) (Resources, error) {
	r := Resources{
		CPU:  cpu,
		RAM:  ram,
		Disk: disk,
	}

	if err := r.Validate(); err != nil {
		return Resources{}, err
	}

	return r, nil
}

func (r *Resources) Validate() error {
	if r.CPU < 0 || r.RAM < 0 || r.Disk < 0 {
		return ErrorNegativeResources
	}

	return nil
}

func (r *Resources) ValidateNotEmpty() error {
	if err := r.Validate(); err != nil {
		return err
	}

	if r.CPU+r.RAM+r.Disk == 0 {
		return ErrorEmptyResources
	}

	return nil
}
