package allocation

import "cloud-allocator/pkg/status"

type Status string

const (
	StatusReserved  Status = "reserved"
	StatusExpired   Status = "expired"
	StatusCancelled Status = "cancelled"
	StatusAllocated Status = "allocated"
	StatusReleased  Status = "released"
)

var transitions = status.NewStateMachine(map[Status][]Status{
	StatusReserved: {
		StatusExpired,
		StatusCancelled,
		StatusAllocated,
	},
	StatusAllocated: {
		StatusReleased,
	},
})
