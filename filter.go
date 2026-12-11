//engine:simulation

package ecs

import "reflect"

// unlisted is the index of an archetype a filter examined and does not list.
const unlisted = -1

const (
	// matchComponent matches the archetypes that have a component type.
	matchComponent termMatch = iota
	// matchPair matches the archetypes that have the pair of a relation and a target, while the
	// target is alive.
	matchPair
	// matchRelation matches the archetypes that have a pair of a relation, of any target.
	matchRelation
)

// filter is the archetypes a query matches: those with every component it includes and none it
// excludes, listed as the world makes them. A type or a pair the world was never given is looked
// for again each time: no archetype made before it was given can hold it, so the archetypes already
// examined stay as they were listed. Once the target of a pair it includes ends, it lists none.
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

	// targeted reports whether the filter includes the pair of a target, which only the end of a
	// target changes.
	targeted bool
	// epoch is the epoch of the world at the last expire.
	epoch int
}

// newFilter returns the filter of the archetypes of the world with the components of the terms.
func newFilter(world *World, terms ...term) filter {
	return filter{world: world, included: terms}
}

// with narrows the filter to the archetypes that have the component of the term too, examined
// again from the first.
func (f *filter) with(t term) {
	f.included = append(f.included, t)
	f.target(t)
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

// isCurrent reports whether the world made no archetype since the last refresh, nor, for a filter
// that includes the pair of a target, ended a target, so the archetypes listed are still those the
// filter matches.
func (f *filter) isCurrent() bool {
	return len(f.index) == len(f.world.archetypes.list) && (!f.targeted || f.epoch == f.world.epoch)
}

// expire forgets the archetypes listed once the target of a pair the filter includes has ended, and
// reports whether it did. A target never comes back, so the archetypes examined again are listed
// none, and the filter forgets nothing more.
func (f *filter) expire() bool {
	f.epoch = f.world.epoch

	if len(f.list) == 0 {
		return false
	}

	for _, t := range f.included {
		if t.isExpired(f.world) {
			f.clear()

			return true
		}
	}

	return false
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

// target records whether the term is of the pair of a target.
func (f *filter) target(t term) {
	f.targeted = f.targeted || t.match == matchPair
}

// clear forgets the archetypes examined.
func (f *filter) clear() {
	clear(f.list)
	f.list, f.index = f.list[:0], f.index[:0]
}

// resolve looks up the components of the terms the world was given since the last refresh.
func (f *filter) resolve() {
	for i := range f.included {
		f.included[i].resolve(&f.world.components)
	}
	for i := range f.excluded {
		f.excluded[i].resolve(&f.world.components)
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
		if !t.found || t.isExpired(f.world) || !t.in(a) {
			return false
		}
	}
	for _, t := range f.excluded {
		if t.found && t.in(a) {
			return false
		}
	}

	return true
}

// term is a component a filter includes or excludes: its type, how it matches, the target of a
// pair, and its component once the world was given the type, or the pair.
type term struct {
	kind   reflect.Type
	match  termMatch
	target Entity

	component component
	found     bool
}

// termFor returns the term of the component of type T, its component looked up once the world is
// given the type.
func termFor[T any]() term {
	return term{kind: reflect.TypeFor[T](), match: matchComponent}
}

// pairTermFor returns the term of the pair of the relation T and the target, its component looked
// up once the world is given the pair.
func pairTermFor[T any](target Entity) term {
	return term{kind: reflect.TypeFor[T](), match: matchPair, target: target}
}

// relationTermFor returns the term of the pairs of the relation T, of any target, the component of
// the relation looked up once the world is given the type.
func relationTermFor[T any]() term {
	return term{kind: reflect.TypeFor[T](), match: matchRelation}
}

// resolve looks up the component of the term where it was not found yet: that of the pair for a
// term of a pair, that of the type for any other.
func (t *term) resolve(components *components) {
	if t.found {
		return
	}

	c, ok := components.get(t.kind)
	if ok && t.match == matchPair {
		c, ok = components.getPair(c.id.pairWith(t.target))
	}

	t.component, t.found = c, ok
}

// isExpired reports whether the term is of a pair whose target the world no longer contains, so it
// matches no archetype again.
func (t *term) isExpired(world *World) bool {
	return t.match == matchPair && !world.Contains(t.target)
}

// in reports whether the archetype has the component of the term, found: a pair of its relation
// for a term of the pairs of a relation.
func (t *term) in(a *archetype) bool {
	if t.match == matchRelation {
		return a.hasPairs(t.component.id)
	}

	return a.has(t.component)
}

// termMatch is how a term matches an archetype.
type termMatch uint8
