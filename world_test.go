package ecs_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/ecs"
)

const (
	// generations is the number of deletes of one slot before its generation wraps.
	generations = 1 << 16
	// operations is the number of the operations of the model, one for each change it reckons.
	operations = 18
	// steps is the most operations a fuzzed script plays, so the check after each stays quick.
	steps = 128
)

var _ Visitor = (*capture)(nil)

func TestNewWorld(t *testing.T) {
	t.Run("returns a world of no entity", func(t *testing.T) {
		assert.Equal(t, NewWorld().Len(), 0)
	})
	t.Run("returns what the zero World is, a world in use without it", func(t *testing.T) {
		var w World
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[marked](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.True(t, w.Has[marked](entity))
		assert.Equal(t, w.Len(), 1)
	})
}

func TestWorld_New(t *testing.T) {
	t.Run("returns entities that differ from each other and from the zero Entity", func(t *testing.T) {
		w := NewWorld()
		first, second := w.New(), w.New()

		assert.NotEqual(t, first, second)
		assert.NotEqual(t, first, Entity{})
		assert.NotEqual(t, second, Entity{})
	})
	t.Run("returns another entity in the slot of one deleted", func(t *testing.T) {
		w := NewWorld()
		deleted := w.New()
		w.Delete(deleted)
		reused := w.New()

		assert.NotEqual(t, reused, deleted)
		assert.True(t, w.Contains(reused))
		assert.False(t, w.Contains(deleted))
	})
	t.Run("reuses the slot deleted last first", func(t *testing.T) {
		w, alone := NewWorld(), NewWorld()
		first, second := w.New(), w.New()
		alone.New()
		w.Delete(first)
		w.Delete(second)
		alone.Delete(alone.New())

		assert.Equal(t, w.New(), alone.New())
	})
	t.Run("makes the entity at once while a query is ranged", func(t *testing.T) {
		w := NewWorld()
		w.Set(w.New(), marked{})
		for range NewQuery1[marked](w).All() {
			entity := w.New()

			assert.True(t, w.Contains(entity))
		}

		assert.Equal(t, w.Len(), 2)
	})
	t.Run("gives the same entities for the same entities made and deleted", func(t *testing.T) {
		assert.Equal(t, scripted(), scripted())
	})
	t.Run("returns the first entity of a slot again once its generation wraps", func(t *testing.T) {
		w := NewWorld()
		first := w.New()
		entity := first
		for range generations {
			w.Delete(entity)
			entity = w.New()
		}

		assert.Equal(t, entity, first)
	})
	t.Run("makes the entity at once in the range of a query", func(t *testing.T) {
		w := NewWorld()
		w.Set(w.New(), marked{})
		for range NewQuery1[marked](w).All() {
			assert.True(t, w.Contains(w.New()))
		}
	})
	t.Run("allocates nothing in the slot of one deleted", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		assert.Allocates(t, func() {
			w.Delete(entity)
			entity = w.New()
		}, 0)
	})
}

func TestWorld_Contains(t *testing.T) {
	t.Run("holds the entities made", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()

		assert.True(t, w.Contains(entity))
	})
	t.Run("holds no entity deleted", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Delete(entity)

		assert.False(t, w.Contains(entity))
	})
	t.Run("holds no zero Entity", func(t *testing.T) {
		assert.False(t, NewWorld().Contains(Entity{}))
	})
	t.Run("holds no entity of a slot it has not used", func(t *testing.T) {
		w, other := NewWorld(), NewWorld()
		other.New()
		foreign := other.New()

		assert.False(t, w.Contains(foreign))
	})
}

