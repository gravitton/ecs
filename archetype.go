//engine:simulation

package ecs

// archetype is the entities of one type, a set of components, held as a table: a row for each
// entity and a column for each component, the element of an entity in a column at its row.
type archetype struct {
	// id is the id of the archetype, its place among the archetypes of its world.
	id archetypeID
	// components is the type of the archetype: its components, ordered by their entities.
	components []component

	// entities is the entities of the archetype, by their row.
	entities []Entity
	// columns is the column of each component, in the order of components.
	columns []column

	// edges is, for the entity of a component, the archetype of one component more and of one
	// less, each remembered once found.
	edges map[Entity]edge
}

// newArchetype returns the archetype of the id, of the components.
func newArchetype(id archetypeID, components []component) *archetype {
	a := &archetype{
		id:         id,
		components: components,
		columns:    make([]column, len(components)),
		edges:      map[Entity]edge{},
	}
	for i, c := range components {
		a.columns[i] = c.newColumn()
	}

	return a
}

// appendEntity appends the entity, its elements to be appended to the columns after, and returns
// its row.
func (a *archetype) appendEntity(entity Entity) archetypeRow {
	a.entities = append(a.entities, entity)

	return archetypeRow(len(a.entities) - 1)
}

// removeEntity takes the entity at the row out with its elements, the last entity moved into its
// place, and returns the entity moved, and false where the row was the last.
func (a *archetype) removeEntity(row archetypeRow) (Entity, bool) {
	last := archetypeRow(len(a.entities) - 1)
	moved := a.entities[last]
	a.entities[row] = moved
	a.entities = a.entities[:last]
	for _, c := range a.columns {
		c.remove(row)
	}

	return moved, row != last
}

// has reports whether the entities of the archetype have the component.
func (a *archetype) has(c component) bool {
	_, ok := a.search(c)

	return ok
}

// get returns the element of the component of the entity at the row, nil where the archetype
// has no such component.
func (a *archetype) get[T any](c component, row archetypeRow) *T {
	column, ok := a.lookupColumn[T](c)
	if !ok {
		return nil
	}

	return column.get(row)
}

// appendFrom appends the elements of the entity at the row of the archetype it comes from, for the
// components both archetypes have, and the zero element of every other component, walking the
// components of both in their order at once, so every column holds a row for each entity.
func (a *archetype) appendFrom(from *archetype, row archetypeRow) {
	at := 0
	for i, c := range a.components {
		for at < len(from.components) && from.components[at].entity.id < c.entity.id {
			at++
		}
		if at < len(from.components) && from.components[at].entity == c.entity {
			a.columns[i].appendFrom(from.columns[at], row)
		} else {
			a.columns[i].appendZero()
		}
	}
}

// link joins the archetype and the one of the component more by the edges of the component.
func (a *archetype) link(c component, to *archetype) {
	added := a.edges[c.entity]
	added.add = to
	a.edges[c.entity] = added

	removed := to.edges[c.entity]
	removed.remove = a
	to.edges[c.entity] = removed
}

// lookupColumn returns the column of the component, of type T, and false where the archetype has
// none.
func (a *archetype) lookupColumn[T any](c component) (*typedColumn[T], bool) {
	column, ok := a.search(c)
	if !ok {
		return nil, false
	}

	return a.columns[column].(*typedColumn[T]), true
}

// search returns the column of the component in the archetype, found among its components,
// which are ordered by the ids of their entities as the columns are, and false where the archetype
// has none, the column it would take then.
func (a *archetype) search(c component) (int, bool) {
	for i, other := range a.components {
		if other.entity.id >= c.entity.id {
			return i, other.entity == c.entity
		}
	}

	return len(a.components), false
}

// edge is the archetypes an archetype leads to through a component: the one of the component
// more, and the one of it less, nil until found.
type edge struct {
	add    *archetype
	remove *archetype
}

// archetypeID is the id of an archetype: its place among the archetypes of its world.
type archetypeID uint32

// archetypeRow is the row of an entity in the table of its archetype: its place among the entities
// of the archetype, and of its elements in the columns.
type archetypeRow uint32
