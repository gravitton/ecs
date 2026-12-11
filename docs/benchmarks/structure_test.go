package benchmarks

import (
	"testing"

	ark "github.com/mlange-42/ark/ecs"

	"github.com/gravitton/ecs"
)

func TestNewDelete(t *testing.T) {
	testWorkloads(t, newDeleteWorkloads)
}

func BenchmarkNewDelete(b *testing.B) {
	benchmarkWorkloads(b, newDeleteWorkloads)
}

func TestAddRemove(t *testing.T) {
	testWorkloads(t, addRemoveWorkloads)
}

func BenchmarkAddRemove(b *testing.B) {
	benchmarkWorkloads(b, addRemoveWorkloads)
}

func TestAddRemove2(t *testing.T) {
	testWorkloads(t, addRemove2Workloads)
}

func BenchmarkAddRemove2(b *testing.B) {
	benchmarkWorkloads(b, addRemove2Workloads)
}

func TestDeleteInQuery(t *testing.T) {
	testWorkloads(t, deleteInQueryWorkloads)
}

func BenchmarkDeleteInQuery(b *testing.B) {
	benchmarkWorkloads(b, deleteInQueryWorkloads)
}

// newDeleteWorkloads returns the workloads that delete every entity and make as many again, each
// with a position and a velocity in one move, one entity at a time and as a batch.
func newDeleteWorkloads(entities int) []workload {
	return []workload{
		gravittonNewDelete(entities),
		gravittonNewDeleteBatch(entities),
		arkNewDelete(entities),
		arkNewDeleteBatch(entities),
	}
}

// addRemoveWorkloads returns the workloads that give every entity one component more and take it
// off again, the entity moving twice, one entity at a time and as a batch.
func addRemoveWorkloads(entities int) []workload {
	return []workload{
		gravittonAddRemove(entities),
		gravittonWorldAddRemove(entities),
		gravittonAddRemoveBatch(entities),
		arkAddRemove(entities),
		arkAddRemoveBatch(entities),
	}
}

// addRemove2Workloads returns the workloads that give every entity two components more and take
// them off again, in one move each, one entity at a time and as a batch.
func addRemove2Workloads(entities int) []workload {
	return []workload{
		gravittonAddRemove2(entities),
		gravittonAddRemove2Batch(entities),
		arkAddRemove2(entities),
		arkAddRemove2Batch(entities),
	}
}

// deleteInQueryWorkloads returns the workloads that delete every other entity a query ranges, its
// position at an odd place, and make them again: gravitton in the range, its changes queued until
// the range ends, and both collecting them in the range and deleting and making them after it, as
// ark must, since it locks its world while a query is ranged.
func deleteInQueryWorkloads(entities int) []workload {
	return []workload{gravittonDeleteInQuery(entities), gravittonDeleteInQueryCollected(entities), arkDeleteInQuery(entities)}
}

