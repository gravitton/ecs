package ecs_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/ecs"
)

const generations = 1 << 16

func TestNewWorld(t *testing.T) {
	t.Run("returns a world of no entity", func(t *testing.T) {
		assert.Equal(t, ecs.NewWorld().Len(), 0)
	})
	t.Run("returns what the zero World is, a world in use without it", func(t *testing.T) {
		var w ecs.World
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[marked](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.True(t, w.Has[marked](entity))
		assert.Equal(t, w.Len(), 3)
	})
}

func TestWorld_New(t *testing.T) {
	t.Run("returns entities that differ from each other and from the zero Entity", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()

		assert.NotEqual(t, first, second)
		assert.NotEqual(t, first, ecs.Entity{})
		assert.NotEqual(t, second, ecs.Entity{})
	})
	t.Run("returns another entity in the slot of one deleted", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted := w.New()
		w.Delete(deleted)
		reused := w.New()

		assert.NotEqual(t, reused, deleted)
		assert.True(t, w.Contains(reused))
		assert.False(t, w.Contains(deleted))
	})
	t.Run("reuses the slot deleted last first", func(t *testing.T) {
		w, alone := ecs.NewWorld(), ecs.NewWorld()
		first, second := w.New(), w.New()
		alone.New()
		w.Delete(first)
		w.Delete(second)
		alone.Delete(alone.New())

		assert.Equal(t, w.New(), alone.New())
	})
	t.Run("makes the entity at once while a query is ranged", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Set(w.New(), marked{})
		for range ecs.NewQuery1[marked](w).All() {
			entity := w.New()

			assert.True(t, w.Contains(entity))
		}

		assert.Equal(t, w.Len(), 3)
	})
	t.Run("gives the same entities for the same entities made and deleted", func(t *testing.T) {
		assert.Equal(t, scripted(), scripted())
	})
	t.Run("returns the first entity of a slot again once its generation wraps", func(t *testing.T) {
		w := ecs.NewWorld()
		first := w.New()
		entity := first
		for range generations {
			w.Delete(entity)
			entity = w.New()
		}

		assert.Equal(t, entity, first)
	})
	t.Run("makes the entity at once in the range of a query", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Set(w.New(), marked{})
		for range ecs.NewQuery1[marked](w).All() {
			assert.True(t, w.Contains(w.New()))
		}
	})
	t.Run("allocates nothing in the slot of one deleted", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		assert.Allocates(t, func() {
			w.Delete(entity)
			entity = w.New()
		}, 0)
	})
}

func TestWorld_Contains(t *testing.T) {
	t.Run("holds the entities made", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()

		assert.True(t, w.Contains(entity))
	})
	t.Run("holds no entity deleted", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Delete(entity)

		assert.False(t, w.Contains(entity))
	})
	t.Run("holds no zero Entity", func(t *testing.T) {
		assert.False(t, ecs.NewWorld().Contains(ecs.Entity{}))
	})
	t.Run("holds no entity of a slot it has not used", func(t *testing.T) {
		w, other := ecs.NewWorld(), ecs.NewWorld()
		other.New()
		foreign := other.New()

		assert.False(t, w.Contains(foreign))
	})
}

func TestWorld_Delete(t *testing.T) {
	t.Run("leaves the entities alive in the world", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second, third := w.New(), w.New(), w.New()
		w.Delete(first)

		assert.False(t, w.Contains(first))
		assert.True(t, w.Contains(second))
		assert.True(t, w.Contains(third))
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := ecs.NewWorld()
		stale := w.New()
		w.Delete(stale)
		reused, other := w.New(), w.New()
		w.Delete(stale)
		w.Delete(ecs.Entity{})

		assert.Equal(t, w.Len(), 2)
		assert.True(t, w.Contains(reused))
		assert.True(t, w.Contains(other))
	})
	t.Run("takes the components of the entity away with it", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted := w.New()
		w.Set(deleted, position{X: 1})
		w.Delete(deleted)
		reused := w.New()

		assert.Nil(t, w.Get[position](deleted))
		assert.False(t, w.Has[position](reused))
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(deleted, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Delete(deleted)

		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("ends the entity when the outermost range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted := w.New()
		w.Set(deleted, marked{})
		q := ecs.NewQuery1[marked](w)
		for range q.All() {
			for range q.All() {
				w.Delete(deleted)
			}

			assert.True(t, w.Contains(deleted))
		}

		assert.False(t, w.Contains(deleted))
	})
	t.Run("leaves a stale handle alone while a query is ranged", func(t *testing.T) {
		w := ecs.NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Set(w.New(), marked{})
		for range ecs.NewQuery1[marked](w).All() {
			w.Delete(stale)
		}

		assert.Equal(t, w.Len(), 2)
	})
}

