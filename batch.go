//engine:simulation

package ecs

// Batch is the entities a query matches, handed to a change of many entities at once, which reaches
// those the query matches as it is made. A batch is taken from a query by its Batch method and kept
// with it; the zero Batch holds no entity.
type Batch struct {
	query query
}

// archetypes returns the archetypes of the entities of the batch, none for the zero Batch. It
// panics with ErrOtherWorld for a batch of a query of another world than the given one.
func (b Batch) archetypes(world *World) []*archetype {
	b.check(world)

	if b.query == nil {
		return nil
	}

	return b.query.archetypes()
}

// check panics with ErrOtherWorld for a batch of a query of another world than the given one.
func (b Batch) check(world *World) {
	if b.query == nil {
		return
	}

	if b.query.world() != world {
		panic(ErrOtherWorld)
	}
}

// query is a query a batch is taken from.
type query interface {
	// world returns the world of the query.
	world() *World
	// archetypes returns the archetypes the query matches, examining those made since it last did.
	archetypes() []*archetype
}
