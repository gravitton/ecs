//engine:simulation

package ecs

// World is a set of entities and their components. The zero World is a world of no entity, as
// NewWorld returns.
type World struct {
	// entities is the pool of the ids of the entities of the world.
	entities entities
	// entityIndex is the location of each entity alive, by the index of its slot.
	entityIndex []location
	// archetypes is the archetypes the entities lie in.
	archetypes archetypes
	// components is the component of each type the world was given.
	components components
}

// NewWorld returns a world of no entity.
func NewWorld() *World {
	return &World{}
}

// New returns an entity of the world, of no component, in the slot of the entity deleted last
// where there is one.
func (w *World) New() Entity {
	entity := w.entities.new()

	w.addToArchetype(entity, w.archetypes.empty())

	return entity
}

// Contains reports whether the entity is an entity of the world, made and not deleted.
func (w *World) Contains(entity Entity) bool {
	return w.entities.contains(entity)
}

// Delete ends the entity, its components with it.
func (w *World) Delete(entity Entity) {
	if !w.Contains(entity) {
		return
	}

	l := w.locationOf(entity)
	w.removeFromArchetype(w.archetypeOf(l), l.row)

	w.entities.delete(entity)
}

// Add gives the entity a component of type T at its zero value, leaving the one it has as it is.
func (w *World) Add[T any](entity Entity) {
	if !w.Contains(entity) {
		return
	}

	c, existed := w.registerComponent[T]()
	if existed && w.has(entity, c) {
		return
	}

	w.add(entity, c)
}

// Get returns the component of type T of the entity, nil where it has none. The component is
// changed through the pointer until the next Add or Set of a type an entity lacks, Remove or
// Delete, of any entity of the world.
func (w *World) Get[T any](entity Entity) *T {
	if !w.Contains(entity) {
		return nil
	}

	c, ok := w.lookupComponent[T]()
	if !ok {
		return nil
	}

	return w.get[T](entity, c)
}

// Has reports whether the entity has a component of type T.
func (w *World) Has[T any](entity Entity) bool {
	if !w.Contains(entity) {
		return false
	}

	c, ok := w.lookupComponent[T]()

	return ok && w.has(entity, c)
}

// Set gives the entity a component of type T of the value, replacing the one it has.
func (w *World) Set[T any](entity Entity, value T) {
	if !w.Contains(entity) {
		return
	}

	c, existed := w.registerComponent[T]()
	if existed && w.replace(entity, c, value) {
		return
	}

	w.add(entity, c)
	w.replace(entity, c, value)
}

// Remove takes the component of type T off the entity, which stays; an entity without it is left
// alone.
func (w *World) Remove[T any](entity Entity) {
	if !w.Contains(entity) {
		return
	}

	c, ok := w.lookupComponent[T]()
	if !ok || !w.has(entity, c) {
		return
	}

	from := w.archetypeOf(w.locationOf(entity))
	to := w.archetypes.without(from, c)
	w.move(entity, from, to)
}

// Len returns the number of entities of the world, the component types it was given among them.
func (w *World) Len() int {
	return w.entities.len()
}

// has reports whether the entity, alive, has the component.
func (w *World) has(entity Entity, c component) bool {
	return w.archetypeOf(w.locationOf(entity)).has(c)
}

// add gives the entity the component c, which it lacks, at its zero value: the entity moves into
// the archetype of one component more.
func (w *World) add(entity Entity, c component) {
	from := w.archetypeOf(w.locationOf(entity))
	to := w.archetypes.with(from, c)

	w.move(entity, from, to)
}

// get returns the value of the component c, of type T, of the entity, alive, nil where it has
// none.
func (w *World) get[T any](entity Entity, c component) *T {
	l := w.locationOf(entity)

	return w.archetypeOf(l).get[T](c, l.row)
}

// replace stores the value as the component c, of type T, of the entity, alive, and reports
// whether the entity had the component to replace.
func (w *World) replace[T any](entity Entity, c component, value T) bool {
	l := w.locationOf(entity)
	current := w.archetypeOf(l).get[T](c, l.row)
	if current != nil {
		*current = value
	}

	return current != nil
}

// move moves the entity from its archetype into the other with the values of the components it
// keeps there, those of the components it gains there at their zero value.
func (w *World) move(entity Entity, from, to *archetype) {
	row := w.locationOf(entity).row

	w.addToArchetype(entity, to)
	to.appendFrom(from, row)
	w.removeFromArchetype(from, row)
}

// addToArchetype appends the entity to the archetype, its elements to be appended to the columns
// after, and records its location there, in a slot new to the world or not.
func (w *World) addToArchetype(entity Entity, a *archetype) {
	for int(entity.index()) >= len(w.entityIndex) {
		w.entityIndex = append(w.entityIndex, location{})
	}

	w.entityIndex[entity.index()] = location{archetype: a.id, row: a.appendEntity(entity)}
}

// removeFromArchetype takes the entity at the row out of the archetype, the entity alive still, and
// points the location of the entity moved into that row at it.
func (w *World) removeFromArchetype(a *archetype, row archetypeRow) {
	if moved, ok := a.removeEntity(row); ok {
		w.locationOf(moved).row = row
	}
}

// registerComponent returns the component of type T, made an entity of the world the first time,
// and whether it existed before, false for a type no entity can have yet.
func (w *World) registerComponent[T any]() (component, bool) {
	if c, ok := w.lookupComponent[T](); ok {
		return c, true
	}

	return w.components.add[T](w.New()), false
}

// lookupComponent returns the component of type T, and false where the world was never given the
// type, which it does not make an entity.
func (w *World) lookupComponent[T any]() (component, bool) {
	return w.components.lookup[T]()
}

// locationOf returns the location of the entity, alive, to read and to change.
func (w *World) locationOf(entity Entity) *location {
	return &w.entityIndex[entity.index()]
}

// archetypeOf returns the archetype of the location.
func (w *World) archetypeOf(l *location) *archetype {
	return w.archetypes.list[l.archetype]
}

// location is where the components of an entity lie: the id of its archetype, and its row in the
// table the archetype is, plain data.
type location struct {
	archetype archetypeID
	row       archetypeRow
}