func TestWorld_Add(t *testing.T) {
	t.Run("gives the entity the component at its zero value", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Add[position](entity)

		assert.Equal(t, *w.Get[position](entity), position{})
	})
	t.Run("leaves the component the entity has as it is", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[position](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
	})
	t.Run("keeps the other components of the entity", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[marked](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.True(t, w.Has[marked](entity))
	})
	t.Run("makes a type an entity of the world the first time alone", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Add[marked](first)
		w.Add[marked](second)
		w.Set(second, marked{})

		assert.Equal(t, w.Len(), 3)
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := ecs.NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Add[marked](stale)
		w.Add[marked](ecs.Entity{})

		assert.Equal(t, w.Len(), 0)
	})
	t.Run("gives the component when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range ecs.NewQuery1[position](w).All() {
			w.Add[marked](entity)
			w.Add[position](entity)

			assert.False(t, w.Has[marked](entity))
		}

		assert.True(t, w.Has[marked](entity))
		assert.Equal(t, *w.Get[position](entity), position{X: 1})
	})
}

func TestWorld_Get(t *testing.T) {
	t.Run("changes the component through the pointer", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Get[position](entity).X = 5

		assert.Equal(t, *w.Get[position](entity), position{X: 5})
	})
	t.Run("returns nil where there is no component", func(t *testing.T) {
		w := ecs.NewWorld()
		without, stale := w.New(), w.New()
		w.Set(without, velocity{})
		w.Set(stale, position{})
		w.Delete(stale)

		cases := []struct {
			name   string
			entity ecs.Entity
		}{
			{"an entity without it", without},
			{"a stale handle", stale},
			{"the zero Entity", ecs.Entity{}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Nil(t, w.Get[position](c.entity))
			})
		}
	})
	t.Run("returns nil for a type the world was never given, without making it an entity", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()

		assert.Nil(t, w.Get[position](entity))
		assert.Equal(t, w.Len(), 1)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{})
		assert.Allocates(t, func() {
			positionSink = w.Get[position](entity)
		}, 0)
	})
}

func BenchmarkWorld_Get(b *testing.B) {
	w, entities := crowd(1000)
	for i := 0; b.Loop(); i++ {
		positionSink = w.Get[position](entities[i%len(entities)])
	}
}

func TestWorld_Has(t *testing.T) {
	t.Run("reports the components the entity has", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, marked{})

		assert.True(t, w.Has[marked](entity))
		assert.False(t, w.Has[position](entity))
	})
	t.Run("agrees with Get", func(t *testing.T) {
		w := ecs.NewWorld()
		with, without, stale := w.New(), w.New(), w.New()
		w.Set(with, position{})
		w.Set(stale, position{})
		w.Delete(stale)

		for _, entity := range []ecs.Entity{with, without, stale, {}} {
			assert.Equal(t, w.Has[position](entity), w.Get[position](entity) != nil)
		}
	})
	t.Run("makes no type an entity of the world", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Has[position](w.New())

		assert.Equal(t, w.Len(), 1)
	})
}