func TestWorld_Delete(t *testing.T) {
	t.Run("leaves the entities alive in the world", func(t *testing.T) {
		w := NewWorld()
		first, second, third := w.New(), w.New(), w.New()
		w.Delete(first)

		assert.False(t, w.Contains(first))
		assert.True(t, w.Contains(second))
		assert.True(t, w.Contains(third))
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := NewWorld()
		stale := w.New()
		w.Delete(stale)
		reused, other := w.New(), w.New()
		w.Delete(stale)
		w.Delete(Entity{})

		assert.Equal(t, w.Len(), 2)
		assert.True(t, w.Contains(reused))
		assert.True(t, w.Contains(other))
	})
	t.Run("takes the components of the entity away with it", func(t *testing.T) {
		w := NewWorld()
		deleted := w.New()
		w.Set(deleted, position{X: 1})
		w.Delete(deleted)
		reused := w.New()

		assert.Nil(t, w.Get[position](deleted))
		assert.False(t, w.Has[position](reused))
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(deleted, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Delete(deleted)

		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("ends the entity when the outermost range ends", func(t *testing.T) {
		w := NewWorld()
		deleted := w.New()
		w.Set(deleted, marked{})
		q := NewQuery1[marked](w)
		for range q.All() {
			for range q.All() {
				w.Delete(deleted)
			}

			assert.True(t, w.Contains(deleted))
		}

		assert.False(t, w.Contains(deleted))
	})
	t.Run("leaves a stale handle alone while a query is ranged", func(t *testing.T) {
		w := NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Set(w.New(), marked{})
		for range NewQuery1[marked](w).All() {
			w.Delete(stale)
		}

		assert.Equal(t, w.Len(), 1)
	})
	t.Run("takes the pairs of the entity off those that hold one, keeping their components", func(t *testing.T) {
		w := NewWorld()
		fan, other, idol := w.New(), w.New(), w.New()
		w.Set(fan, position{X: 1})
		w.AddPair[likes](fan, idol)
		w.AddPair[likes](fan, other)
		w.SetPair(other, idol, owes{Amount: 2})
		w.Delete(idol)
		reused := w.New()

		assert.True(t, w.HasPair[likes](fan, other))
		assert.False(t, w.HasPair[likes](fan, reused))
		assert.Nil(t, w.GetPair[owes](other, reused))
		assert.Equal(t, *w.Get[position](fan), position{X: 1})
	})
	t.Run("ends an entity that holds a pair of itself", func(t *testing.T) {
		w := NewWorld()
		narcissus, kept := w.New(), w.New()
		w.AddPair[likes](narcissus, narcissus)
		w.AddPair[likes](kept, narcissus)
		w.Delete(narcissus)

		assert.False(t, w.Contains(narcissus))
		assert.True(t, w.Contains(kept))
		assert.False(t, w.HasPair[likes](kept, w.New()))
	})
	t.Run("takes the pairs of the entity off when the range ends", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		w.AddPair[likes](fan, idol)
		for range NewQuery1[marked](w).All() {
			w.Delete(idol)

			assert.True(t, w.HasPair[likes](fan, idol))
		}

		assert.False(t, w.HasPair[likes](fan, w.New()))
	})
}

func TestWorld_DeleteBatch(t *testing.T) {
	t.Run("ends the entities of the batch alone", func(t *testing.T) {
		w := NewWorld()
		moving, still, other := w.New(), w.New(), w.New()
		w.Set(moving, position{X: 1})
		w.Set(moving, velocity{X: 2})
		w.Set(still, position{X: 3})
		w.Set(other, velocity{X: 4})
		w.DeleteBatch(NewQuery1[position](w).Batch())

		assert.False(t, w.Contains(moving))
		assert.False(t, w.Contains(still))
		assert.Equal(t, *w.Get[velocity](other), velocity{X: 4})
	})
	t.Run("agrees with Delete of each entity", func(t *testing.T) {
		w, alone := NewWorld(), NewWorld()
		made, each := crowdIn(w, 4), crowdIn(alone, 4)
		w.DeleteBatch(NewQuery1[position](w).Batch())
		for _, entity := range each {
			alone.Delete(entity)
		}

		assert.Equal(t, w.Len(), alone.Len())
		assert.Equal(t, containedOf(w, made), containedOf(alone, each))
	})
	t.Run("leaves the world as it is for the zero Batch", func(t *testing.T) {
		w := NewWorld()
		w.Set(w.New(), position{})
		w.DeleteBatch(Batch{})

		assert.Equal(t, w.Len(), 1)
	})
	t.Run("ends the entities the query matches when the range ends", func(t *testing.T) {
		w := NewWorld()
		w.Set(w.New(), position{})
		batch := NewQuery1[position](w).Batch()
		late := w.New()
		for range NewQuery1[position](w).All() {
			w.DeleteBatch(batch)
			w.Set(late, position{})

			assert.Equal(t, w.Len(), 2)
		}

		assert.Equal(t, w.Len(), 1)
		assert.True(t, w.Has[position](late))
	})
	t.Run("leaves a batch of no entity alone while a query is ranged", func(t *testing.T) {
		w := NewWorld()
		w.Set(w.New(), position{})
		empty := NewQuery1[velocity](w).Batch()
		for range NewQuery1[position](w).All() {
			w.DeleteBatch(empty)
		}

		assert.Equal(t, w.Len(), 1)
	})
	t.Run("takes the pairs of the entities off those that hold one", func(t *testing.T) {
		w := NewWorld()
		fan, idol, other := w.New(), w.New(), w.New()
		w.Set(idol, marked{})
		w.Set(fan, position{X: 1})
		w.AddPair[likes](fan, idol)
		w.AddPair[likes](fan, other)
		w.AddPair[likes](idol, idol)
		w.DeleteBatch(NewQuery1[marked](w).Batch())
		reused := w.New()

		assert.False(t, w.HasPair[likes](fan, reused))
		assert.True(t, w.HasPair[likes](fan, other))
		assert.Equal(t, *w.Get[position](fan), position{X: 1})
	})
	t.Run("agrees with Delete of each entity, pairs included", func(t *testing.T) {
		w, alone := NewWorld(), NewWorld()
		made, each := related(w), related(alone)
		w.DeleteBatch(NewQuery1[marked](w).Batch())
		for _, entity := range each[:2] {
			alone.Delete(entity)
		}

		assert.Equal(t, w.Len(), alone.Len())
		assert.Equal(t, NewQuery1[position](w).WithRelation[likes]().Len(), NewQuery1[position](alone).WithRelation[likes]().Len())
		assert.Equal(t, w.HasPair[likes](made[2], made[3]), alone.HasPair[likes](each[2], each[3]))
	})
	t.Run("allocates nothing taking off the pairs of targets deleted again", func(t *testing.T) {
		w := NewWorld()
		fan := w.New()
		w.Set(fan, position{})
		idols := NewMapper1[marked](w)
		batch := NewQuery1[marked](w).Batch()
		assert.Allocates(t, func() {
			first, second := idols.New(marked{}), idols.New(marked{})
			w.AddPair[likes](fan, first)
			w.AddPair[likes](fan, second)
			w.DeleteBatch(batch)
		}, 0)
	})
	t.Run("panics for a batch of another world", func(t *testing.T) {
		w, other := NewWorld(), NewWorld()
		assert.PanicsWith(t, func() {
			w.DeleteBatch(NewQuery1[position](other).Batch())
		}, ErrOtherWorld)
	})
	t.Run("panics for a batch of another world while a query is ranged", func(t *testing.T) {
		w, other := NewWorld(), NewWorld()
		w.Set(w.New(), position{})
		for range NewQuery1[position](w).All() {
			assert.PanicsWith(t, func() {
				w.DeleteBatch(NewQuery1[position](other).Batch())
			}, ErrOtherWorld)
		}
	})
}

func TestWorld_Add(t *testing.T) {
	t.Run("gives the entity the component at its zero value", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Add[position](entity)

		assert.Equal(t, *w.Get[position](entity), position{})
	})
	t.Run("leaves the component the entity has as it is", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[position](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
	})
	t.Run("keeps the other components of the entity", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Add[marked](entity)

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.True(t, w.Has[marked](entity))
	})
	t.Run("makes a type an entity of the world the first time alone", func(t *testing.T) {
		w, given := NewWorld(), NewWorld()
		first, second := w.New(), w.New()
		w.Add[marked](first)
		w.Add[marked](second)
		w.Set(second, marked{})
		given.Component[marked]()

		assert.Equal(t, nextComponent(w), nextComponent(given))
		assert.True(t, w.Contains(w.Component[marked]()))
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Add[marked](stale)
		w.Add[marked](Entity{})

		assert.Equal(t, w.Len(), 0)
	})
	t.Run("gives the component when the range ends", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range NewQuery1[position](w).All() {
			w.Add[marked](entity)
			w.Add[position](entity)

			assert.False(t, w.Has[marked](entity))
		}

		assert.True(t, w.Has[marked](entity))
		assert.Equal(t, *w.Get[position](entity), position{X: 1})
	})
}

func TestWorld_AddPair(t *testing.T) {
	t.Run("gives the entity the pair at its zero value", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.AddPair[owes](fan, idol)

		assert.Equal(t, *w.GetPair[owes](fan, idol), owes{})
	})
	t.Run("leaves the pair the entity holds as it is", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.SetPair(fan, idol, owes{Amount: 1})
		w.AddPair[owes](fan, idol)

		assert.Equal(t, *w.GetPair[owes](fan, idol), owes{Amount: 1})
	})
	t.Run("gives a pair of a relation for each target, apart from the component of the relation", func(t *testing.T) {
		w := NewWorld()
		fan, first, second := w.New(), w.New(), w.New()
		w.SetPair(fan, first, owes{Amount: 1})
		w.SetPair(fan, second, owes{Amount: 2})
		w.Set(fan, owes{Amount: 3})

		assert.Equal(t, *w.GetPair[owes](fan, first), owes{Amount: 1})
		assert.Equal(t, *w.GetPair[owes](fan, second), owes{Amount: 2})
		assert.Equal(t, *w.Get[owes](fan), owes{Amount: 3})
	})
	t.Run("makes the relation an entity of the world, and the pair none", func(t *testing.T) {
		w, given := NewWorld(), NewWorld()
		fan, first, second := w.New(), w.New(), w.New()
		w.AddPair[likes](fan, first)
		w.AddPair[likes](fan, second)
		given.Component[likes]()

		assert.Equal(t, nextComponent(w), nextComponent(given))
		assert.Equal(t, w.Len(), 3)
	})
	t.Run("leaves a stale handle and the zero Entity alone, as either side", func(t *testing.T) {
		w := NewWorld()
		alive, stale := w.New(), w.New()
		w.Delete(stale)
		w.AddPair[likes](stale, alive)
		w.AddPair[likes](alive, stale)
		w.AddPair[likes](alive, Entity{})
		w.AddPair[likes](Entity{}, alive)

		assert.Equal(t, w.Len(), 1)
		assert.False(t, w.HasPair[likes](alive, w.New()))
	})
	t.Run("gives the pair when the range ends", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		for range NewQuery1[marked](w).All() {
			w.AddPair[likes](fan, idol)

			assert.False(t, w.HasPair[likes](fan, idol))
		}

		assert.True(t, w.HasPair[likes](fan, idol))
	})
	t.Run("leaves out the pair of a target deleted before its turn", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		for range NewQuery1[marked](w).All() {
			w.Delete(idol)
			w.AddPair[likes](fan, idol)
		}
		reused := w.New()

		assert.False(t, w.HasPair[likes](fan, reused))
		assert.False(t, NewQuery1[marked](w).WithRelation[likes]().Len() > 0)
	})
	t.Run("allocates nothing relating the slot of a target deleted again", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, position{})
		w.AddPair[likes](fan, idol)
		assert.Allocates(t, func() {
			w.Delete(idol)
			idol = w.New()
			w.AddPair[likes](fan, idol)
		}, 0)
	})
}

