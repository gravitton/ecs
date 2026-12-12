package ecs

import "errors"

var (
	// ErrNoTerm is wrapped by the panic of a query's Pair or Pairs of a type of which it has no term
	// left unbound.
	ErrNoTerm = errors.New("ecs: no term of the type")
	// ErrOtherWorld is the panic of a batch change given a batch of a query of another world.
	ErrOtherWorld = errors.New("ecs: batch of another world")
	// ErrTwoWildcards is wrapped by the panic of a query's Pairs called a second time.
	ErrTwoWildcards = errors.New("ecs: second wildcard of a query")
)
