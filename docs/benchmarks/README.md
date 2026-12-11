# Benchmarks

`gravitton/ecs` against [mlange-42/ark](https://github.com/mlange-42/ark) v0.8.3, an
archetype ECS of Go built for speed, on the same work over worlds of a thousand and of a hundred
thousand entities. Every benchmark has a test beside it that checks both libraries leave the same
world after the same work, so a timing never compares different work.

```sh
cd docs/benchmarks
go test .                                                    # the worlds agree
go test -run '^$' -bench . -benchmem -count 10 > bench.txt   # the timings
go run ./tables < bench.txt                                  # the tables, medians of the runs
```

`go run ./tables` writes the table below and that of the package's README between their
`benchmarks` markers. This is its own module, so `gravitton/ecs` gains no dependency. CI runs the
agreement tests, under the race detector, and never compares timings.

## Work

| Benchmark       | What each library does                                                                  |
|-----------------|-----------------------------------------------------------------------------------------|
| Get             | reads the position of every entity by its handle, in an order of no locality, through `Query1.Get`, and through `World.Get` as "Get, world" |
| Set             | replaces the position of every entity by its handle, in the same order, through `Mapper1.Set`, and through `World.Set` as "Set, world" |
| Query           | moves every entity by its velocity, all in one archetype                                 |
| QueryFragmented | the same, the entities spread over sixteen archetypes by four tags                        |
| NewDelete       | deletes every entity and makes as many again, each with two components in one move       |
| AddRemove       | gives every entity a tag and takes it off, one component at a time, through `Mapper1.Add` and `Remove`, and through `World.Add` and `Remove` as "AddRemove, world" |
| AddRemove2      | gives every entity two tags and takes them off, in one move each                         |
| DeleteInQuery   | deletes every other entity a query ranges and makes it again, in the range, and after it as "DeleteInQuery, collected" |

ark is measured through its `Map`, which looks the component type up once, as a query or a mapper
does; `World.Get`, `Set`, `Add` and `Remove` look it up on every call, so their rows, marked
"world", measure the convenience of the world against the form ark offers in its place.

NewDelete, AddRemove and AddRemove2 are measured as a batch too, each a row: `DeleteBatch`,
`NewBatch`, `SetBatch` and `RemoveBatch` of a query's batch, against ark's `RemoveEntities`,
`NewBatch`, `AddBatch` and `RemoveBatch` of a filter's.

The queries are measured twice, each a row: by entity, through `All` and ark's `Next` and `Get`, and
by columns, as "columns", through `Tables` and ark's `NextTable` and `GetColumns`, a whole slice of
each component at once. A row compares a form of `gravitton/ecs` with the same form of each library,
or with its only one. In DeleteInQuery, `gravitton/ecs` deletes and makes the entities in the range,
its changes queued until the range ends, and as "collected" collects them in the range and deletes
and makes them after it, as ark, which locks its world while a query is ranged, must.

## Results

Go 1.27 on an Apple M-series machine, medians of ten runs, the whole work of each benchmark; no
allocation in either library once the world has grown, which a slow benchmark of few iterations may
show as the growth of its first ones averaged over them. The fastest time of each row is in bold,
and "vs fastest" is how much longer `gravitton/ecs` takes than the fastest other library, negative
where it is faster.

<!-- benchmarks -->

| Benchmark                | Entities |     gravitton | vs fastest |           ark |
|--------------------------|---------:|--------------:|-----------:|--------------:|
| Get                      |    1,000 |        6.6 µs |      +327% |    **1.6 µs** |
| Get, world               |    1,000 |       11.5 µs |      +637% |    **1.6 µs** |
| Get                      |  100,000 |      953.4 µs |      +144% |  **390.9 µs** |
| Get, world               |  100,000 |       1.69 ms |      +331% |  **390.9 µs** |
| Set                      |    1,000 |        7.4 µs |      +188% |    **2.6 µs** |
| Set, world               |    1,000 |       13.2 µs |      +411% |    **2.6 µs** |
| Set                      |  100,000 |       1.06 ms |      +112% |  **497.4 µs** |
| Set, world               |  100,000 |       1.52 ms |      +206% |  **497.4 µs** |
| Query                    |    1,000 |    **2.1 µs** |        -3% |        2.2 µs |
| Query, columns           |    1,000 |    **0.5 µs** |       -18% |        0.6 µs |
| Query                    |  100,000 |  **227.0 µs** |        ±0% |      227.8 µs |
| Query, columns           |  100,000 |   **56.4 µs** |        -1% |       56.7 µs |
| QueryFragmented          |    1,000 |    **2.3 µs** |        -6% |        2.4 µs |
| QueryFragmented, columns |    1,000 |    **0.6 µs** |       -39% |        1.0 µs |
| QueryFragmented          |  100,000 |      226.7 µs |        ±0% |  **226.4 µs** |
| QueryFragmented, columns |  100,000 |   **55.9 µs** |        -2% |       57.2 µs |
| NewDelete                |    1,000 |       29.4 µs |       +21% |   **24.3 µs** |
| NewDelete, batch         |    1,000 |    **6.3 µs** |       -11% |        7.1 µs |
| NewDelete                |  100,000 |       3.02 ms |       +18% |   **2.56 ms** |
| NewDelete, batch         |  100,000 |  **670.9 µs** |       -14% |      779.0 µs |
| AddRemove                |    1,000 |   **49.0 µs** |       -16% |       58.2 µs |
| AddRemove, batch         |    1,000 |    **3.2 µs** |       -29% |        4.5 µs |
| AddRemove, world         |    1,000 |       75.0 µs |       +29% |   **58.2 µs** |
| AddRemove                |  100,000 |   **5.03 ms** |       -16% |       5.97 ms |
| AddRemove, batch         |  100,000 |  **320.8 µs** |       -30% |      458.8 µs |
| AddRemove, world         |  100,000 |       6.88 ms |       +15% |   **5.97 ms** |
| AddRemove2               |    1,000 |   **53.4 µs** |       -10% |       59.5 µs |
| AddRemove2, batch        |    1,000 |    **3.7 µs** |       -17% |        4.5 µs |
| AddRemove2               |  100,000 |   **5.34 ms** |       -11% |       6.02 ms |
| AddRemove2, batch        |  100,000 |  **370.0 µs** |       -20% |      461.2 µs |
| DeleteInQuery            |    1,000 |       26.3 µs |       +86% |   **14.1 µs** |
| DeleteInQuery            |  100,000 |       2.65 ms |       +84% |   **1.45 ms** |

<!-- /benchmarks -->
