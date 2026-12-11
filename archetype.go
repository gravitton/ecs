//engine:simulation

package ecs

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

// get returns the element of the component of the entity at the row, nil where the archetype
// snapshot passes the entities of the archetype and the elements of every column to the visitor.
func (a *archetype) snapshot(visitor Visitor) {
	visitor.Visit(&a.entities)
	for _, c := range a.columns {
		c.snapshot(visitor)
	}
}
