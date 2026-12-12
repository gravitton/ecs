package ecs

import "iter"

// Visitor is what a world passes its state to, value by value in a fixed order: a stream that
// hashes the values, captures them, or restores a capture into them.
type Visitor interface {
	// Visit is given a pointer to a value of the state, plain data or a slice of plain data:
	// booleans, numbers, and arrays and structs of them, with no pointer, slice, string, map,
	// interface, channel or function within. A restore puts the value back before Visit returns,
	// a slice with its length.
	Visit(pointer any)
}

// World is a set of entities and their components. The zero World is a world of no entity, as
// NewWorld returns.
type World struct {
	// pool is the ids of the entities of the world.
	pool pool
	// locations is where each entity alive lies, by its index.
	locations locations
	// archetypes is the archetypes the entities lie in.
	archetypes archetypes
	// components is the component of each type the world was given.
	components components

	// commands is the commands queued while a query is ranged, made when the outermost range ends.
	commands commands
	// locks is the number of ranges of queries open, nested in each other.
	locks int

	// epoch counts the targets of pairs ended and the snapshots passed, either of which ends the
	// pairs a query includes or brings them back, so a query that includes one refreshes after it.
	epoch int

	// scratch is memory reused from one call to the next, holding nothing between them: the
	// indices of the targets a batch or a restore ended, their pairs taken off after it.
	scratch struct {
		ended []uint32
	}
}

// NewWorld returns a world of no entity.
func NewWorld() *World {
	return &World{}
}

// New returns an entity of the world, of no component, in the slot of the entity deleted last
// where there is one. It is made at once while a query is ranged too.
func (w *World) New() Entity {
	entity, _ := w.new(w.archetypes.empty())

	return entity
}

// Contains reports whether the entity is an entity of the world, made and not deleted.
func (w *World) Contains(entity Entity) bool {
	return w.pool.contains(entity)
}

// Delete ends the entity, its components with it. It leaves a component type alone, which never
// ends.
func (w *World) Delete(entity Entity) {
	if w.isLocked() {
		w.commands.push(deleteCommand{entity: entity})
	} else if w.isDeletable(entity) {
		w.delete(entity)
	}
}

// DeleteBatch ends every entity of the batch, its components with it, the component types it holds
// left alone. It panics with ErrOtherWorld for a batch of a query of another world.
func (w *World) DeleteBatch(batch Batch) {
	batch.check(w)

	if w.isLocked() {
		w.commands.push(deleteBatchCommand{batch: batch})
	} else {
		w.deleteBatch(batch)
	}
}

// Add gives the entity a component of type T at its zero value, leaving the one it has as it is.
func (w *World) Add[T any](entity Entity) {
	if !w.Contains(entity) {
		return
	}

	c := w.registerComponent[T]()

	if w.isLocked() {
		w.commands.push(addCommand{entity: entity, mapping: c.mapping})
	} else {
		c.mapping.add(entity)
	}
}

// AddPair gives the entity the pair of the relation T and the target, its value the zero value of
// T, leaving the one it has as it is.
func (w *World) AddPair[T any](entity, target Entity) {
	if !w.Contains(entity) || !w.Contains(target) {
		return
	}

	c := w.registerPair[T](target)

	if w.isLocked() {
		w.commands.pushPair(target, addCommand{entity: entity, mapping: c.mapping})
	} else {
		c.mapping.add(entity)
	}
}

// Get returns the component of type T of the entity, nil where it has none.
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

// GetPair returns the value of the pair of the relation T and the target the entity holds, nil
// where it holds none.
func (w *World) GetPair[T any](entity, target Entity) *T {
	if !w.Contains(entity) || !w.Contains(target) {
		return nil
	}

	c, ok := w.lookupPair[T](target)
	if !ok {
		return nil
	}

	a, row := w.locate(entity)

	return a.get[T](c, row)
}

