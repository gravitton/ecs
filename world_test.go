package ecs_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/ecs"
)

const generations = 1 << 16

func TestNewWorld(t *testing.T) {
	w := ecs.NewWorld()

	assert.Equal(t, w.Len(), 0)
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
	t.Run("allocates nothing in the slot of one deleted", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		assert.Allocates(t, func() {
			w.Delete(entity)
			entity = w.New()
		}, 0)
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
