<div align="center" width="100%">

<a href="https://github.com/gravitton">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/logo-light.svg">
  <img alt="Gravitton ecs" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/logo-light.svg" width="300">
</picture>
</a>

[![Latest Stable Version][ico-release]][link-release]
[![Build Status][ico-workflow]][link-workflow]
[![Coverage Status][ico-coverage]][link-coverage]
[![Go Dev Reference][ico-go-dev-reference]][link-go-dev-reference]
[![Go Version][ico-go-version]][link-go]
[![Software License][ico-license]][link-licence]

An entity component system

<hr>

</div>

## Features

- **Archetypes** – the entities of one set of components in one table, a typed slice per component.
- **Queries** – narrowed by `With` and `Without`, ranged by entity or by table, a slice per component.
- **Relationships** – pairs of a relation and a target, queried as components, gone when the target ends.
- **Mappers** – an entity made, given or parted from several components in one move.
- **Batches** – many entities changed or deleted at once, the rows of a table moved together.
- **Deferred changes** – a change asked while a query is ranged is made when the range ends.
- **Snapshots** – entities and components passed in a fixed order to be hashed, captured or restored.
- **Entities as handles** – plain data, a handle to a deleted entity known to be stale, never another.
- **Components of any type** – no registration and no limit, each type an entity of the world itself.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/ecs
```

```go
import "github.com/gravitton/ecs"
```

## Usage

### Quick start

A component is any Go type. A world holds the entities; a mapper, made once, makes them with
their components, and a query, made once, ranges them every tick:

```go
type position struct {
	X, Y float64
}

type velocity struct {
	X, Y float64
}

w := ecs.NewWorld()
spawner := ecs.NewMapper2[position, velocity](w)
movers := ecs.NewQuery2[position, velocity](w)

for i := range 1000 {
	spawner.New(position{X: float64(i)}, velocity{X: 1})
}

for range 60 {
	for row := range movers.All() {
		p, v := row.Get()
		p.X += v.X
		p.Y += v.Y
	}
}
```

### Storage

An entity holds components, at most one of each type. The entities of the same set of components
lie together in an archetype, a table with a row for each entity and a column for each component,
a slice of its type. Giving an entity a component or taking one off moves its row to the table of
its new set, made the first time a set is met; deleting an entity moves the last row of its table
into its place, so a column stays dense:

```go
rock, ship, probe := w.New(), w.New(), w.New()
w.Set(rock, position{X: 4, Y: 2})
w.Set(ship, position{X: 1})
w.Set(probe, position{X: 6, Y: 3})
w.Set(probe, velocity{Y: 1})

w.Set(ship, velocity{X: 2})
w.Delete(probe)
```

### Entities

An entity is a handle, plain data to keep anywhere. A handle kept past a delete is stale: every
change leaves it alone, every read answers for it as for an entity of no component, and it never
equals an entity made after. A component type is an entity too, returned by `Component[T]`:

```go
a := w.New()
w.Delete(a)
b := w.New()
w.Contains(a) // false
a == b        // false
```

### Queries

A query ranges the tables that hold its components, narrowed by `With` and `Without`, and never
looks at an entity of another table:

```go
rocks := ecs.NewMapper1[position](w)
ships := ecs.NewMapper2[position, velocity](w)
tagged := ecs.NewMapper3[position, velocity, marked](w)

rocks.NewBatch(2, position{})
ships.NewBatch(3, position{}, velocity{X: 1})
tagged.NewBatch(2, position{}, velocity{X: 1}, marked{})

movers := ecs.NewQuery2[position, velocity](w)
unmarked := ecs.NewQuery2[position, velocity](w).Without[marked]()
```

`All` ranges an entity at a time, a row whose `Get` returns pointers to its components, and
`Tables` a table at a time, a slice of each component; `Get` returns those of one entity:

```go
for table := range movers.Tables() {
	positions, velocities := table.Get()
	for i := range positions {
		positions[i].X += velocities[i].X
	}
}
```

### Mappers

`World.Set` and `Add` give one component at a time, a move to another table for each. A mapper
gives its components in one move, and remembers the table each move leads to:

```go
ship := w.New()
w.Set(ship, position{X: 1})
w.Set(ship, velocity{X: 2})
w.Add[marked](ship)

tagger := ecs.NewMapper2[velocity, marked](w)
probe := w.New()
w.Set(probe, position{X: 4})
tagger.Set(probe, velocity{Y: 1}, marked{})
```

So a system that runs every tick keeps a `Query1` to read a component and a `Mapper1` to give or
take one: both look the type up once, where `World.Get`, `Set` and `Remove` look it up on every call.

### Batches

A change of every entity a query matches takes a batch of the query, kept with it, and moves the
entities of a table together, a column at a time:

```go
rocks := ecs.NewMapper1[position](w)
spawner := ecs.NewMapper2[position, velocity](w)
tagged := ecs.NewMapper1[marked](w)
all := movers.Batch()

