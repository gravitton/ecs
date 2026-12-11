//engine:simulation

package ecs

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
