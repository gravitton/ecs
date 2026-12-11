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

	// scratch is memory reused from one lookup to the next, holding nothing between them: the key
	// of a type, and the components of a type joined by with or without.
	scratch struct {
		key        []byte
		components []component
	}
}

// empty returns the archetype of no component, made the first time.
func (a *archetypes) empty() *archetype {
	if len(a.list) == 0 {
		return a.register(nil)
	}

	return a.list[0]
}

// with returns the archetype of the components of the archetype and the components, found by its
// type.
func (a *archetypes) with(from *archetype, components []component) *archetype {
	a.scratch.components = append(a.scratch.components[:0], from.components...)
	for _, c := range components {
		if at, found := slices.BinarySearchFunc(a.scratch.components, c, component.compare); !found {
			a.scratch.components = slices.Insert(a.scratch.components, at, c)
		}
	}

	return a.register(a.scratch.components)
}

// without returns the archetype of the components of the archetype but the components, found by
// its type.
func (a *archetypes) without(from *archetype, components []component) *archetype {
	a.scratch.components = append(a.scratch.components[:0], from.components...)
	for _, c := range components {
		if at, found := slices.BinarySearchFunc(a.scratch.components, c, component.compare); found {
			a.scratch.components = slices.Delete(a.scratch.components, at, at+1)
		}
	}

	return a.register(a.scratch.components)
}

// register returns the archetype of the components, ordered by their entities, made the first
// time. The components are read and never kept: an archetype new to the world gets a copy of them.
func (a *archetypes) register(components []component) *archetype {
	key := a.keyOf(components)
	if found, ok := a.index[string(key)]; ok {
		return found
	}

	if a.index == nil {
		a.index = map[string]*archetype{}
	}

	created := newArchetype(archetypeID(len(a.list)), slices.Clone(components))

	a.list = append(a.list, created)
	a.index[string(key)] = created

	return created
}

// keyOf returns the key of the type of the components in the index: the ids of their entities, one
// after another, written into scratch memory the next key reuses.
func (a *archetypes) keyOf(components []component) []byte {
	a.scratch.key = a.scratch.key[:0]
	for _, c := range components {
		a.scratch.key = binary.LittleEndian.AppendUint64(a.scratch.key, c.entity.id)
	}

	return a.scratch.key
}
