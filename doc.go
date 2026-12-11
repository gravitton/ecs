// Package ecs holds the entities of a simulation and their components in a [World].
//
// An [Entity] is a handle: the index of a slot of the world and the generation of the slot, so a
// handle to an entity that was deleted is known to be stale, until its slot has been reused for
// 65 536 generations. A world reuses the slot deleted last first, so the same entities made and
// deleted give the same handles on every run. A handle names an entity of the world that made it
// alone.
//
// A component is a value an entity holds, one of each type: [World.Add] gives it at its zero value,
// [World.Set] gives it with a value or replaces the one there, and [World.Remove] takes it off, the
// entity staying. The entities of the same set of components lie together, each type in a slice of
// its own. A component type is an entity of the world too, made the first time Add or Set is given
// the type and counted by [World.Len]; reading a type the world was never given makes it none.
//
// A query, [Query1] to [Query12], ranges the entities that have its components, narrowed by
// [Query1.With] and [Query1.Without], archetype by archetype in the order the world made them,
// each entity a row whose Get returns its components, or through [Query1.Tables] an archetype at a
// time, a table whose Get returns a slice of each component; [Query1.Get] returns those of one
// entity. A mapper, [Mapper1] to [Mapper12], makes an entity with several components, gives them
// and takes them off in one move, where one Set or Remove at a time moves the entity once for each.
//
// A change of many entities at once takes a [Batch], the entities a query matches as the change is
// made, from [Query1.Batch]: [Mapper1.SetBatch] and [Mapper1.RemoveBatch] move the entities of an
// archetype together, column by column, [World.DeleteBatch] ends them, and [Mapper1.NewBatch] makes
// many entities of one archetype at once.
//
// While a query is ranged, no entity moves under the loop that visits it, so every pointer a range
// gives stays valid: a change that would move or delete an entity panics with [ErrLocked], ranges
// nested in it included. Making an entity with New, replacing a component an entity has, and a
// change that leaves the entity where it is are allowed; a component is changed through the row of
// a range at once.
//
// Every change leaves a stale handle and the zero Entity alone, and every read answers for them as
// for an entity of no component.
//
// A world is changed in place and is not safe for concurrent use. It panics only with ErrLocked,
// and with [ErrOtherWorld] for a batch of a query of another world.
package ecs

//go:generate go run ./internal/generator
