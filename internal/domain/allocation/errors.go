package allocation

import "errors"

var (
	ErrorNotFound           = errors.New("allocation is not found")
	ErrorNegativeExpiration = errors.New("allocation expiration must be in the future")
)
