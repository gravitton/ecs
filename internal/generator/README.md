# Generator

Writes the queries and the mappers of `ecs`, of one to twelve components, and their tests:
`query.go`, `query_test.go`, `mapper.go` and `mapper_test.go`, from the templates beside it. The
written files are never edited by hand; a change is made in a template and written again.

From the root of the package:

```sh
go generate .
```

It runs through `go generate` in `ecs` alone and refuses to write anywhere else, so a
`go run` of it from another directory fails and changes nothing. It wraps every paragraph of a
comment at the top level at 100 columns, since the names a template puts in a line set its length.

Its test checks that the files written are those committed:

```sh
go test ./internal/generator
```
