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

Go 1.27 on an Apple M-series machine, medians of ten runs. A time is the whole work of a benchmark
divided by the entities of its world, so the sizes read alike. Memory and allocations are left out:
neither library allocates once its world has grown, and both keep an entity's components in columns
of their own types, so the bytes they hold differ little. The fastest time of each row is in bold,
and "vs fastest" is how much longer `gravitton/ecs` takes than the fastest other library, negative
where it is faster.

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
