package node

import "cloud-allocator/pkg/status"

type Status string

const (
	StatusActive      Status = "active"
	StatusMaintenance Status = "maintenance"
)

var transitions = status.NewStateMachine(map[Status][]Status{
	StatusActive:      {StatusMaintenance},
	StatusMaintenance: {StatusActive},
})
