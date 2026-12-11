package benchmarks

import (
	ark "github.com/mlange-42/ark/ecs"

	"github.com/gravitton/ecs"
)

// gravittonWorld returns a world of the number of entities, each with a position of its place on
// the x axis and a velocity of one along both, and the entities.
func gravittonWorld(entities int) (*ecs.World, []ecs.Entity) {
	w := ecs.NewWorld()
	m := ecs.NewMapper2[position, velocity](w)
	made := make([]ecs.Entity, entities)
	for i := range made {
		made[i] = m.New(position{X: float64(i)}, velocity{X: 1, Y: 1})
	}

	return w, made
}

// arkWorld returns the world of gravittonWorld built by ark, and the entities.
func arkWorld(entities int) (*ark.World, []ark.Entity) {
	w := ark.NewWorld()
	m := ark.NewMap2[position, velocity](w)
	made := make([]ark.Entity, entities)
	for i := range made {
		made[i] = m.NewEntity(&position{X: float64(i)}, &velocity{X: 1, Y: 1})
	}

	return w, made
}

// gravittonPositions returns the entities with a position of the world and the sum of their
// positions.
func gravittonPositions(w *ecs.World) answer {
	a := answer{}
	for row := range ecs.NewQuery1[position](w).All() {
		p := row.Get()
		a.entities++
		a.sum += p.X + p.Y
	}

	return a
}

// arkPositions returns the entities with a position of the world and the sum of their positions.
func arkPositions(w *ark.World) answer {
	a := answer{}
	query := ark.NewFilter1[position](w).Query()
	for query.Next() {
		p := query.Get()
		a.entities++
		a.sum += p.X + p.Y
	}

	return a
}