func TestWorld_Get(t *testing.T) {
	t.Run("changes the component through the pointer", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Get[position](entity).X = 5

		assert.Equal(t, *w.Get[position](entity), position{X: 5})
	})
	t.Run("returns nil where there is no component", func(t *testing.T) {
		w := NewWorld()
		without, stale := w.New(), w.New()
		w.Set(without, velocity{})
		w.Set(stale, position{})
		w.Delete(stale)

		cases := []struct {
			name   string
			entity Entity
		}{
			{"an entity without it", without},
			{"a stale handle", stale},
			{"the zero Entity", Entity{}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Nil(t, w.Get[position](c.entity))
			})
		}
	})
	t.Run("returns nil for a type the world was never given, without making it an entity", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()

		assert.Nil(t, w.Get[position](entity))
		assert.Equal(t, nextComponent(w), nextComponent(NewWorld()))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		w := NewWorld()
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

func TestWorld_GetPair(t *testing.T) {
	t.Run("changes the pair through the pointer", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.SetPair(fan, idol, owes{Amount: 1})
		w.GetPair[owes](fan, idol).Amount = 5

		assert.Equal(t, *w.GetPair[owes](fan, idol), owes{Amount: 5})
	})
	t.Run("returns nil where there is no pair", func(t *testing.T) {
		w := NewWorld()
		fan, idol, other, stale := w.New(), w.New(), w.New(), w.New()
		w.SetPair(fan, idol, owes{})
		w.Delete(stale)

		cases := []struct {
			name           string
			entity, target Entity
		}{
			{"an entity without it", other, idol},
			{"another target", fan, other},
			{"a stale handle", stale, idol},
			{"a stale target", fan, stale},
			{"the zero Entity", Entity{}, idol},
			{"the zero Entity as the target", fan, Entity{}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Nil(t, w.GetPair[owes](c.entity, c.target))
			})
		}
	})
	t.Run("returns nil for a relation or a pair the world was never given, making neither", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.AddPair[owes](idol, fan)

		given := NewWorld()
		given.Component[owes]()

		assert.Nil(t, w.GetPair[likes](fan, idol))
		assert.Nil(t, w.GetPair[owes](fan, idol))
		assert.Equal(t, nextComponent(w), nextComponent(given))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.SetPair(fan, idol, owes{})
		assert.Allocates(t, func() {
			owesSink = w.GetPair[owes](fan, idol)
		}, 0)
	})
}

func TestWorld_Pairs(t *testing.T) {
	t.Run("ranges the pairs of the relation, the target and the value of each, by their targets", func(t *testing.T) {
		w := NewWorld()
		borrower, first, second := w.New(), w.New(), w.New()
		w.SetPair(borrower, second, owes{Amount: 2})
		w.SetPair(borrower, first, owes{Amount: 1})
		w.AddPair[likes](borrower, second)
		w.AddPair[likes](borrower, first)
		w.Set(borrower, owes{Amount: 3})

		assert.Equal(t, debtsOf(w, borrower), map[Entity]int{first: 1, second: 2})
		assert.Equal(t, targetsOf(w, borrower), []Entity{first, second})
	})
	t.Run("agrees with GetPair", func(t *testing.T) {
		w := NewWorld()
		borrower, first, second := w.New(), w.New(), w.New()
		w.SetPair(borrower, first, owes{Amount: 1})
		w.SetPair(borrower, second, owes{Amount: 2})
		for target, value := range w.Pairs[owes](borrower) {
			assert.Equal(t, value, w.GetPair[owes](borrower, target))
		}
	})
	t.Run("ranges none where there is no pair", func(t *testing.T) {
		w := NewWorld()
		borrower, lender, stale := w.New(), w.New(), w.New()
		w.SetPair(borrower, lender, owes{Amount: 1})
		w.SetPair(stale, lender, owes{Amount: 1})
		w.Delete(stale)

		cases := []struct {
			name   string
			entity Entity
		}{
			{"an entity without one", lender},
			{"a stale handle", stale},
			{"the zero Entity", Entity{}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, debtsOf(w, c.entity), map[Entity]int{})
			})
		}
		assert.Equal(t, targetsOf(w, borrower), []Entity(nil))
	})
	t.Run("changes the pairs through the pointers", func(t *testing.T) {
		w := NewWorld()
		borrower, lender := w.New(), w.New()
		w.SetPair(borrower, lender, owes{Amount: 1})
		for _, value := range w.Pairs[owes](borrower) {
			value.Amount = 5
		}

		assert.Equal(t, *w.GetPair[owes](borrower, lender), owes{Amount: 5})
	})
	t.Run("makes the changes asked while ranged when the range ends", func(t *testing.T) {
		w := NewWorld()
		borrower, first, second := w.New(), w.New(), w.New()
		w.SetPair(borrower, first, owes{Amount: 1})
		w.SetPair(borrower, second, owes{Amount: 2})
		for target := range w.Pairs[owes](borrower) {
			w.RemovePair[owes](borrower, target)
		}

		assert.Equal(t, debtsOf(w, borrower), map[Entity]int{})
	})
	t.Run("stops where the loop breaks", func(t *testing.T) {
		w := NewWorld()
		borrower := w.New()
		w.SetPair(borrower, w.New(), owes{Amount: 1})
		w.SetPair(borrower, w.New(), owes{Amount: 2})
		count := 0
		for range w.Pairs[owes](borrower) {
			count++
			break
		}

		assert.Equal(t, count, 1)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		w := NewWorld()
		borrower := w.New()
		w.SetPair(borrower, w.New(), owes{Amount: 1})
		assert.Allocates(t, func() {
			for _, value := range w.Pairs[owes](borrower) {
				owesSink = value
			}
		}, 0)
	})
}

func TestWorld_Has(t *testing.T) {
	t.Run("reports the components the entity has", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, marked{})

		assert.True(t, w.Has[marked](entity))
		assert.False(t, w.Has[position](entity))
	})
	t.Run("agrees with Get", func(t *testing.T) {
		w := NewWorld()
		with, without, stale := w.New(), w.New(), w.New()
		w.Set(with, position{})
		w.Set(stale, position{})
		w.Delete(stale)

		for _, entity := range []Entity{with, without, stale, {}} {
			assert.Equal(t, w.Has[position](entity), w.Get[position](entity) != nil)
		}
	})
	t.Run("makes no type an entity of the world", func(t *testing.T) {
		w := NewWorld()
		w.Has[position](w.New())

		assert.Equal(t, nextComponent(w), nextComponent(NewWorld()))
	})
}

func TestWorld_HasPair(t *testing.T) {
	t.Run("reports the pairs the entity holds", func(t *testing.T) {
		w := NewWorld()
		fan, idol, other := w.New(), w.New(), w.New()
		w.AddPair[likes](fan, idol)

		assert.True(t, w.HasPair[likes](fan, idol))
		assert.False(t, w.HasPair[likes](fan, other))
		assert.False(t, w.HasPair[likes](idol, fan))
		assert.False(t, w.HasPair[owes](fan, idol))
	})
	t.Run("agrees with GetPair", func(t *testing.T) {
		w := NewWorld()
		fan, idol, stale := w.New(), w.New(), w.New()
		w.AddPair[owes](fan, idol)
		w.AddPair[owes](stale, idol)
		w.Delete(stale)

		for _, entity := range []Entity{fan, idol, stale, {}} {
			for _, target := range []Entity{fan, idol, stale, {}} {
				assert.Equal(t, w.HasPair[owes](entity, target), w.GetPair[owes](entity, target) != nil)
			}
		}
	})
	t.Run("makes no relation an entity of the world", func(t *testing.T) {
		w := NewWorld()
		w.HasPair[likes](w.New(), w.New())

		assert.Equal(t, w.Len(), 2)
	})
}

