//engine:simulation

package ecs

import (
	"encoding/binary"
	"slices"
)

// archetypes is the archetypes of a world, the first the archetype of no component.
type archetypes struct {
	// list is the archetypes, by their id.
	list []*archetype
	// index is each archetype by its type: the ids of the entities of its components, one after
	// another.
	index map[string]*archetype

	// key is the memory of the last type looked up, reused by the next.
	key []byte
}

// empty returns the archetype of no component, made the first time.
func (a *archetypes) empty() *archetype {
	if len(a.list) == 0 {
		return a.register()
	}

	return a.list[0]
}

// with returns the archetype of the components of the archetype and the component, through the
// edge of the component.
func (a *archetypes) with(from *archetype, c component) *archetype {
	if to := from.edges[c.entity].add; to != nil {
		return to
	}

	at, _ := from.search(c)
	to := a.register(from.components[:at], []component{c}, from.components[at:])
	from.link(c, to)

	return to
}

// without returns the archetype of the components of the archetype but the component, which it
// has, through the edge of the component.
func (a *archetypes) without(from *archetype, c component) *archetype {
	if to := from.edges[c.entity].remove; to != nil {
		return to
	}

	at, _ := from.search(c)
	to := a.register(from.components[:at], from.components[at+1:])
	to.link(c, from)

	return to
}

// register returns the archetype of the components of the parts, one part after another, ordered
// by their entities, made the first time. The parts are read and never kept, so the key is written
// from them and the components are joined into a slice of their own only for an archetype new to
// the world.
func (a *archetypes) register(parts ...[]component) *archetype {
	key := a.keyOf(parts...)
	if found, ok := a.index[string(key)]; ok {
		return found
	}

	if a.index == nil {
		a.index = map[string]*archetype{}
	}

	created := newArchetype(archetypeID(len(a.list)), slices.Concat(parts...))
	a.list = append(a.list, created)
	a.index[string(key)] = created

	return created
}

// keyOf returns the key of the type of the components of the parts in the index: the ids of their
// entities, one after another, written into memory the next key reuses.
func (a *archetypes) keyOf(parts ...[]component) []byte {
	a.key = a.key[:0]
	for _, part := range parts {
		for _, c := range part {
			a.key = binary.LittleEndian.AppendUint64(a.key, c.entity.id)
		}
	}

	return a.key
}