func TestWorld_Set(t *testing.T) {
	t.Run("gives the entity the component", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1, Y: 2})

		assert.Equal(t, *w.Get[position](entity), position{X: 1, Y: 2})
	})
	t.Run("replaces the component the entity has", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, position{X: 2})

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("keeps the other components of the entity", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, velocity{X: 2})
		w.Set(entity, marked{})

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 2})
		assert.True(t, w.Has[marked](entity))
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := ecs.NewWorld()
		moved, kept := w.New(), w.New()
		w.Set(moved, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Set(moved, velocity{X: 3})

		assert.Equal(t, *w.Get[position](moved), position{X: 1})
		assert.Equal(t, *w.Get[position](kept), position{X: 2})
		assert.False(t, w.Has[velocity](kept))
	})
	t.Run("holds the components whatever the order they were given in", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, position{X: 1})
		w.Set(first, velocity{X: 2})
		w.Set(second, velocity{X: 4})
		w.Set(second, position{X: 3})

		assert.Equal(t, *w.Get[position](first), position{X: 1})
		assert.Equal(t, *w.Get[velocity](first), velocity{X: 2})
		assert.Equal(t, *w.Get[position](second), position{X: 3})
		assert.Equal(t, *w.Get[velocity](second), velocity{X: 4})
	})
	t.Run("makes a type an entity of the world the first time alone", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, position{})
		w.Set(second, position{})

		assert.Equal(t, w.Len(), 3)
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := ecs.NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Set(stale, position{X: 1})
		w.Set(ecs.Entity{}, position{X: 1})

		assert.Equal(t, w.Len(), 0)
		assert.False(t, w.Has[position](stale))
	})
	t.Run("allocates nothing replacing a component", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{})
		assert.Allocates(t, func() {
			w.Set(entity, position{X: 1})
		}, 0)
	})
	t.Run("allocates nothing moving between archetypes it has made", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{})
		w.Set(entity, velocity{})
		w.Remove[velocity](entity)
		assert.Allocates(t, func() {
			w.Set(entity, velocity{X: 1})
			w.Remove[velocity](entity)
		}, 0)
	})
	t.Run("replaces the component when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range ecs.NewQuery1[position](w).All() {
			w.Set(entity, position{X: 2})

			assert.Equal(t, *w.Get[position](entity), position{X: 1})
		}

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("gives the component when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range ecs.NewQuery1[position](w).All() {
			w.Set(entity, velocity{X: 3})

			assert.False(t, w.Has[velocity](entity))
		}

		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 3})
	})
	t.Run("gives the values in the order given when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, marked{})
		for range ecs.NewQuery1[marked](w).All() {
			w.Set(first, position{X: 1})
			w.Set(second, position{X: 2})
			w.Set(first, position{X: 3})
		}

		assert.Equal(t, *w.Get[position](first), position{X: 3})
		assert.Equal(t, *w.Get[position](second), position{X: 2})
	})
	t.Run("leaves out the value of an entity deleted before its turn, the others kept", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(kept, marked{})
		for range ecs.NewQuery1[marked](w).All() {
			w.Delete(deleted)
			w.Set(deleted, position{X: 1})
			w.Set(kept, position{X: 2})
		}

		assert.False(t, w.Contains(deleted))
		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("allocates nothing in a range that changes no more than the one before", func(t *testing.T) {
		w, _ := crowd(8)
		q := ecs.NewQuery1[position](w)
		mark := func() {
			for row := range q.All() {
				w.Set(row.Entity(), marked{})
				w.Set(row.Entity(), position{X: 1})
			}
			for row := range q.All() {
				w.Remove[marked](row.Entity())
			}
		}
		mark()
		assert.Allocates(t, mark, 0)
	})
}

func BenchmarkWorld_Set(b *testing.B) {
	b.Run("replacing", func(b *testing.B) {
		w, entities := crowd(1000)
		for i := 0; b.Loop(); i++ {
			w.Set(entities[i%len(entities)], position{X: 1})
		}
	})
	b.Run("moving", func(b *testing.B) {
		w, entities := crowd(1000)
		for i := 0; b.Loop(); i++ {
			entity := entities[i%len(entities)]
			w.Set(entity, marked{})
			w.Remove[marked](entity)
		}
	})
}

func TestWorld_Remove(t *testing.T) {
	t.Run("takes the component, keeping the others", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, velocity{X: 2})
		w.Remove[position](entity)

		assert.False(t, w.Has[position](entity))
		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 2})
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := ecs.NewWorld()
		moved, kept := w.New(), w.New()
		w.Set(moved, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Remove[position](moved)

		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("leaves an entity without it, a stale handle and the zero Entity alone", func(t *testing.T) {
		w := ecs.NewWorld()
		without, stale := w.New(), w.New()
		w.Set(without, velocity{X: 1})
		w.Set(stale, position{X: 2})
		w.Delete(stale)
		w.Remove[position](without)
		w.Remove[position](stale)
		w.Remove[position](ecs.Entity{})
		w.Remove[marked](without)

		assert.Equal(t, *w.Get[velocity](without), velocity{X: 1})
		assert.Equal(t, w.Len(), 3)
	})
	t.Run("takes the component off when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range ecs.NewQuery1[position](w).All() {
			w.Remove[position](entity)
			w.Remove[velocity](entity)

			assert.True(t, w.Has[position](entity))
		}

		assert.False(t, w.Has[position](entity))
	})
	t.Run("takes off a component given before it in the range", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, marked{})
		for range ecs.NewQuery1[marked](w).All() {
			w.Set(entity, position{X: 1})
			w.Remove[position](entity)
		}

		assert.False(t, w.Has[position](entity))
	})
	t.Run("leaves a component given after it in the range", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range ecs.NewQuery1[position](w).All() {
			w.Remove[position](entity)
			w.Set(entity, position{X: 2})
		}

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("leaves out an entity deleted before its turn, the others kept", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(deleted, position{X: 1})
		w.Set(kept, position{X: 2})
		for range ecs.NewQuery1[position](w).All() {
			w.Delete(deleted)
			w.Remove[position](deleted)
			w.Remove[position](kept)
		}

		assert.False(t, w.Contains(deleted))
		assert.False(t, w.Has[position](kept))
	})
}

