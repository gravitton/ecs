package ecs_test

import (
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/ecs"
)

func TestEntity(t *testing.T) {
	t.Run("is plain data of 64 bits", func(t *testing.T) {
		assert.Equal(t, binary.Size(ecs.Entity{}), 8)
	})
	t.Run("differs from another generation of its slot", func(t *testing.T) {
		w := ecs.NewWorld()
		deleted := w.New()
		w.Delete(deleted)
		reused := w.New()

		assert.NotEqual(t, reused, deleted)
	})
}

func TestEntity_IsZero(t *testing.T) {
	t.Run("holds for the zero Entity alone", func(t *testing.T) {
		w := ecs.NewWorld()
		first := w.New()
		w.Delete(first)

		assert.True(t, ecs.Entity{}.IsZero())
		assert.False(t, first.IsZero())
		assert.False(t, w.New().IsZero())
	})
	t.Run("agrees with equality to the zero Entity", func(t *testing.T) {
		w := ecs.NewWorld()
		for _, entity := range []ecs.Entity{{}, w.New(), w.New()} {
			assert.Equal(t, entity.IsZero(), entity == ecs.Entity{})
		}
	})
}

func TestEntity_String(t *testing.T) {
	t.Run("is the index and the generation of the slot", func(t *testing.T) {
		w := ecs.NewWorld()
		first, second := w.New(), w.New()
		w.Delete(first)
		reused := w.New()

		cases := []struct {
			name     string
			entity   ecs.Entity
			expected string
		}{
			{"the zero Entity", ecs.Entity{}, "0v0"},
			{"the first entity", first, "1v0"},
			{"the second entity", second, "2v0"},
			{"an entity in a slot reused", reused, "1v1"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, c.entity.String(), c.expected)
			})
		}
	})
	t.Run("differs for every generation of a slot until it wraps", func(t *testing.T) {
		w := ecs.NewWorld()
		entity := w.New()
		printed := map[string]bool{}
		for range generations {
			printed[entity.String()] = true
			w.Delete(entity)
			entity = w.New()
		}

		assert.Length(t, printed, generations)
		assert.Equal(t, entity.String(), "1v0")
	})
}

func ExampleEntity_String() {
	w := ecs.NewWorld()
	first, second := w.New(), w.New()
	w.Delete(first)
	reused := w.New()

	fmt.Println(first, second, reused, ecs.Entity{})
	// Output: 1v0 2v0 1v1 0v0
}
