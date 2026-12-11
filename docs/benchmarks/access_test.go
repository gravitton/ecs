package benchmarks

import (
	"testing"

	ark "github.com/mlange-42/ark/ecs"

	"github.com/gravitton/ecs"
)

func TestGet(t *testing.T) {
	testWorkloads(t, getWorkloads)
}

func BenchmarkGet(b *testing.B) {
	benchmarkWorkloads(b, getWorkloads)
}

func TestSet(t *testing.T) {
	testWorkloads(t, setWorkloads)
}

func BenchmarkSet(b *testing.B) {
	benchmarkWorkloads(b, setWorkloads)
}

// getWorkloads returns the workloads that read the position of every entity by its handle, in an
// order of no locality.
func getWorkloads(entities int) []workload {
	return []workload{gravittonGet(entities), gravittonWorldGet(entities), arkGet(entities)}
}

// setWorkloads returns the workloads that replace the position of every entity by its handle, in
// an order of no locality.
func setWorkloads(entities int) []workload {
	return []workload{gravittonSet(entities), gravittonWorldSet(entities), arkSet(entities)}
}

func gravittonGet(entities int) workload {
	w, made := gravittonWorld(entities)
	q := ecs.NewQuery1[position](w)
	order := shuffled(entities)
	read := 0.0

	return workload{
		library: gravittonEcs,
		run: func() {
			read = 0
			for _, i := range order {
				read += q.Get(made[i]).X
			}
		},
		answer: func() answer {
			return answer{entities: entities, sum: read}
		},
	}
}

func gravittonWorldGet(entities int) workload {
	w, made := gravittonWorld(entities)
	order := shuffled(entities)
	read := 0.0

	return workload{
		library: gravittonEcs + " world",
		run: func() {
			read = 0
			for _, i := range order {
				read += w.Get[position](made[i]).X
			}
		},
		answer: func() answer {
			return answer{entities: entities, sum: read}
		},
	}
}

func arkGet(entities int) workload {
	w, made := arkWorld(entities)
	m := ark.NewMap[position](w)
	order := shuffled(entities)
	read := 0.0

	return workload{
		library: mlangeArk,
		run: func() {
			read = 0
			for _, i := range order {
				read += m.Get(made[i]).X
			}
		},
		answer: func() answer {
			return answer{entities: entities, sum: read}
		},
	}
}

func gravittonSet(entities int) workload {
	w, made := gravittonWorld(entities)
	m := ecs.NewMapper1[position](w)
	order := shuffled(entities)

	return workload{
		library: gravittonEcs,
		run: func() {
			for _, i := range order {
				m.Set(made[i], position{X: float64(i), Y: 1})
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func gravittonWorldSet(entities int) workload {
	w, made := gravittonWorld(entities)
	order := shuffled(entities)

	return workload{
		library: gravittonEcs + " world",
		run: func() {
			for _, i := range order {
				w.Set(made[i], position{X: float64(i), Y: 1})
			}
		},
		answer: func() answer {
			return gravittonPositions(w)
		},
	}
}

func arkSet(entities int) workload {
	w, made := arkWorld(entities)
	m := ark.NewMap[position](w)
	order := shuffled(entities)

	return workload{
		library: mlangeArk,
		run: func() {
			for _, i := range order {
				m.Set(made[i], &position{X: float64(i), Y: 1})
			}
		},
		answer: func() answer {
			return arkPositions(w)
		},
	}
}