func TestWorld_DeleteBatch(t *testing.T) {
	t.Run("ends the entities of the batch alone", func(t *testing.T) {
		w := ecs.NewWorld()
		moving, still, other := w.New(), w.New(), w.New()
		w.Set(moving, position{X: 1})
		w.Set(moving, velocity{X: 2})
		w.Set(still, position{X: 3})
		w.Set(other, velocity{X: 4})
		w.DeleteBatch(ecs.NewQuery1[position](w).Batch())

		assert.False(t, w.Contains(moving))
		assert.False(t, w.Contains(still))
		assert.Equal(t, *w.Get[velocity](other), velocity{X: 4})
	})
	t.Run("agrees with Delete of each entity", func(t *testing.T) {
		w, alone := ecs.NewWorld(), ecs.NewWorld()
		made, each := crowdIn(w, 4), crowdIn(alone, 4)
		w.DeleteBatch(ecs.NewQuery1[position](w).Batch())
		for _, entity := range each {
			alone.Delete(entity)
		}

		assert.Equal(t, w.Len(), alone.Len())
		assert.Equal(t, containedOf(w, made), containedOf(alone, each))
	})
	t.Run("leaves the world as it is for the zero Batch", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Set(w.New(), position{})
		w.DeleteBatch(ecs.Batch{})

		assert.Equal(t, w.Len(), 2)
	})
	t.Run("ends the entities the query matches when the range ends", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Set(w.New(), position{})
		batch := ecs.NewQuery1[position](w).Batch()
		late := w.New()
		for range ecs.NewQuery1[position](w).All() {
			w.DeleteBatch(batch)
			w.Set(late, position{})

			assert.Equal(t, w.Len(), 3)
		}

		assert.Equal(t, w.Len(), 2)
		assert.True(t, w.Has[position](late))
	})
	t.Run("leaves a batch of no entity alone while a query is ranged", func(t *testing.T) {
		w := ecs.NewWorld()
		w.Set(w.New(), position{})
		empty := ecs.NewQuery1[velocity](w).Batch()
		for range ecs.NewQuery1[position](w).All() {
			w.DeleteBatch(empty)
		}

		assert.Equal(t, w.Len(), 2)
	})
	t.Run("panics for a batch of another world", func(t *testing.T) {
		w, other := ecs.NewWorld(), ecs.NewWorld()
		assert.PanicsWith(t, func() {
			w.DeleteBatch(ecs.NewQuery1[position](other).Batch())
		}, ecs.ErrOtherWorld)
	})
	t.Run("panics for a batch of another world while a query is ranged", func(t *testing.T) {
		w, other := ecs.NewWorld(), ecs.NewWorld()
		w.Set(w.New(), position{})
		for range ecs.NewQuery1[position](w).All() {
			assert.PanicsWith(t, func() {
				w.DeleteBatch(ecs.NewQuery1[position](other).Batch())
			}, ecs.ErrOtherWorld)
		}
	})
}

func TestWorld_Len(t *testing.T) {
	t.Run("counts the entities made and not deleted", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second, _ := w.New(), w.New(), w.New()
		w.Delete(first)
		w.Delete(second)
		w.New()

		assert.Equal(t, w.Len(), 2)
	})
	t.Run("is the number of the entities made the world contains", func(t *testing.T) {
		w := ecs.NewWorld()
		made := make([]ecs.Entity, 0, 8)
		for i := range 8 {
			made = append(made, w.New())
			if i%3 == 0 {
				w.Delete(made[i/2])
			}
		}

		assert.Equal(t, w.Len(), containedOf(w, made))
	})
	t.Run("counts each component type the world was given as an entity", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, position{})
		w.Set(second, position{})
		w.Set(second, velocity{})

		assert.Equal(t, w.Len(), 4)
	})
}

