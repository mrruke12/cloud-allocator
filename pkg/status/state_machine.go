package status

import "errors"

var (
	ErrorInvalidTransition = errors.New("invalid status transition")
)

type StateMachine[T ~string] struct {
	transitions map[T][]T
}

func NewStateMachine[T ~string](transitions map[T][]T) *StateMachine[T] {
	m := StateMachine[T]{
		transitions: make(map[T][]T),
	}

	for k, v := range transitions {
		m.transitions[k] = v
	}

	return &m
}

func (m *StateMachine[T]) CanTransit[K ~string](from, to K) error {
	validTo, exists := m.transitions[T(from)]
	if !exists {
		return ErrorInvalidTransition
	}

	for _, k := range validTo {
		if k == T(to) {
			return nil
		}
	}

	return ErrorInvalidTransition
}
