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
	// index is each archetype by its type: the ids of its components, one after another.
	index map[string]*archetype
	// targets is the archetypes that hold a pair of each target, by the index of the target, in
	// the order made. A target's slot reused gives the same pairs, so its list is kept.
	targets map[uint32][]*archetype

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

// withoutTarget returns the archetype of the components of the archetype but its pairs of the
// target, found by its type.
func (a *archetypes) withoutTarget(from *archetype, target uint32) *archetype {
	a.scratch.components = a.scratch.components[:0]
	for _, c := range from.components {
		if !c.id.isPair() || c.id.target() != target {
			a.scratch.components = append(a.scratch.components, c)
		}
	}

	return a.register(a.scratch.components)
}

// related returns the archetypes that hold a pair of the target, by its index.
func (a *archetypes) related(target uint32) []*archetype {
	return a.targets[target]
}

// register returns the archetype of the components, ordered by their ids, made the first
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
	a.addTargets(created)

	return created
}

// addTargets records the archetype, new to the world, as one that holds a pair of each target its
// pairs have, once for each target.
func (a *archetypes) addTargets(created *archetype) {
	for _, c := range created.components {
		if !c.id.isPair() {
			continue
		}

		if a.targets == nil {
			a.targets = map[uint32][]*archetype{}
		}

		target := c.id.target()
		if list := a.targets[target]; len(list) == 0 || list[len(list)-1] != created {
			a.targets[target] = append(list, created)
		}
	}
}

// keyOf returns the key of the type of the components in the index: the ids of the components, one
// after another, written into scratch memory the next key reuses.
func (a *archetypes) keyOf(components []component) []byte {
	a.scratch.key = a.scratch.key[:0]
	for _, c := range components {
		a.scratch.key = binary.LittleEndian.AppendUint64(a.scratch.key, uint64(c.id))
	}

	return a.scratch.key
}
