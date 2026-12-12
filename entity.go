package ecs

import "strconv"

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

// id is what a component is known by in the archetypes of a world, which keep their components
// ordered by it: the id of the entity a component type is, or the id of a pair. A pair is the flag,
// the index of its relation and the index of its target, without their generations, so the pairs
// of a relation lie together after every component type, by their targets.
type id uint64

// pairWith returns the id of the pair of the relation of this id and the target. A relation is a
// component type, whose index is below the bit of the flag once shifted.
func (i id) pairWith(target Entity) id {
	return pairFlag | (i&indexMask)<<relationShift | target.id&indexMask
}

// isPair reports whether the id is the id of a pair.
func (i id) isPair() bool {
	return i&pairFlag != 0
}

// isPairOf reports whether the id is the id of a pair of the relation of the given id, of any
// target.
func (i id) isPairOf(relation id) bool {
	return i&^indexMask == relation.pairWith(Entity{})
}

// target returns the index of the target of the pair the id is.
func (i id) target() uint32 {
	return uint32(i & indexMask)
}

const (
	// generationShift is the bit the generation of an id starts at, above its index.
	generationShift = 32
	// indexMask and generationMask are the bits of the index and of the generation of an
	// entity. A pair keeps the index of its relation in the bits above them instead.
	indexMask      = 1<<generationShift - 1
	generationMask = 0xffff << generationShift
	// pairFlag is the bit of the id of a pair, set in no other id.
	pairFlag = id(1) << 63
	// relationShift is the bit the index of the relation of a pair starts at, above the index of
	// its target.
	relationShift = 32
	// componentTop is the index of the first component type: the types take the indices down from the
	// most a relation of a pair holds, and the entities of the pool up from one, so making a type
	// never changes which slot an entity takes.
	componentTop = 1<<31 - 1
	// componentFloor is the least index a component type takes; an index below it is a slot's.
	componentFloor = 1 << 30
)