func TestWorld_Set(t *testing.T) {
	t.Run("gives the entity the component", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1, Y: 2})

		assert.Equal(t, *w.Get[position](entity), position{X: 1, Y: 2})
	})
	t.Run("replaces the component the entity has", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, position{X: 2})

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("keeps the other components of the entity", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, velocity{X: 2})
		w.Set(entity, marked{})

		assert.Equal(t, *w.Get[position](entity), position{X: 1})
		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 2})
		assert.True(t, w.Has[marked](entity))
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := NewWorld()
		moved, kept := w.New(), w.New()
		w.Set(moved, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Set(moved, velocity{X: 3})

		assert.Equal(t, *w.Get[position](moved), position{X: 1})
		assert.Equal(t, *w.Get[position](kept), position{X: 2})
		assert.False(t, w.Has[velocity](kept))
	})
	t.Run("holds the components whatever the order they were given in", func(t *testing.T) {
		w := NewWorld()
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
		w, given := NewWorld(), NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, position{})
		w.Set(second, position{})
		given.Component[position]()

		assert.Equal(t, nextComponent(w), nextComponent(given))
		assert.True(t, w.Contains(w.Component[position]()))
	})
	t.Run("leaves a stale handle and the zero Entity alone", func(t *testing.T) {
		w := NewWorld()
		stale := w.New()
		w.Delete(stale)
		w.Set(stale, position{X: 1})
		w.Set(Entity{}, position{X: 1})

		assert.Equal(t, w.Len(), 0)
		assert.False(t, w.Has[position](stale))
	})
	t.Run("allocates nothing replacing a component", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{})
		assert.Allocates(t, func() {
			w.Set(entity, position{X: 1})
		}, 0)
	})
	t.Run("allocates nothing moving between archetypes it has made", func(t *testing.T) {
		w := NewWorld()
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
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range NewQuery1[position](w).All() {
			w.Set(entity, position{X: 2})

			assert.Equal(t, *w.Get[position](entity), position{X: 1})
		}

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("gives the component when the range ends", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range NewQuery1[position](w).All() {
			w.Set(entity, velocity{X: 3})

			assert.False(t, w.Has[velocity](entity))
		}

		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 3})
	})
	t.Run("gives the values in the order given when the range ends", func(t *testing.T) {
		w := NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, marked{})
		for range NewQuery1[marked](w).All() {
			w.Set(first, position{X: 1})
			w.Set(second, position{X: 2})
			w.Set(first, position{X: 3})
		}

		assert.Equal(t, *w.Get[position](first), position{X: 3})
		assert.Equal(t, *w.Get[position](second), position{X: 2})
	})
	t.Run("leaves out the value of an entity deleted before its turn, the others kept", func(t *testing.T) {
		w := NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(kept, marked{})
		for range NewQuery1[marked](w).All() {
			w.Delete(deleted)
			w.Set(deleted, position{X: 1})
			w.Set(kept, position{X: 2})
		}

		assert.False(t, w.Contains(deleted))
		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("allocates nothing in a range that changes no more than the one before", func(t *testing.T) {
		w, _ := crowd(8)
		q := NewQuery1[position](w)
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

func TestWorld_SetPair(t *testing.T) {
	t.Run("gives the entity the pair of the value, replacing the one it has", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.SetPair(fan, idol, owes{Amount: 1})
		w.SetPair(fan, idol, owes{Amount: 2})

		assert.Equal(t, *w.GetPair[owes](fan, idol), owes{Amount: 2})
	})
	t.Run("keeps the components and the other pairs of the entity", func(t *testing.T) {
		w := NewWorld()
		fan, first, second := w.New(), w.New(), w.New()
		w.Set(fan, position{X: 1})
		w.AddPair[likes](fan, first)
		w.SetPair(fan, second, owes{Amount: 2})

		assert.Equal(t, *w.Get[position](fan), position{X: 1})
		assert.True(t, w.HasPair[likes](fan, first))
		assert.Equal(t, *w.GetPair[owes](fan, second), owes{Amount: 2})
	})
	t.Run("leaves a stale handle and the zero Entity alone, as either side", func(t *testing.T) {
		w := NewWorld()
		alive, stale := w.New(), w.New()
		w.Delete(stale)
		w.SetPair(stale, alive, owes{Amount: 1})
		w.SetPair(alive, stale, owes{Amount: 1})
		w.SetPair(alive, Entity{}, owes{Amount: 1})

		assert.Equal(t, w.Len(), 1)
	})
	t.Run("gives the pair of the value when the range ends", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		for range NewQuery1[marked](w).All() {
			w.SetPair(fan, idol, owes{Amount: 1})
			w.SetPair(fan, idol, owes{Amount: 2})

			assert.Nil(t, w.GetPair[owes](fan, idol))
		}

		assert.Equal(t, *w.GetPair[owes](fan, idol), owes{Amount: 2})
	})
	t.Run("leaves out the pair of a target deleted before its turn", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		for range NewQuery1[marked](w).All() {
			w.Delete(idol)
			w.SetPair(fan, idol, owes{Amount: 1})
		}

		assert.Nil(t, w.GetPair[owes](fan, w.New()))
	})
}

func TestWorld_Remove(t *testing.T) {
	t.Run("takes the component, keeping the others", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		w.Set(entity, velocity{X: 2})
		w.Remove[position](entity)

		assert.False(t, w.Has[position](entity))
		assert.Equal(t, *w.Get[velocity](entity), velocity{X: 2})
	})
	t.Run("keeps the components of the entity moved into the row it leaves", func(t *testing.T) {
		w := NewWorld()
		moved, kept := w.New(), w.New()
		w.Set(moved, position{X: 1})
		w.Set(kept, position{X: 2})
		w.Remove[position](moved)

		assert.Equal(t, *w.Get[position](kept), position{X: 2})
	})
	t.Run("leaves an entity without it, a stale handle and the zero Entity alone", func(t *testing.T) {
		w := NewWorld()
		without, stale := w.New(), w.New()
		w.Set(without, velocity{X: 1})
		w.Set(stale, position{X: 2})
		w.Delete(stale)
		w.Remove[position](without)
		w.Remove[position](stale)
		w.Remove[position](Entity{})
		w.Remove[marked](without)

		assert.Equal(t, *w.Get[velocity](without), velocity{X: 1})
		assert.Equal(t, w.Len(), 1)
	})
	t.Run("takes the component off when the range ends", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range NewQuery1[position](w).All() {
			w.Remove[position](entity)
			w.Remove[velocity](entity)

			assert.True(t, w.Has[position](entity))
		}

		assert.False(t, w.Has[position](entity))
	})
	t.Run("takes off a component given before it in the range", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, marked{})
		for range NewQuery1[marked](w).All() {
			w.Set(entity, position{X: 1})
			w.Remove[position](entity)
		}

		assert.False(t, w.Has[position](entity))
	})
	t.Run("leaves a component given after it in the range", func(t *testing.T) {
		w := NewWorld()
		entity := w.New()
		w.Set(entity, position{X: 1})
		for range NewQuery1[position](w).All() {
			w.Remove[position](entity)
			w.Set(entity, position{X: 2})
		}

		assert.Equal(t, *w.Get[position](entity), position{X: 2})
	})
	t.Run("leaves out an entity deleted before its turn, the others kept", func(t *testing.T) {
		w := NewWorld()
		deleted, kept := w.New(), w.New()
		w.Set(deleted, position{X: 1})
		w.Set(kept, position{X: 2})
		for range NewQuery1[position](w).All() {
			w.Delete(deleted)
			w.Remove[position](deleted)
			w.Remove[position](kept)
		}

		assert.False(t, w.Contains(deleted))
		assert.False(t, w.Has[position](kept))
	})
}

