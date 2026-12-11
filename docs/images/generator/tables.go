package main

import (
	"fmt"
	"iter"
	"slices"

	"github.com/gravitton/ecs"
)

type position struct {
	X, Y float64
}

type velocity struct {
	X, Y float64
}

type marked struct{}

type likes struct{}

type owes struct {
	Amount int
}

type component struct {
	name  string
	color string
	value func(ecs.Entity) (string, bool)
}

type table struct {
	entities []ecs.Entity
	columns  []column
}

type column struct {
	name   string
	color  string
	values []string
}

func components(t theme, w *ecs.World) []component {
	return []component{
		{name: "position", color: t.sectors[4], value: valueOf[position](w)},
		{name: "velocity", color: t.sectors[2], value: valueOf[velocity](w)},
		{name: "marked", color: t.sectors[0], value: valueOf[marked](w)},
	}
}

func valueOf[T any](w *ecs.World) func(ecs.Entity) (string, bool) {
	return func(e ecs.Entity) (string, bool) {
		if !w.Has[T](e) {
			return "", false
		}

		return fmt.Sprint(*w.Get[T](e)), true
	}
}

func pairValueOf[T any](w *ecs.World, target ecs.Entity) func(ecs.Entity) (string, bool) {
	return func(e ecs.Entity) (string, bool) {
		if !w.HasPair[T](e, target) {
			return "", false
		}

		return fmt.Sprint(*w.GetPair[T](e, target)), true
	}
}

func tablesOf(w *ecs.World, components []component) []table {
	var tables []table
	for t := range ecs.NewQuery1[position](w).Tables() {
		entities := slices.Clone(t.Entities())
		var columns []column
		for _, c := range components {
			if _, ok := c.value(entities[0]); !ok {
				continue
			}

			values := make([]string, len(entities))
			for i, e := range entities {
				values[i], _ = c.value(e)
			}
			columns = append(columns, column{name: c.name, color: c.color, values: values})
		}
		tables = append(tables, table{entities: entities, columns: columns})
	}

	return tables
}

func rowOf(entity ecs.Entity, components []component) table {
	var columns []column
	for _, c := range components {
		if value, ok := c.value(entity); ok {
			columns = append(columns, column{name: c.name, color: c.color, values: []string{value}})
		}
	}

	return table{entities: []ecs.Entity{entity}, columns: columns}
}

func entitiesOf[T interface{ Entities() []ecs.Entity }](tables iter.Seq[T]) []ecs.Entity {
	var entities []ecs.Entity
	for t := range tables {
		entities = append(entities, t.Entities()...)
	}

	return entities
}
