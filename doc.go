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
// Every change leaves a stale handle and the zero Entity alone, and every read answers for them as
// for an entity of no component.
//
// A world is changed in place and is not safe for concurrent use. It panics nowhere.
package ecs
