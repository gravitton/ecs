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

Archetype entity component system: typed component columns, queries, relationships, batches and snapshots

<hr>

</div>

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/hero-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/hero-light.svg">
  <img alt="The scout fires a fan of eleven bullets, entities of a position and a velocity, and the goal, in a table of its own with a goal tag too, drifts down: one query moves them all by their velocities every tick, and the bullets that reach a wall or the edge of the map are deleted in the range, one still flying after eleven ticks" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/hero-light.svg">
</picture>
<br>
<sub>Every picture in this README is drawn from what the package returns for the call beside it.</sub>
</p>

## Features

- **Archetypes** – the entities of one set of components in one table, a typed slice per component.
- **Queries** – narrowed by `With` and `Without`, ranged by entity or by table, a slice per component.
- **Relationships** – pairs of a relation and a target, queried as components, gone when the target ends.
- **Mappers** – an entity made, given or parted from several components in one move.
- **Batches** – many entities changed or deleted at once, the rows of a table moved together.
- **Deferred changes** – a change asked while a query is ranged is made when the range ends.
- **Snapshots** – entities and components passed in a fixed order to be hashed, captured or restored.
- **Deterministic** – the same calls give the same handles, tables and ranges on every run.
- **No allocation once grown** – ranges, moves and queued changes reuse their memory tick after tick.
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
w.Set(probe, velocity{Y: 1}) // left

w.Set(ship, velocity{X: 2}) // middle
w.Delete(probe)             // right
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/storage-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/storage-light.svg">
  <img alt="The tables of a world with their values: the rock and the ship in the table of a position, the probe in the table of a position and a velocity; the ship given a velocity moves to the probe's table; the probe deleted, the ship takes its row" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/storage-light.svg">
</picture>
</p>

### Entities

An entity is a handle, plain data to keep anywhere, printed as the index of its slot and the
generation of the slot. A handle kept past a delete is stale: every change leaves it alone, every
read answers for it as for an entity of no component, and it never equals the entity made in its
slot after. A component type is an entity too, returned by `Component[T]`:

```go
a := w.New()
w.Delete(a)
b := w.New()
fmt.Println(a, b, w.Contains(a)) // 1v0 1v1 false
```

### Queries

A query ranges the tables that hold its components, narrowed by `With` and `Without`, and never
looks at an entity of another table:

```go
type marked struct{}

rocks := ecs.NewMapper1[position](w)
ships := ecs.NewMapper2[position, velocity](w)
tagged := ecs.NewMapper3[position, velocity, marked](w)

rocks.NewBatch(2, position{})
ships.NewBatch(3, position{}, velocity{X: 1})
tagged.NewBatch(2, position{}, velocity{X: 1}, marked{})

movers := ecs.NewQuery2[position, velocity](w)                     // left
unmarked := ecs.NewQuery2[position, velocity](w).Without[marked]() // right
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/queries-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/queries-light.svg">
  <img alt="Three tables of a world: two rocks of a position, three ships of a position and a velocity, two of them marked too; the movers query returns the last two tables, five entities, and the unmarked one the middle table alone, three entities" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/queries-light.svg">
</picture>
</p>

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
// left
ship := w.New()
w.Set(ship, position{X: 1})
w.Set(ship, velocity{X: 2})
w.Add[marked](ship)

// right
tagger := ecs.NewMapper2[velocity, marked](w)
probe := w.New()
w.Set(probe, position{X: 4})
tagger.Set(probe, velocity{Y: 1}, marked{})
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/moves-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/moves-light.svg">
  <img alt="The tables an entity passes through: the ship given a velocity, then a marked, moves twice, from the table of a position to that of a position and a velocity and on to that of all three; the probe given both by a mapper moves once, straight to the table of all three" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/moves-light.svg">
</picture>
</p>

So a system that runs every tick keeps a `Query1` to read a component and a `Mapper1` to give or
take one: both look the type up once, where `World.Get`, `Has`, `Set`, `Add` and `Remove` look it
up on every call.

### Batches

A change of every entity a query matches takes a batch of the query, kept with it, and moves the
entities of a table together, a column at a time:

```go
rocks := ecs.NewMapper1[position](w)
spawner := ecs.NewMapper2[position, velocity](w)
marker := ecs.NewMapper1[marked](w)
all := movers.Batch()