func FuzzWorld(f *testing.F) {
	f.Add([]byte{0, 0, 2, 0, 6, 0, 0, 1, 2, 1, 3, 0, 1, 0, 4, 1, 7, 1, 5, 1, 8, 0})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 8, 0, 2, 1, 2, 2, 1, 1, 0, 0, 6, 2, 3, 0, 8, 1})
	f.Fuzz(func(t *testing.T, script []byte) {
		w, m := ecs.NewWorld(), newModel()
		for i := 0; i+1 < len(script); i += 2 {
			m.apply(w, script[i], script[i+1], float64(i))
			assertModel(t, w, m)
		}

		ranged, queued := anchored()
		for range ecs.NewQuery1[marked](ranged).All() {
			for i := 0; i+1 < len(script); i += 2 {
				queued.apply(ranged, script[i], script[i+1], float64(i))
			}
		}
		assertModel(t, ranged, queued)
	})
}

func ExampleWorld() {
	w := ecs.NewWorld()
	ship, rock := w.New(), w.New()
	w.Delete(rock)
	shot := w.New()

	fmt.Println(w.Len(), w.Contains(ship), w.Contains(rock), w.Contains(shot))
	fmt.Println(ship, rock, shot)
	// Output:
	// 2 true false true
	// 1v0 2v0 2v1
}

func ExampleWorld_Add() {
	w := ecs.NewWorld()
	player := w.New()
	w.Add[marked](player)
	w.Set(player, position{X: 1})
	w.Add[position](player)

	fmt.Println(w.Has[marked](player), *w.Get[position](player))
	// Output: true {1 0}
}

func ExampleWorld_Get() {
	w := ecs.NewWorld()
	rock, star := w.New(), w.New()
	w.Set(rock, position{X: 1, Y: 2})
	w.Get[position](rock).Y = 5

	fmt.Println(*w.Get[position](rock), w.Get[position](star))
	// Output: {1 5} <nil>
}

func ExampleWorld_Has() {
	w := ecs.NewWorld()
	ship := w.New()
	w.Add[marked](ship)

	fmt.Println(w.Has[marked](ship), w.Has[velocity](ship))
	// Output: true false
}

func ExampleWorld_Set() {
	w := ecs.NewWorld()
	ship := w.New()
	w.Set(ship, position{X: 1, Y: 2})
	w.Get[position](ship).X += 3

	fmt.Println(*w.Get[position](ship), w.Has[velocity](ship))
	w.Remove[position](ship)
	fmt.Println(w.Get[position](ship))
	// Output:
	// {4 2} false
	// <nil>
}

func ExampleWorld_Remove() {
	w := ecs.NewWorld()
	shot := w.New()
	w.Set(shot, position{X: 1})
	w.Set(shot, velocity{Y: 2})
	w.Remove[velocity](shot)

	fmt.Println(w.Contains(shot), w.Has[velocity](shot), *w.Get[position](shot))
	// Output: true false {1 0}
}

// assertModel asserts that the world holds what the model reckons it does.
func assertModel(t *testing.T, w *ecs.World, m *model) {
	t.Helper()

	assert.Equal(t, w.Len(), len(m.alive)+len(m.given), "length: ")
	ranged := map[ecs.Entity]position{}
	for row := range ecs.NewQuery1[position](w).Without[marked]().All() {
		ranged[row.Entity()] = *row.Get()
	}
	assert.Equal(t, ranged, m.unmarkedPositions(), "query: ")
	for _, entity := range m.made {
		name := entity.String() + ": "
		assert.Equal(t, w.Contains(entity), m.alive[entity], name)
		expected, ok := m.positions[entity]
		if got := w.Get[position](entity); assert.Equal(t, got != nil, ok, name) && ok {
			assert.Equal(t, *got, expected, name)
		}
		speed, ok := m.speeds[entity]
		if got := w.Get[velocity](entity); assert.Equal(t, got != nil, ok, name) && ok {
			assert.Equal(t, *got, speed, name)
		}
		assert.Equal(t, w.Has[marked](entity), m.marks[entity], name)
	}
}

// containedOf returns how many of the entities the world contains.
func containedOf(w *ecs.World, entities []ecs.Entity) int {
	count := 0
	for _, entity := range entities {
		if w.Contains(entity) {
			count++
		}
	}

	return count
}

