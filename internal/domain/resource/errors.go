package resource

import "errors"

var (
	ErrorNegativeResources  = errors.New("resources can't be negative")
	ErrorExceedingResources = errors.New("resources exceeding its limits")
)
