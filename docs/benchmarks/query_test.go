package benchmarks

import (
	"testing"

	ark "github.com/mlange-42/ark/ecs"

	"github.com/gravitton/ecs"
)

func TestQuery(t *testing.T) {
	testWorkloads(t, queryWorkloads)
}

func BenchmarkQuery(b *testing.B) {
	benchmarkWorkloads(b, queryWorkloads)
}

func TestQueryFragmented(t *testing.T) {
	testWorkloads(t, fragmentedWorkloads)
}

func BenchmarkQueryFragmented(b *testing.B) {
	benchmarkWorkloads(b, fragmentedWorkloads)
}

// queryWorkloads returns the workloads that move every entity by its velocity, all in one
// archetype.
func queryWorkloads(entities int) []workload {
	w, _ := gravittonWorld(entities)
	tables, _ := gravittonWorld(entities)
	a, _ := arkWorld(entities)
	columns, _ := arkWorld(entities)

	return []workload{gravittonQuery(w), gravittonQueryTables(tables), arkQuery(a), arkQueryColumns(columns)}
}

// fragmentedWorkloads returns the workloads of queryWorkloads over entities spread across
// sixteen archetypes by the tags they have.
func fragmentedWorkloads(entities int) []workload {
	return []workload{
		gravittonQuery(gravittonFragmented(entities)),
		gravittonQueryTables(gravittonFragmented(entities)),
		arkQuery(arkFragmented(entities)),
		arkQueryColumns(arkFragmented(entities)),
	}
}

// gravittonFragmented returns the world of fragmentedWorkloads.
func gravittonFragmented(entities int) *ecs.World {
	w, made := gravittonWorld(entities)
	for i, entity := range made {
		if i&1 != 0 {
			w.Add[tag0](entity)
		}
		if i&2 != 0 {
			w.Add[tag1](entity)
		}
		if i&4 != 0 {
			w.Add[tag2](entity)
		}
		if i&8 != 0 {
			w.Add[tag3](entity)
		}
	}

	return w
}

// arkFragmented returns the world of fragmentedWorkloads built by ark.
func arkFragmented(entities int) *ark.World {
	a, made := arkWorld(entities)
	m0, m1, m2, m3 := ark.NewMap[tag0](a), ark.NewMap[tag1](a), ark.NewMap[tag2](a), ark.NewMap[tag3](a)
	for i, entity := range made {
		if i&1 != 0 {
			m0.Add(entity, &tag0{})
		}
		if i&2 != 0 {
			m1.Add(entity, &tag1{})
		}
		if i&4 != 0 {
			m2.Add(entity, &tag2{})
		}
		if i&8 != 0 {
			m3.Add(entity, &tag3{})
		}
	}

	return a

}

func gravittonQuery(w *ecs.World) workload {
	q := ecs.NewQuery2[position, velocity](w)

	return workload{
		library: gravittonEcs,
		run: func() {
			for row := range q.All() {
				p, v := row.Get()
				p.X += v.X
				p.Y += v.Y
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonQueryTables(w *ecs.World) workload {
	q := ecs.NewQuery2[position, velocity](w)

	return workload{
		library: gravittonEcs + " columns",
		run: func() {
			for table := range q.Tables() {
				positions, velocities := table.Get()
				for i := range positions {
					positions[i].X += velocities[i].X
					positions[i].Y += velocities[i].Y
				}
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkQuery(w *ark.World) workload {
	filter := ark.NewFilter2[position, velocity](w).Register()

	return workload{
		library: mlangeArk,
		run: func() {
			query := filter.Query()
			for query.Next() {
				p, v := query.Get()
				p.X += v.X
				p.Y += v.Y
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func arkQueryColumns(w *ark.World) workload {
	filter := ark.NewFilter2[position, velocity](w).Register()

	return workload{
		library: mlangeArk + " columns",
		run: func() {
			query := filter.Query()
			for query.NextTable() {
				positions, velocities := query.GetColumns()
				for i := range positions {
					positions[i].X += velocities[i].X
					positions[i].Y += velocities[i].Y
				}
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}
