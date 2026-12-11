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

	// locks is the number of ranges of queries open, nested in each other.
	locks int
}

// location is where the components of an entity lie: the id of its archetype, and its row in the
// table the archetype is, plain data.
type location struct {
	archetype archetypeID
	row       archetypeRow
}

// NewWorld returns a world of no entity.
func NewWorld() *World {
	return &World{}
}

// New returns an entity of the world, of no component, in the slot of the entity deleted last
// where there is one.
func (w *World) New() Entity {
	entity, _ := w.appendToArchetype(w.archetypes.empty())

	return entity
}

// Contains reports whether the entity is an entity of the world, made and not deleted.
func (w *World) Contains(entity Entity) bool {
	return w.entities.contains(entity)
}

// Delete ends the entity, its components with it. It panics with ErrLocked while a query is
// ranged.
func (w *World) Delete(entity Entity) {
	if !w.Contains(entity) {
		return
	}

	if w.isLocked() {
		panic(ErrLocked)
	}

	w.removeFromArchetype(w.locate(entity))

	w.entities.delete(entity)
}

// Add gives the entity a component of type T at its zero value, leaving the one it has as it is.
// Giving one the entity lacks panics with ErrLocked while a query is ranged.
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
// changed through the pointer until the next change of the world that moves or deletes an entity:
// an Add or Set of a type an entity lacks, a Remove, a Delete, or a mapper making an entity or
// giving or taking components.
func (w *World) Get[T any](entity Entity) *T {
	if !w.Contains(entity) {
		return nil
	}

	c, ok := w.lookupComponent[T]()
	if !ok {
		return nil
	}

	a, row := w.locate(entity)

	return a.get[T](c, row)
}

// Has reports whether the entity has a component of type T.
func (w *World) Has[T any](entity Entity) bool {
	if !w.Contains(entity) {
		return false
	}

	c, ok := w.lookupComponent[T]()
	if !ok {
		return false
	}

	return w.has(entity, c)
}

// Set gives the entity a component of type T of the value, replacing the one it has. Giving one
// the entity lacks panics with ErrLocked while a query is ranged; replacing one does not.
func (w *World) Set[T any](entity Entity, value T) {
	if !w.Contains(entity) {
		return
	}

	c, existed := w.registerComponent[T]()
	if !existed || !w.has(entity, c) {
		w.add(entity, c)
	}

	a, row := w.locate(entity)

	a.set(c, row, value)
}

// Remove takes the component of type T off the entity, which stays; an entity without it is left
// alone. Taking one off panics with ErrLocked while a query is ranged.
func (w *World) Remove[T any](entity Entity) {
	if !w.Contains(entity) {
		return
	}

	c, ok := w.lookupComponent[T]()
	if !ok || !w.has(entity, c) {
		return
	}

	w.remove(entity, c)
}

// DeleteBatch ends every entity of the batch, its components with it. It panics with ErrLocked
// while a query is ranged and the batch holds any entity, and with ErrOtherWorld for a batch of a
// query of another world.
func (w *World) DeleteBatch(batch Batch) {
	for _, a := range batch.archetypes(w) {
		if len(a.entities) == 0 {
			continue
		}
		if w.isLocked() {
			panic(ErrLocked)
		}

		for _, entity := range a.entities {
			w.entities.delete(entity)
		}
		a.clear()
	}
}

// Len returns the number of entities of the world, the component types it was given among them.
func (w *World) Len() int {
	return w.entities.len()
}

// has reports whether the entity, alive, has the component.
func (w *World) has(entity Entity, c component) bool {
	a, _ := w.locate(entity)

	return a.has(c)
}

// add gives the entity, alive, the component it lacks at its zero value.
func (w *World) add(entity Entity, c component) {
	from, row := w.locate(entity)

	w.move(entity, from, w.archetypes.with(from, []component{c}), row)
}