func gravittonNewDelete(entities int) workload {
	w, made := gravittonWorld(entities)
	m := ecs.NewMapper2[position, velocity](w)

	return workload{
		library: gravittonEcs,
		run: func() {
			for _, entity := range made {
				w.Delete(entity)
			}
			for i := range made {
				made[i] = m.New(position{X: 1}, velocity{X: 1, Y: 1})
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonNewDeleteBatch(entities int) workload {
	w, _ := gravittonWorld(entities)
	m := ecs.NewMapper2[position, velocity](w)
	all := ecs.NewQuery1[position](w).Batch()

	return workload{
		library: gravittonEcs + " batch",
		run: func() {
			w.DeleteBatch(all)
			m.NewBatch(entities, position{X: 1}, velocity{X: 1, Y: 1})
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkNewDelete(entities int) workload {
	w, made := arkWorld(entities)
	m := ark.NewMap2[position, velocity](w)

	return workload{
		library: mlangeArk,
		run: func() {
			for _, entity := range made {
				w.RemoveEntity(entity)
			}
			for i := range made {
				made[i] = m.NewEntity(&position{X: 1}, &velocity{X: 1, Y: 1})
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func arkNewDeleteBatch(entities int) workload {
	w, _ := arkWorld(entities)
	m := ark.NewMap2[position, velocity](w)
	all := ark.NewFilter1[position](w).Register()

	return workload{
		library: mlangeArk + " batch",
		run: func() {
			w.RemoveEntities(all.Batch(), nil)
			m.NewBatch(entities, &position{X: 1}, &velocity{X: 1, Y: 1})
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func gravittonAddRemove(entities int) workload {
	w, made := gravittonWorld(entities)
	m := ecs.NewMapper1[tag0](w)

	return workload{
		library: gravittonEcs,
		run: func() {
			for _, entity := range made {
				m.Add(entity)
			}
			for _, entity := range made {
				m.Remove(entity)
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonWorldAddRemove(entities int) workload {
	w, made := gravittonWorld(entities)

	return workload{
		library: gravittonEcs + " world",
		run: func() {
			for _, entity := range made {
				w.Add[tag0](entity)
			}
			for _, entity := range made {
				w.Remove[tag0](entity)
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonAddRemoveBatch(entities int) workload {
	w, _ := gravittonWorld(entities)
	m := ecs.NewMapper1[tag0](w)
	all := ecs.NewQuery1[position](w).Batch()

	return workload{
		library: gravittonEcs + " batch",
		run: func() {
			m.SetBatch(all, tag0{})
			m.RemoveBatch(all)
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkAddRemove(entities int) workload {
	w, made := arkWorld(entities)
	m := ark.NewMap[tag0](w)

	return workload{
		library: mlangeArk,
		run: func() {
			for _, entity := range made {
				m.Add(entity, &tag0{})
			}
			for _, entity := range made {
				m.Remove(entity)
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func arkAddRemoveBatch(entities int) workload {
	w, _ := arkWorld(entities)
	m := ark.NewMap[tag0](w)
	untagged := ark.NewFilter1[position](w).Without(ark.C[tag0]()).Register()
	tagged := ark.NewFilter1[tag0](w).Register()

	return workload{
		library: mlangeArk + " batch",
		run: func() {
			m.AddBatch(untagged.Batch(), &tag0{})
			m.RemoveBatch(tagged.Batch(), nil)
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func gravittonAddRemove2(entities int) workload {
	w, made := gravittonWorld(entities)
	m := ecs.NewMapper2[tag0, tag1](w)

	return workload{
		library: gravittonEcs,
		run: func() {
			for _, entity := range made {
				m.Add(entity)
			}
			for _, entity := range made {
				m.Remove(entity)
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonAddRemove2Batch(entities int) workload {
	w, _ := gravittonWorld(entities)
	m := ecs.NewMapper2[tag0, tag1](w)
	all := ecs.NewQuery1[position](w).Batch()

	return workload{
		library: gravittonEcs + " batch",
		run: func() {
			m.SetBatch(all, tag0{}, tag1{})
			m.RemoveBatch(all)
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkAddRemove2(entities int) workload {
	w, made := arkWorld(entities)
	m := ark.NewMap2[tag0, tag1](w)

	return workload{
		library: mlangeArk,
		run: func() {
			for _, entity := range made {
				m.Add(entity, &tag0{}, &tag1{})
			}
			for _, entity := range made {
				m.Remove(entity)
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func arkAddRemove2Batch(entities int) workload {
	w, _ := arkWorld(entities)
	m := ark.NewMap2[tag0, tag1](w)
	untagged := ark.NewFilter1[position](w).Without(ark.C[tag0](), ark.C[tag1]()).Register()
	tagged := ark.NewFilter2[tag0, tag1](w).Register()

	return workload{
		library: mlangeArk + " batch",
		run: func() {
			m.AddBatch(untagged.Batch(), &tag0{}, &tag1{})
			m.RemoveBatch(tagged.Batch(), nil)
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}

func gravittonDeleteInQuery(entities int) workload {
	w, _ := gravittonWorld(entities)
	q := ecs.NewQuery1[position](w)
	m := ecs.NewMapper2[position, velocity](w)

	return workload{
		library: gravittonEcs,
		run: func() {
			for row := range q.All() {
				if p := row.Get(); int(p.X)%2 == 1 {
					w.Delete(row.Entity())
					m.New(*p, velocity{X: 1, Y: 1})
				}
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonDeleteInQueryCollected(entities int) workload {
	w, _ := gravittonWorld(entities)
	q := ecs.NewQuery1[position](w)
	m := ecs.NewMapper2[position, velocity](w)
	deleted := make([]position, 0, entities)
	doomed := make([]ecs.Entity, 0, entities)

	return workload{
		library: gravittonEcs + " collected",
		run: func() {
			deleted, doomed = deleted[:0], doomed[:0]
			for row := range q.All() {
				if p := row.Get(); int(p.X)%2 == 1 {
					deleted = append(deleted, *p)
					doomed = append(doomed, row.Entity())
				}
			}
			for _, entity := range doomed {
				w.Delete(entity)
			}
			for _, p := range deleted {
				m.New(p, velocity{X: 1, Y: 1})
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkDeleteInQuery(entities int) workload {
	w, _ := arkWorld(entities)
	filter := ark.NewFilter1[position](w).Register()
	m := ark.NewMap2[position, velocity](w)
	deleted := make([]position, 0, entities)
	doomed := make([]ark.Entity, 0, entities)

	return workload{
		library: mlangeArk,
		run: func() {
			deleted, doomed = deleted[:0], doomed[:0]
			query := filter.Query()
			for query.Next() {
				if p := query.Get(); int(p.X)%2 == 1 {
					deleted = append(deleted, *p)
					doomed = append(doomed, query.Entity())
				}
			}
			for _, entity := range doomed {
				w.RemoveEntity(entity)
			}
			for _, p := range deleted {
				m.NewEntity(&p, &velocity{X: 1, Y: 1})
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}
