//engine:simulation

package ecs

import "reflect"

// unlisted is the index of an archetype a filter examined and does not list.
const unlisted = -1

// filter is the archetypes a query matches: those with every component it includes and none it
// excludes, listed as the world makes them. A type the world was never given is looked for again
// each time: no archetype made before it was given can hold it, so the archetypes already examined
// stay as they were listed.
type filter struct {
	// world is the world of the archetypes.
	world *World

	// included is the components every archetype listed has, the components of the query first.
	included []term
	// excluded is the components no archetype listed has.
	excluded []term

	// list is the archetypes matched, in the order the world made them.
	list []*archetype
	// index is the index in the list of each archetype examined, by its id, unlisted for one not
	// matched; its length is the number of archetypes examined.
	index []int
}

// newFilter returns the filter of the archetypes of the world with the components of the terms.
func newFilter(world *World, terms ...term) filter {
	return filter{world: world, included: terms}
}

// with narrows the filter to the archetypes that have the component of the term too, examined
// again from the first.
func (f *filter) with(t term) {
	f.included = append(f.included, t)
	f.clear()
}

// without narrows the filter to the archetypes that lack the component of the term, examined again
// from the first.
func (f *filter) without(t term) {
	f.excluded = append(f.excluded, t)
	f.clear()
}

// refresh examines the archetypes the world made since the last refresh and returns those it
// lists.
func (f *filter) refresh() []*archetype {
	examined := len(f.index)
	f.resolve()

	listed := len(f.list)
	for _, a := range f.world.archetypes.list[examined:] {
		f.examine(a)
	}

	return f.list[listed:]
}

// isCurrent reports whether the world made no archetype since the last refresh, so the archetypes
// listed are still those the filter matches.
func (f *filter) isCurrent() bool {
	return len(f.index) == len(f.world.archetypes.list)
}

// len returns the number of entities of the archetypes listed by the last refresh.
func (f *filter) len() int {
	count := 0
	for _, a := range f.list {
		count += len(a.entities)
	}

	return count
}

// locate returns the index in the list of the archetype of the entity, as the last refresh listed
// it, and the row of the entity there, and false where the entity is not alive or not listed.
func (f *filter) locate(entity Entity) (int, archetypeRow, bool) {
	if !f.world.Contains(entity) {
		return 0, 0, false
	}

	at := f.world.entityIndex[entity.index()]
	index := f.index[at.archetype]

	return index, at.row, index != unlisted
}

// clear forgets the archetypes examined.
func (f *filter) clear() {
	clear(f.list)
	f.list, f.index = f.list[:0], f.index[:0]
}

// resolve looks up the components of the terms the world was given since the last refresh.
func (f *filter) resolve() {
	for i := range f.included {
		f.included[i].resolve(f.world.components)
	}
	for i := range f.excluded {
		f.excluded[i].resolve(f.world.components)
	}
}

// examine records the index of the archetype, the next the world made, appending it to the list
// where the filter matches it.
func (f *filter) examine(a *archetype) {
	if f.matches(a) {
		f.index = append(f.index, len(f.list))
		f.list = append(f.list, a)
	} else {
		f.index = append(f.index, unlisted)
	}
}

// matches reports whether the archetype has every component included and none excluded.
func (f *filter) matches(a *archetype) bool {
	for _, t := range f.included {
		if !t.found || !a.has(t.component) {
			return false
		}
	}
	for _, t := range f.excluded {
		if t.found && a.has(t.component) {
			return false
		}
	}

	return true
}

// term is a component a filter includes or excludes: its type, and its component once the world
// was given the type.
type term struct {
	kind reflect.Type

	component component
	found     bool
}

// termFor returns the term of the component of type T, its component looked up once the world is
// given the type.
func termFor[T any]() term {
	return term{kind: reflect.TypeFor[T]()}
}

// resolve looks up the component of the term where it was not found yet.
func (t *term) resolve(components components) {
	if !t.found {
		t.component, t.found = components.get(t.kind)
	}
}
