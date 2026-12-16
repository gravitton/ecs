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
// its own. A component type is an entity of the world too, made the first time the world is given
// the type, by a change or a mapper, and returned by [World.Component]; a read or a query of a type
// the world was never given does not make it one. A type holds components of its own and is the
// target of pairs, as any entity, but it never ends and is counted by no [World.Len], and its index
// is apart from those [World.New] gives, so making a type never changes which entity it makes next.
//
// A query, [Query1] to [Query12], ranges the entities that have its components, narrowed by
// [Query1.With] and [Query1.Without], archetype by archetype in the order the world made them,
// each entity a row whose Get returns its components, or through [Query1.Tables] an archetype at a
// time, a table whose Get returns a slice of each component; [Query1.Get] returns those of one
// entity. A mapper, [Mapper1] to [Mapper12], makes an entity with several components, gives them
// and takes them off in one move, where one Set or Remove at a time moves the entity once for each.
//
// A relationship is a pair of a relation, a component type, and a target, an entity: an entity
// holds a pair of a relation for each target, given by [World.AddPair] or [World.SetPair] with the
// value of the relation and taken off by [World.RemovePair], and the entities of one pair lie
// together as those of a component do. A pair names an entity alive: when its target ends, every
// pair of it is taken off the entities that hold one, and a pair given with a stale target is left
// out. [Query1.WithPair] narrows a query to the entities that hold the pair of one target, matching
// none once the target ends, and [Query1.WithRelation] to those that hold a pair of the relation,
// of any target. A query reads a relation from its pairs in place of its component: [Query1.Pair]
// from the pair of one target, and [Query1.Pairs] from every pair, of any target, a row for each
// whose Target names the target. [World.Pairs] ranges the pairs of one entity.
//
// A change of many entities at once takes a [Batch], the entities a query matches as the change is
// made, from [Query1.Batch]: [Mapper1.SetBatch] and [Mapper1.RemoveBatch] move the entities of an
// archetype together, column by column, [World.DeleteBatch] ends them, and [Mapper1.NewBatch] makes
// many entities of one archetype at once.
//
// While a query is ranged, no entity moves under the loop that visits it, so every pointer a range
// gives stays valid: a change of the world asked in a range, or in a range nested in it, is queued,
// and the changes are made in the order asked when the outermost range ends, a change of an entity
// deleted before its turn left out. Until then the world reads as it was. [World.New] alone is made
// at once, an entity of no component, which [Mapper1.New] gives its components when the range ends;
// a batch reaches the entities its query matches as its change is made. The queue is kept from one
// range to the next, so ranges that change no more than the ones before allocate nothing.
//
// A component is changed in place, at once, through a pointer a Get returns or a row or a table
// of a range gives. A pointer of a range stays valid until the range ends, and one of a Get until
// the world moves or deletes an entity: any change may, but [World.New] and an Add or Set, of the
// world or a mapper, that gives an entity only components or pairs it has, and a restore does.
//
// Every change leaves a stale handle and the zero Entity alone, and every read answers for them as
// for an entity of no component.
//
// [World.Snapshot] passes the state of a world to a function, which hashes it, captures it, or
// restores a capture of the same world: the entities and their components, so a restore gives back
// the entities [World.New] makes next too, and worlds made by the same calls pass the same values.
// The component types and the components they hold are the program's, not the simulation's: a
// restore keeps them as they are, but for their pairs of the entities it ends, and the world passes
// none of them, nor the archetypes of no entity. A query of a pair whose target a restore brings
// back ranges its entities again.
//
// A world is changed in place and is not safe for concurrent use. It panics only with
// [ErrOtherWorld], for a batch of a query of another world, and a query only with an error that
// wraps [ErrNoTerm], for Pair or Pairs of a type of which it has no term left unbound, or
// [ErrTwoWildcards], for Pairs called a second time. The function of a snapshot may panic for a
// component that is not plain data.
package ecs

//go:generate go run ./internal/generator
