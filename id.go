//engine:simulation

package ecs

const (
	// pairFlag is the bit of the id of a pair, set in no other id.
	pairFlag = id(1) << 63
	// relationShift is the bit the index of the relation of a pair starts at, above the index of
	// its target.
	relationShift = 32
)

// id is what a component is known by in the archetypes of a world, which keep their components
// ordered by it: the id of the entity a component type is, or the id of a pair. A pair is the flag,
// the index of its relation and the index of its target, without their generations, so the pairs
// of a relation lie together after every component type, by their targets.
type id uint64

// pairWith returns the id of the pair of the relation of this id and the target. A relation is a
// component type, an entity made before the world holds anything much, so its index never reaches
// the flag.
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
