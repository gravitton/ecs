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

	// scratch is memory reused from one call to the next, holding nothing between them: the key
	// of a type, the components of a type joined by with or without, and the ids of the archetypes
	// a snapshot visits.
	scratch struct {
		key        []byte
		components []component
		occupied   []archetypeID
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

// snapshot passes to the visitor the ids of the archetypes that hold entities of the pool, in
// the order made, then the entities and the columns of each, and records where each entity lies in
// the locations. A restore empties every other archetype, those of the component types left as
// they are, and stops at the first id of an archetype never made, a capture of another world's.
func (a *archetypes) snapshot(visitor Visitor, locations *locations) {
	a.scratch.occupied = a.appendOccupied(a.scratch.occupied[:0])
	visitor.Visit(&a.scratch.occupied)

	if a.contains(a.scratch.occupied) {
		a.keep(a.scratch.occupied)
		for _, id := range a.scratch.occupied {
			a.list[id].snapshot(visitor)
			locations.relocate(a.list[id])
		}
	}

	a.scratch.occupied = a.scratch.occupied[:0]
}

// appendOccupied appends the ids of the archetypes that hold entities of the pool, the component
// types left out, to dst in the order made, and returns the extended slice.
func (a *archetypes) appendOccupied(dst []archetypeID) []archetypeID {
	for _, archetype := range a.list {
		if len(archetype.entities) > 0 && !archetype.holdsComponents() {
			dst = append(dst, archetype.id)
		}
	}

	return dst
}

// contains reports whether every id, in the order made, is the id of an archetype made.
func (a *archetypes) contains(ids []archetypeID) bool {
	return len(ids) == 0 || int(ids[len(ids)-1]) < len(a.list)
}

// keep empties every archetype but those of the ids, in the order made, and those of the component
// types, which are kept as they are.
func (a *archetypes) keep(ids []archetypeID) {
	next := 0
	for _, archetype := range a.list {
		if next < len(ids) && ids[next] == archetype.id {
			next++
			continue
		}

		if !archetype.holdsComponents() {
			archetype.clear()
		}
	}
}

// archetype is the entities of one type, a set of components, held as a table: a row for each
// entity and a column for each component, the element of an entity in a column at its row.
type archetype struct {
	// id is the id of the archetype, its place among the archetypes of its world.
	id archetypeID
	// components is the type of the archetype: its components, ordered by their ids.
	components []component

	// entities is the entities of the archetype, by their row.
	entities []Entity
	// columns is the column of each component, in the order of components.
	columns []column
}

// archetypeID is the id of an archetype: its place among the archetypes of its world.
type archetypeID uint32

// archetypeRow is the row of an entity in the table of its archetype: its place among the entities
// of the archetype, and of its elements in the columns.
type archetypeRow uint32

// newArchetype returns the archetype of the id, of the components.
func newArchetype(id archetypeID, components []component) *archetype {
	return &archetype{
		id:         id,
		components: components,
		columns:    columnsOf(components),
	}
}

// extend appends the number of rows with the zero element of every component, and returns their
// slots among the entities, to be filled.
func (a *archetype) extend(count int) []Entity {
	first := len(a.entities)
	a.entities = append(a.entities, make([]Entity, count)...)

	for _, c := range a.columns {
		c.extend(count)
	}

	return a.entities[first:]
}

// appendRow appends the entity with its elements at the row of the archetype it comes from, for
// the components both archetypes have, and the zero element of every other component, and returns
// its row. It walks the components of both in their order at once, so every column holds a row for
// each entity.
func (a *archetype) appendRow(entity Entity, from *archetype, row archetypeRow) archetypeRow {
	a.entities = append(a.entities, entity)

	at := 0
	for i, c := range a.components {
		for at < len(from.components) && from.components[at].id < c.id {
			at++
		}
		if at < len(from.components) && from.components[at].id == c.id {
			a.columns[i].appendRow(from.columns[at], row)
		} else {
			a.columns[i].extend(1)
		}
	}

	return archetypeRow(len(a.entities) - 1)
}

// appendArchetype appends every entity of the archetype they come from with its elements, for the
// components both archetypes have, and the zero element of every other component, and returns the
// row of the first. It walks the components of both in their order at once, as appendRow does.
func (a *archetype) appendArchetype(from *archetype) archetypeRow {
	first := archetypeRow(len(a.entities))
	a.entities = append(a.entities, from.entities...)

	at := 0
	for i, c := range a.components {
		for at < len(from.components) && from.components[at].id < c.id {
			at++
		}
		if at < len(from.components) && from.components[at].id == c.id {
			a.columns[i].appendColumn(from.columns[at])
		} else {
			a.columns[i].extend(len(from.entities))
		}
	}

	return first
}

// remove takes the entity at the row out with its elements, the last entity moved into its
// place, and returns the entity moved, and false where the row was the last.
func (a *archetype) remove(row archetypeRow) (Entity, bool) {
	last := archetypeRow(len(a.entities) - 1)
	moved := a.entities[last]

	a.entities[row] = moved
	a.entities = a.entities[:last]

	for _, c := range a.columns {
		c.remove(row)
	}

	return moved, row != last
}

// clear takes every entity out with its elements.
func (a *archetype) clear() {
	clear(a.entities)
	a.entities = a.entities[:0]

	for _, c := range a.columns {
		c.clear()
	}
}

// has reports whether the entities of the archetype have the component.
func (a *archetype) has(c component) bool {
	_, ok := a.search(c.id)

	return ok
}

// hasPairs reports whether the entities of the archetype have a pair of the relation of the id, of
// any target.
func (a *archetype) hasPairs(relation id) bool {
	return len(a.pairs(relation)) > 0
}

// pairs returns the pairs of the relation of the id the archetype has, by their targets. The pairs
// of a relation lie together, from the place its pair of no target would take.
func (a *archetype) pairs(relation id) []component {
	first, _ := a.search(relation.pairWith(Entity{}))

	end := first
	for end < len(a.components) && a.components[end].id.isPairOf(relation) {
		end++
	}

	return a.components[first:end]
}

// holdsComponents reports whether the entities of the archetype are component types, which share an
// archetype with no other entity.
func (a *archetype) holdsComponents() bool {
	return len(a.entities) > 0 && a.entities[0].isComponent()
}

// get returns the element of the component of the entity at the row, nil where the archetype
// has no such component.
func (a *archetype) get[T any](c component, row archetypeRow) *T {
	col, ok := a.lookupColumn[T](c)
	if !ok {
		return nil
	}

	return col.get(row)
}

// set stores the value as the element of the component, which the archetype has, of the entity at
// the row.
func (a *archetype) set[T any](c component, row archetypeRow, value T) {
	col, _ := a.lookupColumn[T](c)
	col.set(row, value)
}

// fill stores the value as the element of the component, which the archetype has, of every entity
// from the first row to the last.
func (a *archetype) fill[T any](c component, first archetypeRow, value T) {
	col, _ := a.lookupColumn[T](c)
	col.fill(first, value)
}

// lookupColumn returns the column of the component, of type T, and false where the archetype has
// none.
func (a *archetype) lookupColumn[T any](c component) (*typedColumn[T], bool) {
	col, ok := a.search(c.id)
	if !ok {
		return nil, false
	}

	return a.columns[col].(*typedColumn[T]), true
}

// search returns the column of the component of the id in the archetype, found among its
// components, which are ordered by their ids as the columns are, and false where the archetype has
// none, the column it would take then.
func (a *archetype) search(id id) (int, bool) {
	for i, other := range a.components {
		if other.id >= id {
			return i, other.id == id
		}
	}

	return len(a.components), false
}

// snapshot passes the entities of the archetype and the elements of every column to the visitor.
func (a *archetype) snapshot(visitor Visitor) {
	visitor.Visit(&a.entities)
	for _, c := range a.columns {
		c.snapshot(visitor)
	}
}

// locations is where the entities of a world lie, by their index: those of the slots of the pool,
// and the component types apart, from the first made.
type locations struct {
	slots      []location
	components []location
}

// at returns where the entity of the index, alive, lies.
func (l *locations) at(index uint32) *location {
	if int(index) < len(l.slots) {
		return &l.slots[index]
	}

	return &l.components[componentTop-index]
}

// set records where the entity of the index lies, the first entity of its index or not.
func (l *locations) set(index uint32, at location) {
	switch {
	case int(index) < len(l.slots):
		l.slots[index] = at
	case index >= componentFloor:
		*l.grown(&l.components, int(componentTop-index)) = at
	default:
		*l.grown(&l.slots, int(index)) = at
	}
}

// relocate records where every entity of the archetype lies, each at its row.
func (l *locations) relocate(a *archetype) {
	for row, entity := range a.entities {
		l.set(entity.index(), location{archetype: a.id, row: archetypeRow(row)})
	}
}

// grown returns the location at the position of the list, the list grown to hold it.
func (l *locations) grown(list *[]location, position int) *location {
	if missing := position + 1 - len(*list); missing > 0 {
		*list = append(*list, make([]location, missing)...)
	}

	return &(*list)[position]
}

// location is where the components of an entity lie: the id of its archetype, and its row in the
// table the archetype is, plain data.
type location struct {
	archetype archetypeID
	row       archetypeRow
}