// Pairs returns an iterator over the pairs of the relation T the entity holds, the target and the
// value of each, in the order of their targets' slots, none for a stale handle. While it is ranged,
// the world is locked as by the range of a query.
func (w *World) Pairs[T any](entity Entity) iter.Seq2[Entity, *T] {
	return func(yield func(Entity, *T) bool) {
		if !w.Contains(entity) {
			return
		}

		relation, ok := w.lookupComponent[T]()
		if !ok {
			return
		}

		w.lock()
		defer w.unlock()

		a, row := w.locate(entity)
		for _, pair := range a.pairs(relation.id) {
			if !yield(w.pool.get(pair.id.target()), a.get[T](pair, row)) {
				return
			}
		}
	}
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

	a, _ := w.locate(entity)

	return a.has(c)
}

// HasPair reports whether the entity holds the pair of the relation T and the target.
func (w *World) HasPair[T any](entity, target Entity) bool {
	if !w.Contains(entity) || !w.Contains(target) {
		return false
	}

	c, ok := w.lookupPair[T](target)
	if !ok {
		return false
	}

	a, _ := w.locate(entity)

	return a.has(c)
}

// Set gives the entity a component of type T of the value, replacing the one it has.
func (w *World) Set[T any](entity Entity, value T) {
	if !w.Contains(entity) {
		return
	}

	c := w.registerComponent[T]()

	if w.isLocked() {
		w.commands.push(setCommand[T]{entity: entity, value: value, component: c})
	} else {
		w.set(entity, c, value)
	}
}

// SetPair gives the entity the pair of the relation T and the target of the value, replacing the
// one it has.
func (w *World) SetPair[T any](entity, target Entity, value T) {
	if !w.Contains(entity) || !w.Contains(target) {
		return
	}

	c := w.registerPair[T](target)

	if w.isLocked() {
		w.commands.pushPair(target, setCommand[T]{entity: entity, value: value, component: c})
	} else {
		w.set(entity, c, value)
	}
}

// Remove takes the component of type T off the entity, which stays; an entity without it is left
// alone.
func (w *World) Remove[T any](entity Entity) {
	if !w.Contains(entity) {
		return
	}

	c, ok := w.lookupComponent[T]()
	if !ok {
		return
	}

	if w.isLocked() {
		w.commands.push(removeCommand{entity: entity, mapping: c.mapping})
	} else {
		c.mapping.remove(entity)
	}
}

// RemovePair takes the pair of the relation T and the target off the entity, which stays; an entity
// without it is left alone.
func (w *World) RemovePair[T any](entity, target Entity) {
	if !w.Contains(entity) || !w.Contains(target) {
		return
	}

	c, ok := w.lookupPair[T](target)
	if !ok {
		return
	}

	if w.isLocked() {
		w.commands.pushPair(target, removeCommand{entity: entity, mapping: c.mapping})
	} else {
		c.mapping.remove(entity)
	}
}

// Component returns the entity of the component type T, made the first time as World.Add and
// World.Set make it.
func (w *World) Component[T any]() Entity {
	return Entity{id: w.registerComponent[T]().id}
}

// Len returns the number of entities of the world, the component types not among them.
func (w *World) Len() int {
	return w.pool.len()
}

// Snapshot passes the state of the world to the visitor: its entities and their components,
// archetype by archetype in the order the world made them, those of no entity left out. Worlds made
// by the same calls, restores among them, pass the same values, and worlds of the same entities
// made by other calls may pass others: the values name the archetypes the world made and order the
// components as it was first given them. The component types and the components they hold are no
// state of it: a restore keeps them as they are, those made since the capture among them, but for
// their pairs of the entities it ends, and empties every archetype the capture holds no entity of.
// It is called outside the range of a query, since a restore moves the entities under it. A capture
// is restored into the world it was taken from: one of another world leaves this one in no state to
// rely on, and where it names an archetype this world never made, the world passes the visitor no
// more values.
func (w *World) Snapshot(visitor Visitor) {
	w.epoch++
	w.pool.snapshot(visitor)
	w.archetypes.snapshot(visitor, &w.locations)
	w.unrelateTypes()
}

