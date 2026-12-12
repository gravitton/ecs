package ecs

// reservedSlots is the number of slots no entity takes: slot zero alone, so the zero Entity is no
// entity.
const reservedSlots = 1

// pool is the ids of the entities of a world: the slots, by their index, the
// reserved ones no entity's, and the number of component types, each an entity of its own index
// and of no generation, never deleted. A slot alive holds its entity. A slot deleted holds the next
// generation of its entity with the index of the slot deleted before it, zero for none, so the
// slots deleted form a list from the one deleted last, which New takes first.
type pool struct {
	slots []Entity
	free  uint32

	alive      int
	components uint32
}

// len returns the number of entities alive.
func (e *pool) len() int {
	return e.alive
}

// new returns an entity made alive: in the slot deleted last, or in a slot of its own.
func (e *pool) new() Entity {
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
func (e *pool) grow() Entity {
	if len(e.slots) == 0 {
		e.slots = make([]Entity, reservedSlots)
	}

	entity := Entity{}.at(uint32(len(e.slots)))
	e.slots = append(e.slots, entity)

	return entity
}

// newComponent returns the entity of a component type made, below the types made before it.
func (e *pool) newComponent() Entity {
	entity := Entity{}.at(componentTop - e.components)
	e.components++

	return entity
}

// delete makes the entity, alive, dead, its slot the first to be made alive again.
func (e *pool) delete(entity Entity) {
	e.alive--
	e.slots[entity.index()] = entity.next().at(e.free)
	e.free = entity.index()
}

// get returns the entity of the index, alive: a component type, or the entity in the slot, the zero
// Entity for a reserved one.
func (e *pool) get(index uint32) Entity {
	if index >= componentFloor {
		return Entity{}.at(index)
	}

	if index < reservedSlots {
		return Entity{}
	}

	return e.slots[index]
}

// isAlive reports whether the entity of the index is alive: a component type, or the entity in its
// slot, which holds its own index where a slot deleted holds another.
func (e *pool) isAlive(index uint32) bool {
	if index >= componentFloor {
		return true
	}

	return index >= reservedSlots && int(index) < len(e.slots) && e.slots[index].index() == index
}

// contains reports whether the entity is alive: a component type made, or the entity in its slot.
// A slot deleted holds the index of another slot, never its own, so no handle of it equals what it
// holds, whatever its generation.
func (e *pool) contains(entity Entity) bool {
	index := entity.index()
	if int(index) < len(e.slots) {
		return index >= reservedSlots && e.slots[index] == entity
	}

	return index >= componentFloor && entity == Entity{}.at(index) && componentTop-index < e.components
}

// snapshot passes the slots, the slot deleted last and the number of entities alive to the
// visitor; the component types are none of them.
func (e *pool) snapshot(visitor Visitor) {
	visitor.Visit(&e.slots)
	visitor.Visit(&e.free)
	visitor.Visit(&e.alive)
}
