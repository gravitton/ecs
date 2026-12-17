# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/ecs/compare/v0.2.0...main)

## [v0.2.0](https://github.com/gravitton/ecs/compare/v0.1.1...v0.2.0) (2026-12-17)

### Changed
- **breaking** `World.Snapshot` takes a function given a pointer to each value in place of a `Visitor`, so a stream passes its method (`w.Snapshot(stream.Visit)`)

### Removed
- **breaking** `Visitor`

## [v0.1.1](https://github.com/gravitton/ecs/compare/v0.1.0...v0.1.1) (2026-12-13)

### Fixed
- A world restored from a snapshot, and its queries of a pair, hold the values of a world that ran the same calls without the snapshot, so a rewound game compares equal to one that ran straight

## [v0.1.0](https://github.com/gravitton/ecs/commits/v0.1.0) (2026-12-13)

### Added
- `World`, a set of entities and their components, its zero value a world of no entity as `NewWorld` returns, with `New`, `Delete`, `Contains` and `Len`
- `Entity`, a handle of the index of its slot and the generation of the slot, so a handle to a deleted entity is stale, plain data printed by `String` as its index and generation, the zero `Entity` no entity, which `IsZero` reports, the slot deleted last reused first
- Components of any type, given by `World.Add` and `Set`, taken off by `Remove` and read by `Get` and `Has`, the entities of one set of components kept together, each type in a slice of its own, a component type an entity of the world made by its first `Add` or `Set` and returned by `Component`, never deleted and counted by no `Len`, its index apart from those `New` gives
- `Query1` to `Query12` from `NewQuery1` to `NewQuery12`, the entities of a set of components ranged by `All` as `Row1` to `Row12`, whose `Entity` and `Get` return the entity and pointers to its components, or by `Tables` an archetype at a time as `Table1` to `Table12`, whose `Entities` and `Get` return the entities and a slice of each component, `Get` of a query returning those of one entity it matches, counted by `Len` and narrowed by `With` and `Without`, a query matching the archetypes made after it and the types given after it
- `Mapper1` to `Mapper12` from `NewMapper1` to `NewMapper12`, an entity made by `New` with several components, given them by `Add` and `Set` and parted from them by `Remove` in one move
- `Batch`, the entities a query matches as a change is made, from `Batch` of a query, given to `NewBatch`, `SetBatch` and `RemoveBatch` of a mapper and `DeleteBatch` of the world, which change the entities of an archetype at once, a column at a time, with `ErrOtherWorld` for a batch of another world
- Changes asked while a query is ranged, but `New`, queued as commands and made in the order asked when the outermost range ends, a change of an entity deleted before its turn left out, a mapper's `New` making its entity at once and giving it its components then, a range allocating nothing once the commands have grown
- Relationships: `World.AddPair`, `SetPair`, `GetPair`, `HasPair` and `RemovePair` of the pair of a relation, a type, and a target entity, an entity holding a pair of a relation for each target, taken off it when its target ends, and queries narrowed by `WithPair` of one target and by `WithRelation` and `WithoutRelation` of any target
- Relations read from their pairs in queries through `Pair` of one target and `Pairs` of every target, a row and a table for each pair, whose `Target` names it, with `ErrNoTerm` and `ErrTwoWildcards`, and `World.Pairs`, the targets and values of the pairs of one entity
- `World.Snapshot`, the entities and their components passed in a fixed order to a `Visitor` that hashes, captures or restores them, a restore giving back the entities `New` makes next, the component types and what they hold kept as they are, but for their pairs of the entities the restore ends, and never passed, worlds made by the same calls passing the same values
