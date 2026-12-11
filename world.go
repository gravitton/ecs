//engine:simulation

package ecs

// World is a set of entities.
type World struct {
	entities entities
}

// NewWorld returns a world of no entity.
func NewWorld() *World {
	return &World{
		entities: newEntities(),
	}
}

// Len returns the number of entities of the world.
func (w *World) Len() int {
	return w.entities.len()
}

// New returns a new entity of the world, in the slot of the entity deleted last where there
// is one.
func (w *World) New() Entity {
	return w.entities.new()
}

// Delete removes the entity from the world; a stale handle and the zero Entity are left alone.
func (w *World) Delete(entity Entity) {
	w.entities.delete(entity)
}

// Contains reports whether the entity is an entity of the world, made and not deleted.
func (w *World) Contains(entity Entity) bool {
	return w.entities.contains(entity)
}