rocks.NewBatch(2, position{})
spawner.NewBatch(3, position{}, velocity{X: 1}) // left
marker.SetBatch(all, marked{})                  // middle
w.DeleteBatch(all)                              // right
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/batches-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/batches-light.svg">
  <img alt="The tables of the movers query outlined after each call: three entities made in the table of a position and a velocity, moved together into a table with a marked column too, and deleted, the rocks left alone" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/batches-light.svg">
</picture>
</p>

`RemoveBatch` takes components off a batch as `SetBatch` gives them.

### Relationships

A relationship is a pair of a relation, a component type, and a target, an entity: the holder
holds one pair of a relation for each target, and the holders of one pair lie together as those of
a component do. A query narrows to one target or to any, and a pair goes when its target does:

```go
type likes struct{}

people := ecs.NewMapper1[position](w)
singer, drummer := people.New(position{}), people.New(position{})
fans := []ecs.Entity{people.New(position{}), people.New(position{}), people.New(position{})}

w.AddPair[likes](fans[0], singer)
w.AddPair[likes](fans[1], singer)
w.AddPair[likes](fans[2], drummer)

ofSinger := ecs.NewQuery1[position](w).WithPair[likes](singer) // left
ofAny := ecs.NewQuery1[position](w).WithRelation[likes]()      // middle
w.Delete(singer)                                               // right: ranging ofAny
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/relationships-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/relationships-light.svg">
  <img alt="Three tables: the singer and the drummer, two fans holding the pair of likes and the singer, and one holding the pair of likes and the drummer; WithPair returns the first fans, WithRelation both tables of fans, and once the singer is deleted its fans are back in the table of a position alone" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/relationships-light.svg">
</picture>
</p>

### Reading pairs

A pair holds the value of its relation. A query reads it in place of the component: `Pair` from
the pair of one target, and `Pairs` from every pair, a row for each whose `Target` names the
target. `World.Pairs` ranges the pairs of one entity:

```go
type owes struct {
	Amount int
}

people := ecs.NewMapper1[position](w)
borrower, student := people.New(position{}), people.New(position{})
bank, friend := people.New(position{}), people.New(position{})

w.SetPair(borrower, bank, owes{Amount: 100})
w.SetPair(borrower, friend, owes{Amount: 5})
w.SetPair(student, bank, owes{Amount: 20}) // left

debts := ecs.NewQuery1[owes](w).Pairs[owes]()     // middle
toBank := ecs.NewQuery1[owes](w).Pair[owes](bank) // right
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/pairs-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/pairs-light.svg">
  <img alt="The borrower in a table with a column for each of its two pairs, the student in a table of one; debts yields a row for each of the three pairs with its target, and toBank the two pairs whose target is the bank" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/pairs-light.svg">
</picture>
</p>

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
		w.Delete(row.Entity()) // left: queued
	}
}
// right: made as the range ends
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/deferred-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/deferred-light.svg">
  <img alt="Five movers in one table: in the range, the two past five asked to be deleted and still there; after it, gone, the last row moved into the place of the first" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/deferred-light.svg">
</picture>
</p>

### Snapshots

`World.Snapshot` passes the entities and their components, value by value in a fixed order, to a
function, which hashes them, captures them, or restores a capture into the world. The package
holds no such function: those of the figures below, `capture`, `restore` and a hasher, are a few lines
each in [their generator](docs/images/generator/visitors.go). The component types are the
program's, not the simulation's: a restore keeps them, and the world passes none of them:

