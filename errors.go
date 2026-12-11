package ecs

import "errors"

var (
	// ErrLocked is the panic of a change that would move or delete an entity while a query is
	// ranged.
	ErrLocked = errors.New("ecs: world locked by a query")
	// ErrOtherWorld is the panic of a batch change given a batch of a query of another world.
	ErrOtherWorld = errors.New("ecs: batch of another world")
)