func TestWorld_RemovePair(t *testing.T) {
	t.Run("takes the pair off, keeping the others", func(t *testing.T) {
		w := NewWorld()
		fan, first, second := w.New(), w.New(), w.New()
		w.AddPair[likes](fan, first)
		w.AddPair[likes](fan, second)
		w.RemovePair[likes](fan, first)

		assert.False(t, w.HasPair[likes](fan, first))
		assert.True(t, w.HasPair[likes](fan, second))
	})
	t.Run("leaves an entity without it, a stale handle and the zero Entity alone", func(t *testing.T) {
		w := NewWorld()
		fan, idol, stale := w.New(), w.New(), w.New()
		w.AddPair[likes](fan, idol)
		w.Delete(stale)
		w.RemovePair[likes](idol, fan)
		w.RemovePair[likes](stale, idol)
		w.RemovePair[likes](fan, stale)
		w.RemovePair[likes](fan, Entity{})
		w.RemovePair[owes](fan, idol)

		assert.True(t, w.HasPair[likes](fan, idol))
		assert.Equal(t, w.Len(), 2)
	})
	t.Run("takes the pair off when the range ends", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Set(fan, marked{})
		w.AddPair[likes](fan, idol)
		for range NewQuery1[marked](w).All() {
			w.RemovePair[likes](fan, idol)

			assert.True(t, w.HasPair[likes](fan, idol))
		}

		assert.False(t, w.HasPair[likes](fan, idol))
	})
}

func TestWorld_Component(t *testing.T) {
	t.Run("returns the entity of the type, made the first time alone", func(t *testing.T) {
		w := NewWorld()
		first := w.Component[position]()
		w.Set(w.New(), position{})

		assert.Equal(t, w.Component[position](), first)
		assert.True(t, w.Contains(first))
		assert.Equal(t, w.Len(), 1)
	})
	t.Run("makes the type apart from the entities New makes", func(t *testing.T) {
		w, alone := NewWorld(), NewWorld()
		for _, world := range []*World{w, alone} {
			world.Delete(world.New())
		}
		w.Component[position]()
		made := w.New()
		w.Set(made, velocity{})

		assert.Equal(t, []Entity{made, w.New()}, []Entity{alone.New(), alone.New()})
	})
	t.Run("holds components of its own, ranged by queries", func(t *testing.T) {
		w := NewWorld()
		kind, entity := w.Component[position](), w.New()
		w.Set(kind, description{Name: "position"})
		w.Set(entity, description{Name: "ship"})

		assert.Equal(t, *w.Get[description](kind), description{Name: "position"})
		assert.Equal(t, entitiesOfQuery1(NewQuery1[description](w)), []Entity{kind, entity})
	})
	t.Run("is the target of a pair", func(t *testing.T) {
		w := NewWorld()
		kind, entity := w.Component[position](), w.New()
		w.Add[marked](entity)
		w.AddPair[likes](entity, kind)

		var targets []Entity
		for target := range w.Pairs[likes](entity) {
			targets = append(targets, target)
		}

		assert.True(t, w.HasPair[likes](entity, kind))
		assert.Equal(t, targets, []Entity{kind})
		assert.Equal(t, entitiesOfQuery1(NewQuery1[marked](w).WithPair[likes](kind)), []Entity{entity})
	})
	t.Run("is left alone by Delete, at once and when the range ends", func(t *testing.T) {
		w := NewWorld()
		kind := w.Component[position]()
		w.Set(kind, description{Name: "position"})
		w.Delete(kind)
		for range NewQuery1[description](w).All() {
			w.Delete(kind)
		}

		assert.True(t, w.Contains(kind))
		assert.Equal(t, *w.Get[description](kind), description{Name: "position"})
	})
	t.Run("is left alone by DeleteBatch, the other entities of the batch ended", func(t *testing.T) {
		w := NewWorld()
		kind, entity := w.Component[position](), w.New()
		w.Set(kind, description{Name: "position"})
		w.Set(entity, description{Name: "ship"})
		w.DeleteBatch(NewQuery1[description](w).Batch())

		assert.True(t, w.Contains(kind))
		assert.False(t, w.Contains(entity))
	})
	t.Run("allocates nothing for a type made", func(t *testing.T) {
		w := NewWorld()
		w.Component[position]()
		assert.Allocates(t, func() {
			entitySink = w.Component[position]()
		}, 0)
	})
}

func TestWorld_Len(t *testing.T) {
	t.Run("counts the entities made and not deleted", func(t *testing.T) {
		w := NewWorld()
		first, second, _ := w.New(), w.New(), w.New()
		w.Delete(first)
		w.Delete(second)
		w.New()

		assert.Equal(t, w.Len(), 2)
	})
	t.Run("is the number of the entities made the world contains", func(t *testing.T) {
		w := NewWorld()
		made := make([]Entity, 0, 8)
		for i := range 8 {
			made = append(made, w.New())
			if i%3 == 0 {
				w.Delete(made[i/2])
			}
		}

		assert.Equal(t, w.Len(), containedOf(w, made))
	})
	t.Run("counts no component type", func(t *testing.T) {
		w := NewWorld()
		first, second := w.New(), w.New()
		w.Set(first, position{})
		w.Set(second, position{})
		w.Set(second, velocity{})

		assert.Equal(t, w.Len(), 2)
	})
}

func TestWorld_Snapshot(t *testing.T) {
	t.Run("restores the entities, their components and pairs, and the entity New makes next", func(t *testing.T) {
		w, _ := fleet()
		twin, _ := fleet()
		taken := captureOf(w)
		ship, rock := w.New(), w.New()
		w.Set(ship, position{X: 9})
		w.Delete(rock)
		w.Set(w.New(), velocity{X: 3})

		assert.True(t, restore(w, taken))
		assert.Equal(t, captureOf(w).values, captureOf(twin).values)
		assert.Equal(t, entitiesOfQuery1(NewQuery1[position](w)), entitiesOfQuery1(NewQuery1[position](twin)))
		assert.Equal(t, w.New(), twin.New())
	})
	t.Run("leaves out the archetypes of no entity", func(t *testing.T) {
		w, entities := fleet()
		twin, _ := fleet()
		w.Set(entities[0], marked{})
		w.Remove[marked](entities[0])

		assert.Equal(t, captureOf(w).values, captureOf(twin).values)
	})
	t.Run("passes other values for worlds of other values", func(t *testing.T) {
		w, entities := fleet()
		twin, _ := fleet()
		w.Set(entities[0], position{X: 9})

		assert.NotEqual(t, captureOf(w).values, captureOf(twin).values)
	})
	t.Run("passes none of the component types and what they hold", func(t *testing.T) {
		w, _ := fleet()
		twin, _ := fleet()
		w.Set(w.Component[position](), description{Name: "position"})
		w.Component[marked]()

		assert.Equal(t, captureOf(w).values, captureOf(twin).values)
	})
	t.Run("empties the archetypes the capture holds no entity of", func(t *testing.T) {
		w, entities := fleet()
		taken := captureOf(w)
		w.Set(entities[0], marked{})
		w.Add[marked](w.New())

		assert.True(t, restore(w, taken))
		assert.Equal(t, NewQuery1[marked](w).Len(), 0)
		assert.Equal(t, NewQuery1[position](w).Len(), 2)
	})
	t.Run("keeps the component types and what they hold, those made since among them", func(t *testing.T) {
		w, _ := fleet()
		taken := captureOf(w)
		w.Set(w.Component[position](), description{Name: "position"})
		kind := w.Component[marked]()

		assert.True(t, restore(w, taken))
		assert.Equal(t, *w.Get[description](w.Component[position]()), description{Name: "position"})
		assert.True(t, w.Contains(kind))
	})
	t.Run("makes the entities it made before, however many types were made since", func(t *testing.T) {
		w := NewWorld()
		taken := captureOf(w)
		w.Set(w.New(), marked{})
		made := w.New()

		assert.True(t, restore(w, taken))
		w.Set(w.New(), marked{})
		assert.Equal(t, w.New(), made)
	})
	t.Run("ranges again the query of a pair whose target a restore brings back", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Add[marked](fan)
		w.AddPair[likes](fan, idol)
		q := NewQuery1[marked](w).WithPair[likes](idol)
		taken := captureOf(w)
		w.Delete(idol)
		ended := q.Len()

		assert.True(t, restore(w, taken))
		assert.Equal(t, ended, 0)
		assert.Equal(t, entitiesOfQuery1(q), []Entity{fan})
	})
	t.Run("ranges the pairs of a query whose targets a restore ends", func(t *testing.T) {
		w := NewWorld()
		fan := w.New()
		taken := captureOf(w)
		w.AddPair[likes](fan, w.New())

		assert.True(t, restore(w, taken))
		assert.Equal(t, entitiesOfQuery1(NewQuery1[likes](w).Pairs[likes]()), nil)
	})
	t.Run("takes the pairs of a type off when a restore ends their targets", func(t *testing.T) {
		w := NewWorld()
		w.New()
		kind := w.Component[marked]()
		taken := captureOf(w)
		idol := w.New()
		w.AddPair[likes](kind, idol)

		assert.True(t, restore(w, taken))
		assert.Equal(t, targetsOf(w, kind), nil)
		assert.Equal(t, w.New(), idol)
		assert.False(t, w.HasPair[likes](kind, idol))
	})
	t.Run("keeps the pairs of a type of other types", func(t *testing.T) {
		w := NewWorld()
		kind, other := w.Component[marked](), w.Component[position]()
		taken := captureOf(w)
		w.AddPair[likes](kind, other)

		assert.True(t, restore(w, taken))
		assert.Equal(t, targetsOf(w, kind), []Entity{other})
	})
	t.Run("ranges the query of a pair as before after a capture", func(t *testing.T) {
		w := NewWorld()
		fan, idol := w.New(), w.New()
		w.Add[marked](fan)
		w.AddPair[likes](fan, idol)
		q := NewQuery1[marked](w).WithPair[likes](idol)
		q.Len()
		captureOf(w)

		assert.Equal(t, entitiesOfQuery1(q), []Entity{fan})
	})
	t.Run("passes no more values past an archetype the world never made", func(t *testing.T) {
		w, _ := fleet()

		assert.False(t, restore(NewWorld(), captureOf(w)))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		w, _ := fleet()
		taken := captureOf(w)
		assert.Allocates(t, func() {
			taken.rewind()
			w.Snapshot(taken)
			wholeSink = taken.isWhole()
		}, 0)
	})
}

