# Generator

Writes the queries and the mappers of `ecs`, of one to twelve components, and their tests:
`query.go`, `query_test.go`, `mapper.go` and `mapper_test.go`, from the templates beside it. The
written files are never edited by hand; a change is made in a template and written again.

From the root of the engine:

```sh
go generate ./ecs
```

It runs through `go generate` in `ecs` alone and refuses to write anywhere else, so a
`go run` of it from another directory fails and changes nothing.

Its test checks that the files written are those committed:

```sh
go test ./ecs/internal/generator
```
