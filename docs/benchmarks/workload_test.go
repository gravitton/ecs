package benchmarks

import (
	"strconv"
	"testing"

	"github.com/gravitton/assert"
)

const (
	gravittonEcs = "gravitton/ecs"
	mlangeArk    = "mlange-42/ark"
)

// sizes is the numbers of entities every workload runs over.
var sizes = []int{1_000, 100_000}

func testWorkloads(t *testing.T, workloads func(entities int) []workload) {
	for _, entities := range sizes {
		all := workloads(entities)
		reference := all[0]
		reference.run()
		want := reference.answer()
		for _, w := range all[1:] {
			t.Run(name(w.library, entities)+" agrees with "+reference.library, func(t *testing.T) {
				w.run()

				assert.Equal(t, w.answer(), want)
			})
		}
	}
}

func benchmarkWorkloads(b *testing.B, workloads func(entities int) []workload) {
	for _, entities := range sizes {
		for _, w := range workloads(entities) {
			b.Run(name(w.library, entities), func(b *testing.B) {
				for b.Loop() {
					w.run()
				}
			})
		}
	}
}

// name returns the name of the runs of a library over the number of entities.
func name(library string, entities int) string {
	return library + "/" + strconv.Itoa(entities)
}

// workload is one piece of work a library does over a world it built: run does it once, and
// answer sums up the world after, the same for every library that did the same work.
type workload struct {
	library string
	run     func()
	answer  func() answer
}

// answer is what a world holds after a workload: its entities with a position, and the sum of
// their positions.
type answer struct {
	entities int
	sum      float64
}

// position, velocity and tags are the components of the workloads.
type (
	position struct{ X, Y float64 }
	velocity struct{ X, Y float64 }
	tag0     struct{}
	tag1     struct{}
	tag2     struct{}
	tag3     struct{}
)

// shuffled returns the indices up to the number in an order fixed for every run.
func shuffled(n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = (i * 7919) % n
	}

	return order
}