func FuzzWorld_Snapshot(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 2, 0, 9, 16, 11, 0}, []byte{1, 0, 0, 0, 13, 1, 15, 0, 17, 0})
	f.Add([]byte{0, 0, 2, 0, 2, 1, 6, 1}, []byte{16, 0, 12, 0, 0, 0, 9, 1})
	f.Fuzz(func(t *testing.T, before, after []byte) {
		w, m := played(before)
		twin, reckoned := played(before)
		kept := keptOf(w, m)
		reckoned.new(twin.New())
		assertKept(t, w, kept, m.made)
		taken := captureOf(w)
		for i := 0; i+1 < len(after); i += 2 {
			m.apply(w, after[i], after[i+1], float64(len(before)+i))
			assertKept(t, w, kept, m.made)
		}

		assert.True(t, restore(w, taken), "restore: ")
		assertModel(t, w, reckoned)
		assertKept(t, w, kept, m.made)
		assert.Equal(t, captureOf(w).values, captureOf(twin).values, "capture: ")
		assert.Equal(t, w.New(), twin.New(), "new: ")
	})
}

func FuzzWorld(f *testing.F) {
	f.Add([]byte{0, 0, 2, 0, 6, 0, 0, 1, 2, 1, 3, 0, 1, 0, 4, 1, 7, 1, 5, 1, 8, 0})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 8, 0, 2, 1, 2, 2, 1, 1, 0, 0, 6, 2, 3, 0, 8, 1})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 9, 16, 9, 32, 9, 1, 1, 1, 0, 0, 9, 33, 10, 16, 1, 2, 9, 2})
	f.Add([]byte{0, 0, 0, 0, 2, 0, 2, 1, 11, 0, 12, 1, 13, 0, 9, 16, 15, 0, 0, 0, 14, 1, 2, 2, 16, 0, 2, 3, 17, 0, 11, 0})
	f.Fuzz(func(t *testing.T, script []byte) {
		script = script[:min(len(script), 2*steps)]
		w, m := NewWorld(), newModel()
		kept := keptOf(w, m)
		for i := 0; i+1 < len(script); i += 2 {
			m.apply(w, script[i], script[i+1], float64(i))
			assertModel(t, w, m)
			assertKept(t, w, kept, m.made)
		}

		ranged, queued := anchored()
		for range NewQuery1[marked](ranged).All() {
			for i := 0; i+1 < len(script); i += 2 {
				queued.apply(ranged, script[i], script[i+1], float64(i))
			}
		}
		assertModel(t, ranged, queued)
	})
}

func Example_storage() {
	w := NewWorld()
	rock, ship, probe := w.New(), w.New(), w.New()
	w.Set(rock, position{X: 4, Y: 2})
	w.Set(ship, position{X: 1})
	w.Set(probe, position{X: 6, Y: 3})
	w.Set(probe, velocity{Y: 1})
	w.Set(ship, velocity{X: 2})
	w.Delete(probe)

	fmt.Println(*w.Get[position](ship), *w.Get[velocity](ship), w.Contains(probe))
	fmt.Println(NewQuery1[position](w).Len(), NewQuery1[velocity](w).Len())
	// Output:
	// {1 0} {2 0} false
	// 2 1
}

func ExampleWorld() {
	w := NewWorld()
	ship, rock := w.New(), w.New()
	w.Delete(rock)
	shot := w.New()

	fmt.Println(w.Len(), w.Contains(ship), w.Contains(rock), w.Contains(shot))
	fmt.Println(ship, rock, shot)
	// Output:
	// 2 true false true
	// 1v0 2v0 2v1
}

func ExampleWorld_Delete() {
	w := NewWorld()
	spawner := NewMapper2[position, velocity](w)
	movers := NewQuery2[position, velocity](w)
	for _, x := range []float64{2, 7, 3, 9, 4} {
		spawner.New(position{X: x}, velocity{X: 1})
	}

	for row := range movers.All() {
		if p, _ := row.Get(); p.X > 5 {
			w.Delete(row.Entity())
			fmt.Println(movers.Len())
		}
	}
	fmt.Println(movers.Len())
	// Output:
	// 5
	// 5
	// 3
}

func ExampleWorld_Add() {
	w := NewWorld()
	player := w.New()
	w.Add[marked](player)
	w.Set(player, position{X: 1})
	w.Add[position](player)

	fmt.Println(w.Has[marked](player), *w.Get[position](player))
	// Output: true {1 0}
}

func ExampleWorld_AddPair() {
	w := NewWorld()
	fan, singer, drummer := w.New(), w.New(), w.New()
	w.AddPair[likes](fan, singer)
	w.AddPair[likes](fan, drummer)
	w.Delete(singer)

	fmt.Println(w.HasPair[likes](fan, singer), w.HasPair[likes](fan, drummer))
	// Output: false true
}

func ExampleWorld_Get() {
	w := NewWorld()
	rock, star := w.New(), w.New()
	w.Set(rock, position{X: 1, Y: 2})
	w.Get[position](rock).Y = 5

	fmt.Println(*w.Get[position](rock), w.Get[position](star))
	// Output: {1 5} <nil>
}

func ExampleWorld_GetPair() {
	w := NewWorld()
	borrower, lender := w.New(), w.New()
	w.SetPair(borrower, lender, owes{Amount: 5})
	w.GetPair[owes](borrower, lender).Amount -= 2

	fmt.Println(*w.GetPair[owes](borrower, lender), w.GetPair[owes](lender, borrower))
	// Output: {3} <nil>
}

func ExampleWorld_Pairs() {
	w := NewWorld()
	borrower, bank, friend := w.New(), w.New(), w.New()
	w.SetPair(borrower, bank, owes{Amount: 100})
	w.SetPair(borrower, friend, owes{Amount: 5})

	total := 0
	for _, debt := range w.Pairs[owes](borrower) {
		total += debt.Amount
	}

	fmt.Println(total)
	// Output: 105
}