```go
rock := rocks.New(position{X: 4, Y: 2})
ship := ships.New(position{X: 1}, velocity{X: 2})

var taken capture
w.Snapshot(taken.Visit) // left

w.Set(ship, position{X: 9})
w.Delete(rock) // middle

restored := restore{capture: &taken}
w.Snapshot(restored.Visit) // right
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/snapshots-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/snapshots-light.svg">
  <img alt="A world of a rock and a ship captured; the ship moved and the rock deleted, the hash changed; the capture restored, the rock and the ship back as they were and the hash the one captured" src="https://raw.githubusercontent.com/gravitton/ecs/refs/heads/main/docs/images/snapshots-light.svg">
</picture>
</p>

Full reference: [pkg.go.dev][link-go-dev-reference].

## Out of scope

- **Systems and a scheduler** – a system is a function the game calls, holding its queries and
  mappers.
- **Observers and events** – a change is seen by the query that ranges it, never announced.
- **Resources** – a value of the whole world is a field of the game, or a component of one entity.
- **Concurrency** – a world is changed in place by one goroutine.

## Benchmarks

<!-- benchmarks -->

| Benchmark                | Entities | gravitton/ecs | vs fastest | mlange-42/ark |
|--------------------------|---------:|--------------:|-----------:|--------------:|
| Get                      |    1,000 |       3.78 ns |      +140% |   **1.58 ns** |
| Get, world               |    1,000 |       11.3 ns |      +616% |   **1.58 ns** |
| Get                      |  100,000 |       6.40 ns |        +1% |   **6.32 ns** |
| Get, world               |  100,000 |       16.6 ns |      +163% |   **6.32 ns** |
| Set                      |    1,000 |       7.44 ns |      +181% |   **2.64 ns** |
| Set, world               |    1,000 |       13.3 ns |      +402% |   **2.64 ns** |
| Set                      |  100,000 |       10.1 ns |       +92% |   **5.24 ns** |
| Set, world               |  100,000 |       15.5 ns |      +195% |   **5.24 ns** |
| Query                    |    1,000 |   **2.15 ns** |        -2% |       2.20 ns |
| Query, columns           |    1,000 |   **0.46 ns** |       -19% |       0.57 ns |
| Query                    |  100,000 |       2.36 ns |        +4% |   **2.27 ns** |
| Query, columns           |  100,000 |   **0.55 ns** |        -2% |       0.57 ns |
| QueryFragmented          |    1,000 |   **2.26 ns** |        -6% |       2.41 ns |
| QueryFragmented, columns |    1,000 |   **0.60 ns** |       -39% |       0.97 ns |
| QueryFragmented          |  100,000 |       2.39 ns |        +5% |   **2.26 ns** |
| QueryFragmented, columns |  100,000 |   **0.56 ns** |        -1% |       0.57 ns |
| NewDelete                |    1,000 |       29.4 ns |       +21% |   **24.2 ns** |
| NewDelete, batch         |    1,000 |   **6.44 ns** |        -9% |       7.09 ns |
| NewDelete                |  100,000 |       30.2 ns |       +22% |   **24.8 ns** |
| NewDelete, batch         |  100,000 |   **7.00 ns** |        -8% |       7.63 ns |
| AddRemove                |    1,000 |   **47.2 ns** |       -17% |       56.8 ns |
| AddRemove, batch         |    1,000 |   **3.14 ns** |       -30% |       4.47 ns |
| AddRemove, world         |    1,000 |       63.1 ns |       +11% |   **56.8 ns** |
| AddRemove                |  100,000 |   **47.7 ns** |       -17% |       57.5 ns |
| AddRemove, batch         |  100,000 |   **3.19 ns** |       -30% |       4.59 ns |
| AddRemove, world         |  100,000 |       64.1 ns |       +11% |   **57.5 ns** |
| AddRemove2               |    1,000 |   **53.3 ns** |       -10% |       59.4 ns |
| AddRemove2, batch        |    1,000 |   **3.82 ns** |       -15% |       4.50 ns |
| AddRemove2               |  100,000 |   **53.5 ns** |       -11% |       60.3 ns |
| AddRemove2, batch        |  100,000 |   **3.70 ns** |       -20% |       4.61 ns |
| DeleteInQuery            |    1,000 |       26.2 ns |       +85% |   **14.2 ns** |
| DeleteInQuery, collected |    1,000 |       16.8 ns |       +19% |   **14.2 ns** |
| DeleteInQuery            |  100,000 |       26.3 ns |       +81% |   **14.5 ns** |
| DeleteInQuery, collected |  100,000 |       19.0 ns |       +31% |   **14.5 ns** |

<!-- /benchmarks -->

The work of each benchmark, the machine and how to read the table are in the
[benchmarks module](docs/benchmarks/README.md), against [mlange-42/ark][link-mlange-ark].

## Resources

- [Flecs][link-flecs-docs] – the model: component types as entities, pairs of a relation and a
  target, their cleanup when the target ends, and the names of the operations.
- [Ark][link-mlange-ark] – the archetype ECS of Go measured against, its mappers, batches and
  tables.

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
[link-flecs-docs]:          https://www.flecs.dev/flecs/
[link-mlange-ark]:          https://github.com/mlange-42/ark
