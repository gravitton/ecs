//engine:simulation

package ecs

// mapping is what a mapper of any number of components is made of: its world, its components, and
// the archetype they take the entities of each archetype to, found once for each.
type mapping struct {
	// world is the world of the entities mapped.
	world *World

	// components is the components mapped, in the order of their type parameters.
	components []component

	// added is the archetype an entity goes to when given the components, by the id of the
	// archetype it comes from, each found once.
	added map[archetypeID]*archetype
	// removed is the archetype an entity goes to when the components are taken off it, by the id
	// of the archetype it comes from, each found once.
	removed map[archetypeID]*archetype
}

// newMapping returns the mapping of the components of the world.
func newMapping(world *World, components ...component) mapping {
	return mapping{
		world:      world,
		components: components,
		added:      map[archetypeID]*archetype{},
		removed:    map[archetypeID]*archetype{},
	}
}

// new returns an entity made with the components at their zero value in one move, and its
// archetype and its row there.
func (m *mapping) new() (Entity, *archetype, archetypeRow) {
	to := m.with(m.world.archetypes.empty())
	entity, row := m.world.new(to)

	return entity, to, row
}

// newBatch makes the number of entities with the components at their zero value, and returns their
// archetype and the row of the first there.
func (m *mapping) newBatch(count int) (*archetype, archetypeRow) {
	to := m.with(m.world.archetypes.empty())

	return to, m.world.newBatch(to, count)
}

// add gives the entity, alive, the components it lacks at their zero value in one move, and
// returns its archetype and its row there.
func (m *mapping) add(entity Entity) (*archetype, archetypeRow) {
	from, row := m.world.locate(entity)
	to := m.with(from)

	return to, m.world.move(entity, from, to, row)
}

// addAll gives every entity of the archetype, which holds any, the components they lack at their
// zero value, all in one move, and returns their archetype and the row of the first there: the
// archetype itself and its first row where they have them all.
func (m *mapping) addAll(from *archetype) (*archetype, archetypeRow) {
	to := m.with(from)

	return to, m.world.moveAll(from, to)
}

// remove takes the components the entity, alive, has off it in one move.
func (m *mapping) remove(entity Entity) {
	from, row := m.world.locate(entity)

	m.world.move(entity, from, m.without(from), row)
}

// removeAll takes the components off every entity of the archetype, which holds any, all in one
// move.
func (m *mapping) removeAll(from *archetype) {
	m.world.moveAll(from, m.without(from))
}

// removeBatch takes the components off every entity of the batch, the entities of an archetype
// moved at once.
func (m *mapping) removeBatch(batch Batch) {
	for _, from := range batch.archetypes(m.world) {
		if len(from.entities) == 0 {
			continue
		}

		m.removeAll(from)
	}
}

// with returns the archetype of the components of the archetype and the components, found the
// first time.
func (m *mapping) with(from *archetype) *archetype {
	to, ok := m.added[from.id]
	if !ok {
		to = m.world.archetypes.with(from, m.components)
		m.added[from.id] = to
	}

	return to
}

// without returns the archetype of the components of the archetype but the components, found the
// first time.
func (m *mapping) without(from *archetype) *archetype {
	to, ok := m.removed[from.id]
	if !ok {
		to = m.world.archetypes.without(from, m.components)
		m.removed[from.id] = to
	}

	return to
}
