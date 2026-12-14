package resource

import "errors"

var (
	ErrorNegativeResources  = errors.New("resources can't be negative")
	ErrorExceedingResources = errors.New("resources exceeding its limits")
	ErrorEmptyResources     = errors.New("at least 1 resource type must be not zero")
)
