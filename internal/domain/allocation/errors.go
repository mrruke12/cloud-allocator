package allocation

import "errors"

var (
	ErrorEmptyAllocation    = errors.New("allocation does not request any resources")
	ErrorNegativeExpiration = errors.New("allocation expiration must be in the future")
)
