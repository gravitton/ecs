package ecs

import "errors"

var (
	// ErrNoTerm is the panic of Pair or Pairs of a type of which a query has no term left unbound.
	ErrNoTerm = errors.New("ecs: no term of the type")
	// ErrOtherWorld is the panic of a batch change given a batch of a query of another world.
	ErrOtherWorld = errors.New("ecs: batch of another world")
	// ErrTwoWildcards is the panic of Pairs called a second time on a query.
	ErrTwoWildcards = errors.New("ecs: second wildcard of a query")
)
