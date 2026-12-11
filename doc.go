// Package ecs holds the entities of a simulation in a [World].
//
// An [Entity] is a handle: the index of a slot of the world and the generation of the slot, so a
// handle to an entity that was deleted is known to be stale, until its slot has been reused for
// 65 536 generations. A world reuses the slot deleted last first, so the same entities made and
// deleted give the same handles on every run.
//
// A world is changed in place and is not safe for concurrent use. It panics nowhere.
package ecs
