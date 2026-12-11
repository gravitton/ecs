//engine:simulation

package ecs

// reservedSlots is the number of slots no entity takes: slot zero alone, so the zero Entity is no
// entity.
const reservedSlots = 1

// entities is the pool of the ids of the entities of a world: the slots, by their index, the
// reserved ones no entity's. A slot alive holds its entity. A slot deleted holds the next
// generation of its entity with the index of the slot deleted before it, zero for none, so the
// slots deleted form a list from the one deleted last, which New takes first.
type entities struct {
	slots []Entity
	free  uint32

	alive int
}

// len returns the number of entities alive.
func (e *entities) len() int {
	return e.alive
}

// new returns an entity made alive: in the slot deleted last, or in a slot of its own.
func (e *entities) new() Entity {
	e.alive++
	if e.free == 0 {
		return e.grow()
	}

	slot := &e.slots[e.free]
	e.free, *slot = slot.index(), slot.at(e.free)

	return *slot
}

// grow returns an entity in a slot of its own, after the reserved slots, which a pool of no slot
// makes first.
func (e *entities) grow() Entity {
	if len(e.slots) == 0 {
		e.slots = make([]Entity, reservedSlots)
	}

	entity := Entity{}.at(uint32(len(e.slots)))
	e.slots = append(e.slots, entity)

	return entity
}

// delete makes the entity, alive, dead, its slot the first to be made alive again.
func (e *entities) delete(entity Entity) {
	e.alive--
	e.slots[entity.index()] = entity.next().at(e.free)
	e.free = entity.index()
}

// get returns the entity in the slot of the index, alive, the zero Entity for a reserved one.
func (e *entities) get(index uint32) Entity {
	return e.slots[index]
}

// contains reports whether the entity is alive. A slot deleted holds the index of another slot,
// never its own, so no handle of it equals what it holds, whatever its generation.
func (e *entities) contains(entity Entity) bool {
	index := int(entity.index())

	return index >= reservedSlots && index < len(e.slots) && e.slots[index] == entity
}