// new appends an entity new to the world, in the slot of the entity deleted last
// where there is one, to the archetype with the zero element of every component, records its
// location there, and returns it and its row.
func (w *World) new(a *archetype) (Entity, archetypeRow) {
	entity := w.pool.new()

	return entity, w.addToArchetype(entity, a)
}

// newBatch appends the number of entities new to the world, in the slots of those
// deleted last where there are any, to the archetype with the zero element of every component,
// records their locations there, and returns the row of the first.
func (w *World) newBatch(a *archetype, count int) archetypeRow {
	first := archetypeRow(len(a.entities))
	if count <= 0 {
		return first
	}

	slots := a.extend(count)
	for i := range slots {
		slots[i] = w.pool.new()
		w.locations.set(slots[i].index(), location{archetype: a.id, row: first + archetypeRow(i)})
	}

	return first
}

// isDeletable reports whether the entity is alive and no component type.
func (w *World) isDeletable(entity Entity) bool {
	return w.Contains(entity) && !entity.isComponent()
}

// delete ends the entity, alive, its components with it, and takes the pairs of it off the
// entities that hold one first.
func (w *World) delete(entity Entity) {
	w.unrelate(entity.index())
	w.removeFromArchetype(w.locate(entity))

	w.pool.delete(entity)
}

// deleteBatch ends every entity of the batch, its components with it, and then takes the pairs of
// those that were targets off the entities that hold one, once no entity of the batch is left to
// move with them.
func (w *World) deleteBatch(batch Batch) {
	for _, a := range batch.archetypes(w) {
		if a.holdsComponents() {
			continue
		}

		for _, entity := range a.entities {
			w.pool.delete(entity)
			if len(w.archetypes.related(entity.index())) > 0 {
				w.scratch.ended = append(w.scratch.ended, entity.index())
			}
		}
		a.clear()
	}

	w.unrelateEnded()
}

// unrelateTypes takes the pairs of the targets a restore ended off the component types, which a
// capture leaves as they are while the entities that hold one come back as it holds them.
func (w *World) unrelateTypes() {
	for _, a := range w.archetypes.list {
		if !a.holdsComponents() {
			continue
		}

		for _, c := range a.components {
			if c.id.isPair() && !w.pool.isAlive(c.id.target()) {
				w.scratch.ended = append(w.scratch.ended, c.id.target())
			}
		}
	}

	w.unrelateEnded()
}

// unrelateEnded takes every pair of the targets of scratch off the entities that hold one, and
// empties it.
func (w *World) unrelateEnded() {
	for _, target := range w.scratch.ended {
		w.unrelate(target)
	}

	w.scratch.ended = w.scratch.ended[:0]
}

// unrelate takes every pair of the target, by its index, off the entities that hold one, the
// entities of an archetype moved at once, and counts the end of a target of any pair.
func (w *World) unrelate(target uint32) {
	related := w.archetypes.related(target)
	if len(related) == 0 {
		return
	}

	w.epoch++
	for _, from := range related {
		if len(from.entities) == 0 {
			continue
		}

		w.moveAll(from, w.archetypes.withoutTarget(from, target))
	}
}

// set gives the entity, alive, the component of the value, replacing the one it has.
func (w *World) set[T any](entity Entity, c component, value T) {
	a, row := w.locate(entity)
	if !a.has(c) {
		a, row = c.mapping.add(entity)
	}

	a.set(c, row, value)
}

// move moves the entity, alive, from the row of the archetype it is in to the other with the values
// of the components it keeps there, and returns its row there; an entity in the archetype already
// stays where it is.
func (w *World) move(entity Entity, from, to *archetype, row archetypeRow) archetypeRow {
	if from == to {
		return row
	}

	moved := w.moveFromArchetype(entity, from, to, row)
	w.removeFromArchetype(from, row)

	return moved
}

