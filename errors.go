package ecs

import "errors"

// ErrOtherWorld is the panic of a batch change given a batch of a query of another world.
var ErrOtherWorld = errors.New("ecs: batch of another world")
