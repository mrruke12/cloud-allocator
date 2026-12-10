package allocation

type Status string

const (
	StatusReserved  Status = "reserved"
	StatusExpired   Status = "expired"
	StatusCancelled Status = "cancelled"
	StatusAllocated Status = "allocated"
	StatusReleased  Status = "released"
)
