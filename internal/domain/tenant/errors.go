package tenant

import "errors"

var (
	ErrorQuotaExceeded = errors.New("tenant quota exceeded")
	ErrorNotFound      = errors.New("tenant is not found")
)