// remove takes the component the entity, alive, has off it.
func (w *World) remove(entity Entity, c component) {
	from, row := w.locate(entity)

	w.move(entity, from, w.archetypes.without(from, []component{c}), row)
}

// move moves the entity, alive, from the row of the archetype it is in to the other with the values
// of the components it keeps there, and returns its row there; an entity in the archetype already
// stays where it is. A move panics with ErrLocked while a query is ranged.
func (w *World) move(entity Entity, from, to *archetype, row archetypeRow) archetypeRow {
	if from == to {
		return row
	}

	if w.isLocked() {
		panic(ErrLocked)
	}

	moved := w.moveFromArchetype(entity, from, to, row)
	w.removeFromArchetype(from, row)

	return moved
}

// moveAll moves every entity of the archetype into the other with the values of the components they
// keep there, and returns the row of the first there, the archetype left empty. It panics with
// ErrLocked while a query is ranged.
func (w *World) moveAll(from, to *archetype) archetypeRow {
	if w.isLocked() {
		panic(ErrLocked)
	}

	first := to.appendArchetype(from)
	for i, entity := range to.entities[first:] {
		w.entityIndex[entity.index()] = location{archetype: to.id, row: first + archetypeRow(i)}
	}
	from.clear()

	return first
}

// appendToArchetype appends an entity new to the world, in the slot of the entity deleted last
// where there is one, to the archetype with the zero element of every component, records its
// location there, and returns it and its row.
func (w *World) appendToArchetype(a *archetype) (Entity, archetypeRow) {
	entity := w.entities.new()
	row := archetypeRow(len(a.entities))
	a.extend(1)[0] = entity
	w.setLocation(entity, a, row)

	return entity, row
}

// appendBatchToArchetype appends the number of entities new to the world, in the slots of those
// deleted last where there are any, to the archetype with the zero element of every component,
// records their locations there, and returns the row of the first.
func (w *World) appendBatchToArchetype(a *archetype, count int) archetypeRow {
	first := archetypeRow(len(a.entities))
	if count <= 0 {
		return first
	}

	slots := a.extend(count)
	for i := range slots {
		slots[i] = w.entities.new()
		w.setLocation(slots[i], a, first+archetypeRow(i))
	}

	return first
}

// moveFromArchetype appends the entity, from the row of the archetype it comes from, to the other
// with its elements there for the components both have and the zero element of every other
// component, records its location there, and returns its row. The row it leaves is taken out after.
func (w *World) moveFromArchetype(entity Entity, from, to *archetype, row archetypeRow) archetypeRow {
	moved := to.appendRow(entity, from, row)

	w.entityIndex[entity.index()] = location{archetype: to.id, row: moved}

	return moved
}

// removeFromArchetype takes the entity at the row out of the archetype, and points the location of
// the entity moved into that row at it.
func (w *World) removeFromArchetype(a *archetype, row archetypeRow) {
	moved, swapped := a.remove(row)

	if swapped {
		w.entityIndex[moved.index()].row = row
	}
}

// locate returns the archetype of the entity, alive, and its row there.
func (w *World) locate(entity Entity) (*archetype, archetypeRow) {
	l := w.entityIndex[entity.index()]

	return w.archetypes.list[l.archetype], l.row
}

// setLocation records the archetype and the row of the entity, in a slot new to the world or not.
func (w *World) setLocation(entity Entity, a *archetype, row archetypeRow) {
	if missing := int(entity.index()) + 1 - len(w.entityIndex); missing > 0 {
		w.entityIndex = append(w.entityIndex, make([]location, missing)...)
	}

	w.entityIndex[entity.index()] = location{archetype: a.id, row: row}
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

// lock opens a range of a query, which no entity moves under until it closes.
func (w *World) lock() {
	w.locks++
}

// unlock closes a range of a query.
func (w *World) unlock() {
	w.locks--
}

// isLocked reports whether a query is ranged, no entity to be moved until it ends.
func (w *World) isLocked() bool {
	return w.locks > 0
}
