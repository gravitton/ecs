//engine:simulation

package ecs

// entities is the index of the entities of a world: the slots, by their index, the slot of index
// zero no entity's. A slot alive holds its entity. A slot deleted holds the next generation of
// its entity with the index of the slot deleted before it, zero for none, so the slots deleted
// form a list from the one deleted last, which New takes first.
type entities struct {
	slots []Entity
	free  uint32

	alive int
}

// newEntities returns an index of no entity.
func newEntities() entities {
	return entities{slots: []Entity{{}}}
}

// len returns the number of entities alive.
func (e *entities) len() int {
	return e.alive
}

// new returns an entity made alive: in the slot deleted last, or in a slot of its own.
func (e *entities) new() Entity {
	e.alive++
	if e.free == 0 {
		entity := Entity{}.at(uint32(len(e.slots)))
		e.slots = append(e.slots, entity)

		return entity
	}

	slot := &e.slots[e.free]
	e.free, *slot = slot.index(), slot.at(e.free)

	return *slot
}

// delete makes the entity dead, its slot the first to be made alive again. A stale entity is
// left alone.
func (e *entities) delete(entity Entity) {
	if !e.contains(entity) {
		return
	}

	e.alive--
	e.slots[entity.index()] = entity.next().at(e.free)
	e.free = entity.index()
}

// contains reports whether the entity is alive. A slot deleted holds the index of another slot,
// never its own, so no handle of it equals what it holds, whatever its generation.
func (e *entities) contains(entity Entity) bool {
	index := int(entity.index())

	return index != 0 && index < len(e.slots) && e.slots[index] == entity
}
