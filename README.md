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
equals an entity made after:

```go
a := w.New()
w.Delete(a)
b := w.New()
w.Contains(a) // false
a == b        // false
```

Full reference: [pkg.go.dev][link-go-dev-reference].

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