func ExampleWorld_Has() {
	w := NewWorld()
	ship := w.New()
	w.Add[marked](ship)

	fmt.Println(w.Has[marked](ship), w.Has[velocity](ship))
	// Output: true false
}

func ExampleWorld_Set() {
	w := NewWorld()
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
	w := NewWorld()
	shot := w.New()
	w.Set(shot, position{X: 1})
	w.Set(shot, velocity{Y: 2})
	w.Remove[velocity](shot)

	fmt.Println(w.Contains(shot), w.Has[velocity](shot), *w.Get[position](shot))
	// Output: true false {1 0}
}

func ExampleWorld_Component() {
	w := NewWorld()
	kind := w.Component[position]()
	w.Set(kind, description{Name: "position"})
	ship := w.New()

	fmt.Println(w.Get[description](kind).Name, w.Contains(kind), w.Len(), ship)
	// Output: position true 1 1v0
}

func ExampleWorld_Snapshot() {
	w := NewWorld()
	ship := w.New()
	w.Set(ship, position{X: 1})

	var taken capture
	w.Snapshot(&taken)
	w.Set(ship, position{X: 9})
	w.Delete(w.New())

	taken.rewind()
	w.Snapshot(&taken)

	fmt.Println(*w.Get[position](ship), w.Len(), taken.isWhole())
	// Output: {1 0} 1 true
}

// assertModel asserts that the world holds what the model reckons it does.
func assertModel(t *testing.T, w *World, m *model) {
	t.Helper()

	assert.Equal(t, w.Len(), len(m.alive), "length: ")
	ranged := map[Entity]position{}
	for row := range unmarked(w).All() {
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
		for _, target := range m.made {
			assert.Equal(t, w.HasPair[likes](entity, target), m.likes[[2]Entity{entity, target}], name, target.String()+": ")
		}
	}
}

// assertKept asserts that the queries kept through the changes of the world range, count and read
// the entities as queries made anew do.
func assertKept(t *testing.T, w *World, kept queries, entities []Entity) {
	t.Helper()

	made := queriesOf(w, kept.idol)
	assertKeptQuery1(t, kept.positions, made.positions, entities, "positions: ")
	assertKeptQuery1(t, kept.liked, made.liked, entities, "liked: ")
	assertKeptQuery1(t, kept.liking, made.liking, entities, "liking: ")
	assertKeptQuery1(t, kept.unliking, made.unliking, entities, "unliking: ")
	assertKeptQuery1(t, kept.pairs, made.pairs, entities, "pairs: ")
	assertKeptQuery1(t, kept.bound, made.bound, entities, "bound: ")
}

// assertKeptQuery1 asserts that the query kept ranges, counts and reads the entities as the query
// made anew does.
func assertKeptQuery1[A any](t *testing.T, kept, made *Query1[A], entities []Entity, name string) {
	t.Helper()

	assert.Equal(t, rowsOf(kept), rowsOf(made), name)
	assert.Equal(t, kept.Len(), made.Len(), name)
	for _, entity := range entities {
		assert.Equal(t, kept.Get(entity), made.Get(entity), name, entity.String()+": ")
	}
}

// nextComponent returns the entity the world gives the next component type it makes, which tells
// how many it made before.
func nextComponent(w *World) Entity {
	return w.Component[probe]()
}

// fleet returns a world of two entities with positions, the second with a velocity too, and them.
func fleet() (*World, []Entity) {
	w := NewWorld()
	entities := []Entity{w.New(), w.New()}
	w.Set(entities[0], position{X: 1})
	w.Set(entities[1], position{X: 2})
	w.Set(entities[1], velocity{Y: 1})

	return w, entities
}

// capture is a visitor that records a copy of every value it is given, or, rewound, puts the
// values back in the order recorded, a slice in the memory it has where it has room.
type capture struct {
	// values is the copies recorded, a slice in memory of its own.
	values []any
	// restoring reports whether the capture was rewound, to put the values back.
	restoring bool
	// next is the index of the value to put back next.
	next int
	// failed reports whether a restore was given a value of another type than recorded next.
	failed bool
}

func (c *capture) Visit(pointer any) {
	target := reflect.ValueOf(pointer).Elem()
	if !c.restoring {
		c.values = append(c.values, copyOf(target))
		return
	}

	if c.failed || c.next == len(c.values) || reflect.TypeOf(c.values[c.next]) != target.Type() {
		c.failed = true
		return
	}

	recorded := reflect.ValueOf(c.values[c.next])
	c.next++
	if target.Kind() != reflect.Slice {
		target.Set(recorded)
		return
	}

	if recorded.Len() > target.Cap() {
		target.Set(reflect.MakeSlice(target.Type(), recorded.Len(), recorded.Len()))
	}
	target.SetLen(recorded.Len())
	reflect.Copy(target, recorded)
}

// rewind makes the capture put back what it recorded, from the first value.
func (c *capture) rewind() {
	c.restoring, c.next, c.failed = true, 0, false
}

// isWhole reports whether a restore put back every value recorded, and no other.
func (c *capture) isWhole() bool {
	return !c.failed && c.next == len(c.values)
}

// copyOf returns a copy of the value, a slice in memory of its own.
func copyOf(value reflect.Value) any {
	if value.Kind() != reflect.Slice {
		return value.Interface()
	}

	copied := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
	reflect.Copy(copied, value)

	return copied.Interface()
}

// captureOf returns a capture of the state of the world.
func captureOf(w *World) *capture {
	taken := &capture{}
	w.Snapshot(taken)

	return taken
}

// restore puts the state of the capture back into the world, and reports whether the world took it
// whole.
func restore(w *World, taken *capture) bool {
	taken.rewind()
	w.Snapshot(taken)

	return taken.isWhole()
}

// containedOf returns how many of the entities the world contains.
func containedOf(w *World, entities []Entity) int {
	count := 0
	for _, entity := range entities {
		if w.Contains(entity) {
			count++
		}
	}

	return count
}

// scripted returns the entities a world makes through a fixed run of entities made and deleted.
func scripted() []Entity {
	w := NewWorld()
	made := make([]Entity, 0, 16)
	for i := range 16 {
		made = append(made, w.New())
		if i%4 == 3 {
			w.Delete(made[i-1])
			w.Delete(made[i-3])
		}
	}

	return made
}

// position, velocity and marked are components: two of numbers and one of no size. likes and
// owes are relations: one of no size and one of a number.
type (
	position    struct{ X, Y float64 }
	velocity    struct{ X, Y float64 }
	marked      struct{}
	likes       struct{}
	owes        struct{ Amount int }
	probe       struct{}
	description struct{ Name string }
)

// crowd returns a world of the number of entities, each with a position and a velocity, and the
// entities.
func crowd(count int) (*World, []Entity) {
	w := NewWorld()

	return w, crowdIn(w, count)
}

// crowdIn makes the number of entities in the world, each with a position and a velocity, and
// returns them.
func crowdIn(w *World, count int) []Entity {
	entities := make([]Entity, count)
	for i := range entities {
		entities[i] = w.New()
		w.Set(entities[i], position{X: float64(i)})
		w.Set(entities[i], velocity{Y: float64(i)})
	}

	return entities
}

// debtsOf returns the amount of each pair of owes the entity holds, by its target.
func debtsOf(w *World, entity Entity) map[Entity]int {
	debts := map[Entity]int{}
	for target, debt := range w.Pairs[owes](entity) {
		debts[target] = debt.Amount
	}

	return debts
}

// targetsOf returns the targets of the pairs of likes the entity holds, in the order ranged.
func targetsOf(w *World, entity Entity) []Entity {
	var targets []Entity
	for target := range w.Pairs[likes](entity) {
		targets = append(targets, target)
	}

	return targets
}