// scripted returns the entities a world makes through a fixed run of entities made and deleted.
func scripted() []ecs.Entity {
	w := ecs.NewWorld()
	made := make([]ecs.Entity, 0, 16)
	for i := range 16 {
		made = append(made, w.New())
		if i%4 == 3 {
			w.Delete(made[i-1])
			w.Delete(made[i-3])
		}
	}

	return made
}

// position, velocity and marked are components: two of numbers and one of no size.
type (
	position struct{ X, Y float64 }
	velocity struct{ X, Y float64 }
	marked   struct{}
)

// crowd returns a world of the number of entities, each with a position and a velocity, and the
// entities.
func crowd(count int) (*ecs.World, []ecs.Entity) {
	w := ecs.NewWorld()

	return w, crowdIn(w, count)
}

// crowdIn makes the number of entities in the world, each with a position and a velocity, and
// returns them.
func crowdIn(w *ecs.World, count int) []ecs.Entity {
	entities := make([]ecs.Entity, count)
	for i := range entities {
		entities[i] = w.New()
		w.Set(entities[i], position{X: float64(i)})
		w.Set(entities[i], velocity{Y: float64(i)})
	}

	return entities
}

// model is what a world holds by a plain reckoning: the entities made, the components of those
// alive and the component types the world was given.
type model struct {
	made      []ecs.Entity
	alive     map[ecs.Entity]bool
	positions map[ecs.Entity]position
	speeds    map[ecs.Entity]velocity
	marks     map[ecs.Entity]bool
	given     map[string]bool
}

// newModel returns the model of a world of no entity.
func newModel() *model {
	return &model{
		alive:     map[ecs.Entity]bool{},
		positions: map[ecs.Entity]position{},
		speeds:    map[ecs.Entity]velocity{},
		marks:     map[ecs.Entity]bool{},
		given:     map[string]bool{},
	}
}

// apply makes the change of the operation to the entity at the pick, on the world and on the
// model, a component set to the value.
func (m *model) apply(w *ecs.World, operation, pick byte, value float64) {
	if operation%9 == 0 || len(m.made) == 0 {
		entity := w.New()
		m.made = append(m.made, entity)
		m.alive[entity] = true
		return
	}

	entity := m.made[int(pick)%len(m.made)]
	switch operation % 9 {
	case 1:
		w.Delete(entity)
		delete(m.alive, entity)
		delete(m.positions, entity)
		delete(m.speeds, entity)
		delete(m.marks, entity)
	case 2:
		w.Set(entity, position{X: value})
		if m.set(entity, "position") {
			m.positions[entity] = position{X: value}
		}
	case 3:
		w.Remove[position](entity)
		delete(m.positions, entity)
	case 4:
		w.Set(entity, velocity{Y: value})
		if m.set(entity, "velocity") {
			m.speeds[entity] = velocity{Y: value}
		}
	case 5:
		w.Remove[velocity](entity)
		delete(m.speeds, entity)
	case 6:
		w.Add[marked](entity)
		if m.set(entity, "marked") {
			m.marks[entity] = true
		}
	case 7:
		w.Remove[marked](entity)
		delete(m.marks, entity)
	case 8:
		w.Add[position](entity)
		if _, ok := m.positions[entity]; !ok && m.set(entity, "position") {
			m.positions[entity] = position{}
		}
	}
}

// unmarkedPositions returns the positions of the entities alive that are not marked.
func (m *model) unmarkedPositions() map[ecs.Entity]position {
	unmarked := map[ecs.Entity]position{}
	for entity, p := range m.positions {
		if !m.marks[entity] {
			unmarked[entity] = p
		}
	}

	return unmarked
}

// set reports whether an Add or a Set of the type reaches the entity, alive, the type then given
// to the world.
func (m *model) set(entity ecs.Entity, kind string) bool {
	if !m.alive[entity] {
		return false
	}
	m.given[kind] = true

	return true
}

// anchored returns a world of one entity with every component of the model, and the model of it,
// which holds the entity alive and every type given, and never picks it. The entity is the one a
// query of the marked ranges and the one a query of the positions of those not marked leaves out.
func anchored() (*ecs.World, *model) {
	w, m := ecs.NewWorld(), newModel()
	anchor := w.New()
	w.Set(anchor, position{})
	w.Set(anchor, velocity{})
	w.Add[marked](anchor)
	m.alive[anchor] = true
	for _, kind := range []string{"position", "velocity", "marked"} {
		m.given[kind] = true
	}

	return w, m
}

// positionSink keeps the results of the runs measured.
var positionSink *position
