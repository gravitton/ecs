//engine:simulation

package ecs

import "strconv"

const (
	// generationShift is the bit the generation of an id starts at, above its index.
	generationShift = 32
	// indexMask and generationMask are the bits of the index and of the generation of an
	// entity. A pair keeps the index of its relation in the bits above them instead.
	indexMask      = 1<<generationShift - 1
	generationMask = 0xffff << generationShift
)

// Entity is a handle to an entity of a world: its index, and the generation of its slot, so a
// handle to a deleted entity is stale. A generation wraps after 65 536 deletes of one slot,
// when a stale handle names the entity in it again. An entity is plain data, so a handle is kept in
// the state of a simulation. The zero Entity is no entity.
type Entity struct {
	id id
}

// IsZero reports whether the entity is the zero Entity, no entity.
func (e Entity) IsZero() bool {
	return e.id == 0
}

// String returns the index of the entity and the generation of its slot, a v between them.
func (e Entity) String() string {
	return strconv.FormatUint(uint64(e.index()), 10) + "v" + strconv.FormatUint(uint64(e.generation()), 10)
}

// index returns the slot of the entity in a world.
func (e Entity) index() uint32 {
	return uint32(e.id & indexMask)
}

// generation returns how many times the slot of the entity was deleted before it, wrapped.
func (e Entity) generation() uint16 {
	return uint16(e.id >> generationShift)
}

// next returns the entity of the next generation of its slot.
func (e Entity) next() Entity {
	return Entity{id: e.id&^generationMask | (e.id+1<<generationShift)&generationMask}
}

// at returns the entity of the same generation with the index.
func (e Entity) at(index uint32) Entity {
	return Entity{id: e.id&^indexMask | id(index)}
}

// isComponent reports whether the entity is a component type, by its index.
func (e Entity) isComponent() bool {
	return e.index() >= componentFloor
}