// related returns four entities of the world: the first two marked, each liked by the two after
// them, and the third liking the fourth, all with a position.
func related(w *World) []Entity {
	entities := []Entity{w.New(), w.New(), w.New(), w.New()}
	for i, entity := range entities {
		w.Set(entity, position{X: float64(i)})
	}
	for _, entity := range entities[:2] {
		w.Add[marked](entity)
		w.AddPair[likes](entities[2], entity)
		w.AddPair[likes](entities[3], entity)
	}
	w.AddPair[likes](entities[2], entities[3])

	return entities
}

// model is what a world holds by a plain reckoning: the entities made, and the components of those
// alive.
type model struct {
	made      []Entity
	alive     map[Entity]bool
	positions map[Entity]position
	speeds    map[Entity]velocity
	marks     map[Entity]bool
	likes     map[[2]Entity]bool
}

// newModel returns the model of a world of no entity.
func newModel() *model {
	return &model{
		alive:     map[Entity]bool{},
		positions: map[Entity]position{},
		speeds:    map[Entity]velocity{},
		marks:     map[Entity]bool{},
		likes:     map[[2]Entity]bool{},
	}
}

// apply makes the change of the operation to the entity at the pick, on the world and on the
// model, a component set to the value, and a pair given to the target the high bits pick. A batch
// is of the positions not marked, as a query of them ranges.
func (m *model) apply(w *World, operation, pick byte, value float64) {
	if operation%operations == 0 || len(m.made) == 0 {
		m.new(w.New())
		return
	}

	entity := m.made[int(pick)%len(m.made)]
	target := m.made[int(pick>>4)%len(m.made)]
	switch operation % operations {
	case 1:
		w.Delete(entity)
		m.delete(entity)
	case 2:
		w.Set(entity, position{X: value})
		if m.set(entity) {
			m.positions[entity] = position{X: value}
		}
	case 3:
		w.Remove[position](entity)
		delete(m.positions, entity)
	case 4:
		w.Set(entity, velocity{Y: value})
		if m.set(entity) {
			m.speeds[entity] = velocity{Y: value}
		}
	case 5:
		w.Remove[velocity](entity)
		delete(m.speeds, entity)
	case 6:
		w.Add[marked](entity)
		if m.set(entity) {
			m.marks[entity] = true
		}
	case 7:
		w.Remove[marked](entity)
		delete(m.marks, entity)
	case 8:
		w.Add[position](entity)
		if _, ok := m.positions[entity]; !ok && m.set(entity) {
			m.positions[entity] = position{}
		}
	case 9:
		w.AddPair[likes](entity, target)
		if m.alive[target] && m.set(entity) {
			m.likes[[2]Entity{entity, target}] = true
		}
	case 10:
		w.RemovePair[likes](entity, target)
		delete(m.likes, [2]Entity{entity, target})
	case 11:
		made := NewMapper2[position, velocity](w).New(position{X: value}, velocity{Y: value})
		m.new(made)
		m.positions[made] = position{X: value}
		m.speeds[made] = velocity{Y: value}
	case 12:
		NewMapper2[velocity, marked](w).Add(entity)
		if !m.set(entity) {
			break
		}
		if _, ok := m.speeds[entity]; !ok {
			m.speeds[entity] = velocity{}
		}
		m.marks[entity] = true
	case 13:
		NewMapper2[position, velocity](w).Set(entity, position{X: value}, velocity{Y: value})
		if m.set(entity) {
			m.positions[entity] = position{X: value}
			m.speeds[entity] = velocity{Y: value}
		}
	case 14:
		NewMapper2[position, velocity](w).Remove(entity)
		delete(m.positions, entity)
		delete(m.speeds, entity)
	case 15:
		NewMapper2[velocity, marked](w).SetBatch(unmarked(w).Batch(), velocity{Y: value}, marked{})
		for batched := range m.unmarkedPositions() {
			m.speeds[batched] = velocity{Y: value}
			m.marks[batched] = true
		}
	case 16:
		NewMapper2[position, velocity](w).RemoveBatch(unmarked(w).Batch())
		for batched := range m.unmarkedPositions() {
			delete(m.positions, batched)
			delete(m.speeds, batched)
		}
	case 17:
		w.DeleteBatch(unmarked(w).Batch())
		for batched := range m.unmarkedPositions() {
			m.delete(batched)
		}
	}
}

// new records the entity made, alive and of no component.
func (m *model) new(entity Entity) {
	m.made = append(m.made, entity)
	m.alive[entity] = true
}

// delete records the entity ended, its components and the pairs of it and to it with it.
func (m *model) delete(entity Entity) {
	delete(m.alive, entity)
	delete(m.positions, entity)
	delete(m.speeds, entity)
	delete(m.marks, entity)
	for pair := range m.likes {
		if pair[0] == entity || pair[1] == entity {
			delete(m.likes, pair)
		}
	}
}

// unmarkedPositions returns the positions of the entities alive that are not marked.
func (m *model) unmarkedPositions() map[Entity]position {
	unmarked := map[Entity]position{}
	for entity, p := range m.positions {
		if !m.marks[entity] {
			unmarked[entity] = p
		}
	}

	return unmarked
}

// set reports whether an Add or a Set reaches the entity, alive.
func (m *model) set(entity Entity) bool {
	return m.alive[entity]
}

// played returns a world the script was played on, two bytes an operation of the model, and the
// model of it.
func played(script []byte) (*World, *model) {
	w, m := NewWorld(), newModel()
	for i := 0; i+1 < len(script); i += 2 {
		m.apply(w, script[i], script[i+1], float64(i))
	}

	return w, m
}

// unmarked returns the query of the positions of the entities of the world that are not marked.
func unmarked(w *World) *Query1[position] {
	return NewQuery1[position](w).Without[marked]()
}

// anchored returns a world of one entity with every component of the model, and the model of it,
// which holds the entity alive and never picks it. The entity is the one a query of the marked
// ranges and the one a query of the positions of those not marked leaves out.
func anchored() (*World, *model) {
	w, m := NewWorld(), newModel()
	anchor := w.New()
	w.Set(anchor, position{})
	w.Set(anchor, velocity{})
	w.Add[marked](anchor)
	w.AddPair[likes](anchor, anchor)
	w.RemovePair[likes](anchor, anchor)
	m.alive[anchor] = true

	return w, m
}

// queries is the queries the fuzz targets keep through the changes of a world: of the positions, of
// those that hold the pair of likes of the idol, a pair of likes and none, and of likes read from
// every pair and from the pair of the idol.
type queries struct {
	idol      Entity
	positions *Query1[position]
	liked     *Query1[position]
	liking    *Query1[position]
	unliking  *Query1[position]
	pairs     *Query1[likes]
	bound     *Query1[likes]
}

// keptOf returns the queries of the world to keep, of an entity made the idol, which the model
// records.
func keptOf(w *World, m *model) queries {
	idol := w.New()
	m.new(idol)

	return queriesOf(w, idol)
}

// queriesOf returns the queries of the world of the idol, made anew.
func queriesOf(w *World, idol Entity) queries {
	return queries{
		idol:      idol,
		positions: NewQuery1[position](w),
		liked:     NewQuery1[position](w).WithPair[likes](idol),
		liking:    NewQuery1[position](w).WithRelation[likes](),
		unliking:  NewQuery1[position](w).WithoutRelation[likes](),
		pairs:     NewQuery1[likes](w).Pairs[likes](),
		bound:     NewQuery1[likes](w).Pair[likes](idol),
	}
}

// rangedRow is a row a query ranges, as plain values: its entity, its target and its component.
type rangedRow[A any] struct {
	entity Entity
	target Entity
	value  A
}

// rowsOf returns the rows the query ranges, in the order ranged.
func rowsOf[A any](q *Query1[A]) []rangedRow[A] {
	var rows []rangedRow[A]
	for row := range q.All() {
		rows = append(rows, rangedRow[A]{entity: row.Entity(), target: row.Target(), value: *row.Get()})
	}

	return rows
}

// positionSink, owesSink and wholeSink keep the results of the runs measured.
var (
	positionSink *position
	owesSink     *owes
	wholeSink    bool
)