rocks.NewBatch(2, position{})
spawner.NewBatch(3, position{}, velocity{X: 1})
tagged.SetBatch(all, marked{})
w.DeleteBatch(all)
```

`RemoveBatch` takes components off a batch as `SetBatch` gives them.

### Relationships

A relationship is a pair of a relation, a component type, and a target, an entity: the holder
holds one pair of a relation for each target, and the holders of one pair lie together as those of
a component do. A query narrows to one target or to any, and a pair goes when its target does:

```go
people := ecs.NewMapper1[position](w)
singer, drummer := people.New(position{}), people.New(position{})
fans := []ecs.Entity{people.New(position{}), people.New(position{}), people.New(position{})}

w.AddPair[likes](fans[0], singer)
w.AddPair[likes](fans[1], singer)
w.AddPair[likes](fans[2], drummer)

ofSinger := ecs.NewQuery1[position](w).WithPair[likes](singer)
ofAny := ecs.NewQuery1[position](w).WithRelation[likes]()
w.Delete(singer) // ofSinger ranges no entity, ofAny the fan of the drummer
```

### Reading pairs

A pair holds the value of its relation. A query reads it in place of the component: `Pair` from
the pair of one target, and `Pairs` from every pair, a row for each whose `Target` names the
target. `World.Pairs` ranges the pairs of one entity:

```go
people := ecs.NewMapper1[position](w)
borrower, student := people.New(position{}), people.New(position{})
bank, friend := people.New(position{}), people.New(position{})

w.SetPair(borrower, bank, owes{Amount: 100})
w.SetPair(borrower, friend, owes{Amount: 5})
w.SetPair(student, bank, owes{Amount: 20})

debts := ecs.NewQuery1[owes](w).Pairs[owes]()
toBank := ecs.NewQuery1[owes](w).Pair[owes](bank)
```

```go
for row := range debts.All() {
	fmt.Println(row.Entity(), "owes", row.Target(), row.Get().Amount)
}

for lender, debt := range w.Pairs[owes](borrower) {
	fmt.Println(lender, debt.Amount)
}
```

### Changes in a range

While a query is ranged, no entity moves under it: a change asked in the range is queued, the
world reads as it was, and the changes are made in the order asked when the range ends, so every
pointer the range gives stays valid:

```go
for _, x := range []float64{2, 7, 3, 9, 4} {
	spawner.New(position{X: x}, velocity{X: 1})
}

for row := range movers.All() {
	if p, _ := row.Get(); p.X > 5 {
		w.Delete(row.Entity()) // queued
	}
}
// deleted as the range ends
```

### Snapshots

`World.Snapshot` passes the entities and their components, value by value in a fixed order, to a
`Visitor`, which hashes them, captures them, or restores a capture into the world. The component
types are the program's, not the simulation's: a restore keeps them, and the world passes none of
them.

Full reference: [pkg.go.dev][link-go-dev-reference].

## Out of scope

- **Systems and a scheduler** – a system is a function the game calls, holding its queries and
  mappers.
- **Observers and events** – a change is seen by the query that ranges it, never announced.
- **Resources** – a value of the whole world is a field of the game, or a component of one entity.
- **Concurrency** – a world is changed in place by one goroutine.

## Credits

- [Tomáš Novotný](https://github.com/tomas-novotny)
- [All Contributors][link-contributors]

## License

The MIT License (MIT). Please see [License File][link-licence] for more information.


[ico-license]:              https://img.shields.io/github/license/gravitton/ecs.svg?style=flat-square&color=lightgrey
[ico-workflow]:             https://img.shields.io/github/actions/workflow/status/gravitton/ecs/main.yml?branch=main&style=flat-square
[ico-release]:              https://img.shields.io/github/v/release/gravitton/ecs?style=flat-square&color=e8883a
[ico-go-version]:           https://img.shields.io/github/go-mod/go-version/gravitton/ecs?style=flat-square&color=007d9c
[ico-go-dev-reference]:     https://img.shields.io/badge/go.dev-reference-007d9c?style=flat-square
[ico-coverage]:             https://img.shields.io/coverallsCoverage/github/gravitton/ecs?style=flat-square

[link-release]:             https://github.com/gravitton/ecs/releases
[link-go]:                  https://go.dev/doc/devel/release
[link-contributors]:        https://github.com/gravitton/ecs/contributors
[link-licence]:             ./LICENSE.md
[link-workflow]:            https://github.com/gravitton/ecs/actions
[link-go-dev-reference]:    https://pkg.go.dev/github.com/gravitton/ecs
[link-coverage]:            https://coveralls.io/github/gravitton/ecs