// moveAll moves every entity of the archetype into the other with the values of the components they
// keep there, the archetype left empty, and returns the row of the first there; entities in the
// archetype already stay where they are, the first at the first row.
func (w *World) moveAll(from, to *archetype) archetypeRow {
	if from == to {
		return 0
	}

	first := to.appendArchetype(from)
	for i, entity := range to.entities[first:] {
		*w.locations.at(entity.index()) = location{archetype: to.id, row: first + archetypeRow(i)}
	}
	from.clear()

	return first
}

// addToArchetype appends the entity, made and in no archetype yet, to the archetype with the zero
// element of every component, records its location there, and returns its row.
func (w *World) addToArchetype(entity Entity, a *archetype) archetypeRow {
	row := archetypeRow(len(a.entities))

	a.extend(1)[0] = entity
	w.locations.set(entity.index(), location{archetype: a.id, row: row})

	return row
}

// moveFromArchetype appends the entity, from the row of the archetype it comes from, to the other
// with its elements there for the components both have and the zero element of every other
// component, records its location there, and returns its row. The row it leaves is taken out after.
func (w *World) moveFromArchetype(entity Entity, from, to *archetype, row archetypeRow) archetypeRow {
	moved := to.appendRow(entity, from, row)

	*w.locations.at(entity.index()) = location{archetype: to.id, row: moved}

	return moved
}

// removeFromArchetype takes the entity at the row out of the archetype, and points the location of
// the entity moved into that row at it.
func (w *World) removeFromArchetype(a *archetype, row archetypeRow) {
	moved, swapped := a.remove(row)

	if swapped {
		w.locations.at(moved.index()).row = row
	}
}

// locate returns the archetype of the entity, alive, and its row there.
func (w *World) locate(entity Entity) (*archetype, archetypeRow) {
	l := w.locations.at(entity.index())

	return w.archetypes.list[l.archetype], l.row
}

// registerComponent returns the component of type T, made the first time an entity of the types
// of the world, holding the component tag. The tag is a type itself, so the first type made
// registers it next, and it is the first to hold itself.
func (w *World) registerComponent[T any]() component {
	if c, ok := w.lookupComponent[T](); ok {
		return c
	}

	entity := w.pool.newComponent()
	c := w.components.add[T](w, entity)

	tag := w.registerComponent[componentTag]()
	w.addToArchetype(entity, tag.mapping.with(w.archetypes.empty()))

	return c
}

// lookupComponent returns the component of type T, and false where the world was never given the
// type, which it does not make an entity.
func (w *World) lookupComponent[T any]() (component, bool) {
	return w.components.lookup[T]()
}

// registerPair returns the component of the pair of the relation T and the target, the relation
// made a type as registerComponent makes it, and the pair recorded the first time.
func (w *World) registerPair[T any](target Entity) component {
	pair := w.registerComponent[T]().id.pairWith(target)
	if c, ok := w.components.getPair(pair); ok {
		return c
	}

	return w.components.addPair[T](w, pair)
}

// lookupPair returns the component of the pair of the relation T and the target, and false where
// the world was never given the pair, which it does not record.
func (w *World) lookupPair[T any](target Entity) (component, bool) {
	relation, ok := w.lookupComponent[T]()
	if !ok {
		return component{}, false
	}

	return w.components.getPair(relation.id.pairWith(target))
}

// lock opens a range of a query, which no entity moves under until it closes.
func (w *World) lock() {
	w.locks++
}

// unlock closes a range of a query, making the commands queued while it was open once it is the
// outermost.
func (w *World) unlock() {
	w.locks--

	if !w.isLocked() {
		w.commands.flush(w)
	}
}

// isLocked reports whether a query is ranged, every command queued until it ends.
func (w *World) isLocked() bool {
	return w.locks > 0
}
